package core

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"sync"
	"sync/atomic"
)

var (
	nextImageID        atomic.Uint64
	sharedDarkChkOnce  sync.Once
	sharedDarkChkImage *ImageResource
)

// SharedCheckerboardResource returns a shared 16x16 dark transparency
// checkerboard texture suitable for pixel-art and sprite editors.
func SharedCheckerboardResource() *ImageResource {
	sharedDarkChkOnce.Do(func() {
		const size = 16
		img := image.NewRGBA(image.Rect(0, 0, size, size))
		c1 := color.RGBA{R: 0x1b, G: 0x24, B: 0x30, A: 0xff}
		c2 := color.RGBA{R: 0x25, G: 0x30, B: 0x3d, A: 0xff}
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				if ((x/8)+(y/8))%2 == 0 {
					img.SetRGBA(x, y, c2)
				} else {
					img.SetRGBA(x, y, c1)
				}
			}
		}
		sharedDarkChkImage, _ = NewImageResource(img)
	})
	return sharedDarkChkImage
}

// DecodeImageResource reads a PNG, JPEG or GIF image into an immutable RGBA
// snapshot. For animated GIFs it uses the first frame.
func DecodeImageResource(reader io.Reader) (*ImageResource, error) {
	if reader == nil {
		return nil, fmt.Errorf("image reader is nil")
	}
	source, _, err := image.Decode(reader)
	if err != nil {
		return nil, err
	}
	return NewImageResource(source)
}

type imageSnapshot struct {
	version       uint64
	width, height int
	pixels        []byte
}

// ImageResource holds versioned premultiplied RGBA pixels for UI rendering.
type ImageResource struct {
	id       uint64
	versions *atomic.Uint64
	snap     atomic.Pointer[imageSnapshot]
}

func (resource *ImageResource) currentSnapshot() *imageSnapshot {
	if resource == nil {
		return nil
	}
	return resource.snap.Load()
}

// Snapshot returns an immutable *ImageResource frozen at the current version.
// Subsequent UpdateRGBA, UpdateNRGBA, or UpdateImage calls publish a new
// copy-on-write snapshot without mutating any previously taken Snapshot.
func (resource *ImageResource) Snapshot() *ImageResource {
	if resource == nil {
		return nil
	}
	s := resource.snap.Load()
	if s == nil {
		return nil
	}
	frozen := &ImageResource{
		id:       resource.id,
		versions: resource.versions,
	}
	frozen.snap.Store(s)
	return frozen
}

// NewBlankImageResource allocates a transparent ImageResource of width x height
// ready for copy-on-write pixel updates via UpdateNRGBA, UpdateRGBA, or UpdateImage.
func NewBlankImageResource(width, height int) (*ImageResource, error) {
	if err := validateImageDimensions(width, height); err != nil {
		return nil, err
	}
	resource := &ImageResource{
		id:       nextImageID.Add(1),
		versions: new(atomic.Uint64),
	}
	resource.versions.Store(1)
	resource.snap.Store(&imageSnapshot{
		version: 1,
		width:   width,
		height:  height,
		pixels:  make([]byte, width*height*4),
	})
	return resource, nil
}

// NewImageResource creates an [ImageResource] from raw RGBA pixel data.
func NewImageResource(source image.Image) (*ImageResource, error) {
	snap, err := copyImageSnapshot(source, 1)
	if err != nil {
		return nil, err
	}
	resource := &ImageResource{
		id:       nextImageID.Add(1),
		versions: new(atomic.Uint64),
	}
	resource.versions.Store(1)
	resource.snap.Store(snap)
	return resource, nil
}

// Replace returns a new [ImageResource] sharing resource's ID with an
// incremented version and pixels copied from source.
func (resource *ImageResource) Replace(source image.Image) (*ImageResource, error) {
	if resource == nil || resource.versions == nil {
		return nil, fmt.Errorf("cannot replace an uninitialized image resource")
	}
	snap, err := copyImageSnapshot(source, 0)
	if err != nil {
		return nil, err
	}
	snap.version = resource.versions.Add(1)
	replacement := &ImageResource{
		id:       resource.id,
		versions: resource.versions,
	}
	replacement.snap.Store(snap)
	return replacement, nil
}

