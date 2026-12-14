// Package eval scores the dataset CSV and reports the engine metrics.
package eval

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/med4ka/phishscan/engine"
)

// Options is one eval invocation.
type Options struct {
	Dataset          string
	Split            string
	Name             string
	ConfigPath       string
	IncludeSynthetic bool
	Final            bool
	OutDir           string
}

// Confusion holds one 2x2 table for a single prediction mode.
type Confusion struct {
	TP int `json:"tp"`
	FP int `json:"fp"`
	TN int `json:"tn"`
	FN int `json:"fn"`
}

// Metric is one confusion table with its derived scores and Wilson intervals.
type Metric struct {
	Confusion
	Accuracy  float64   `json:"accuracy"`
	Precision float64   `json:"precision"`
	Recall    float64   `json:"recall"`
	F1        float64   `json:"f1"`
	FPR       float64   `json:"fpr"`
	CI        Intervals `json:"ci"`
}

// Metrics groups the two decision thresholds reported together.
type Metrics struct {
	Strict  Metric `json:"strict"`
	Lenient Metric `json:"lenient"`
}

// SliceRow reports one (source, synthetic) slice.
type SliceRow struct {
	Source    string    `json:"source"`
	Synthetic bool      `json:"synthetic"`
	Rows      int       `json:"rows"`
	Strict    Confusion `json:"strict"`
	Lenient   Confusion `json:"lenient"`
}

// FeatureRow reports how one feature behaves on the main metric rows.
type FeatureRow struct {
	ID        string  `json:"id"`
	Phishing  int     `json:"phishing"`
	Legit     int     `json:"legit"`
	Precision float64 `json:"precision"`
	Coverage  float64 `json:"coverage"`
}

// Report is the JSON written to data/eval/<name>.json.
type Report struct {
	Name          string           `json:"name"`
	Split         string           `json:"split"`
	DatasetSHA256 string           `json:"dataset_sha256"`
	Config        engine.Config    `json:"config"`
	Metrics       Metrics          `json:"metrics"`
	BySlice       []SliceRow       `json:"by_slice"`
	ByFeature     []FeatureRow     `json:"by_feature"`
	ScoreHist     map[string][]int `json:"score_hist"`
	Unparseable   int              `json:"unparseable"`
}

// record is one parsed dataset row.
type record struct {
	url       string
	label     string
	source    string
	split     string
	synthetic bool
}

// errorRow is one strict false positive or false negative.
type errorRow struct {
	url      string
	label    string
	score    int
	features string
}

// sliceKey identifies one (source, synthetic) slice.
type sliceKey struct {
	source    string
	synthetic bool
}

// Run reads the dataset, scores every row, writes the report and prints a summary.
func Run(opts Options, w io.Writer) (Report, error) {
	if opts.Split != "tune" && opts.Split != "test" && opts.Split != "all" {
		return Report{}, fmt.Errorf("split %q harus tune, test, atau all", opts.Split)
	}
	if opts.Name == "" {
		return Report{}, errors.New("--name wajib diisi")
	}

	cfg, err := loadConfig(opts.ConfigPath)
	if err != nil {
		return Report{}, err
	}
	data, err := os.ReadFile(opts.Dataset)
	if err != nil {
		return Report{}, fmt.Errorf("baca dataset %q: %w", opts.Dataset, err)
	}
	rows, err := readDataset(data, opts.Split)
	if err != nil {
		return Report{}, err
	}

	report, strictErrors := score(opts.Name, opts.Split, sha256Hex(data), cfg, rows, opts.IncludeSynthetic)

	if err := writeReport(opts, report); err != nil {
		return Report{}, err
	}
	if opts.Split == "tune" || opts.Final {
		if err := writeErrors(opts, strictErrors); err != nil {
			return Report{}, err
		}
	}
	printSummary(w, report)
	return report, nil
}

