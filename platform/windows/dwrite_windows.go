//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"structs"
	"sync"
	"syscall"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/ebitengine/purego"
)

const (
	dwriteFactoryTypeShared      uint32 = 0
	dwriteFontWeightNormal       uint32 = 400
	dwriteFontStyleNormal        uint32 = 0
	dwriteFontStretchNormal      uint32 = 5
	dwriteWordWrappingNoWrap     uint32 = 1
	dwriteRenderingModeNatural   uint32 = 4
	dwriteMeasuringModeNatural   uint32 = 0
	dwriteTextureAliased1x1      uint32 = 0
	dwriteTextureClearType3x1    uint32 = 1
	dwriteMaxCacheEntries               = 512
	dwriteMaxCacheBytes                 = 4 << 20
	dwriteMaxMaskWidth                  = 65536
	dwriteMaxMaskHeight                 = 2048
	dwriteMaxMaskPixels                 = 4 << 20
)

var iidIDWriteFactory = comGUID{
	Data1: 0xB859EE5A,
	Data2: 0xD838,
	Data3: 0x4B5B,
	Data4: [8]byte{0xA2, 0xE8, 0x1A, 0xDC, 0x7D, 0x93, 0xDB, 0x48},
}

type dwriteVTableObject struct {
	vtable *[72]uintptr
}

type dwriteTextMetrics struct {
	_                                structs.HostLayout
	Left                             float32
	Top                              float32
	Width                            float32
	WidthIncludingTrailingWhitespace float32
	Height                           float32
	LayoutWidth                      float32
	LayoutHeight                     float32
	MaxBidiReorderingDepth           uint32
	LineCount                        uint32
}

type dwriteLineMetrics struct {
	_                        structs.HostLayout
	Length                   uint32
	TrailingWhitespaceLength uint32
	NewlineLength            uint32
	Height                   float32
	Baseline                 float32
	IsTrimmed                int32
}

type dwriteHitTestMetrics struct {
	_            structs.HostLayout
	TextPosition uint32
	Length       uint32
	Left         float32
	Top          float32
	Width        float32
	Height       float32
	BidiLevel    uint32
	IsText       int32
	IsTrimmed    int32
}

type dwriteMatrix struct {
	_                      structs.HostLayout
	M11, M12, M21, M22     float32
	Dx, Dy                 float32
}

type dwriteRunBitmap struct {
	bounds rect
	alpha  []byte
}

type dwriteDrawContext struct {
	shaper *dwriteShaper
	scale  float32
	runs   []dwriteRunBitmap
}

type dwriteShapeKey struct {
	text        string
	size, scale float32
}

type dwriteCacheEntry struct {
	key        dwriteShapeKey
	value      font.ShapedText
	cost       int
	prev, next *dwriteCacheEntry
}

type dwriteRendererCOM struct {
	_      structs.HostLayout
	vtable *[10]uintptr
}

type dwriteShaper struct {
	mu         sync.Mutex
	factory    *dwriteVTableObject
	formats    map[float32]*dwriteVTableObject
	cache      map[dwriteShapeKey]*dwriteCacheEntry
	head, tail *dwriteCacheEntry
	bytes      int

	rendererVTable [10]uintptr
	rendererObj    dwriteRendererCOM

	// Bound COM vtable functions for float-bearing signatures (Win64 & ARM64 ABI safe).
	createTextFormat       func(this, family, collection uintptr, weight, style, stretch uint32, size float32, locale, out uintptr) uintptr
	createTextLayout       func(this, text uintptr, length uint32, format uintptr, maxW, maxH float32, out uintptr) uintptr
	createGlyphRunAnalysis func(this, glyphRun uintptr, pixelsPerDip float32, transform uintptr, renderMode, measureMode uint32, originX, originY float32, out uintptr) uintptr
	layoutDraw             func(this, ctx, renderer uintptr, originX, originY float32) uintptr

	activeDraw *dwriteDrawContext
}

var (
	dwriteOnce   sync.Once
	dwriteErr    error
	dwriteEngine *dwriteShaper
)

