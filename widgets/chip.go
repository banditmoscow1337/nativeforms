package widgets

import (
	"strconv"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
)

// Chip is an interactive pill-shaped capsule displaying an optional icon/prefix,
// text label, optional count, selected state, click action, and optional dismiss
// ("×") button.
type Chip struct {
	core.State
	Icon       string
	Text       string
	Count      int
	ShowCount  bool
	Selected   bool
	Color      core.Color
	Background core.Color
	Border     core.Color
	FontSize   float32
	OnClick    func()
	OnDismiss  func()

	dismissPressed bool
	dismissHovered bool
}

// NewChip creates an interactive [Chip] with text and optional click callback.
func NewChip(text string, onClick func()) *Chip {
	c := &Chip{
		Text:    text,
		OnClick: onClick,
	}
	c.Init(c)
	c.SetFocusable(true)
	c.SetAutoSize(true)
	return c
}

// SetIcon sets the optional leading icon/prefix string and invalidates layout.
func (c *Chip) SetIcon(icon string) {
	if c.Icon == icon {
		return
	}
	c.Icon = icon
	c.InvalidateLayout()
}

// SetText updates the chip label and invalidates layout.
func (c *Chip) SetText(text string) {
	if c.Text == text {
		return
	}
	c.Text = text
	c.InvalidateLayout()
}

// SetCount sets the numeric count badge value and invalidates layout.
func (c *Chip) SetCount(count int) {
	if c.Count == count {
		return
	}
	c.Count = count
	c.InvalidateLayout()
}

// SetShowCount controls whether a zero count is displayed and invalidates layout.
func (c *Chip) SetShowCount(show bool) {
	if c.ShowCount == show {
		return
	}
	c.ShowCount = show
	c.InvalidateLayout()
}

// SetSelected updates the chip's selected state and invalidates paint.
func (c *Chip) SetSelected(selected bool) {
	if c.Selected == selected {
		return
	}
	c.Selected = selected
	c.InvalidatePaint()
}

// SetOnDismiss sets or clears the dismiss callback and invalidates layout or paint.
func (c *Chip) SetOnDismiss(onDismiss func()) {
	had := c.OnDismiss != nil
	c.OnDismiss = onDismiss
	if had != (onDismiss != nil) {
		c.InvalidateLayout()
	} else {
		c.InvalidatePaint()
	}
}

func (c *Chip) fontSpec() font.Spec {
	size := c.FontSize
	if size <= 0 {
		size = core.MaxFloat32(12, c.Theme().FontSize*0.92)
	}
	weight := 500
	if c.Selected {
		weight = 600
	}
	return font.Spec{Size: size, Weight: weight}
}

func (c *Chip) displayLabel() string {
	var out string
	if c.Icon != "" {
		out = c.Icon
	}
	if c.Text != "" {
		if out != "" {
			out += " "
		}
		out += c.Text
	}
	if c.ShowCount || c.Count > 0 {
		if out != "" {
			out += " "
		}
		out += "(" + strconv.Itoa(c.Count) + ")"
	}
	return out
}

func (c *Chip) dismissRect() core.Rect {
	if c.OnDismiss == nil || c.Bounds().Empty() {
		return core.Rect{}
	}
	b := c.Bounds()
	size := core.MinFloat32(b.H-6, 20)
	if size < 14 {
		size = core.MinFloat32(b.H, 14)
	}
	return core.Rect{
		X: b.X + b.W - size - 5,
		Y: b.Y + (b.H-size)*0.5,
		W: size,
		H: size,
	}
}

// MeasureTextSize returns the intrinsic capsule size for the chip label and optional dismiss button; implements [core.TextSizeMeasurer].
func (c *Chip) MeasureTextSize() core.Vec2 {
	spec := c.fontSpec()
	label := c.displayLabel()
	sz := c.MeasureText(label, spec)
	h := core.MaxFloat32(28, sz.Y+10)
	w := sz.X + 20
	if c.OnDismiss != nil {
		w += 20
	}
	return core.Vec2{X: core.MaxFloat32(h, w), Y: h}
}

// Measure computes the chip size under constraints; implements [core.Component].
func (c *Chip) Measure(constraints core.Constraints) core.Vec2 {
	return core.MeasureWithState(&c.State, c.MeasureTextSize(), constraints)
}

