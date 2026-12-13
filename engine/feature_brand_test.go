package engine

import (
	"strings"
	"testing"
)

// TestFeatureF06 checks brand detection across domain, subdomain, and path.
func TestFeatureF06(t *testing.T) {
	t.Parallel()

	runFeatureTests(t, featureF06, []featureTest{
		{
			name: "alias brand di label domain", raw: "http://bca-verifikasi-akun.xyz/login", triggered: true,
			evidenceHas: []string{"BCA", "di domain", "bca.co.id"},
		},
		{
			name: "alias brand di subdomain", raw: "http://bca.login-aman.com/login", triggered: true,
			evidenceHas: []string{"BCA", "di subdomain", "bca.co.id"},
		},
		{
			name: "www tidak dihitung, brand di subdomain berikutnya", raw: "http://www.tokopedia.contoh.com/", triggered: true,
			evidenceHas: []string{"Tokopedia", "di subdomain", "tokopedia.com"},
		},
		{
			name: "brand non-strict di path", raw: "http://contoh.com/tokopedia/login", triggered: true,
			evidenceHas: []string{"Tokopedia", "di path"},
		},
		{
			name: "brand strict tetap dicari di host", raw: "http://dana-aman.com/", triggered: true,
			evidenceHas: []string{"DANA", "di domain", "dana.id"},
		},
		{
			name: "dua brand disebut, brand ketiga tidak", raw: "http://bca-mandiri-bri-tokopedia.com/", triggered: true,
			evidenceHas: []string{"BCA di domain dan Mandiri di domain", "bca.co.id"},
		},

		{
			name: "domain resmi bca", raw: "https://www.bca.co.id/login", triggered: false,
		},
		{
			name: "alias di subdomain domain resmi", raw: "https://bca.klikbca.com/", triggered: false,
		},
		{
			name: "alias strict hanya di path", raw: "http://contoh.com/dana/transfer", triggered: false,
		},
		{
			name: "kata inggris biasa", raw: "http://bridge.com/", triggered: false,
		},
		{
			name: "localhost tanpa tld", raw: "http://localhost:3000/bca", triggered: false,
		},
		{
			name: "host IP", raw: "http://192.168.1.5/login", triggered: false,
		},
	})
}

// TestFormatBrandEvidenceCapsAtTwo checks the evidence mentions at most two brands.
func TestFormatBrandEvidenceCapsAtTwo(t *testing.T) {
	t.Parallel()

	p, err := Parse("http://bca-mandiri-bri-tokopedia.com/")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}

	got := runFeature(featureF06, p, cfg)
	if !got.Triggered {
		t.Fatalf("Triggered = false, ingin true (evidence: %q)", got.Evidence)
	}
	if n := strings.Count(got.Evidence, " di domain"); n != 2 {
		t.Errorf("jumlah brand di evidence = %d, ingin 2: %q", n, got.Evidence)
	}
	if !strings.Contains(got.Evidence, "BRI") {
		return
	}
	t.Errorf("evidence memuat brand ketiga (BRI): %q", got.Evidence)
}

// TestMatchBrandsOrder checks one hit per brand at the strongest location.
func TestMatchBrandsOrder(t *testing.T) {
	t.Parallel()

	p, err := Parse("http://bca.contoh.com/bca/login")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	cfg, err := DefaultConfig()
	if err != nil {
		t.Fatalf("DefaultConfig() error: %v", err)
	}

	hits := matchBrands(p, cfg.Brands)
	if len(hits) != 1 {
		t.Fatalf("len(hits) = %d, ingin 1", len(hits))
	}
	if hits[0].brand.Name != "BCA" || hits[0].location != "subdomain" {
		t.Errorf("hit = %+v, ingin BCA di subdomain", hits[0])
	}
}
