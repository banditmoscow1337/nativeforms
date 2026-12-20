//go:build darwin && (amd64 || arm64)

package darwin

import (
	"fmt"
	"image"
	"math"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/ebitengine/purego"
)

var coreTextOnce sync.Once
var coreTextError error
var systemShaper *coreTextShaper

type shapeKey struct {
	text        string
	size, scale float32
}
type shapeCacheEntry struct {
	key        shapeKey
	value      font.ShapedText
	cost       int
	prev, next *shapeCacheEntry
}
type coreTextShaper struct {
	sync.Mutex
	cache          map[shapeKey]*shapeCacheEntry
	head, tail     *shapeCacheEntry
	fonts          map[float32]uintptr
	bytes          int
	fontKey        uintptr
	font           func(uint32, float64, uintptr) uintptr
	line           func(uintptr) uintptr
	bounds         func(uintptr, *float64, *float64, *float64) float64
	ink            func(uintptr, uintptr) rect
	offset         func(uintptr, int64, *float64) float64
	draw           func(uintptr, uintptr)
	release        func(uintptr)
	bitmap         func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uint32) uintptr
	translate      func(uintptr, float64, float64)
	scale          func(uintptr, float64, float64)
	textPosition   func(uintptr, float64, float64)
	fill           func(uintptr, float64, float64, float64, float64)
	antialias      func(uintptr, bool)
	smoothFonts    func(uintptr, bool)
	subpixelPos    func(uintptr, bool)
	quantizeSubpix func(uintptr, bool)
	contextRelease func(uintptr)
}

