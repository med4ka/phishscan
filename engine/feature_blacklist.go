package engine

import "fmt"

// featureF10 flags a host that matches the configured blacklist.
var featureF10 = Feature{
	ID:   "F10",
	Name: "Domain di blacklist",
	Eval: evalF10,
}

// evalF10 returns a Finding when the host or its registered domain is blacklisted.
func evalF10(p ParsedURL, cfg Config) Finding {
	for _, entry := range cfg.Blacklist {
		if matchBlacklist(p, entry) {
			return Finding{Triggered: true, Evidence: fmt.Sprintf(
				"Host %s cocok dengan entri blacklist %q; domain ini sudah tercatat sebagai sumber phishing.", p.Host, entry)}
		}
	}
	return Finding{}
}

// matchBlacklist reports whether entry equals Host, equals RegisteredDomain, or is a suffix host of Host.
func matchBlacklist(p ParsedURL, entry string) bool {
	if entry == "" {
		return false
	}
	if p.Host == entry || p.RegisteredDomain == entry {
		return true
	}
	return len(p.Host) > len(entry) && p.Host[len(p.Host)-len(entry)-1:] == "."+entry
}
