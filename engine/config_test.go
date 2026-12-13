package engine

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// weightsFromPlan adalah bobot baseline dari docs/plan.md bagian 5. Test ini
// sengaja menuliskannya ulang sebagai oracle independen, supaya perubahan
// default_config.json tidak lolos diam-diam.
var weightsFromPlan = map[string]int{
	"F01": 25, "F02": 20, "F03": 15, "F04": 10, "F05": 30,
	"F06": 30, "F07": 10, "F08": 10, "F09": 5, "F10": 100,
}

func TestDefaultConfig(t *testing.T) {
	t.Parallel()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}

	for id, want := range weightsFromPlan {
		if got := cfg.Weights[id]; got != want {
			t.Errorf("Weights[%q] = %d, ingin %d", id, got, want)
		}
	}

	if cfg.MaxSubdomains != 3 {
		t.Errorf("MaxSubdomains = %d, ingin 3", cfg.MaxSubdomains)
	}
	if cfg.ThresholdSuspicious != 30 {
		t.Errorf("ThresholdSuspicious = %d, ingin 30", cfg.ThresholdSuspicious)
	}
	if cfg.ThresholdPhishing != 60 {
		t.Errorf("ThresholdPhishing = %d, ingin 60", cfg.ThresholdPhishing)
	}

	wantKeywords := []string{
		"login", "signin", "verify", "verifikasi", "secure", "update", "account",
		"akun", "password", "konfirmasi", "bank", "hadiah", "promo", "claim",
	}
	if !slices.Equal(cfg.PhishingKeywords, wantKeywords) {
		t.Errorf("PhishingKeywords = %v, ingin %v", cfg.PhishingKeywords, wantKeywords)
	}
}

