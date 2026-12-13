package engine

// Labels returned in Result.Label, as frozen in design.md.
const (
	LabelSafe       = "safe"
	LabelSuspicious = "suspicious"
	LabelPhishing   = "phishing"
)

// Score sums the weights of triggered findings and clamps the total into 0..100.
func Score(findings []Finding) int {
	total := 0
	for _, f := range findings {
		if !f.Triggered {
			continue
		}
		total += f.Weight
	}

	if total < minScore {
		return minScore
	}
	if total > maxScore {
		return maxScore
	}
	return total
}

// label classifies a score using the configured thresholds.
func label(score int, cfg Config) string {
	switch {
	case score >= cfg.ThresholdPhishing:
		return LabelPhishing
	case score >= cfg.ThresholdSuspicious:
		return LabelSuspicious
	default:
		return LabelSafe
	}
}

// Analyze parses raw, runs every feature, and returns the scored Result.
func Analyze(raw string, cfg Config) (Result, error) {
	p, err := Parse(raw)
	if err != nil {
		return Result{}, err
	}

	findings := RunFeatures(p, cfg)
	score := Score(findings)

	return Result{
		URL:       raw,
		Score:     score,
		Label:     label(score, cfg),
		Findings:  findings,
		ConfigVer: cfg.Version,
	}, nil
}
