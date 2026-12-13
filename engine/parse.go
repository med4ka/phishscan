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

// ErrEmptyURL is returned when the input is empty or only whitespace.
var ErrEmptyURL = errors.New("empty URL")

// ErrMissingHost is returned when the URL has no host, e.g. "http://".
var ErrMissingHost = errors.New("missing host")

// defaultScheme is the scheme added when the input has none.
const defaultScheme = "http"

// Parse normalizes a raw URL string into a ParsedURL without any network access.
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
	input = normalizeAuthoritySlashes(input)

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
		// Canonical form: IPv4 stays dotted-quad, IPv6 is shortened.
		p.IsIPHost = true
		p.Host = ip.String()
		p.HostUnicode = p.Host
	} else if isASCII(host) {
		// ASCII hosts skip punycode but still try to decode "xn--" labels for display.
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

// normalizeAuthoritySlashes turns backslashes in the authority into slashes, like browsers do.
func normalizeAuthoritySlashes(input string) string {
	i := strings.Index(input, "://")
	if i < 0 {
		return input
	}
	start := i + 3
	end := len(input)
	if j := strings.IndexAny(input[start:], "/?#"); j >= 0 {
		end = start + j
	}
	authority := strings.ReplaceAll(input[start:end], `\`, "/")
	return input[:start] + authority + input[end:]
}

// isASCII reports whether every byte of s is below 0x80.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// decodeUnicode returns the unicode form of host, falling back to host on decode failure.
func decodeUnicode(host string) string {
	u, err := idna.Lookup.ToUnicode(host)
	if err != nil {
		return host
	}
	return u
}

// hasAtInAuthority reports whether '@' appears in the authority before path, query, or fragment.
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

// splitDomain splits host into eTLD+1, public suffix, and subdomain labels.
func splitDomain(host string, isIP bool) (registered, tld string, subdomains []string) {
	subdomains = []string{} // non-nil so JSON serializes as [] rather than null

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
