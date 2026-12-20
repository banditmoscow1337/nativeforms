package demokit

import (
	"math"
	"strconv"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

// CustomCanvasWidget demonstrates raw Canvas drawing primitives (CommandQuad,
// CommandRoundedRect, RoundedBorder, CommandLine, CommandImage, PushClip/PopClip,
// Tessellate) and the ViewportCuller interface without per-frame allocations.
type CustomCanvasWidget struct {
	core.State
	icon        *core.ImageResource
	compact     bool
	phase       float32
	vertices    int
	cullCount   int
	sampleCmds  [2]core.DrawCommand
	sampleVerts []core.Vertex
	cachedPhase float32
	cachedCull  int
	cachedText  string
}

// NewCustomCanvasWidget creates a custom canvas showcase widget.
func NewCustomCanvasWidget(icon *core.ImageResource, compact bool) *CustomCanvasWidget {
	w := &CustomCanvasWidget{
		icon:        icon,
		compact:     compact,
		sampleVerts: make([]core.Vertex, 0, 64),
		cachedPhase: -1,
	}
	w.Init(w)
	if compact {
		w.SetPreferredSize(core.Vec2{X: 320, Y: 120})
		w.SetMinimumSize(core.Vec2{X: 200, Y: 110})
	} else {
		w.SetPreferredSize(core.Vec2{X: 360, Y: 130})
		w.SetMinimumSize(core.Vec2{X: 220, Y: 110})
		w.SetTooltip("Custom Canvas widget: Rect, RoundedRect, RoundedBorder, Line, Image, TextStyled, Clip, Tessellate & ViewportCuller")
	}
	return w
}

// Phase returns the current sine-wave phase in radians.
func (w *CustomCanvasWidget) Phase() float32 {
	return w.phase
}

// SetPhase updates the sine-wave phase in radians.
func (w *CustomCanvasWidget) SetPhase(phase float32) {
	w.phase = phase
}

// Cull implements core.ViewportCuller and tracks how many times the widget was culled.
func (w *CustomCanvasWidget) Cull(viewport core.Rect) bool {
	b := w.Bounds()
	outside := b.X+b.W <= viewport.X || b.X >= viewport.X+viewport.W ||
		b.Y+b.H <= viewport.Y || b.Y >= viewport.Y+viewport.H
	if outside {
		w.cullCount++
	}
	return outside
}

// Paint renders the custom canvas primitives without per-frame allocations.
func (w *CustomCanvasWidget) Paint(canvas *core.Canvas) {
	r := w.Bounds()
	if r.Empty() {
		return
	}
	theme := canvas.Theme()
	radius := w.CornerRadius()
	if radius <= 0 {
		radius = theme.CornerRadius
	}
	if !w.Frameless() {
		canvas.RoundedRect(r, radius, theme.PanelAlt)
		canvas.RoundedBorder(r, radius, 1, theme.Border)
	}

	inner := r.Inset(core.All(10))
	canvas.PushClip(inner)
	defer canvas.PopClip()

	badgeW := float32(148)
	badgeH := float32(36)
	badgeR := float32(10)
	fontSize := float32(14)
	waveOffsetX := float32(160)
	wavePadRight := float32(166)
	waveMidOffsetY := float32(24)
	waveAmp := float32(14)
	imgY := float32(46)
	imgSize := float32(48)
	infoX := float32(58)
	infoY := float32(48)
	infoPadRight := float32(60)
	infoH := float32(48)
	if w.compact {
		badgeW = 142
		badgeH = 32
		badgeR = 8
		fontSize = 13
		waveOffsetX = 150
		wavePadRight = 154
		waveMidOffsetY = 20
		waveAmp = 12
		imgY = 42
		imgSize = 44
		infoX = 54
		infoY = 44
		infoPadRight = 56
		infoH = 42
	}

	badgeRect := core.Rect{X: inner.X, Y: inner.Y, W: min(badgeW, inner.W), H: badgeH}
	canvas.RoundedRect(badgeRect, badgeR, theme.Accent.WithAlpha(0.25))
	canvas.RoundedBorder(badgeRect, badgeR, 1.5, theme.Accent)
	canvas.TextStyled("Canvas Primitives", badgeRect, font.Spec{Size: fontSize, Weight: 600}, core.TextCenter, theme.Text)

	waveLeft := inner.X + waveOffsetX
	waveWidth := max(40, inner.W-wavePadRight)
	midY := inner.Y + waveMidOffsetY
	prev := core.Vec2{X: waveLeft, Y: midY}
	const segments = 24
	for i := 1; i <= segments; i++ {
		t := float32(i) / float32(segments)
		x := waveLeft + t*waveWidth
		y := midY + float32(math.Sin(float64(t*6.28318+w.phase)))*waveAmp
		next := core.Vec2{X: x, Y: y}
		canvas.Line(prev, next, 2.0, theme.AccentHover)
		prev = next
	}

	if w.icon != nil {
		imgDest := core.Rect{X: inner.X, Y: inner.Y + imgY, W: imgSize, H: imgSize}
		canvas.Image(w.icon, imgDest, core.Rect{}, core.RGBA(255, 255, 255, 255), core.FilterBilinear)
	}

	w.sampleCmds[0] = core.DrawCommand{Kind: core.CommandRoundedRect, Rect: core.Rect{W: 32, H: 16}, Clip: core.Rect{W: 32, H: 16}, Radius: 4, Width: 1, Tint: theme.Accent}
	w.sampleCmds[1] = core.DrawCommand{Kind: core.CommandLine, From: core.Vec2{X: 0, Y: 0}, To: core.Vec2{X: 32, Y: 16}, Width: 2, Clip: core.Rect{W: 32, H: 16}, Tint: theme.Text}
	w.sampleVerts = core.Tessellate(w.sampleCmds[:], w.sampleVerts[:0])
	w.vertices = len(w.sampleVerts)

	if w.cachedText == "" || w.cachedPhase != w.phase || w.cachedCull != w.cullCount {
		w.cachedPhase = w.phase
		w.cachedCull = w.cullCount
		var buf [96]byte
		b := append(buf[:0], "Phase: "...)
		b = strconv.AppendFloat(b, float64(w.phase), 'f', 2, 32)
		if w.compact {
			b = append(b, " | Tess: "...)
			b = strconv.AppendInt(b, int64(w.vertices), 10)
			b = append(b, "v | Cull: "...)
		} else {
			b = append(b, " rad | Sample Tessellate: "...)
			b = strconv.AppendInt(b, int64(w.vertices), 10)
			b = append(b, " verts | Culled: "...)
		}
		b = strconv.AppendInt(b, int64(w.cullCount), 10)
		w.cachedText = string(b)
	}
	infoRect := core.Rect{X: inner.X + infoX, Y: inner.Y + infoY, W: max(0, inner.W-infoPadRight), H: infoH}
	canvas.Text(w.cachedText, infoRect, fontSize, core.TextLeft, theme.MutedText)
}

// DragCard is a draggable task card implementing core.DragSource.
type DragCard struct {
	core.State
	title   string
	compact bool
}

// NewDragCard creates a draggable task card widget.
func NewDragCard(title string, compact bool) *DragCard {
	c := &DragCard{title: title, compact: compact}
	c.Init(c)
	c.SetPreferredSize(c.baseSize())
	return c
}

func (c *DragCard) baseSize() core.Vec2 {
	if c.compact {
		return core.Vec2{X: 150, Y: 40}
	}
	return core.Vec2{X: 180, Y: 38}
}

// Measure returns the constrained size of the drag card.
func (c *DragCard) Measure(cons core.Constraints) core.Vec2 {
	return core.MeasureWithState(&c.State, c.baseSize(), cons)
}

// Paint renders the drag card.
func (c *DragCard) Paint(canvas *core.Canvas) {
	t := canvas.Theme()
	radius := float32(6)
	insetX := float32(10)
	fontSize := float32(13)
	if c.compact {
		radius = 8
		insetX = 8
		fontSize = 12
	}
	canvas.RoundedRect(c.Bounds(), radius, t.PanelAlt)
	canvas.RoundedBorder(c.Bounds(), radius, 1, t.Accent)
	canvas.TextStyled(c.title, c.Bounds().Inset(core.Symmetric(insetX, 4)), font.Spec{Size: fontSize, Weight: 600}, core.TextLeft, t.Text)
}

// DragPayloadAt creates the drag payload for this task card.
func (c *DragCard) DragPayloadAt(_ core.Vec2) *core.DragPayload {
	preview := ui.NewLabel(c.title)
	preview.Background = c.Theme().Accent.WithAlpha(0.25)
	preview.Padding = core.Symmetric(10, 6)
	return &core.DragPayload{
		Kind:    "task-card",
		Data:    c.title,
		Preview: preview,
	}
}

// DropSlot is a drop target implementing core.DropTarget for "task-card" payloads.
type DropSlot struct {
	core.State
	compact bool
	over    bool
	dropped string
	onDrop  func(title string)
}

// NewDropSlot creates a drop target slot widget.
func NewDropSlot(compact bool, onDrop func(title string)) *DropSlot {
	s := &DropSlot{compact: compact, onDrop: onDrop}
	s.Init(s)
	s.SetPreferredSize(s.baseSize())
	return s
}

func (s *DropSlot) baseSize() core.Vec2 {
	if s.compact {
		return core.Vec2{X: 150, Y: 40}
	}
	return core.Vec2{X: 200, Y: 38}
}

// Dropped returns the title of the most recently dropped task card, or "".
func (s *DropSlot) Dropped() string {
	return s.dropped
}

// Reset clears the dropped task title and repaints the slot.
func (s *DropSlot) Reset() {
	s.dropped = ""
	s.InvalidatePaint()
}

// Measure returns the constrained size of the drop slot.
func (s *DropSlot) Measure(cons core.Constraints) core.Vec2 {
	return core.MeasureWithState(&s.State, s.baseSize(), cons)
}

// Paint renders the drop slot.
func (s *DropSlot) Paint(canvas *core.Canvas) {
	t := canvas.Theme()
	bg := t.Control
	border := t.Border
	if s.over {
		bg = t.Accent.WithAlpha(0.2)
		border = t.Accent
	}
	radius := float32(6)
	insetX := float32(10)
	fontSize := float32(13)
	if s.compact {
		radius = 8
		insetX = 8
		fontSize = 12
	}
	canvas.RoundedRect(s.Bounds(), radius, bg)
	canvas.RoundedBorder(s.Bounds(), radius, 1, border)
	label := "Drop task here"
	if s.dropped != "" {
		label = "Scheduled: " + s.dropped
	}
	canvas.TextStyled(label, s.Bounds().Inset(core.Symmetric(insetX, 4)), font.Spec{Size: fontSize}, core.TextCenter, t.Text)
}

// CanDrop reports whether p is a "task-card" drag payload.
func (s *DropSlot) CanDrop(p *core.DragPayload, _ core.Vec2) bool {
	return p != nil && p.Kind == "task-card"
}

// OnDragOver highlights the slot while a valid payload hovers over it.
func (s *DropSlot) OnDragOver(_ *core.DragPayload, _ core.Vec2) {
	if !s.over {
		s.over = true
		s.InvalidatePaint()
	}
}

// OnDragLeave clears the hover highlight.
func (s *DropSlot) OnDragLeave() {
	if s.over {
		s.over = false
		s.InvalidatePaint()
	}
}

// OnDrop accepts a "task-card" string payload and invokes the onDrop callback.
func (s *DropSlot) OnDrop(p *core.DragPayload, _ core.Vec2) bool {
	s.over = false
	if title, ok := p.Data.(string); ok {
		s.dropped = title
		s.InvalidatePaint()
		if s.onDrop != nil {
			s.onDrop(title)
		}
		return true
	}
	return false
}

// NewSectionHeaderKey creates a bold, wrapping section header label bound to an i18n key.
func NewSectionHeaderKey(key string) *ui.Label {
	lbl := ui.NewLabelKey(key)
	lbl.Font = font.Spec{Size: 15, Weight: 700}
	lbl.Wrap = true
	return lbl
}

// NewFlexButtonKey creates a flex-expanding button bound to an i18n key.
// When compact is true, ui.NewCompactButton is used for narrow mobile rows.
func NewFlexButtonKey(key string, compact bool, onClick func()) *ui.Button {
	var btn *ui.Button
	if compact {
		btn = ui.NewCompactButton(key, onClick)
	} else {
		btn = ui.NewButton(key, onClick)
	}
	btn.SetTextKey(key)
	btn.UIState().SetFlex(1)
	return btn
}

// NewFlexButton creates a flex-expanding button with a static label.
// When compact is true, ui.NewCompactButton is used for narrow mobile rows.
func NewFlexButton(label string, compact bool, onClick func()) *ui.Button {
	var btn *ui.Button
	if compact {
		btn = ui.NewCompactButton(label, onClick)
	} else {
		btn = ui.NewButton(label, onClick)
	}
	btn.UIState().SetFlex(1)
	return btn
}
