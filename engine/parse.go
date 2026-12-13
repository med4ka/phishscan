package engine

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
)

// ErrEmptyURL dikembalikan bila input kosong atau hanya berisi spasi.
var ErrEmptyURL = errors.New("empty URL")

// ErrMissingHost dikembalikan bila URL tidak punya host (mis. "http://").
var ErrMissingHost = errors.New("missing host")

// defaultScheme dipakai bila input tidak memuat skema.
const defaultScheme = "http"

// Parse menormalkan raw menjadi ParsedURL. Fungsi ini murni: hasilnya hanya
// bergantung pada input, tanpa jaringan, dan stabil antar pemanggilan.
//
// Aturan normalisasi:
//   - spasi di awal/akhir dibuang; input kosong ditolak;
//   - skema "http://" ditambahkan bila tidak ada skema (ditandai SchemeAdded);
//   - host di-lowercase dan trailing dot dibuang;
//   - IDN dikonversi ke punycode (Host), bentuk unicode disimpan di HostUnicode;
//   - IPv4/IPv6 literal dideteksi dan ditandai IsIPHost;
//   - RegisteredDomain/TLD memakai public suffix list; bila gagal (localhost, IP)
//     RegisteredDomain = Host dan TLD kosong, tanpa error.
func Parse(raw string) (ParsedURL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ParsedURL{}, fmt.Errorf("parse %q: %w", raw, ErrEmptyURL)
	}

	p := ParsedURL{Raw: raw}
	input := trimmed
	if !strings.Contains(trimmed, "://") {
		input = defaultScheme + "://" + trimmed
		p.SchemeAdded = true
	}

	u, err := url.Parse(input)
	if err != nil {
		return ParsedURL{}, fmt.Errorf("invalid URL %q: %w", raw, err)
	}

	host := strings.TrimRight(strings.ToLower(u.Hostname()), ".")
	if host == "" {
		return ParsedURL{}, fmt.Errorf("parse %q: %w", raw, ErrMissingHost)
	}

	p.Scheme = strings.ToLower(u.Scheme)
	p.Port = u.Port()
	p.Path = u.Path
	p.Query = u.RawQuery
	if u.User != nil {
		p.UserInfo = u.User.String()
	}
	p.HasAt = u.User != nil || hasAtInAuthority(input)

	if ip := net.ParseIP(host); ip != nil {
		// Bentuk kanonik: IPv4 tetap dotted-quad, IPv6 jadi bentuk ringkas.
		p.IsIPHost = true
		p.Host = ip.String()
		p.HostUnicode = p.Host
	} else if isASCII(host) {
		// Host ASCII tidak perlu dipunycode; tetap coba decode label "xn--"
		// supaya bentuk unicode tersedia. Gagal decode bukan alasan menolak URL
		// (mis. host ber-underscore yang tidak dikenal profil Lookup).
		p.Host = host
		p.HostUnicode = decodeUnicode(host)
	} else {
		ascii, err := idna.Lookup.ToASCII(host)
		if err != nil {
			return ParsedURL{}, fmt.Errorf("invalid URL %q: punycode host %q: %w", raw, host, err)
		}
		p.Host = ascii
		p.HostUnicode = decodeUnicode(ascii)
	}

	p.RegisteredDomain, p.TLD, p.Subdomains = splitDomain(p.Host, p.IsIPHost)

	return p, nil
}

// isASCII melaporkan apakah seluruh byte host < 0x80.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// decodeUnicode mengembalikan bentuk unicode dari host (punycode "xn--"
// didekode). Bila dekode gagal, host asli dikembalikan agar Parse tidak
// menolak host yang secara sintaks tetap valid.
func decodeUnicode(host string) string {
	u, err := idna.Lookup.ToUnicode(host)
	if err != nil {
		return host
	}
	return u
}

// hasAtInAuthority melaporkan apakah ada karakter '@' di bagian authority
// (antara "scheme://" dan path/query/fragment). Dipakai sebagai jaring pengaman
// karena url.Parse sudah memindahkan '@' ke User, termasuk userinfo kosong.
func hasAtInAuthority(s string) bool {
	i := strings.Index(s, "//")
	if i < 0 {
		return false
	}
	authority := s[i+2:]
	if j := strings.IndexAny(authority, "/?#"); j >= 0 {
		authority = authority[:j]
	}
	return strings.Contains(authority, "@")
}

// splitDomain memecah host menjadi registered domain (eTLD+1), public suffix,
// dan label subdomain. Untuk IP atau host tanpa public suffix yang dikenal
// (mis. "localhost"), registered domain jatuh ke host itu sendiri.
func splitDomain(host string, isIP bool) (registered, tld string, subdomains []string) {
	subdomains = []string{} // selalu non-nil supaya JSON keluar sebagai [] bukan null

	if isIP {
		return host, "", subdomains
	}

	etld1, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil {
		return host, "", subdomains
	}

	suffix, _ := publicsuffix.PublicSuffix(host)

	if host != etld1 {
		prefix := strings.TrimSuffix(host, etld1)
		prefix = strings.TrimSuffix(prefix, ".")
		if prefix != "" {
			subdomains = strings.Split(prefix, ".")
		}
	}

	return etld1, suffix, subdomains
}
