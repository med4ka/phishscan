package engine

import (
	"fmt"
	"strings"
)

// featureF03 flags hosts with more subdomain levels than the configured maximum.
var featureF03 = Feature{
	ID:   "F03",
	Name: "Subdomain berlebihan",
	Eval: evalF03,
}

// evalF03 returns a Finding when significant subdomains exceed cfg.MaxSubdomains.
func evalF03(p ParsedURL, cfg Config) Finding {
	labels := significantSubdomains(p.Subdomains)
	if len(labels) <= cfg.MaxSubdomains {
		return Finding{}
	}

	return Finding{Triggered: true, Evidence: fmt.Sprintf(
		"Host punya %d subdomain (%s), melebihi batas wajar %d; penumpukan subdomain dipakai untuk mendorong domain asli keluar dari pandangan.",
		len(labels), strings.Join(labels, ", "), cfg.MaxSubdomains)}
}

// significantSubdomains drops one leading "www" label, which is a normal convention.
func significantSubdomains(subdomains []string) []string {
	labels := subdomains
	if len(labels) > 0 && strings.EqualFold(labels[0], "www") {
		labels = labels[1:]
	}
	return labels
}
