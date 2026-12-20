package core

import (
	"image"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/font"
)

// Text paints single- or multi-line text inside bounds at logical font size,
// aligned horizontally with align and tinted with tint.
func (canvas *Canvas) Text(text string, bounds Rect, size float32, align TextAlign, tint Color) {
	if size <= 0 || bounds.Empty() || tint.A <= 0 {
		return
	}
	if canvas.fonts != nil {
		canvas.TextStyled(text, bounds, font.Spec{Size: size}, align, tint)
		return
	}
	canvas.textFallback(text, bounds, size, align, tint, false)
}

func (canvas *Canvas) textFallback(text string, bounds Rect, size float32, align TextAlign, tint Color, strikethrough bool) {
	if size <= 0 || bounds.Empty() || tint.A <= 0 {
		return
	}
	text = font.NormalizeTextBreaks(text)
	if canvas.trace != nil {
		canvas.trace.sample.TextRunes += utf8.RuneCountInString(text)
	}
	canvas.PushClip(bounds)

	paintLine := func(line string, y float32) {
		var lineWidth float32
		measured := false
		x := bounds.X
		if align != TextLeft {
			textStart := canvas.trace.Start()
			lineWidth = font.MeasureTextLine(line, size)
			measured = true
			canvas.trace.Record(PhaseTextLayout, textStart)
			x = alignLineX(bounds, lineWidth, align)
		}
		if font.HasTextShaper() {
			pixelScale := canvas.displayScale
			if !(pixelScale > 0 && pixelScale <= 8) {
				pixelScale = 1
			}
			shapeStart := canvas.trace.Start()
			shaped, maskScale, ok := font.ShapeTextRaster(line, size, pixelScale)
			canvas.trace.Record(PhaseTextLayout, shapeStart)
			if ok {
				if mask := shaped.Mask; mask != nil {
					if canvas.trace != nil {
						canvas.trace.sample.Glyphs++
					}
					gx := float32(math.Round(float64((x+shaped.OffsetX)*pixelScale))) / pixelScale
					gy := float32(math.Round(float64((y+shaped.OffsetY)*pixelScale))) / pixelScale
					canvas.mask(mask, Rect{X: gx, Y: gy, W: float32(mask.Bounds().Dx()) / maskScale, H: float32(mask.Bounds().Dy()) / maskScale}, tint)
				}
				if shaped.Advance > 0 {
					lineWidth = shaped.Advance
					measured = true
				}
			} else {
				canvas.emitAtlasLine(line, x, y, size, tint)
			}
		} else {
			canvas.emitAtlasLine(line, x, y, size, tint)
		}
		if strikethrough && line != "" {
			if !measured {
				lineWidth = font.MeasureTextLine(line, size)
			}
			if lineWidth > 0 {
				ascent := size * 0.85
				strikeY := y + ascent - ascent*0.35
				thickness := MaxFloat32(1, size/14)
				canvas.Line(Vec2{X: x, Y: strikeY}, Vec2{X: x + lineWidth, Y: strikeY}, thickness, tint)
			}
		}
	}

	firstNL := strings.IndexByte(text, '\n')
	lineHeight := size * 1.2
	if firstNL < 0 {
		y := bounds.Y + (bounds.H-lineHeight)*0.5
		if lineHeight > bounds.H {
			y = bounds.Y
		}
		paintLine(text, y)
		canvas.PopClip()
		return
	}

	lineCount := strings.Count(text[firstNL+1:], "\n") + 2
	totalH := lineHeight * float32(lineCount)
	y := bounds.Y + (bounds.H-totalH)*0.5
	if totalH > bounds.H {
		y = bounds.Y
	}
	for lineStart := 0; ; {
		lineEnd := len(text)
		lastLine := true
		if offset := strings.IndexByte(text[lineStart:], '\n'); offset >= 0 {
			lineEnd = lineStart + offset
			lastLine = false
		}
		paintLine(text[lineStart:lineEnd], y)
		if lastLine {
			break
		}
		lineStart = lineEnd + 1
		y += lineHeight
	}
	canvas.PopClip()
}

func (canvas *Canvas) emitAtlasGlyph(glyph font.GlyphInfo, x, quadY, quadSize float32, tint Color) {
	if !glyph.Visible {
		return
	}
	if canvas.trace != nil {
		canvas.trace.sample.Glyphs++
	}
	const cell = float32(font.CellSize) / font.AtlasSize
	cellX := float32(glyph.CellX*font.CellSize) / font.AtlasSize
	cellY := float32(glyph.CellY*font.CellSize) / font.AtlasSize
	canvas.quad(
		Rect{X: x, Y: quadY, W: quadSize, H: quadSize},
		Rect{X: cellX, Y: cellY, W: cell, H: cell}, tint,
	)
}

