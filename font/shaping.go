package font

import (
	"image"
	"sync"
	"unicode/utf8"
)

// ShapedText holds the logical advance, optional rasterized alpha mask,
// drawing offsets, and per-rune caret offsets produced by a [TextShaper].
type ShapedText struct {
	Advance float32
	Mask    *image.Alpha
	OffsetX float32
	OffsetY float32
	Carets  []float32
}

// TextShaper shapes and rasterizes a single line of text at a logical font size.
type TextShaper interface {
	Shape(text string, size float32) (ShapedText, bool)
}

// ScaledTextShaper optionally rasterizes glyph masks at a display's pixel
// scale. Advance, caret positions and offsets remain in logical coordinates.
type ScaledTextShaper interface {
	TextShaper
	ShapeAtScale(text string, size, scale float32) (ShapedText, bool)
}

var textShaping struct {
	sync.RWMutex
	engine TextShaper
}

// SetTextShaper installs or clears the process-wide [TextShaper] used by
// [ShapeText] and related helpers. It is safe for concurrent use.
func SetTextShaper(engine TextShaper) {
	textShaping.Lock()
	textShaping.engine = engine
	textShaping.Unlock()
}

// ShapeText shapes text at logical size using the active [TextShaper],
// returning false if none is installed.
func ShapeText(text string, size float32) (ShapedText, bool) {
	textShaping.RLock()
	engine := textShaping.engine
	textShaping.RUnlock()
	if engine == nil {
		return ShapedText{}, false
	}
	return engine.Shape(text, size)
}

// ShapeTextRaster shapes text at logical size and pixel scale, using
// [ScaledTextShaper] when supported and returning the actual raster scale.
func ShapeTextRaster(text string, size, scale float32) (ShapedText, float32, bool) {
	textShaping.RLock()
	engine := textShaping.engine
	textShaping.RUnlock()
	if engine == nil {
		return ShapedText{}, 1, false
	}
	if scaled, ok := engine.(ScaledTextShaper); ok && scale > 0 {
		result, success := scaled.ShapeAtScale(text, size, scale)
		return result, scale, success
	}
	result, success := engine.Shape(text, size)
	return result, 1, success
}

// HasTextShaper reports whether a process-wide [TextShaper] is currently installed.
func HasTextShaper() bool {
	textShaping.RLock()
	ok := textShaping.engine != nil
	textShaping.RUnlock()
	return ok
}

// TextCaretX returns the logical X offset of runeIndex in text using the active
// [TextShaper] or the bitmap atlas fallback.
func TextCaretX(text string, size float32, runeIndex int) float32 {
	if runeIndex <= 0 {
		return 0
	}
	if line, ok := ShapeText(text, size); ok {
		count := utf8.RuneCountInString(text)
		runeIndex = min(runeIndex, count)
		if len(line.Carets) == count+1 {
			return line.Carets[runeIndex]
		}
		return MeasureTextLine(text[:ByteOffset(text, runeIndex)], size)
	}
	return WalkAtlasCaretX(text, size, runeIndex)
}

// EnsureCaretSlice returns a slice of length n, reusing dst when its capacity
// is sufficient.
func EnsureCaretSlice(dst []float32, n int) []float32 {
	if cap(dst) < n {
		return make([]float32, n)
	}
	return dst[:n]
}

// TextCaretPositions returns per-rune logical caret X offsets for text at size.
func TextCaretPositions(text string, size float32) []float32 {
	return TextCaretPositionsInto(text, size, nil)
}

// TextCaretPositionsInto computes per-rune logical caret X offsets for text at
// size, reusing dst when possible.
func TextCaretPositionsInto(text string, size float32, dst []float32) []float32 {
	count := utf8.RuneCountInString(text)
	if shaped, ok := ShapeText(text, size); ok {
		if len(shaped.Carets) == count+1 {
			return shaped.Carets
		}
		dst = EnsureCaretSlice(dst, count+1)
		dst[0] = 0
		idx := 0
		for offset := range text {
			if idx > 0 {
				dst[idx] = MeasureTextLine(text[:offset], size)
			}
			idx++
		}
		if count > 0 {
			dst[count] = MeasureTextLine(text, size)
		}
		return dst
	}
	dst = EnsureCaretSlice(dst, count+1)
	WalkAtlasText(text, size, dst, nil)
	return dst
}

// TextCaretPositionsRunesInto computes per-rune logical caret X offsets for
// runes using the bitmap atlas, reusing dst when possible.
func TextCaretPositionsRunesInto(runes []rune, size float32, dst []float32) []float32 {
	dst = EnsureCaretSlice(dst, len(runes)+1)
	WalkAtlasRunes(runes, size, dst, nil)
	return dst
}
