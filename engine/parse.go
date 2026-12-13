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

// ErrUnsupportedScheme is returned for any scheme other than http, https, and ftp.
var ErrUnsupportedScheme = errors.New("unsupported scheme")

// ErrURLTooLong is returned when the raw input exceeds maxURLBytes.
var ErrURLTooLong = errors.New("URL too long")

// ErrControlChar is returned for control characters browsers reject instead of stripping.
var ErrControlChar = errors.New("control character in URL")

// maxURLBytes bounds the input so a pathological string cannot cost more than a normal scan.
const maxURLBytes = 8192

// defaultScheme is the scheme added when the input has none.
const defaultScheme = "http"

// Parse normalizes a raw URL string into a ParsedURL without any network access.
func Parse(raw string) (ParsedURL, error) {
	if len(raw) > maxURLBytes {
		return ParsedURL{}, fmt.Errorf("parse %.64q...: %w: %d > %d byte", raw, ErrURLTooLong, len(raw), maxURLBytes)
	}

	trimmed := stripLineBreaks(raw)
	if i := firstControlChar(trimmed); i >= 0 {
		return ParsedURL{}, fmt.Errorf("parse %q: %w: 0x%02x at byte %d", raw, ErrControlChar, trimmed[i], i)
	}
	trimmed = strings.TrimSpace(trimmed)
	if trimmed == "" {
		return ParsedURL{}, fmt.Errorf("parse %q: %w", raw, ErrEmptyURL)
	}

	p := ParsedURL{Raw: raw}

	scheme, rest, hasScheme := splitScheme(trimmed)
	if hasScheme && !isWebScheme(scheme) {
		return ParsedURL{}, fmt.Errorf("parse %q: %w: %q", raw, ErrUnsupportedScheme, scheme)
	}
	// A web scheme ignores the number of slashes, so "http:/x" and "http:x" both mean "http://x".
	input := defaultScheme + "://" + trimmed
	if hasScheme {
		input = scheme + "://" + strings.TrimLeft(rest, `/\`)
	} else {
		p.SchemeAdded = true
	}
	input = normalizeAuthoritySlashes(input)
	input = decodeHostEscapes(input)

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

	// Normalize to ASCII first so fullwidth digits become a real IP before the check.
	ascii := host
	if !isASCII(host) {
		ascii, err = idna.Lookup.ToASCII(host)
		if err != nil {
			return ParsedURL{}, fmt.Errorf("invalid URL %q: punycode host %q: %w", raw, host, err)
		}
	}

	if ip := net.ParseIP(ascii); ip != nil {
		// Canonical form: IPv4 stays dotted-quad, IPv6 is shortened.
		p.IsIPHost = true
		p.Host = ip.String()
		p.HostUnicode = p.Host
	} else {
		if hasForbiddenHostByte(ascii) {
			return ParsedURL{}, fmt.Errorf("parse %q: invalid host %q", raw, ascii)
		}
		p.Host = ascii
		p.HostUnicode = decodeUnicode(ascii)
	}

	p.RegisteredDomain, p.TLD, p.Subdomains = splitDomain(p.Host, p.IsIPHost)

	return p, nil
}

// stripLineBreaks removes tab, CR, and LF like browsers do, returning s unchanged when none are present.
func stripLineBreaks(s string) string {
	if strings.IndexAny(s, "\t\r\n") < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if c := s[i]; c != '\t' && c != '\r' && c != '\n' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// firstControlChar returns the index of the first remaining control character, or -1.
func firstControlChar(s string) int {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c == 0x7f {
			return i
		}
	}
	return -1
}

// hasForbiddenHostByte reports whether a host contains a character browsers reject in domains.
func hasForbiddenHostByte(host string) bool {
	for i := 0; i < len(host); i++ {
		switch host[i] {
		case '%', ' ', '<', '>', '"', '`', '{', '}', '|', '^', '\\':
			return true
		}
	}
	return hasControlByte(host)
}

// decodeHostEscapes percent-decodes the host so browsers and the engine see the same host.
func decodeHostEscapes(input string) string {
	start := strings.Index(input, "://")
	if start < 0 {
		return input
	}
	start += 3
	end := len(input)
	if j := strings.IndexAny(input[start:], "/?#"); j >= 0 {
		end = start + j
	}

	authority := input[start:end]
	if !strings.Contains(authority, "%") {
		return input
	}

	at := strings.LastIndex(authority, "@")
	userinfo, hostport := authority[:at+1], authority[at+1:]

	hostPart, portPart := hostport, ""
	if strings.HasPrefix(hostport, "[") {
		if k := strings.Index(hostport, "]"); k >= 0 {
			hostPart, portPart = hostport[:k+1], hostport[k+1:]
		}
	} else if strings.Count(hostport, ":") == 1 {
		if k := strings.Index(hostport, ":"); k >= 0 {
			hostPart, portPart = hostport[:k], hostport[k:]
		}
	}
	if !strings.Contains(hostPart, "%") {
		return input
	}

	decoded, err := url.PathUnescape(hostPart)
	// Any structural character would move the boundary silently, and a leftover "%" would fail url.Parse anyway.
	if err != nil || decoded == "" || strings.ContainsAny(decoded, "/?#@:%\\ ") || hasControlByte(decoded) {
		return input
	}
	return input[:start] + userinfo + decoded + portPart + input[end:]
}

// hasControlByte reports whether s contains a byte below 0x20 or DEL.
func hasControlByte(s string) bool {
	return firstControlChar(s) >= 0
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

// splitScheme splits an explicit URL scheme off the front, distinguishing "host:port".
func splitScheme(s string) (scheme, rest string, ok bool) {
	end := -1
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9', c == '+', c == '-', c == '.':
			if i == 0 {
				return "", s, false // a scheme must start with a letter
			}
		case c == ':':
			end = i
		default:
			return "", s, false
		}
		if end >= 0 {
			break
		}
	}
	if end <= 0 {
		return "", s, false
	}

	rest = s[end+1:]
	scheme = strings.ToLower(s[:end])
	if isWebScheme(scheme) {
		return scheme, rest, true
	}
	// "example.com:8080" and "localhost:3000" are host:port, not a scheme.
	digits := 0
	for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
		digits++
	}
	if digits > 0 {
		tail := rest[digits:]
		if tail == "" || tail[0] == '/' || tail[0] == '?' || tail[0] == '#' {
			return "", s, false
		}
	}
	return scheme, rest, true
}

// isWebScheme reports whether scheme is one this engine can analyse.
func isWebScheme(scheme string) bool {
	switch scheme {
	case "http", "https", "ftp":
		return true
	default:
		return false
	}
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

// decodeUnicode returns the unicode form of host, falling back to host on failure or empty output.
func decodeUnicode(host string) string {
	u, err := idna.Lookup.ToUnicode(host)
	if err != nil || u == "" {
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
