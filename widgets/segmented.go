package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// SegmentedControl renders a horizontal pill/button group for selecting one of
// several mutually exclusive options.
type SegmentedControl struct {
	core.State
	Options    []RadioOption
	SelectedID string
	OnChange   func(string)
	hoveredIdx int
}

// NewSegmentedControl creates a [SegmentedControl] with selectable segments.
func NewSegmentedControl(options []RadioOption, selected string, onChange func(string)) *SegmentedControl {
	sc := &SegmentedControl{
		Options:    append([]RadioOption(nil), options...),
		SelectedID: selected,
		OnChange:   onChange,
		hoveredIdx: -1,
	}
	sc.Init(sc)
	sc.SetFocusable(true)
	sc.SetClip(true)
	if sc.SelectedID == "" && len(sc.Options) > 0 {
		sc.SelectedID = sc.Options[0].ID
	}
	return sc
}

// SetOptions replaces the segment options and invalidates layout.
func (sc *SegmentedControl) SetOptions(options []RadioOption) {
	sc.Options = append(sc.Options[:0], options...)
	sc.hoveredIdx = -1
	sc.InvalidateLayout()
}

// SetSelected selects the segment matching id, invalidates paint, and invokes [SegmentedControl.OnChange].
func (sc *SegmentedControl) SetSelected(id string) {
	if selectRadioOption(sc.Options, &sc.SelectedID, id) {
		sc.InvalidatePaint()
		if sc.OnChange != nil {
			sc.OnChange(id)
		}
	}
}

// SelectedIndex returns the zero-based index of [SegmentedControl.SelectedID], or -1 if none matches.
func (sc *SegmentedControl) SelectedIndex() int {
	for i, opt := range sc.Options {
		if opt.ID == sc.SelectedID {
			return i
		}
	}
	return -1
}

// MeasureTextSize returns the intrinsic size for all segments; implements [core.TextSizeMeasurer].
func (sc *SegmentedControl) MeasureTextSize() core.Vec2 {
	theme := sc.State.Theme()
	spec := font.Spec{Size: theme.FontSize}
	totalW := float32(8)
	maxSegW := float32(48)
	for _, opt := range sc.Options {
		w := sc.MeasureText(opt.Label, spec).X + 24 + core.IconWidth(opt.Icon)
		maxSegW = core.MaxFloat32(maxSegW, w)
	}
	if len(sc.Options) > 0 {
		totalW += maxSegW * float32(len(sc.Options))
	}
	return core.Vec2{X: core.MaxFloat32(96, totalW), Y: theme.ControlHeight}
}

// Measure computes the segmented control size under constraints; implements [core.Component].
func (sc *SegmentedControl) Measure(constraints core.Constraints) core.Vec2 {
	return core.MeasureWithState(&sc.State, sc.MeasureTextSize(), constraints)
}

