package widgets

import (
	"sort"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

func (f *TextField) textGeometry() (core.Rect, []rune, []textLine, float32) {
	f.syncExternal()
	inner := f.Bounds().Inset(core.Symmetric(10, 4))
	spec := f.fontSpec()
	lineHeight := f.lineHeight(spec)
	if !f.Multiline {
		inner.Y = f.Bounds().Y + (f.Bounds().H-lineHeight)*0.5
		inner.H = lineHeight
	}
	width := float32(0)
	if f.Multiline {
		width = inner.W
	}
	cache := f.layoutFor(width, spec)
	return inner, cache.runes, cache.lines, lineHeight
}

func (f *TextField) lineStringAt(i int, r []rune, line textLine) string {
	if line.start >= line.end {
		return ""
	}
	if !f.Multiline && f.singleLineText != "" && f.editor.Preedit == "" && line.start == 0 && line.end == len(r) {
		return f.singleLineText
	}
	if f.layoutCache != nil {
		return f.layoutCache.lineText(i, r, line)
	}
	return string(r[line.start:line.end])
}

func (f *TextField) pointAtRune(inner core.Rect, r []rune, lines []textLine, lineHeight float32, pos int) core.Vec2 {
	if len(lines) > 0 {
		i := sort.Search(len(lines), func(i int) bool { return lines[i].end >= pos })
		i = min(i, len(lines)-1)
		line := lines[i]
		end := min(max(pos, line.start), line.end)
		spec := f.fontSpec()
		var cx float32
		if f.FontContext() == nil && !font.HasTextShaper() {
			cx = font.WalkAtlasRunesCaretX(r[line.start:line.end], spec.Size, end-line.start)
		} else {
			cx = f.CaretX(f.lineStringAt(i, r, line), spec, end-line.start)
		}
		return core.Vec2{X: inner.X + cx - f.scrollX,
			Y: inner.Y + float32(i)*lineHeight - f.scrollY}
	}
	return core.Vec2{X: inner.X, Y: inner.Y}
}

func (f *TextField) caretPoint(inner core.Rect, r []rune, lines []textLine, lineHeight float32) core.Vec2 {
	caret := f.editor.Caret
	if f.editor.Preedit != "" {
		a, _ := f.editor.selection()
		caret = a + max(0, f.editor.PreeditCaret)
	}
	return f.pointAtRune(inner, r, lines, lineHeight, caret)
}

func (f *TextField) selectionHandlePoints() (startTop, startBottom, endTop, endBottom core.Vec2, ok bool) {
	if !f.touchSelection || !f.Focused() || f.editor == nil {
		return core.Vec2{}, core.Vec2{}, core.Vec2{}, core.Vec2{}, false
	}
	a, b := f.editor.selection()
	if a >= b {
		return core.Vec2{}, core.Vec2{}, core.Vec2{}, core.Vec2{}, false
	}
	inner, r, lines, h := f.compositionGeometry()
	startTop = f.pointAtRune(inner, r, lines, h, a)
	endTop = f.pointAtRune(inner, r, lines, h, b)
	startBottom = core.Vec2{X: startTop.X, Y: startTop.Y + h}
	endBottom = core.Vec2{X: endTop.X, Y: endTop.Y + h}
	return startTop, startBottom, endTop, endBottom, true
}

// CaretRect returns the current caret rectangle in window coordinates; implements [core.TextInputClient].
func (f *TextField) CaretRect() core.Rect {
	inner, r, lines, h := f.compositionGeometry()
	p := f.caretPoint(inner, r, lines, h)
	return core.Rect{X: p.X, Y: p.Y, W: 2, H: h}
}

// Baseline returns the distance from the top edge to the first text baseline.
func (f *TextField) Baseline() float32 {
	if fonts := f.FontContext(); fonts != nil {
		return fonts.LayoutShared("", f.EffectiveFontSpec(f.fontSpec())).Ascent + 4
	}
	return f.fontSpec().Size*0.85 + 4
}

func (f *TextField) revealCaret(inner core.Rect, p core.Vec2, lineHeight float32) {
	if p.X < inner.X+2 {
		f.scrollX = core.MaxFloat32(0, f.scrollX-(inner.X+2-p.X))
	}
	if p.X > inner.X+inner.W-2 {
		f.scrollX += p.X - (inner.X + inner.W - 2)
	}
	if f.Multiline {
		if p.Y < inner.Y {
			f.scrollY = core.MaxFloat32(0, f.scrollY-(inner.Y-p.Y))
		}
		if p.Y+lineHeight > inner.Y+inner.H {
			f.scrollY += p.Y + lineHeight - inner.Y - inner.H
		}
	}
}

// Paint draws the field surface, placeholder, highlights, selection, composition underline, text, and caret; implements [core.Component].
func (f *TextField) Paint(c *core.Canvas) {
	inner, r, lines, lineHeight := f.compositionGeometry()
	if !f.Frameless() {
		background, border := c.Theme().Control, c.Theme().Border
		if f.Focused() {
			background, border = c.Theme().ControlHover, c.Theme().Accent
		}
		radius := f.EffectiveCornerRadius(c.Theme())
		c.RoundedRect(f.Bounds(), radius, background)
		c.RoundedBorder(f.Bounds(), radius, 1, border)
	}
	c.PushClip(f.Bounds().Inset(core.Symmetric(10, 4)))
	point := f.caretPoint(inner, r, lines, lineHeight)
	if f.Focused() {
		f.revealCaret(inner, point, lineHeight)
		point = f.caretPoint(inner, r, lines, lineHeight)
	}
	if len(r) == 0 && f.Placeholder != "" {
		c.TextStyled(f.Placeholder, inner, f.fontSpec(), core.TextLeft, c.Theme().MutedText)
	}
	a, b := f.editor.selection()
	composing := f.editor.Preedit != ""
	preeditStart := a
	preeditEnd := a + utf8.RuneCountInString(f.editor.Preedit)
	if composing {
		a = preeditStart + max(0, min(f.editor.PreeditCaret, f.editor.PreeditAnchor))
		b = preeditStart + max(0, max(f.editor.PreeditCaret, f.editor.PreeditAnchor))
	}
	spec := f.fontSpec()
	atlasOnly := c.Fonts() == nil && !font.HasTextShaper()
	first := max(0, int(f.scrollY/lineHeight)-1)
	last := min(len(lines), int((f.scrollY+inner.H)/lineHeight)+2)
	for i := first; i < last; i++ {
		line := lines[i]
		y := inner.Y + float32(i)*lineHeight - f.scrollY
		if y+lineHeight < inner.Y || y > inner.Y+inner.H {
			continue
		}
		x := inner.X - f.scrollX
		from, to := max(a, line.start), min(b, line.end)
		hasLineHighlights := false
		hasTextColorHighlight := false
		if len(f.highlights) > 0 && line.start < line.end {
			for _, h := range f.highlights {
				if h.Start < line.end && h.End > line.start {
					hasLineHighlights = true
					if h.TextColor.A > 0 {
						hasTextColorHighlight = true
					}
				}
			}
		}
		if atlasOnly {
			lineRunes := r[line.start:line.end]
			if hasLineHighlights {
				for _, h := range f.highlights {
					if h.Background.A == 0 {
						continue
					}
					hFrom, hTo := max(h.Start, line.start), min(h.End, line.end)
					if hFrom >= hTo {
						continue
					}
					left := x + font.WalkAtlasRunesCaretX(lineRunes, spec.Size, hFrom-line.start)
					right := x + font.WalkAtlasRunesCaretX(lineRunes, spec.Size, hTo-line.start)
					radius := h.Radius
					if radius <= 0 {
						radius = 4
					}
					c.RoundedRect(core.Rect{X: min(left, right), Y: y, W: absFloat32(right - left), H: lineHeight}, radius, h.Background)
				}
			}
			if from < to {
				left := x + font.WalkAtlasRunesCaretX(lineRunes, spec.Size, from-line.start)
				right := x + font.WalkAtlasRunesCaretX(lineRunes, spec.Size, to-line.start)
				c.Rect(core.Rect{X: min(left, right), Y: y, W: absFloat32(right - left), H: lineHeight}, c.Theme().Accent.WithAlpha(0.5))
			}
			if line.start < line.end {
				if !hasTextColorHighlight {
					c.TextSingleLineRunesStyled(lineRunes, core.Rect{X: x, Y: y, W: core.MaxFloat32(inner.W+f.scrollX, line.width+2), H: lineHeight},
						spec, c.Theme().Text)
				} else {
					f.paintHighlightedLineAtlas(c, lineRunes, line, x, y, lineHeight, inner.W+f.scrollX, spec, c.Theme().Text)
				}
			}
		} else {
			text := f.lineStringAt(i, r, line)
			var positions []float32
			if from < to || hasLineHighlights {
				positions = f.CaretPositionsInto(text, spec, f.caretScratch[:0])
				f.caretScratch = positions
			}
			if hasLineHighlights {
				for _, h := range f.highlights {
					if h.Background.A == 0 {
						continue
					}
					hFrom, hTo := max(h.Start, line.start), min(h.End, line.end)
					if hFrom >= hTo {
						continue
					}
					left := x + positions[hFrom-line.start]
					right := x + positions[hTo-line.start]
					radius := h.Radius
					if radius <= 0 {
						radius = 4
					}
					c.RoundedRect(core.Rect{X: min(left, right), Y: y, W: absFloat32(right - left), H: lineHeight}, radius, h.Background)
				}
			}
			if from < to {
				left := x + positions[from-line.start]
				right := x + positions[to-line.start]
				c.Rect(core.Rect{X: min(left, right), Y: y, W: absFloat32(right - left), H: lineHeight}, c.Theme().Accent.WithAlpha(0.5))
			}
			if line.start < line.end {
				if !hasTextColorHighlight {
					c.TextStyled(text, core.Rect{X: x, Y: y, W: core.MaxFloat32(inner.W+f.scrollX, line.width+2), H: lineHeight},
						spec, core.TextLeft, c.Theme().Text)
				} else {
					f.paintHighlightedLineStyled(c, r[line.start:line.end], line, positions, x, y, lineHeight, inner.W+f.scrollX, spec, c.Theme().Text)
				}
			}
		}
	}
	if f.Focused() && composing {
		for row := first; row < last; row++ {
			line := lines[row]
			from, to := max(preeditStart, line.start), min(preeditEnd, line.end)
			if from >= to {
				continue
			}
			text := string(r[line.start:line.end])
			positions := f.CaretPositions(text, f.fontSpec())
			left := inner.X - f.scrollX + positions[from-line.start]
			right := inner.X - f.scrollX + positions[to-line.start]
			y := inner.Y + float32(row)*lineHeight - f.scrollY + lineHeight - 2
			c.Line(core.Vec2{X: left, Y: y}, core.Vec2{X: right, Y: y}, 1, c.Theme().Accent)
		}
	}
	if f.Focused() && f.caretVisible && (!composing || f.editor.PreeditCaret >= 0) {
		caretCol := core.RGBA(248, 250, 255, 255)
		if c.Theme().IsLight() {
			caretCol = core.RGBA(12, 16, 26, 255)
		}
		c.Rect(core.Rect{X: point.X, Y: point.Y + 1, W: 2.2, H: core.MaxFloat32(2, lineHeight-2)}, caretCol)
	}
	c.PopClip()
	if startTop, startBottom, endTop, endBottom, ok := f.selectionHandlePoints(); ok {
		paintSelectionHandles(c, startTop, startBottom, endTop, endBottom)
	}
}

func (f *TextField) compositionGeometry() (core.Rect, []rune, []textLine, float32) {
	inner, r, lines, h := f.textGeometry()
	if f.editor.Preedit == "" {
		return inner, r, lines, h
	}
	a, b := f.editor.selection()
	a = min(max(a, 0), len(r))
	b = min(max(b, a), len(r))
	if f.compositionCache != nil && f.compositionBase == f.layoutCache &&
		f.compositionText == f.editor.Preedit && f.compositionStart == a && f.compositionEnd == b {
		return inner, f.compositionCache.runes, f.compositionCache.lines, h
	}
	preedit := []rune(f.editor.Preedit)
	if f.Password {
		maskPasswordRunes(preedit, f.FontContext() != nil)
	}
	copyOfBase := *f.layoutCache
	copyOfBase.runes = append([]rune(nil), r...)
	copyOfBase.lines = append([]textLine(nil), lines...)
	copyOfBase.replaceRange(f, a, b, preedit)
	f.compositionCache = &copyOfBase
	f.compositionBase = f.layoutCache
	f.compositionText = f.editor.Preedit
	f.compositionStart, f.compositionEnd = a, b
	return inner, copyOfBase.runes, copyOfBase.lines, h
}

func (f *TextField) lineTextColorAt(runeIdx int, base core.Color) core.Color {
	col := base
	for _, h := range f.highlights {
		if h.TextColor.A > 0 && runeIdx >= h.Start && runeIdx < h.End {
			col = h.TextColor
		}
	}
	return col
}

func (f *TextField) paintHighlightedLineAtlas(c *core.Canvas, lineRunes []rune, line textLine, x, y, lineHeight, minW float32, spec font.Spec, baseColor core.Color) {
	n := len(lineRunes)
	for segStart := 0; segStart < n; {
		col := f.lineTextColorAt(line.start+segStart, baseColor)
		segEnd := segStart + 1
		for segEnd < n && f.lineTextColorAt(line.start+segEnd, baseColor) == col {
			segEnd++
		}
		left := x + font.WalkAtlasRunesCaretX(lineRunes, spec.Size, segStart)
		right := x + font.WalkAtlasRunesCaretX(lineRunes, spec.Size, segEnd)
		w := core.MaxFloat32(minW-(left-x), absFloat32(right-left)+2)
		c.TextSingleLineRunesStyled(lineRunes[segStart:segEnd], core.Rect{X: left, Y: y, W: w, H: lineHeight}, spec, col)
		segStart = segEnd
	}
}

func (f *TextField) paintHighlightedLineStyled(c *core.Canvas, lineRunes []rune, line textLine, positions []float32, x, y, lineHeight, minW float32, spec font.Spec, baseColor core.Color) {
	n := len(lineRunes)
	for segStart := 0; segStart < n; {
		col := f.lineTextColorAt(line.start+segStart, baseColor)
		segEnd := segStart + 1
		for segEnd < n && f.lineTextColorAt(line.start+segEnd, baseColor) == col {
			segEnd++
		}
		left := x + positions[segStart]
		right := x + positions[segEnd]
		w := core.MaxFloat32(minW-(left-x), absFloat32(right-left)+2)
		c.TextStyled(string(lineRunes[segStart:segEnd]), core.Rect{X: left, Y: y, W: w, H: lineHeight}, spec, core.TextLeft, col)
		segStart = segEnd
	}
}
