package android

import (
	"fmt"
	"image"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

// Compile-time ABI assertions verifying ui.Vertex matches the Vulkan / GLES shader layout.
var (
	_ [32 - unsafe.Sizeof(ui.Vertex{})]byte
	_ [unsafe.Sizeof(ui.Vertex{}) - 32]byte
	_ [unsafe.Offsetof(ui.Vertex{}.X) - 0]byte
	_ [unsafe.Offsetof(ui.Vertex{}.U) - 8]byte
	_ [8 - unsafe.Offsetof(ui.Vertex{}.U)]byte
	_ [unsafe.Offsetof(ui.Vertex{}.R) - 16]byte
	_ [16 - unsafe.Offsetof(ui.Vertex{}.R)]byte
)

const (
	gpuAtlasSize      = 1024
	gpuFramesInFlight = 3
	gpuTextureBudget  = 4 << 20
)

// gpuBackend is implemented by native Android GPU renderers (Vulkan and OpenGL ES 3.0).
// Surface attachment is decoupled from device creation so the GPU device, pipelines,
// glyph atlas, and image cache survive OnSurfaceDestroyed / OnSurfaceCreated across
// screen rotations and backgrounding.
type gpuBackend interface {
	render.Backend
	BackendName() string
	AttachSurface(window uintptr, width, height int) error
	DetachSurface()
	SetDrawableSize(width, height int)
	RenderStats() ui.RenderStats
}

func batchUsesBitmapFont(vertices []ui.Vertex, batch render.Batch) bool {
	const solidThreshold = float32(1.0 / gpuAtlasSize)
	end := min(len(vertices), batch.First+batch.Count)
	for i := batch.First; i < end; i++ {
		if vertices[i].U > solidThreshold || vertices[i].V > solidThreshold {
			return true
		}
	}
	return false
}

// imageToPremultipliedRGBA converts any image.Image into tightly packed
// premultiplied RGBA8 bytes suitable for Vulkan or OpenGL ES texture upload.
func imageToPremultipliedRGBA(source image.Image) ([]byte, int, int, error) {
	if source == nil {
		return nil, 0, 0, fmt.Errorf("android: nil image")
	}
	b := source.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, 0, 0, fmt.Errorf("android: empty texture")
	}
	if rgba, ok := source.(*image.RGBA); ok && b.Min == (image.Point{}) && rgba.Stride == w*4 {
		return rgba.Pix[:w*h*4], w, h, nil
	}
	if res, ok := source.(*ui.ImageResource); ok {
		if raw := res.Pixels(); len(raw) == w*h*4 {
			return raw, w, h, nil
		}
	}
	pixels := make([]byte, w*h*4)
	switch src := source.(type) {
	case *image.NRGBA:
		for y := 0; y < h; y++ {
			so := src.PixOffset(b.Min.X, b.Min.Y+y)
			do := y * w * 4
			row := src.Pix[so : so+w*4]
			dst := pixels[do : do+w*4]
			for i := 0; i < len(row); i += 4 {
				a := uint32(row[i+3])
				dst[i] = byte((uint32(row[i])*a + 127) / 255)
				dst[i+1] = byte((uint32(row[i+1])*a + 127) / 255)
				dst[i+2] = byte((uint32(row[i+2])*a + 127) / 255)
				dst[i+3] = byte(a)
			}
		}
	case *ui.ImageResource:
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				c := src.RGBAAt(b.Min.X+x, b.Min.Y+y)
				i := (y*w + x) * 4
				pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = c.R, c.G, c.B, c.A
			}
		}
	default:
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, a := source.At(x, y).RGBA()
				i := ((y-b.Min.Y)*w + x - b.Min.X) * 4
				pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = byte(r>>8), byte(g>>8), byte(bl>>8), byte(a>>8)
			}
		}
	}
	return pixels, w, h, nil
}