// Paint draws the segment pills, dividers, icons, and labels; implements [core.Component].
func (sc *SegmentedControl) Paint(canvas *core.Canvas) {
	if sc.Bounds().Empty() {
		return
	}
	radius := sc.EffectiveCornerRadius(canvas.Theme())
	if !sc.Frameless() {
		bg := canvas.Theme().PanelAlt
		if !sc.Enabled() {
			bg = canvas.Theme().Disabled
		}
		canvas.RoundedRect(sc.Bounds(), radius, bg)
	}
	n := len(sc.Options)
	if n == 0 {
		return
	}
	inner := sc.Bounds().Inset(core.All(3))
	segW := inner.W / float32(n)
	segR := core.MaxFloat32(0, radius-2)
	for i, opt := range sc.Options {
		segRect := core.Rect{X: inner.X + float32(i)*segW, Y: inner.Y, W: segW, H: inner.H}
		selected := opt.ID == sc.SelectedID
		if selected {
			canvas.RoundedRect(segRect, segR, canvas.Theme().Accent)
		} else if i == sc.hoveredIdx && sc.Hovered() && sc.Enabled() {
			canvas.RoundedRect(segRect, segR, canvas.Theme().ControlHover)
		}
		if i > 0 && !selected && sc.Options[i-1].ID != sc.SelectedID {
			canvas.Line(core.Vec2{X: segRect.X, Y: segRect.Y + 5}, core.Vec2{X: segRect.X, Y: segRect.Y + segRect.H - 5}, 1, canvas.Theme().Border)
		}
		color := canvas.Theme().Text
		if !sc.Enabled() {
			color = canvas.Theme().MutedText
		} else if selected {
			color = contrastTextOnColor(canvas.Theme().Accent)
		}
		if opt.Icon == nil {
			canvas.Text(opt.Label, segRect.Inset(core.Symmetric(6, 0)), canvas.Theme().FontSize, core.TextCenter, color)
		} else {
			canvas.PushClip(segRect)
			tw := sc.TextWidth(opt.Label, font.Spec{Size: canvas.Theme().FontSize})
			gap := float32(0)
			if opt.Label != "" {
				gap = core.IconGap
			}
			groupW := core.IconSize + gap + tw
			start := segRect.X + core.MaxFloat32(4, (segRect.W-groupW)*0.5)
			core.PaintIcon(canvas, opt.Icon, core.Rect{X: start, Y: segRect.Y + (segRect.H-core.IconSize)*0.5, W: core.IconSize, H: core.IconSize}, enabledOpacity(sc.Enabled()))
			if opt.Label != "" {
				canvas.Text(opt.Label, core.Rect{X: start + core.IconSize + gap, Y: segRect.Y, W: core.MaxFloat32(0, segRect.X+segRect.W-start-core.IconSize-gap), H: segRect.H}, canvas.Theme().FontSize, core.TextLeft, color)
			}
			canvas.PopClip()
		}
	}
	if !sc.Frameless() {
		border := canvas.Theme().Border
		if sc.Focused() {
			border = canvas.Theme().Accent
		}
		canvas.RoundedBorder(sc.Bounds(), radius, 1, border)
	}
}

func (sc *SegmentedControl) indexAt(x, y float32) int {
	if !sc.Bounds().Contains(x, y) || len(sc.Options) == 0 {
		return -1
	}
	segW := core.MaxFloat32(1, sc.Bounds().W/float32(len(sc.Options)))
	idx := int((x - sc.Bounds().X) / segW)
	return min(max(0, idx), len(sc.Options)-1)
}

// Handle processes pointer clicks and arrow/Home/End segment navigation; implements [core.Component].
func (sc *SegmentedControl) Handle(event core.Event) bool {
	if !sc.Enabled() || len(sc.Options) == 0 {
		return false
	}
	switch event.Type {
	case core.PointerMove:
		idx := sc.indexAt(event.X, event.Y)
		if idx != sc.hoveredIdx {
			sc.hoveredIdx = idx
			sc.InvalidatePaint()
		}
		return true
	case core.PointerDown:
		return event.Button == core.MouseLeft && sc.Bounds().Contains(event.X, event.Y)
	case core.PointerUp:
		if event.Button == core.MouseLeft && sc.Pressed() && sc.Bounds().Contains(event.X, event.Y) {
			if idx := sc.indexAt(event.X, event.Y); idx >= 0 {
				sc.SetSelected(sc.Options[idx].ID)
				return true
			}
		}
	case core.KeyDown:
		cur := max(0, sc.SelectedIndex())
		switch event.Key {
		case core.KeyRightArrow, core.KeyDownArrow:
			sc.SetSelected(sc.Options[(cur+1)%len(sc.Options)].ID)
			return true
		case core.KeyLeftArrow, core.KeyUpArrow:
			sc.SetSelected(sc.Options[(cur-1+len(sc.Options))%len(sc.Options)].ID)
			return true
		case core.KeyHome:
			sc.SetSelected(sc.Options[0].ID)
			return true
		case core.KeyEnd:
			sc.SetSelected(sc.Options[len(sc.Options)-1].ID)
			return true
		}
	}
	return sc.State.Handle(event)
}

// Separator draws a horizontal or vertical dividing line with an optional
// section label.
type Separator struct {
	core.State
	Direction core.Direction
	Text      string
	Color     core.Color
	Thickness float32
}

