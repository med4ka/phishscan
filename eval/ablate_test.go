package eval

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAblationManual checks the per-feature deltas against hand-computed numbers.
// Fixture: 2 phishing (60,60) and 2 legit (0,10) strict; no-F08 leaves 50,50 so F1/recall drop 1.0 and F06-off leaves 30,60 so recall .5 F1 .6667.
func TestAblationManual(t *testing.T) {
	dir := t.TempDir()
	report, err := Ablate(AblationOptions{
		Dataset: "testdata/ablate.csv", Split: "tune", Name: "abl", OutDir: dir,
	}, os.Stdout)
	if err != nil {
		t.Fatalf("Ablate error = %v", err)
	}

	assertCounts(t, "full", report.Full.Confusion, 2, 0, 2, 0)
	if report.Full.F1 != 1 || report.Full.Recall != 1 || report.Full.FPR != 0 {
		t.Errorf("full metrics = %+v, want F1 1 recall 1 FPR 0", report.Full)
	}

	if len(report.Rows) != 9 {
		t.Fatalf("ablation rows = %d, want 9 (F01..F09)", len(report.Rows))
	}
	want := map[string]struct {
		tp, fp, tn, fn  int
		f1, recall, fpr float64
		df1, drec, dfpr float64
	}{
		"F01": {2, 0, 2, 0, 1, 1, 0, 0, 0, 0},
		"F06": {1, 0, 2, 1, 0.6667, 0.5, 0, -0.3333, -0.5, 0},
		"F07": {0, 0, 2, 2, 0, 0, 0, -1, -1, 0},
		"F08": {0, 0, 2, 2, 0, 0, 0, -1, -1, 0},
	}
	for _, row := range report.Rows {
		expected, ok := want[row.ID]
		if !ok {
			continue
		}
		assertCounts(t, row.ID, row.Metrics.Confusion, expected.tp, expected.fp, expected.tn, expected.fn)
		if row.Metrics.F1 != expected.f1 || row.Metrics.Recall != expected.recall || row.Metrics.FPR != expected.fpr {
			t.Errorf("%s metrics = F1 %v recall %v FPR %v, want %v/%v/%v",
				row.ID, row.Metrics.F1, row.Metrics.Recall, row.Metrics.FPR, expected.f1, expected.recall, expected.fpr)
		}
		if row.DeltaF1 != expected.df1 || row.DeltaRecall != expected.drec || row.DeltaFPR != expected.dfpr {
			t.Errorf("%s deltas = %v/%v/%v, want %v/%v/%v",
				row.ID, row.DeltaF1, row.DeltaRecall, row.DeltaFPR, expected.df1, expected.drec, expected.dfpr)
		}
	}

	path := filepath.Join(dir, "abl.ablation.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ablation JSON missing: %v", err)
	}
	var decoded AblationReport
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("ablation JSON unreadable: %v", err)
	}
	if code := string(data); !strings.Contains(code, `"delta_f1"`) {
		t.Errorf("ablation JSON lacks delta_f1")
	}
}

// TestAblationRejectsTestSplit keeps the contamination guard by refusing anything but tune.
func TestAblationRejectsTestSplit(t *testing.T) {
	for _, split := range []string{"test", "all", ""} {
		_, err := Ablate(AblationOptions{Dataset: "testdata/ablate.csv", Split: split, Name: "x", OutDir: t.TempDir()}, os.Stdout)
		if err == nil {
			t.Errorf("Ablate split=%q did not fail", split)
		}
	}
}

// TestAblationSkipsSynthetic keeps synthetic rows out of the ablation metrics.
func TestAblationSkipsSynthetic(t *testing.T) {
	report, err := Ablate(AblationOptions{Dataset: "testdata/ablate.csv", Split: "tune", Name: "abl2", OutDir: t.TempDir()}, os.Stdout)
	if err != nil {
		t.Fatal(err)
	}
	if total := report.Full.TP + report.Full.FP + report.Full.TN + report.Full.FN; total != 4 {
		t.Errorf("ablation scored %d rows, want 4 non-synthetic", total)
	}
}
