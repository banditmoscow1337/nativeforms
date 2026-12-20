package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// InteractiveCanvas is a focusable, custom-painted interactive surface widget
// designed for pixel-art editors, 2D/3D viewports, CAD canvases, and graphs.
// It supports pointer down/move/up/scroll, keyboard input, viewport culling,
// top overlay badges, and bottom status/hint overlays without child allocations.
type InteractiveCanvas struct {
	core.State
	Background          core.Color
	Border              core.Color
	BorderWidth         float32
	OverlayBadge        string
	OverlayBadgeColor   core.Color
	SecondaryBadge      string
	SecondaryBadgeColor core.Color
	BottomLeftHint      string
	BottomRightHint     string

	OnPaint       func(canvas *core.Canvas, bounds core.Rect)
	OnPointerDown func(event core.Event, local core.Vec2) bool
	OnPointerMove func(event core.Event, local core.Vec2) bool
	OnPointerUp   func(event core.Event, local core.Vec2) bool
	OnPointerExit func()
	OnScroll      func(event core.Event, local core.Vec2) bool
	OnKeyDown     func(event core.Event) bool
	OnKeyUp       func(event core.Event) bool
}

// NewInteractiveCanvas creates an [InteractiveCanvas] for custom drawing and pointer input.
func NewInteractiveCanvas(onPaint func(canvas *core.Canvas, bounds core.Rect)) *InteractiveCanvas {
	ic := &InteractiveCanvas{
		Background:  core.RGBA(16, 21, 29, 255),
		BorderWidth: 1,
		OnPaint:     onPaint,
	}
	ic.Init(ic)
	ic.SetFocusable(true)
	ic.SetClip(true)
	ic.SetMinimumSize(core.Vec2{X: 160, Y: 130})
	return ic
}

// SetOverlayBadge sets the primary top-left overlay badge text and invalidates paint.
func (ic *InteractiveCanvas) SetOverlayBadge(text string) {
	if ic.OverlayBadge == text {
		return
	}
	ic.OverlayBadge = text
	ic.InvalidatePaint()
}

// SetSecondaryBadge sets the secondary top-right overlay badge text and invalidates paint.
func (ic *InteractiveCanvas) SetSecondaryBadge(text string) {
	if ic.SecondaryBadge == text {
		return
	}
	ic.SecondaryBadge = text
	ic.InvalidatePaint()
}

// SetBottomHints sets the bottom-left and bottom-right status hints and invalidates paint.
func (ic *InteractiveCanvas) SetBottomHints(left, right string) {
	if ic.BottomLeftHint == left && ic.BottomRightHint == right {
		return
	}
	ic.BottomLeftHint = left
	ic.BottomRightHint = right
	ic.InvalidatePaint()
}

// Cull reports whether the canvas bounds lie completely outside viewport.
func (ic *InteractiveCanvas) Cull(viewport core.Rect) bool {
	b := ic.Bounds()
	return b.Empty() || b.X+b.W <= viewport.X || b.X >= viewport.X+viewport.W ||
		b.Y+b.H <= viewport.Y || b.Y >= viewport.Y+viewport.H
}

// Measure computes the canvas size from preferred and minimum dimensions under constraints; implements [core.Component].
func (ic *InteractiveCanvas) Measure(constraints core.Constraints) core.Vec2 {
	desired := ic.PreferredSize()
	if desired.X <= 0 {
		desired.X = core.MaxFloat32(240, ic.MinimumSize().X)
	}
	if desired.Y <= 0 {
		desired.Y = core.MaxFloat32(180, ic.MinimumSize().Y)
	}
	return core.MeasureWithState(&ic.State, desired, constraints)
}

// Paint fills the background, invokes [InteractiveCanvas.OnPaint], and draws overlay badges and border; implements [core.Component].
func (ic *InteractiveCanvas) Paint(canvas *core.Canvas) {
	if ic.Bounds().Empty() {
		return
	}
	radius := ic.EffectiveCornerRadius(canvas.Theme())
	if !ic.Frameless() {
		bg := ic.Background
		if bg.A <= 0 {
			bg = canvas.Theme().Panel
		}
		canvas.RoundedRect(ic.Bounds(), radius, bg)
	}
	canvas.PushClip(ic.Bounds())
	if ic.OnPaint != nil {
		ic.OnPaint(canvas, ic.Bounds())
	}
	ic.paintOverlays(canvas)
	canvas.PopClip()

	if !ic.Frameless() && ic.BorderWidth > 0 {
		bd := ic.Border
		if bd.A <= 0 {
			bd = canvas.Theme().Border
		}
		if ic.Focused() {
			bd = canvas.Theme().Accent
		}
		canvas.RoundedBorder(ic.Bounds(), radius, ic.BorderWidth, bd)
	}
}

