package android

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/font"
)

func TestAndroidTextShaperRoundTripAndCache(t *testing.T) {
	var calls atomic.Int32
	host := &fakeHost{
		onShapeText: func(text string, size, scale float32) []byte {
			calls.Add(1)
			runes := utf8.RuneCountInString(text)
			carets := make([]float32, runes+1)
			for i := range carets {
				carets[i] = float32(i) * size * 0.5
			}
			w, h := 8, 4
			alpha := make([]byte, w*h)
			for i := range alpha {
				alpha[i] = byte(i * 7)
			}
			return encodeShapedText(float32(runes)*size*0.5, -0.5, 1.25, carets, w, h, alpha)
		},
	}

	shaper := NewTextShaper(host)

	// Arabic RTL + emoji (multi-byte UTF-8 and surrogate pair in UTF-16).
	sample := "مرحبا 🙂"
	shaped, ok := shaper.ShapeAtScale(sample, 18, 2.0)
	if !ok {
		t.Fatalf("ShapeAtScale returned ok=false")
	}
	if calls.Load() != 1 {
		t.Fatalf("host.ShapeText calls = %d, want 1", calls.Load())
	}
	if wantCarets := utf8.RuneCountInString(sample) + 1; len(shaped.Carets) != wantCarets {
		t.Fatalf("carets = %d, want %d", len(shaped.Carets), wantCarets)
	}
	if shaped.Mask == nil || shaped.Mask.Bounds().Dx() != 8 || shaped.Mask.Bounds().Dy() != 4 {
		t.Fatalf("unexpected mask: %+v", shaped.Mask)
	}
	if shaped.OffsetX != -0.5 || shaped.OffsetY != 1.25 {
		t.Fatalf("unexpected offsets: (%v, %v)", shaped.OffsetX, shaped.OffsetY)
	}

	// Second identical call must hit LRU cache (no extra host call).
	shaped2, ok := shaper.ShapeAtScale(sample, 18, 2.0)
	if !ok || calls.Load() != 1 {
		t.Fatalf("expected cache hit: ok=%v calls=%d", ok, calls.Load())
	}
	if shaped2.Advance != shaped.Advance {
		t.Fatalf("cached advance mismatch: %v != %v", shaped2.Advance, shaped.Advance)
	}

	// Empty string fast path does not call host.
	empty, ok := shaper.Shape("", 18)
	if !ok || len(empty.Carets) != 1 || empty.Carets[0] != 0 || calls.Load() != 1 {
		t.Fatalf("unexpected empty shape result: %+v ok=%v calls=%d", empty, ok, calls.Load())
	}
}

func TestAndroidTextShaperValidationAndFallback(t *testing.T) {
	host := &fakeHost{
		onShapeText: func(text string, size, scale float32) []byte {
			switch text {
			case "nil":
				return nil
			case "bad-magic":
				b := encodeShapedText(10, 0, 0, []float32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, 0, 0, nil)
				b[0] ^= 0xFF
				return b
			case "nan-advance":
				return encodeShapedText(float32(math.NaN()), 0, 0, make([]float32, len(text)+1), 0, 0, nil)
			case "wrong-carets":
				return encodeShapedText(10, 0, 0, []float32{0, 5}, 0, 0, nil)
			case "truncated":
				b := encodeShapedText(10, 0, 0, make([]float32, len(text)+1), 4, 4, make([]byte, 16))
				return b[:len(b)-3]
			default:
				return nil
			}
		},
	}

	shaper := NewTextShaper(host)
	for _, tc := range []string{"nil", "bad-magic", "nan-advance", "wrong-carets", "truncated"} {
		if _, ok := shaper.ShapeAtScale(tc, 16, 1); ok {
			t.Fatalf("expected %q to fail validation and fall back", tc)
		}
	}
	if _, ok := shaper.ShapeAtScale("ok", 0, 1); ok {
		t.Fatalf("expected zero fontSize to fail")
	}
	if _, ok := shaper.ShapeAtScale("ok", 16, 9); ok {
		t.Fatalf("expected scale > 8 to fail")
	}
	if _, ok := shaper.ShapeAtScale(string([]byte{0xff, 0xfe}), 16, 1); ok {
		t.Fatalf("expected invalid UTF-8 to fail")
	}
}