// NewSeparator creates a horizontal or vertical [Separator] rule.
func NewSeparator(direction ...core.Direction) *Separator {
	dir := core.Horizontal
	if len(direction) > 0 && direction[0] == core.Vertical {
		dir = core.Vertical
	}
	sep := &Separator{Direction: dir, Thickness: 1}
	sep.Init(sep)
	return sep
}

// NewLabeledSeparator creates a horizontal [Separator] displaying text.
func NewLabeledSeparator(text string) *Separator {
	sep := NewSeparator(core.Horizontal)
	sep.Text = text
	return sep
}

// SetText updates the optional separator label and invalidates layout.
func (sep *Separator) SetText(text string) {
	if sep.Text == text {
		return
	}
	sep.Text = text
	sep.InvalidateLayout()
}

// MeasureTextSize returns the intrinsic separator size for its orientation and label; implements [core.TextSizeMeasurer].
func (sep *Separator) MeasureTextSize() core.Vec2 {
	thick := core.MaxFloat32(1, sep.Thickness)
	if sep.Direction == core.Vertical {
		return core.Vec2{X: core.MaxFloat32(8, thick+6), Y: 24}
	}
	if sep.Text == "" {
		return core.Vec2{X: 32, Y: core.MaxFloat32(10, thick+8)}
	}
	theme := sep.State.Theme()
	sz := sep.MeasureText(sep.Text, font.Spec{Size: theme.FontSize * 0.85, Weight: 600})
	return core.Vec2{X: sz.X + 48, Y: core.MaxFloat32(20, sz.Y+6)}
}

// Measure computes the separator size under constraints; implements [core.Component].
func (sep *Separator) Measure(constraints core.Constraints) core.Vec2 {
	return core.MeasureWithState(&sep.State, sep.MeasureTextSize(), constraints)
}

// Paint draws the dividing line and optional centered label; implements [core.Component].
func (sep *Separator) Paint(canvas *core.Canvas) {
	if sep.Bounds().Empty() {
		return
	}
	lineColor := sep.Color
	if lineColor.A <= 0 {
		lineColor = canvas.Theme().Border
	}
	thick := core.MaxFloat32(1, sep.Thickness)
	if sep.Direction == core.Vertical {
		midX := sep.Bounds().X + sep.Bounds().W*0.5
		canvas.Line(core.Vec2{X: midX, Y: sep.Bounds().Y + 2}, core.Vec2{X: midX, Y: sep.Bounds().Y + sep.Bounds().H - 2}, thick, lineColor)
		return
	}
	midY := sep.Bounds().Y + sep.Bounds().H*0.5
	if sep.Text == "" {
		canvas.Line(core.Vec2{X: sep.Bounds().X, Y: midY}, core.Vec2{X: sep.Bounds().X + sep.Bounds().W, Y: midY}, thick, lineColor)
		return
	}
	spec := font.Spec{Size: canvas.Theme().FontSize * 0.85, Weight: 600}
	tw := sep.TextWidth(sep.Text, spec) + 16
	leftW := core.MaxFloat32(8, (sep.Bounds().W-tw)*0.5)
	if leftW > 2 {
		canvas.Line(core.Vec2{X: sep.Bounds().X, Y: midY}, core.Vec2{X: sep.Bounds().X + leftW - 4, Y: midY}, thick, lineColor)
	}
	rightX := sep.Bounds().X + leftW + tw
	if rightX+4 < sep.Bounds().X+sep.Bounds().W {
		canvas.Line(core.Vec2{X: rightX + 4, Y: midY}, core.Vec2{X: sep.Bounds().X + sep.Bounds().W, Y: midY}, thick, lineColor)
	}
	textRect := core.Rect{X: sep.Bounds().X + leftW, Y: sep.Bounds().Y, W: core.MinFloat32(tw, sep.Bounds().W), H: sep.Bounds().H}
	canvas.TextStyled(sep.Text, textRect, spec, core.TextCenter, canvas.Theme().MutedText)
}
