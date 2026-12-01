package render

import (
	"image"
	"image/color"
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func TestDisplayListFreezeDetectsImageUpdateAndPrefixSuffixDamage(t *testing.T) {
	res, err := ui.NewBlankImageResource(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	if err := res.UpdateRGBA(4, 4, make([]byte, 4*4*4)); err != nil {
		t.Fatal(err)
	}

	bg := ui.DrawCommand{
		Kind: ui.CommandQuad,
		Rect: ui.Rect{X: 0, Y: 0, W: 100, H: 100},
		Clip: ui.Rect{X: 0, Y: 0, W: 100, H: 100},
		Tint: ui.RGBA(20, 20, 20, 255),
	}
	imgCmd := ui.DrawCommand{
		Kind:   ui.CommandImage,
		Image:  res,
		Rect:   ui.Rect{X: 10, Y: 10, W: 4, H: 4},
		Clip:   ui.Rect{X: 0, Y: 0, W: 100, H: 100},
		Tint:   ui.RGBA(255, 255, 255, 255),
		Filter: ui.FilterNearest,
	}
	footer := ui.DrawCommand{
		Kind: ui.CommandQuad,
		Rect: ui.Rect{X: 80, Y: 80, W: 10, H: 10},
		Clip: ui.Rect{X: 0, Y: 0, W: 100, H: 100},
		Tint: ui.RGBA(200, 200, 200, 255),
	}

	first, err := Freeze(ui.Frame{Width: 100, Height: 100, Commands: []ui.DrawCommand{bg, imgCmd, footer}}, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Mutating res via UpdateRGBA must not alter the frozen first snapshot and must trigger damage.
	pixels := make([]byte, 4*4*4)
	pixels[0], pixels[3] = 255, 255
	if err := res.UpdateRGBA(4, 4, pixels); err != nil {
		t.Fatal(err)
	}
	if first.commands[1].Image.RGBAAt(0, 0) != (color.RGBA{}) {
		t.Fatal("UpdateRGBA mutated image captured in frozen DisplayList")
	}

	second, err := Freeze(ui.Frame{Width: 100, Height: 100, Commands: []ui.DrawCommand{bg, imgCmd, footer}}, first)
	if err != nil {
		t.Fatal(err)
	}
	wantImgDamage := image.Rect(10, 10, 14, 14)
	if second.Damage() != wantImgDamage {
		t.Fatalf("damage after ImageResource.UpdateRGBA = %v, want %v", second.Damage(), wantImgDamage)
	}

	// Inserting a small command before unchanged trailing commands should not invalidate the whole viewport.
	badge := ui.DrawCommand{
		Kind: ui.CommandQuad,
		Rect: ui.Rect{X: 2, Y: 2, W: 5, H: 5},
		Clip: ui.Rect{X: 0, Y: 0, W: 100, H: 100},
		Tint: ui.RGBA(255, 0, 0, 255),
	}
	third, err := Freeze(ui.Frame{Width: 100, Height: 100, Commands: []ui.DrawCommand{badge, bg, imgCmd, footer}}, second)
	if err != nil {
		t.Fatal(err)
	}
	wantInsertDamage := image.Rect(2, 2, 7, 7)
	if third.Damage() != wantInsertDamage {
		t.Fatalf("damage after prepending command = %v, want %v", third.Damage(), wantInsertDamage)
	}
}

func TestTextureCacheLRUEvictionOrder(t *testing.T) {
	// Each 4x4 RGBA image is 64 bytes; budget holds 2 images (128 bytes).
	cache := NewTextureCache(128)
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	k1 := TextureKey{ID: 1, Version: 1}
	k2 := TextureKey{ID: 2, Version: 1}
	k3 := TextureKey{ID: 3, Version: 1}

	cache.Request(k1, img, 1)
	cache.Request(k2, img, 1)
	uploads := cache.DrainUploads()
	if len(uploads) != 2 {
		t.Fatalf("expected 2 uploads, got %d", len(uploads))
	}
	cache.Commit(uploads[0], 101)
	cache.Commit(uploads[1], 102)

	// Touch k1 on frame 2 so k2 becomes the LRU entry.
	if h, ok := cache.Request(k1, img, 2); !ok || h != 101 {
		t.Fatalf("expected k1 resident handle 101, got %d (%v)", h, ok)
	}
	cache.Request(k3, img, 2)
	uploads = cache.DrainUploads()
	if len(uploads) != 1 || uploads[0].Key != k3 {
		t.Fatalf("unexpected upload for k3: %+v", uploads)
	}
	cache.Commit(uploads[0], 103)

	// k2 (handle 102, last used serial 1) should be retired; k1 and k3 remain resident.
	retired := cache.Collect(1)
	if len(retired) != 1 || retired[0] != 102 {
		t.Fatalf("expected LRU handle 102 to be evicted, got %v", retired)
	}
	if _, ok := cache.Request(k1, img, 3); !ok {
		t.Fatal("expected MRU k1 to remain resident")
	}
	if _, ok := cache.Request(k3, img, 3); !ok {
		t.Fatal("expected k3 to remain resident")
	}
}