// Paint draws the chip capsule, label, and optional dismiss button; implements [core.Component].
func (c *Chip) Paint(canvas *core.Canvas) {
	if c.Bounds().Empty() {
		return
	}
	theme := canvas.Theme()
	bg, border := controlColors(&c.State, theme)
	fg := theme.Text
	if c.Selected {
		bg = theme.Accent.WithAlpha(0.22)
		border = theme.Accent
		if c.Pressed() {
			bg = theme.Accent.WithAlpha(0.32)
		} else if c.Hovered() {
			bg = theme.Accent.WithAlpha(0.28)
		}
	}
	if c.Background.A > 0 {
		bg = c.Background
	}
	if c.Border.A > 0 {
		border = c.Border
	}
	if c.Color.A > 0 {
		fg = c.Color
	}
	if !c.Enabled() {
		fg = theme.Disabled
	}

	radius := c.Bounds().H * 0.5
	if c.CornerRadius() > 0 {
		radius = c.CornerRadius()
	}
	if !c.Frameless() {
		if bg.A > 0 {
			canvas.RoundedRect(c.Bounds(), radius, bg)
		}
		if border.A > 0 {
			canvas.RoundedBorder(c.Bounds(), radius, 1, border)
		}
	}

	leftPad := float32(10)
	rightPad := float32(10)
	dRect := c.dismissRect()
	if !dRect.Empty() {
		rightPad = dRect.W + 9
	}
	textRect := core.Rect{
		X: c.Bounds().X + leftPad,
		Y: c.Bounds().Y,
		W: core.MaxFloat32(0, c.Bounds().W-leftPad-rightPad),
		H: c.Bounds().H,
	}
	if label := c.displayLabel(); label != "" {
		canvas.TextStyled(label, textRect, c.fontSpec(), core.TextCenter, fg)
	}
	if !dRect.Empty() {
		if c.dismissPressed {
			canvas.RoundedRect(dRect, dRect.H*0.5, theme.ControlPressed)
		} else if c.dismissHovered {
			canvas.RoundedRect(dRect, dRect.H*0.5, theme.ControlHover)
		}
		dismissColor := fg.WithAlpha(0.8)
		canvas.TextStyled("×", dRect, font.Spec{Size: c.fontSpec().Size, Weight: 600}, core.TextCenter, dismissColor)
	}
}

// Handle processes pointer and keyboard click and dismiss interactions; implements [core.Component].
func (c *Chip) Handle(event core.Event) bool {
	if !c.Enabled() {
		return false
	}
	switch event.Type {
	case core.PointerMove:
		if c.OnDismiss != nil {
			hov := c.dismissRect().Contains(event.X, event.Y)
			if hov != c.dismissHovered {
				c.dismissHovered = hov
				c.InvalidatePaint()
			}
		}
		return false
	case core.PointerDown:
		if event.Button == core.MouseLeft {
			if c.OnDismiss != nil && c.dismissRect().Contains(event.X, event.Y) {
				c.dismissPressed = true
				c.InvalidatePaint()
				return true
			}
			return true
		}
	case core.PointerUp:
		if event.Button == core.MouseLeft {
			if c.dismissPressed {
				c.dismissPressed = false
				c.InvalidatePaint()
				if c.OnDismiss != nil && c.dismissRect().Contains(event.X, event.Y) {
					c.OnDismiss()
				}
				return true
			}
			if c.Pressed() && c.HitContains(event.X, event.Y) {
				if c.OnClick != nil {
					c.OnClick()
				}
				return true
			}
		}
	case core.PointerCancel:
		if c.dismissPressed || c.dismissHovered {
			c.dismissPressed = false
			c.dismissHovered = false
			c.InvalidatePaint()
		}
		return false
	case core.KeyDown:
		if !event.Repeat {
			switch event.Key {
			case core.KeyEnter, core.KeySpace:
				if c.OnClick != nil {
					c.OnClick()
				}
				return true
			case core.KeyBackspace, core.KeyDelete:
				if c.OnDismiss != nil {
					c.OnDismiss()
					return true
				}
			}
		}
	}
	return c.State.Handle(event)
}