// score runs the engine over rows and builds the report plus the strict error list.
func score(name, split, sha string, cfg engine.Config, rows []record, includeSynthetic bool) (Report, []errorRow) {
	report := Report{
		Name:          name,
		Split:         split,
		DatasetSHA256: sha,
		Config:        cfg,
		ScoreHist:     map[string][]int{"phishing": make([]int, 10), "legit": make([]int, 10)},
	}
	featureIDs := make([]string, len(engine.Features))
	for i, feature := range engine.Features {
		featureIDs[i] = feature.ID
	}
	slices.Sort(featureIDs)
	phishHits := make(map[string]int, len(featureIDs))
	legitHits := make(map[string]int, len(featureIDs))

	slicesIdx := map[sliceKey]*SliceRow{}
	var mainPhish, mainLegit int
	var strictErrors []errorRow

	for _, row := range rows {
		result, err := engine.Analyze(row.url, cfg)
		if err != nil {
			report.Unparseable++
			continue
		}

		key := sliceKey{source: row.source, synthetic: row.synthetic}
		slice, ok := slicesIdx[key]
		if !ok {
			slice = &SliceRow{Source: row.source, Synthetic: row.synthetic}
			slicesIdx[key] = slice
		}
		slice.Rows++
		addConfusion(&slice.Strict, row.label, result.Score, cfg.ThresholdPhishing)
		addConfusion(&slice.Lenient, row.label, result.Score, cfg.ThresholdSuspicious)

		// Synthetic rows are excluded from the headline metrics unless asked for.
		if row.synthetic && !includeSynthetic {
			continue
		}
		isPhish := row.label == "phishing"
		if isPhish {
			mainPhish++
		} else {
			mainLegit++
		}
		addConfusion(&report.Metrics.Strict.Confusion, row.label, result.Score, cfg.ThresholdPhishing)
		addConfusion(&report.Metrics.Lenient.Confusion, row.label, result.Score, cfg.ThresholdSuspicious)
		report.ScoreHist[row.label][bin(result.Score)]++

		triggered := make([]string, 0, len(result.Findings))
		for _, finding := range result.Findings {
			if !finding.Triggered {
				continue
			}
			triggered = append(triggered, finding.ID)
			if isPhish {
				phishHits[finding.ID]++
			} else {
				legitHits[finding.ID]++
			}
		}

		predicted := result.Score >= cfg.ThresholdPhishing
		if predicted != isPhish {
			strictErrors = append(strictErrors, errorRow{url: row.url, label: row.label, score: result.Score, features: strings.Join(triggered, " ")})
		}
	}

	report.Metrics.Strict.fill()
	report.Metrics.Lenient.fill()
	report.BySlice = flattenSlices(slicesIdx)
	report.ByFeature = featureRows(featureIDs, phishHits, legitHits, mainPhish)
	return report, strictErrors
}

// loadConfig returns the default config or the file at path.
func loadConfig(path string) (engine.Config, error) {
	if path == "" {
		return engine.DefaultConfig()
	}
	return engine.LoadConfig(path)
}

// readDataset parses the dataset CSV and keeps rows for the selected split.
func readDataset(data []byte, split string) ([]record, error) {
	r := csv.NewReader(strings.NewReader(string(data)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("baca header dataset: %w", err)
	}
	cols := map[string]int{}
	for i, name := range header {
		cols[strings.TrimPrefix(strings.ToLower(strings.TrimSpace(name)), "\ufeff")] = i
	}
	for _, name := range []string{"url", "label", "source", "synthetic", "split"} {
		if _, ok := cols[name]; !ok {
			return nil, fmt.Errorf("dataset tidak punya kolom %q", name)
		}
	}

	var rows []record
	for line := 2; ; line++ {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("baca dataset baris %d: %w", line, err)
		}
		if len(row) <= max(cols["url"], max(cols["label"], max(cols["source"], max(cols["synthetic"], cols["split"])))) {
			continue
		}
		if split != "all" && strings.TrimSpace(row[cols["split"]]) != split {
			continue
		}
		label := strings.TrimSpace(row[cols["label"]])
		if label != "phishing" && label != "legit" {
			return nil, fmt.Errorf("dataset baris %d: label %q bukan phishing/legit", line, label)
		}
		synthetic, err := strconv.ParseBool(strings.TrimSpace(row[cols["synthetic"]]))
		if err != nil {
			return nil, fmt.Errorf("dataset baris %d: synthetic %q bukan boolean", line, row[cols["synthetic"]])
		}
		rows = append(rows, record{
			url:       strings.TrimSpace(row[cols["url"]]),
			label:     label,
			source:    strings.TrimSpace(row[cols["source"]]),
			split:     strings.TrimSpace(row[cols["split"]]),
			synthetic: synthetic,
		})
	}
	return rows, nil
}

