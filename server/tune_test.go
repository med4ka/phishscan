package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/med4ka/phishscan/eval"
)

// writeDataset writes a tiny dataset CSV with tune, test, and synthetic rows.
func writeDataset(t *testing.T, dir string) {
	t.Helper()
	csv := "url,label,source,synthetic,split\n" +
		"http://bca-verifikasi-akun.xyz/login,phishing,manual,false,tune\n" +
		"https://www.bca.co.id,legit,tranco,false,tune\n" +
		"http://192.168.1.5/login,phishing,manual,false,test\n" +
		"https://www.google.com,legit,tranco,false,test\n" +
		"http://contoh-sintetis.xyz/login,phishing,manual,true,test\n"
	if err := os.WriteFile(filepath.Join(dir, "dataset.csv"), []byte(csv), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

// snapshot lists every file under dir with its size and modification time.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		out[path] = info.ModTime().String() + "/" + strconv.FormatInt(info.Size(), 10)
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir() error = %v", err)
	}
	return out
}

// postTune sends one POST /api/eval/tune body.
func postTune(t *testing.T, s *Server, body string) *httptest.ResponseRecorder {
	t.Helper()
	return postJSON(t, s, "/api/eval/tune", body)
}

// TestEvalTuneNoWrites checks the live tune eval scores the tune split and writes nothing.
func TestEvalTuneNoWrites(t *testing.T) {
	t.Parallel()

	s, dir := newTestServerAt(t, t.TempDir())
	writeDataset(t, dir)
	before := snapshot(t, dir)

	rec := postTune(t, s, `{"config":"final-v2"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp tuneResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if resp.Split != "tune" || resp.Rows != 2 || resp.DatasetRows != 5 {
		t.Errorf("split/rows = %q/%d/%d, ingin tune/2/5", resp.Split, resp.Rows, resp.DatasetRows)
	}
	if resp.Config.Name != "final-v2" || resp.Config.ThresholdPhishing != 20 {
		t.Errorf("config = %+v", resp.Config)
	}

	ds, err := eval.LoadDataset(filepath.Join(dir, "dataset.csv"))
	if err != nil {
		t.Fatalf("LoadDataset() error = %v", err)
	}
	want, err := ds.Compute("final-v2", "tune", testConfig(t), false)
	if err != nil {
		t.Fatalf("Compute() error = %v", err)
	}
	if resp.Strict != want.Metrics.Strict || resp.Lenient != want.Metrics.Lenient {
		t.Errorf("metrik = %+v/%+v, ingin %+v/%+v", resp.Strict, resp.Lenient, want.Metrics.Strict, want.Metrics.Lenient)
	}
	if len(resp.ByFeature) != len(want.ByFeature) || len(resp.ScoreHist["phishing"]) != 10 {
		t.Errorf("by_feature/hist tidak lengkap: %d/%d", len(resp.ByFeature), len(resp.ScoreHist["phishing"]))
	}
	if strings.Contains(rec.Body.String(), "http://") {
		t.Error("respons membocorkan daftar URL")
	}

	after := snapshot(t, dir)
	if len(before) != len(after) {
		t.Fatalf("jumlah file berubah: %d -> %d", len(before), len(after))
	}
	for path, want := range before {
		if after[path] != want {
			t.Errorf("file %s berubah", path)
		}
	}
}

// TestEvalTuneIgnoresSplitTest checks a test split request still returns tune metrics.
func TestEvalTuneIgnoresSplitTest(t *testing.T) {
	t.Parallel()

	s, dir := newTestServerAt(t, t.TempDir())
	writeDataset(t, dir)

	tune := postTune(t, s, `{"config":"final-v2"}`)
	asked := postTune(t, s, `{"config":"final-v2","split":"test"}`)
	if asked.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", asked.Code, asked.Body.String())
	}
	var a, b tuneResponse
	if err := json.Unmarshal(tune.Body.Bytes(), &a); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if err := json.Unmarshal(asked.Body.Bytes(), &b); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if b.Split != "tune" || b.Strict != a.Strict || b.Lenient != a.Lenient || b.Rows != a.Rows {
		t.Errorf("split=test tidak diabaikan: %+v vs %+v", b, a)
	}
}

// TestEvalTuneErrors checks missing dataset and bad configs answer with JSON errors.
func TestEvalTuneErrors(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	if rec := postTune(t, s, `{"config":"final-v2"}`); rec.Code != http.StatusInternalServerError {
		t.Errorf("tanpa dataset status = %d, ingin 500", rec.Code)
	}
	if rec := postTune(t, s, `{"config":"tidak-ada"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("config hilang status = %d, ingin 400", rec.Code)
	}
}
