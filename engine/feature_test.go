package engine

import (
	"slices"
	"testing"
)

// TestRunFeaturesContract memakai registry sintetis supaya kontrak RunFeatures
// teruji independen dari fitur yang sudah diimplementasikan.
func TestRunFeaturesContract(t *testing.T) {
	t.Parallel()

	cfg := Config{Weights: map[string]int{"F02": 20, "F01": 25}}

	features := []Feature{
		{
			ID: "F02", Name: "kedua",
			Eval: func(ParsedURL, Config) Finding {
				// Eval sengaja mencoba memalsukan ID/Weight; RunFeatures harus
				// menimpanya dengan nilai registry + config.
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

// TestRunFeaturesRegistered memastikan registry nyata berisi tepat F01-F06
// dalam urutan ID untuk URL apa pun (termasuk yang error-nya sudah ditangani
// pemanggil).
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
		if len(got) != 6 {
			t.Fatalf("RunFeatures(%q) punya %d finding, ingin 6", raw, len(got))
		}
		for i, wantID := range []string{"F01", "F02", "F03", "F04", "F05", "F06"} {
			if got[i].ID != wantID {
				t.Errorf("RunFeatures(%q)[%d].ID = %q, ingin %q", raw, i, got[i].ID, wantID)
			}
			if got[i].Weight != cfg.Weights[wantID] {
				t.Errorf("RunFeatures(%q)[%d].Weight = %d, ingin %d", raw, i, got[i].Weight, cfg.Weights[wantID])
			}
		}
	}
}

// TestGoldenFindingSet adalah golden kecil: himpunan fitur terpicu dibekukan
// supaya perubahan perilaku fitur tidak lolos diam-diam.
func TestGoldenFindingSet(t *testing.T) {
	t.Parallel()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}

	tests := []struct {
		raw  string
		want []string // ID yang terpicu, urut naik
	}{
		{raw: "http://192.168.1.5/login", want: []string{"F01", "F04"}},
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

// TestRunFeaturesEmptyRegistry memastikan registry kosong menghasilkan slice
// kosong non-nil (JSON [] bukan null).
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
