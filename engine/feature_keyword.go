package engine

import (
	"fmt"
	"sort"
	"strings"
)

// featureF04 mendeteksi kata pancingan dari config pada label host dan path.
// Satu trigger saja (bobot tetap), bukan per kata.
var featureF04 = Feature{
	ID:   "F04",
	Name: "Kata pancingan",
	Eval: evalF04,
}

// keywordHit mencatat satu kata pancingan yang cocok beserta lokasinya.
type keywordHit struct {
	keyword  string
	location string // "host" atau "path"
}

func evalF04(p ParsedURL, cfg Config) Finding {
	match := matchKeywords(p, cfg.PhishingKeywords)
	if len(match) == 0 {
		return Finding{}
	}

	// Kelompokkan per lokasi agar evidence tetap satu kalimat yang enak dibaca.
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

// matchKeywords mencocokkan setiap keyword secara case-insensitive sebagai
// substring, lalu mengembalikan hit unik (keyword + lokasi) yang terurut.
func matchKeywords(p ParsedURL, keywords []string) []keywordHit {
	// Host dibandingkan dalam bentuk unicode supaya keyword beraksen (mis.
	// "verifikasi") tetap bisa cocok walau host tersimpan sebagai punycode.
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

	// Urutkan agar evidence deterministik: lokasi host dulu, lalu alfabetis.
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].location != hits[j].location {
			return hits[i].location == "host"
		}
		return hits[i].keyword < hits[j].keyword
	})
	return hits
}