// EnableCoreText loads CoreText and CoreGraphics via purego and installs the
// macOS CoreText text shaper as the process-wide [font.TextShaper].
func EnableCoreText() error {
	if err := loadAppKit(); err != nil {
		return err
	}
	coreTextOnce.Do(func() {
		ct, err := purego.Dlopen("/System/Library/Frameworks/CoreText.framework/CoreText", purego.RTLD_LOCAL|purego.RTLD_LAZY)
		if err != nil {
			coreTextError = err
			return
		}
		cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LOCAL|purego.RTLD_LAZY)
		if err != nil {
			coreTextError = err
			return
		}
		s := &coreTextShaper{cache: make(map[shapeKey]*shapeCacheEntry), fonts: make(map[float32]uintptr)}
		for _, entry := range []struct {
			lib  uintptr
			name string
			fn   any
		}{
			{ct, "CTFontCreateUIFontForLanguage", &s.font}, {ct, "CTLineCreateWithAttributedString", &s.line},
			{ct, "CTLineGetTypographicBounds", &s.bounds}, {ct, "CTLineGetImageBounds", &s.ink}, {ct, "CTLineGetOffsetForStringIndex", &s.offset},
			{ct, "CTLineDraw", &s.draw}, {ct, "CFRelease", &s.release},
			{cg, "CGBitmapContextCreate", &s.bitmap}, {cg, "CGContextTranslateCTM", &s.translate}, {cg, "CGContextScaleCTM", &s.scale}, {cg, "CGContextSetTextPosition", &s.textPosition},
			{cg, "CGContextSetRGBFillColor", &s.fill}, {cg, "CGContextRelease", &s.contextRelease},
		} {
			address, e := purego.Dlsym(entry.lib, entry.name)
			if e != nil {
				coreTextError = e
				return
			}
			purego.RegisterFunc(entry.fn, address)
		}
		for _, opt := range []struct {
			name string
			fn   any
		}{
			{"CGContextSetShouldAntialias", &s.antialias},
			{"CGContextSetShouldSmoothFonts", &s.smoothFonts},
			{"CGContextSetAllowsFontSubpixelPositioning", &s.subpixelPos},
			{"CGContextSetShouldSubpixelPositionFonts", &s.quantizeSubpix},
		} {
			if addr, e := purego.Dlsym(cg, opt.name); e == nil && addr != 0 {
				purego.RegisterFunc(opt.fn, addr)
			}
		}
		key, err := purego.Dlsym(ct, "kCTFontAttributeName")
		if err != nil {
			coreTextError = err
			return
		}
		s.fontKey = *(*uintptr)(unsafe.Add(nil, key))
		systemShaper = s
	})
	if coreTextError != nil {
		return fmt.Errorf("darwin: Core Text: %w", coreTextError)
	}
	font.SetTextShaper(systemShaper)
	return nil
}
func (s *coreTextShaper) touchEntryLocked(e *shapeCacheEntry) {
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

func (s *coreTextShaper) evictLocked(incomingCost int) {
	const maxEntries = 512
	const maxBytes = 4 << 20
	for s.tail != nil && (len(s.cache) >= maxEntries || s.bytes+incomingCost > maxBytes) {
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

func (s *coreTextShaper) fontForSizeLocked(fontSize float32) uintptr {
	if f, ok := s.fonts[fontSize]; ok && f != 0 {
		return f
	}
	f := s.font(2, float64(fontSize), 0)
	if f != 0 {
		if len(s.fonts) >= 64 {
			for k, old := range s.fonts {
				s.release(old)
				delete(s.fonts, k)
				break
			}
		}
		s.fonts[fontSize] = f
	}
	return f
}

func (s *coreTextShaper) Shape(text string, fontSize float32) (font.ShapedText, bool) {
	return s.ShapeAtScale(text, fontSize, 1)
}

func (s *coreTextShaper) ShapeAtScale(text string, fontSize, pixelScale float32) (font.ShapedText, bool) {
	if fontSize <= 0 || fontSize > 512 || !(pixelScale > 0 && pixelScale <= 8) || len(text) > 64<<10 || !utf8.ValidString(text) {
		return font.ShapedText{}, false
	}
	if text == "" {
		return font.ShapedText{Carets: []float32{0}}, true
	}
	s.Lock()
	defer s.Unlock()
	key := shapeKey{text, fontSize, pixelScale}
	if entry, ok := s.cache[key]; ok {
		s.touchEntryLocked(entry)
		return entry.value, true
	}
	// Cocoa autorelease pools belong to the OS thread that created them.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := class("NSAutoreleasePool").Send(selector("new"))
	defer pool.Send(selector("drain"))
	ctFont := s.fontForSizeLocked(fontSize)
	if ctFont == 0 {
		return font.ShapedText{}, false
	}
	attributes := class("NSDictionary").Send(selector("dictionaryWithObject:forKey:"), ctFont, s.fontKey)
	value := class("NSAttributedString").Send(selector("alloc")).Send(selector("initWithString:attributes:"), nsString(strings.ReplaceAll(text, "\x00", "\ufffd")), attributes)
	if value == 0 {
		return font.ShapedText{}, false
	}
	defer value.Send(selector("release"))
	line := s.line(uintptr(value))
	if line == 0 {
		return font.ShapedText{}, false
	}
	defer s.release(line)
	var ascent, descent, leading float64
	advance := s.bounds(line, &ascent, &descent, &leading)
	if math.IsNaN(advance) || math.IsInf(advance, 0) || advance < 0 {
		return font.ShapedText{}, false
	}
	result := font.ShapedText{Advance: float32(advance), Carets: make([]float32, 0, utf8.RuneCountInString(text)+1)}
	index := int64(0)
	for _, r := range text {
		result.Carets = append(result.Carets, float32(s.offset(line, index, nil)))
		index++
		if r > 0xffff {
			index++
		}
	}
	result.Carets = append(result.Carets, float32(s.offset(line, index, nil)))
	ink := s.ink(line, 0)
	if ink.Size.W > 0 && ink.Size.H > 0 {
		x0, y0 := math.Floor(ink.Origin.X)-1, math.Floor(ink.Origin.Y)-1
		x1, y1 := math.Ceil(ink.Origin.X+ink.Size.W)+1, math.Ceil(ink.Origin.Y+ink.Size.H)+1
		width, height := int(math.Ceil((x1-x0)*float64(pixelScale))), int(math.Ceil((y1-y0)*float64(pixelScale)))
		if width <= 0 || height <= 0 || width > 65536 || height > 2048 || int64(width)*int64(height) > 4<<20 {
			return font.ShapedText{}, false
		}
		mask := image.NewAlpha(image.Rect(0, 0, width, height))
		var pin runtime.Pinner
		pin.Pin(&mask.Pix[0])
		defer pin.Unpin()
		context := s.bitmap(unsafe.Pointer(&mask.Pix[0]), uintptr(width), uintptr(height), 8, uintptr(width), 0, 7)
		if context == 0 {
			return font.ShapedText{}, false
		}
		if s.antialias != nil {
			s.antialias(context, true)
		}
		if s.smoothFonts != nil {
			s.smoothFonts(context, true)
		}
		if s.subpixelPos != nil {
			s.subpixelPos(context, true)
		}
		if s.quantizeSubpix != nil {
			s.quantizeSubpix(context, true)
		}
		s.scale(context, float64(pixelScale), float64(pixelScale))
		s.translate(context, -x0, -y0)
		s.textPosition(context, 0, 0)
		s.fill(context, 1, 1, 1, 1)
		s.draw(line, context)
		s.contextRelease(context)
		runtime.KeepAlive(mask.Pix)
		baseline := (float64(fontSize)*1.2-ascent-descent)/2 + ascent
		result.Mask = mask
		result.OffsetX, result.OffsetY = float32(x0), float32(baseline-y1)
	}
	cost := len(text) + len(result.Carets)*4
	if result.Mask != nil {
		cost += len(result.Mask.Pix)
	}
	s.evictLocked(cost)
	entry := &shapeCacheEntry{key: key, value: result, cost: cost}
	s.cache[key] = entry
	s.touchEntryLocked(entry)
	s.bytes += cost
	return result, true
}

func coreTextMask(pixels []byte, width, height int) *image.Alpha {
	mask := image.NewAlpha(image.Rect(0, 0, width, height))
	// CGBitmapContextCreate writes rows in the same top-to-bottom order that
	// image.Alpha and the software renderer use. Reversing them flips glyphs.
	copy(mask.Pix, pixels)
	return mask
}
