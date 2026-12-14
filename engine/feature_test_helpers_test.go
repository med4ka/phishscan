package engine

import (
	"strings"
	"testing"
)

// featureTest is one URL case with its expected trigger and evidence substrings.
type featureTest struct {
	name        string
	raw         string
	triggered   bool
	evidenceHas []string // substrings required in Evidence when triggered
}

// runFeatureTests parses raw, runs one feature, and checks trigger, weight, and evidence.
func runFeatureTests(t *testing.T, f Feature, cases []featureTest) {
	t.Helper()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}
	runFeatureTestsWithConfig(t, f, cfg, cases)
}

// runFeatureTestsWithConfig runs the same checks against an explicit config.
func runFeatureTestsWithConfig(t *testing.T, f Feature, cfg Config, cases []featureTest) {
	t.Helper()

	wantWeight := cfg.Weights[f.ID]

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			p, err := Parse(tc.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.raw, err)
			}

			got := runFeature(f, p, cfg)

			if got.ID != f.ID {
				t.Errorf("ID = %q, ingin %q", got.ID, f.ID)
			}
			if got.Name != f.Name {
				t.Errorf("Name = %q, ingin %q", got.Name, f.Name)
			}
			if got.Triggered != tc.triggered {
				t.Fatalf("Triggered = %v, ingin %v (evidence: %q)", got.Triggered, tc.triggered, got.Evidence)
			}
			if got.Weight != wantWeight {
				t.Errorf("Weight = %d, ingin %d dari config", got.Weight, wantWeight)
			}
			if !tc.triggered {
				if got.Evidence != "" {
					t.Errorf("Evidence = %q saat tidak terpicu, ingin kosong", got.Evidence)
				}
				return
			}
			if got.Evidence == "" {
				t.Error("Evidence kosong saat terpicu")
			}
			for _, want := range tc.evidenceHas {
				if !strings.Contains(got.Evidence, want) {
					t.Errorf("Evidence = %q, ingin memuat %q", got.Evidence, want)
				}
			}
		})
	}
}

// runFeature runs one feature through runFeatures so ID and Weight are filled as in production.
func runFeature(f Feature, p ParsedURL, cfg Config) Finding {
	got := runFeatures([]Feature{f}, p, cfg)
	if len(got) != 1 {
		panic("runFeature: jumlah finding tak terduga")
	}
	return got[0]
}

// TestFeatureF01 checks IP-literal and numeric IP host detection.
func TestFeatureF01(t *testing.T) {
	t.Parallel()

	runFeatureTests(t, featureF01, []featureTest{
		{
			name: "IPv4 privat", raw: "http://192.168.1.5/login", triggered: true,
			evidenceHas: []string{"192.168.1.5", "alamat IP"},
		},
		{
			name: "IPv4 publik dengan port", raw: "http://8.8.8.8:8080/", triggered: true,
			evidenceHas: []string{"8.8.8.8"},
		},
		{
			name: "IPv6 loopback", raw: "http://[::1]:8080/", triggered: true,
			evidenceHas: []string{"::1", "alamat IP"},
		},
		{
			name: "desimal 32-bit", raw: "http://3232235777/login", triggered: true,
			evidenceHas: []string{"3232235777", "192.168.1.1"},
		},
		{
			name: "heksadesimal 32-bit", raw: "http://0x7f000001/", triggered: true,
			evidenceHas: []string{"0x7f000001", "127.0.0.1"},
		},

		{
			name: "domain biasa", raw: "https://www.bca.co.id/login", triggered: false,
		},
		{
			name: "domain dengan angka", raw: "https://bca123.co.id/", triggered: false,
		},
		{
			name: "angka terlalu besar untuk 32-bit", raw: "http://99999999999999.com/", triggered: false,
		},
		{
			name: "hex bukan alamat valid", raw: "http://0xzz/login", triggered: false,
		},
		{
			name: "localhost", raw: "http://localhost:3000", triggered: false,
		},
	})
}

// TestParseNumericHost checks decimal and hex host parsing into IPv4.
func TestParseNumericHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		host   string
		want   string // IP string, empty when not detected
		detect bool
	}{
		{host: "3232235777", want: "192.168.1.1", detect: true},
		{host: "3232235781", want: "192.168.1.5", detect: true},
		{host: "0x7f000001", want: "127.0.0.1", detect: true},
		{host: "0X7F000001", want: "127.0.0.1", detect: true},
		{host: "0", want: "0.0.0.0", detect: true},
		{host: "4294967295", want: "255.255.255.255", detect: true},
		{host: "4294967296", detect: false},
		{host: "0x", detect: false},
		{host: "0x1ffffffff", detect: false},
		{host: "12a34", detect: false},
		{host: "", detect: false},
		{host: "bca.co.id", detect: false},
	}

	for _, tc := range tests {
		t.Run(tc.host, func(t *testing.T) {
			t.Parallel()

			ip, ok := parseNumericHost(tc.host)
			if ok != tc.detect {
				t.Fatalf("parseNumericHost(%q) ok = %v, ingin %v", tc.host, ok, tc.detect)
			}
			if !tc.detect {
				return
			}
			if got := ip.String(); got != tc.want {
				t.Errorf("parseNumericHost(%q) = %s, ingin %s", tc.host, got, tc.want)
			}
		})
	}
}
