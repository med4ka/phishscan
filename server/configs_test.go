package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/med4ka/phishscan/engine"
)

// listConfigs fetches the config list.
func listConfigs(t *testing.T, s *Server) []configSummary {
	t.Helper()
	rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/configs", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var out []configSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	return out
}

// createConfig posts one config create body.
func createConfig(t *testing.T, s *Server, name string, cfg engine.Config) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string]any{"name": name, "config": cfg})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	return postJSON(t, s, "/api/configs", string(body))
}

// TestConfigList checks the embedded and frozen configs appear with the right flags.
func TestConfigList(t *testing.T) {
	t.Parallel()

	list := listConfigs(t, newTestServer(t))
	got := map[string]bool{}
	for _, c := range list {
		got[c.Name] = c.Frozen
	}
	if frozen, ok := got[baselineName]; !ok || !frozen {
		t.Errorf("baseline-v1 tidak ada atau tidak frozen: %+v", got)
	}
	if frozen, ok := got["final-v2"]; !ok || !frozen {
		t.Errorf("final-v2 tidak ada atau tidak frozen: %+v", got)
	}
}

// TestConfigGet checks one config is returned in full with its frozen flag.
func TestConfigGet(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	rec := do(t, s, httptest.NewRequest(http.MethodGet, "/api/configs/final-v2", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Name   string        `json:"name"`
		Frozen bool          `json:"frozen"`
		Config engine.Config `json:"config"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if !resp.Frozen || resp.Config.Version != 3 || len(resp.Config.Weights) == 0 {
		t.Errorf("resp = %+v", resp)
	}

	missing := do(t, s, httptest.NewRequest(http.MethodGet, "/api/configs/tidak-ada", nil))
	if missing.Code != http.StatusBadRequest {
		t.Errorf("config hilang status = %d, ingin 400", missing.Code)
	}
}

// TestConfigCreate checks a new user config is stored and listed as not frozen.
func TestConfigCreate(t *testing.T) {
	t.Parallel()

	s, dir := newTestServerAt(t, t.TempDir())
	rec := createConfig(t, s, "eksperimen-1", testConfig(t))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "configs", "user", "eksperimen-1.json")); err != nil {
		t.Errorf("file config tidak tertulis: %v", err)
	}
	for _, c := range listConfigs(t, s) {
		if c.Name == "eksperimen-1" {
			if c.Frozen {
				t.Error("config user ditandai frozen")
			}
			return
		}
	}
	t.Error("config user tidak muncul di daftar")
}

// TestConfigCreateDuplicate checks an existing name answers 409 and the frozen file is untouched.
func TestConfigCreateDuplicate(t *testing.T) {
	t.Parallel()

	s, dir := newTestServerAt(t, t.TempDir())
	path := filepath.Join(dir, "configs", "final-v2.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	cfg := testConfig(t)
	cfg.ThresholdPhishing = 90
	if rec := createConfig(t, s, "final-v2", cfg); rec.Code != http.StatusConflict {
		t.Errorf("status = %d, ingin 409", rec.Code)
	}
	if rec := createConfig(t, s, baselineName, cfg); rec.Code != http.StatusConflict {
		t.Errorf("baseline-v1 status = %d, ingin 409", rec.Code)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(before) != string(after) {
		t.Error("file config frozen berubah")
	}

	if rec := createConfig(t, s, "eksperimen-2", testConfig(t)); rec.Code != http.StatusCreated {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec := createConfig(t, s, "eksperimen-2", testConfig(t)); rec.Code != http.StatusConflict {
		t.Errorf("duplikat user status = %d, ingin 409", rec.Code)
	}
}

// TestConfigCreateInvalid checks bad names and invalid configs answer 400.
func TestConfigCreateInvalid(t *testing.T) {
	t.Parallel()

	s := newTestServer(t)
	for _, name := range []string{"", "a", "Ab", "with space", "../evil", "UPPER", "x_y"} {
		t.Run("nama "+name, func(t *testing.T) {
			if rec := createConfig(t, s, name, testConfig(t)); rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, ingin 400", rec.Code)
			}
		})
	}

	bad := testConfig(t)
	bad.Weights = map[string]int{"F01": 10}
	if rec := createConfig(t, s, "tanpa-bobot", bad); rec.Code != http.StatusBadRequest {
		t.Errorf("config tidak valid status = %d, ingin 400", rec.Code)
	}
}
