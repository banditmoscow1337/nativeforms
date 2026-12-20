package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// MenuBarItem describes one top-level pull-down menu or command on a MenuBar.
type MenuBarItem struct {
	ID       string
	Label    string
	LabelKey string
	Icon     *core.ImageResource
	Disabled bool
	Items    []core.MenuItem
	Action   func()
}

// MenuBar renders a horizontal application menu bar with pull-down menus,
// hover-switching between menus while open, and keyboard navigation.
type MenuBar struct {
	core.State
	Menus       []MenuBarItem
	Height      float32
	activeIndex int
	hoveredIdx  int
	popupID     core.PopupID
}

// NewMenuBar creates a horizontal [MenuBar] populated with top-level menus.
func NewMenuBar(menus ...MenuBarItem) *MenuBar {
	bar := &MenuBar{
		Menus:       append([]MenuBarItem(nil), menus...),
		Height:      34,
		activeIndex: -1,
		hoveredIdx:  -1,
	}
	bar.Init(bar)
	bar.SetFocusable(true)
	bar.SetClip(true)
	bar.SetMinimumSize(core.Vec2{Y: 34})
	bar.SetFlexShrink(0)
	return bar
}

// ActiveIndex returns the zero-based index of the currently open menu, or -1 if none is open.
func (bar *MenuBar) ActiveIndex() int { return bar.activeIndex }

// SetMenus closes any open menu, replaces the top-level menu items, and invalidates layout.
func (bar *MenuBar) SetMenus(menus []MenuBarItem) {
	bar.CloseMenu()
	bar.Menus = append(bar.Menus[:0], menus...)
	bar.InvalidateLayout()
}

// AddMenu appends a top-level menu item and invalidates layout.
func (bar *MenuBar) AddMenu(menu MenuBarItem) {
	bar.Menus = append(bar.Menus, menu)
	bar.InvalidateLayout()
}

func (bar *MenuBar) barHeight() float32 {
	if bar.Height > 0 {
		return bar.Height
	}
	return 34
}

func (bar *MenuBar) itemWidth(item MenuBarItem) float32 {
	w := bar.MeasureText(item.Label, font.Spec{Size: bar.Theme().FontSize * 0.95}).X + 24 + core.IconWidth(item.Icon)
	return core.MaxFloat32(56, w)
}

// Measure computes the menu bar size from its top-level items under c; implements [core.Component].
func (bar *MenuBar) Measure(c core.Constraints) core.Vec2 {
	h := bar.barHeight()
	if bar.MinimumSize().Y < h {
		bar.SetMinimumSize(core.Vec2{X: bar.MinimumSize().X, Y: h})
	}
	w := float32(8)
	for _, item := range bar.Menus {
		w += bar.itemWidth(item) + 2
	}
	return core.MeasureWithState(&bar.State, core.Vec2{X: w, Y: h}, c)
}

func (bar *MenuBar) itemAt(x, y float32) (int, core.Rect) {
	if !bar.Bounds().Contains(x, y) {
		return -1, core.Rect{}
	}
	curX := bar.Bounds().X + 4
	h := bar.Bounds().H
	for i, item := range bar.Menus {
		w := bar.itemWidth(item)
		r := core.Rect{X: curX, Y: bar.Bounds().Y + 2, W: w, H: core.MaxFloat32(0, h-4)}
		if x >= curX && x < curX+w {
			return i, r
		}
		curX += w + 2
	}
	return -1, core.Rect{}
}

func (bar *MenuBar) itemRect(index int) core.Rect {
	if index < 0 || index >= len(bar.Menus) {
		return core.Rect{}
	}
	curX := bar.Bounds().X + 4
	h := bar.Bounds().H
	for i, item := range bar.Menus {
		w := bar.itemWidth(item)
		if i == index {
			return core.Rect{X: curX, Y: bar.Bounds().Y, W: w, H: h}
		}
		curX += w + 2
	}
	return core.Rect{}
}

// CloseMenu closes any active pull-down popup and resets the active index.
func (bar *MenuBar) CloseMenu() {
	if bar.popupID != 0 && bar.Manager() != nil {
		id := bar.popupID
		bar.popupID = 0
		bar.activeIndex = -1
		bar.Manager().ClosePopup(id)
		bar.InvalidatePaint()
	} else {
		bar.activeIndex = -1
		bar.popupID = 0
	}
}

func (bar *MenuBar) isPopupAlive() bool {
	if bar.popupID == 0 || bar.Manager() == nil {
		return false
	}
	if bar.Manager().IsPopupOpen(bar.popupID) {
		return true
	}
	bar.popupID = 0
	if bar.activeIndex != -1 {
		bar.activeIndex = -1
		bar.InvalidatePaint()
	}
	return false
}

