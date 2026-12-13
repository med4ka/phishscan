package engine

import (
	"fmt"
	"strings"
)

// featureF06 mendeteksi nama brand yang muncul di label domain, subdomain,
// atau path padahal registered domain bukan domain resmi brand tersebut.
var featureF06 = Feature{
	ID:   "F06",
	Name: "Brand di domain tidak resmi",
	Eval: evalF06,
}

// maxEvidenceBrands membatasi brand yang disebut di evidence agar tetap satu
// kalimat yang enak dibaca.
const maxEvidenceBrands = 2

// brandHit mencatat satu kemunculan brand beserta lokasinya.
type brandHit struct {
	brand    Brand
	location string // "domain", "subdomain", atau "path"
}

func evalF06(p ParsedURL, cfg Config) Finding {
	// Tanpa public suffix berarti IP atau host lokal; tidak ada domain
	// terdaftar yang bisa disebut "bukan domain resmi".
	if p.TLD == "" || p.RegisteredDomain == "" {
		return Finding{}
	}

	hits := matchBrands(p, cfg.Brands)
	if len(hits) == 0 {
		return Finding{}
	}

	return Finding{Triggered: true, Evidence: formatBrandEvidence(p, hits)}
}

// matchBrands mengembalikan kemunculan brand terurut sesuai daftar brand,
// satu hit per brand di lokasi paling kuat (domain, lalu subdomain, lalu path).
func matchBrands(p ParsedURL, brands []Brand) []brandHit {
	var domainTokens, subdomainTokens, pathTokens []string

	if label := strings.TrimSuffix(p.RegisteredDomain, "."+p.TLD); label != "" {
		domainTokens = Tokens(label)
	}
	if subs := significantSubdomains(p.Subdomains); len(subs) > 0 {
		subdomainTokens = Tokens(strings.Join(subs, "."))
	}
	pathTokens = Tokens(p.Path)

	var hits []brandHit
	for _, b := range brands {
		// Domain resmi brand sendiri bukan temuan F06.
		if b.isOfficial(p.RegisteredDomain) {
			continue
		}

		switch {
		case hasAnyAlias(domainTokens, b):
			hits = append(hits, brandHit{brand: b, location: "domain"})
		case hasAnyAlias(subdomainTokens, b):
			hits = append(hits, brandHit{brand: b, location: "subdomain"})
		case !b.Strict && hasAnyAlias(pathTokens, b):
			// Alias strict adalah kata umum, jadi hanya dicari di host.
			hits = append(hits, brandHit{brand: b, location: "path"})
		}
	}

	return hits
}

// hasAnyAlias melaporkan apakah salah satu token sama persis dengan alias brand.
func hasAnyAlias(tokens []string, b Brand) bool {
	for _, t := range tokens {
		if b.hasAlias(t) {
			return true
		}
	}
	return false
}

func formatBrandEvidence(p ParsedURL, hits []brandHit) string {
	parts := make([]string, 0, maxEvidenceBrands)
	for i, h := range hits {
		if i == maxEvidenceBrands {
			break
		}
		parts = append(parts, fmt.Sprintf("%s di %s", h.brand.Name, h.location))
	}

	// maxEvidenceBrands == 2, jadi "dan" cukup untuk menggabungkan.
	joined := parts[0]
	if len(parts) == maxEvidenceBrands {
		joined = parts[0] + " dan " + parts[1]
	}

	first := hits[0].brand
	return fmt.Sprintf(
		"Domain terdaftar %q memakai nama brand %s padahal itu bukan domain resminya; domain resmi %s adalah %s.",
		p.RegisteredDomain, joined, first.Name, strings.Join(first.OfficialDomains, " / "))
}