// addConfusion updates one table using a score threshold.
func addConfusion(c *Confusion, label string, score, threshold int) {
	predicted := score >= threshold
	switch {
	case label == "phishing" && predicted:
		c.TP++
	case label == "phishing":
		c.FN++
	case predicted:
		c.FP++
	default:
		c.TN++
	}
}

// fill derives accuracy, precision, recall, F1, and FPR from the counts.
func (m *Metric) fill() {
	total := m.TP + m.FP + m.TN + m.FN
	m.Accuracy = ratio(m.TP+m.TN, total)
	m.Precision = ratio(m.TP, m.TP+m.FP)
	m.Recall = ratio(m.TP, m.TP+m.FN)
	m.FPR = ratio(m.FP, m.FP+m.TN)
	if m.Precision+m.Recall > 0 {
		m.F1 = round(2 * m.Precision * m.Recall / (m.Precision + m.Recall))
	}
	m.CI = Intervals{
		Precision: wilsonInterval(m.TP, m.TP+m.FP),
		Recall:    wilsonInterval(m.TP, m.TP+m.FN),
		FPR:       wilsonInterval(m.FP, m.FP+m.TN),
	}
}

// ratio divides and rounds, returning 0 on an empty denominator.
func ratio(num, den int) float64 {
	if den == 0 {
		return 0
	}
	return round(float64(num) / float64(den))
}

// round keeps four decimals so the JSON stays stable.
func round(v float64) float64 {
	return math.Round(v*10000) / 10000
}

// bin maps a 0..100 score into the ten histogram buckets.
func bin(score int) int {
	return min(score/10, 9)
}

// flattenSlices turns the slice map into a sorted slice.
func flattenSlices(index map[sliceKey]*SliceRow) []SliceRow {
	out := make([]SliceRow, 0, len(index))
	for _, slice := range index {
		out = append(out, *slice)
	}
	slices.SortFunc(out, func(a, b SliceRow) int {
		if a.Source != b.Source {
			return strings.Compare(a.Source, b.Source)
		}
		if a.Synthetic == b.Synthetic {
			return 0
		}
		if !a.Synthetic {
			return -1
		}
		return 1
	})
	return out
}

// featureRows computes precision and coverage per feature over the main rows.
func featureRows(ids []string, phishHits, legitHits map[string]int, mainPhish int) []FeatureRow {
	out := make([]FeatureRow, 0, len(ids))
	for _, id := range ids {
		out = append(out, FeatureRow{
			ID:        id,
			Phishing:  phishHits[id],
			Legit:     legitHits[id],
			Precision: ratio(phishHits[id], phishHits[id]+legitHits[id]),
			Coverage:  ratio(phishHits[id], mainPhish),
		})
	}
	return out
}

// writeReport writes the indented report JSON under data/eval.
func writeReport(opts Options, report Report) error {
	dir := opts.OutDir
	if dir == "" {
		dir = filepath.Join("data", "eval")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("buat folder %q: %w", dir, err)
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("encode report: %w", err)
	}
	path := filepath.Join(dir, opts.Name+".json")
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("tulis %q: %w", path, err)
	}
	return nil
}

