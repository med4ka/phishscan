package engine

import "fmt"

// featureF08 flags an explicit plain-HTTP scheme, where traffic is not encrypted.
var featureF08 = Feature{
	ID:   "F08",
	Name: "Tanpa HTTPS",
	Eval: evalF08,
}

// evalF08 returns a Finding for an explicit "http" scheme; a synthesized scheme is not counted.
func evalF08(p ParsedURL, _ Config) Finding {
	if p.Scheme != "http" || p.SchemeAdded {
		return Finding{}
	}

	return Finding{Triggered: true, Evidence: fmt.Sprintf(
		"URL memakai skema http:// tanpa enkripsi untuk host %s; situs resmi umumnya memakai https://.", p.Host)}
}
