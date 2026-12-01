package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

func (t *Tabs) tabWidth(tab Tab) float32 {
	width := float32(50)
	if tab.NonClosable {
		width = 26
	}
	return core.MaxFloat32(100, t.MeasureText(tab.Title, font.Spec{Size: t.Theme().FontSize}).X+width+core.IconWidth(tab.Icon))
}

func (t *Tabs) maxOffset() float32 {
	width := float32(0)
	for _, tab := range t.Tabs {
		width += t.tabWidth(tab)
	}
	return core.MaxFloat32(0, width-t.Bounds().W)
}

// ScrollTo makes a tab's header visible in the current viewport.
func (t *Tabs) ScrollTo(id string) {
	x := float32(0)
	for _, tab := range t.Tabs {
		w := t.tabWidth(tab)
		if tab.ID == id {
			t.Offset = core.ClampFloat32(scrollRowIntoView(t.Offset, x, w, t.Bounds().W), 0, t.maxOffset())
			t.InvalidatePaint()
			return
		}
		x += w
	}
}

func (t *Tabs) Measure(c core.Constraints) core.Vec2 {
	width := float32(0)
	for _, tab := range t.Tabs {
		width += t.tabWidth(tab)
	}
	size := core.Vec2{X: core.MaxFloat32(120, width), Y: t.headerHeight}
	childC := c
	if childC.HasMaxY() {
		childC.Max.Y = core.MaxFloat32(0, childC.Max.Y-t.headerHeight)
		childC.Min.Y = core.MinFloat32(childC.Min.Y, childC.Max.Y)
	}
	for _, tab := range t.Tabs {
		if tab.ID == t.SelectedID && tab.Content != nil {
			child := tab.Content.Measure(childC)
			size.X = core.MaxFloat32(size.X, child.X)
			size.Y += child.Y
		}
	}
	return core.MeasureWithState(&t.State, size, c)
}

func (t *Tabs) Arrange(r core.Rect) {
	t.SetBounds(r)
	t.Offset = core.ClampFloat32(t.Offset, 0, t.maxOffset())
	for _, tab := range t.Tabs {
		if tab.ID == t.SelectedID && tab.Content != nil {
			tab.Content.Arrange(core.Rect{X: r.X, Y: r.Y + t.headerHeight, W: r.W, H: core.MaxFloat32(0, r.H-t.headerHeight)})
		}
	}
}

func (t *Tabs) tabAt(x float32) (int, core.Rect) {
	left := t.Bounds().X - t.Offset
	for i, tab := range t.Tabs {
		w := t.tabWidth(tab)
		rect := core.Rect{X: left, Y: t.Bounds().Y, W: w, H: t.headerHeight}
		if x >= left && x < left+w && x >= t.Bounds().X && x < t.Bounds().X+t.Bounds().W {
			return i, rect
		}
		left += w
	}
	return -1, core.Rect{}
}

func (t *Tabs) Paint(c *core.Canvas) {
	header := core.Rect{X: t.Bounds().X, Y: t.Bounds().Y, W: t.Bounds().W, H: t.headerHeight}
	c.Rect(header, c.Theme().Header)
	c.PushClip(header)
	x := t.Bounds().X - t.Offset
	for _, tab := range t.Tabs {
		width := t.tabWidth(tab)
		r := core.Rect{X: x, Y: t.Bounds().Y, W: width, H: t.headerHeight}
		if r.X+r.W <= t.Bounds().X || r.X >= t.Bounds().X+t.Bounds().W {
			x += width
			continue
		}
		if tab.ID == t.SelectedID {
			c.Rect(r, c.Theme().ControlHover)
			indicatorColor := c.Theme().Accent
			if tab.HasError {
				indicatorColor = c.Theme().Danger
			}
			c.Rect(core.Rect{X: x, Y: r.Y + r.H - 3, W: width, H: 3}, indicatorColor)
		}
		left := r.X + 10
		if tab.Icon != nil {
			core.PaintIcon(c, tab.Icon, core.Rect{X: left, Y: r.Y + (r.H-core.IconSize)*0.5, W: core.IconSize, H: core.IconSize}, 1)
			left += core.IconSize + core.IconGap
		}
		right := r.X + r.W - 12
		if !tab.NonClosable {
			right = r.X + r.W - 26
		}
		if tab.HasError {
			c.RoundedRect(core.Rect{X: right - 10, Y: r.Y + (r.H-7)*0.5, W: 7, H: 7}, 3.5, c.Theme().Danger)
			right -= 13
		} else if tab.Dirty {
			c.RoundedRect(core.Rect{X: right - 10, Y: r.Y + (r.H-7)*0.5, W: 7, H: 7}, 3.5, c.Theme().Accent)
			right -= 13
		}
		titleColor := c.Theme().Text
		if tab.HasError {
			titleColor = c.Theme().Danger
		}
		c.Text(tab.Title, core.Rect{X: left, Y: r.Y, W: core.MaxFloat32(0, right-left), H: r.H},
			c.Theme().FontSize, core.TextLeft, titleColor)
		if !tab.NonClosable {
			c.Text("×", core.Rect{X: r.X + r.W - 24, Y: r.Y, W: 20, H: r.H},
				c.Theme().FontSize, core.TextCenter, c.Theme().Text)
		}
		x += width
	}
	c.PopClip()
}

