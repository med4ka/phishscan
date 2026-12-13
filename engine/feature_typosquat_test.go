package engine

import "testing"

// TestFeatureF05 checks typosquatting detection and its non-matches.
func TestFeatureF05(t *testing.T) {
	t.Parallel()

	runFeatureTests(t, featureF05, []featureTest{
		{
			name: "satu huruf diulang pada alias pendek", raw: "http://bcaa.co.id", triggered: true,
			evidenceHas: []string{"bcaa", "BCA", `"bca"`, "huruf berulang", "bca.co.id"},
		},
		{
			name: "leetspeak paypa1", raw: "http://paypa1.com", triggered: true,
			evidenceHas: []string{"paypa1", "PayPal", "homoglyph", "paypal.com"},
		},
		{
			name: "rn jadi m", raw: "http://rnicrosoft.com", triggered: true,
			evidenceHas: []string{"rnicrosoft", "Microsoft", "homoglyph"},
		},
		{
			name: "nol jadi o", raw: "http://g00gle.com", triggered: true,
			evidenceHas: []string{"g00gle", "Google", "homoglyph", "google.com"},
		},
		{
			name: "huruf i berlebih", raw: "http://mandirii.co.id", triggered: true,
			evidenceHas: []string{"mandirii", "Mandiri", "jarak edit 1", "bankmandiri.co.id"},
		},
		{
			name: "transposisi huruf", raw: "http://tokopedla.com", triggered: true,
			evidenceHas: []string{"tokopedla", "Tokopedia", "tokopedia.com"},
		},

		{
			name: "domain resmi bca", raw: "https://www.bca.co.id", triggered: false,
		},
		{
			name: "domain resmi kedua bca", raw: "https://klikbca.com", triggered: false,
		},
		{
			name: "domain resmi google co id", raw: "https://www.google.co.id", triggered: false,
		},
		{
			name: "kata inggris biasa", raw: "http://bridge.com", triggered: false,
		},
		{
			name: "mirip alias pendek tapi jarak edit", raw: "http://dane.com", triggered: false,
		},
		{
			name: "localhost tanpa tld", raw: "http://localhost:3000", triggered: false,
		},
		{
			name: "host IP", raw: "http://192.168.1.5", triggered: false,
		},
	})
}

// TestTyposquatCandidates checks the full label comes first, then unique long tokens.
func TestTyposquatCandidates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		label string
		want  []string
	}{
		{label: "bcaa", want: []string{"bcaa"}},
		{label: "bca-verifikasi", want: []string{"bca-verifikasi", "bca", "verifikasi"}},
		{label: "tokopedia", want: []string{"tokopedia"}},
		{label: "ab", want: []string{"ab"}},
	}

	for _, tc := range tests {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()

			got := typosquatCandidates(tc.label)
			if len(got) != len(tc.want) {
				t.Fatalf("typosquatCandidates(%q) = %v, ingin %v", tc.label, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("typosquatCandidates(%q)[%d] = %q, ingin %q", tc.label, i, got[i], tc.want[i])
				}
			}
		})
	}
}

// TestIsTandemDuplication checks the exactly-one-doubled-letter rule.
func TestIsTandemDuplication(t *testing.T) {
	t.Parallel()

	tests := []struct {
		c, a string
		want bool
	}{
		{"bcaa", "bca", true},
		{"bbca", "bca", true},
		{"bcaaa", "bca", false}, // length differs by two, not one duplication
		{"bca", "bca", false},
		{"bcaa", "bc", false},
		{"bcaaa", "bcaa", true},
		{"bac", "bca", false}, // transposition, not duplication
	}

	for _, tc := range tests {
		t.Run(tc.c+"_"+tc.a, func(t *testing.T) {
			t.Parallel()

			if got := isTandemDuplication(tc.c, tc.a); got != tc.want {
				t.Errorf("isTandemDuplication(%q, %q) = %v, ingin %v", tc.c, tc.a, got, tc.want)
			}
		})
	}
}
