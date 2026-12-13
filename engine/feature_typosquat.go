package engine

import (
	"fmt"
	"strings"
)

// featureF05 flags a registered domain (or token in it) close to a brand alias.
var featureF05 = Feature{
	ID:   "F05",
	Name: "Typosquatting brand",
	Eval: evalF05,
}

// shortAliasMaxLen, editDistMaxShort, editDistMaxLong, and minCandidateLen tune F05 matching.
const (
	shortAliasMaxLen = 4
	editDistMaxShort = 10 // aliases up to this length allow edit distance 1
	editDistMaxLong  = 2  // longer aliases allow edit distance 2
	minCandidateLen  = 3
)

// similarityKind is the kind of similarity F05 found between a candidate and an alias.
type similarityKind int

// similarityNone, similarityHomoglyph, similarityTandem, and similarityEditDistance list the kinds.
const (
	similarityNone similarityKind = iota
	similarityHomoglyph
	similarityTandem
	similarityEditDistance
)

// String returns the Indonesian label for the similarity kind.
func (k similarityKind) String() string {
	switch k {
	case similarityHomoglyph:
		return "homoglyph"
	case similarityTandem:
		return "huruf berulang"
	case similarityEditDistance:
		return "jarak edit"
	default:
		return "tidak ada"
	}
}

// typosquatHit records one F05 match between a candidate, a brand, and an alias.
type typosquatHit struct {
	candidate string
	brand     Brand
	alias     string
	kind      similarityKind
	distance  int
}

// evalF05 returns a Finding when the registered domain label mimics a brand alias.
func evalF05(p ParsedURL, cfg Config) Finding {
	// No public suffix means IP or a bare name such as localhost, with no label to compare.
	if p.TLD == "" || p.RegisteredDomain == "" {
		return Finding{}
	}

	label := strings.TrimSuffix(p.RegisteredDomain, "."+p.TLD)
	if label == "" {
		return Finding{}
	}

	hit, ok := findTyposquat(label, p.RegisteredDomain, cfg.Brands)
	if !ok {
		return Finding{}
	}

	return Finding{Triggered: true, Evidence: formatTyposquatEvidence(hit)}
}

// findTyposquat returns the first deterministic match over brands, aliases, and candidates.
func findTyposquat(label, registeredDomain string, brands []Brand) (typosquatHit, bool) {
	for _, b := range brands {
		// An official domain is not typosquatting; F06 covers brand use there.
		if b.isOfficial(registeredDomain) {
			continue
		}

		for _, c := range typosquatCandidates(label) {
			for _, a := range b.Aliases {
				kind, dist := compareAlias(c, a)
				if kind == similarityNone {
					continue
				}
				return typosquatHit{
					candidate: c,
					brand:     b,
					alias:     a,
					kind:      kind,
					distance:  dist,
				}, true
			}
		}
	}

	return typosquatHit{}, false
}

// typosquatCandidates returns the full label followed by its long-enough unique tokens.
func typosquatCandidates(label string) []string {
	candidates := []string{label}
	seen := map[string]struct{}{label: {}}

	for _, token := range Tokens(label) {
		if len(token) < minCandidateLen {
			continue
		}
		if _, ok := seen[token]; ok {
			continue
		}
		seen[token] = struct{}{}
		candidates = append(candidates, token)
	}

	return candidates
}

// compareAlias reports whether candidate c resembles alias a and by which rule.
func compareAlias(c, a string) (similarityKind, int) {
	// Exact equality is left to F06 so the same signal is not counted twice.
	if c == a {
		return similarityNone, 0
	}

	fc := FoldConfusables(c)
	fa := FoldConfusables(a)

	if len(a) <= shortAliasMaxLen {
		// Short aliases (bca, ovo, dana) would match too many real domains via edit distance.
		if fc == fa {
			return similarityHomoglyph, 0
		}
		if isTandemDuplication(c, a) {
			return similarityTandem, 0
		}
		return similarityNone, 0
	}

	limit := 1
	if len(a) > editDistMaxShort {
		limit = editDistMaxLong
	}

	dist := EditDistance(fc, fa)
	if dist > limit {
		return similarityNone, 0
	}
	if fc == fa {
		return similarityHomoglyph, 0
	}
	return similarityEditDistance, dist
}

// isTandemDuplication reports whether c equals a with exactly one letter doubled.
func isTandemDuplication(c, a string) bool {
	if len(c) != len(a)+1 {
		return false
	}

	for i := 0; i < len(c)-1; i++ {
		if c[i] != c[i+1] {
			continue
		}
		if c[:i]+c[i+1:] == a {
			return true
		}
	}

	return false
}

// formatTyposquatEvidence builds the one-sentence Indonesian evidence for F05.
func formatTyposquatEvidence(hit typosquatHit) string {
	official := strings.Join(hit.brand.OfficialDomains, " / ")

	switch hit.kind {
	case similarityHomoglyph:
		return fmt.Sprintf(
			"Domain %q mirip %s (alias %q) secara homoglyph setelah karakter mirip dinormalkan; domain resmi %s adalah %s.",
			hit.candidate, hit.brand.Name, hit.alias, hit.brand.Name, official)
	case similarityTandem:
		return fmt.Sprintf(
			"Domain %q mirip %s (alias %q) karena satu huruf diulang (huruf berulang); domain resmi %s adalah %s.",
			hit.candidate, hit.brand.Name, hit.alias, hit.brand.Name, official)
	default:
		return fmt.Sprintf(
			"Domain %q mirip %s (alias %q) dengan jarak edit %d; domain resmi %s adalah %s.",
			hit.candidate, hit.brand.Name, hit.alias, hit.distance, hit.brand.Name, official)
	}
}
