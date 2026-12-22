//go:build windows && (amd64 || arm64)

package windows

import "testing"

func TestUTF16OffsetToRuneIndex(t *testing.T) {
	// "a🙂b": 'a' (1 unit), '🙂' (2 units), 'b' (1 unit) -> total 4 UTF-16 units, 3 runes.
	s := "a🙂b"
	cases := []struct {
		offset int
		want   int
	}{
		{-1, 0},
		{0, 0},
		{1, 1}, // right before emoji
		{2, 2}, // mid-surrogate advances cleanly past emoji
		{3, 2}, // right after emoji (before 'b')
		{4, 3}, // end of string
		{99, 3},
	}
	for _, tc := range cases {
		if got := utf16OffsetToRuneIndex(s, tc.offset); got != tc.want {
			t.Errorf("utf16OffsetToRuneIndex(%q, %d) = %d, want %d", s, tc.offset, got, tc.want)
		}
	}
	// CJK / Cyrillic (1 UTF-16 unit per rune).
	if got := utf16OffsetToRuneIndex("日本語", 2); got != 2 {
		t.Fatalf("CJK offset 2 = %d, want 2", got)
	}
	if got := utf16OffsetToRuneIndex("", 3); got != 0 {
		t.Fatalf("empty string offset 3 = %d, want 0", got)
	}
}
