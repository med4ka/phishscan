// Package engine contains the pure, deterministic phishing heuristics (no network, no filesystem).
package engine

// Finding is the result of evaluating one heuristic feature, as frozen in design.md.
type Finding struct {
	ID        string `json:"id"`   // e.g. "F05"
	Name      string `json:"name"` // e.g. "Typosquatting brand"
	Triggered bool   `json:"triggered"`
	Weight    int    `json:"weight"`   // effective weight from config
	Evidence  string `json:"evidence"` // human-readable reason, in Indonesian
}

// Result is the full output of one URL scan, as frozen in design.md.
type Result struct {
	URL       string    `json:"url"`
	Score     int       `json:"score"`
	Label     string    `json:"label"` // safe | suspicious | phishing
	Findings  []Finding `json:"findings"`
	ConfigVer int       `json:"config_ver"`
}

// ParsedURL is a normalized URL with punycode Host and human-readable HostUnicode.
type ParsedURL struct {
	Raw              string   `json:"raw"`                // input exactly as given
	Scheme           string   `json:"scheme"`             // lowercase, e.g. "https"
	SchemeAdded      bool     `json:"scheme_added"`       // true when Parse synthesized the scheme
	UserInfo         string   `json:"userinfo,omitempty"` // raw text before '@'
	Host             string   `json:"host"`               // punycode, lowercase, no trailing dot
	HostUnicode      string   `json:"host_unicode"`       // unicode form for display
	Port             string   `json:"port,omitempty"`     // string so "no port" differs from "port 0"
	IsIPHost         bool     `json:"is_ip_host"`         // true for IPv4/IPv6 literals
	RegisteredDomain string   `json:"registered_domain"`  // eTLD+1, falling back to Host
	TLD              string   `json:"tld"`                // public suffix; empty for IP or localhost
	Subdomains       []string `json:"subdomains"`         // labels left of RegisteredDomain
	Path             string   `json:"path"`
	Query            string   `json:"query,omitempty"` // raw, without '?', not decoded
	HasAt            bool     `json:"has_at"`          // userinfo or '@' before the host
}
