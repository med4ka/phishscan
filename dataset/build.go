// Package dataset inspects and builds the evaluation dataset from CSV sources.
package dataset

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/med4ka/phishscan/engine"
)

// BuildOptions is one dataset build invocation.
type BuildOptions struct {
	Src        string `json:"src"`
	URLCol     string `json:"url_col"`
	LabelCol   string `json:"label_col"`
	PhishValue string `json:"phish_value"`
	LegitValue string `json:"legit_value"`
	Tranco     string `json:"tranco"`
	NTranco    int    `json:"n_tranco"`
	Manual     string `json:"manual"`
	NPhish     int    `json:"n_phish"`
	NLegit     int    `json:"n_legit"`
	Seed       uint64 `json:"seed"`
	Out        string `json:"out"`
}

// Row is one dataset line written to the output CSV.
type Row struct {
	URL       string
	Label     string
	Source    string
	Synthetic bool
	Split     string
	// Path is kept in memory only, to report path coverage per slice.
	Path string
}

// Count is one bucket of the per-group row count.
type Count struct {
	Label     string `json:"label"`
	Split     string `json:"split"`
	Source    string `json:"source"`
	Synthetic bool   `json:"synthetic"`
	Rows      int    `json:"rows"`
}

// PathStat is the share of rows with a non-empty path in one (label, split).
type PathStat struct {
	Label    string  `json:"label"`
	Split    string  `json:"split"`
	Rows     int     `json:"rows"`
	WithPath int     `json:"with_path"`
	Percent  float64 `json:"percent"`
}

// Meta is the sidecar report written next to the dataset.
type Meta struct {
	Seed    uint64            `json:"seed"`
	Args    BuildOptions      `json:"args"`
	Inputs  map[string]string `json:"inputs_sha256"`
	Counts  []Count           `json:"counts"`
	Dropped map[string]int    `json:"dropped"`
	Path    []PathStat        `json:"path_percent"`
}

// candidate is one URL before sampling, with its final label and source.
type candidate struct {
	url       string
	label     string
	source    string
	synthetic bool
}

// droppedReasons are the counters always reported in Meta.Dropped, so a zero stays visible.
var droppedReasons = []string{"label_asing", "gagal_parse", "duplikat"}

// Build reads the sources, samples with Seed, splits, and writes the CSV and meta.
func Build(opts BuildOptions) (Meta, error) {
	if opts.PhishValue == opts.LegitValue {
		return Meta{}, fmt.Errorf("phish-value dan legit-value tidak boleh sama (%q)", opts.PhishValue)
	}
	if opts.NPhish < 0 || opts.NLegit < 0 || opts.NTranco < 0 {
		return Meta{}, errors.New("jumlah sampel tidak boleh negatif")
	}

	dropped := map[string]int{}
	for _, reason := range droppedReasons {
		dropped[reason] = 0
	}
	inputs := map[string]string{}
	seen := map[string]bool{}

	srcData, err := os.ReadFile(opts.Src)
	if err != nil {
		return Meta{}, fmt.Errorf("baca src %q: %w", opts.Src, err)
	}
	inputs["src"] = sha256Hex(srcData)
	phishPool, legitPool, err := readSrc(srcData, opts, dropped)
	if err != nil {
		return Meta{}, err
	}

	var manual []candidate
	if opts.Manual != "" {
		data, err := os.ReadFile(opts.Manual)
		if err != nil {
			return Meta{}, fmt.Errorf("baca manual %q: %w", opts.Manual, err)
		}
		inputs["manual"] = sha256Hex(data)
		manual, err = readManual(data, opts.Manual)
		if err != nil {
			return Meta{}, err
		}
		// Manual rows are always kept; claiming their keys only stops a src row duplicating them.
		for _, row := range manual {
			if key, err := dedupeKey(row.url); err == nil {
				seen[key] = true
			}
		}
	}

	var tranco []candidate
	if opts.NTranco > 0 {
		if opts.Tranco == "" {
			return Meta{}, errors.New("--n-tranco butuh --tranco")
		}
		data, err := os.ReadFile(opts.Tranco)
		if err != nil {
			return Meta{}, fmt.Errorf("baca tranco %q: %w", opts.Tranco, err)
		}
		inputs["tranco"] = sha256Hex(data)
		tranco, err = readTranco(data, opts.Tranco, opts.NTranco)
		if err != nil {
			return Meta{}, err
		}
	}

	rng := rand.New(rand.NewPCG(opts.Seed, opts.Seed))
	rows := append([]candidate{}, manual...)
	rows = append(rows, sample(phishPool, opts.NPhish, seen, dropped, rng)...)
	rows = append(rows, sample(legitPool, opts.NLegit, seen, dropped, rng)...)
	rows = append(rows, sample(tranco, opts.NTranco, seen, dropped, rng)...)

	built := make([]Row, 0, len(rows))
	for _, row := range rows {
		out := Row{URL: row.url, Label: row.label, Source: row.source, Synthetic: row.synthetic}
		if p, err := engine.Parse(row.url); err == nil {
			out.Path = p.Path
		}
		built = append(built, out)
	}

	assignSplits(built, rng)
	sortRows(built)

	meta := Meta{
		Seed:    opts.Seed,
		Args:    opts,
		Inputs:  inputs,
		Counts:  counts(built),
		Dropped: dropped,
		Path:    pathStats(built),
	}
	if err := writeCSV(opts.Out, built); err != nil {
		return Meta{}, err
	}
	if err := writeMeta(metaPath(opts.Out), meta); err != nil {
		return Meta{}, err
	}
	return meta, nil
}