var _ font.ScaledTextShaper = (*dwriteShaper)(nil)

// EnableDirectWrite loads dwrite.dll via Win32 dynamic linking (zero CGo),
// initializes an IDWriteFactory, and installs the DirectWrite text shaper as
// the process-wide [font.TextShaper].
func EnableDirectWrite() error {
	dwriteOnce.Do(func() {
		lib, err := syscall.LoadLibrary("dwrite.dll")
		if err != nil {
			dwriteErr = err
			return
		}
		proc, err := syscall.GetProcAddress(lib, "DWriteCreateFactory")
		if err != nil {
			dwriteErr = err
			return
		}
		var factory *dwriteVTableObject
		hr, _, _ := syscall.SyscallN(
			uintptr(proc),
			uintptr(dwriteFactoryTypeShared),
			uintptr(unsafe.Pointer(&iidIDWriteFactory)),
			uintptr(unsafe.Pointer(&factory)),
		)
		if int32(hr) < 0 || factory == nil || factory.vtable == nil {
			dwriteErr = fmt.Errorf("DWriteCreateFactory failed (HRESULT %#x)", uint32(hr))
			return
		}
		s := &dwriteShaper{
			factory: factory,
			formats: make(map[float32]*dwriteVTableObject),
			cache:   make(map[dwriteShapeKey]*dwriteCacheEntry),
		}
		purego.RegisterFunc(&s.createTextFormat, factory.vtable[15])
		purego.RegisterFunc(&s.createTextLayout, factory.vtable[18])
		purego.RegisterFunc(&s.createGlyphRunAnalysis, factory.vtable[23])
		s.initRendererVTable()
		dwriteEngine = s
	})
	if dwriteErr != nil {
		return fmt.Errorf("windows: DirectWrite: %w", dwriteErr)
	}
	font.SetTextShaper(dwriteEngine)
	return nil
}

func (s *dwriteShaper) initRendererVTable() {
	qi := purego.NewCallback(func(this, riid, ppv uintptr) uintptr {
		if ppv != 0 {
			*(*uintptr)(unsafe.Add(nil, ppv)) = this
		}
		return 0 // S_OK
	})
	addRefRelease := purego.NewCallback(func(this uintptr) uintptr {
		return 1
	})
	isPixelSnappingDisabled := purego.NewCallback(func(this, ctx, isDisabled uintptr) uintptr {
		if isDisabled != 0 {
			*(*int32)(unsafe.Add(nil, isDisabled)) = 0
		}
		return 0
	})
	getCurrentTransform := purego.NewCallback(func(this, ctx, transform uintptr) uintptr {
		if transform != 0 {
			*(*dwriteMatrix)(unsafe.Add(nil, transform)) = dwriteMatrix{M11: 1, M22: 1}
		}
		return 0
	})
	getPixelsPerDip := purego.NewCallback(func(this, ctx, outScale uintptr) uintptr {
		scale := float32(1)
		if s.activeDraw != nil && s.activeDraw.scale > 0 {
			scale = s.activeDraw.scale
		}
		if outScale != 0 {
			*(*float32)(unsafe.Add(nil, outScale)) = scale
		}
		return 0
	})
	drawGlyphRun := purego.NewCallback(func(this, ctx uintptr, baselineX, baselineY float32, measuringMode uint32, glyphRun, glyphRunDesc, effect uintptr) uintptr {
		if s.activeDraw != nil && glyphRun != 0 {
			s.rasterizeGlyphRun(s.activeDraw, baselineX, baselineY, measuringMode, glyphRun)
		}
		return 0
	})
	noopDraw := purego.NewCallback(func(this, ctx uintptr, originX, originY float32, a, b uintptr) uintptr {
		return 0
	})
	noopInline := purego.NewCallback(func(this, ctx uintptr, originX, originY float32, inlineObj uintptr, isSideways, isRightToLeft int32, effect uintptr) uintptr {
		return 0
	})

	s.rendererVTable = [10]uintptr{
		qi,
		addRefRelease,
		addRefRelease,
		isPixelSnappingDisabled,
		getCurrentTransform,
		getPixelsPerDip,
		drawGlyphRun,
		noopDraw,
		noopDraw,
		noopInline,
	}
	s.rendererObj = dwriteRendererCOM{vtable: &s.rendererVTable}
}

