package font

import (
	"fmt"
	"image"
	"strings"
	"sync"
	"sync/atomic"
)

// Spec describes the requested font family, weight, style, logical size,
// display pixel scale, and language.
type Spec struct {
	Family        string
	Weight        int
	Italic        bool
	Strikethrough bool
	Size          float32
	Scale         float32
	Language      string
}

func layoutCacheSpec(spec Spec) Spec {
	spec.Strikethrough = false
	return spec
}

// PositionedGlyph is a rasterized glyph mask positioned in logical line coordinates.
type PositionedGlyph struct {
	Mask  *image.Alpha
	X, Y  float32
	W, H  float32
	Scale float32
	Face  int
	ID    uint16
}

// TextLayout holds metrics, per-rune caret offsets, and positioned glyphs for
// one laid-out line.
type TextLayout struct {
	Advance, Ascent, Descent, LineGap float32
	Carets                            []float32
	Glyphs                            []PositionedGlyph
}

// Height returns the total line height (Ascent + Descent + LineGap).
func (line TextLayout) Height() float32 { return line.Ascent + line.Descent + line.LineGap }

type registeredFace struct {
	family string
	weight int
	italic bool
	face   *TrueTypeFace
}

type glyphKey struct {
	face     int
	id       uint16
	physical int
	italic   bool
	bold     int
}

type cachedGlyph struct {
	prev, next *cachedGlyph
	key        glyphKey
	mask       *image.Alpha
	offsetX    float32
	offsetY    float32
	bytes      int
}

type layoutKey struct {
	text string
	spec Spec
}

type faceOrderKey struct {
	family string
	weight int
	italic bool
}

type cachedLayout struct {
	prev, next *cachedLayout
	key        layoutKey
	line       TextLayout
	bytes      int
}

const defaultGlyphCacheBytes = 512 << 10
const defaultLayoutCacheBytes = 256 << 10

var (
	systemFacesOnce sync.Once
	systemFacesList []registeredFace
)

func getSharedSystemFaces() []registeredFace {
	systemFacesOnce.Do(func() {
		loaded := make(map[faceOrderKey]bool, 6)
		for _, cand := range systemFontCandidates() {
			key := faceOrderKey{family: cand.family, weight: cand.weight, italic: cand.italic}
			if loaded[key] {
				continue
			}
			data, mapped, err := readSystemFontFile(cand.path)
			if err != nil {
				continue
			}
			face, err := parseTrueType(data, !mapped)
			if err != nil {
				releaseSystemFontFile(data, mapped)
				continue
			}
			systemFacesList = append(systemFacesList, registeredFace{
				family: cand.family,
				weight: cand.weight,
				italic: cand.italic,
				face:   face,
			})
			loaded[key] = true
		}
	})
	return systemFacesList
}

// Context manages registered TrueType faces, a glyph mask LRU cache, and a
// shaped layout LRU cache. All exported methods are safe for concurrent use.
type Context struct {
	mu                     sync.Mutex
	faces                  []registeredFace
	cache                  map[glyphKey]*cachedGlyph
	glyphHead, glyphTail   *cachedGlyph
	bytes, limit           int
	layouts                map[layoutKey]*cachedLayout
	layoutHead, layoutTail *cachedLayout
	layoutBytes            int
	layoutLimit            int
	layoutHits             uint64
	layoutMisses           uint64
	generation             atomic.Uint64
	faceOrders             map[faceOrderKey][]int
}

// NewContext creates an empty [Context] with default glyph and layout cache limits.
func NewContext() *Context {
	return &Context{
		cache:       make(map[glyphKey]*cachedGlyph, 256),
		limit:       defaultGlyphCacheBytes,
		layouts:     make(map[layoutKey]*cachedLayout, 256),
		layoutLimit: defaultLayoutCacheBytes,
	}
}

// NewSystemContext creates a [Context] preloaded with shared system fallback fonts.
func NewSystemContext() *Context {
	ctx := NewContext()
	ctx.AddSystemFallbacks()
	return ctx
}

// AddSystemFallbacks appends shared OS fallback fonts to ctx and invalidates
// cached layouts.
func (ctx *Context) AddSystemFallbacks() {
	if ctx == nil {
		return
	}
	shared := getSharedSystemFaces()
	ctx.mu.Lock()
	ctx.faces = append(ctx.faces, shared...)
	ctx.clearLayouts()
	clear(ctx.faceOrders)
	ctx.generation.Add(1)
	ctx.mu.Unlock()
}

