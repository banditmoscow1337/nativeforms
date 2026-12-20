package widgets

import (
	"strconv"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

func (e *CodeEditor) lineNumberString(num int) string {
	if num < 100 {
		return strconv.Itoa(num)
	}
	for len(e.lineNumberCache) <= num {
		if cap(e.lineNumberCache) <= num {
			grown := make([]string, len(e.lineNumberCache), max(num+64, cap(e.lineNumberCache)*2))
			copy(grown, e.lineNumberCache)
			e.lineNumberCache = grown
		}
		e.lineNumberCache = e.lineNumberCache[:num+1]
	}
	if s := e.lineNumberCache[num]; s != "" {
		return s
	}
	s := strconv.Itoa(num)
	e.lineNumberCache[num] = s
	return s
}

func diagnosticColor(severity int, theme core.Theme) core.Color {
	if severity == 2 {
		if theme.IsLight() {
			return core.RGBA(195, 118, 0, 255)
		}
		return core.RGBA(238, 178, 42, 255)
	}
	return theme.Danger
}

func diagnosticSpanByteOffsets(lineText string, col, endCol int) (int, int) {
	if len(lineText) == 0 {
		return 0, 0
	}
	// Convert UTF-16 column to byte offset in lineText
	toByte := func(targetCol int) int {
		if targetCol <= 0 {
			return 0
		}
		u16 := 0
		for idx, r := range lineText {
			if u16 >= targetCol {
				return idx
			}
			u16 += utf16.RuneLen(r)
		}
		return len(lineText)
	}

	firstNonWS := 0
	for firstNonWS < len(lineText) && (lineText[firstNonWS] == ' ' || lineText[firstNonWS] == '\t') {
		firstNonWS++
	}
	if firstNonWS >= len(lineText) {
		return 0, len(lineText)
	}

	bStart := toByte(col)
	if bStart < firstNonWS || bStart >= len(lineText) {
		bStart = firstNonWS
	}
	bEnd := toByte(endCol)
	if bEnd <= bStart {
		// Advance to the end of the identifier/token starting at bStart
		cur := bStart
		r, sz := utf8.DecodeRuneInString(lineText[cur:])
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			cur += sz
			for cur < len(lineText) {
				nr, nsz := utf8.DecodeRuneInString(lineText[cur:])
				if !unicode.IsLetter(nr) && !unicode.IsDigit(nr) && nr != '_' {
					break
				}
				cur += nsz
			}
			bEnd = cur
		} else {
			bEnd = len(lineText)
		}
	}
	if bEnd <= bStart {
		bEnd = min(len(lineText), bStart+1)
	}
	return bStart, bEnd
}

func drawSquigglyUnderline(c *core.Canvas, x1, x2, y float32, color core.Color) {
	w := core.MaxFloat32(12, x2-x1)
	step := float32(4)
	curX := x1
	up := true
	for curX < x1+w {
		nextX := core.MinFloat32(x1+w, curX+step)
		yFrom := y
		yTo := y - 2.2
		if !up {
			yFrom = y - 2.2
			yTo = y
		}
		c.Line(core.Vec2{X: curX, Y: yFrom}, core.Vec2{X: nextX, Y: yTo}, 1.6, color)
		curX = nextX
		up = !up
	}
}

