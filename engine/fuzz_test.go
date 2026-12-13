package engine

import (
	"strings"
	"testing"
)

// FuzzAnalyze checks that Analyze never panics and keeps its output invariants.
func FuzzAnalyze(f *testing.F) {
	seeds := []string{
		"https://www.bca.co.id",
		"http://bca-verifikasi-akun.xyz/login",
		"http://192.168.1.5/login",
		"http://google.com@evil.com/login",
		"http://evil.com\\@bca.co.id",
		"http://evil.com\\\\bca.co.id",
		"http://bca.co.id@evil.com",
		"http://bca.co.id.evil.com",
		"http://evil.com/?u=http://bca.co.id",
		"http://bca.co.id%2eevil.com",
		"//bca.co.id/login",
		"http:/bca.co.id",
		"http:bca.co.id",
		"HTTP://EVIL.COM:80",
		"http://evil.com:99999",
		"javascript:alert(1)",
		"mailto:a@b.com",
		"data:text/html,x",
		"ftp://bca.co.id",
		"http://127.0.0.1",
		"http://0x7f.1",
		"http://１２７.0.0.1",
		"http://[::1",
		"http://xn--",
		"http://xn--abc.com",
		"http://a..b.com",
		"http://.com",
		"http://-bca.com",
		"http://evil.com/a\tb",
		"http://evil.com/a\nb",
		"http://evil.com/a\x00b",
		"  http://evil.com/login  ",
		"http://evil.com:abc",
		"http://evil.com:",
		"http://[2001:db8::1]:8080/x",
		"http://user:pass@bca.co.id/",
		"http://%41.com/",
		"http://evil.com/x\xffy",
		"http://bca.co.id./x",
		"http://ｅｖｉｌ.com/",
		"http://xn--e1awd7f.com/",
		"http://" + strings.Repeat("a", 12*1024) + ".com",
		"http://" + strings.Repeat("a.", 300) + "com/login",
		"",
		"://",
		"http://",
		"./relative/path",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		cfg, err := DefaultConfig()
		if err != nil {
			t.Fatalf("DefaultConfig() error: %v", err)
		}

		got, err := Analyze(raw, cfg)
		if err != nil {
			return
		}

		if got.Score < minScore || got.Score > maxScore {
			t.Fatalf("Analyze(%q).Score = %d, ingin %d-%d", raw, got.Score, minScore, maxScore)
		}
		if len(got.Findings) != len(Features) {
			t.Fatalf("Analyze(%q) punya %d finding, ingin %d", raw, len(got.Findings), len(Features))
		}
		switch got.Label {
		case LabelSafe, LabelSuspicious, LabelPhishing:
		default:
			t.Fatalf("Analyze(%q).Label = %q, bukan label yang dikenal", raw, got.Label)
		}

		p, err := Parse(raw)
		if err != nil {
			t.Fatalf("Parse(%q) error setelah Analyze sukses: %v", raw, err)
		}
		if p.Subdomains == nil {
			t.Fatalf("Parse(%q).Subdomains = nil, ingin slice non-nil", raw)
		}

		again, err := Analyze(raw, cfg)
		if err != nil {
			t.Fatalf("Analyze(%q) kedua error: %v", raw, err)
		}
		if again.Score != got.Score || again.Label != got.Label {
			t.Fatalf("Analyze(%q) tidak deterministik: %d/%q lalu %d/%q",
				raw, got.Score, got.Label, again.Score, again.Label)
		}
	})
}