// AddFont parses TrueType font data and registers it under family, weight, and
// italic style, invalidating cached layouts.
func (ctx *Context) AddFont(family string, weight int, italic bool, data []byte) error {
	if ctx == nil {
		return fmt.Errorf("nil font context")
	}
	face, err := ParseTrueType(data)
	if err != nil {
		return err
	}
	if weight <= 0 {
		weight = 400
	}
	ctx.mu.Lock()
	ctx.faces = append(ctx.faces, registeredFace{family: strings.ToLower(strings.TrimSpace(family)), weight: weight, italic: italic, face: face})
	ctx.clearLayouts()
	clear(ctx.faceOrders)
	ctx.generation.Add(1)
	ctx.mu.Unlock()
	return nil
}

// SetCacheLimit sets the maximum glyph mask cache size in bytes, evicting
// excess entries and clearing cached layouts.
func (ctx *Context) SetCacheLimit(bytes int) {
	if ctx == nil {
		return
	}
	ctx.mu.Lock()
	ctx.limit = max(0, bytes)
	ctx.evict()
	// A cached run can otherwise keep an evicted mask alive indefinitely.
	ctx.clearLayouts()
	ctx.mu.Unlock()
}

// CacheUsage returns the current glyph mask cache byte usage and entry count.
func (ctx *Context) CacheUsage() (bytes, entries int) {
	if ctx == nil {
		return 0, 0
	}
	ctx.mu.Lock()
	defer ctx.mu.Unlock()
	return ctx.bytes, len(ctx.cache)
}

// SetLayoutCacheLimit bounds retained shaped runs independently of glyph masks.
func (ctx *Context) SetLayoutCacheLimit(bytes int) {
	if ctx == nil {
		return
	}
	ctx.mu.Lock()
	ctx.layoutLimit = max(0, bytes)
	ctx.evictLayouts()
	ctx.mu.Unlock()
}

// LayoutCacheStats returns the layout cache byte usage, entry count, hit count,
// and miss count.
func (ctx *Context) LayoutCacheStats() (bytes, entries int, hits, misses uint64) {
	if ctx == nil {
		return 0, 0, 0, 0
	}
	ctx.mu.Lock()
	defer ctx.mu.Unlock()
	return ctx.layoutBytes, len(ctx.layouts), ctx.layoutHits, ctx.layoutMisses
}

// LayoutGeneration returns a monotonically increasing counter incremented
// whenever faces are added.
func (ctx *Context) LayoutGeneration() uint64 {
	if ctx == nil {
		return 0
	}
	return ctx.generation.Load()
}

func (ctx *Context) clearLayouts() {
	for e := ctx.layoutHead; e != nil; {
		next := e.next
		e.prev, e.next = nil, nil
		e = next
	}
	clear(ctx.layouts)
	ctx.layoutHead, ctx.layoutTail = nil, nil
	ctx.layoutBytes = 0
}

func (ctx *Context) pushLayoutFront(e *cachedLayout) {
	e.prev = nil
	e.next = ctx.layoutHead
	if ctx.layoutHead != nil {
		ctx.layoutHead.prev = e
	} else {
		ctx.layoutTail = e
	}
	ctx.layoutHead = e
}

func (ctx *Context) unlinkLayout(e *cachedLayout) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		ctx.layoutHead = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		ctx.layoutTail = e.prev
	}
	e.prev, e.next = nil, nil
}

func (ctx *Context) touchLayout(e *cachedLayout) {
	if ctx.layoutHead == e {
		return
	}
	ctx.unlinkLayout(e)
	ctx.pushLayoutFront(e)
}

func (ctx *Context) evictLayouts() {
	for ctx.layoutBytes > ctx.layoutLimit && ctx.layoutTail != nil {
		e := ctx.layoutTail
		ctx.unlinkLayout(e)
		ctx.layoutBytes -= e.bytes
		delete(ctx.layouts, e.key)
	}
}

func (ctx *Context) pushGlyphFront(g *cachedGlyph) {
	g.prev = nil
	g.next = ctx.glyphHead
	if ctx.glyphHead != nil {
		ctx.glyphHead.prev = g
	} else {
		ctx.glyphTail = g
	}
	ctx.glyphHead = g
}

func (ctx *Context) unlinkGlyph(g *cachedGlyph) {
	if g.prev != nil {
		g.prev.next = g.next
	} else {
		ctx.glyphHead = g.next
	}
	if g.next != nil {
		g.next.prev = g.prev
	} else {
		ctx.glyphTail = g.prev
	}
	g.prev, g.next = nil, nil
}

func (ctx *Context) touchGlyph(g *cachedGlyph) {
	if ctx.glyphHead == g {
		return
	}
	ctx.unlinkGlyph(g)
	ctx.pushGlyphFront(g)
}

func (ctx *Context) evict() {
	for ctx.bytes > ctx.limit && ctx.glyphTail != nil {
		g := ctx.glyphTail
		ctx.unlinkGlyph(g)
		ctx.bytes -= g.bytes
		delete(ctx.cache, g.key)
	}
}
