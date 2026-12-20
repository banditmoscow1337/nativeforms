package widgets

import (
	"math"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

func (e *CodeEditor) fontSpec() font.Spec {
	spec := e.Font
	if spec.Size <= 0 {
		spec.Size = 16
	}
	return spec
}

func (e *CodeEditor) rowHeight() float32 {
	if fonts := e.FontContext(); fonts != nil {
		_, h := fonts.Measure("", e.EffectiveFontSpec(e.fontSpec()))
		return core.MaxFloat32(1, float32(math.Ceil(float64(h))))
	}
	return float32(math.Ceil(float64(e.fontSpec().Size * 1.25)))
}

const nineDigits = "99999999999999999999"

func countDecimalDigits(n int) int {
	digits := 1
	for n >= 10 {
		n /= 10
		digits++
	}
	return min(digits, len(nineDigits))
}

func (e *CodeEditor) gutterWidth() float32 {
	digits := countDecimalDigits(max(1, e.Document.LineCount()))
	spec := e.fontSpec()
	gen := e.FontContext().LayoutGeneration()
	if e.gutterDigits == digits && e.gutterSpec == spec && e.gutterFontGen == gen && e.gutterCachedW > 0 {
		return e.gutterCachedW
	}
	w := core.MaxFloat32(48, e.TextWidth(nineDigits[:digits], spec)+24)
	e.gutterDigits = digits
	e.gutterSpec = spec
	e.gutterFontGen = gen
	e.gutterCachedW = w
	return w
}

func (e *CodeEditor) contentRect() core.Rect {
	gutter := e.gutterWidth()
	return core.Rect{X: e.Bounds().X + gutter + 8, Y: e.Bounds().Y + 4,
		W: core.MaxFloat32(0, e.Bounds().W-gutter-8-codeEditorScrollbarWidth), H: core.MaxFloat32(0, e.Bounds().H-8)}
}

func (e *CodeEditor) scrollbarTrackRect() core.Rect {
	if e.Bounds().W <= codeEditorScrollbarWidth || e.Bounds().H <= 0 {
		return core.Rect{}
	}
	return core.Rect{
		X: e.Bounds().X + e.Bounds().W - codeEditorScrollbarWidth,
		Y: e.Bounds().Y,
		W: codeEditorScrollbarWidth,
		H: e.Bounds().H,
	}
}

func (e *CodeEditor) scrollbarThumbRect() (track, thumb core.Rect) {
	track = e.scrollbarTrackRect()
	if track.Empty() {
		return core.Rect{}, core.Rect{}
	}
	lineCount := max(1, e.Document.LineCount())
	h := e.rowHeight()
	totalH := core.MaxFloat32(track.H, float32(lineCount)*h)
	viewH := core.MaxFloat32(1, e.Bounds().H-8)
	availH := core.MaxFloat32(1, track.H-4)
	thumbH := core.ClampFloat32(availH*(viewH/totalH), core.MinFloat32(24, availH), availH)
	maxY := e.maxScrollY()
	ratio := float32(0)
	if maxY > 0 {
		ratio = core.ClampFloat32(e.scrollY/maxY, 0, 1)
	}
	thumbY := track.Y + 2 + ratio*core.MaxFloat32(0, availH-thumbH)
	thumb = core.Rect{
		X: track.X + 2,
		Y: thumbY,
		W: core.MaxFloat32(4, track.W-4),
		H: thumbH,
	}
	return track, thumb
}

func (e *CodeEditor) maxScrollY() float32 {
	if e.Bounds().H <= 8 {
		return core.MaxFloat32(0, float32(e.Document.LineCount())*e.rowHeight())
	}
	return core.MaxFloat32(0, float32(e.Document.LineCount())*e.rowHeight()-(e.Bounds().H-8))
}

// maxScrollX returns the maximum horizontal scroll offset for the currently visible lines.
// When all visible lines fit within the editor viewport width, maxScrollX returns 0 so the
// editor never scrolls horizontally into empty space.
func (e *CodeEditor) maxScrollX() float32 {
	view := e.contentRect()
	if view.W <= 0 || e.Document == nil {
		return 0
	}
	maxW := e.visibleMaxLineW
	if maxW <= 0 {
		first, last := e.VisibleLines()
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
	}
	if maxW <= view.W-8 {
		return 0
	}
	return core.MaxFloat32(0, maxW+16-view.W)
}

// Measure returns the editor size under c; implements [core.Component].
func (e *CodeEditor) Measure(c core.Constraints) core.Vec2 { return e.State.Measure(c) }

// Arrange updates the editor bounds, applies any deferred line centering, and clamps scroll offsets; implements [core.Component].
func (e *CodeEditor) Arrange(r core.Rect) {
	e.SetBounds(r)
	e.syncDocument()
	if e.pendingCenterLine >= 0 && r.H > 8 {
		line := min(max(0, e.pendingCenterLine), e.Document.LineCount()-1)
		e.pendingCenterLine = -1
		h := e.rowHeight()
		viewH := core.MaxFloat32(h, r.H-8)
		targetY := float32(line)*h - (viewH-h)*0.35
		e.scrollY = core.ClampFloat32(targetY, 0, e.maxScrollY())
		e.scrollTargetY = e.scrollY
		e.smoothScrolling = false
		e.revealCaret()
	}
	maxY := e.maxScrollY()
	e.scrollY = core.ClampFloat32(e.scrollY, 0, maxY)
	maxX := e.maxScrollX()
	e.scrollX = core.ClampFloat32(e.scrollX, 0, maxX)
	if !e.smoothScrolling {
		e.scrollTargetY = e.scrollY
		e.scrollTargetX = e.scrollX
	} else {
		e.scrollTargetY = core.ClampFloat32(e.scrollTargetY, 0, maxY)
		e.scrollTargetX = core.ClampFloat32(e.scrollTargetX, 0, maxX)
	}
}

// VisibleLines reports the half-open range rendered for the current viewport.
func (e *CodeEditor) VisibleLines() (first, last int) {
	e.syncDocument()
	if e.Bounds().H <= 8 || e.Bounds().W <= 0 {
		return 0, 0
	}
	view := e.contentRect()
	if view.H <= 0 {
		return 0, 0
	}
	h := e.rowHeight()
	first = min(e.Document.LineCount()-1, max(0, int(e.scrollY/h)))
	last = min(e.Document.LineCount(), int((e.scrollY+view.H)/h)+2)
	return first, last
}

// ScrollToLine scrolls the viewport top to 0-based line.
func (e *CodeEditor) ScrollToLine(line int) {
	e.syncDocument()
	line = min(max(0, line), e.Document.LineCount()-1)
	nextY := core.ClampFloat32(float32(line)*e.rowHeight(), 0, e.maxScrollY())
	e.scrollTargetY = nextY
	e.smoothScrolling = false
	e.touch.Cancel()
	if e.scrollY != nextY {
		e.scrollY = nextY
		e.visibleMaxLineW = 0
		e.scrollX = core.ClampFloat32(e.scrollX, 0, e.maxScrollX())
		e.scrollTargetX = e.scrollX
		e.caretRectValid = false
		e.InvalidatePaint()
	}
}

// CenterOnLine scrolls the editor so that line (0-based) is positioned with
// comfortable context lines above it in the viewport. If the editor has not been
// arranged yet, it defers centering until Arrange runs.
func (e *CodeEditor) CenterOnLine(line int) {
	e.syncDocument()
	line = min(max(0, line), e.Document.LineCount()-1)
	if e.Bounds().H <= 8 {
		e.pendingCenterLine = line
		e.ScrollToLine(line)
		return
	}
	e.pendingCenterLine = -1
	h := e.rowHeight()
	viewH := core.MaxFloat32(h, e.Bounds().H-8)
	targetY := float32(line)*h - (viewH-h)*0.35
	nextY := core.ClampFloat32(targetY, 0, e.maxScrollY())
	e.scrollTargetY = nextY
	e.smoothScrolling = false
	e.touch.Cancel()
	if e.scrollY != nextY {
		e.scrollY = nextY
		e.visibleMaxLineW = 0
		e.scrollX = core.ClampFloat32(e.scrollX, 0, e.maxScrollX())
		e.scrollTargetX = e.scrollX
		e.caretRectValid = false
		e.InvalidatePaint()
	}
}

func (e *CodeEditor) applyTouchScroll(dx, dy float32) (bool, bool) {
	e.smoothScrolling = false
	maxX := e.maxScrollX()
	maxY := e.maxScrollY()
	beforeX, beforeY := e.scrollX, e.scrollY
	e.scrollX = core.ClampFloat32(e.scrollX+dx, 0, maxX)
	e.scrollY = core.ClampFloat32(e.scrollY+dy, 0, maxY)
	e.scrollTargetX, e.scrollTargetY = e.scrollX, e.scrollY
	if e.scrollY != beforeY {
		e.visibleMaxLineW = 0
	}
	if e.scrollX != beforeX || e.scrollY != beforeY {
		e.caretRectValid = false
		e.InvalidatePaint()
		return e.scrollX != beforeX, e.scrollY != beforeY
	}
	return false, false
}

// StepSmoothScroll advances wheel smooth-scroll and touch momentum by dt seconds, returning true while animating.
func (e *CodeEditor) StepSmoothScroll(dt float64) bool {
	animating := false
	maxY := e.maxScrollY()
	maxX := e.maxScrollX()
	if e.smoothScrolling {
		e.scrollTargetY = core.ClampFloat32(e.scrollTargetY, 0, maxY)
		e.scrollTargetX = core.ClampFloat32(e.scrollTargetX, 0, maxX)
		dx := e.scrollTargetX - e.scrollX
		dy := e.scrollTargetY - e.scrollY
		if absFloat32(dx) <= 0.35 && absFloat32(dy) <= 0.35 {
			changed := e.scrollX != e.scrollTargetX || e.scrollY != e.scrollTargetY
			e.scrollX = e.scrollTargetX
			e.scrollY = e.scrollTargetY
			e.smoothScrolling = false
			if changed {
				e.caretRectValid = false
				e.InvalidatePaint()
			}
		} else {
			if dt <= 0 || dt > 0.1 {
				dt = 1.0 / 120.0
			}
			alpha := float32(1.0 - math.Exp(-dt*28.0))
			alpha = core.ClampFloat32(alpha, 0.18, 0.85)
			e.scrollX = core.ClampFloat32(e.scrollX+dx*alpha, 0, maxX)
			e.scrollY = core.ClampFloat32(e.scrollY+dy*alpha, 0, maxY)
			e.caretRectValid = false
			e.InvalidatePaint()
			animating = true
		}
	}
	touchAnim, dirty := e.touch.Step(dt, maxX > 0.5, maxY > 0.5, e.applyTouchScroll)
	if dirty {
		e.InvalidatePaint()
	}
	return animating || touchAnim
}
