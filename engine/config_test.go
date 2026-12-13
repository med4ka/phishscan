package engine

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// weightsFromPlan mirrors the baseline weights from docs/plan.md as an independent oracle.
var weightsFromPlan = map[string]int{
	"F01": 25, "F02": 20, "F03": 15, "F04": 10, "F05": 30,
	"F06": 30, "F07": 10, "F08": 10, "F09": 5, "F10": 100,
}

// TestDefaultConfig checks the default weights, thresholds, keywords, and brands.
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

	if len(cfg.Brands) != 37 {
		t.Errorf("len(Brands) = %d, ingin 37", len(cfg.Brands))
	}
	bca, ok := findBrand(cfg.Brands, "BCA")
	if !ok {
		t.Fatal("brand BCA tidak ada di config default")
	}
	if !slices.Equal(bca.Aliases, []string{"bca", "klikbca"}) {
		t.Errorf("BCA.Aliases = %v, ingin [bca klikbca]", bca.Aliases)
	}
	if !slices.Equal(bca.OfficialDomains, []string{"bca.co.id", "klikbca.com"}) {
		t.Errorf("BCA.OfficialDomains = %v", bca.OfficialDomains)
	}
	ovo, ok := findBrand(cfg.Brands, "OVO")
	if !ok {
		t.Fatal("brand OVO tidak ada di config default")
	}
	if !ovo.Strict {
		t.Error("OVO.Strict = false, ingin true")
	}
}

// findBrand returns the brand with the given name.
func findBrand(brands []Brand, name string) (Brand, bool) {
	for _, b := range brands {
		if b.Name == name {
			return b, true
		}
	}
	return Brand{}, false
}

// TestDefaultConfigIsolated checks that DefaultConfig returns independent maps and slices.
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

// TestLoadConfig checks loading a valid file and the error for a missing file.
func TestLoadConfig(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	valid := `{
	  "weights": {"F01": 25, "F02": 20, "F03": 15, "F04": 10, "F05": 30, "F06": 30},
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
	// A file without "brands" inherits the default brand list.
	if len(cfg.Brands) == 0 {
		t.Error("LoadConfig() tanpa key brands = 0 brand, ingin brand default")
	}

	if _, err := LoadConfig(filepath.Join(dir, "tidak-ada.json")); err == nil {
		t.Error("LoadConfig() pada file tidak ada = nil error, ingin error")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("LoadConfig() error = %v, ingin membungkus os.ErrNotExist", err)
	}
}

// TestLoadConfigCustomBrands checks that a "brands" key replaces the defaults instead of merging.
func TestLoadConfigCustomBrands(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "brands.json")
	const data = `{
	  "weights": {"F01": 25, "F02": 20, "F03": 15, "F04": 10, "F05": 30, "F06": 30},
	  "max_subdomains": 3,
	  "phishing_keywords": ["login"],
	  "threshold_suspicious": 30,
	  "threshold_phishing": 60,
	  "brands": [
	    {
	      "name": "Contoh",
	      "category": "uji",
	      "aliases": ["contoh"],
	      "official_domains": ["contoh.id"],
	      "strict": true
	    }
	  ]
	}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("tulis fixture: %v", err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error: %v", err)
	}
	if len(cfg.Brands) != 1 || cfg.Brands[0].Name != "Contoh" {
		t.Fatalf("Brands = %+v, ingin hanya brand dari file", cfg.Brands)
	}
	if !cfg.Brands[0].Strict {
		t.Error("Brands[0].Strict = false, ingin true dari file")
	}
}

// TestConfigValidate checks each config invariant violation in isolation.
func TestConfigValidate(t *testing.T) {
	t.Parallel()

	// base returns a valid config that each case breaks in exactly one place.
	base := func() Config {
		return Config{
			Weights: map[string]int{
				"F01": 25, "F02": 20, "F03": 15, "F04": 10, "F05": 30, "F06": 30,
			},
			MaxSubdomains:       3,
			PhishingKeywords:    []string{"login"},
			ThresholdSuspicious: 30,
			ThresholdPhishing:   60,
			Brands: []Brand{
				{
					Name:            "BCA",
					Aliases:         []string{"bca"},
					OfficialDomains: []string{"bca.co.id"},
				},
			},
		}
	}

	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
		wantSub string // expected error substring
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
		{
			name:    "brands kosong",
			mutate:  func(c *Config) { c.Brands = nil },
			wantErr: true, wantSub: "brands",
		},
		{
			name: "alias duplikat antar brand",
			mutate: func(c *Config) {
				c.Brands = append(c.Brands, Brand{
					Name: "BCA Palsu", Aliases: []string{"bca"}, OfficialDomains: []string{"bca-palsu.id"},
				})
			},
			wantErr: true, wantSub: "bca",
		},
		{
			name: "alias berhuruf besar",
			mutate: func(c *Config) {
				c.Brands[0].Aliases = []string{"BCA"}
			},
			wantErr: true, wantSub: "a-z0-9",
		},
		{
			name: "alias berisi tanda hubung",
			mutate: func(c *Config) {
				c.Brands[0].Aliases = []string{"klik-bca"}
			},
			wantErr: true, wantSub: "a-z0-9",
		},
		{
			name: "brand tanpa alias",
			mutate: func(c *Config) {
				c.Brands[0].Aliases = nil
			},
			wantErr: true, wantSub: "alias",
		},
		{
			name: "brand tanpa official domain",
			mutate: func(c *Config) {
				c.Brands[0].OfficialDomains = nil
			},
			wantErr: true, wantSub: "official_domains",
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

// TestDecodeConfigRejectsUnknownField checks that a misspelled JSON field is not ignored.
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

// TestLoadConfigInvalid checks that an invalid file returns ErrInvalidConfig.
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
