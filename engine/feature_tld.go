package engine

import (
	"fmt"
	"slices"
)

// featureF07 flags a host whose public suffix is on the configured risky TLD list.
var featureF07 = Feature{
	ID:   "F07",
	Name: "TLD berisiko",
	Eval: evalF07,
}

// evalF07 returns a Finding when p.TLD is listed in cfg.RiskyTLDs.
func evalF07(p ParsedURL, cfg Config) Finding {
	if p.TLD == "" {
		return Finding{}
	}
	if !slices.Contains(cfg.RiskyTLDs, p.TLD) {
		return Finding{}
	}

	return Finding{Triggered: true, Evidence: fmt.Sprintf(
		"Domain memakai TLD .%s yang sering dipakai kampanye phishing karena murah dan mudah didaftarkan.", p.TLD)}
}
