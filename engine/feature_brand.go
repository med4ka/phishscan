package engine

import (
	"fmt"
	"strings"
)

// featureF06 flags a brand alias used outside that brand's registered domain.
var featureF06 = Feature{
	ID:   "F06",
	Name: "Brand di domain tidak resmi",
	Eval: evalF06,
}

// maxEvidenceBrands caps how many brands the evidence sentence mentions.
const maxEvidenceBrands = 2

// brandHit records one matched brand and where the alias appeared.
type brandHit struct {
	brand    Brand
	location string
}

// evalF06 returns a Finding when a brand alias appears on a non-official domain.
func evalF06(p ParsedURL, cfg Config) Finding {
	// No public suffix means IP or local host, so there is no registered domain.
	if p.TLD == "" || p.RegisteredDomain == "" {
		return Finding{}
	}

	hits := matchBrands(p, cfg.Brands)
	if len(hits) == 0 {
		return Finding{}
	}

	return Finding{Triggered: true, Evidence: formatBrandEvidence(p, hits)}
}

// matchBrands returns one hit per brand at its strongest location: domain, subdomain, path.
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
		if b.isOfficial(p.RegisteredDomain) {
			continue
		}

		switch {
		case hasAnyAlias(domainTokens, b):
			hits = append(hits, brandHit{brand: b, location: "domain"})
		case hasAnyAlias(subdomainTokens, b):
			hits = append(hits, brandHit{brand: b, location: "subdomain"})
		case !b.Strict && hasAnyAlias(pathTokens, b): // strict aliases are common words, host only
			hits = append(hits, brandHit{brand: b, location: "path"})
		}
	}

	return hits
}

// hasAnyAlias reports whether any token exactly equals one of the brand aliases.
func hasAnyAlias(tokens []string, b Brand) bool {
	for _, t := range tokens {
		if b.hasAlias(t) {
			return true
		}
	}
	return false
}

// formatBrandEvidence builds the one-sentence Indonesian evidence for F06.
func formatBrandEvidence(p ParsedURL, hits []brandHit) string {
	parts := make([]string, 0, maxEvidenceBrands)
	for i, h := range hits {
		if i == maxEvidenceBrands {
			break
		}
		parts = append(parts, fmt.Sprintf("%s di %s", h.brand.Name, h.location))
	}

	joined := parts[0]
	if len(parts) == maxEvidenceBrands {
		joined = parts[0] + " dan " + parts[1]
	}

	first := hits[0].brand
	return fmt.Sprintf(
		"Domain terdaftar %q memakai nama brand %s padahal itu bukan domain resminya; domain resmi %s adalah %s.",
		p.RegisteredDomain, joined, first.Name, strings.Join(first.OfficialDomains, " / "))
}