func (canvas *Canvas) emitAtlasLine(line string, x, y, size float32, tint Color) {
	if len(line) == 0 || len(canvas.clips) == 0 {
		return
	}
	clip := canvas.clips[len(canvas.clips)-1]
	if clip.Empty() {
		return
	}
	quadSize := size * float32(font.CellSize) / font.ReferenceSize
	quadY := y - size*0.12
	if quadY+quadSize <= clip.Y || quadY >= clip.Y+clip.H {
		return
	}
	var previous font.GlyphInfo
	offset := float32(0)
	const cell = float32(font.CellSize) / font.AtlasSize
	const scale = float32(font.CellSize) / font.AtlasSize
	cx0, cx1 := clip.X, clip.X+clip.W
	cmds := *canvas.commands
	glyphsEmitted := 0
	for i := 0; i < len(line); {
		var character rune
		var width int
		b := line[i]
		if b < 0x80 {
			character, width = rune(b), 1
		} else {
			character, width, _ = font.DecodeComposedTextRune(line, i)
		}
		glyph, gx, nextX := font.StepAtlasGlyph(previous, character, size, offset)
		if glyph.Visible {
			glyphsEmitted++
			px := x + gx
			if px+quadSize > cx0 && px < cx1 {
				cellX := float32(glyph.CellX) * scale
				cellY := float32(glyph.CellY) * scale
				cmds = append(cmds, DrawCommand{
					Kind: CommandQuad,
					Rect: Rect{X: px, Y: quadY, W: quadSize, H: quadSize},
					UV:   Rect{X: cellX, Y: cellY, W: cell, H: cell},
					Clip: clip, Tint: tint,
				})
			}
		}
		previous, offset = glyph, nextX
		i += width
	}
	*canvas.commands = cmds
	if canvas.trace != nil {
		canvas.trace.sample.Glyphs += glyphsEmitted
	}
}

// TextSingleLineRunes paints a single line of pre-decoded runes inside bounds
// using the built-in bitmap glyph atlas at size.
func (canvas *Canvas) TextSingleLineRunes(runes []rune, bounds Rect, size float32, tint Color) {
	canvas.TextSingleLineRunesStyled(runes, bounds, font.Spec{Size: size}, tint)
}

// TextSingleLineRunesStyled paints a single line of pre-decoded runes inside
// bounds with spec using the built-in bitmap glyph atlas.
func (canvas *Canvas) TextSingleLineRunesStyled(runes []rune, bounds Rect, spec font.Spec, tint Color) {
	size := spec.Size
	if size <= 0 || bounds.Empty() || tint.A <= 0 || len(runes) == 0 {
		return
	}
	if canvas.trace != nil {
		canvas.trace.sample.TextRunes += len(runes)
	}
	canvas.PushClip(bounds)

	lineHeight := size * 1.2
	y := bounds.Y + (bounds.H-lineHeight)*0.5
	if lineHeight > bounds.H {
		y = bounds.Y
	}
	x := bounds.X
	var previous font.GlyphInfo
	offset := float32(0)
	quadSize := size * float32(font.CellSize) / font.ReferenceSize
	quadY := y - size*0.12
	for i := 0; i < len(runes); {
		character, count := font.DecodeComposedSliceRune(runes, i)
		glyph, gx, nextX := font.StepAtlasGlyph(previous, character, size, offset)
		canvas.emitAtlasGlyph(glyph, x+gx, quadY, quadSize, tint)
		previous, offset = glyph, nextX
		i += count
	}
	if spec.Strikethrough && offset > 0 {
		ascent := size * 0.85
		strikeY := y + ascent - ascent*0.35
		thickness := MaxFloat32(1, size/14)
		canvas.Line(Vec2{X: x, Y: strikeY}, Vec2{X: x + offset, Y: strikeY}, thickness, tint)
	}
	canvas.PopClip()
}

