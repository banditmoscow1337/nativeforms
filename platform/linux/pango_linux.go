//go:build linux && (amd64 || arm64)

package linux

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"structs"
	"sync"
	"unicode/utf8"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/ebitengine/purego"
)

const (
	pangoScale           = 1024.0
	cairoFormatA8        = 3
	pangoMaxCacheEntries = 512
	pangoMaxCacheBytes   = 4 << 20
	pangoMaxMaskWidth    = 65536
	pangoMaxMaskHeight   = 2048
	pangoMaxMaskPixels   = 4 << 20
)

type pangoRectangle struct {
	_      structs.HostLayout
	X      int32
	Y      int32
	Width  int32
	Height int32
}

type pangoShapeKey struct {
	text        string
	size, scale float32
}

type pangoCacheEntry struct {
	key        pangoShapeKey
	value      font.ShapedText
	cost       int
	prev, next *pangoCacheEntry
}

type pangoShaper struct {
	mu         sync.Mutex
	cache      map[pangoShapeKey]*pangoCacheEntry
	head, tail *pangoCacheEntry
	bytes      int

	cairoImageSurfaceCreateForData func(data unsafe.Pointer, format, width, height, stride int32) uintptr
	cairoFormatStrideForWidth      func(format, width int32) int32
	cairoCreate                    func(surface uintptr) uintptr
	cairoScale                     func(cr uintptr, sx, sy float64)
	cairoTranslate                 func(cr uintptr, tx, ty float64)
	cairoSetSourceRGBA             func(cr uintptr, r, g, b, a float64)
	cairoDestroy                   func(cr uintptr)
	cairoSurfaceFlush              func(surface uintptr)
	cairoSurfaceDestroy            func(surface uintptr)

	pangoCairoCreateLayout        func(cr uintptr) uintptr
	pangoCairoShowLayout          func(cr, layout uintptr)
	pangoLayoutSetText            func(layout uintptr, text string, length int32)
	pangoLayoutGetExtents         func(layout uintptr, ink, logical *pangoRectangle)
	pangoLayoutGetBaseline        func(layout uintptr) int32
	pangoLayoutIndexToPos         func(layout uintptr, index int32, pos *pangoRectangle)
	pangoFontDescNew              func() uintptr
	pangoFontDescSetFamily        func(desc uintptr, family string)
	pangoFontDescSetAbsoluteSize  func(desc uintptr, size float64)
	pangoLayoutSetFontDescription func(layout, desc uintptr)
	pangoFontDescFree             func(desc uintptr)
	gObjectUnref                  func(obj uintptr)
}

var (
	pangoOnce   sync.Once
	pangoErr    error
	pangoEngine *pangoShaper
)

var _ font.ScaledTextShaper = (*pangoShaper)(nil)

// EnablePango dynamically loads libpangocairo-1.0, libpango-1.0, libcairo, and
// libgobject-2.0 via dlopen (zero CGo) and installs the Pango/Cairo text shaper
// as the process-wide [font.TextShaper]. Linux keeps the pure-Go font shaper as
// its default; applications opt in by calling EnablePango.
func EnablePango() error {
	pangoOnce.Do(func() {
		pcLib, err := purego.Dlopen("libpangocairo-1.0.so.0", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			pangoErr = err
			return
		}
		pangoLib, err := purego.Dlopen("libpango-1.0.so.0", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			pangoErr = err
			return
		}
		cairoLib, err := purego.Dlopen("libcairo.so.2", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			pangoErr = err
			return
		}
		gobjLib, err := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			pangoErr = err
			return
		}

		s := &pangoShaper{
			cache: make(map[pangoShapeKey]*pangoCacheEntry),
		}
		for _, sym := range []struct {
			lib  uintptr
			name string
			fn   any
		}{
			{cairoLib, "cairo_image_surface_create_for_data", &s.cairoImageSurfaceCreateForData},
			{cairoLib, "cairo_format_stride_for_width", &s.cairoFormatStrideForWidth},
			{cairoLib, "cairo_create", &s.cairoCreate},
			{cairoLib, "cairo_scale", &s.cairoScale},
			{cairoLib, "cairo_translate", &s.cairoTranslate},
			{cairoLib, "cairo_set_source_rgba", &s.cairoSetSourceRGBA},
			{cairoLib, "cairo_destroy", &s.cairoDestroy},
			{cairoLib, "cairo_surface_flush", &s.cairoSurfaceFlush},
			{cairoLib, "cairo_surface_destroy", &s.cairoSurfaceDestroy},
			{pcLib, "pango_cairo_create_layout", &s.pangoCairoCreateLayout},
			{pcLib, "pango_cairo_show_layout", &s.pangoCairoShowLayout},
			{pangoLib, "pango_layout_set_text", &s.pangoLayoutSetText},
			{pangoLib, "pango_layout_get_extents", &s.pangoLayoutGetExtents},
			{pangoLib, "pango_layout_get_baseline", &s.pangoLayoutGetBaseline},
			{pangoLib, "pango_layout_index_to_pos", &s.pangoLayoutIndexToPos},
			{pangoLib, "pango_font_description_new", &s.pangoFontDescNew},
			{pangoLib, "pango_font_description_set_family", &s.pangoFontDescSetFamily},
			{pangoLib, "pango_font_description_set_absolute_size", &s.pangoFontDescSetAbsoluteSize},
			{pangoLib, "pango_layout_set_font_description", &s.pangoLayoutSetFontDescription},
			{pangoLib, "pango_font_description_free", &s.pangoFontDescFree},
			{gobjLib, "g_object_unref", &s.gObjectUnref},
		} {
			addr, e := purego.Dlsym(sym.lib, sym.name)
			if e != nil {
				pangoErr = e
				return
			}
			purego.RegisterFunc(sym.fn, addr)
		}
		pangoEngine = s
	})
	if pangoErr != nil {
		return fmt.Errorf("linux: pango: %w", pangoErr)
	}
	font.SetTextShaper(pangoEngine)
	return nil
}