func (ic *InteractiveCanvas) paintOverlays(canvas *core.Canvas) {
	fontSize := core.MaxFloat32(11, canvas.Theme().FontSize*0.72)
	spec := font.Spec{Size: fontSize, Weight: 500}
	topY := ic.Bounds().Y + 8
	if ic.OverlayBadge != "" {
		tw := ic.TextWidth(ic.OverlayBadge, spec)
		bw := core.MinFloat32(ic.Bounds().W-20, tw+16)
		bh := core.MaxFloat32(22, fontSize+8)
		bRect := core.Rect{X: ic.Bounds().X + 10, Y: topY, W: bw, H: bh}
		fg := ic.OverlayBadgeColor
		if fg.A <= 0 {
			fg = core.RGBA(159, 175, 192, 255)
		}
		canvas.RoundedRect(bRect, 5, core.RGBA(17, 24, 34, 215))
		canvas.RoundedBorder(bRect, 5, 1, fg.WithAlpha(0.5))
		canvas.TextStyled(ic.OverlayBadge, bRect.Inset(core.Symmetric(6, 2)), spec, core.TextCenter, fg)
		topY += bh + 4
	}
	if ic.SecondaryBadge != "" {
		tw := ic.TextWidth(ic.SecondaryBadge, spec)
		bw := core.MinFloat32(ic.Bounds().W-20, tw+16)
		bh := core.MaxFloat32(22, fontSize+8)
		bRect := core.Rect{X: core.MaxFloat32(ic.Bounds().X+10, ic.Bounds().X+ic.Bounds().W-bw-10), Y: ic.Bounds().Y + 8, W: bw, H: bh}
		if ic.OverlayBadge != "" && bRect.X < ic.Bounds().X+160 {
			bRect.Y = topY
		}
		fg := ic.SecondaryBadgeColor
		if fg.A <= 0 {
			fg = canvas.Theme().Accent
		}
		canvas.RoundedRect(bRect, 5, core.RGBA(17, 24, 34, 215))
		canvas.RoundedBorder(bRect, 5, 1, fg.WithAlpha(0.45))
		canvas.TextStyled(ic.SecondaryBadge, bRect.Inset(core.Symmetric(6, 2)), spec, core.TextCenter, fg)
	}
	hintH := core.MaxFloat32(18, fontSize+4)
	hintY := ic.Bounds().Y + ic.Bounds().H - hintH - 6
	hintColor := core.RGBA(118, 134, 152, 235)
	if ic.BottomLeftHint != "" {
		leftRect := core.Rect{X: ic.Bounds().X + 10, Y: hintY, W: core.MaxFloat32(0, ic.Bounds().W-90), H: hintH}
		canvas.TextStyled(ic.BottomLeftHint, leftRect, spec, core.TextLeft, hintColor)
	}
	if ic.BottomRightHint != "" {
		rightRect := core.Rect{X: ic.Bounds().X + 10, Y: hintY, W: core.MaxFloat32(0, ic.Bounds().W-20), H: hintH}
		canvas.TextStyled(ic.BottomRightHint, rightRect, spec, core.TextRight, hintColor)
	}
}

// Handle forwards pointer, scroll, and keyboard events to the configured callbacks; implements [core.Component].
func (ic *InteractiveCanvas) Handle(event core.Event) bool {
	if !ic.Enabled() {
		return false
	}
	local := core.Vec2{X: event.X - ic.Bounds().X, Y: event.Y - ic.Bounds().Y}
	switch event.Type {
	case core.PointerDown:
		if ic.OnPointerDown != nil && ic.OnPointerDown(event, local) {
			return true
		}
		if ic.Bounds().Contains(event.X, event.Y) {
			return true
		}
	case core.PointerMove:
		if ic.OnPointerMove != nil && ic.OnPointerMove(event, local) {
			return true
		}
	case core.PointerUp:
		if ic.OnPointerUp != nil && ic.OnPointerUp(event, local) {
			return true
		}
	case core.PointerScroll:
		if ic.OnScroll != nil && ic.OnScroll(event, local) {
			return true
		}
	case core.KeyDown:
		if ic.OnKeyDown != nil && ic.OnKeyDown(event) {
			return true
		}
	case core.KeyUp:
		if ic.OnKeyUp != nil && ic.OnKeyUp(event) {
			return true
		}
	case core.FocusLost:
		if ic.OnPointerExit != nil {
			ic.OnPointerExit()
		}
	}
	return ic.State.Handle(event)
}
