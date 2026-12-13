package engine

import (
	"fmt"
	"strings"
)

// featureF03 mendeteksi subdomain berlebihan. Satu label "www" paling kiri
// tidak dihitung karena itu konvensi normal, bukan indikasi phishing.
var featureF03 = Feature{
	ID:   "F03",
	Name: "Subdomain berlebihan",
	Eval: evalF03,
}

func evalF03(p ParsedURL, cfg Config) Finding {
	labels := significantSubdomains(p.Subdomains)
	if len(labels) <= cfg.MaxSubdomains {
		return Finding{}
	}

	return Finding{Triggered: true, Evidence: fmt.Sprintf(
		"Host punya %d subdomain (%s), melebihi batas wajar %d; penumpukan subdomain dipakai untuk mendorong domain asli keluar dari pandangan.",
		len(labels), strings.Join(labels, ", "), cfg.MaxSubdomains)}
}

// significantSubdomains membuang satu label "www" di posisi paling kiri.
func significantSubdomains(subdomains []string) []string {
	labels := subdomains
	if len(labels) > 0 && strings.EqualFold(labels[0], "www") {
		labels = labels[1:]
	}
	return labels
}
