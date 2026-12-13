package engine

import "testing"

// TestFeatureF02 checks userinfo and bare '@' detection.
func TestFeatureF02(t *testing.T) {
	t.Parallel()

	runFeatureTests(t, featureF02, []featureTest{
		{
			name: "userinfo menyerupai domain", raw: "http://google.com@evil.com", triggered: true,
			evidenceHas: []string{"google.com", "evil.com", "menyamar"},
		},
		{
			name: "userinfo menyerupai domain dengan path", raw: "http://google.com@evil.com/login", triggered: true,
			evidenceHas: []string{"google.com", "evil.com"},
		},
		{
			name: "userinfo biasa", raw: "http://user:pass@evil.com/", triggered: true,
			evidenceHas: []string{`"user:pass"`, "evil.com"},
		},
		{
			name: "simbol at tanpa userinfo", raw: "http://@evil.com/", triggered: true,
			evidenceHas: []string{"@", "evil.com"},
		},

		{
			name: "tanpa at", raw: "https://www.bca.co.id/login", triggered: false,
		},
		{
			name: "at di path", raw: "http://example.com/a@b", triggered: false,
		},
		{
			name: "at di query", raw: "http://example.com/a?c=d@e", triggered: false,
		},
		{
			name: "at di path dan query", raw: "http://example.com/a@b?c=d@e", triggered: false,
		},
	})
}
