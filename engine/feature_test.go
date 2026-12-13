package engine

import (
	"slices"
	"testing"
)

// TestRunFeaturesContract checks RunFeatures ordering and config-sourced weights.
func TestRunFeaturesContract(t *testing.T) {
	t.Parallel()

	cfg := Config{Weights: map[string]int{"F02": 20, "F01": 25}}

	features := []Feature{
		{
			ID: "F02", Name: "kedua",
			Eval: func(ParsedURL, Config) Finding {
				// Deliberately fake ID and Weight to prove RunFeatures overwrites them.
				return Finding{ID: "palsu", Weight: 999, Evidence: "e2"}
			},
		},
		{
			ID: "F01", Name: "pertama",
			Eval: func(ParsedURL, Config) Finding {
				return Finding{Triggered: true, Evidence: "e1"}
			},
		},
	}

	got := runFeatures(features, ParsedURL{}, cfg)

	if len(got) != 2 {
		t.Fatalf("len(findings) = %d, ingin 2", len(got))
	}
	if got[0].ID != "F01" || got[1].ID != "F02" {
		t.Errorf("urutan ID = [%s %s], ingin [F01 F02]", got[0].ID, got[1].ID)
	}
	if got[0].Weight != 25 || got[1].Weight != 20 {
		t.Errorf("Weight = [%d %d], ingin [25 20] dari config", got[0].Weight, got[1].Weight)
	}
	if got[0].Name != "pertama" || got[1].Name != "kedua" {
		t.Errorf("Name = [%q %q], ingin dari registry", got[0].Name, got[1].Name)
	}
	if !got[0].Triggered || got[1].Triggered {
		t.Errorf("Triggered = [%v %v], ingin [true false]", got[0].Triggered, got[1].Triggered)
	}
	if got[0].Evidence != "e1" || got[1].Evidence != "e2" {
		t.Errorf("Evidence = [%q %q], ingin dari Eval", got[0].Evidence, got[1].Evidence)
	}
}

// TestRunFeaturesDisabled checks a disabled feature skips Eval and reports weight 0.
func TestRunFeaturesDisabled(t *testing.T) {
	t.Parallel()

	called := false
	features := []Feature{
		{
			ID: "F01", Name: "pertama",
			Eval: func(ParsedURL, Config) Finding {
				called = true
				return Finding{Triggered: true, Evidence: "e1"}
			},
		},
	}

	cfg := Config{Weights: map[string]int{"F01": 25}, Disabled: []string{"F01"}}
	got := runFeatures(features, ParsedURL{}, cfg)

	if called {
		t.Error("Eval dipanggil untuk fitur yang dinonaktifkan")
	}
	if len(got) != 1 {
		t.Fatalf("len(findings) = %d, ingin 1", len(got))
	}
	if got[0].Triggered {
		t.Error("Triggered = true, ingin false untuk fitur nonaktif")
	}
	if got[0].Weight != 0 {
		t.Errorf("Weight = %d, ingin 0", got[0].Weight)
	}
	if got[0].Evidence != disabledEvidence {
		t.Errorf("Evidence = %q, ingin %q", got[0].Evidence, disabledEvidence)
	}
	if got[0].ID != "F01" || got[0].Name != "pertama" {
		t.Errorf("finding = %+v, ingin ID dan Name dari registry", got[0])
	}
}

// TestRunFeaturesRegistered checks the real registry holds exactly F01-F10 in ID order.
func TestRunFeaturesRegistered(t *testing.T) {
	t.Parallel()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}

	for _, raw := range []string{
		"https://www.bca.co.id",
		"http://192.168.1.5/login",
		"http://google.com@evil.com/login",
		"https://a.b.c.d.example.com/x?y=z",
	} {
		p, err := Parse(raw)
		if err != nil {
			t.Fatalf("Parse(%q) error: %v", raw, err)
		}

		got := RunFeatures(p, cfg)
		if len(got) != 10 {
			t.Fatalf("RunFeatures(%q) punya %d finding, ingin 10", raw, len(got))
		}
		for i, wantID := range []string{"F01", "F02", "F03", "F04", "F05", "F06", "F07", "F08", "F09", "F10"} {
			if got[i].ID != wantID {
				t.Errorf("RunFeatures(%q)[%d].ID = %q, ingin %q", raw, i, got[i].ID, wantID)
			}
			if got[i].Weight != cfg.Weights[wantID] {
				t.Errorf("RunFeatures(%q)[%d].Weight = %d, ingin %d", raw, i, got[i].Weight, cfg.Weights[wantID])
			}
		}
	}
}

// TestGoldenFindingSet freezes the triggered feature set for a few sample URLs.
func TestGoldenFindingSet(t *testing.T) {
	t.Parallel()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}

	tests := []struct {
		raw  string
		want []string // triggered IDs, ascending
	}{
		{raw: "http://192.168.1.5/login", want: []string{"F01", "F04", "F08"}},
		{raw: "http://google.com@evil.com/login", want: []string{"F02", "F04", "F08"}},
		{raw: "http://bca-verifikasi-akun.xyz/login", want: []string{"F04", "F06", "F07", "F08"}},
		{raw: "https://www.bca.co.id", want: []string{}},
	}

	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			t.Parallel()

			p, err := Parse(tc.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.raw, err)
			}

			var got []string
			for _, f := range RunFeatures(p, cfg) {
				if f.Triggered {
					got = append(got, f.ID)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("fitur terpicu = %v, ingin %v", got, tc.want)
			}
		})
	}
}

// TestRunFeaturesEmptyRegistry checks an empty registry returns a non-nil empty slice.
func TestRunFeaturesEmptyRegistry(t *testing.T) {
	t.Parallel()

	got := runFeatures(nil, ParsedURL{}, Config{})
	if got == nil {
		t.Fatal("runFeatures() = nil, ingin slice non-nil")
	}
	if len(got) != 0 {
		t.Fatalf("len(findings) = %d, ingin 0", len(got))
	}
}