// writeErrors writes the strict FP/FN list; callers must gate it on tune or --final.
func writeErrors(opts Options, rows []errorRow) error {
	dir := opts.OutDir
	if dir == "" {
		dir = filepath.Join("data", "eval")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("buat folder %q: %w", dir, err)
	}
	path := filepath.Join(dir, opts.Name+".errors.csv")
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("tulis %q: %w", path, err)
	}
	defer file.Close()

	w := csv.NewWriter(file)
	_ = w.Write([]string{"url", "label", "score", "features"})
	for _, row := range rows {
		_ = w.Write([]string{row.url, row.label, strconv.Itoa(row.score), row.features})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return fmt.Errorf("tulis %q: %w", path, err)
	}
	return file.Close()
}

// printSummary writes the terminal tables.
func printSummary(w io.Writer, report Report) {
	fmt.Fprintf(w, "eval    : %s (split=%s)\n", report.Name, report.Split)
	fmt.Fprintf(w, "dataset : sha256=%s\n", report.DatasetSHA256[:12])
	fmt.Fprintf(w, "unparseable: %d baris (dikeluarkan dari metrik)\n", report.Unparseable)

	fmt.Fprintln(w, "\nmetrik utama (positif=phishing):")
	rows := []struct {
		name string
		m    Metric
	}{{"strict", report.Metrics.Strict}, {"lenient", report.Metrics.Lenient}}
	fmt.Fprintln(w, "  mode     TP   FP   TN   FN   acc     prec    recall  f1      fpr")
	for _, row := range rows {
		fmt.Fprintf(w, "  %-8s %-4d %-4d %-4d %-4d %-7.4f %-7.4f %-7.4f %-7.4f %-7.4f\n",
			row.name, row.m.TP, row.m.FP, row.m.TN, row.m.FN, row.m.Accuracy, row.m.Precision, row.m.Recall, row.m.F1, row.m.FPR)
	}

	fmt.Fprintln(w, "\ninterval Wilson 95% (perkiraan [bawah, atas]):")
	fmt.Fprintln(w, "  mode     precision             recall                fpr")
	for _, row := range rows {
		c := row.m.CI
		fmt.Fprintf(w, "  %-8s %.4f [%.4f, %.4f]  %.4f [%.4f, %.4f]  %.4f [%.4f, %.4f]\n",
			row.name,
			c.Precision.Estimate, c.Precision.Low, c.Precision.High,
			c.Recall.Estimate, c.Recall.Low, c.Recall.High,
			c.FPR.Estimate, c.FPR.Low, c.FPR.High)
	}

	fmt.Fprintln(w, "\nby_slice (source, synthetic):")
	fmt.Fprintln(w, "  source           synth  rows  strict(TP/FP/TN/FN)   lenient(TP/FP/TN/FN)")
	for _, s := range report.BySlice {
		fmt.Fprintf(w, "  %-16s %-6t %-5d %d/%d/%d/%d%-11s %d/%d/%d/%d\n",
			s.Source, s.Synthetic, s.Rows, s.Strict.TP, s.Strict.FP, s.Strict.TN, s.Strict.FN, "",
			s.Lenient.TP, s.Lenient.FP, s.Lenient.TN, s.Lenient.FN)
	}

	fmt.Fprintln(w, "\nby_feature:")
	fmt.Fprintln(w, "  fitur  phishing  legit  precision  coverage")
	for _, f := range report.ByFeature {
		fmt.Fprintf(w, "  %-6s %-9d %-6d %-10.4f %.4f\n", f.ID, f.Phishing, f.Legit, f.Precision, f.Coverage)
	}

	fmt.Fprintln(w, "\nscore_hist (bin 0-9 ... 90-100):")
	for _, label := range []string{"phishing", "legit"} {
		fmt.Fprintf(w, "  %-8s %v\n", label, report.ScoreHist[label])
	}
}

// sha256Hex returns the lowercase hex SHA-256 of data.
func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