func pangoToFloat(v int32) float32 {
	return float32(float64(v) / pangoScale)
}

func compactA8Surface(raw []byte, width, height, stride int) *image.Alpha {
	if width <= 0 || height <= 0 || stride < width || len(raw) < stride*height {
		return nil
	}
	mask := image.NewAlpha(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		copy(mask.Pix[y*width:(y+1)*width], raw[y*stride:y*stride+width])
	}
	return mask
}

func (s *pangoShaper) touchEntryLocked(e *pangoCacheEntry) {
	if s.head == e {
		return
	}
	if e.prev != nil {
		e.prev.next = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else if s.tail == e {
		s.tail = e.prev
	}
	e.prev = nil
	e.next = s.head
	if s.head != nil {
		s.head.prev = e
	} else {
		s.tail = e
	}
	s.head = e
}

func (s *pangoShaper) evictLocked(incomingCost int) {
	for s.tail != nil && (len(s.cache) >= pangoMaxCacheEntries || s.bytes+incomingCost > pangoMaxCacheBytes) {
		victim := s.tail
		s.tail = victim.prev
		if s.tail != nil {
			s.tail.next = nil
		} else {
			s.head = nil
		}
		victim.prev, victim.next = nil, nil
		s.bytes -= victim.cost
		delete(s.cache, victim.key)
	}
}

func (s *pangoShaper) Shape(text string, fontSize float32) (font.ShapedText, bool) {
	return s.ShapeAtScale(text, fontSize, 1)
}

func (s *pangoShaper) ShapeAtScale(text string, fontSize, pixelScale float32) (font.ShapedText, bool) {
	if s == nil || s.cairoCreate == nil {
		return font.ShapedText{}, false
	}
	if fontSize <= 0 || fontSize > 512 || !(pixelScale > 0 && pixelScale <= 8) || len(text) > 64<<10 || !utf8.ValidString(text) {
		return font.ShapedText{}, false
	}
	if text == "" {
		return font.ShapedText{Carets: []float32{0}}, true
	}

	key := pangoShapeKey{text: text, size: fontSize, scale: pixelScale}
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.cache[key]; ok {
		s.touchEntryLocked(entry)
		return entry.value, true
	}

	// Probe layout metrics on a minimal 1x1 A8 surface first.
	var probeBuf [16]byte
	probeStride := s.cairoFormatStrideForWidth(cairoFormatA8, 1)
	if probeStride <= 0 || int(probeStride) > len(probeBuf) {
		probeStride = 4
	}
	probeSurf := s.cairoImageSurfaceCreateForData(unsafe.Pointer(&probeBuf[0]), cairoFormatA8, 1, 1, probeStride)
	if probeSurf == 0 {
		return font.ShapedText{}, false
	}
	probeCR := s.cairoCreate(probeSurf)
	if probeCR == 0 {
		s.cairoSurfaceDestroy(probeSurf)
		return font.ShapedText{}, false
	}
	layout := s.pangoCairoCreateLayout(probeCR)
	if layout == 0 {
		s.cairoDestroy(probeCR)
		s.cairoSurfaceDestroy(probeSurf)
		return font.ShapedText{}, false
	}
	desc := s.pangoFontDescNew()
	if desc != 0 {
		s.pangoFontDescSetFamily(desc, "Sans")
		s.pangoFontDescSetAbsoluteSize(desc, float64(fontSize)*pangoScale)
		s.pangoLayoutSetFontDescription(layout, desc)
		s.pangoFontDescFree(desc)
	}
	s.pangoLayoutSetText(layout, text, int32(len(text)))

	var ink, logical pangoRectangle
	s.pangoLayoutGetExtents(layout, &ink, &logical)
	baseline := pangoToFloat(s.pangoLayoutGetBaseline(layout))
	advance := pangoToFloat(logical.Width)
	if math.IsNaN(float64(advance)) || math.IsInf(float64(advance), 0) || advance < 0 {
		s.gObjectUnref(layout)
		s.cairoDestroy(probeCR)
		s.cairoSurfaceDestroy(probeSurf)
		return font.ShapedText{}, false
	}

	runeCount := utf8.RuneCountInString(text)
	carets := make([]float32, 0, runeCount+1)
	for byteOff := range text {
		var pos pangoRectangle
		s.pangoLayoutIndexToPos(layout, int32(byteOff), &pos)
		carets = append(carets, pangoToFloat(pos.X))
	}
	carets = append(carets, advance)

	result := font.ShapedText{
		Advance: advance,
		Carets:  carets,
	}

	inkX := float64(ink.X) / pangoScale
	inkY := float64(ink.Y) / pangoScale
	inkW := float64(ink.Width) / pangoScale
	inkH := float64(ink.Height) / pangoScale
	if inkW > 0 && inkH > 0 {
		x0 := math.Floor(inkX) - 1
		y0 := math.Floor(inkY) - 1
		x1 := math.Ceil(inkX+inkW) + 1
		y1 := math.Ceil(inkY+inkH) + 1
		width := int(math.Ceil((x1 - x0) * float64(pixelScale)))
		height := int(math.Ceil((y1 - y0) * float64(pixelScale)))
		if width > 0 && height > 0 && width <= pangoMaxMaskWidth && height <= pangoMaxMaskHeight && int64(width)*int64(height) <= pangoMaxMaskPixels {
			stride := int(s.cairoFormatStrideForWidth(cairoFormatA8, int32(width)))
			if stride >= width {
				raw := make([]byte, stride*height)
				var pin runtime.Pinner
				pin.Pin(&raw[0])
				surf := s.cairoImageSurfaceCreateForData(unsafe.Pointer(&raw[0]), cairoFormatA8, int32(width), int32(height), int32(stride))
				if surf != 0 {
					cr := s.cairoCreate(surf)
					if cr != 0 {
						s.cairoScale(cr, float64(pixelScale), float64(pixelScale))
						s.cairoTranslate(cr, -x0, -y0)
						s.cairoSetSourceRGBA(cr, 1, 1, 1, 1)
						s.pangoCairoShowLayout(cr, layout)
						s.cairoSurfaceFlush(surf)
						s.cairoDestroy(cr)
					}
					s.cairoSurfaceDestroy(surf)
				}
				pin.Unpin()
				runtime.KeepAlive(raw)
				logicalH := pangoToFloat(logical.Height)
				if baseline <= 0 || logicalH <= 0 {
					baseline = fontSize * 0.85
					logicalH = fontSize * 1.2
				}
				targetBaseline := (fontSize*1.2-logicalH)/2 + baseline
				result.Mask = compactA8Surface(raw, width, height, stride)
				result.OffsetX = float32(x0)
				result.OffsetY = float32(y0) + (targetBaseline - baseline)
			}
		}
	}

	s.gObjectUnref(layout)
	s.cairoDestroy(probeCR)
	s.cairoSurfaceDestroy(probeSurf)

	cost := len(text) + len(result.Carets)*4
	if result.Mask != nil {
		cost += len(result.Mask.Pix)
	}
	s.evictLocked(cost)
	entry := &pangoCacheEntry{key: key, value: result, cost: cost}
	s.cache[key] = entry
	s.touchEntryLocked(entry)
	s.bytes += cost
	return result, true
}
