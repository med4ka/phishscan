package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/med4ka/phishscan/engine"
)

// postJSON sends one JSON body to path.
func postJSON(t *testing.T, s *Server, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return do(t, s, req)
}

// decodeScan parses the scan response body.
func decodeScan(t *testing.T, rec *httptest.ResponseRecorder) scanResponse {
	t.Helper()
	var resp scanResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Unmarshal(%q) error = %v", rec.Body.String(), err)
	}
	return resp
}

// TestScanMatchesEngine checks the golden URLs score exactly like engine.Analyze.
func TestScanMatchesEngine(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	cfg := testConfig(t)
	urls := []string{
		"https://www.bca.co.id",
		"http://bca-verifikasi-akun.xyz/login",
		"http://192.168.1.5/login",
		"http://google.com@evil.com/login",
	}
	for _, url := range urls {
		t.Run(url, func(t *testing.T) {
			body, _ := json.Marshal(map[string]string{"url": url})
			rec := postJSON(t, s, "/api/scan", string(body))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			got := decodeScan(t, rec)
			want, err := engine.Analyze(url, cfg)
			if err != nil {
				t.Fatalf("Analyze() error = %v", err)
			}
			if !reflect.DeepEqual(got.Result, want) {
				t.Errorf("result = %+v, ingin %+v", got.Result, want)
			}
			if got.Config.Name != "final-v2" || got.Config.Version != 3 {
				t.Errorf("config = %+v", got.Config)
			}
		})
	}
}

// TestScanBadURL checks empty and malformed URLs answer 400 with an Indonesian message.
func TestScanBadURL(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	for _, url := range []string{"", "   ", "http://", "http://exa mple.com/"} {
		t.Run(url, func(t *testing.T) {
			body, _ := json.Marshal(map[string]string{"url": url})
			rec := postJSON(t, s, "/api/scan", string(body))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, ingin 400", rec.Code)
			}
			if !strings.Contains(rec.Body.String(), `"error"`) {
				t.Errorf("body = %s, ingin objek error", rec.Body.String())
			}
		})
	}
}

// TestScanInlineConfig checks an inline config is validated and used.
func TestScanInlineConfig(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	cfg := testConfig(t)
	cfg.Weights["F01"] = 0
	body, _ := json.Marshal(map[string]any{
		"url":           "http://bca-verifikasi-akun.xyz/login",
		"config_inline": cfg,
	})
	rec := postJSON(t, s, "/api/scan", string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	got := decodeScan(t, rec)
	if got.Config.Name != "inline" {
		t.Errorf("config name = %q, ingin inline", got.Config.Name)
	}
	want, _ := engine.Analyze("http://bca-verifikasi-akun.xyz/login", cfg)
	if got.Result.Score != want.Score {
		t.Errorf("score = %d, ingin %d", got.Result.Score, want.Score)
	}

	bad := `{"url":"http://a.example","config_inline":{"weights":{}}}`
	errRec := postJSON(t, s, "/api/scan", bad)
	if errRec.Code != http.StatusBadRequest {
		t.Fatalf("config inline tanpa bobot status = %d, ingin 400", errRec.Code)
	}
	if strings.Contains(errRec.Body.String(), "phishscan-config-") {
		t.Errorf("pesan membocorkan path temp: %s", errRec.Body.String())
	}
	if !strings.Contains(errRec.Body.String(), "weights kosong") {
		t.Errorf("pesan tidak memuat alasan engine: %s", errRec.Body.String())
	}
}

// TestScanUnknownConfig checks an unknown config name answers 400.
func TestScanUnknownConfig(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	rec := postJSON(t, s, "/api/scan", `{"url":"http://a.example","config":"tidak-ada"}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, ingin 400", rec.Code)
	}
}

// TestScanBodyTooLarge checks a body above 8 KiB answers 413.
func TestScanBodyTooLarge(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	big := `{"url":"` + strings.Repeat("a", maxBody) + `"}`
	rec := postJSON(t, s, "/api/scan", big)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, ingin 413", rec.Code)
	}
}

// TestScanConfigTraversal checks config names with path separators answer 400.
func TestScanConfigTraversal(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	for _, name := range []string{"..", "../final-v2", `..\final-v2`, "configs/final-v2", `configs\final-v2`} {
		t.Run(name, func(t *testing.T) {
			body, _ := json.Marshal(map[string]string{"url": "http://a.example", "config": name})
			rec := postJSON(t, s, "/api/scan", string(body))
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, ingin 400", rec.Code)
			}
			if bytes.Contains(rec.Body.Bytes(), []byte("http://a.example")) {
				t.Errorf("pesan error membocorkan URL: %s", rec.Body.String())
			}
		})
	}
}