// UpdateRGBA atomically publishes a new immutable premultiplied RGBA snapshot
// and increments Version(). Previously captured snapshots remain unchanged.
func (resource *ImageResource) UpdateRGBA(width, height int, rgba []byte) error {
	if resource == nil || resource.versions == nil {
		return fmt.Errorf("cannot update an uninitialized image resource")
	}
	if err := validateImageDimensions(width, height); err != nil {
		return err
	}
	needed := width * height * 4
	if len(rgba) < needed {
		return fmt.Errorf("pixel buffer too short: got %d bytes, need %d", len(rgba), needed)
	}
	pixels := make([]byte, needed)
	copy(pixels, rgba[:needed])
	resource.snap.Store(&imageSnapshot{
		version: resource.versions.Add(1),
		width:   width,
		height:  height,
		pixels:  pixels,
	})
	return nil
}

// UpdateNRGBA atomically publishes a new immutable premultiplied RGBA snapshot
// converted from straight-alpha NRGBA pixels and increments Version().
func (resource *ImageResource) UpdateNRGBA(width, height int, nrgba []byte) error {
	if resource == nil || resource.versions == nil {
		return fmt.Errorf("cannot update an uninitialized image resource")
	}
	if err := validateImageDimensions(width, height); err != nil {
		return err
	}
	needed := width * height * 4
	if len(nrgba) < needed {
		return fmt.Errorf("pixel buffer too short: got %d bytes, need %d", len(nrgba), needed)
	}
	pixels := make([]byte, needed)
	src := nrgba[:needed]
	for i := 0; i < needed; i += 4 {
		a := uint32(src[i+3])
		switch a {
		case 255:
			pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = src[i], src[i+1], src[i+2], 255
		case 0:
			pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = 0, 0, 0, 0
		default:
			pixels[i] = byte((uint32(src[i])*a + 127) / 255)
			pixels[i+1] = byte((uint32(src[i+1])*a + 127) / 255)
			pixels[i+2] = byte((uint32(src[i+2])*a + 127) / 255)
			pixels[i+3] = byte(a)
		}
	}
	resource.snap.Store(&imageSnapshot{
		version: resource.versions.Add(1),
		width:   width,
		height:  height,
		pixels:  pixels,
	})
	return nil
}

// UpdateImage atomically publishes a new immutable premultiplied RGBA snapshot
// from source and increments Version().
func (resource *ImageResource) UpdateImage(source image.Image) error {
	if resource == nil || resource.versions == nil {
		return fmt.Errorf("cannot update an uninitialized image resource")
	}
	snap, err := copyImageSnapshot(source, 0)
	if err != nil {
		return err
	}
	snap.version = resource.versions.Add(1)
	resource.snap.Store(snap)
	return nil
}

func validateImageDimensions(width, height int) error {
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 ||
		int64(width)*int64(height) > 64*1024*1024 {
		return fmt.Errorf("invalid image dimensions: %d x %d", width, height)
	}
	return nil
}

func copyPixelsFromImage(pixels []byte, width, height int, source image.Image) {
	bounds := source.Bounds()
	switch src := source.(type) {
	case *image.RGBA:
		for y := 0; y < height; y++ {
			so := src.PixOffset(bounds.Min.X, bounds.Min.Y+y)
			do := y * width * 4
			copy(pixels[do:do+width*4], src.Pix[so:so+width*4])
		}
	case *image.NRGBA:
		for y := 0; y < height; y++ {
			so := src.PixOffset(bounds.Min.X, bounds.Min.Y+y)
			do := y * width * 4
			row := src.Pix[so : so+width*4]
			dst := pixels[do : do+width*4]
			for i := 0; i < len(row); i += 4 {
				a := uint32(row[i+3])
				switch a {
				case 255:
					dst[i], dst[i+1], dst[i+2], dst[i+3] = row[i], row[i+1], row[i+2], 255
				case 0:
					dst[i], dst[i+1], dst[i+2], dst[i+3] = 0, 0, 0, 0
				default:
					dst[i] = byte((uint32(row[i])*a + 127) / 255)
					dst[i+1] = byte((uint32(row[i+1])*a + 127) / 255)
					dst[i+2] = byte((uint32(row[i+2])*a + 127) / 255)
					dst[i+3] = byte(a)
				}
			}
		}
	case *ImageResource:
		snap := src.currentSnapshot()
		if snap == nil {
			clear(pixels)
			return
		}
		if bounds.Min == (image.Point{}) && snap.width == width && snap.height == height {
			copy(pixels, snap.pixels)
		} else {
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					sx, sy := bounds.Min.X+x, bounds.Min.Y+y
					i := (y*width + x) * 4
					if sx >= 0 && sy >= 0 && sx < snap.width && sy < snap.height {
						si := (sy*snap.width + sx) * 4
						pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = snap.pixels[si], snap.pixels[si+1], snap.pixels[si+2], snap.pixels[si+3]
					} else {
						pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = 0, 0, 0, 0
					}
				}
			}
		}
	default:
		clear(pixels)
		dstImg := &image.RGBA{Pix: pixels, Stride: width * 4, Rect: image.Rect(0, 0, width, height)}
		draw.Draw(dstImg, dstImg.Bounds(), source, bounds.Min, draw.Src)
	}
}

