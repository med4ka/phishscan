package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTestServer builds a server over an empty temp data dir.
func newTestServer(t *testing.T) *Server {
	t.Helper()
	s, err := New(Config{DataDir: t.TempDir(), AllowOrigin: "http://localhost:3000"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return s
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