func (t *Tabs) Handle(e core.Event) bool {
	inHeader := t.Bounds().Contains(e.X, e.Y) && e.Y < t.Bounds().Y+t.headerHeight
	switch e.Type {
	case core.PointerDown:
		if t.OnFocus != nil && t.Bounds().Contains(e.X, e.Y) {
			t.OnFocus()
		}
		if e.Button == core.MouseRight && inHeader {
			tabID := t.SelectedID
			if i, _ := t.tabAt(e.X); i >= 0 {
				tabID = t.Tabs[i].ID
				t.Select(tabID)
			}
			if t.OnTabContextMenu != nil && t.Manager() != nil {
				if items := t.OnTabContextMenu(tabID, e.X, e.Y); len(items) > 0 {
					t.Manager().OpenContextMenu(items, e.X, e.Y)
					return true
				}
			}
		}
		if e.Button == core.MouseLeft && inHeader {
			t.downID, t.downClose, t.dragged, t.downX = "", false, false, e.X
			if i, r := t.tabAt(e.X); i >= 0 {
				t.downID = t.Tabs[i].ID
				t.downClose = !t.Tabs[i].NonClosable && e.X >= r.X+r.W-26
			}
			return true
		}
		if e.Button == core.MouseMiddle && inHeader {
			if i, _ := t.tabAt(e.X); i >= 0 && !t.Tabs[i].NonClosable {
				t.Close(t.Tabs[i].ID)
				return true
			}
		}
	case core.PointerMove:
		if t.downID != "" && t.Pressed() && !t.downClose {
			if e.X < t.downX-5 || e.X > t.downX+5 {
				t.dragged = true
			}
			if t.dragged && inHeader {
				if i, _ := t.tabAt(e.X); i >= 0 {
					t.Move(t.downID, i)
				}
			}
			return true
		}
	case core.PointerUp:
		if t.downID != "" && e.Button == core.MouseLeft {
			id, closing := t.downID, t.downClose
			t.downID = ""
			if inHeader {
				if i, r := t.tabAt(e.X); i >= 0 && t.Tabs[i].ID == id {
					if closing && e.X >= r.X+r.W-26 {
						t.Close(id)
					} else if !closing {
						t.Select(id)
					}
				}
			}
			return true
		}
		// Keep direct PointerUp selection for callers using the original Tabs API.
		if e.Button == core.MouseLeft && inHeader {
			if i, _ := t.tabAt(e.X); i >= 0 {
				t.Select(t.Tabs[i].ID)
				return true
			}
		}
	case core.PointerScroll:
		if inHeader {
			delta := e.Scroll.X
			if delta == 0 {
				delta = e.Scroll.Y
			}
			before := t.Offset
			t.Offset = core.ClampFloat32(t.Offset-delta*40, 0, t.maxOffset())
			if before != t.Offset {
				t.InvalidatePaint()
				return true
			}
		}
	}
	return t.State.Handle(e)
}

func (t *Tabs) Count() int { return len(t.Tabs) }
