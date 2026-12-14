// Package tune searches feature weights and thresholds on the tune split only.
package tune

import (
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

// Options is one tune invocation.
type Options struct {
	Dataset    string
	Name       string
	Disable    []string
	MaxFPR     float64
	Folds      int
	Seed       uint64
	ConfigOut  string
	ReportOut  string
	BaseConfig string
}

// Grid bounds for the searched weights and thresholds.
const (
	weightStep = 5
	weightHigh = 60
	threshLow  = 5
	threshHigh = 95
	threshStep = 5
	restarts   = 20
	maxPasses  = 100
)

// tuneRow is one tune-split row before feature extraction.
type tuneRow struct {
	url   string
	label int // 1 = phishing, 0 = legit
}

// sample is one scored row with the indexes of its triggered features.
type sample struct {
	label     int
	triggered []int
}

// candidate is one complete weight and threshold assignment.
type candidate struct {
	weights    [10]int
	suspicious int
	phishing   int
}

// counts is one strict confusion table.
type counts struct {
	tp, fp, tn, fn int
}

// assessment is a candidate together with its objective value and metrics.
type assessment struct {
	cand     candidate
	feasible bool
	primary  float64
	metric   Metrics
}

// Metrics is one confusion table with its derived scores.
type Metrics struct {
	TP        int     `json:"tp"`
	FP        int     `json:"fp"`
	TN        int     `json:"tn"`
	FN        int     `json:"fn"`
	Accuracy  float64 `json:"accuracy"`
	Precision float64 `json:"precision"`
	Recall    float64 `json:"recall"`
	F1        float64 `json:"f1"`
	FPR       float64 `json:"fpr"`
}

// FoldResult is one cross-validation fold.
type FoldResult struct {
	Fold       int            `json:"fold"`
	TrainRows  int            `json:"train_rows"`
	ValRows    int            `json:"val_rows"`
	Weights    map[string]int `json:"weights"`
	Suspicious int            `json:"threshold_suspicious"`
	Phishing   int            `json:"threshold_phishing"`
	F1         float64        `json:"f1"`
	Recall     float64        `json:"recall"`
	FPR        float64        `json:"fpr"`
}

// CVSummary reports the mean and standard deviation across folds.
type CVSummary struct {
	F1Mean     float64 `json:"f1_mean"`
	F1Std      float64 `json:"f1_std"`
	RecallMean float64 `json:"recall_mean"`
	RecallStd  float64 `json:"recall_std"`
	FPRMean    float64 `json:"fpr_mean"`
	FPRStd     float64 `json:"fpr_std"`
}

// WeightRange reports the min and max of one weight across folds.
type WeightRange struct {
	ID  string `json:"id"`
	Min int    `json:"min"`
	Max int    `json:"max"`
}

// FinalResult is the search outcome on the whole tune split.
type FinalResult struct {
	Weights    map[string]int `json:"weights"`
	Suspicious int            `json:"threshold_suspicious"`
	Phishing   int            `json:"threshold_phishing"`
	Feasible   bool           `json:"feasible"`
	Baseline   Metrics        `json:"baseline"`
	Tuned      Metrics        `json:"tuned"`
}

// Report is written to data/eval/<name>.search.json.
type Report struct {
	Name          string        `json:"name"`
	Dataset       string        `json:"dataset"`
	DatasetSHA256 string        `json:"dataset_sha256"`
	Seed          uint64        `json:"seed"`
	MaxFPR        float64       `json:"max_fpr"`
	Folds         int           `json:"folds"`
	Restarts      int           `json:"restarts"`
	Disabled      []string      `json:"disabled"`
	TuneRows      int           `json:"tune_rows"`
	CV            []FoldResult  `json:"cv"`
	CVSummary     CVSummary     `json:"cv_summary"`
	WeightRange   []WeightRange `json:"weight_range"`
	Final         FinalResult   `json:"final"`
}

// Run loads the tune split, searches weights, and writes the config and report.
func Run(opts Options, w io.Writer) (Report, error) {
	if opts.Name == "" {
		return Report{}, errors.New("--name wajib diisi")
	}
	if opts.Folds < 2 {
		return Report{}, errors.New("--folds minimal 2")
	}
	if opts.MaxFPR < 0 || opts.MaxFPR > 1 {
		return Report{}, errors.New("--max-fpr harus 0..1")
	}

	rows, hash, err := loadRows(opts.Dataset, "tune")
	if err != nil {
		return Report{}, err
	}
	if len(rows) == 0 {
		return Report{}, fmt.Errorf("split tune di %q kosong", opts.Dataset)
	}

	base, err := baseConfig(opts.BaseConfig)
	if err != nil {
		return Report{}, err
	}
	disabled, searchable, err := disableFlags(opts.Disable)
	if err != nil {
		return Report{}, err
	}
	samples, err := precompute(rows, base)
	if err != nil {
		return Report{}, err
	}

	baseline := candidate{weights: weightArray(base.Weights), suspicious: base.ThresholdSuspicious, phishing: base.ThresholdPhishing}
	for i := 0; i < 9; i++ {
		if !searchable[i] {
			baseline.weights[i] = 0
		}
	}
	if slices.Contains(disabled, "F10") {
		baseline.weights[9] = 0
	}

	cv, summary, ranges := crossValidate(samples, baseline, searchable, opts.MaxFPR, opts.Folds, opts.Seed)
	final := searchAll(samples, baseline, searchable, opts.MaxFPR, opts.Seed)

	cfg := tunedConfig(base, final.cand, disabled)
	if err := cfg.Validate(); err != nil {
		return Report{}, fmt.Errorf("config hasil tuning tidak valid: %w", err)
	}

	report := Report{
		Name:          opts.Name,
		Dataset:       opts.Dataset,
		DatasetSHA256: hash,
		Seed:          opts.Seed,
		MaxFPR:        opts.MaxFPR,
		Folds:         opts.Folds,
		Restarts:      restarts,
		Disabled:      disabled,
		TuneRows:      len(samples),
		CV:            cv,
		CVSummary:     summary,
		WeightRange:   ranges,
		Final: FinalResult{
			Weights:    weightMap(final.cand),
			Suspicious: final.cand.suspicious,
			Phishing:   final.cand.phishing,
			Feasible:   final.feasible,
			Baseline:   metrics(evaluate(samples, baseline)),
			Tuned:      final.metric,
		},
	}

	if opts.ConfigOut != "" {
		if err := writeJSON(opts.ConfigOut, cfg); err != nil {
			return Report{}, err
		}
	}
	if opts.ReportOut != "" {
		if err := writeJSON(opts.ReportOut, report); err != nil {
			return Report{}, err
		}
	}
	printSummary(w, report)
	return report, nil
}

// baseConfig returns the embedded default or the file at path.
func baseConfig(path string) (engine.Config, error) {
	if path == "" {
		return engine.DefaultConfig()
	}
	return engine.LoadConfig(path)
}

// loadRows parses rows for split and panics unless split is tune.
func loadRows(path, split string) ([]tuneRow, string, error) {
	if split != "tune" {
		panic(fmt.Sprintf("tune hanya boleh membaca split \"tune\", bukan %q", split))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("baca dataset %q: %w", path, err)
	}
	r := csv.NewReader(strings.NewReader(string(data)))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, "", fmt.Errorf("baca header dataset: %w", err)
	}
	cols := map[string]int{}
	for i, name := range header {
		cols[strings.TrimPrefix(strings.ToLower(strings.TrimSpace(name)), "\ufeff")] = i
	}
	for _, name := range []string{"url", "label", "synthetic", "split"} {
		if _, ok := cols[name]; !ok {
			return nil, "", fmt.Errorf("dataset tidak punya kolom %q", name)
		}
	}

	var rows []tuneRow
	for line := 2; ; line++ {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("baca dataset baris %d: %w", line, err)
		}
		if len(row) <= max(cols["url"], max(cols["label"], max(cols["synthetic"], cols["split"]))) {
			continue
		}
		if strings.TrimSpace(row[cols["split"]]) != "tune" {
			continue
		}
		synthetic, err := strconv.ParseBool(strings.TrimSpace(row[cols["synthetic"]]))
		if err != nil {
			return nil, "", fmt.Errorf("dataset baris %d: synthetic %q bukan boolean", line, row[cols["synthetic"]])
		}
		if synthetic {
			continue
		}
		label := strings.TrimSpace(row[cols["label"]])
		switch label {
		case "phishing":
			rows = append(rows, tuneRow{url: strings.TrimSpace(row[cols["url"]]), label: 1})
		case "legit":
			rows = append(rows, tuneRow{url: strings.TrimSpace(row[cols["url"]]), label: 0})
		default:
			return nil, "", fmt.Errorf("dataset baris %d: label %q bukan phishing/legit", line, label)
		}
	}
	return rows, sha256Hex(data), nil
}

