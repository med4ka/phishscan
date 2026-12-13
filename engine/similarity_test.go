package engine

import (
	"slices"
	"testing"
)

func TestFoldConfusables(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{in: "G00GLE", want: "google"},
		{in: "g00gle", want: "google"},
		{in: "paypa1", want: "paypal"},
		{in: "rnicrosoft", want: "mlcrosoft"}, // i->l berlaku juga di sini
		{in: "micros0ft", want: "mlcrosoft"},
		{in: "vvhatsapp", want: "whatsapp"},
		{in: "B1C4", want: "blca"},
		{in: "bca", want: "bca"},
		{in: "", want: ""},
		{in: "tokoped1a", want: "tokopedla"},
	}

	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()

			if got := FoldConfusables(tc.in); got != tc.want {
				t.Errorf("FoldConfusables(%q) = %q, ingin %q", tc.in, got, tc.want)
			}
		})
	}

	// Pasangan yang harus bertabrakan setelah folding.
	pairs := [][2]string{
		{"g00gle", "google"},
		{"paypa1", "paypal"},
		{"rnicrosoft", "microsoft"},
		{"vvhatsapp", "whatsapp"},
	}
	for _, p := range pairs {
		if FoldConfusables(p[0]) != FoldConfusables(p[1]) {
			t.Errorf("Fold(%q) != Fold(%q): %q vs %q",
				p[0], p[1], FoldConfusables(p[0]), FoldConfusables(p[1]))
		}
	}
}

func TestEditDistance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		a, b string
		want int
	}{
		{"paypal", "paypla", 1}, // transposisi
		{"bca", "bcaa", 1},      // sisip
		{"", "abc", 3},
		{"abc", "", 3},
		{"", "", 0},
		{"google", "google", 0},
		{"bca", "bca", 0},
		{"kitten", "sitting", 3},
		{"mandiri", "mandirii", 1},
		{"tokopedia", "tokopedla", 1},
		{"google", "gooogle", 1},
		{"a", "b", 1},
		{"ab", "ba", 1}, // transposisi
		{"abc", "acb", 1},
	}

	for _, tc := range tests {
		t.Run(tc.a+"_"+tc.b, func(t *testing.T) {
			t.Parallel()

			if got := EditDistance(tc.a, tc.b); got != tc.want {
				t.Errorf("EditDistance(%q, %q) = %d, ingin %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// TestEditDistanceOSAProperties memeriksa sifat khas OSA: transposisi hanya
// dihitung untuk dua huruf bersebelahan, dan jarak ke string kosong = panjang.
func TestEditDistanceOSAProperties(t *testing.T) {
	t.Parallel()

	if got := EditDistance("abcdef", "badcfe"); got != 3 {
		t.Errorf("EditDistance(abcdef, badcfe) = %d, ingin 3", got)
	}
	if got := EditDistance("ab", "cd"); got != 2 {
		t.Errorf("EditDistance(ab, cd) = %d, ingin 2", got)
	}
	if got := EditDistance("abcdef", "azced"); got != 3 {
		t.Errorf("EditDistance(abcdef, azced) = %d, ingin 3", got)
	}
}

func TestTokens(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want []string
	}{
		{in: "bca-verifikasi", want: []string{"bca", "verifikasi"}},
		{in: "KlikBCA", want: []string{"klikbca"}},
		{in: "bca_verifikasi.akun", want: []string{"bca", "verifikasi", "akun"}},
		{in: "--bca--", want: []string{"bca"}},
		{in: "", want: []string{}},
		{in: "---", want: []string{}},
		{in: "123", want: []string{"123"}},
	}

	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()

			got := Tokens(tc.in)
			if got == nil {
				t.Fatal("Tokens() = nil, ingin slice non-nil")
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Tokens(%q) = %v, ingin %v", tc.in, got, tc.want)
			}
		})
	}
}