func copyImageSnapshot(source image.Image, version uint64) (*imageSnapshot, error) {
	if source == nil {
		return nil, fmt.Errorf("image source is nil")
	}
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if err := validateImageDimensions(width, height); err != nil {
		return nil, err
	}
	pixels := make([]byte, width*height*4)
	copyPixelsFromImage(pixels, width, height, source)
	return &imageSnapshot{version: version, width: width, height: height, pixels: pixels}, nil
}

// ID returns the unique identifier for resource, or 0 if resource is nil.
func (resource *ImageResource) ID() uint64 {
	if resource == nil {
		return 0
	}
	return resource.id
}

// Version returns the current monotonic pixel snapshot version, or 0 if nil.
func (resource *ImageResource) Version() uint64 {
	s := resource.currentSnapshot()
	if s == nil {
		return 0
	}
	return s.version
}

// BumpVersion atomically increments and stores the resource version.
func (resource *ImageResource) BumpVersion() uint64 {
	v := resource.versions.Add(1)
	resource.SetVersion(v)
	return v
}

// SetVersion advances the snapshot version to version if it is strictly greater
// than the current version, returning true on success.
func (resource *ImageResource) SetVersion(version uint64) bool {
	s := resource.currentSnapshot()
	if s == nil || version <= s.version {
		return false
	}
	resource.snap.Store(&imageSnapshot{
		version: version,
		width:   s.width,
		height:  s.height,
		pixels:  s.pixels,
	})
	return true
}

// Width returns the image width in pixels, or 0 if nil.
func (resource *ImageResource) Width() int {
	s := resource.currentSnapshot()
	if s == nil {
		return 0
	}
	return s.width
}

// Height returns the image height in pixels, or 0 if nil.
func (resource *ImageResource) Height() int {
	s := resource.currentSnapshot()
	if s == nil {
		return 0
	}
	return s.height
}

// Bounds returns the image rectangle [0, Width) x [0, Height), implementing [image.Image].
func (resource *ImageResource) Bounds() image.Rectangle {
	s := resource.currentSnapshot()
	if s == nil {
		return image.Rectangle{}
	}
	return image.Rect(0, 0, s.width, s.height)
}

// Pixels returns the underlying immutable premultiplied RGBA pixel buffer for
// zero-copy GPU texture upload. Callers must not mutate the returned slice.
func (resource *ImageResource) Pixels() []byte {
	s := resource.currentSnapshot()
	if s == nil {
		return nil
	}
	return s.pixels
}

// RGBAAt returns the premultiplied RGBA pixel at (x, y), or zero if out of bounds.
func (resource *ImageResource) RGBAAt(x, y int) color.RGBA {
	s := resource.currentSnapshot()
	if s == nil || x < 0 || y < 0 || x >= s.width || y >= s.height {
		return color.RGBA{}
	}
	i := (y*s.width + x) * 4
	return color.RGBA{R: s.pixels[i], G: s.pixels[i+1], B: s.pixels[i+2], A: s.pixels[i+3]}
}

// ColorModel returns color.RGBAModel so ImageResource satisfies image.Image
// and backends can upload its immutable premultiplied pixels without copying.
func (resource *ImageResource) ColorModel() color.Model { return color.RGBAModel }

// At returns the pixel color at (x, y), implementing [image.Image].
func (resource *ImageResource) At(x, y int) color.Color { return resource.RGBAAt(x, y) }
