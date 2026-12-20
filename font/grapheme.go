package font

import "unicode"

// PreviousGrapheme returns the rune index of the grapheme cluster boundary
// preceding at (clamped to [0, len(r)]).
func PreviousGrapheme(r []rune, at int) int {
	at = min(max(at, 0), len(r))
	for i := at - 1; i >= 0; i-- {
		if GraphemeBreak(r, i) {
			return i
		}
	}
	return 0
}

// NextGrapheme returns the rune index of the grapheme cluster boundary
// following at (clamped to [0, len(r)]).
func NextGrapheme(r []rune, at int) int {
	at = min(max(at, 0), len(r))
	for i := at + 1; i < len(r); i++ {
		if GraphemeBreak(r, i) {
			return i
		}
	}
	return len(r)
}

// NearestGrapheme returns at if it is a grapheme cluster boundary, or the
// preceding boundary otherwise.
func NearestGrapheme(r []rune, at int) int {
	if at <= 0 {
		return 0
	}
	if at >= len(r) {
		return len(r)
	}
	if GraphemeBreak(r, at) {
		return at
	}
	return PreviousGrapheme(r, at)
}

// GraphemeBreak reports whether index i in r is a Unicode grapheme cluster boundary.
func GraphemeBreak(r []rune, i int) bool {
	if i <= 0 || i >= len(r) {
		return true
	}
	a, b := r[i-1], r[i]
	// Fast path for printable ASCII and precomposed Latin/Cyrillic runes (< U+0300,
	// or U+0400..U+0482 before Cyrillic combining marks).
	if a >= 0x20 && b >= 0x20 {
		if a < 0x7f && b < 0x7f {
			return true
		}
		if (a < 0x0300 || (a >= 0x0400 && a <= 0x0482)) &&
			(b < 0x0300 || (b >= 0x0400 && b <= 0x0482)) &&
			(a < 0x7f || a > 0x9f) && a != 0xad &&
			(b < 0x7f || b > 0x9f) && b != 0xad {
			return true
		}
	}
	if a == '\r' && b == '\n' {
		return false
	}
	if a == '\r' || a == '\n' || b == '\r' || b == '\n' || unicode.IsControl(a) || unicode.IsControl(b) {
		return true
	}
	if hangulLink(a, b) {
		return false
	}
	if unicode.Is(unicode.Mn, b) || unicode.Is(unicode.Me, b) || unicode.Is(unicode.Mc, b) || b == 0x200d || isVariation(b) || isSkinTone(b) {
		return false
	}
	if a == 0x200d && isPictograph(b) {
		for j := i - 2; j >= 0; j-- {
			if unicode.Is(unicode.Mn, r[j]) || isVariation(r[j]) {
				continue
			}
			if isPictograph(r[j]) {
				return false
			}
			break
		}
	}
	if isRegional(a) && isRegional(b) {
		n := 0
		for j := i - 1; j >= 0 && isRegional(r[j]); j-- {
			n++
		}
		return n%2 == 0
	}
	return true
}
func isVariation(r rune) bool  { return r >= 0xfe00 && r <= 0xfe0f || r >= 0xe0100 && r <= 0xe01ef }
func isSkinTone(r rune) bool   { return r >= 0x1f3fb && r <= 0x1f3ff }
func isRegional(r rune) bool   { return r >= 0x1f1e6 && r <= 0x1f1ff }
func isPictograph(r rune) bool { return r >= 0x1f000 && r <= 0x1faff || r >= 0x2600 && r <= 0x27bf }
func hangulClass(r rune) int {
	switch {
	case r >= 0x1100 && r <= 0x115f || r >= 0xa960 && r <= 0xa97c:
		return 1
	case r >= 0x1160 && r <= 0x11a7 || r >= 0xd7b0 && r <= 0xd7c6:
		return 2
	case r >= 0x11a8 && r <= 0x11ff || r >= 0xd7cb && r <= 0xd7fb:
		return 3
	case r >= 0xac00 && r <= 0xd7a3:
		if (r-0xac00)%28 == 0 {
			return 4
		}
		return 5
	}
	return 0
}
func hangulLink(a, b rune) bool {
	x, y := hangulClass(a), hangulClass(b)
	return x == 1 && (y == 1 || y == 2 || y == 4 || y == 5) ||
		(x == 2 || x == 4) && (y == 2 || y == 3) || (x == 3 || x == 5) && y == 3
}

// ByteOffset returns the byte index in text corresponding to rune index at.
func ByteOffset(text string, at int) int {
	if at <= 0 {
		return 0
	}
	count := 0
	for offset := range text {
		if count == at {
			return offset
		}
		count++
	}
	return len(text)
}