// Paint draws visible syntax-highlighted lines, diagnostics, gutter markers, caret, selection, and scrollbars; implements [core.Component].
func (e *CodeEditor) Paint(c *core.Canvas) {
	e.syncDocument()
	if e.Bounds().Empty() {
		return
	}
	c.Rect(e.Bounds(), c.Theme().Panel)
	c.PushClip(e.Bounds())
	defer c.PopClip()
	gutter := e.gutterWidth()
	c.Rect(core.Rect{X: e.Bounds().X, Y: e.Bounds().Y, W: gutter, H: e.Bounds().H}, c.Theme().PanelAlt)
	view := e.contentRect()
	first, last := e.VisibleLines()
	h := e.rowHeight()
	caretLine, _, _ := e.lineAtCaret()

	// Measure max width across currently visible lines and clamp scrollX so it never
	// scrolls past the visible lines into empty space.
	maxW := float32(0)
	for line := first; line < last; line++ {
		start, end, _ := e.Document.LineRange(line)
		if end <= start {
			continue
		}
		text := e.sliceLine(line, start, end, true)
		layout, _ := e.cachedLayoutAndStyles(text, line, start, end)
		if len(layout.carets) > 0 {
			if lw := layout.carets[len(layout.carets)-1]; lw > maxW {
				maxW = lw
			}
		}
	}
	e.visibleMaxLineW = maxW
	maxX := float32(0)
	if maxW > view.W-8 {
		maxX = core.MaxFloat32(0, maxW+16-view.W)
	}
	if e.scrollX > maxX {
		e.scrollX = maxX
		e.scrollTargetX = maxX
		e.caretRectValid = false
	}

	c.PushClip(view)
	for line := first; line < last; line++ {
		start, end, _ := e.Document.LineRange(line)
		text := e.sliceLine(line, start, end, true)
		layout, styles := e.cachedLayoutAndStyles(text, line, start, end)
		y := view.Y + float32(line)*h - e.scrollY

		// 1. Highlight active caret line so the editing line is immediately clear
		if line == caretLine && e.Caret == e.Anchor {
			lineBg := core.RGBA(255, 255, 255, 14)
			lineBorder := core.RGBA(255, 255, 255, 24)
			if c.Theme().IsLight() {
				lineBg = core.RGBA(0, 0, 0, 11)
				lineBorder = core.RGBA(0, 0, 0, 20)
			}
			c.Rect(core.Rect{X: view.X, Y: y, W: view.W, H: h}, lineBg)
			c.Line(core.Vec2{X: view.X, Y: y}, core.Vec2{X: view.X + view.W, Y: y}, 1, lineBorder)
			c.Line(core.Vec2{X: view.X, Y: y + h}, core.Vec2{X: view.X + view.W, Y: y + h}, 1, lineBorder)
		}

		// 2. Highlight active debugger stopped line (debugLine)
		if e.debugLine >= 0 && line == e.debugLine {
			dbgBg := core.RGBA(238, 188, 38, 48)
			if c.Theme().IsLight() {
				dbgBg = core.RGBA(245, 200, 50, 68)
			}
			c.Rect(core.Rect{X: view.X, Y: y, W: view.W, H: h}, dbgBg)
			c.Rect(core.Rect{X: view.X, Y: y, W: 3, H: h}, core.RGBA(245, 190, 30, 255))
		}

		// 3. Per-line error / warning background tint
		diag, hasDiag := e.diagByLine[line]
		if hasDiag {
			dCol := diagnosticColor(diag.Severity, *c.Theme())
			tintAlpha := uint8(34)
			if diag.Severity == 2 {
				tintAlpha = 26
			}
			c.Rect(core.Rect{X: view.X, Y: y, W: view.W, H: h}, core.Color{R: dCol.R, G: dCol.G, B: dCol.B, A: float32(tintAlpha) / 255.0})
			c.Rect(core.Rect{X: view.X, Y: y, W: 3, H: h}, dCol)
		}

		e.paintCodeLineWithStyles(c, layout, styles, text, start, end, view.X-e.scrollX, y, h)

		// 4. Per-line squiggly underline and inline Error Lens message
		if hasDiag {
			dCol := diagnosticColor(diag.Severity, *c.Theme())
			bStart, bEnd := diagnosticSpanByteOffsets(text, diag.Column, diag.EndColumn)
			uStartX := view.X - e.scrollX + layout.xAt(bStart)
			uEndX := view.X - e.scrollX + layout.xAt(bEnd)
			if uEndX <= uStartX+8 {
				uEndX = uStartX + 16
			}
			drawSquigglyUnderline(c, uStartX, uEndX, y+h-1.5, dCol)

			if diag.Message != "" && c.Fonts() != nil {
				lineEndX := view.X - e.scrollX
				if len(layout.carets) > 0 {
					lineEndX += layout.carets[len(layout.carets)-1]
				}
				lensX := core.MaxFloat32(view.X+16, lineEndX+20)
				if lensX < view.X+view.W-40 {
					prefix := "⊗ "
					if diag.Severity == 2 {
						prefix = "⚠ "
					}
					msg := prefix + diag.Message
					if len(msg) > 96 {
						msg = msg[:96] + "…"
					}
					availW := core.MaxFloat32(40, view.X+view.W-lensX-6)
					pillSpec := font.Spec{Family: e.fontSpec().Family, Size: core.MaxFloat32(11, e.fontSpec().Size-2.5)}
					c.RoundedRect(core.Rect{X: lensX - 4, Y: y + 2, W: availW, H: core.MaxFloat32(4, h-4)}, 4, core.Color{R: dCol.R, G: dCol.G, B: dCol.B, A: 0.14})
					c.TextStyled(msg, core.Rect{X: lensX + 2, Y: y, W: core.MaxFloat32(1, availW-8), H: h}, pillSpec, core.TextLeft, dCol)
				}
			}
		}
	}

	// 5. High-visibility cursor (caret) rendering
	caret := e.CaretRect()
	caretPrimary := core.RGBA(248, 250, 255, 255)
	caretHalo := c.Theme().Accent
	if c.Theme().IsLight() {
		caretPrimary = core.RGBA(12, 16, 26, 255)
	}
	if e.Focused() {
		if e.caretVisible {
			// Subtle accent glow/outline + solid 2.5px high-contrast cursor bar + top/bottom I-beam serifs
			c.Rect(core.Rect{X: caret.X - 0.5, Y: caret.Y + 1, W: 3.5, H: core.MaxFloat32(2, h-2)}, caretHalo.WithAlpha(0.55))
			c.Rect(core.Rect{X: caret.X, Y: caret.Y + 1, W: 2.5, H: core.MaxFloat32(2, h-2)}, caretPrimary)
			c.Rect(core.Rect{X: caret.X - 1.5, Y: caret.Y + 1, W: 5.5, H: 1.5}, caretPrimary)
			c.Rect(core.Rect{X: caret.X - 1.5, Y: caret.Y + h - 2.5, W: 5.5, H: 1.5}, caretPrimary)
		}
	} else {
		// Unfocused editor still shows a clear caret marker so the user can always see the cursor position
		c.Rect(core.Rect{X: caret.X, Y: caret.Y + 1, W: 2, H: core.MaxFloat32(2, h-2)}, caretPrimary.WithAlpha(0.62))
	}
	c.PopClip()

	if startTop, startBottom, endTop, endBottom, ok := e.selectionHandlePoints(); ok {
		paintSelectionHandles(c, startTop, startBottom, endTop, endBottom)
	}

	// 6. Gutter rendering: breakpoints, debug arrow, error/warning badges, and line numbers
	spec := e.fontSpec()
	atlasOnly := c.Fonts() == nil && !font.HasTextShaper()
	for line := first; line < last; line++ {
		y := view.Y + float32(line)*h - e.scrollY
		diag, hasDiag := e.diagByLine[line]
		if e.debugLine >= 0 && line == e.debugLine {
			c.RoundedRect(core.Rect{X: e.Bounds().X + 5, Y: y + (h-12)/2, W: 12, H: 12}, 3, core.RGBA(245, 190, 30, 255))
			if !atlasOnly {
				c.TextStyled("▶", core.Rect{X: e.Bounds().X + 4, Y: y, W: 14, H: h}, font.Spec{Size: 10, Weight: 700}, core.TextCenter, core.RGBA(20, 20, 20, 255))
			}
		} else if e.breakpoints[line] {
			c.RoundedRect(core.Rect{X: e.Bounds().X + 7, Y: y + (h-10)/2, W: 10, H: 10}, 5, c.Theme().Danger)
		} else if hasDiag {
			dCol := diagnosticColor(diag.Severity, *c.Theme())
			c.RoundedRect(core.Rect{X: e.Bounds().X + 6, Y: y + (h-11)/2, W: 11, H: 11}, 5.5, dCol)
			if !atlasOnly {
				c.TextStyled("!", core.Rect{X: e.Bounds().X + 6, Y: y, W: 11, H: h}, font.Spec{Size: 10, Weight: 700}, core.TextCenter, core.RGBA(255, 255, 255, 255))
			}
		}
		label := e.lineNumberString(line + 1)
		numColor := c.Theme().MutedText
		if hasDiag {
			numColor = diagnosticColor(diag.Severity, *c.Theme())
		} else if line == caretLine {
			numColor = c.Theme().Text
		}
		c.TextStyled(label, core.Rect{X: e.Bounds().X + 19, Y: y, W: gutter - 25, H: h},
			spec, core.TextRight, numColor)
	}
	e.paintScrollbar(c, view, maxX)
}

