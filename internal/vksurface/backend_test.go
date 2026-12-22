package vksurface

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"testing"

	"github.com/banditmoscow1337/minivk/vk"
	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

func TestSurfaceExtension(t *testing.T) {
	cases := map[string]string{
		"android": "VK_KHR_android_surface",
		"win32":   "VK_KHR_win32_surface",
		"xlib":    "VK_KHR_xlib_surface",
		"xcb":     "VK_KHR_xcb_surface",
		"wayland": "VK_KHR_wayland_surface",
	}
	for backend, want := range cases {
		got, err := SurfaceExtension(backend)
		if err != nil {
			t.Fatalf("SurfaceExtension(%q) unexpected error: %v", backend, err)
		}
		if got != want {
			t.Fatalf("SurfaceExtension(%q) = %q, want %q", backend, got, want)
		}
	}
	if _, err := SurfaceExtension("unknown"); !errors.Is(err, render.ErrUnavailable) {
		t.Fatalf("SurfaceExtension(unknown) error = %v, want ErrUnavailable", err)
	}
}

func TestSurfaceHandle(t *testing.T) {
	h := SurfaceHandle{Backend: "win32", Display: 0x1000, Handle: 0x2000, Extra: 0x3000}
	b, d, w, e := h.VulkanSurfaceHandle()
	if b != "win32" || d != 0x1000 || w != 0x2000 || e != 0x3000 {
		t.Fatalf("VulkanSurfaceHandle() = (%q, %x, %x, %x)", b, d, w, e)
	}
}

func TestChooseSwapExtent(t *testing.T) {
	fixed := vk.VkSurfaceCapabilitiesKHR{
		CurrentExtent:  vk.VkExtent2D{Width: 1280, Height: 720},
		MinImageExtent: vk.VkExtent2D{Width: 1, Height: 1},
		MaxImageExtent: vk.VkExtent2D{Width: 4096, Height: 4096},
	}
	if got := chooseSwapExtent(fixed, 800, 600); got != fixed.CurrentExtent {
		t.Fatalf("fixed CurrentExtent = %+v, want %+v", got, fixed.CurrentExtent)
	}

	dynamic := vk.VkSurfaceCapabilitiesKHR{
		CurrentExtent:  vk.VkExtent2D{Width: 0xFFFFFFFF, Height: 0xFFFFFFFF},
		MinImageExtent: vk.VkExtent2D{Width: 64, Height: 64},
		MaxImageExtent: vk.VkExtent2D{Width: 1920, Height: 1080},
	}
	if got := chooseSwapExtent(dynamic, 32, 2000); got != (vk.VkExtent2D{Width: 64, Height: 1080}) {
		t.Fatalf("clamped dynamic extent = %+v, want {64 1080}", got)
	}
}

func TestChooseCompositeAlpha(t *testing.T) {
	if got := chooseCompositeAlpha(vk.VK_COMPOSITE_ALPHA_OPAQUE_BIT_KHR | vk.VK_COMPOSITE_ALPHA_INHERIT_BIT_KHR); got != vk.VK_COMPOSITE_ALPHA_OPAQUE_BIT_KHR {
		t.Fatalf("got %x, want OPAQUE", got)
	}
	if got := chooseCompositeAlpha(vk.VK_COMPOSITE_ALPHA_PRE_MULTIPLIED_BIT_KHR | vk.VK_COMPOSITE_ALPHA_INHERIT_BIT_KHR); got != vk.VK_COMPOSITE_ALPHA_PRE_MULTIPLIED_BIT_KHR {
		t.Fatalf("got %x, want PRE_MULTIPLIED", got)
	}
	if got := chooseCompositeAlpha(vk.VK_COMPOSITE_ALPHA_INHERIT_BIT_KHR); got != vk.VK_COMPOSITE_ALPHA_INHERIT_BIT_KHR {
		t.Fatalf("got %x, want INHERIT", got)
	}
}

func TestBatchUsesBitmapFont(t *testing.T) {
	solid := []ui.Vertex{{U: 0.0005, V: 0.0005}, {U: 0.0005, V: 0.0005}}
	if batchUsesBitmapFont(solid, render.Batch{First: 0, Count: 2}) {
		t.Fatalf("solid white texel should not be classified as bitmap font")
	}
	glyph := []ui.Vertex{{U: 0.25, V: 0.1}}
	if !batchUsesBitmapFont(glyph, render.Batch{First: 0, Count: 1}) {
		t.Fatalf("glyph UV should be classified as bitmap font")
	}
}

func TestImageToPremultipliedRGBA(t *testing.T) {
	if _, _, _, err := imageToPremultipliedRGBA(nil); err == nil {
		t.Fatalf("expected error for nil image")
	}
	src := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	src.SetNRGBA(0, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	pix, w, h, err := imageToPremultipliedRGBA(src)
	if err != nil || w != 1 || h != 1 || len(pix) != 4 {
		t.Fatalf("unexpected result: w=%d h=%d len=%d err=%v", w, h, len(pix), err)
	}
	if pix[0] != 100 || pix[1] != 50 || pix[2] != 25 || pix[3] != 128 {
		t.Fatalf("premultiplied = %v, want [100 50 25 128]", pix)
	}
}

func TestBackendDetachedGuards(t *testing.T) {
	var b Backend
	if b.Kind() != render.Hardware {
		t.Fatalf("Kind() = %v, want Hardware", b.Kind())
	}
	if b.BackendName() != "hardware/vulkan" {
		t.Fatalf("BackendName() = %q", b.BackendName())
	}
	if err := b.RenderAtScale(ui.Frame{Width: 100, Height: 100}, nil, 1); !errors.Is(err, render.ErrUnavailable) {
		t.Fatalf("RenderAtScale on uninitialized backend = %v, want ErrUnavailable", err)
	}
	if err := b.AttachSurface(SurfaceHandle{Backend: "win32"}, 100, 100); !errors.Is(err, render.ErrUnavailable) {
		t.Fatalf("AttachSurface on uninitialized backend = %v, want ErrUnavailable", err)
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close on zero Backend: %v", err)
	}
}

func TestEmbeddedSPIRVShaders(t *testing.T) {
	const spirvMagic uint32 = 0x07230203
	shaders := map[string][]byte{
		"native.vert.spv":       nativeVertSPV,
		"native_atlas.frag.spv": nativeAtlasFragSPV,
		"native_image.frag.spv": nativeImageFragSPV,
	}
	for name, data := range shaders {
		if len(data) < 20 {
			t.Fatalf("%s too small: %d bytes", name, len(data))
		}
		if len(data)%4 != 0 {
			t.Fatalf("%s length %d is not 4-byte aligned", name, len(data))
		}
		if got := binary.LittleEndian.Uint32(data[:4]); got != spirvMagic {
			t.Fatalf("%s magic = 0x%08x, want 0x%08x", name, got, spirvMagic)
		}
	}
}
