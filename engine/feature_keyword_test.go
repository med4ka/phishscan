package engine

import (
	"slices"
	"testing"
)

// TestFeatureF04 checks phishing keyword detection in host and path.
func TestFeatureF04(t *testing.T) {
	t.Parallel()

	runFeatureTests(t, featureF04, []featureTest{
		{
			name: "kata pancingan di path", raw: "https://bca.co.id/login", triggered: true,
			evidenceHas: []string{"path", "login"},
		},
		{
			name: "kata pancingan di host", raw: "https://login-secure.bca.co.id/", triggered: true,
			evidenceHas: []string{"host", "login", "secure"},
		},
		{
			name: "kata pancingan di host dan path", raw: "https://akun.bca.co.id/verifikasi", triggered: true,
			evidenceHas: []string{"host (akun)", "path (verifikasi)"},
		},
		{
			name: "substring di tengah kata path", raw: "https://example.com/my-account-update", triggered: true,
			evidenceHas: []string{"account", "update"},
		},
		{
			name: "huruf besar di path", raw: "https://example.com/LOGIN", triggered: true,
			evidenceHas: []string{"login"},
		},
		{
			name: "kata pancingan di registered domain", raw: "https://bank-example.com/", triggered: true,
			evidenceHas: []string{"host", "bank"},
		},

		{
			name: "URL bersih", raw: "https://www.bca.co.id/", triggered: false,
		},
		{
			name: "keyword hanya ada di query (tidak dicek)", raw: "https://example.com/produk?login=1", triggered: false,
		},
		{
			name: "keyword ada di userinfo bukan host", raw: "http://login@example.com/", triggered: false,
		},
		{
			name: "hampir mirip tapi tidak substring", raw: "https://example.com/log", triggered: false,
		},
		{
			name: "kata netral", raw: "https://example.com/about-us", triggered: false,
		},
	})
}

// TestFeatureF04HostScope checks the host scope ignores path keywords but keeps host hits.
func TestFeatureF04HostScope(t *testing.T) {
	t.Parallel()

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}
	cfg.KeywordScope = KeywordScopeHost

	runFeatureTestsWithConfig(t, featureF04, cfg, []featureTest{
		{
			name: "kata pancingan di host", raw: "https://login-secure.bca.co.id/", triggered: true,
			evidenceHas: []string{"host", "login", "secure"},
		},
		{
			name: "kata pancingan hanya di path", raw: "https://bca.co.id/login", triggered: false,
		},
		{
			name: "host dan path, hanya host dilaporkan", raw: "https://akun.bca.co.id/verifikasi", triggered: true,
			evidenceHas: []string{"host (akun)"},
		},
		{
			name: "kata bank di domain", raw: "https://bank-example.com/", triggered: true,
			evidenceHas: []string{"host", "bank"},
		},
	})
}

// TestMatchKeywords checks host-first ordering and that empty keywords are skipped.
func TestMatchKeywords(t *testing.T) {
	t.Parallel()

	p := ParsedURL{
		HostUnicode: "akun.bca.co.id",
		Path:        "/Verifikasi/",
	}
	got := matchKeywords(p, []string{"akun", "verifikasi", "login", ""})
	want := []keywordHit{
		{keyword: "akun", location: "host"},
		{keyword: "verifikasi", location: "path"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("matchKeywords() = %v, ingin %v", got, want)
	}
}

// TestMatchKeywordsIDN checks keywords are matched against the unicode host.
func TestMatchKeywordsIDN(t *testing.T) {
	t.Parallel()

	p := ParsedURL{
		Host:        "xn--bcher-kva.de",
		HostUnicode: "bücher.de",
	}
	got := matchKeywords(p, []string{"bücher", "bcher"})
	want := []keywordHit{{keyword: "bücher", location: "host"}}
	if !slices.Equal(got, want) {
		t.Errorf("matchKeywords() = %v, ingin %v", got, want)
	}
}
