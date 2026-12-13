package engine

import "testing"

// TestFeatureF07 checks risky-TLD detection against the default list.
func TestFeatureF07(t *testing.T) {
	t.Parallel()

	runFeatureTests(t, featureF07, []featureTest{
		{
			name: "TLD xyz", raw: "http://bca-verifikasi-akun.xyz/login", triggered: true,
			evidenceHas: []string{".xyz", "TLD"},
		},
		{
			name: "TLD top", raw: "https://promo-hadiah.top/", triggered: true,
			evidenceHas: []string{".top"},
		},
		{
			name: "TLD icu", raw: "https://klaim-hadiah.icu/login", triggered: true,
			evidenceHas: []string{".icu"},
		},
		{
			name: "TLD zip", raw: "https://undangan.zip/", triggered: true,
			evidenceHas: []string{".zip"},
		},

		{
			name: "TLD aman co.id", raw: "https://www.bca.co.id/login", triggered: false,
		},
		{
			name: "TLD aman com", raw: "https://google.com/", triggered: false,
		},
		{
			name: "host IP tanpa TLD", raw: "http://192.168.1.5/login", triggered: false,
		},
		{
			name: "localhost tanpa TLD", raw: "http://localhost:3000/", triggered: false,
		},
		{
			name: "kemiripan TLD tapi bukan", raw: "https://contoh.xyz.example.com/", triggered: false,
		},
	})
}
