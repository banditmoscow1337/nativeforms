package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// Collapsible is an expandable/collapsible container with a clickable header
// and chevron indicator.
type Collapsible struct {
	core.State
	Title        string
	Icon         *core.ImageResource
	Content      core.Component
	Expanded     bool
	HeaderHeight float32
	OnChange     func(bool)
}

// NewCollapsible creates a [Collapsible] section with title and body content.
func NewCollapsible(title string, content core.Component, expanded bool, onChange func(bool)) *Collapsible {
	c := &Collapsible{
		Title:        title,
		Content:      content,
		Expanded:     expanded,
		HeaderHeight: 36,
		OnChange:     onChange,
	}
	c.Init(c)
	c.SetFocusable(true)
	if content != nil {
		content.UIState().SetVisible(expanded)
		c.Add(content)
	}
	return c
}

func (c *Collapsible) headerH() float32 {
	if c.HeaderHeight > 0 {
		return c.HeaderHeight
	}
	return core.MaxFloat32(34, c.Theme().ControlHeight*0.9)
}

func (c *Collapsible) SetTitle(title string) {
	if c.Title == title {
		return
	}
	c.Title = title
	c.InvalidateLayout()
}

func (c *Collapsible) SetContent(content core.Component) {
	if core.SameComponent(c.Content, content) {
		return
	}
	if c.Content != nil {
		c.Remove(c.Content)
	}
	c.Content = content
	if content != nil {
		content.UIState().SetVisible(c.Expanded)
		c.Add(content)
	}
	c.InvalidateLayout()
}

func (c *Collapsible) SetExpanded(expanded bool) {
	if c.Expanded == expanded {
		return
	}
	c.Expanded = expanded
	if c.Content != nil {
		c.Content.UIState().SetVisible(expanded)
	}
	c.InvalidateLayout()
	if c.OnChange != nil {
		c.OnChange(expanded)
	}
}

func (c *Collapsible) Toggle() { c.SetExpanded(!c.Expanded) }

func (c *Collapsible) MeasureTextSize() core.Vec2 {
	theme := c.State.Theme()
	hdrH := c.headerH()
	hdrW := c.MeasureText(c.Title, font.Spec{Size: theme.FontSize, Weight: 600}).X + 44 + core.IconWidth(c.Icon)
	size := core.Vec2{X: core.MaxFloat32(140, hdrW), Y: hdrH}
	if c.Expanded && c.Content != nil && c.Content.UIState().Visible() {
		child := c.Content.Measure(core.Constraints{})
		size.X = core.MaxFloat32(size.X, child.X+16)
		size.Y += child.Y + 12
	}
	return size
}

func (c *Collapsible) Measure(constraints core.Constraints) core.Vec2 {
	theme := c.State.Theme()
	hdrH := c.headerH()
	hdrW := c.MeasureText(c.Title, font.Spec{Size: theme.FontSize, Weight: 600}).X + 44 + core.IconWidth(c.Icon)
	size := core.Vec2{X: core.MaxFloat32(140, hdrW), Y: hdrH}
	if c.Expanded && c.Content != nil && c.Content.UIState().Visible() {
		innerMax := core.Vec2{X: core.MaxFloat32(0, constraints.Max.X-16), Y: core.MaxFloat32(0, constraints.Max.Y-hdrH-12)}
		child := c.Content.Measure(core.Constraints{Max: innerMax, BoundedX: constraints.HasMaxX(), BoundedY: constraints.HasMaxY()})
		size.X = core.MaxFloat32(size.X, child.X+16)
		size.Y += child.Y + 12
	}
	return core.MeasureWithState(&c.State, size, constraints)
}

func (c *Collapsible) Arrange(r core.Rect) {
	c.SetBounds(r)
	hdrH := c.headerH()
	if c.Expanded && c.Content != nil && c.Content.UIState().Visible() {
		body := core.Rect{
			X: r.X + 8,
			Y: r.Y + hdrH + 6,
			W: core.MaxFloat32(0, r.W-16),
			H: core.MaxFloat32(0, r.H-hdrH-12),
		}
		c.Content.Arrange(body)
	}
}

