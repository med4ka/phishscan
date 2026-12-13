package engine

import (
	"strings"
	"testing"
)

// TestFeatureF09 checks the URL length and host hyphen thresholds.
func TestFeatureF09(t *testing.T) {
	t.Parallel()

	longPath := "/" + strings.Repeat("a", 90)

	runFeatureTests(t, featureF09, []featureTest{
		{
			name: "URL terlalu panjang", raw: "https://example.com" + longPath, triggered: true,
			evidenceHas: []string{"panjangnya", "batas"},
		},
		{
			name: "host banyak tanda hubung", raw: "https://login-secure-akun-bca.example.com/", triggered: true,
			evidenceHas: []string{"tanda hubung", "(batas 3)"},
		},
		{
			name: "panjang dan banyak tanda hubung", raw: "https://login-secure-akun-bca.example.com" + longPath, triggered: true,
			evidenceHas: []string{"panjangnya", "tanda hubung"},
		},

		{
			name: "URL pendek dan host wajar", raw: "https://www.bca.co.id/login", triggered: false,
		},
		{
			name: "dua tanda hubung masih di bawah batas", raw: "https://login-akun.example.com/", triggered: false,
		},
		{
			name: "URL tepat di batas panjang", raw: "https://example.com/" + strings.Repeat("a", 55), triggered: false,
		},
		{
			name: "host IP", raw: "http://192.168.1.5/", triggered: false,
		},
	})
}
