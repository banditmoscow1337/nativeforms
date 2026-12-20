package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// ToolbarItem describes an action button, toggle button, separator, or flexible
// spacer inside a Toolbar.
type ToolbarItem struct {
	ID         string
	Label      string
	LabelKey   string
	Tooltip    string
	TooltipKey string
	Icon       *core.ImageResource
	Separator  bool
	Spacer     bool
	Toggle     bool
	Active     bool
	Disabled   bool
	Action     func()
	OnToggle   func(bool)
}

// Toolbar renders a horizontal action bar with compact icon/text buttons,
// toggle buttons, separators, and spacers.
type Toolbar struct {
	core.State
	Items      []ToolbarItem
	Height     float32
	hoveredIdx int
	pressedIdx int
}

// NewToolbar creates a [Toolbar] containing the supplied items.
func NewToolbar(items ...ToolbarItem) *Toolbar {
	tb := &Toolbar{
		Items:      append([]ToolbarItem(nil), items...),
		Height:     38,
		hoveredIdx: -1,
		pressedIdx: -1,
	}
	tb.Init(tb)
	tb.SetFocusable(true)
	tb.SetClip(true)
	tb.SetMinimumSize(core.Vec2{Y: 38})
	tb.SetFlexShrink(0)
	return tb
}

func (tb *Toolbar) barHeight() float32 {
	if tb.Height > 0 {
		return tb.Height
	}
	return 38
}

// SetItems replaces the toolbar items and invalidates layout.
func (tb *Toolbar) SetItems(items []ToolbarItem) {
	tb.Items = append(tb.Items[:0], items...)
	tb.hoveredIdx, tb.pressedIdx = -1, -1
	tb.InvalidateLayout()
}

// AddItem appends item to the toolbar and invalidates layout.
func (tb *Toolbar) AddItem(item ToolbarItem) {
	tb.Items = append(tb.Items, item)
	tb.InvalidateLayout()
}

// SetItemActive sets the active/toggled state of the item matching id, returning true if changed.
func (tb *Toolbar) SetItemActive(id string, active bool) bool {
	for i := range tb.Items {
		if tb.Items[i].ID == id {
			if tb.Items[i].Active == active {
				return false
			}
			tb.Items[i].Active = active
			tb.InvalidatePaint()
			return true
		}
	}
	return false
}

// SetItemDisabled enables or disables the item matching id, returning true if changed.
func (tb *Toolbar) SetItemDisabled(id string, disabled bool) bool {
	for i := range tb.Items {
		if tb.Items[i].ID == id {
			if tb.Items[i].Disabled == disabled {
				return false
			}
			tb.Items[i].Disabled = disabled
			tb.InvalidatePaint()
			return true
		}
	}
	return false
}

func (tb *Toolbar) itemWidth(item ToolbarItem) float32 {
	if item.Separator {
		return 10
	}
	if item.Spacer {
		return 16
	}
	fontSize := tb.Theme().FontSize * 0.9
	tw := float32(0)
	if item.Label != "" {
		tw = tb.TextWidth(item.Label, font.Spec{Size: fontSize})
	}
	iw := float32(0)
	if item.Icon != nil {
		iw = core.IconSize
		if item.Label != "" {
			iw += core.IconGap
		}
	}
	return core.MaxFloat32(32, tw+iw+18)
}

// Measure computes the toolbar size from its items under constraints; implements [core.Component].
func (tb *Toolbar) Measure(constraints core.Constraints) core.Vec2 {
	h := tb.barHeight()
	if tb.MinimumSize().Y < h {
		tb.SetMinimumSize(core.Vec2{X: tb.MinimumSize().X, Y: h})
	}
	w := float32(12)
	for _, item := range tb.Items {
		w += tb.itemWidth(item) + 4
	}
	return core.MeasureWithState(&tb.State, core.Vec2{X: w, Y: h}, constraints)
}

func (tb *Toolbar) itemRectAt(index int) core.Rect {
	if index < 0 || index >= len(tb.Items) {
		return core.Rect{}
	}
	spacers := 0
	fixedW := float32(12)
	for _, item := range tb.Items {
		if item.Spacer {
			spacers++
		} else {
			fixedW += tb.itemWidth(item) + 4
		}
	}
	spacerW := float32(16)
	if spacers > 0 && tb.Bounds().W > fixedW {
		spacerW = (tb.Bounds().W - fixedW) / float32(spacers)
	}
	curX := tb.Bounds().X + 6
	for i, item := range tb.Items {
		w := tb.itemWidth(item)
		if item.Spacer {
			w = spacerW
		}
		if i == index {
			return core.Rect{X: curX, Y: tb.Bounds().Y + 4, W: w, H: core.MaxFloat32(0, tb.Bounds().H-8)}
		}
		curX += w + 4
	}
	return core.Rect{}
}

