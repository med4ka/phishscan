package engine

import (
	"strings"
	"testing"
)

// blacklistConfig returns the default config with a small blacklist for F10 tests.
func blacklistConfig(t *testing.T) Config {
	t.Helper()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}
	cfg.Blacklist = []string{"evil.com", "phish.example.id"}
	return cfg
}

// TestFeatureF10 checks exact, registered-domain, and suffix blacklist matches.
func TestFeatureF10(t *testing.T) {
	t.Parallel()

	cfg := blacklistConfig(t)

	tests := []struct {
		name     string
		raw      string
		trigger  bool
		wantWord []string
	}{
		{name: "host persis", raw: "http://evil.com/login", trigger: true, wantWord: []string{"evil.com", "blacklist"}},
		{name: "subdomain dari entri", raw: "http://akun.evil.com/login", trigger: true, wantWord: []string{"akun.evil.com", "evil.com"}},
		{name: "registered domain cocok", raw: "http://phish.example.id/", trigger: true, wantWord: []string{"phish.example.id"}},
		{name: "tanpa kecocokan", raw: "https://www.bca.co.id/login", trigger: false},
		{name: "kemiripan bukan akhiran host", raw: "http://evil.com.evil.org/", trigger: false},
		{name: "blacklist kosong", raw: "http://evil.com/", trigger: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			use := cfg
			if tc.name == "blacklist kosong" {
				use.Blacklist = nil
			}

			p, err := Parse(tc.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.raw, err)
			}

			got := runFeature(featureF10, p, use)
			if got.Triggered != tc.trigger {
				t.Fatalf("Triggered = %v, ingin %v (evidence: %q)", got.Triggered, tc.trigger, got.Evidence)
			}
			if !tc.trigger {
				if got.Evidence != "" {
					t.Errorf("Evidence = %q saat tidak terpicu, ingin kosong", got.Evidence)
				}
				return
			}
			for _, want := range tc.wantWord {
				if !strings.Contains(got.Evidence, want) {
					t.Errorf("Evidence = %q, ingin memuat %q", got.Evidence, want)
				}
			}
		})
	}
}
