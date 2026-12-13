package engine

import "strings"

// FoldConfusables folds homoglyph and leetspeak characters, e.g. "g00gle" becomes "google".
func FoldConfusables(s string) string {
	s = strings.ToLower(s)

	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); i++ {
		// Two-letter folds run first so "rn" cannot be folded twice by accident.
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

// EditDistance returns the byte-wise OSA distance (insert, delete, substitute, transpose).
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

	// One-dimensional rows avoid allocating a [][]int per call.
	cols := len(b) + 1
	prev2 := make([]int, cols)
	prev1 := make([]int, cols)
	cur := make([]int, cols)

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

			best := prev1[j] + 1 // delete
			if v := cur[j-1] + 1; v < best {
				best = v // insert
			}
			if v := prev1[j-1] + cost; v < best {
				best = v // substitute
			}

			// Transposition: a[i-2]a[i-1] == b[j-1]b[j-2].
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

// Tokens splits a label on non-alphanumeric characters, lowercases it, and drops empties.
func Tokens(label string) []string {
	tokens := []string{}
	for _, t := range strings.FieldsFunc(strings.ToLower(label), isNonAlnum) {
		if t != "" {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

// isNonAlnum reports whether r is outside a-z and 0-9.
func isNonAlnum(r rune) bool {
	return (r < 'a' || r > 'z') && (r < '0' || r > '9')
}
