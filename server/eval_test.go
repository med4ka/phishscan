package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/med4ka/phishscan/engine"
	"github.com/med4ka/phishscan/eval"
)

// writeEvalRun writes one eval report plus its errors and related files.
func writeEvalRun(t *testing.T, dir, name, split string, errorRows int) {
	t.Helper()
	writeEvalRunConfig(t, dir, name, split, errorRows, testConfig(t))
}

// writeEvalRunConfig writes one eval report using cfg as the recorded config.
func writeEvalRunConfig(t *testing.T, dir, name, split string, errorRows int, cfg engine.Config) {
	t.Helper()
	report := eval.Report{
		Name:          name,
		Split:         split,
		DatasetSHA256: "abc123",
		Config:        cfg,
		Metrics: eval.Metrics{
			Strict:  eval.Metric{Confusion: eval.Confusion{TP: 1, FP: 2, TN: 3, FN: 4}, F1: 0.5},
			Lenient: eval.Metric{Confusion: eval.Confusion{TP: 5, FP: 6, TN: 7, FN: 8}, F1: 0.6},
		},
		BySlice:     []eval.SliceRow{{Source: "src", Rows: 10}},
		Unparseable: 2,
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent() error = %v", err)
	}
	base := filepath.Join(dir, "eval", name)
	if err := os.WriteFile(base+".json", data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	var csv strings.Builder
	csv.WriteString("url,label,score,features\n")
	for i := 0; i < errorRows; i++ {
		fmt.Fprintf(&csv, "http://contoh%d.example/login,phishing,5,F04\n", i)
	}
	if err := os.WriteFile(base+".errors.csv", []byte(csv.String()), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	for _, suffix := range []string{".search.json", ".ablation.json"} {
		if err := os.WriteFile(base+suffix, []byte(`{"name":"`+name+`"}`), 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
	}
}

// fetchRuns decodes the eval run list.
func fetchRuns(t *testing.T, s *Server) []runSummary {
	t.Helper()
	rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/eval/runs", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var runs []runSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &runs); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	return runs
}

// TestEvalRunList checks the run list skips search, ablation, and error files.
func TestEvalRunList(t *testing.T) {
	t.Parallel()

	s, dir := newTestServerAt(t, t.TempDir())
	writeEvalRun(t, dir, "tune-run", "tune", 3)
	writeEvalRun(t, dir, "test-run", "test", 3)

	runs := fetchRuns(t, s)
	if len(runs) != 2 {
		t.Fatalf("jumlah run = %d, ingin 2: %+v", len(runs), runs)
	}
	for _, run := range runs {
		if strings.Contains(run.Name, "search") || strings.Contains(run.Name, "ablation") {
			t.Errorf("file terkait ikut terdaftar: %s", run.Name)
		}
		if run.ConfigName != "final-v2" {
			t.Errorf("config_name = %q, ingin final-v2", run.ConfigName)
		}
		if !run.HasSearch || !run.HasAblation {
			t.Errorf("flag search/ablation salah: %+v", run)
		}
		if run.Strict.TP != 1 || run.Lenient.TP != 5 || run.Unparseable != 2 {
			t.Errorf("ringkasan metrik salah: %+v", run)
		}
	}
}

// TestEvalRunDetail checks one full run and the related search/ablation endpoints.
func TestEvalRunDetail(t *testing.T) {
	t.Parallel()

	s, dir := newTestServerAt(t, t.TempDir())
	writeEvalRun(t, dir, "tune-run", "tune", 3)

	if rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/eval/runs/tune-run", nil)); rec.Code != http.StatusOK {
		t.Errorf("detail status = %d", rec.Code)
	}
	if rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/eval/search/tune-run", nil)); rec.Code != http.StatusOK {
		t.Errorf("search status = %d", rec.Code)
	}
	if rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/eval/ablation/tune-run", nil)); rec.Code != http.StatusOK {
		t.Errorf("ablation status = %d", rec.Code)
	}
	if rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/eval/search/tidak-ada", nil)); rec.Code != http.StatusNotFound {
		t.Errorf("search hilang status = %d, ingin 404", rec.Code)
	}
	if rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/eval/runs/tidak-ada", nil)); rec.Code != http.StatusNotFound {
		t.Errorf("run hilang status = %d, ingin 404", rec.Code)
	}
}

