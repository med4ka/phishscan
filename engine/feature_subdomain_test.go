package engine

import (
	"slices"
	"testing"
)

// TestFeatureF03 checks the excessive-subdomain threshold.
func TestFeatureF03(t *testing.T) {
	t.Parallel()

	runFeatureTests(t, featureF03, []featureTest{
		{
			name: "empat subdomain", raw: "https://a.b.c.d.example.com/x", triggered: true,
			evidenceHas: []string{"4", "a, b, c, d", "3"},
		},
		{
			name: "lima subdomain", raw: "https://a.login.secure.akun.bca.example.com/", triggered: true,
			evidenceHas: []string{"5", "a, login, secure, akun, bca"},
		},
		{
			name: "www dibuang lalu empat label tersisa", raw: "https://www.a.b.c.d.example.com/", triggered: true,
			evidenceHas: []string{"4", "a, b, c, d"},
		},

		{
			name: "domain tanpa subdomain", raw: "https://bca.co.id/login", triggered: false,
		},
		{
			name: "hanya www", raw: "https://www.bca.co.id/login", triggered: false,
		},
		{
			name: "tiga subdomain sama dengan batas", raw: "https://a.b.c.example.com/", triggered: false,
		},
		{
			name: "www plus tiga label tetap dalam batas", raw: "https://www.a.b.c.example.com/", triggered: false,
		},
		{
			name: "host IP tidak punya subdomain", raw: "http://192.168.1.5/login", triggered: false,
		},
	})
}

// TestSignificantSubdomains checks that only a leading "www" label is dropped.
func TestSignificantSubdomains(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{name: "nil", in: nil, want: nil},
		{name: "kosong", in: []string{}, want: []string{}},
		{name: "tanpa www", in: []string{"a", "b"}, want: []string{"a", "b"}},
		{name: "www paling kiri dibuang", in: []string{"www", "a"}, want: []string{"a"}},
		{name: "www uppercase dibuang", in: []string{"WWW", "a"}, want: []string{"a"}},
		{name: "www bukan paling kiri dipertahankan", in: []string{"a", "www"}, want: []string{"a", "www"}},
		{name: "hanya www", in: []string{"www"}, want: []string{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := significantSubdomains(tc.in); !slices.Equal(got, tc.want) {
				t.Errorf("significantSubdomains(%v) = %v, ingin %v", tc.in, got, tc.want)
			}
		})
	}
}