// TruncateLines wraps text to maxWidth (when maxWidth > 0) and limits the result
// to at most maxLines lines. When ellipsis is true and text is truncated, the
// final line is ellipsized with "…" (or "..." if the font lacks "…") to fit
// within maxWidth.
func TruncateLines(text string, maxWidth float32, maxLines int, ellipsis bool, spec font.Spec, fonts *font.Context) string {
	text = font.NormalizeTextBreaks(text)
	if text == "" {
		return ""
	}
	spec = font.NormalSpec(spec)
	var measure func(string) float32
	ellipsisStr := "…"
	if fonts != nil {
		measure = func(s string) float32 { return fonts.Advance(s, spec) }
		if glyphs := fonts.LayoutShared(ellipsisStr, spec).Glyphs; len(glyphs) == 0 || glyphs[0].Face < 0 {
			ellipsisStr = "..."
		}
	} else {
		measure = func(s string) float32 { return font.MeasureTextLine(s, spec.Size) }
	}
	wrapMeasure := func(s string, _ float32) float32 { return measure(s) }

	if maxLines <= 0 {
		if maxWidth > 0 {
			return font.WrapTextWith(text, maxWidth, spec.Size, wrapMeasure)
		}
		return text
	}

	paragraphs := strings.Split(text, "\n")
	if maxWidth <= 0 {
		if len(paragraphs) <= maxLines {
			return text
		}
		kept := make([]string, maxLines)
		copy(kept, paragraphs[:maxLines])
		if ellipsis {
			kept[maxLines-1] = strings.TrimRight(kept[maxLines-1], " \t\u2009") + ellipsisStr
		}
		return strings.Join(kept, "\n")
	}

	kept := make([]string, 0, maxLines)
	trimSpacesEnd := func(r []rune, start, end int) int {
		for end > start && (r[end-1] == ' ' || r[end-1] == '\t' || r[end-1] == '\u2009') {
			end--
		}
		return end
	}
	for pIdx, para := range paragraphs {
		hasMoreParas := pIdx < len(paragraphs)-1
		if para == "" {
			if len(kept) == maxLines-1 {
				if hasMoreParas && ellipsis && measure(ellipsisStr) <= maxWidth {
					kept = append(kept, ellipsisStr)
				} else {
					kept = append(kept, "")
				}
				return strings.Join(kept, "\n")
			}
			kept = append(kept, "")
			continue
		}
		var runeStack [256]rune
		r := font.StringToRunesInto(para, runeStack[:0])
		for at := 0; at < len(r); {
			end := font.WrappedLineEndWith(r, at, len(r), maxWidth, spec.Size, wrapMeasure)
			hasMoreInPara := end < len(r)
			if len(kept) == maxLines-1 {
				if !hasMoreInPara && !hasMoreParas {
					kept = append(kept, string(r[at:end]))
					return strings.Join(kept, "\n")
				}
				if !ellipsis {
					inkEnd := end
					if hasMoreInPara {
						inkEnd = trimSpacesEnd(r, at, end)
					}
					kept = append(kept, string(r[at:inkEnd]))
					return strings.Join(kept, "\n")
				}
				if hasMoreInPara {
					kept = append(kept, font.EllipsizeTextWith(string(r[at:]), maxWidth, measure, ellipsisStr))
				} else {
					kept = append(kept, appendEllipsisFit(string(r[at:end]), ellipsisStr, maxWidth, measure))
				}
				return strings.Join(kept, "\n")
			}
			inkEnd := end
			if hasMoreInPara {
				inkEnd = trimSpacesEnd(r, at, end)
			}
			kept = append(kept, string(r[at:inkEnd]))
			at = end
		}
	}
	return strings.Join(kept, "\n")
}

func appendEllipsisFit(lineStr, ellipsisStr string, maxWidth float32, measure func(string) float32) string {
	trimmed := strings.TrimRight(lineStr, " \t\u2009")
	if maxWidth <= 0 || measure(trimmed+ellipsisStr) <= maxWidth {
		return trimmed + ellipsisStr
	}
	if measure(ellipsisStr) > maxWidth {
		return ""
	}
	var runeStack [256]rune
	r := font.StringToRunesInto(trimmed, runeStack[:0])
	var stackEnds [256]int
	ends := stackEnds[:0]
	for end := font.NextGrapheme(r, 0); end <= len(r); end = font.NextGrapheme(r, end) {
		ends = append(ends, end)
		if end == len(r) {
			break
		}
	}
	candidateAt := func(idx int) string {
		e := ends[idx]
		for e > 0 && (r[e-1] == ' ' || r[e-1] == '\t' || r[e-1] == '\u2009') {
			e--
		}
		return string(r[:e]) + ellipsisStr
	}
	lo, hi := -1, len(ends)-1
	for lo < hi {
		mid := lo + (hi-lo+1)/2
		if measure(candidateAt(mid)) <= maxWidth {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo < 0 {
		return ellipsisStr
	}
	return candidateAt(lo)
}

func (canvas *Canvas) quad(rect, uv Rect, tint Color) {
	if rect.Empty() || tint.A <= 0 || len(canvas.clips) == 0 {
		return
	}
	clip := canvas.clips[len(canvas.clips)-1]
	if !IntersectRect(rect, clip).Empty() {
		*canvas.commands = append(*canvas.commands, DrawCommand{
			Kind: CommandQuad, Rect: rect, UV: uv, Clip: clip, Tint: tint,
		})
	}
}

func (canvas *Canvas) mask(mask *image.Alpha, rect Rect, tint Color) {
	if mask == nil || mask.Bounds().Empty() || rect.Empty() || len(canvas.clips) == 0 {
		return
	}
	clip := canvas.clips[len(canvas.clips)-1]
	if IntersectRect(rect, clip).Empty() {
		return
	}
	*canvas.commands = append(*canvas.commands, DrawCommand{Kind: CommandMask, Mask: mask, Rect: rect, Clip: clip, Tint: tint})
}
