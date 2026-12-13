package engine

import (
	"strconv"
	"testing"
)

// TestScore checks that only triggered findings count and the total clamps to 0..100.
func TestScore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		findings []Finding
		want     int
	}{
		{name: "kosong", findings: nil, want: 0},
		{
			name:     "hanya yang terpicu dihitung",
			findings: []Finding{{Triggered: true, Weight: 25}, {Triggered: false, Weight: 100}, {Triggered: true, Weight: 10}},
			want:     35,
		},
		{
			name:     "jumlah melebihi 100 dipotong",
			findings: []Finding{{Triggered: true, Weight: 100}, {Triggered: true, Weight: 50}},
			want:     100,
		},
		{
			name:     "bobot nol terpicu",
			findings: []Finding{{Triggered: true, Weight: 0}},
			want:     0,
		},
		{
			name:     "semua tidak terpicu",
			findings: []Finding{{Weight: 30}, {Weight: 40}},
			want:     0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := Score(tc.findings); got != tc.want {
				t.Errorf("Score() = %d, ingin %d", got, tc.want)
			}
		})
	}
}

// TestLabel checks the threshold boundaries from the default config.
func TestLabel(t *testing.T) {
	t.Parallel()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}

	tests := []struct {
		score int
		want  string
	}{
		{score: 0, want: LabelSafe},
		{score: 29, want: LabelSafe},
		{score: 30, want: LabelSuspicious},
		{score: 59, want: LabelSuspicious},
		{score: 60, want: LabelPhishing},
		{score: 100, want: LabelPhishing},
	}

	for _, tc := range tests {
		t.Run(strconv.Itoa(tc.score), func(t *testing.T) {
			t.Parallel()

			if got := label(tc.score, cfg); got != tc.want {
				t.Errorf("label(%d) = %q, ingin %q", tc.score, got, tc.want)
			}
		})
	}
}

// TestAnalyzeGolden freezes the score and label for the four documented golden URLs.
func TestAnalyzeGolden(t *testing.T) {
	t.Parallel()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}

	tests := []struct {
		raw       string
		wantScore int
		wantLabel string
	}{
		{raw: "https://www.bca.co.id", wantScore: 0, wantLabel: LabelSafe},
		{raw: "http://bca-verifikasi-akun.xyz/login", wantScore: 60, wantLabel: LabelPhishing},
		{raw: "http://192.168.1.5/login", wantScore: 45, wantLabel: LabelSuspicious},
		{raw: "http://google.com@evil.com/login", wantScore: 40, wantLabel: LabelSuspicious},
	}

	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			t.Parallel()

			got, err := Analyze(tc.raw, cfg)
			if err != nil {
				t.Fatalf("Analyze(%q) error: %v", tc.raw, err)
			}
			if got.Score != tc.wantScore || got.Label != tc.wantLabel {
				t.Errorf("Analyze(%q) = %d/%q, ingin %d/%q", tc.raw, got.Score, got.Label, tc.wantScore, tc.wantLabel)
			}
			if got.URL != tc.raw {
				t.Errorf("URL = %q, ingin %q", got.URL, tc.raw)
			}
			if got.ConfigVer != cfg.Version {
				t.Errorf("ConfigVer = %d, ingin %d", got.ConfigVer, cfg.Version)
			}
			if len(got.Findings) != len(Features) {
				t.Errorf("len(Findings) = %d, ingin %d", len(got.Findings), len(Features))
			}
		})
	}
}

// TestAnalyzeInvalid checks that an unparseable URL returns an error and no Result.
func TestAnalyzeInvalid(t *testing.T) {
	t.Parallel()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}

	if _, err := Analyze("", cfg); err == nil {
		t.Fatal("Analyze(\"\") = nil error, ingin error")
	}
}
