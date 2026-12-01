package software

import (
	"image"
	"testing"
)

func TestUpdateBGRAReusesUnchangedTiles(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 130, 130))
	dst := make([]byte, 130*130*4)
	if got := UpdateBGRA(dst, src, false); got != src.Bounds() {
		t.Fatalf("initial damage %v", got)
	}
	if got := UpdateBGRA(dst, src, true); !got.Empty() {
		t.Fatalf("unchanged damage %v", got)
	}
	i := src.PixOffset(70, 80)
	src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3] = 10, 20, 30, 255
	if got := UpdateBGRA(dst, src, true); got != image.Rect(64, 64, 128, 128) {
		t.Fatalf("tile damage %v", got)
	}
	j := (80*130 + 70) * 4
	if dst[j] != 30 || dst[j+1] != 20 || dst[j+2] != 10 || dst[j+3] != 255 {
		t.Fatalf("BGRA pixel: %v", dst[j:j+4])
	}
}

func TestUpdateBGRARegionCopiesOnlyDamage(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 16, 16))
	dst := make([]byte, 16*16*4)
	// Paint pixel inside and outside the target region.
	in := src.PixOffset(4, 5)
	src.Pix[in], src.Pix[in+1], src.Pix[in+2], src.Pix[in+3] = 10, 20, 30, 255
	out := src.PixOffset(12, 12)
	src.Pix[out], src.Pix[out+1], src.Pix[out+2], src.Pix[out+3] = 90, 80, 70, 255

	got := UpdateBGRARegion(dst, src, image.Rect(2, 2, 8, 8))
	if got != image.Rect(2, 2, 8, 8) {
		t.Fatalf("UpdateBGRARegion = %v, want (2,2)-(8,8)", got)
	}
	jIn := (5*16 + 4) * 4
	if dst[jIn] != 30 || dst[jIn+1] != 20 || dst[jIn+2] != 10 || dst[jIn+3] != 255 {
		t.Fatalf("inside pixel not updated: %v", dst[jIn:jIn+4])
	}
	jOut := (12*16 + 12) * 4
	if dst[jOut] != 0 || dst[jOut+1] != 0 || dst[jOut+2] != 0 || dst[jOut+3] != 0 {
		t.Fatalf("outside pixel unexpectedly modified: %v", dst[jOut:jOut+4])
	}
	if scaled := ScaleDamage(image.Rect(1, 1, 5, 5), 1.5, image.Rect(0, 0, 16, 16)); scaled != image.Rect(1, 1, 8, 8) {
		t.Fatalf("ScaleDamage = %v, want (1,1)-(8,8)", scaled)
	}
}
