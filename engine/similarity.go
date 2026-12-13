package engine

import "strings"

// FoldConfusables menormalkan karakter yang sering dipakai untuk membuat
// domain terlihat mirip brand asli (homoglyph/leetspeak). Dipakai sebelum
// perbandingan jarak edit supaya "g00gle" dan "google" dianggap sama.
//
// Aturan: lowercase, 0->o, 1->l, i->l, 3->e, 4->a, 5->s, 7->t, "rn"->"m",
// "vv"->"w".
func FoldConfusables(s string) string {
	s = strings.ToLower(s)

	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); i++ {
		// Penggantian dua huruf lebih dulu supaya "rn" tidak sempat jadi "m"
		// lewat jalur lain, dan pencocokan tetap deterministik.
		if i+1 < len(s) {
			switch s[i : i+2] {
			case "rn":
				b.WriteByte('m')
				i++
				continue
			case "vv":
				b.WriteByte('w')
				i++
				continue
			}
		}

		switch s[i] {
		case '0':
			b.WriteByte('o')
		case '1':
			b.WriteByte('l')
		case 'i':
			b.WriteByte('l')
		case '3':
			b.WriteByte('e')
		case '4':
			b.WriteByte('a')
		case '5':
			b.WriteByte('s')
		case '7':
			b.WriteByte('t')
		default:
			b.WriteByte(s[i])
		}
	}

	return b.String()
}

// EditDistance menghitung jarak Damerau-Levenshtein varian OSA (optimal string
// alignment): insert, delete, substitusi, dan transposisi dua huruf
// bersebelahan, masing-masing berbobot 1. Perbandingan bersifat byte-wise,
// karena input selalu label domain ASCII (bentuk punycode sudah dipakai).
func EditDistance(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return len(b)
	}
	if b == "" {
		return len(a)
	}

	// Alokasi 1 dimensi agar tidak ada [][]int per pemanggilan.
	cols := len(b) + 1
	prev2 := make([]int, cols) // baris i-2
	prev1 := make([]int, cols) // baris i-1
	cur := make([]int, cols)   // baris i

	for j := 0; j < cols; j++ {
		prev2[j] = j
		prev1[j] = j
	}

	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}

			best := prev1[j] + 1 // hapus
			if v := cur[j-1] + 1; v < best {
				best = v // sisip
			}
			if v := prev1[j-1] + cost; v < best {
				best = v // substitusi
			}

			// Transposisi: a[i-2]a[i-1] == b[j-1]b[j-2].
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				if v := prev2[j-2] + 1; v < best {
					best = v
				}
			}

			cur[j] = best
		}
		prev2, prev1, cur = prev1, cur, prev2
	}

	return prev1[len(b)]
}

// Tokens memecah label di karakter non-alfanumerik, lowercase, dan membuang
// token kosong. Hasil selalu non-nil.
func Tokens(label string) []string {
	tokens := []string{}
	for _, t := range strings.FieldsFunc(strings.ToLower(label), isNonAlnum) {
		if t != "" {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

func isNonAlnum(r rune) bool {
	return (r < 'a' || r > 'z') && (r < '0' || r > '9')
}
