package engine

import (
	"path/filepath"
	"testing"
)

// TestFinalConfigsValid checks the frozen final-v2 configs load and validate.
func TestFinalConfigsValid(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"final-v2.json", "final-v2-nohttps.json"} {
		path := filepath.Join("..", "data", "configs", name)
		cfg, err := LoadConfig(path)
		if err != nil {
			t.Errorf("LoadConfig(%q) error = %v", name, err)
			continue
		}
		if err := cfg.Validate(); err != nil {
			t.Errorf("Validate(%q) error = %v", name, err)
		}
		if cfg.Version != 3 || cfg.KeywordScope != KeywordScopeHost {
			t.Errorf("%s version/scope = %d/%q, ingin 3/%q", name, cfg.Version, cfg.KeywordScope, KeywordScopeHost)
		}
		if cfg.ThresholdSuspicious != 10 || cfg.ThresholdPhishing != 20 {
			t.Errorf("%s thresholds = %d/%d, ingin 10/20", name, cfg.ThresholdSuspicious, cfg.ThresholdPhishing)
		}
	}
}
