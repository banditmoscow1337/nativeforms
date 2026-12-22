//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"testing"

	"github.com/banditmoscow1337/nativeforms/font"
)

func TestPangoUnitConversionAndCompactSurface(t *testing.T) {
	if got := pangoToFloat(1024 * 14); got != 14 {
		t.Fatalf("pangoToFloat(14pt) = %v, want 14", got)
	}
	// Stride 8, width 3, height 2 -> compact to 3x2 without padding bytes.
	raw := []byte{
		10, 20, 30, 0, 0, 0, 0, 0,
		40, 50, 60, 0, 0, 0, 0, 0,
	}
	mask := compactA8Surface(raw, 3, 2, 8)
	if mask == nil || mask.Bounds().Dx() != 3 || mask.Bounds().Dy() != 2 {
		t.Fatalf("unexpected mask bounds: %v", mask)
	}
	if mask.AlphaAt(0, 0).A != 10 || mask.AlphaAt(2, 0).A != 30 || mask.AlphaAt(1, 1).A != 50 {
		t.Fatalf("unexpected compacted pixels: %v", mask.Pix)
	}
	if compactA8Surface(raw, 4, 2, 3) != nil {
		t.Fatalf("expected nil when stride < width")
	}
}

func TestPangoShaperValidationAndLRU(t *testing.T) {
	var nilShaper *pangoShaper
	if _, ok := nilShaper.Shape("hi", 14); ok {
		t.Fatalf("nil shaper must return false")
	}
	s := &pangoShaper{cache: make(map[pangoShapeKey]*pangoCacheEntry)}
	if _, ok := s.Shape("hi", 14); ok {
		t.Fatalf("uninitialized shaper must return false")
	}

	for i := 0; i < pangoMaxCacheEntries+20; i++ {
		key := pangoShapeKey{text: fmt.Sprintf("line-%d", i), size: 14, scale: 1}
		cost := 32
		s.evictLocked(cost)
		entry := &pangoCacheEntry{key: key, value: font.ShapedText{Advance: float32(i)}, cost: cost}
		s.cache[key] = entry
		s.touchEntryLocked(entry)
		s.bytes += cost
	}
	if len(s.cache) > pangoMaxCacheEntries {
		t.Fatalf("cache entries = %d, want <= %d", len(s.cache), pangoMaxCacheEntries)
	}
	if _, exists := s.cache[pangoShapeKey{text: "line-0", size: 14, scale: 1}]; exists {
		t.Fatalf("oldest cache entry was not evicted")
	}
}