func (tb *Toolbar) indexAt(x, y float32) int {
	if !tb.Bounds().Contains(x, y) {
		return -1
	}
	for i, item := range tb.Items {
		if item.Separator || item.Spacer {
			continue
		}
		if tb.itemRectAt(i).Contains(x, y) {
			return i
		}
	}
	return -1
}

func (tb *Toolbar) activateIndex(index int) bool {
	if index < 0 || index >= len(tb.Items) {
		return false
	}
	item := &tb.Items[index]
	if item.Disabled || item.Separator || item.Spacer {
		return false
	}
	if item.Toggle {
		item.Active = !item.Active
		tb.InvalidatePaint()
		if item.OnToggle != nil {
			item.OnToggle(item.Active)
		}
	}
	if item.Action != nil {
		item.Action()
	}
	return true
}

// Paint draws the toolbar background, separators, icons, and buttons; implements [core.Component].
func (tb *Toolbar) Paint(canvas *core.Canvas) {
	if tb.Bounds().Empty() {
		return
	}
	radius := tb.EffectiveCornerRadius(canvas.Theme())
	if !tb.Frameless() {
		canvas.RoundedRect(tb.Bounds(), radius, canvas.Theme().Header)
		canvas.RoundedBorder(tb.Bounds(), radius, 1, canvas.Theme().Border)
	}
	fontSize := canvas.Theme().FontSize * 0.9
	btnRadius := core.MaxFloat32(4, radius-2)
	for i, item := range tb.Items {
		r := tb.itemRectAt(i)
		if item.Spacer {
			continue
		}
		if item.Separator {
			midX := r.X + r.W*0.5
			canvas.Line(core.Vec2{X: midX, Y: r.Y + 3}, core.Vec2{X: midX, Y: r.Y + r.H - 3}, 1, canvas.Theme().Border)
			continue
		}
		if !item.Disabled {
			if i == tb.pressedIdx && tb.Pressed() {
				canvas.RoundedRect(r, btnRadius, canvas.Theme().ControlPressed)
			} else if item.Active {
				canvas.RoundedRect(r, btnRadius, canvas.Theme().Selection)
				canvas.RoundedBorder(r, btnRadius, 1, canvas.Theme().Accent)
			} else if i == tb.hoveredIdx && tb.Hovered() {
				canvas.RoundedRect(r, btnRadius, canvas.Theme().ControlHover)
			}
		}
		color := canvas.Theme().Text
		if item.Disabled {
			color = canvas.Theme().Disabled
		} else if item.Active {
			color = canvas.Theme().AccentHover
		}
		inner := r.Inset(core.Symmetric(8, 0))
		if item.Icon != nil && item.Label == "" {
			core.PaintIcon(canvas, item.Icon, core.Rect{X: r.X + (r.W-core.IconSize)*0.5, Y: r.Y + (r.H-core.IconSize)*0.5, W: core.IconSize, H: core.IconSize}, enabledOpacity(!item.Disabled))
		} else if item.Icon != nil {
			core.PaintIconLabel(canvas, item.Icon, item.Label, inner, true, color, enabledOpacity(!item.Disabled))
		} else {
			canvas.TextStyled(item.Label, inner, font.Spec{Size: fontSize, Weight: 500}, core.TextCenter, color)
		}
	}
}

// Handle processes pointer clicks, hover tooltips, and keyboard activation; implements [core.Component].
func (tb *Toolbar) Handle(event core.Event) bool {
	if !tb.Enabled() {
		return false
	}
	switch event.Type {
	case core.PointerMove:
		idx := tb.indexAt(event.X, event.Y)
		if idx != tb.hoveredIdx {
			tb.hoveredIdx = idx
			if idx >= 0 && tb.Items[idx].Tooltip != "" {
				tb.SetTooltip(tb.Items[idx].Tooltip)
			}
			tb.InvalidatePaint()
		}
		return idx >= 0
	case core.PointerDown:
		if event.Button == core.MouseLeft {
			idx := tb.indexAt(event.X, event.Y)
			if idx >= 0 && !tb.Items[idx].Disabled {
				tb.pressedIdx = idx
				tb.InvalidatePaint()
				return true
			}
		}
	case core.PointerUp:
		if event.Button == core.MouseLeft && tb.pressedIdx >= 0 {
			pressed := tb.pressedIdx
			tb.pressedIdx = -1
			tb.InvalidatePaint()
			if tb.indexAt(event.X, event.Y) == pressed {
				return tb.activateIndex(pressed)
			}
			return true
		}
	case core.KeyDown:
		if !event.Repeat && (event.Key == core.KeyEnter || event.Key == core.KeySpace) {
			target := tb.hoveredIdx
			if target < 0 {
				for i, item := range tb.Items {
					if !item.Separator && !item.Spacer && !item.Disabled {
						target = i
						break
					}
				}
			}
			return tb.activateIndex(target)
		}
	}
	return tb.State.Handle(event)
}