// readSrc maps the source CSV into phishing and legit pools by label value.
func readSrc(data []byte, opts BuildOptions, dropped map[string]int) ([]candidate, []candidate, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("baca header %q: %w", opts.Src, err)
	}
	urlIdx, labelIdx := columnIndex(header, opts.URLCol), columnIndex(header, opts.LabelCol)
	if urlIdx < 0 {
		return nil, nil, fmt.Errorf("kolom URL %q tidak ada di %q", opts.URLCol, opts.Src)
	}
	if labelIdx < 0 {
		return nil, nil, fmt.Errorf("kolom label %q tidak ada di %q", opts.LabelCol, opts.Src)
	}

	var phish, legit []candidate
	matched := map[string]int{}
	for {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("baca %q: %w", opts.Src, err)
		}
		if len(row) <= max(urlIdx, labelIdx) {
			continue
		}
		label := strings.TrimSpace(row[labelIdx])
		matched[label]++
		switch label {
		case opts.PhishValue:
			phish = append(phish, candidate{url: strings.TrimSpace(row[urlIdx]), label: "phishing", source: "src"})
		case opts.LegitValue:
			legit = append(legit, candidate{url: strings.TrimSpace(row[urlIdx]), label: "legit", source: "src"})
		default:
			dropped["label_asing"]++
		}
	}
	if matched[opts.PhishValue] == 0 {
		return nil, nil, fmt.Errorf("nilai label %q tidak ditemukan di kolom %q", opts.PhishValue, opts.LabelCol)
	}
	if matched[opts.LegitValue] == 0 {
		return nil, nil, fmt.Errorf("nilai label %q tidak ditemukan di kolom %q", opts.LegitValue, opts.LabelCol)
	}
	return phish, legit, nil
}

// readManual parses the always-included manual rows and validates their labels.
func readManual(data []byte, path string) ([]candidate, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("baca header %q: %w", path, err)
	}
	urlIdx, labelIdx, synthIdx := columnIndex(header, "url"), columnIndex(header, "label"), columnIndex(header, "synthetic")
	if urlIdx < 0 || labelIdx < 0 || synthIdx < 0 {
		return nil, fmt.Errorf("%q butuh kolom url, label, synthetic", path)
	}

	var rows []candidate
	for line := 2; ; line++ {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("baca %q baris %d: %w", path, line, err)
		}
		if len(row) <= max(urlIdx, max(labelIdx, synthIdx)) {
			continue
		}
		label := strings.TrimSpace(row[labelIdx])
		if label != "phishing" && label != "legit" {
			return nil, fmt.Errorf("%s:%d: label %q bukan phishing/legit", path, line, label)
		}
		synthetic, err := strconv.ParseBool(strings.TrimSpace(row[synthIdx]))
		if err != nil {
			return nil, fmt.Errorf("%s:%d: synthetic %q bukan boolean", path, line, row[synthIdx])
		}
		source := "manual"
		if synthetic {
			source = "manual-synthetic"
		}
		// The source column is optional, but when present it must agree with the synthetic flag.
		if idx := columnIndex(header, "source"); idx >= 0 && idx < len(row) {
			if given := strings.TrimSpace(row[idx]); given != source {
				return nil, fmt.Errorf("%s:%d: source %q tidak cocok dengan synthetic=%t", path, line, given, synthetic)
			}
		}
		rows = append(rows, candidate{url: strings.TrimSpace(row[urlIdx]), label: label, source: source, synthetic: synthetic})
	}
	return rows, nil
}

// readTranco turns the first n rows of a rank,domain file into https URLs.
func readTranco(data []byte, path string, n int) ([]candidate, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.Comment = '#'

	var rows []candidate
	for {
		if len(rows) == n {
			break
		}
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("baca tranco %q: %w", path, err)
		}
		if len(row) < 2 || strings.TrimSpace(row[1]) == "" {
			continue
		}
		rows = append(rows, candidate{url: "https://" + strings.TrimSpace(row[1]) + "/", label: "legit", source: "tranco"})
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("tranco %q tidak berisi baris rank,domain", path)
	}
	return rows, nil
}

// sample shuffles the pool with rng, drops unusable URLs, and keeps at most limit rows.
func sample(pool []candidate, limit int, seen map[string]bool, dropped map[string]int, rng *rand.Rand) []candidate {
	kept := make([]candidate, 0, len(pool))
	for _, row := range pool {
		key, err := dedupeKey(row.url)
		if err != nil {
			dropped["gagal_parse"]++
			continue
		}
		if seen[key] {
			dropped["duplikat"]++
			continue
		}
		seen[key] = true
		kept = append(kept, row)
	}
	rng.Shuffle(len(kept), func(i, j int) { kept[i], kept[j] = kept[j], kept[i] })
	if limit < len(kept) {
		kept = kept[:limit]
	}
	return kept
}

