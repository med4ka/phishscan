package engine

import (
	"fmt"
	"strings"
)

// featureF09 flags an over-long URL or a host with too many hyphens.
var featureF09 = Feature{
	ID:   "F09",
	Name: "URL panjang atau host banyak tanda hubung",
	Eval: evalF09,
}

// evalF09 returns a Finding when the raw URL is too long or the host has too many hyphens.
func evalF09(p ParsedURL, cfg Config) Finding {
	hyphens := strings.Count(p.Host, "-")
	tooLong := len(p.Raw) > cfg.MaxURLLength
	tooManyHyphens := hyphens >= cfg.MaxHostHyphens

	switch {
	case tooLong && tooManyHyphens:
		return Finding{Triggered: true, Evidence: fmt.Sprintf(
			"URL panjangnya %d karakter (batas %d) dan host %s memuat %d tanda hubung (batas %d); keduanya dipakai untuk menyamarkan domain asli.",
			len(p.Raw), cfg.MaxURLLength, p.Host, hyphens, cfg.MaxHostHyphens)}
	case tooLong:
		return Finding{Triggered: true, Evidence: fmt.Sprintf(
			"URL panjangnya %d karakter, melebihi batas wajar %d; URL panjang dipakai untuk menyembunyikan bagian penting dari pandangan korban.",
			len(p.Raw), cfg.MaxURLLength)}
	case tooManyHyphens:
		return Finding{Triggered: true, Evidence: fmt.Sprintf(
			"Host %s memuat %d tanda hubung (batas %d); pola ini lazim dipakai untuk merangkai nama brand palsu.",
			p.Host, hyphens, cfg.MaxHostHyphens)}
	default:
		return Finding{}
	}
}