func (s *dwriteShaper) rasterizeGlyphRun(dc *dwriteDrawContext, baselineX, baselineY float32, measuringMode uint32, glyphRun uintptr) {
	var analysis *dwriteVTableObject
	hr := s.createGlyphRunAnalysis(
		uintptr(unsafe.Pointer(s.factory)),
		glyphRun,
		dc.scale,
		0, // transform = nil
		dwriteRenderingModeNatural,
		measuringMode,
		baselineX,
		baselineY,
		uintptr(unsafe.Pointer(&analysis)),
	)
	if int32(hr) < 0 || analysis == nil || analysis.vtable == nil {
		return
	}
	defer syscall.SyscallN(analysis.vtable[2], uintptr(unsafe.Pointer(analysis)))

	texType := dwriteTextureClearType3x1
	var bounds rect
	hr, _, _ = syscall.SyscallN(
		analysis.vtable[3], // GetAlphaTextureBounds
		uintptr(unsafe.Pointer(analysis)),
		uintptr(texType),
		uintptr(unsafe.Pointer(&bounds)),
	)
	if int32(hr) < 0 || bounds.Right <= bounds.Left || bounds.Bottom <= bounds.Top {
		texType = dwriteTextureAliased1x1
		bounds = rect{}
		hr, _, _ = syscall.SyscallN(
			analysis.vtable[3],
			uintptr(unsafe.Pointer(analysis)),
			uintptr(texType),
			uintptr(unsafe.Pointer(&bounds)),
		)
		if int32(hr) < 0 || bounds.Right <= bounds.Left || bounds.Bottom <= bounds.Top {
			return
		}
	}
	w := int(bounds.Right - bounds.Left)
	h := int(bounds.Bottom - bounds.Top)
	if w <= 0 || h <= 0 || w > dwriteMaxMaskWidth || h > dwriteMaxMaskHeight || int64(w)*int64(h) > dwriteMaxMaskPixels {
		return
	}

	bpp := 1
	if texType == dwriteTextureClearType3x1 {
		bpp = 3
	}
	buf := make([]byte, w*h*bpp)
	hr, _, _ = syscall.SyscallN(
		analysis.vtable[4], // CreateAlphaTexture
		uintptr(unsafe.Pointer(analysis)),
		uintptr(texType),
		uintptr(unsafe.Pointer(&bounds)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	runtime.KeepAlive(buf)
	if int32(hr) < 0 {
		return
	}
	alpha := buf
	if texType == dwriteTextureClearType3x1 {
		alpha = clearTypeRGBToAlpha(buf, w, h)
	}
	dc.runs = append(dc.runs, dwriteRunBitmap{bounds: bounds, alpha: alpha})
}

func clearTypeRGBToAlpha(rgb []byte, w, h int) []byte {
	n := w * h
	if n <= 0 || len(rgb) < n*3 {
		return nil
	}
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		off := i * 3
		out[i] = byte((int(rgb[off]) + int(rgb[off+1]) + int(rgb[off+2]) + 1) / 3)
	}
	return out
}

func mergeRunBitmaps(runs []dwriteRunBitmap) (*image.Alpha, rect, bool) {
	if len(runs) == 0 {
		return nil, rect{}, false
	}
	union := runs[0].bounds
	for _, run := range runs[1:] {
		if run.bounds.Left < union.Left {
			union.Left = run.bounds.Left
		}
		if run.bounds.Top < union.Top {
			union.Top = run.bounds.Top
		}
		if run.bounds.Right > union.Right {
			union.Right = run.bounds.Right
		}
		if run.bounds.Bottom > union.Bottom {
			union.Bottom = run.bounds.Bottom
		}
	}
	w := int(union.Right - union.Left)
	h := int(union.Bottom - union.Top)
	if w <= 0 || h <= 0 || w > dwriteMaxMaskWidth || h > dwriteMaxMaskHeight || int64(w)*int64(h) > dwriteMaxMaskPixels {
		return nil, rect{}, false
	}
	mask := image.NewAlpha(image.Rect(0, 0, w, h))
	for _, run := range runs {
		rw := int(run.bounds.Right - run.bounds.Left)
		rh := int(run.bounds.Bottom - run.bounds.Top)
		if rw <= 0 || rh <= 0 || len(run.alpha) < rw*rh {
			continue
		}
		dx := int(run.bounds.Left - union.Left)
		dy := int(run.bounds.Top - union.Top)
		for y := 0; y < rh; y++ {
			dstRow := (dy+y)*mask.Stride + dx
			srcRow := y * rw
			for x := 0; x < rw; x++ {
				sa := run.alpha[srcRow+x]
				if sa == 0 {
					continue
				}
				da := mask.Pix[dstRow+x]
				if da == 0 || sa == 255 {
					mask.Pix[dstRow+x] = sa
				} else {
					// Porter-Duff source-over alpha: sa + da*(1 - sa/255)
					blended := int(sa) + (int(da)*(255-int(sa))+127)/255
					if blended > 255 {
						blended = 255
					}
					mask.Pix[dstRow+x] = byte(blended)
				}
			}
		}
	}
	return mask, union, true
}

func (s *dwriteShaper) formatForSizeLocked(fontSize float32) *dwriteVTableObject {
	if f, ok := s.formats[fontSize]; ok && f != nil {
		return f
	}
	family, err := wide("Segoe UI")
	if err != nil {
		return nil
	}
	locale, err := wide("")
	if err != nil {
		return nil
	}
	var format *dwriteVTableObject
	hr := s.createTextFormat(
		uintptr(unsafe.Pointer(s.factory)),
		uintptr(unsafe.Pointer(&family[0])),
		0, // system font collection
		dwriteFontWeightNormal,
		dwriteFontStyleNormal,
		dwriteFontStretchNormal,
		fontSize,
		uintptr(unsafe.Pointer(&locale[0])),
		uintptr(unsafe.Pointer(&format)),
	)
	keep(family, locale)
	if int32(hr) < 0 || format == nil || format.vtable == nil {
		return nil
	}
	_, _, _ = syscall.SyscallN(format.vtable[5], uintptr(unsafe.Pointer(format)), uintptr(dwriteWordWrappingNoWrap))
	if len(s.formats) >= 64 {
		for k, old := range s.formats {
			_, _, _ = syscall.SyscallN(old.vtable[2], uintptr(unsafe.Pointer(old)))
			delete(s.formats, k)
			break
		}
	}
	s.formats[fontSize] = format
	return format
}

func (s *dwriteShaper) touchEntryLocked(e *dwriteCacheEntry) {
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

func (s *dwriteShaper) evictLocked(incomingCost int) {
	for s.tail != nil && (len(s.cache) >= dwriteMaxCacheEntries || s.bytes+incomingCost > dwriteMaxCacheBytes) {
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

func (s *dwriteShaper) Shape(text string, fontSize float32) (font.ShapedText, bool) {
	return s.ShapeAtScale(text, fontSize, 1)
}

func (s *dwriteShaper) ShapeAtScale(text string, fontSize, pixelScale float32) (font.ShapedText, bool) {
	if s == nil || s.factory == nil {
		return font.ShapedText{}, false
	}
	if fontSize <= 0 || fontSize > 512 || !(pixelScale > 0 && pixelScale <= 8) || len(text) > 64<<10 || !utf8.ValidString(text) {
		return font.ShapedText{}, false
	}
	if text == "" {
		return font.ShapedText{Carets: []float32{0}}, true
	}

	key := dwriteShapeKey{text: text, size: fontSize, scale: pixelScale}
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.cache[key]; ok {
		s.touchEntryLocked(entry)
		return entry.value, true
	}

	format := s.formatForSizeLocked(fontSize)
	if format == nil {
		return font.ShapedText{}, false
	}

	u16 := utf16.Encode([]rune(text))
	if len(u16) == 0 {
		return font.ShapedText{Carets: []float32{0}}, true
	}
	var layout *dwriteVTableObject
	hr := s.createTextLayout(
		uintptr(unsafe.Pointer(s.factory)),
		uintptr(unsafe.Pointer(&u16[0])),
		uint32(len(u16)),
		uintptr(unsafe.Pointer(format)),
		1e6,
		1e6,
		uintptr(unsafe.Pointer(&layout)),
	)
	runtime.KeepAlive(u16)
	if int32(hr) < 0 || layout == nil || layout.vtable == nil {
		return font.ShapedText{}, false
	}
	defer syscall.SyscallN(layout.vtable[2], uintptr(unsafe.Pointer(layout)))

	var metrics dwriteTextMetrics
	hr, _, _ = syscall.SyscallN(layout.vtable[60], uintptr(unsafe.Pointer(layout)), uintptr(unsafe.Pointer(&metrics)))
	if int32(hr) < 0 {
		return font.ShapedText{}, false
	}
	advance := metrics.WidthIncludingTrailingWhitespace
	if math.IsNaN(float64(advance)) || math.IsInf(float64(advance), 0) || advance < 0 {
		return font.ShapedText{}, false
	}

	var lineMetrics dwriteLineMetrics
	var actualLines uint32
	_, _, _ = syscall.SyscallN(
		layout.vtable[59], // GetLineMetrics
		uintptr(unsafe.Pointer(layout)),
		uintptr(unsafe.Pointer(&lineMetrics)),
		1,
		uintptr(unsafe.Pointer(&actualLines)),
	)

	runeCount := utf8.RuneCountInString(text)
	carets := make([]float32, 0, runeCount+1)
	u16Pos := uint32(0)
	for _, r := range text {
		var px, py float32
		var hit dwriteHitTestMetrics
		hr, _, _ = syscall.SyscallN(
			layout.vtable[65], // HitTestTextPosition
			uintptr(unsafe.Pointer(layout)),
			uintptr(u16Pos),
			0, // leading edge
			uintptr(unsafe.Pointer(&px)),
			uintptr(unsafe.Pointer(&py)),
			uintptr(unsafe.Pointer(&hit)),
		)
		if int32(hr) < 0 || math.IsNaN(float64(px)) || math.IsInf(float64(px), 0) {
			px = 0
		}
		carets = append(carets, px)
		if r > 0xffff {
			u16Pos += 2
		} else {
			u16Pos++
		}
	}
	carets = append(carets, advance)

	if s.layoutDraw == nil {
		purego.RegisterFunc(&s.layoutDraw, layout.vtable[58])
	}
	dc := &dwriteDrawContext{shaper: s, scale: pixelScale}
	s.activeDraw = dc
	_ = s.layoutDraw(
		uintptr(unsafe.Pointer(layout)),
		0,
		uintptr(unsafe.Pointer(&s.rendererObj)),
		0,
		0,
	)
	s.activeDraw = nil

	result := font.ShapedText{
		Advance: advance,
		Carets:  carets,
	}
	if mask, bounds, ok := mergeRunBitmaps(dc.runs); ok {
		baseline := lineMetrics.Baseline
		lineHeight := lineMetrics.Height
		if baseline <= 0 || lineHeight <= 0 {
			baseline = fontSize * 0.85
			lineHeight = fontSize * 1.2
		}
		targetBaseline := (fontSize*1.2-lineHeight)/2 + baseline
		result.Mask = mask
		result.OffsetX = float32(bounds.Left) / pixelScale
		result.OffsetY = float32(bounds.Top)/pixelScale + (targetBaseline - baseline)
	}

	cost := len(text) + len(result.Carets)*4
	if result.Mask != nil {
		cost += len(result.Mask.Pix)
	}
	s.evictLocked(cost)
	entry := &dwriteCacheEntry{key: key, value: result, cost: cost}
	s.cache[key] = entry
	s.touchEntryLocked(entry)
	s.bytes += cost
	return result, true
}