func (e *CodeEditor) paintScrollbar(c *core.Canvas, view core.Rect, maxX float32) {
	if e.touch.TouchMode() {
		totalH := float32(max(1, e.Document.LineCount())) * e.rowHeight()
		totalW := view.W + maxX
		e.touch.PaintScrollbars(c, e.Bounds(), e.scrollX, totalW, e.scrollY, totalH)
		return
	}
	track, thumb := e.scrollbarThumbRect()
	if track.Empty() {
		return
	}
	// Draw scrollbar track background & left separator line
	c.Rect(track, c.Theme().PanelAlt)
	c.Line(core.Vec2{X: track.X, Y: track.Y}, core.Vec2{X: track.X, Y: track.Y + track.H}, 1, c.Theme().Border)

	// Draw overview markers on the scrollbar track (breakpoints, diagnostics, debug line, and caret line)
	totalLines := max(1, e.Document.LineCount())
	availH := core.MaxFloat32(1, track.H-4)
	for bpLine := range e.breakpoints {
		if bpLine >= 0 && bpLine < totalLines {
			my := track.Y + 2 + (float32(bpLine)/float32(totalLines))*availH
			c.Rect(core.Rect{X: track.X + 2, Y: my, W: track.W - 4, H: 3}, c.Theme().Danger)
		}
	}
	for diagLine, diag := range e.diagByLine {
		if diagLine >= 0 && diagLine < totalLines {
			my := track.Y + 2 + (float32(diagLine)/float32(totalLines))*availH
			c.Rect(core.Rect{X: track.X + 1, Y: my, W: track.W - 2, H: 3}, diagnosticColor(diag.Severity, *c.Theme()))
		}
	}
	if e.debugLine >= 0 && e.debugLine < totalLines {
		dy := track.Y + 2 + (float32(e.debugLine)/float32(totalLines))*availH
		c.Rect(core.Rect{X: track.X + 1, Y: dy, W: track.W - 2, H: 3}, core.RGBA(245, 190, 30, 255))
	}
	caretLine, _, _ := e.lineAtCaret()
	if caretLine >= 0 && caretLine < totalLines {
		cy := track.Y + 2 + (float32(caretLine)/float32(totalLines))*availH
		c.Rect(core.Rect{X: track.X + 1, Y: cy, W: track.W - 2, H: 2}, c.Theme().AccentHover)
	}

	// Draw proportional vertical thumb
	thumbColor := c.Theme().Border
	if e.scrollDrag {
		thumbColor = c.Theme().Accent
	} else if e.scrollHover {
		thumbColor = c.Theme().ControlHover
	}
	c.RoundedRect(thumb, 4, thumbColor)

	// Draw subtle horizontal scrollbar indicator only when visible lines exceed viewport width
	if maxX > 0 && view.W > 20 {
		totalW := view.W + maxX
		hThumbW := core.ClampFloat32(view.W*(view.W/totalW), 24, view.W)
		hRatio := core.ClampFloat32(e.scrollX/maxX, 0, 1)
		hThumbX := view.X + hRatio*core.MaxFloat32(0, view.W-hThumbW)
		c.RoundedRect(core.Rect{X: hThumbX, Y: e.Bounds().Y + e.Bounds().H - 6, W: hThumbW, H: 4}, 2, c.Theme().Border)
	}
}

