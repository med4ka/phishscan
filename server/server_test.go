package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/med4ka/phishscan/engine"
)

// testConfig is the config written as final-v2.json in every test data dir.
func testConfig(t *testing.T) engine.Config {
	t.Helper()
	cfg, err := engine.DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error = %v", err)
	}
	cfg.Version = 3
	cfg.ThresholdSuspicious = 10
	cfg.ThresholdPhishing = 20
	return cfg
}

// writeConfigFile writes cfg as indented JSON and fails the test on error.
func writeConfigFile(t *testing.T, path string, cfg engine.Config) {
	t.Helper()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

// newTestServer builds a server over a temp data dir with one frozen config.
func newTestServer(t *testing.T) *Server {
	t.Helper()
	s, _ := newTestServerAt(t, t.TempDir())
	return s
}

// newTestServerAt builds the test data layout under dir and returns the server.
func newTestServerAt(t *testing.T, dir string) (*Server, string) {
	t.Helper()
	for _, sub := range []string{"configs", filepath.Join("configs", "user"), "eval"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", sub, err)
		}
	}
	writeConfigFile(t, filepath.Join(dir, "configs", "final-v2.json"), testConfig(t))
	s, err := New(Config{DataDir: dir, AllowOrigin: "http://localhost:3000"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return s, dir
}

// do runs one request against the server handler.
func do(t *testing.T, s *Server, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

// TestHealth checks the health endpoint answers 200 with a JSON body.
func TestHealth(t *testing.T) {
	t.Parallel()

	rec := do(t, newTestServer(t), httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, ingin 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("header nosniff hilang")
	}
	if body := rec.Body.String(); body != "{\n  \"status\": \"ok\"\n}\n" {
		t.Errorf("body = %q", body)
	}
}

// TestNotFound checks unknown paths answer a JSON 404.
func TestNotFound(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/tidak-ada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, ingin 404", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if !strings.Contains(rec.Body.String(), `"endpoint tidak ditemukan"`) {
		t.Errorf("body = %s", rec.Body.String())
	}
}

// TestCORS checks only the allowlisted origin receives CORS headers.
func TestCORS(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	allowed := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	allowed.Header.Set("Origin", "http://localhost:3000")
	if got := do(t, s, allowed).Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Errorf("origin diizinkan = %q, ingin header CORS", got)
	}

	other := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	other.Header.Set("Origin", "http://evil.example")
	if got := do(t, s, other).Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("origin asing = %q, ingin kosong", got)
	}
}

// TestPreflight checks OPTIONS answers 204 for the allowed origin.
func TestPreflight(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := do(t, newTestServer(t), req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, ingin 204", rec.Code)
	}
}
