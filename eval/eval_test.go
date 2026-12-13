package eval

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMetricsManual checks the two confusion tables against numbers worked out by hand.
// Rows: 5 phishing (60,60,40,45,0) and 5 legit (0,0,10,30,50); strict=FN at 40/45/0, lenient misses only 0.
func TestMetricsManual(t *testing.T) {
	report, _ := run(t, Options{Dataset: "testdata/metrics.csv", Split: "tune", Name: "manual"})

	strict := report.Metrics.Strict
	assertCounts(t, "strict", strict.Confusion, 2, 0, 5, 3)
	if strict.Accuracy != 0.7 || strict.Precision != 1 || strict.Recall != 0.4 || strict.F1 != 0.5714 || strict.FPR != 0 {
		t.Errorf("strict metrics = %+v, want acc .7 prec 1 rec .4 f1 .5714 fpr 0", strict)
	}

	lenient := report.Metrics.Lenient
	assertCounts(t, "lenient", lenient.Confusion, 4, 2, 3, 1)
	if lenient.Accuracy != 0.7 || lenient.Precision != 0.6667 || lenient.Recall != 0.8 || lenient.F1 != 0.7273 || lenient.FPR != 0.4 {
		t.Errorf("lenient metrics = %+v, want acc .7 prec .6667 rec .8 f1 .7273 fpr .4", lenient)
	}
}

// TestSyntheticExcluded compares the headline metrics with and without synthetic rows.
func TestSyntheticExcluded(t *testing.T) {
	report, _ := run(t, Options{Dataset: "testdata/metrics.csv", Split: "tune", Name: "no-synth"})
	if report.Metrics.Strict.TP != 2 {
		t.Errorf("synthetic rows leaked into main metrics: TP = %d, want 2", report.Metrics.Strict.TP)
	}

	withSynth, _ := run(t, Options{Dataset: "testdata/metrics.csv", Split: "tune", Name: "with-synth", IncludeSynthetic: true})
	assertCounts(t, "strict+synthetic", withSynth.Metrics.Strict.Confusion, 3, 0, 6, 3)
	assertCounts(t, "lenient+synthetic", withSynth.Metrics.Lenient.Confusion, 5, 2, 4, 1)
}

// TestBySliceAlwaysReported keeps every (source, synthetic) slice in the report.
func TestBySliceAlwaysReported(t *testing.T) {
	report, _ := run(t, Options{Dataset: "testdata/metrics.csv", Split: "tune", Name: "slices"})
	if len(report.BySlice) != 3 {
		t.Fatalf("by_slice = %d rows, want 3: %+v", len(report.BySlice), report.BySlice)
	}
	for _, slice := range report.BySlice {
		switch {
		case slice.Source == "src" && !slice.Synthetic:
			assertCounts(t, "src strict", slice.Strict, 2, 0, 5, 3)
			assertCounts(t, "src lenient", slice.Lenient, 4, 2, 3, 1)
		case slice.Source == "manual-synthetic" && slice.Synthetic:
			assertCounts(t, "synthetic phish strict", slice.Strict, 1, 0, 0, 0)
		case slice.Source == "manual" && slice.Synthetic:
			assertCounts(t, "synthetic legit strict", slice.Strict, 0, 0, 1, 0)
		default:
			t.Errorf("unexpected slice %+v", slice)
		}
	}
}

// TestByFeature covers the per-feature phishing/legit hit counts and derived precision.
func TestByFeature(t *testing.T) {
	report, _ := run(t, Options{Dataset: "testdata/metrics.csv", Split: "tune", Name: "features"})
	want := map[string][2]int{
		"F01": {1, 0}, "F02": {1, 0}, "F03": {0, 0}, "F04": {4, 2}, "F05": {1, 0},
		"F06": {1, 1}, "F07": {2, 2}, "F08": {4, 2}, "F09": {0, 0}, "F10": {0, 0},
	}
	if len(report.ByFeature) != len(want) {
		t.Fatalf("by_feature = %d rows, want 10", len(report.ByFeature))
	}
	for _, f := range report.ByFeature {
		expected, ok := want[f.ID]
		if !ok {
			t.Errorf("unexpected feature %q", f.ID)
			continue
		}
		if f.Phishing != expected[0] || f.Legit != expected[1] {
			t.Errorf("%s hits = %d/%d, want %d/%d", f.ID, f.Phishing, f.Legit, expected[0], expected[1])
		}
		wantPrecision := 0.0
		if f.Phishing+f.Legit > 0 {
			wantPrecision = math.Round(float64(f.Phishing)/float64(f.Phishing+f.Legit)*10000) / 10000
		}
		if math.Abs(f.Precision-wantPrecision) > 1e-9 {
			t.Errorf("%s precision = %v, want %v", f.ID, f.Precision, wantPrecision)
		}
		if math.Abs(f.Coverage-float64(f.Phishing)/5) > 1e-9 {
			t.Errorf("%s coverage = %v, want %v", f.ID, f.Coverage, float64(f.Phishing)/5)
		}
	}
}

// TestScoreHist checks the ten-bin histograms per class.
func TestScoreHist(t *testing.T) {
	report, _ := run(t, Options{Dataset: "testdata/metrics.csv", Split: "tune", Name: "hist"})
	want := map[string][]int{
		"phishing": {1, 0, 0, 0, 2, 0, 2, 0, 0, 0},
		"legit":    {2, 1, 0, 1, 0, 1, 0, 0, 0, 0},
	}
	for label, buckets := range want {
		got := report.ScoreHist[label]
		if len(got) != 10 {
			t.Fatalf("%s histogram has %d bins, want 10", label, len(got))
		}
		for i := range buckets {
			if got[i] != buckets[i] {
				t.Errorf("%s bin %d = %d, want %d (full %v)", label, i, got[i], buckets[i], got)
			}
		}
	}
}