func (e *CodeEditor) paintCodeLineWithStyles(c *core.Canvas, layout codeLineLayout, styles []CodeStyle, text string, start, end int, x, y, h float32) {
	a, b := min(e.Caret, e.Anchor), max(e.Caret, e.Anchor)
	from, to := max(start, a), min(end, b)
	if from < to || b > end && a <= end {
		left := x + layout.xAt(max(0, from-start))
		right := x + layout.xAt(max(0, to-start))
		if b > end {
			right += 6
		}
		c.Rect(core.Rect{X: left, Y: y, W: core.MaxFloat32(0, right-left), H: h}, c.Theme().Selection)
	}
	spec := e.fontSpec()
	for from := 0; from < len(styles); {
		to := from + 1
		for to < len(styles) && styles[to] == styles[from] {
			to++
		}
		var fragment string
		if !layout.hasTabs {
			fragment = text[layout.offsets[from]:layout.offsets[to]]
		} else {
			fragment = string(layout.display[layout.columns[from]:layout.columns[to]])
		}
		if !isWhitespaceSpan(fragment) {
			color := codeStyleColor(styles[from], *c.Theme())
			if e.Palette != nil {
				if custom, ok := e.Palette[styles[from]]; ok {
					color = custom
				}
			}
			left := layout.carets[layout.columns[from]]
			right := layout.carets[layout.columns[to]]
			c.TextStyled(fragment, core.Rect{X: x + left, Y: y, W: core.MaxFloat32(1, right-left+2), H: h},
				spec, core.TextLeft, color)
		}
		from = to
	}
	preeditAt := min(e.Caret, e.Anchor)
	if e.composing && e.preedit != "" && preeditAt >= start && preeditAt <= end {
		left := x + layout.xAt(preeditAt-start)
		width := e.TextWidth(e.preedit, e.fontSpec())
		c.Rect(core.Rect{X: left, Y: y, W: width + 2, H: h}, c.Theme().Panel)
		c.TextStyled(e.preedit, core.Rect{X: left, Y: y, W: width + 2, H: h}, e.fontSpec(), core.TextLeft, c.Theme().Text)
		c.Line(core.Vec2{X: left, Y: y + h - 2}, core.Vec2{X: left + width, Y: y + h - 2}, 1, c.Theme().Accent)
	}
}