// disableFlags validates feature IDs and marks which weights may be searched.
func disableFlags(disable []string) ([]string, [9]bool, error) {
	known := map[string]bool{}
	for _, f := range engine.Features {
		known[f.ID] = true
	}
	var searchable [9]bool
	for i := range searchable {
		searchable[i] = true
	}
	var out []string
	seen := map[string]bool{}
	for _, raw := range disable {
		id := strings.ToUpper(strings.TrimSpace(raw))
		if id == "" {
			continue
		}
		if !known[id] {
			return nil, searchable, fmt.Errorf("fitur %q tidak dikenal", raw)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
		if n, err := strconv.Atoi(strings.TrimPrefix(id, "F")); err == nil && n >= 1 && n <= 9 {
			searchable[n-1] = false
		}
	}
	slices.Sort(out)
	return out, searchable, nil
}

// precompute runs every feature once per row and records its triggered indexes.
func precompute(rows []tuneRow, cfg engine.Config) ([]sample, error) {
	cfg.Disabled = nil
	index := map[string]int{}
	for _, f := range engine.Features {
		n, err := strconv.Atoi(strings.TrimPrefix(f.ID, "F"))
		if err != nil {
			return nil, fmt.Errorf("ID fitur %q tidak valid", f.ID)
		}
		index[f.ID] = n - 1
	}
	out := make([]sample, 0, len(rows))
	for _, row := range rows {
		result, err := engine.Analyze(row.url, cfg)
		if err != nil {
			return nil, fmt.Errorf("skor %q: %w", row.url, err)
		}
		s := sample{label: row.label}
		for _, f := range result.Findings {
			if f.Triggered {
				s.triggered = append(s.triggered, index[f.ID])
			}
		}
		out = append(out, s)
	}
	return out, nil
}

// scoreFor sums the triggered weights and clamps the total into 0..100.
func scoreFor(s sample, w [10]int) int {
	total := 0
	for _, i := range s.triggered {
		total += w[i]
	}
	if total > 100 {
		return 100
	}
	return total
}

// evaluate computes the strict confusion table of one candidate.
func evaluate(samples []sample, c candidate) counts {
	var out counts
	for _, s := range samples {
		flagged := scoreFor(s, c.weights) >= c.phishing
		switch {
		case s.label == 1 && flagged:
			out.tp++
		case s.label == 1:
			out.fn++
		case flagged:
			out.fp++
		default:
			out.tn++
		}
	}
	return out
}

// metrics derives the reported scores from a confusion table.
func metrics(c counts) Metrics {
	m := Metrics{TP: c.tp, FP: c.fp, TN: c.tn, FN: c.fn}
	m.Accuracy = ratio(c.tp+c.tn, c.tp+c.fp+c.tn+c.fn)
	m.Precision = ratio(c.tp, c.tp+c.fp)
	m.Recall = ratio(c.tp, c.tp+c.fn)
	m.FPR = ratio(c.fp, c.fp+c.tn)
	if m.Precision+m.Recall > 0 {
		m.F1 = round(2 * m.Precision * m.Recall / (m.Precision + m.Recall))
	}
	return m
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

// assess turns a candidate into its objective value and metrics.
func assess(samples []sample, c candidate, maxFPR float64) assessment {
	m := metrics(evaluate(samples, c))
	a := assessment{cand: c, feasible: m.FPR <= maxFPR, metric: m}
	if a.feasible {
		a.primary = m.F1
	} else {
		a.primary = m.Recall - 5*(m.FPR-maxFPR)
	}
	return a
}

// better reports whether a outranks b by objective, then by the stable tie-breaks.
func better(a, b assessment) bool {
	if a.feasible != b.feasible {
		return a.feasible
	}
	if a.primary != b.primary {
		return a.primary > b.primary
	}
	if na, nb := nonZero(a.cand), nonZero(b.cand); na != nb {
		return na < nb
	}
	if sa, sb := totalWeight(a.cand), totalWeight(b.cand); sa != sb {
		return sa < sb
	}
	return lexLess(a.cand, b.cand)
}

// nonZero counts the weights that are not zero.
func nonZero(c candidate) int {
	n := 0
	for _, w := range c.weights {
		if w != 0 {
			n++
		}
	}
	return n
}

// totalWeight sums every weight of a candidate.
func totalWeight(c candidate) int {
	total := 0
	for _, w := range c.weights {
		total += w
	}
	return total
}

// lexLess orders candidates lexicographically over weights then thresholds.
func lexLess(a, b candidate) bool {
	for i := range a.weights {
		if a.weights[i] != b.weights[i] {
			return a.weights[i] < b.weights[i]
		}
	}
	if a.suspicious != b.suspicious {
		return a.suspicious < b.suspicious
	}
	return a.phishing < b.phishing
}

// ascend runs coordinate ascent from one start and returns the best candidate seen.
func ascend(samples []sample, start candidate, searchable [9]bool, maxFPR float64) assessment {
	best := assess(samples, start, maxFPR)
	for pass := 0; pass < maxPasses; pass++ {
		improved := false
		for i := 0; i < 9; i++ {
			if !searchable[i] {
				continue
			}
			base := best.cand
			for w := 0; w <= weightHigh; w += weightStep {
				try := base
				try.weights[i] = w
				if a := assess(samples, try, maxFPR); better(a, best) {
					best = a
					improved = true
				}
			}
		}
		base := best.cand
		for v := threshLow; v < base.phishing; v += threshStep {
			try := base
			try.suspicious = v
			if a := assess(samples, try, maxFPR); better(a, best) {
				best = a
				improved = true
			}
		}
		base = best.cand
		for v := base.suspicious + threshStep; v <= threshHigh; v += threshStep {
			try := base
			try.phishing = v
			if a := assess(samples, try, maxFPR); better(a, best) {
				best = a
				improved = true
			}
		}
		if !improved {
			break
		}
	}
	return best
}

// randomStart draws a valid candidate from the seeded generator.
func randomStart(rng *rand.Rand, baseline candidate, searchable [9]bool) candidate {
	c := candidate{weights: baseline.weights}
	for i := 0; i < 9; i++ {
		if searchable[i] {
			c.weights[i] = rng.IntN(weightHigh/weightStep+1) * weightStep
		} else {
			c.weights[i] = 0
		}
	}
	steps := (threshHigh-threshLow)/threshStep + 1
	si := rng.IntN(steps - 1)
	pi := si + 1 + rng.IntN(steps-1-si)
	c.suspicious = threshLow + si*threshStep
	c.phishing = threshLow + pi*threshStep
	return c
}

// searchAll runs the seeded restarts and returns the best candidate.
func searchAll(samples []sample, baseline candidate, searchable [9]bool, maxFPR float64, seed uint64) assessment {
	rng := rand.New(rand.NewPCG(seed, seed))
	best := assess(samples, baseline, maxFPR)
	for i := 0; i < restarts; i++ {
		if a := ascend(samples, randomStart(rng, baseline, searchable), searchable, maxFPR); better(a, best) {
			best = a
		}
	}
	return best
}

// assignFolds splits each label round-robin into k folds to keep them balanced.
func assignFolds(samples []sample, k int, rng *rand.Rand) []int {
	var phish, legit []int
	for i, s := range samples {
		if s.label == 1 {
			phish = append(phish, i)
		} else {
			legit = append(legit, i)
		}
	}
	rng.Shuffle(len(phish), func(i, j int) { phish[i], phish[j] = phish[j], phish[i] })
	rng.Shuffle(len(legit), func(i, j int) { legit[i], legit[j] = legit[j], legit[i] })
	foldOf := make([]int, len(samples))
	for pos, idx := range phish {
		foldOf[idx] = pos % k
	}
	for pos, idx := range legit {
		foldOf[idx] = pos % k
	}
	return foldOf
}

// crossValidate searches each fold and summarises the held-out metrics.
func crossValidate(samples []sample, baseline candidate, searchable [9]bool, maxFPR float64, k int, seed uint64) ([]FoldResult, CVSummary, []WeightRange) {
	rng := rand.New(rand.NewPCG(seed, seed+1))
	foldOf := assignFolds(samples, k, rng)
	folds := make([]FoldResult, k)
	for f := 0; f < k; f++ {
		var train, val []sample
		for i, s := range samples {
			if foldOf[i] == f {
				val = append(val, s)
			} else {
				train = append(train, s)
			}
		}
		best := searchAll(train, baseline, searchable, maxFPR, seed+uint64(f+1))
		m := metrics(evaluate(val, best.cand))
		folds[f] = FoldResult{
			Fold:       f + 1,
			TrainRows:  len(train),
			ValRows:    len(val),
			Weights:    weightMap(best.cand),
			Suspicious: best.cand.suspicious,
			Phishing:   best.cand.phishing,
			F1:         m.F1,
			Recall:     m.Recall,
			FPR:        m.FPR,
		}
	}
	return folds, summarize(folds), weightRanges(folds)
}

// summarize computes the mean and population standard deviation across folds.
func summarize(folds []FoldResult) CVSummary {
	var out CVSummary
	var f1, recall, fpr []float64
	for _, f := range folds {
		f1 = append(f1, f.F1)
		recall = append(recall, f.Recall)
		fpr = append(fpr, f.FPR)
	}
	out.F1Mean, out.F1Std = meanStd(f1)
	out.RecallMean, out.RecallStd = meanStd(recall)
	out.FPRMean, out.FPRStd = meanStd(fpr)
	return out
}

// meanStd returns the mean and population standard deviation of xs.
func meanStd(xs []float64) (float64, float64) {
	if len(xs) == 0 {
		return 0, 0
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	mean := sum / float64(len(xs))
	variance := 0.0
	for _, x := range xs {
		variance += (x - mean) * (x - mean)
	}
	variance /= float64(len(xs))
	return round(mean), round(math.Sqrt(variance))
}

// weightRanges reports the min and max of each searched weight across folds.
func weightRanges(folds []FoldResult) []WeightRange {
	out := make([]WeightRange, 0, 9)
	for _, id := range featureIDs()[:9] {
		r := WeightRange{ID: id, Min: math.MaxInt, Max: math.MinInt}
		for _, f := range folds {
			w := f.Weights[id]
			r.Min = min(r.Min, w)
			r.Max = max(r.Max, w)
		}
		out = append(out, r)
	}
	return out
}

// featureIDs returns the registered feature IDs in registry order.
func featureIDs() []string {
	ids := make([]string, len(engine.Features))
	for i, f := range engine.Features {
		ids[i] = f.ID
	}
	return ids
}

// weightArray converts a weight map into the fixed 10-slot array.
func weightArray(weights map[string]int) [10]int {
	var out [10]int
	for i, id := range featureIDs() {
		out[i] = weights[id]
	}
	return out
}

// weightMap converts a candidate into an ID-keyed map.
func weightMap(c candidate) map[string]int {
	out := map[string]int{}
	for i, id := range featureIDs() {
		out[id] = c.weights[i]
	}
	return out
}

// tunedConfig builds the version 2 config from the search result.
func tunedConfig(base engine.Config, c candidate, disabled []string) engine.Config {
	cfg := base
	weights := make(map[string]int, len(base.Weights))
	for id, w := range base.Weights {
		weights[id] = w
	}
	for i, id := range featureIDs() {
		weights[id] = c.weights[i]
	}
	cfg.Weights = weights
	cfg.Version = 2
	cfg.ThresholdSuspicious = c.suspicious
	cfg.ThresholdPhishing = c.phishing
	cfg.Disabled = append([]string{}, disabled...)
	return cfg
}

// writeJSON writes v as indented JSON with a trailing newline.
func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %q: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("buat folder %q: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("tulis %q: %w", path, err)
	}
	return nil
}

// printSummary writes the CV, final weights, and metrics to the terminal.
func printSummary(w io.Writer, report Report) {
	fmt.Fprintf(w, "tune    : %s\n", report.Name)
	fmt.Fprintf(w, "dataset : sha256=%s tune_rows=%d\n", report.DatasetSHA256[:12], report.TuneRows)
	fmt.Fprintf(w, "seed=%d folds=%d restarts=%d max_fpr=%.4f disabled=%v\n",
		report.Seed, report.Folds, report.Restarts, report.MaxFPR, report.Disabled)

	fmt.Fprintln(w, "\nCV (strict):")
	fmt.Fprintln(w, "  fold  train  val   F1      recall  FPR     thr_s  thr_p  bobot F01..F09")
	for _, f := range report.CV {
		weights := make([]string, 0, 9)
		for _, id := range featureIDs()[:9] {
			weights = append(weights, strconv.Itoa(f.Weights[id]))
		}
		fmt.Fprintf(w, "  %-4d  %-5d  %-4d  %-7.4f %-7.4f %-7.4f %-6d %-6d %s\n",
			f.Fold, f.TrainRows, f.ValRows, f.F1, f.Recall, f.FPR, f.Suspicious, f.Phishing, strings.Join(weights, ","))
	}
	fmt.Fprintf(w, "CV rata-rata: F1 %.4f +- %.4f  recall %.4f +- %.4f  FPR %.4f +- %.4f\n",
		report.CVSummary.F1Mean, report.CVSummary.F1Std,
		report.CVSummary.RecallMean, report.CVSummary.RecallStd,
		report.CVSummary.FPRMean, report.CVSummary.FPRStd)

	fmt.Fprintln(w, "\nbobot final dan rentang CV:")
	for _, r := range report.WeightRange {
		fmt.Fprintf(w, "  %s  final=%-3d cv=%d..%d\n", r.ID, report.Final.Weights[r.ID], r.Min, r.Max)
	}
	fmt.Fprintf(w, "  F10 final=%d (tidak dicari)\n", report.Final.Weights["F10"])
	fmt.Fprintf(w, "threshold: suspicious=%d phishing=%d feasible=%t\n",
		report.Final.Suspicious, report.Final.Phishing, report.Final.Feasible)

	fmt.Fprintln(w, "\nmetrik tune (baseline -> tuned, strict):")
	fmt.Fprintln(w, "  config    TP   FP   TN   FN   prec    recall  f1      fpr")
	for _, row := range []struct {
		name string
		m    Metrics
	}{{"baseline", report.Final.Baseline}, {"tuned", report.Final.Tuned}} {
		fmt.Fprintf(w, "  %-9s %-4d %-4d %-4d %-4d %-7.4f %-7.4f %-7.4f %-7.4f\n",
			row.name, row.m.TP, row.m.FP, row.m.TN, row.m.FN, row.m.Precision, row.m.Recall, row.m.F1, row.m.FPR)
	}
}

// sha256Hex returns the lowercase hex SHA-256 of data.
func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
