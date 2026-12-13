package engine

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// expected holds the ParsedURL fields checked per case.
type expected struct {
	scheme      string
	schemeAdded bool
	userInfo    string
	host        string
	hostUnicode string
	port        string
	isIP        bool
	regDomain   string
	tld         string
	subdomains  []string
	path        string
	query       string
	hasAt       bool
}

// TestParse checks URL normalization across schemes, hosts, ports, and errors.
func TestParse(t *testing.T) {
	t.Parallel()

	const (
		punycodeApple = "xn--80ak6aa92e.com"
		unicodeApple  = "аррӏе.com" // Cyrillic letters that resemble "apple"
	)

	tests := []struct {
		name       string
		raw        string
		want       expected
		wantErr    error // specific expected error, via errors.Is
		wantAnyErr bool  // true when the error type is not pinned
	}{
		{
			name: "https dengan subdomain dan path",
			raw:  "https://www.bca.co.id/login",
			want: expected{
				scheme: "https", host: "www.bca.co.id", hostUnicode: "www.bca.co.id",
				regDomain: "bca.co.id", tld: "co.id", subdomains: []string{"www"},
				path: "/login",
			},
		},
		{
			name: "tanpa skema ditambahkan http",
			raw:  "bca.co.id",
			want: expected{
				scheme: "http", schemeAdded: true, host: "bca.co.id", hostUnicode: "bca.co.id",
				regDomain: "bca.co.id", tld: "co.id",
			},
		},
		{
			name: "huruf besar dan trailing dot",
			raw:  "HTTP://BCA.CO.ID.",
			want: expected{
				scheme: "http", host: "bca.co.id", hostUnicode: "bca.co.id",
				regDomain: "bca.co.id", tld: "co.id",
			},
		},
		{
			name: "spasi di tepi dibuang",
			raw:  "  https://bca.co.id/login  ",
			want: expected{
				scheme: "https", host: "bca.co.id", hostUnicode: "bca.co.id",
				regDomain: "bca.co.id", tld: "co.id", path: "/login",
			},
		},
		{
			name: "IPv4",
			raw:  "http://192.168.1.5/login",
			want: expected{
				scheme: "http", host: "192.168.1.5", hostUnicode: "192.168.1.5",
				isIP: true, regDomain: "192.168.1.5", path: "/login",
			},
		},
		{
			name: "IPv6 dengan port",
			raw:  "http://[::1]:8080/",
			want: expected{
				scheme: "http", host: "::1", hostUnicode: "::1", port: "8080",
				isIP: true, regDomain: "::1", path: "/",
			},
		},
		{
			name: "userinfo menyamar sebagai host",
			raw:  "http://google.com@evil.com",
			want: expected{
				scheme: "http", userInfo: "google.com", host: "evil.com",
				hostUnicode: "evil.com", regDomain: "evil.com", tld: "com", hasAt: true,
			},
		},
		{
			name: "userinfo tanpa skema",
			raw:  "google.com@evil.com",
			want: expected{
				scheme: "http", schemeAdded: true, userInfo: "google.com", host: "evil.com",
				hostUnicode: "evil.com", regDomain: "evil.com", tld: "com", hasAt: true,
			},
		},
		{
			name: "userinfo kosong tetap dihitung",
			raw:  "http://@evil.com",
			want: expected{
				scheme: "http", host: "evil.com", hostUnicode: "evil.com",
				regDomain: "evil.com", tld: "com", hasAt: true,
			},
		},
		{
			name: "subdomain dalam",
			raw:  "https://a.b.c.d.example.com/x",
			want: expected{
				scheme: "https", host: "a.b.c.d.example.com", hostUnicode: "a.b.c.d.example.com",
				regDomain: "example.com", tld: "com",
				subdomains: []string{"a", "b", "c", "d"}, path: "/x",
			},
		},
		{
			name: "punycode dipertahankan, unicode dipulihkan",
			raw:  "http://" + punycodeApple,
			want: expected{
				scheme: "http", host: punycodeApple, hostUnicode: unicodeApple,
				regDomain: punycodeApple, tld: "com",
			},
		},
		{
			name: "IDN unicode dikonversi ke punycode",
			raw:  "https://bücher.de",
			want: expected{
				scheme: "https", host: "xn--bcher-kva.de", hostUnicode: "bücher.de",
				regDomain: "xn--bcher-kva.de", tld: "de",
			},
		},
		{
			name: "host tanpa public suffix",
			raw:  "http://localhost:3000",
			want: expected{
				scheme: "http", host: "localhost", hostUnicode: "localhost", port: "3000",
				regDomain: "localhost",
			},
		},
		{
			name: "port, path, dan query",
			raw:  "http://example.com:8080/a?b=c",
			want: expected{
				scheme: "http", host: "example.com", hostUnicode: "example.com", port: "8080",
				regDomain: "example.com", tld: "com", path: "/a", query: "b=c",
			},
		},
		{
			name: "simbol at di path bukan userinfo",
			raw:  "http://example.com/a@b",
			want: expected{
				scheme: "http", host: "example.com", hostUnicode: "example.com",
				regDomain: "example.com", tld: "com", path: "/a@b",
			},
		},
		{
			name: "at di path dan query bukan userinfo",
			raw:  "http://example.com/a@b?c=d@e",
			want: expected{
				scheme: "http", host: "example.com", hostUnicode: "example.com",
				regDomain: "example.com", tld: "com", path: "/a@b", query: "c=d@e",
			},
		},
		{
			name: "public suffix multi-label",
			raw:  "https://akun.klikbca.co.id/verify",
			want: expected{
				scheme: "https", host: "akun.klikbca.co.id", hostUnicode: "akun.klikbca.co.id",
				regDomain: "klikbca.co.id", tld: "co.id", subdomains: []string{"akun"},
				path: "/verify",
			},
		},
		{
			name: "trailing dot pada host ber-subdomain",
			raw:  "https://WWW.Example.COM./Path",
			want: expected{
				scheme: "https", host: "www.example.com", hostUnicode: "www.example.com",
				regDomain: "example.com", tld: "com", subdomains: []string{"www"}, path: "/Path",
			},
		},

		{name: "string kosong", raw: "", wantErr: ErrEmptyURL},
		{name: "hanya spasi", raw: "   ", wantErr: ErrEmptyURL},
		{name: "tab dan newline", raw: "\t\n ", wantErr: ErrEmptyURL},
		{name: "tanpa host", raw: "http://", wantErr: ErrMissingHost},
		{name: "hanya userinfo", raw: "http://user@", wantErr: ErrMissingHost},
		{name: "hanya titik", raw: "http://..", wantErr: ErrMissingHost},
		{name: "spasi di host", raw: "http://exa mple.com", wantAnyErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := Parse(tc.raw)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Parse(%q) error = %v, ingin %v", tc.raw, err, tc.wantErr)
				}
				if !reflect.DeepEqual(got, ParsedURL{}) {
					t.Errorf("Parse(%q) = %+v, ingin zero value saat error", tc.raw, got)
				}
				return
			}
			if tc.wantAnyErr {
				if err == nil {
					t.Fatalf("Parse(%q) = %+v, ingin error", tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) error tak terduga: %v", tc.raw, err)
			}

			if got.Raw != tc.raw {
				t.Errorf("Raw = %q, ingin %q", got.Raw, tc.raw)
			}
			if got.Scheme != tc.want.scheme {
				t.Errorf("Scheme = %q, ingin %q", got.Scheme, tc.want.scheme)
			}
			if got.SchemeAdded != tc.want.schemeAdded {
				t.Errorf("SchemeAdded = %v, ingin %v", got.SchemeAdded, tc.want.schemeAdded)
			}
			if got.UserInfo != tc.want.userInfo {
				t.Errorf("UserInfo = %q, ingin %q", got.UserInfo, tc.want.userInfo)
			}
			if got.Host != tc.want.host {
				t.Errorf("Host = %q, ingin %q", got.Host, tc.want.host)
			}
			if got.HostUnicode != tc.want.hostUnicode {
				t.Errorf("HostUnicode = %q, ingin %q", got.HostUnicode, tc.want.hostUnicode)
			}
			if got.Port != tc.want.port {
				t.Errorf("Port = %q, ingin %q", got.Port, tc.want.port)
			}
			if got.IsIPHost != tc.want.isIP {
				t.Errorf("IsIPHost = %v, ingin %v", got.IsIPHost, tc.want.isIP)
			}
			if got.RegisteredDomain != tc.want.regDomain {
				t.Errorf("RegisteredDomain = %q, ingin %q", got.RegisteredDomain, tc.want.regDomain)
			}
			if got.TLD != tc.want.tld {
				t.Errorf("TLD = %q, ingin %q", got.TLD, tc.want.tld)
			}
			if !slices.Equal(got.Subdomains, tc.want.subdomains) {
				t.Errorf("Subdomains = %v, ingin %v", got.Subdomains, tc.want.subdomains)
			}
			if got.Subdomains == nil {
				t.Errorf("Subdomains = nil, ingin slice kosong non-nil")
			}
			if got.Path != tc.want.path {
				t.Errorf("Path = %q, ingin %q", got.Path, tc.want.path)
			}
			if got.Query != tc.want.query {
				t.Errorf("Query = %q, ingin %q", got.Query, tc.want.query)
			}
			if got.HasAt != tc.want.hasAt {
				t.Errorf("HasAt = %v, ingin %v", got.HasAt, tc.want.hasAt)
			}
		})
	}
}