// TestUnparseableExcluded counts rows with a Parse error and keeps them out of metrics.
func TestUnparseableExcluded(t *testing.T) {
	report, _ := run(t, Options{Dataset: "testdata/unparseable.csv", Split: "tune", Name: "unparseable"})
	if report.Unparseable != 2 {
		t.Fatalf("unparseable = %d, want 2", report.Unparseable)
	}
	if total := report.Metrics.Strict.TP + report.Metrics.Strict.FP + report.Metrics.Strict.TN + report.Metrics.Strict.FN; total != 2 {
		t.Errorf("metric rows = %d, want 2", total)
	}
}

// TestZeroDivision keeps metrics finite when a class is missing.
func TestZeroDivision(t *testing.T) {
	onlyPhish, _ := run(t, Options{Dataset: "testdata/only-phish.csv", Split: "tune", Name: "phish-only"})
	assertFinite(t, "only-phish strict", onlyPhish.Metrics.Strict)
	assertCounts(t, "only-phish strict", onlyPhish.Metrics.Strict.Confusion, 1, 0, 0, 1)

	onlyLegit, _ := run(t, Options{Dataset: "testdata/only-legit.csv", Split: "tune", Name: "legit-only"})
	assertFinite(t, "only-legit lenient", onlyLegit.Metrics.Lenient)
	assertCounts(t, "only-legit lenient", onlyLegit.Metrics.Lenient.Confusion, 0, 0, 2, 0)
}

// TestErrorFileContaminationGuard writes the error list only on tune or with --final.
func TestErrorFileContaminationGuard(t *testing.T) {
	dir := t.TempDir()
	opts := Options{Dataset: "testdata/split-test.csv", Split: "test", Name: "guard", OutDir: dir}
	run(t, opts)
	if _, err := os.Stat(filepath.Join(dir, "guard.errors.csv")); !os.IsNotExist(err) {
		t.Fatalf("test split without --final wrote errors.csv (err=%v)", err)
	}

	opts.Final = true
	report, _ := run(t, opts)
	errorsPath := filepath.Join(dir, "guard.errors.csv")
	data, err := os.ReadFile(errorsPath)
	if err != nil {
		t.Fatalf("final test split did not write errors.csv: %v", err)
	}
	if !strings.HasPrefix(string(data), "url,label,score,features") {
		t.Errorf("errors.csv header = %q", strings.SplitN(string(data), "\n", 2)[0])
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 2 {
		t.Errorf("errors.csv has %d rows, want 1 FP/FN: %v", len(rows)-1, rows)
	}
	if !strings.Contains(rows[1], "google.com@evil.com") {
		t.Errorf("errors.csv missed the strict FN: %v", rows)
	}
	if report.Metrics.Strict.FN != 1 {
		t.Errorf("strict FN = %d, want 1", report.Metrics.Strict.FN)
	}
}

// TestTuneWritesErrors confirms the tune split writes its error list by default.
func TestTuneWritesErrors(t *testing.T) {
	dir := t.TempDir()
	run(t, Options{Dataset: "testdata/metrics.csv", Split: "tune", Name: "tune-errors", OutDir: dir})
	if _, err := os.Stat(filepath.Join(dir, "tune-errors.errors.csv")); err != nil {
		t.Fatalf("tune split did not write errors.csv: %v", err)
	}
}

// TestReportWritten checks the report JSON carries the dataset hash and full config.
func TestReportWritten(t *testing.T) {
	dir := t.TempDir()
	report, _ := run(t, Options{Dataset: "testdata/metrics.csv", Split: "tune", Name: "report", OutDir: dir})
	if len(report.DatasetSHA256) != 64 {
		t.Errorf("dataset hash = %q, want 64 hex chars", report.DatasetSHA256)
	}
	if report.Config.Version == 0 || report.Config.ThresholdPhishing != 60 {
		t.Errorf("config not captured: %+v", report.Config)
	}
	if _, err := os.Stat(filepath.Join(dir, "report.json")); err != nil {
		t.Fatalf("report JSON missing: %v", err)
	}
}

// run executes Run with a temp out dir unless the caller set one.
func run(t *testing.T, opts Options) (Report, string) {
	t.Helper()
	if opts.OutDir == "" {
		opts.OutDir = t.TempDir()
	}
	var out strings.Builder
	report, err := Run(opts, &out)
	if err != nil {
		t.Fatalf("Run(%s) error = %v", opts.Name, err)
	}
	return report, out.String()
}

// assertCounts compares one confusion table against manual numbers.
func assertCounts(t *testing.T, name string, got Confusion, tp, fp, tn, fn int) {
	t.Helper()
	if got.TP != tp || got.FP != fp || got.TN != tn || got.FN != fn {
		t.Errorf("%s = TP%d FP%d TN%d FN%d, want TP%d FP%d TN%d FN%d", name, got.TP, got.FP, got.TN, got.FN, tp, fp, tn, fn)
	}
}

// assertFinite rejects NaN or Inf metrics after a zero denominator.
func assertFinite(t *testing.T, name string, m Metric) {
	t.Helper()
	for _, v := range []float64{m.Accuracy, m.Precision, m.Recall, m.F1, m.FPR} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Errorf("%s has non-finite metric %v", name, v)
		}
	}
}
