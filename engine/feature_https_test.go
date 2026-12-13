package engine

import "testing"

// TestFeatureF08 checks that only an explicit http scheme triggers the finding.
func TestFeatureF08(t *testing.T) {
	t.Parallel()

	runFeatureTests(t, featureF08, []featureTest{
		{
			name: "http eksplisit", raw: "http://bca.co.id/login", triggered: true,
			evidenceHas: []string{"http://", "bca.co.id"},
		},
		{
			name: "http tanpa path", raw: "http://example.com/", triggered: true,
			evidenceHas: []string{"http://"},
		},
		{
			name: "http dengan port", raw: "http://example.com:8080/login", triggered: true,
			evidenceHas: []string{"http://", "example.com"},
		},

		{
			name: "https", raw: "https://www.bca.co.id/login", triggered: false,
		},
		{
			name: "skema disintesis tidak dihitung", raw: "bca.co.id/login", triggered: false,
		},
		{
			name: "skema lain", raw: "ftp://example.com/file", triggered: false,
		},
	})
}