// dedupeKey lowercases the host and drops a trailing slash so spellings of one URL collapse.
func dedupeKey(raw string) (string, error) {
	p, err := engine.Parse(raw)
	if err != nil {
		return "", err
	}
	key := strings.ToLower(p.Scheme) + "://" + strings.ToLower(p.Host)
	if p.Port != "" {
		key += ":" + p.Port
	}
	key += strings.TrimRight(p.Path, "/")
	if p.Query != "" {
		key += "?" + p.Query
	}
	return key, nil
}

// assignSplits splits each (label, source) group 50/50 with a seeded shuffle.
func assignSplits(rows []Row, rng *rand.Rand) {
	groups := map[string][]int{}
	for i, row := range rows {
		key := row.Label + "\x00" + row.Source
		groups[key] = append(groups[key], i)
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		idx := groups[key]
		rng.Shuffle(len(idx), func(i, j int) { idx[i], idx[j] = idx[j], idx[i] })
		half := (len(idx) + 1) / 2
		for i, at := range idx {
			if i < half {
				rows[at].Split = "tune"
			} else {
				rows[at].Split = "test"
			}
		}
	}
}

// sortRows orders rows deterministically so two identical builds write identical bytes.
func sortRows(rows []Row) {
	slices.SortFunc(rows, func(a, b Row) int {
		return strings.Compare(rowKey(a), rowKey(b))
	})
}

// rowKey builds the stable sort key of a row.
func rowKey(r Row) string {
	return strings.Join([]string{r.Split, r.Label, r.Source, strconv.FormatBool(r.Synthetic), r.URL}, "\x00")
}

// counts aggregates rows per (label, split, source, synthetic).
func counts(rows []Row) []Count {
	index := map[Count]int{}
	for _, row := range rows {
		index[Count{Label: row.Label, Split: row.Split, Source: row.Source, Synthetic: row.Synthetic}]++
	}
	out := make([]Count, 0, len(index))
	for key, n := range index {
		key.Rows = n
		out = append(out, key)
	}
	slices.SortFunc(out, func(a, b Count) int {
		return strings.Compare(countKey(a), countKey(b))
	})
	return out
}

// countKey is the stable sort key of a Count.
func countKey(c Count) string {
	return strings.Join([]string{c.Label, c.Split, c.Source, strconv.FormatBool(c.Synthetic)}, "\x00")
}

// pathStats reports how many rows per (label, split) carry a non-empty path.
func pathStats(rows []Row) []PathStat {
	index := map[[2]string]*PathStat{}
	for _, row := range rows {
		key := [2]string{row.Label, row.Split}
		stat, ok := index[key]
		if !ok {
			stat = &PathStat{Label: row.Label, Split: row.Split}
			index[key] = stat
		}
		stat.Rows++
		if row.Path != "" && row.Path != "/" {
			stat.WithPath++
		}
	}
	out := make([]PathStat, 0, len(index))
	for _, stat := range index {
		if stat.Rows > 0 {
			stat.Percent = math.Round(float64(stat.WithPath)/float64(stat.Rows)*10000) / 100
		}
		out = append(out, *stat)
	}
	slices.SortFunc(out, func(a, b PathStat) int {
		if a.Label != b.Label {
			return strings.Compare(a.Label, b.Label)
		}
		return strings.Compare(a.Split, b.Split)
	})
	return out
}

// columnIndex finds a header column by name, ignoring case and a leading BOM.
func columnIndex(header []string, name string) int {
	for i, cell := range header {
		if strings.EqualFold(strings.TrimPrefix(cell, "\ufeff"), name) {
			return i
		}
	}
	return -1
}

// writeCSV writes the dataset with a fixed header and LF line endings.
func writeCSV(path string, rows []Row) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("buat folder %q: %w", filepath.Dir(path), err)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("tulis %q: %w", path, err)
	}
	w := csv.NewWriter(file)
	w.UseCRLF = false
	_ = w.Write([]string{"url", "label", "source", "synthetic", "split"})
	for _, row := range rows {
		_ = w.Write([]string{row.URL, row.Label, row.Source, strconv.FormatBool(row.Synthetic), row.Split})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		file.Close()
		return fmt.Errorf("tulis %q: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("tulis %q: %w", path, err)
	}
	return nil
}

// writeMeta writes the indented meta JSON next to the dataset.
func writeMeta(path string, meta Meta) error {
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("encode meta: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("tulis %q: %w", path, err)
	}
	return nil
}

// metaPath replaces the output extension with .meta.json.
func metaPath(out string) string {
	return strings.TrimSuffix(out, filepath.Ext(out)) + ".meta.json"
}

// sha256Hex returns the lowercase hex SHA-256 of data.
func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
