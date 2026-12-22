//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"testing"

	"github.com/banditmoscow1337/nativeforms/font"
)

func TestClearTypeRGBToAlpha(t *testing.T) {
	rgb := []byte{
		0, 0, 0,
		255, 255, 255,
		100, 150, 200,
	}
	got := clearTypeRGBToAlpha(rgb, 3, 1)
	if len(got) != 3 || got[0] != 0 || got[1] != 255 || got[2] != 150 {
		t.Fatalf("clearTypeRGBToAlpha = %v, want [0 255 150]", got)
	}
	if clearTypeRGBToAlpha(nil, 2, 2) != nil {
		t.Fatalf("expected nil on short buffer")
	}
}

func TestMergeRunBitmaps(t *testing.T) {
	runs := []dwriteRunBitmap{
		{
			bounds: rect{Left: 2, Top: 4, Right: 4, Bottom: 6},
			alpha:  []byte{100, 200, 50, 255},
		},
		{
			bounds: rect{Left: 3, Top: 4, Right: 5, Bottom: 6},
			alpha:  []byte{128, 60, 0, 180},
		},
	}
	mask, bounds, ok := mergeRunBitmaps(runs)
	if !ok {
		t.Fatalf("mergeRunBitmaps failed")
	}
	if bounds != (rect{Left: 2, Top: 4, Right: 5, Bottom: 6}) {
		t.Fatalf("union bounds = %+v, want {2 4 5 6}", bounds)
	}
	if mask.Bounds().Dx() != 3 || mask.Bounds().Dy() != 2 {
		t.Fatalf("mask dims = %v, want 3x2", mask.Bounds())
	}
	if got := mask.AlphaAt(0, 0).A; got != 100 {
		t.Fatalf("pixel (0,0) = %d, want 100", got)
	}
	if got := mask.AlphaAt(1, 0).A; got <= 200 {
		t.Fatalf("overlapping pixel (1,0) = %d, want > 200 after source-over", got)
	}
	if got := mask.AlphaAt(2, 1).A; got != 180 {
		t.Fatalf("pixel (2,1) = %d, want 180", got)
	}
}

func TestDirectWriteShaperValidationAndLRU(t *testing.T) {
	var nilShaper *dwriteShaper
	if _, ok := nilShaper.Shape("hi", 14); ok {
		t.Fatalf("nil shaper must return false")
	}
	s := &dwriteShaper{cache: make(map[dwriteShapeKey]*dwriteCacheEntry)}
	if _, ok := s.Shape("hi", 14); ok {
		t.Fatalf("uninitialized factory must return false")
	}

	// Verify LRU eviction enforces max entry cap.
	for i := 0; i < dwriteMaxCacheEntries+20; i++ {
		key := dwriteShapeKey{text: fmt.Sprintf("item-%d", i), size: 14, scale: 1}
		cost := 32
		s.evictLocked(cost)
		entry := &dwriteCacheEntry{key: key, value: font.ShapedText{Advance: float32(i)}, cost: cost}
		s.cache[key] = entry
		s.touchEntryLocked(entry)
		s.bytes += cost
	}
	if len(s.cache) > dwriteMaxCacheEntries {
		t.Fatalf("cache entries = %d, want <= %d", len(s.cache), dwriteMaxCacheEntries)
	}
	if _, exists := s.cache[dwriteShapeKey{text: "item-0", size: 14, scale: 1}]; exists {
		t.Fatalf("oldest cache entry was not evicted")
	}
}