func (e *CodeEditor) pointAtOffset(at int) core.Vec2 {
	line, _ := e.Document.LineAtOffset(at)
	start, end, _ := e.Document.LineRange(line)
	text := e.sliceLine(line, start, end, true)
	layout, _ := e.cachedLayoutAndStyles(text, line, start, end)
	view := e.contentRect()
	h := e.rowHeight()
	return core.Vec2{
		X: view.X - e.scrollX + layout.xAt(max(0, at-start)),
		Y: view.Y + float32(line)*h - e.scrollY,
	}
}

func (e *CodeEditor) selectionHandlePoints() (startTop, startBottom, endTop, endBottom core.Vec2, ok bool) {
	if !e.touchSelection || !e.Focused() || e.Document == nil {
		return core.Vec2{}, core.Vec2{}, core.Vec2{}, core.Vec2{}, false
	}
	a, b := e.selection()
	if a >= b {
		return core.Vec2{}, core.Vec2{}, core.Vec2{}, core.Vec2{}, false
	}
	h := e.rowHeight()
	startTop = e.pointAtOffset(a)
	endTop = e.pointAtOffset(b)
	startBottom = core.Vec2{X: startTop.X, Y: startTop.Y + h}
	endBottom = core.Vec2{X: endTop.X, Y: endTop.Y + h}
	return startTop, startBottom, endTop, endBottom, true
}