func (c *Collapsible) Paint(canvas *core.Canvas) {
	if c.Bounds().Empty() {
		return
	}
	radius := c.EffectiveCornerRadius(canvas.Theme())
	hdrH := core.MinFloat32(c.Bounds().H, c.headerH())
	hdrRect := core.Rect{X: c.Bounds().X, Y: c.Bounds().Y, W: c.Bounds().W, H: hdrH}
	if !c.Frameless() {
		if c.Expanded {
			canvas.RoundedRect(c.Bounds(), radius, canvas.Theme().PanelAlt)
		}
		hdrBg := canvas.Theme().Header
		if c.Hovered() && c.Enabled() {
			hdrBg = canvas.Theme().ControlHover
		}
		canvas.RoundedRect(hdrRect, radius, hdrBg)
		border := canvas.Theme().Border
		if c.Focused() {
			border = canvas.Theme().Accent
		}
		canvas.RoundedBorder(c.Bounds(), radius, 1, border)
	}
	chevronRect := core.Rect{X: hdrRect.X + 8, Y: hdrRect.Y, W: 18, H: hdrRect.H}
	core.PaintChevron(canvas, chevronRect, c.Expanded, canvas.Theme().Text)
	labelRect := core.Rect{X: hdrRect.X + 30, Y: hdrRect.Y, W: core.MaxFloat32(0, hdrRect.W-38), H: hdrRect.H}
	core.PaintIconLabel(canvas, c.Icon, c.Title, labelRect, c.Icon != nil, canvas.Theme().Text, enabledOpacity(c.Enabled()))
}

func (c *Collapsible) Handle(event core.Event) bool {
	if !c.Enabled() {
		return false
	}
	inHeader := c.Bounds().Contains(event.X, event.Y) && event.Y < c.Bounds().Y+c.headerH()
	switch event.Type {
	case core.PointerDown:
		if event.Button == core.MouseLeft && inHeader {
			return true
		}
	case core.PointerUp:
		if event.Button == core.MouseLeft && c.Pressed() && inHeader {
			c.Toggle()
			return true
		}
	case core.KeyDown:
		if !event.Repeat {
			switch event.Key {
			case core.KeyEnter, core.KeySpace:
				c.Toggle()
				return true
			case core.KeyRightArrow:
				c.SetExpanded(true)
				return true
			case core.KeyLeftArrow:
				c.SetExpanded(false)
				return true
			}
		}
	}
	return c.State.Handle(event)
}

// Accordion coordinates a stack of Collapsible sections. When SingleOpen is
// true, expanding one section automatically collapses all other sections.
type Accordion struct {
	core.State
	Sections   []*Collapsible
	SingleOpen bool
	Gap        float32
	OnChange   func(index int, expanded bool)
	updating   bool
}

// NewAccordion creates an [Accordion] managing collapsible sections.
func NewAccordion(singleOpen bool, sections ...*Collapsible) *Accordion {
	acc := &Accordion{
		SingleOpen: singleOpen,
		Gap:        6,
	}
	acc.Init(acc)
	for _, sec := range sections {
		acc.AddSection(sec)
	}
	return acc
}

func (acc *Accordion) AddSection(sec *Collapsible) {
	if sec == nil {
		return
	}
	idx := len(acc.Sections)
	if acc.SingleOpen && sec.Expanded {
		for _, existing := range acc.Sections {
			if existing.Expanded {
				sec.SetExpanded(false)
				break
			}
		}
	}
	origOnChange := sec.OnChange
	sec.OnChange = func(expanded bool) {
		if origOnChange != nil {
			origOnChange(expanded)
		}
		if acc.updating {
			return
		}
		if acc.SingleOpen && expanded {
			acc.updating = true
			for i, other := range acc.Sections {
				if i != idx && other.Expanded {
					other.SetExpanded(false)
				}
			}
			acc.updating = false
		}
		if acc.OnChange != nil {
			acc.OnChange(idx, expanded)
		}
	}
	acc.Sections = append(acc.Sections, sec)
	acc.Add(sec)
}

func (acc *Accordion) ExpandSection(index int, expanded bool) {
	if index < 0 || index >= len(acc.Sections) {
		return
	}
	acc.Sections[index].SetExpanded(expanded)
}

func (acc *Accordion) Measure(constraints core.Constraints) core.Vec2 {
	total := core.Vec2{}
	vis := 0
	for _, sec := range acc.Sections {
		if sec == nil || !sec.UIState().Visible() {
			continue
		}
		sz := sec.Measure(core.Constraints{Max: core.Vec2{X: constraints.Max.X}, BoundedX: constraints.HasMaxX()})
		total.X = core.MaxFloat32(total.X, sz.X)
		total.Y += sz.Y
		vis++
	}
	if vis > 1 {
		total.Y += acc.Gap * float32(vis-1)
	}
	return core.MeasureWithState(&acc.State, total, constraints)
}

func (acc *Accordion) Arrange(r core.Rect) {
	acc.SetBounds(r)
	y := r.Y
	for _, sec := range acc.Sections {
		if sec == nil || !sec.UIState().Visible() {
			continue
		}
		sz := sec.Measure(core.Constraints{Max: core.Vec2{X: r.W}, BoundedX: true})
		sec.Arrange(core.Rect{X: r.X, Y: y, W: r.W, H: sz.Y})
		y += sz.Y + acc.Gap
	}
}

func (acc *Accordion) Paint(*core.Canvas) {}
