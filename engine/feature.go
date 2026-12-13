package engine

import "sort"

// disabledEvidence is the evidence text used when a feature is turned off in config.
const disabledEvidence = "Fitur dinonaktifkan di konfigurasi."

// Feature is one detection rule with a stable ID and an evaluation contract.
type Feature struct {
	ID   string
	Name string
	Eval func(ParsedURL, Config) Finding
}

// Features is the registry of implemented detection rules in declaration order.
var Features = []Feature{
	featureF01,
	featureF02,
	featureF03,
	featureF04,
	featureF05,
	featureF06,
	featureF07,
	featureF08,
	featureF09,
	featureF10,
}

// RunFeatures evaluates every registered feature and returns one Finding per feature, ID-sorted.
func RunFeatures(p ParsedURL, cfg Config) []Finding {
	return runFeatures(Features, p, cfg)
}

// runFeatures evaluates the given features, sorting findings by ID and filling metadata.
func runFeatures(features []Feature, p ParsedURL, cfg Config) []Finding {
	ordered := make([]Feature, len(features))
	copy(ordered, features)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })

	findings := make([]Finding, 0, len(ordered))
	for _, f := range ordered {
		// A disabled feature skips Eval entirely and reports weight 0.
		if cfg.isDisabled(f.ID) {
			findings = append(findings, Finding{
				ID:       f.ID,
				Name:     f.Name,
				Evidence: disabledEvidence,
			})
			continue
		}

		finding := f.Eval(p, cfg)
		finding.ID = f.ID
		finding.Name = f.Name
		finding.Weight = cfg.weightFor(f.ID) // set even when inactive, so weight 0 stays distinguishable
		findings = append(findings, finding)
	}
	return findings
}
