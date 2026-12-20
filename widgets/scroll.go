package widgets

import (
	"math"

	"github.com/banditmoscow1337/nativeforms/core"
)

// ScrollPanel provides a scrollable viewport around a child component.
type ScrollPanel struct {
	core.State
	Content               core.Component
	Offset, OffsetX       float32
	Horizontal, Vertical  bool
	width, height         float32
	dragAxis              core.Direction
	dragStart, dragOffset float32
	targetX, targetY      float32
	smoothScrolling       bool
	touch                 touchScrollController

	cachedLayoutGen   uint64
	cachedViewW       float32
	cachedViewH       float32
	cachedHoriz       bool
	cachedVert        bool
	cachedContentSize core.Vec2
}

var _ core.TouchInterceptor = (*ScrollPanel)(nil)

// EstimateCommandCount returns a rough paint command estimate for the scroll container.
func (p *ScrollPanel) EstimateCommandCount() (int, bool) { return 512, false }

// NewScrollPanel creates a [ScrollPanel] wrapping content.
func NewScrollPanel(content core.Component) *ScrollPanel {
	p := &ScrollPanel{Content: content, Vertical: true}
	p.Init(p)
	p.SetClip(true)
	if content != nil {
		p.Add(content)
	}
	return p
}

func (p *ScrollPanel) contentSize(view core.Rect) core.Vec2 {
	if p.Content == nil {
		return core.Vec2{}
	}
	var gen uint64
	if p.Manager() != nil {
		gen = p.Manager().LayoutGeneration()
		if gen != 0 && p.cachedLayoutGen == gen &&
			p.cachedViewW == view.W && p.cachedViewH == view.H &&
			p.cachedHoriz == p.Horizontal && p.cachedVert == p.Vertical {
			return p.cachedContentSize
		}
	}
	limits := core.Constraints{Max: core.Vec2{X: view.W, Y: view.H}}
	if p.Horizontal {
		limits.Max.X = 0
	}
	if p.Vertical {
		limits.Max.Y = 0
	}
	if !p.Horizontal && view.W > 0 {
		limits.BoundedX = true
		limits.Min.X = view.W
	}
	if !p.Vertical && view.H > 0 {
		limits.BoundedY = true
		limits.Min.Y = view.H
	}
	size := p.Content.Measure(limits)
	res := core.Vec2{X: core.MaxFloat32(view.W, size.X), Y: core.MaxFloat32(view.H, size.Y)}
	if gen != 0 {
		p.cachedLayoutGen = gen
		p.cachedViewW = view.W
		p.cachedViewH = view.H
		p.cachedHoriz = p.Horizontal
		p.cachedVert = p.Vertical
		p.cachedContentSize = res
	}
	return res
}

// Measure computes the scroll panel size from its content under c; implements [core.Component].
func (p *ScrollPanel) Measure(c core.Constraints) core.Vec2 {
	if p.Content == nil {
		return p.State.Measure(c)
	}
	view := core.Rect{W: c.Max.X, H: c.Max.Y}
	size := p.contentSize(view)
	return core.MeasureWithState(&p.State, size, c)
}

// Arrange clamps scroll offsets and positions [ScrollPanel.Content] within r; implements [core.Component].
func (p *ScrollPanel) Arrange(r core.Rect) {
	p.SetBounds(r)
	if p.Content == nil {
		return
	}
	size := p.contentSize(r)
	p.width, p.height = size.X, size.Y
	maxX := core.MaxFloat32(0, size.X-r.W)
	maxY := core.MaxFloat32(0, size.Y-r.H+p.imeBottomOverlap(r))
	p.OffsetX = core.ClampFloat32(p.OffsetX, 0, maxX)
	p.Offset = core.ClampFloat32(p.Offset, 0, maxY)
	if !p.smoothScrolling {
		p.targetX, p.targetY = p.OffsetX, p.Offset
	} else {
		p.targetX = core.ClampFloat32(p.targetX, 0, maxX)
		p.targetY = core.ClampFloat32(p.targetY, 0, maxY)
	}
	p.Content.Arrange(core.Rect{X: r.X - p.OffsetX, Y: r.Y - p.Offset, W: size.X, H: size.Y})
}

func shiftComponentRects(c core.Component, dx, dy float32) {
	if c == nil || (dx == 0 && dy == 0) {
		return
	}
	state := c.UIState()
	state.ShiftBounds(dx, dy)
	for _, child := range state.ChildrenSlice() {
		shiftComponentRects(child, dx, dy)
	}
}

