package engine

import (
	"fmt"
	"sort"
	"strings"
)

// featureF04 flags configured phishing keywords found in the host or path.
var featureF04 = Feature{
	ID:   "F04",
	Name: "Kata pancingan",
	Eval: evalF04,
}

// keywordHit records one matched keyword and where it was found.
type keywordHit struct {
	keyword  string
	location string
}

// evalF04 returns a Finding for phishing keywords within the configured keyword scope.
func evalF04(p ParsedURL, cfg Config) Finding {
	match := matchKeywords(p, cfg.PhishingKeywords)
	if cfg.keywordScope() == KeywordScopeHost {
		// Keep host hits only; in-place filter is safe because writes never outrun reads.
		hostOnly := match[:0]
		for _, m := range match {
			if m.location == "host" {
				hostOnly = append(hostOnly, m)
			}
		}
		match = hostOnly
	}
	if len(match) == 0 {
		return Finding{}
	}

	var hostHits, pathHits []string
	for _, m := range match {
		if m.location == "host" {
			hostHits = append(hostHits, m.keyword)
			continue
		}
		pathHits = append(pathHits, m.keyword)
	}

	var parts []string
	if len(hostHits) > 0 {
		parts = append(parts, fmt.Sprintf("di host (%s)", strings.Join(hostHits, ", ")))
	}
	if len(pathHits) > 0 {
		parts = append(parts, fmt.Sprintf("di path (%s)", strings.Join(pathHits, ", ")))
	}

	return Finding{Triggered: true, Evidence: fmt.Sprintf(
		"URL memuat kata pancingan %s; kata seperti ini dipakai untuk menekan korban agar segera bertindak.",
		strings.Join(parts, " dan "))}
}

// matchKeywords returns unique keyword hits, case-insensitive, host hits first.
func matchKeywords(p ParsedURL, keywords []string) []keywordHit {
	// Compare against the unicode host so accented keywords still match punycode.
	host := strings.ToLower(p.HostUnicode)
	path := strings.ToLower(p.Path)

	var hits []keywordHit
	for _, kw := range keywords {
		if kw == "" {
			continue
		}
		if strings.Contains(host, kw) {
			hits = append(hits, keywordHit{keyword: kw, location: "host"})
		}
		if strings.Contains(path, kw) {
			hits = append(hits, keywordHit{keyword: kw, location: "path"})
		}
	}

	sort.Slice(hits, func(i, j int) bool {
		if hits[i].location != hits[j].location {
			return hits[i].location == "host"
		}
		return hits[i].keyword < hits[j].keyword
	})
	return hits
}