// TestEvalErrorsGate checks tune errors are capped at 200 rows and test errors are refused.
func TestEvalErrorsGate(t *testing.T) {
	t.Parallel()

	s, dir := newTestServerAt(t, t.TempDir())
	writeEvalRun(t, dir, "tune-run", "tune", 250)
	writeEvalRun(t, dir, "test-run", "test", 5)

	rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/eval/runs/tune-run/errors", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("tune status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var rows []errorRow
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if len(rows) != maxErrorRows {
		t.Errorf("jumlah baris = %d, ingin %d", len(rows), maxErrorRows)
	}
	if rows[0].URL == "" || rows[0].Score != 5 || rows[0].Features != "F04" {
		t.Errorf("baris pertama = %+v", rows[0])
	}

	forbidden := do(t, s, httptest.NewRequest(http.MethodGet, "/api/eval/runs/test-run/errors", nil))
	if forbidden.Code != http.StatusForbidden {
		t.Errorf("test status = %d, ingin 403", forbidden.Code)
	}
	if !strings.Contains(forbidden.Body.String(), "daftar error split test tidak ditampilkan") {
		t.Errorf("pesan = %s", forbidden.Body.String())
	}
}

// TestDatasetMeta checks the dataset metadata file is served.
func TestDatasetMeta(t *testing.T) {
	t.Parallel()

	s, dir := newTestServerAt(t, t.TempDir())
	if err := os.WriteFile(filepath.Join(dir, "dataset.meta.json"), []byte(`{"seed":42}`), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/dataset/meta", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var meta map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &meta); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if meta["seed"] != float64(42) {
		t.Errorf("meta = %v", meta)
	}

	empty, _ := newTestServerAt(t, t.TempDir())
	if rec := do(t, empty, httptest.NewRequest(http.MethodGet, "/api/dataset/meta", nil)); rec.Code != http.StatusNotFound {
		t.Errorf("tanpa meta status = %d, ingin 404", rec.Code)
	}
}

// TestEvalRunConfigName checks a report whose config omits keyword_scope still matches its file.
func TestEvalRunConfigName(t *testing.T) {
	t.Parallel()

	s, dir := newTestServerAt(t, t.TempDir())
	cfg := testConfig(t)
	cfg.KeywordScope = ""
	writeEvalRunConfig(t, dir, "legacy-run", "test", 0, cfg)

	runs := fetchRuns(t, s)
	if len(runs) != 1 {
		t.Fatalf("jumlah run = %d, ingin 1", len(runs))
	}
	if runs[0].ConfigName != "final-v2" {
		t.Errorf("config_name = %q, ingin final-v2", runs[0].ConfigName)
	}
}

// TestEvalNameTraversal checks encoded separators in a run name answer 404.
func TestEvalNameTraversal(t *testing.T) {
	t.Parallel()

	s, _ := newTestServerAt(t, t.TempDir())
	for _, path := range []string{
		"/api/eval/runs/..%2F..%2Fconfigs%2Ffinal-v2",
		"/api/eval/runs/..%2F..%2Fconfigs%2Ffinal-v2/errors",
		"/api/eval/search/..%2F..%2Fconfigs%2Ffinal-v2",
		"/api/eval/ablation/..%2F..%2Fconfigs%2Ffinal-v2",
	} {
		t.Run(path, func(t *testing.T) {
			if rec := do(t, s, httptest.NewRequest(http.MethodGet, path, nil)); rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, ingin 404", rec.Code)
			}
		})
	}
}
