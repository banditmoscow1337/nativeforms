package font

import "testing"

func TestFontLayoutCacheBoundAndCallerOwnership(t *testing.T) {
	ctx := NewContext()
	spec := Spec{Size: 14}
	first := ctx.Layout("layout cache", spec)
	first.Carets[0] = 12345
	second := ctx.Layout("layout cache", spec)
	if second.Carets[0] == 12345 {
		t.Fatal("caller changed cached caret positions")
	}
	bytes, entries, hits, misses := ctx.LayoutCacheStats()
	if bytes <= 0 || entries != 1 || hits != 1 || misses != 1 {
		t.Fatalf("cache stats: %d %d %d %d", bytes, entries, hits, misses)
	}
	ctx.SetLayoutCacheLimit(0)
	bytes, entries, _, _ = ctx.LayoutCacheStats()
	if bytes != 0 || entries != 0 {
		t.Fatal("layout cache did not evict")
	}
}

func TestFontAdvanceOnlyMatchesShapedLayout(t *testing.T) {
	for _, sample := range []string{"AV AV", "Е\u0308", "А\u0301", "\tA", "unknown", "A\u200bV"} {
		ctx := stageFiveTestContext()
		spec := Spec{Family: "primary", Size: 16}
		got := ctx.Advance(sample, spec)
		if bytes, _ := ctx.CacheUsage(); bytes != 0 {
			t.Fatalf("%q: measuring offscreen text rasterized %d glyph bytes", sample, bytes)
		}
		want := ctx.Layout(sample, spec).Advance
		if !nearStageFive(got, want) {
			t.Fatalf("%q: advance %v, layout %v", sample, got, want)
		}
	}
}

func TestFontLayoutSharedSlicesNeverCorruptedOnEviction(t *testing.T) {
	ctx := stageFiveTestContext()
	spec := Spec{Family: "primary", Size: 16}
	ctx.SetLayoutCacheLimit(512)
	first := ctx.LayoutSharedCarets("AV", spec)
	wantCarets := append([]float32(nil), first.Carets...)
	wantGlyphs := append([]PositionedGlyph(nil), first.Glyphs...)

	// Force repeated evictions and allocations in the layout cache.
	for i := 0; i < 64; i++ {
		_ = ctx.LayoutSharedCarets("different string "+string(rune('A'+i%26)), spec)
	}
	if len(first.Carets) != len(wantCarets) {
		t.Fatalf("carets length changed after eviction: %d vs %d", len(first.Carets), len(wantCarets))
	}
	for i := range wantCarets {
		if first.Carets[i] != wantCarets[i] {
			t.Fatalf("carets[%d] corrupted after eviction: got %v, want %v", i, first.Carets[i], wantCarets[i])
		}
	}
	if len(first.Glyphs) != len(wantGlyphs) {
		t.Fatalf("glyphs length changed after eviction: %d vs %d", len(first.Glyphs), len(wantGlyphs))
	}
	for i := range wantGlyphs {
		if first.Glyphs[i].ID != wantGlyphs[i].ID || first.Glyphs[i].X != wantGlyphs[i].X {
			t.Fatalf("glyphs[%d] corrupted after eviction: got %+v, want %+v", i, first.Glyphs[i], wantGlyphs[i])
		}
	}
}
