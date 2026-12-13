package engine

import (
	"fmt"
	"strings"
)

// featureF05 mendeteksi typosquatting: registered domain (atau token di
// dalamnya) yang mirip alias brand, padahal domainnya bukan milik brand itu.
var featureF05 = Feature{
	ID:   "F05",
	Name: "Typosquatting brand",
	Eval: evalF05,
}

// minAliasLen adalah panjang alias minimum agar aturan "alias pendek" dipakai.
// Alias <= 4 huruf terlalu rawan false positive untuk jarak edit biasa.
const (
	shortAliasMaxLen = 4
	editDistMaxShort = 10 // alias <= 10 huruf: batas jarak edit 1
	editDistMaxLong  = 2  // alias > 10 huruf: batas jarak edit 2
	minCandidateLen  = 3
)

// similarityKind adalah jenis kemiripan yang ditemukan F05.
type similarityKind int

const (
	similarityNone similarityKind = iota
	similarityHomoglyph
	similarityTandem
	similarityEditDistance
)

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

// typosquatHit menyimpan satu kecocokan F05.
type typosquatHit struct {
	candidate string
	brand     Brand
	alias     string
	kind      similarityKind
	distance  int
}

func evalF05(p ParsedURL, cfg Config) Finding {
	// Tanpa TLD berarti host adalah IP atau nama tanpa public suffix
	// (mis. localhost); tidak ada label domain untuk dibandingkan.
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

// findTyposquat mencari kecocokan pertama (deterministik: urut brand lalu
// alias lalu kandidat) antara kandidat dari label dan alias brand.
func findTyposquat(label, registeredDomain string, brands []Brand) (typosquatHit, bool) {
	for _, b := range brands {
		// Domain resmi brand sendiri bukan typosquatting; itu wilayah F06.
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

// typosquatCandidates mengembalikan label penuh diikuti token-tokennya yang
// cukup panjang, tanpa duplikat. Label penuh diuji lebih dulu karena paling
// mencerminkan domain sebenarnya.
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

// compareAlias menentukan apakah kandidat c mirip alias a, dan dengan cara apa.
func compareAlias(c, a string) (similarityKind, int) {
	// Kecocokan persis ditangani F06 supaya tidak dihitung dua kali.
	if c == a {
		return similarityNone, 0
	}

	fc := FoldConfusables(c)
	fa := FoldConfusables(a)

	if len(a) <= shortAliasMaxLen {
		// Alias pendek (bca, ovo, dana): jarak edit biasa akan mencocokkan
		// terlalu banyak domain sah, jadi hanya dua pola yang diterima.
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

// isTandemDuplication melaporkan apakah c adalah a dengan tepat satu huruf
// diulang berdampingan (mis. bca -> bcaa, bbca). Ini pola umum saat mengetik
// cepat, dan sengaja dibedakan dari jarak edit agar alias pendek tetap ketat.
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