func (p *ScrollPanel) applyScrollStep(dx, dy float32) core.Vec2 {
	beforeX, beforeY := p.OffsetX, p.Offset
	p.OffsetX = core.ClampFloat32(p.OffsetX+dx, 0, core.MaxFloat32(0, p.width-p.Bounds().W))
	p.Offset = core.ClampFloat32(p.Offset+dy, 0, core.MaxFloat32(0, p.height-p.Bounds().H+p.imeBottomOverlap(p.Bounds())))
	if beforeX != p.OffsetX || beforeY != p.Offset {
		if p.Content != nil && p.width > 0 && p.height > 0 {
			if _, isVirtual := p.Content.(*VirtualStack); isVirtual {
				p.Content.Arrange(core.Rect{X: p.Bounds().X - p.OffsetX, Y: p.Bounds().Y - p.Offset, W: p.width, H: p.height})
			} else {
				shiftComponentRects(p.Content, beforeX-p.OffsetX, beforeY-p.Offset)
			}
		} else {
			p.Arrange(p.Bounds())
		}
		p.InvalidatePaint()
	}
	return core.Vec2{X: dx - (p.OffsetX - beforeX), Y: dy - (p.Offset - beforeY)}
}

func (p *ScrollPanel) canTouchScroll() (canX, canY bool) {
	canX = p.Horizontal && p.width > p.Bounds().W+0.5
	canY = p.Vertical && p.height+p.imeBottomOverlap(p.Bounds()) > p.Bounds().H+0.5
	return canX, canY
}

func (p *ScrollPanel) applyTouchScroll(dx, dy float32) (movedX, movedY bool) {
	p.smoothScrolling = false
	beforeX, beforeY := p.OffsetX, p.Offset
	p.applyScrollStep(dx, dy)
	p.targetX, p.targetY = p.OffsetX, p.Offset
	return p.OffsetX != beforeX, p.Offset != beforeY
}

// InterceptTouch intercepts touch drag gestures for scrolling; implements [core.TouchInterceptor].
func (p *ScrollPanel) InterceptTouch(event core.Event) bool {
	canX, canY := p.canTouchScroll()
	return p.touch.InterceptTouch(p, p.Manager(), event, canX, canY, p.applyTouchScroll)
}

// ScrollBy scrolls by (dx, dy) pixels, returning any unconsumed remainder.
func (p *ScrollPanel) ScrollBy(dx, dy float32) core.Vec2 {
	if dx == 0 && dy == 0 {
		return core.Vec2{}
	}
	p.smoothScrolling = false
	p.touch.Cancel()
	rem := p.applyScrollStep(dx, dy)
	p.targetX, p.targetY = p.OffsetX, p.Offset
	return rem
}

// StepSmoothScroll advances wheel smooth-scroll and touch momentum by dt seconds, returning true while animating.
func (p *ScrollPanel) StepSmoothScroll(dt float64) bool {
	animating := false
	if p.smoothScrolling {
		maxX := core.MaxFloat32(0, p.width-p.Bounds().W)
		maxY := core.MaxFloat32(0, p.height-p.Bounds().H+p.imeBottomOverlap(p.Bounds()))
		p.targetX = core.ClampFloat32(p.targetX, 0, maxX)
		p.targetY = core.ClampFloat32(p.targetY, 0, maxY)
		dx := p.targetX - p.OffsetX
		dy := p.targetY - p.Offset
		if absFloat32(dx) <= 0.35 && absFloat32(dy) <= 0.35 {
			p.smoothScrolling = false
			p.applyScrollStep(dx, dy)
		} else {
			if dt <= 0 || dt > 0.1 {
				dt = 1.0 / 120.0
			}
			alpha := core.ClampFloat32(float32(1.0-math.Exp(-dt*28.0)), 0.18, 0.85)
			p.applyScrollStep(dx*alpha, dy*alpha)
			animating = true
		}
	}
	canX, canY := p.canTouchScroll()
	touchAnim, dirty := p.touch.Step(dt, canX, canY, p.applyTouchScroll)
	if dirty {
		p.InvalidatePaint()
	}
	return animating || touchAnim
}

// Scroll scrolls vertically by pixels.
func (p *ScrollPanel) Scroll(pixels float32) { p.ScrollBy(0, pixels) }

func (p *ScrollPanel) imeBottomOverlap(bounds core.Rect) float32 {
	mgr := p.Manager()
	if mgr == nil {
		return 0
	}
	imeBottom := mgr.IMEInsets().Bottom
	if imeBottom <= 0 {
		return 0
	}
	_, vh := mgr.ViewportSize()
	if vh <= 0 {
		return core.MinFloat32(bounds.H, imeBottom)
	}
	imeTop := float32(vh) - imeBottom
	overlap := (bounds.Y + bounds.H) - imeTop
	if overlap <= 0 {
		return 0
	}
	return core.MinFloat32(bounds.H, overlap)
}