// TestDefaultConfigIsolated memastikan hasil DefaultConfig tidak berbagi
// backing array/map antar pemanggilan, jadi modifikasi pemanggil aman.
func TestDefaultConfigIsolated(t *testing.T) {
	t.Parallel()

	first, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}
	first.Weights["F01"] = 999
	first.PhishingKeywords[0] = "diubah"

	second, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() kedua error: %v", err)
	}
	if second.Weights["F01"] != 25 {
		t.Errorf("Weights[F01] = %d setelah mutasi pemanggil, ingin 25", second.Weights["F01"])
	}
	if second.PhishingKeywords[0] != "login" {
		t.Errorf("PhishingKeywords[0] = %q setelah mutasi pemanggil, ingin \"login\"", second.PhishingKeywords[0])
	}
}

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	valid := `{
	  "weights": {"F01": 25, "F02": 20, "F03": 15, "F04": 10},
	  "max_subdomains": 3,
	  "phishing_keywords": ["login"],
	  "threshold_suspicious": 30,
	  "threshold_phishing": 60
	}`
	validPath := filepath.Join(dir, "valid.json")
	if err := os.WriteFile(validPath, []byte(valid), 0o600); err != nil {
		t.Fatalf("tulis fixture: %v", err)
	}

	cfg, err := LoadConfig(validPath)
	if err != nil {
		t.Fatalf("LoadConfig() error: %v", err)
	}
	if cfg.Weights["F01"] != 25 || cfg.MaxSubdomains != 3 || cfg.ThresholdPhishing != 60 {
		t.Errorf("LoadConfig() = %+v, tidak sesuai isi file", cfg)
	}

	if _, err := LoadConfig(filepath.Join(dir, "tidak-ada.json")); err == nil {
		t.Error("LoadConfig() pada file tidak ada = nil error, ingin error")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("LoadConfig() error = %v, ingin membungkus os.ErrNotExist", err)
	}
}

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	// configFactory menghasilkan config valid yang lalu dirusak satu field,
	// supaya tiap kasus hanya menguji satu pelanggaran.
	base := func() Config {
		return Config{
			Weights:             map[string]int{"F01": 25, "F02": 20, "F03": 15, "F04": 10},
			MaxSubdomains:       3,
			PhishingKeywords:    []string{"login"},
			ThresholdSuspicious: 30,
			ThresholdPhishing:   60,
		}
	}

	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
		wantSub string // substring pesan error yang diharapkan
	}{
		{name: "valid", mutate: func(*Config) {}},
		{
			name:    "bobot di atas 100",
			mutate:  func(c *Config) { c.Weights["F01"] = 150 },
			wantErr: true, wantSub: "F01",
		},
		{
			name:    "bobot negatif",
			mutate:  func(c *Config) { c.Weights["F01"] = -1 },
			wantErr: true, wantSub: "F01",
		},
		{
			name:    "bobot batas atas boleh",
			mutate:  func(c *Config) { c.Weights["F01"] = 100 },
			wantErr: false,
		},
		{
			name:    "threshold terbalik",
			mutate:  func(c *Config) { c.ThresholdSuspicious, c.ThresholdPhishing = 60, 30 },
			wantErr: true, wantSub: "threshold_suspicious",
		},
		{
			name:    "threshold sama",
			mutate:  func(c *Config) { c.ThresholdPhishing = c.ThresholdSuspicious },
			wantErr: true, wantSub: "threshold_suspicious",
		},
		{
			name:    "keyword kosong di list",
			mutate:  func(c *Config) { c.PhishingKeywords = []string{"login", ""} },
			wantErr: true, wantSub: "phishing_keywords",
		},
		{
			name:    "keyword list kosong",
			mutate:  func(c *Config) { c.PhishingKeywords = nil },
			wantErr: true, wantSub: "phishing_keywords",
		},
		{
			name:    "keyword uppercase",
			mutate:  func(c *Config) { c.PhishingKeywords = []string{"Login"} },
			wantErr: true, wantSub: "lowercase",
		},
		{
			name:    "keyword berspasi",
			mutate:  func(c *Config) { c.PhishingKeywords = []string{" login"} },
			wantErr: true, wantSub: "phishing_keywords",
		},
		{
			name:    "weights kosong",
			mutate:  func(c *Config) { c.Weights = nil },
			wantErr: true, wantSub: "weights",
		},
		{
			name:    "max_subdomains negatif",
			mutate:  func(c *Config) { c.MaxSubdomains = -1 },
			wantErr: true, wantSub: "max_subdomains",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := base()
			tc.mutate(&cfg)

			err := cfg.Validate()
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("Validate() error tak terduga: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("Validate() = nil, ingin error")
			}
			if !errors.Is(err, ErrInvalidConfig) {
				t.Errorf("Validate() error = %v, ingin membungkus ErrInvalidConfig", err)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("Validate() error = %q, ingin memuat %q", err, tc.wantSub)
			}
		})
	}
}

// TestDecodeConfigRejectsUnknownField memastikan salah tulis nama field JSON
// tidak diabaikan diam-diam.
func TestDecodeConfigRejectsUnknownField(t *testing.T) {
	t.Parallel()

	const data = `{
	  "weight": {"F01": 25},
	  "phishing_keywords": ["login"],
	  "threshold_phishing": 60
	}`
	if _, err := decodeConfig([]byte(data)); err == nil {
		t.Fatal("decodeConfig() = nil error untuk field asing, ingin error")
	}
}

func TestLoadConfigInvalid(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "invalid.json")
	const invalid = `{
	  "weights": {"F01": 150},
	  "max_subdomains": 3,
	  "phishing_keywords": ["login"],
	  "threshold_suspicious": 30,
	  "threshold_phishing": 60
	}`
	if err := os.WriteFile(path, []byte(invalid), 0o600); err != nil {
		t.Fatalf("tulis fixture: %v", err)
	}

	if _, err := LoadConfig(path); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("LoadConfig() error = %v, ingin ErrInvalidConfig", err)
	}
}