// TestParseSubdomainsJSONNonNull checks that Subdomains serializes as [] and never null.
func TestParseSubdomainsJSONNonNull(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"https://bca.co.id", "http://192.168.1.5/", "http://localhost:3000"} {
		p, err := Parse(raw)
		if err != nil {
			t.Fatalf("Parse(%q) error: %v", raw, err)
		}
		if p.Subdomains == nil {
			t.Errorf("Parse(%q).Subdomains = nil, ingin slice non-nil", raw)
		}

		var got map[string]any
		data, err := json.Marshal(p)
		if err != nil {
			t.Fatalf("marshal Parse(%q): %v", raw, err)
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("unmarshal Parse(%q): %v", raw, err)
		}
		if _, ok := got["subdomains"].([]any); !ok {
			t.Errorf("Parse(%q) JSON subdomains = %#v, ingin array", raw, got["subdomains"])
		}
	}
}

// TestParseBackslashAuthority checks that backslashes act as path separators like browsers.
func TestParseBackslashAuthority(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw  string
		host string
		path string
	}{
		{raw: `http://evil.com\@bca.co.id`, host: "evil.com", path: "/@bca.co.id"},
		{raw: `http://evil.com\\bca.co.id`, host: "evil.com", path: "//bca.co.id"},
		{raw: `http://evil.com\bca.co.id`, host: "evil.com", path: "/bca.co.id"},
		{raw: `http://bca.co.id\@evil.com`, host: "bca.co.id", path: "/@evil.com"},
		{raw: `https://bca-verifikasi-akun.xyz\login`, host: "bca-verifikasi-akun.xyz", path: "/login"},
		{raw: `http://evil.com\`, host: "evil.com", path: "/"},
	}

	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			t.Parallel()

			p, err := Parse(tc.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.raw, err)
			}
			if p.Host != tc.host {
				t.Errorf("Host = %q, ingin %q", p.Host, tc.host)
			}
			if p.Path != tc.path {
				t.Errorf("Path = %q, ingin %q", p.Path, tc.path)
			}
		})
	}
}

// TestParseScheme checks browser-like scheme normalization and unsupported scheme rejection.
func TestParseScheme(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw        string
		wantScheme string
		wantAdded  bool
		wantHost   string
		wantPath   string
		wantErr    error
	}{
		{raw: "http:/bca.co.id", wantScheme: "http", wantHost: "bca.co.id"},
		{raw: "http:bca.co.id", wantScheme: "http", wantHost: "bca.co.id"},
		{raw: `http:\bca.co.id`, wantScheme: "http", wantHost: "bca.co.id"},
		{raw: "HTTP:/BCA.CO.ID/login", wantScheme: "http", wantHost: "bca.co.id", wantPath: "/login"},
		{raw: "ftp:/bca.co.id", wantScheme: "ftp", wantHost: "bca.co.id"},
		{raw: "bca.co.id", wantScheme: "http", wantAdded: true, wantHost: "bca.co.id"},
		{raw: "example.com:8080/a", wantScheme: "http", wantAdded: true, wantHost: "example.com", wantPath: "/a"},
		{raw: "localhost:3000", wantScheme: "http", wantAdded: true, wantHost: "localhost"},
		{raw: "/login", wantErr: ErrMissingHost},
		{raw: "//bca.co.id/login", wantErr: ErrMissingHost},
		{raw: "javascript:alert(1)", wantErr: ErrUnsupportedScheme},
		{raw: "data:text/html,x", wantErr: ErrUnsupportedScheme},
		{raw: "mailto:a@b.com", wantErr: ErrUnsupportedScheme},
		{raw: "tel:+6281234", wantErr: ErrUnsupportedScheme},
		{raw: "about:blank", wantErr: ErrUnsupportedScheme},
		{raw: "chrome://settings", wantErr: ErrUnsupportedScheme},
		{raw: "file:///etc/passwd", wantErr: ErrUnsupportedScheme},
	}

	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			t.Parallel()

			got, err := Parse(tc.raw)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Parse(%q) error = %v, ingin %v", tc.raw, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) error tak terduga: %v", tc.raw, err)
			}
			if got.Scheme != tc.wantScheme {
				t.Errorf("Scheme = %q, ingin %q", got.Scheme, tc.wantScheme)
			}
			if got.SchemeAdded != tc.wantAdded {
				t.Errorf("SchemeAdded = %v, ingin %v", got.SchemeAdded, tc.wantAdded)
			}
			if got.Host != tc.wantHost {
				t.Errorf("Host = %q, ingin %q", got.Host, tc.wantHost)
			}
			if got.Path != tc.wantPath {
				t.Errorf("Path = %q, ingin %q", got.Path, tc.wantPath)
			}
		})
	}
}

// TestParseTooLong checks that oversized input is rejected before any parsing work.
func TestParseTooLong(t *testing.T) {
	t.Parallel()

	tests := []struct {
		size    int
		wantErr bool
	}{
		{size: maxURLBytes, wantErr: false},
		{size: maxURLBytes + 1, wantErr: true},
		{size: 1024 * 1024, wantErr: true},
	}

	for _, tc := range tests {
		raw := "http://" + strings.Repeat("a", tc.size-len("http://"))
		got, err := Parse(raw)
		if tc.wantErr {
			if !errors.Is(err, ErrURLTooLong) {
				t.Fatalf("Parse(%d byte) error = %v, ingin %v", tc.size, err, ErrURLTooLong)
			}
			if !reflect.DeepEqual(got, ParsedURL{}) {
				t.Errorf("Parse(%d byte) = %+v, ingin zero value saat error", tc.size, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("Parse(%d byte) error tak terduga: %v", tc.size, err)
		}
	}
}

// TestParseControlChars checks that tabs and line breaks are stripped while other controls are rejected.
func TestParseControlChars(t *testing.T) {
	t.Parallel()

	t.Run("tab and line breaks dihapus", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			raw      string
			host     string
			path     string
			hasAt    bool
			userInfo string
		}{
			{raw: "http://evil.com/a\tb", host: "evil.com", path: "/ab"},
			{raw: "http://evil.com/a\nb", host: "evil.com", path: "/ab"},
			{raw: "http://evil.com/a\rb", host: "evil.com", path: "/ab"},
			{raw: "http://evil.com\t@bca.co.id", host: "bca.co.id", hasAt: true, userInfo: "evil.com"},
			{raw: "\t http://evil.com/login \n", host: "evil.com", path: "/login"},
		}

		for _, tc := range tests {
			got, err := Parse(tc.raw)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tc.raw, err)
			}
			if got.Host != tc.host {
				t.Errorf("Parse(%q).Host = %q, ingin %q", tc.raw, got.Host, tc.host)
			}
			if got.Path != tc.path {
				t.Errorf("Parse(%q).Path = %q, ingin %q", tc.raw, got.Path, tc.path)
			}
			if got.HasAt != tc.hasAt {
				t.Errorf("Parse(%q).HasAt = %v, ingin %v", tc.raw, got.HasAt, tc.hasAt)
			}
			if got.UserInfo != tc.userInfo {
				t.Errorf("Parse(%q).UserInfo = %q, ingin %q", tc.raw, got.UserInfo, tc.userInfo)
			}
		}
	})

	t.Run("kontrol lain ditolak", func(t *testing.T) {
		t.Parallel()

		for _, raw := range []string{
			"http://evil.com/a\x00b",
			"http://evil.com/a\x01b",
			"http://evil.com/a\x1fb",
			"http://evil.com/a\x7fb",
			"http://evil\x00.com/",
		} {
			if _, err := Parse(raw); !errors.Is(err, ErrControlChar) {
				t.Errorf("Parse(%q) error = %v, ingin %v", raw, err, ErrControlChar)
			}
		}
	})
}

// TestParseIDNHost checks that non-ASCII hosts become ASCII and IDN-mapped IPs stay IPs.
func TestParseIDNHost(t *testing.T) {
	t.Parallel()

	t.Run("angka fullwidth jadi IP", func(t *testing.T) {
		t.Parallel()

		p, err := Parse("http://１２７.0.0.１/login")
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if !p.IsIPHost {
			t.Error("IsIPHost = false, ingin true")
		}
		if p.Host != "127.0.0.1" {
			t.Errorf("Host = %q, ingin %q", p.Host, "127.0.0.1")
		}
		if p.TLD != "" || len(p.Subdomains) != 0 {
			t.Errorf("TLD/Subdomains = %q/%v, ingin kosong untuk IP", p.TLD, p.Subdomains)
		}
	})

	t.Run("host unicode jadi punycode", func(t *testing.T) {
		t.Parallel()

		p, err := Parse("http://ｅｖｉｌ.com/")
		if err != nil {
			t.Fatalf("Parse error: %v", err)
		}
		if p.IsIPHost {
			t.Error("IsIPHost = true, ingin false")
		}
		if p.Host != "evil.com" {
			t.Errorf("Host = %q, ingin %q", p.Host, "evil.com")
		}
		if p.TLD != "com" {
			t.Errorf("TLD = %q, ingin %q", p.TLD, "com")
		}
	})
}

// TestParseHostEscapes checks that percent-escaped hosts are decoded like browsers do.
func TestParseHostEscapes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw      string
		wantHost string
		wantErr  bool
	}{
		{raw: "http://bca.co.id%2eevil.com/", wantHost: "bca.co.id.evil.com"},
		{raw: "http://%41.com/", wantHost: "a.com"},
		{raw: "http://ｅｖｉｌ.com/", wantHost: "evil.com"},
		{raw: "http://user%40name@evil.com/", wantHost: "evil.com"},
		{raw: "http://evil.com%2F@bca.co.id/", wantHost: "bca.co.id"},
		{raw: "http://evil.com%3A8080/", wantErr: true},
		{raw: "http://evil.com%00.com/", wantErr: true},
		{raw: "http://evil.com%25.com/", wantErr: true},
		{raw: "http://evil.com%2525.com/", wantErr: true},
		{raw: "http://bad%zz.com/", wantErr: true},
		{raw: "http://bca.co.id%2eevil.com%2fpath", wantErr: true},
	}

	for _, tc := range tests {
		got, err := Parse(tc.raw)
		if tc.wantErr {
			if err == nil {
				t.Errorf("Parse(%q) error = nil, ingin error", tc.raw)
			}
			continue
		}
		if err != nil {
			t.Errorf("Parse(%q) error tak terduga: %v", tc.raw, err)
			continue
		}
		if got.Host != tc.wantHost {
			t.Errorf("Parse(%q).Host = %q, ingin %q", tc.raw, got.Host, tc.wantHost)
		}
	}
}

// TestParseHostUnicode checks that HostUnicode never falls back to an empty string.
func TestParseHostUnicode(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		"http://xn--",
		"http://xn--a.com",
		"http://xn--abc.com",
		"http://evil.com/",
	} {
		p, err := Parse(raw)
		if err != nil {
			t.Fatalf("Parse(%q) error: %v", raw, err)
		}
		if p.HostUnicode == "" {
			t.Errorf("Parse(%q).HostUnicode kosong, ingin minimal sama dengan Host %q", raw, p.Host)
		}
	}
}

// TestParseMalformed checks that unparseable input is rejected without panicking.
func TestParseMalformed(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		"http://exa mple.com",   // space in host
		"http://exa%20mple.com", // illegal escape in host
		"http://exa[mple.com",   // unbalanced bracket
	} {
		if got, err := Parse(raw); err == nil {
			t.Errorf("Parse(%q) = %+v, ingin error", raw, got)
		}
	}
}

// TestParseDeterministic checks that Parse is pure: same input, same output.
func TestParseDeterministic(t *testing.T) {
	t.Parallel()

	const raw = "HTTP://Bücher.DE./pfad?x=1"

	first, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse(%q) error: %v", raw, err)
	}
	for i := 0; i < 5; i++ {
		got, err := Parse(raw)
		if err != nil {
			t.Fatalf("iterasi %d error: %v", i, err)
		}
		if !reflect.DeepEqual(got, first) {
			t.Fatalf("iterasi %d tidak deterministik:\n got  %+v\n want %+v", i, got, first)
		}
	}
}