// ScrollIntoView scrolls the minimal amount needed to make descendant target visible, returning true if the offset changed.
func (p *ScrollPanel) ScrollIntoView(target core.Component) bool {
	if target == nil || core.SameComponent(p, target) || !core.ContainsComponent(p, target) {
		return false
	}
	bounds := p.Bounds()
	r := target.UIState().Bounds()
	dx, dy := float32(0), float32(0)
	if r.X < bounds.X {
		dx = r.X - bounds.X
	} else if r.X+r.W > bounds.X+bounds.W {
		dx = r.X + r.W - bounds.X - bounds.W
	}
	visibleBottom := bounds.Y + bounds.H - p.imeBottomOverlap(bounds)
	if visibleBottom < bounds.Y {
		visibleBottom = bounds.Y
	}
	if r.Y < bounds.Y {
		dy = r.Y - bounds.Y
	} else if r.Y+r.H > visibleBottom {
		dy = r.Y + r.H - visibleBottom
	}
	if dx == 0 && dy == 0 {
		return false
	}
	beforeX, beforeY := p.OffsetX, p.Offset
	p.ScrollBy(dx, dy)
	return beforeX != p.OffsetX || beforeY != p.Offset
}

// PaintOverlay draws horizontal and vertical scrollbar thumbs above the content.
func (p *ScrollPanel) PaintOverlay(c *core.Canvas) {
	if p.touch.TouchMode() {
		p.touch.PaintScrollbars(c, p.Bounds(), p.OffsetX, p.width, p.Offset, p.height+p.imeBottomOverlap(p.Bounds()))
		return
	}
	const thickness float32 = 8
	if p.height > p.Bounds().H && p.Bounds().H > 0 {
		fraction := p.Bounds().H / p.height
		h := core.MinFloat32(p.Bounds().H, core.MaxFloat32(20, p.Bounds().H*fraction))
		y := p.Bounds().Y + (p.Bounds().H-h)*p.Offset/(p.height-p.Bounds().H)
		c.RoundedRect(core.Rect{X: p.Bounds().X + p.Bounds().W - thickness, Y: y, W: thickness, H: h}, 4, c.Theme().Border)
	}
	if p.width > p.Bounds().W && p.Bounds().W > 0 {
		fraction := p.Bounds().W / p.width
		width := core.MinFloat32(p.Bounds().W, core.MaxFloat32(20, p.Bounds().W*fraction))
		x := p.Bounds().X + (p.Bounds().W-width)*p.OffsetX/(p.width-p.Bounds().W)
		c.RoundedRect(core.Rect{X: x, Y: p.Bounds().Y + p.Bounds().H - thickness, W: width, H: thickness}, 4, c.Theme().Border)
	}
}

// Handle processes wheel, touch, and scrollbar-drag scrolling events; implements [core.Component].
func (p *ScrollPanel) Handle(event core.Event) bool {
	canX, canY := p.canTouchScroll()
	if consumed, _ := p.touch.HandleTouch(p, p.Manager(), event, canX, canY, p.applyTouchScroll); consumed {
		return true
	}
	switch event.Type {
	case core.PointerScroll:
		p.touch.Cancel()
		dx, dy := -event.Scroll.X*48, -event.Scroll.Y*48
		if p.Manager() == nil {
			remaining := p.ScrollBy(dx, dy)
			return remaining != (core.Vec2{X: dx, Y: dy})
		}
		maxX := core.MaxFloat32(0, p.width-p.Bounds().W)
		maxY := core.MaxFloat32(0, p.height-p.Bounds().H)
		if !p.smoothScrolling {
			p.targetX, p.targetY = p.OffsetX, p.Offset
		}
		nextX := core.ClampFloat32(p.targetX+dx, 0, maxX)
		nextY := core.ClampFloat32(p.targetY+dy, 0, maxY)
		if nextX == p.OffsetX && nextY == p.Offset {
			return false
		}
		p.targetX, p.targetY = nextX, nextY
		p.applyScrollStep((p.targetX-p.OffsetX)*0.42, (p.targetY-p.Offset)*0.42)
		p.smoothScrolling = absFloat32(p.targetX-p.OffsetX) > 0.35 || absFloat32(p.targetY-p.Offset) > 0.35
		return true
	case core.PointerDown:
		if event.Button != core.MouseLeft || event.PointerKind == core.PointerTouch {
			break
		}
		if p.height > p.Bounds().H && event.X >= p.Bounds().X+p.Bounds().W-10 {
			p.dragAxis = core.Vertical
			p.dragStart = event.Y
			p.dragOffset = p.Offset
			return true
		}
		if p.width > p.Bounds().W && event.Y >= p.Bounds().Y+p.Bounds().H-10 {
			p.dragAxis = core.Horizontal
			p.dragStart = event.X
			p.dragOffset = p.OffsetX
			return true
		}
	case core.PointerMove:
		if p.dragAxis == core.Vertical && p.Bounds().H > 0 {
			p.ScrollBy(0, p.dragOffset+(event.Y-p.dragStart)*p.height/p.Bounds().H-p.Offset)
			return true
		}
		if p.dragAxis == core.Horizontal && p.Bounds().W > 0 {
			p.ScrollBy(p.dragOffset+(event.X-p.dragStart)*p.width/p.Bounds().W-p.OffsetX, 0)
			return true
		}
	case core.PointerUp:
		if p.dragAxis != core.Overlay && event.Button == core.MouseLeft {
			p.dragAxis = core.Overlay
			return true
		}
	}
	return p.State.Handle(event)
}
