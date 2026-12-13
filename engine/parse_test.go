package engine

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
)

// expected memuat field ParsedURL yang diperiksa per kasus. Semua field kontrak
// ikut dibandingkan supaya regresi normalisasi tidak lolos diam-diam.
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

func TestParse(t *testing.T) {
	t.Parallel()

	const (
		punycodeApple = "xn--80ak6aa92e.com"
		unicodeApple  = "аррӏе.com" // huruf Cyrillic yang menyerupai "apple"
	)

	tests := []struct {
		name       string
		raw        string
		want       expected
		wantErr    error // error spesifik yang diharapkan (via errors.Is)
		wantAnyErr bool  // true bila jenis error tidak dipatok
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

		// Kasus error.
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

// TestParseSubdomainsJSONNonNull memastikan Subdomains selalu serialize
// sebagai [] (bukan null) walau tidak ada subdomain.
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

// TestParseMalformed memastikan input yang tidak bisa diparse ditolak tanpa panic.
func TestParseMalformed(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		"http://exa mple.com",   // spasi di host
		"http://exa%20mple.com", // escape ilegal di host
		"http://exa[mple.com",   // kurung siku tidak berpasangan
	} {
		if got, err := Parse(raw); err == nil {
			t.Errorf("Parse(%q) = %+v, ingin error", raw, got)
		}
	}
}

// TestParseDeterministic memastikan Parse murni: input sama, hasil sama.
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