// OpenMenuAt opens the pull-down menu (or runs its direct action) at index, returning true if handled.
func (bar *MenuBar) OpenMenuAt(index int) bool {
	if index < 0 || index >= len(bar.Menus) || bar.Menus[index].Disabled || bar.Manager() == nil {
		return false
	}
	item := bar.Menus[index]
	if len(item.Items) == 0 {
		bar.CloseMenu()
		if item.Action != nil {
			item.Action()
		}
		return true
	}
	if bar.isPopupAlive() && bar.activeIndex == index {
		return true
	}
	bar.CloseMenu()
	bar.activeIndex = index
	r := bar.itemRect(index)
	m := core.NewMenu(item.Items, func(_ string) {
		bar.activeIndex = -1
		bar.popupID = 0
		bar.InvalidatePaint()
	})
	m.SetEventHandler(func(ev core.Event) bool {
		if ev.Type == core.KeyDown {
			if ev.Key == core.KeyLeftArrow {
				bar.OpenMenuAt((index - 1 + len(bar.Menus)) % len(bar.Menus))
				return true
			}
			if ev.Key == core.KeyRightArrow {
				bar.OpenMenuAt((index + 1) % len(bar.Menus))
				return true
			}
		}
		return false
	})
	bar.popupID = bar.Manager().OpenPopup(m, core.Rect{X: r.X, Y: r.Y + r.H}, false)
	bar.InvalidatePaint()
	return true
}

// Paint draws the menu bar surface and top-level menu headers; implements [core.Component].
func (bar *MenuBar) Paint(c *core.Canvas) {
	if bar.Bounds().Empty() {
		return
	}
	_ = bar.isPopupAlive()
	if !bar.Frameless() {
		c.Rect(bar.Bounds(), c.Theme().Header)
		c.Line(core.Vec2{X: bar.Bounds().X, Y: bar.Bounds().Y + bar.Bounds().H - 0.5}, core.Vec2{X: bar.Bounds().X + bar.Bounds().W, Y: bar.Bounds().Y + bar.Bounds().H - 0.5}, 1, c.Theme().Border)
	}
	curX := bar.Bounds().X + 4
	h := bar.Bounds().H
	fontSize := c.Theme().FontSize * 0.95
	for i, item := range bar.Menus {
		w := bar.itemWidth(item)
		r := core.Rect{X: curX, Y: bar.Bounds().Y + 2, W: w, H: core.MaxFloat32(0, h-4)}
		if i == bar.activeIndex {
			c.RoundedRect(r, 4, c.Theme().Selection)
		} else if i == bar.hoveredIdx && bar.Hovered() && !item.Disabled {
			c.RoundedRect(r, 4, c.Theme().ControlHover)
		}
		color := c.Theme().Text
		if item.Disabled {
			color = c.Theme().Disabled
		}
		inner := r.Inset(core.Symmetric(10, 0))
		if item.Icon != nil {
			core.PaintIconLabel(c, item.Icon, item.Label, inner, true, color, enabledOpacity(!item.Disabled))
		} else {
			c.TextStyled(item.Label, inner, font.Spec{Size: fontSize, Weight: 500}, core.TextCenter, color)
		}
		curX += w + 2
	}
}

// Handle processes pointer clicks, hover-switching, and keyboard menu navigation; implements [core.Component].
func (bar *MenuBar) Handle(e core.Event) bool {
	if !bar.Enabled() {
		return false
	}
	switch e.Type {
	case core.PointerMove:
		idx, _ := bar.itemAt(e.X, e.Y)
		if idx != bar.hoveredIdx {
			bar.hoveredIdx = idx
			bar.InvalidatePaint()
		}
		if bar.isPopupAlive() && idx >= 0 && idx != bar.activeIndex && !bar.Menus[idx].Disabled {
			bar.OpenMenuAt(idx)
		}
		return idx >= 0
	case core.PointerDown:
		if e.Button == core.MouseLeft {
			idx, _ := bar.itemAt(e.X, e.Y)
			if idx >= 0 && !bar.Menus[idx].Disabled {
				if bar.isPopupAlive() && bar.activeIndex == idx {
					bar.CloseMenu()
				} else {
					bar.OpenMenuAt(idx)
				}
				return true
			}
		}
	case core.KeyDown:
		if len(bar.Menus) == 0 {
			break
		}
		switch e.Key {
		case core.KeyRightArrow:
			return bar.OpenMenuAt((max(0, bar.activeIndex) + 1) % len(bar.Menus))
		case core.KeyLeftArrow:
			return bar.OpenMenuAt((max(0, bar.activeIndex) - 1 + len(bar.Menus)) % len(bar.Menus))
		case core.KeyDownArrow, core.KeyEnter, core.KeySpace:
			target := bar.activeIndex
			if target < 0 {
				target = max(0, bar.hoveredIdx)
			}
			return bar.OpenMenuAt(target)
		case core.KeyEscape:
			if bar.isPopupAlive() {
				bar.CloseMenu()
				return true
			}
		}
	}
	return bar.State.Handle(e)
}