func TestAndroidTextShaperLRUEviction(t *testing.T) {
	// Test entry-count cap (512).
	smallHost := &fakeHost{
		onShapeText: func(text string, size, scale float32) []byte {
			carets := make([]float32, utf8.RuneCountInString(text)+1)
			return encodeShapedText(10, 0, 0, carets, 2, 2, []byte{1, 2, 3, 4})
		},
	}
	s := NewTextShaper(smallHost).(*androidTextShaper)
	for i := 0; i < shaperMaxEntries+50; i++ {
		if _, ok := s.ShapeAtScale(fmt.Sprintf("item-%d", i), 16, 1); !ok {
			t.Fatalf("ShapeAtScale failed at %d", i)
		}
	}
	entries, totalBytes := s.cacheStats()
	if entries > shaperMaxEntries {
		t.Fatalf("entries = %d, exceeds max %d", entries, shaperMaxEntries)
	}
	if totalBytes > shaperMaxBytes {
		t.Fatalf("bytes = %d, exceeds max %d", totalBytes, shaperMaxBytes)
	}

	// Test byte-budget cap (4 MiB).
	const bigW, bigH = 1024, 1024 // 1 MiB per mask
	bigPixels := make([]byte, bigW*bigH)
	bigHost := &fakeHost{
		onShapeText: func(text string, size, scale float32) []byte {
			carets := make([]float32, utf8.RuneCountInString(text)+1)
			return encodeShapedText(100, 0, 0, carets, bigW, bigH, bigPixels)
		},
	}
	bigShaper := NewTextShaper(bigHost).(*androidTextShaper)
	for i := 0; i < 6; i++ {
		if _, ok := bigShaper.ShapeAtScale(fmt.Sprintf("big-%d", i), 24, 2); !ok {
			t.Fatalf("big ShapeAtScale failed at %d", i)
		}
	}
	bigEntries, bigBytes := bigShaper.cacheStats()
	if bigBytes > shaperMaxBytes {
		t.Fatalf("big cache bytes = %d, exceeds budget %d", bigBytes, shaperMaxBytes)
	}
	if bigEntries >= 6 {
		t.Fatalf("expected eviction under 4 MiB budget, still have %d entries", bigEntries)
	}
}

func TestEnableTextShaperIntegration(t *testing.T) {
	host := &fakeHost{
		onShapeText: func(text string, size, scale float32) []byte {
			carets := make([]float32, utf8.RuneCountInString(text)+1)
			for i := range carets {
				carets[i] = float32(i) * 8
			}
			return encodeShapedText(float32(len(carets)-1)*8, 0, 0, carets, 4, 4, make([]byte, 16))
		},
	}
	EnableTextShaper(host)
	defer EnableTextShaper(nil)

	if !font.HasTextShaper() {
		t.Fatalf("expected font.HasTextShaper() == true")
	}
	shaped, scale, ok := font.ShapeTextRaster("fi", 16, 2.5)
	if !ok || scale != 2.5 || shaped.Advance != 16 {
		t.Fatalf("ShapeTextRaster = (%+v, %v, %v)", shaped, scale, ok)
	}
}

func TestLoadSystemFontsFromDirSkipsMissingAndInvalid(t *testing.T) {
	dir := t.TempDir()
	// Write a corrupt file under a known font name; loader must skip it cleanly.
	if err := os.WriteFile(filepath.Join(dir, "Roboto-Regular.ttf"), []byte("not-a-ttf"), 0o600); err != nil {
		t.Fatalf("write corrupt font: %v", err)
	}
	ctx := LoadSystemFontsFromDir(dir)
	if ctx == nil {
		t.Fatalf("LoadSystemFontsFromDir returned nil")
	}
}
