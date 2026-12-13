// Package engine berisi logika deteksi phishing yang murni dan deterministik:
// input berupa URL string, output berupa hasil analisis. Tidak ada akses
// jaringan maupun filesystem di package ini (lihat rules.md bagian B.1).
package engine

// Finding merepresentasikan hasil evaluasi satu fitur heuristik (F01-F10).
// Kontrak ini dibekukan oleh design.md bagian 3.
type Finding struct {
	ID        string `json:"id"`   // "F05"
	Name      string `json:"name"` // "Typosquatting brand"
	Triggered bool   `json:"triggered"`
	Weight    int    `json:"weight"`   // bobot yang berlaku
	Evidence  string `json:"evidence"` // "bcaa.co.id mirip 'bca' (jarak 1), domain resmi: bca.co.id"
}

// Result adalah keluaran lengkap satu pemindaian URL. Kontrak ini dibekukan
// oleh design.md bagian 3.
type Result struct {
	URL       string    `json:"url"`
	Score     int       `json:"score"`
	Label     string    `json:"label"` // safe | suspicious | phishing
	Findings  []Finding `json:"findings"`
	ConfigVer int       `json:"config_ver"`
}

// ParsedURL adalah hasil normalisasi URL sebelum fitur dijalankan.
//
// Host selalu bentuk punycode dan lowercase tanpa trailing dot, sedangkan
// HostUnicode menyimpan bentuk asli yang bisa dibaca manusia (berguna untuk
// evidence dan tampilan dashboard).
type ParsedURL struct {
	Raw              string   `json:"raw"`                // input apa adanya
	Scheme           string   `json:"scheme"`             // lowercase, mis. "https"
	SchemeAdded      bool     `json:"scheme_added"`       // true bila skema disintesis oleh Parse
	UserInfo         string   `json:"userinfo,omitempty"` // bagian sebelum '@' apa adanya
	Host             string   `json:"host"`               // punycode + lowercase, tanpa trailing dot
	HostUnicode      string   `json:"host_unicode"`       // bentuk unicode untuk tampilan
	Port             string   `json:"port,omitempty"`     // string agar "tidak ada port" != "port 0"
	IsIPHost         bool     `json:"is_ip_host"`         // true untuk IPv4/IPv6 literal
	RegisteredDomain string   `json:"registered_domain"`  // eTLD+1; fallback ke Host bila publicsuffix gagal
	TLD              string   `json:"tld"`                // public suffix (mis. "co.id", "xyz"); kosong untuk IP/localhost
	Subdomains       []string `json:"subdomains"`         // label di kiri RegisteredDomain, urut kiri ke kanan
	Path             string   `json:"path"`
	Query            string   `json:"query,omitempty"` // tanpa '?', mentah (belum di-decode)
	HasAt            bool     `json:"has_at"`          // ada userinfo / '@' sebelum host
}
