package widgets

import (
	"math"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// TreeModel supplies hierarchical root and child nodes for a [VirtualTree].
type TreeModel interface {
	Roots() int
	Root(index int) string
	Label(id string) string
	Children(id string) int
	Child(id string, index int) string
}

// TreeIconModel optionally supplies an icon for a visible tree node.
type TreeIconModel interface {
	Icon(id string) *core.ImageResource
}

// TreeDecorationModel optionally supplies custom text color and a right-aligned
// status badge (e.g. error/warning indicators) for tree nodes.
type TreeDecorationModel interface {
	NodeColor(id string, theme core.Theme) (core.Color, bool)
	NodeBadge(id string, theme core.Theme) (text string, fg core.Color, bg core.Color, ok bool)
}

type treeRow struct {
	id       string
	depth    int
	children bool
}

// VirtualTree renders expandable hierarchical trees by painting only visible rows.
type VirtualTree struct {
	core.State
	Model             TreeModel
	Expanded          map[string]bool
	SelectedID        string
	OnSelect          func(string)
	Offset, RowHeight float32
	rows              []treeRow
	rowsDirty         bool
	targetOffset      float32
	smoothScrolling   bool
	touch             touchScrollController
}

var _ core.TouchInterceptor = (*VirtualTree)(nil)

// NewVirtualTree creates a [VirtualTree] backed by model.
func NewVirtualTree(model TreeModel) *VirtualTree {
	v := &VirtualTree{Model: model, Expanded: make(map[string]bool), RowHeight: 32, rowsDirty: true}
	v.Init(v)
	v.SetFocusable(true)
	v.SetClip(true)
	return v
}

func (v *VirtualTree) rowHeight() float32 { return defaultRowHeight(v.RowHeight) }

func (v *VirtualTree) rebuild() {
	v.rows = v.rows[:0]
	v.rowsDirty = false
	if v.Model == nil {
		return
	}
	seen := make(map[string]bool)
	var visit func(string, int)
	visit = func(id string, depth int) {
		if seen[id] {
			return
		}
		seen[id] = true
		children := max(0, v.Model.Children(id))
		v.rows = append(v.rows, treeRow{id: id, depth: depth, children: children > 0})
		if v.Expanded[id] {
			for i := 0; i < children; i++ {
				visit(v.Model.Child(id, i), depth+1)
			}
		}
	}
	for i := 0; i < max(0, v.Model.Roots()); i++ {
		visit(v.Model.Root(i), 0)
	}
}

func (v *VirtualTree) maxOffset() float32 {
	return core.MaxFloat32(0, float32(len(v.rows))*v.rowHeight()-v.Bounds().H)
}

func (v *VirtualTree) applyTouchScroll(_, dy float32) (bool, bool) {
	v.smoothScrolling = false
	before := v.Offset
	v.Offset = core.ClampFloat32(v.Offset+dy, 0, v.maxOffset())
	v.targetOffset = v.Offset
	if v.Offset != before {
		v.InvalidatePaint()
		return false, true
	}
	return false, false
}

// InterceptTouch intercepts vertical touch drag gestures for scrolling; implements [core.TouchInterceptor].
func (v *VirtualTree) InterceptTouch(event core.Event) bool {
	return v.touch.InterceptTouch(v, v.Manager(), event, false, v.maxOffset() > 0.5, v.applyTouchScroll)
}

// Measure computes the tree size from flattened visible rows under c; implements [core.Component].
func (v *VirtualTree) Measure(c core.Constraints) core.Vec2 {
	if v.rowsDirty || len(v.rows) == 0 {
		v.rebuild()
	}
	return core.MeasureWithState(&v.State, core.Vec2{X: 180, Y: core.MinFloat32(480, float32(len(v.rows))*v.rowHeight())}, c)
}

// Arrange updates the tree bounds, rebuilds dirty rows, and clamps [VirtualTree.Offset]; implements [core.Component].
func (v *VirtualTree) Arrange(r core.Rect) {
	v.SetBounds(r)
	if v.rowsDirty || len(v.rows) == 0 {
		v.rebuild()
	}
	maxY := v.maxOffset()
	v.Offset = core.ClampFloat32(v.Offset, 0, maxY)
	if !v.smoothScrolling {
		v.targetOffset = v.Offset
	} else {
		v.targetOffset = core.ClampFloat32(v.targetOffset, 0, maxY)
	}
}

// StepSmoothScroll advances wheel smooth-scroll and touch momentum by dt seconds, returning true while animating.
func (v *VirtualTree) StepSmoothScroll(dt float64) bool {
	animating := false
	if v.smoothScrolling {
		maxY := v.maxOffset()
		v.targetOffset = core.ClampFloat32(v.targetOffset, 0, maxY)
		dy := v.targetOffset - v.Offset
		if absFloat32(dy) <= 0.35 {
			changed := v.Offset != v.targetOffset
			v.Offset = v.targetOffset
			v.smoothScrolling = false
			if changed {
				v.InvalidatePaint()
			}
		} else {
			if dt <= 0 || dt > 0.1 {
				dt = 1.0 / 120.0
			}
			alpha := core.ClampFloat32(float32(1.0-math.Exp(-dt*28.0)), 0.18, 0.85)
			v.Offset = core.ClampFloat32(v.Offset+dy*alpha, 0, maxY)
			v.InvalidatePaint()
			animating = true
		}
	}
	touchAnim, dirty := v.touch.Step(dt, false, v.maxOffset() > 0.5, v.applyTouchScroll)
	if dirty {
		v.InvalidatePaint()
	}
	return animating || touchAnim
}

// ModelChanged rebuilds visible nodes after the model changes, including child
// counts and labels. Expanded IDs and the selected ID are preserved.
func (v *VirtualTree) ModelChanged() {
	v.rowsDirty = true
	v.Arrange(v.Bounds())
	invalidateVirtualModel(&v.State)
}

// Paint draws visible tree rows, disclosure chevrons, icons, badges, and selection; implements [core.Component].
func (v *VirtualTree) Paint(c *core.Canvas) {
	radius := v.EffectiveCornerRadius(c.Theme())
	c.RoundedRect(v.Bounds(), radius, c.Theme().Panel)
	icons, hasIcons := v.Model.(TreeIconModel)
	decor, hasDecor := v.Model.(TreeDecorationModel)
	h := v.rowHeight()
	start := max(0, int(v.Offset/h))
	end := visibleRowEnd(len(v.rows), v.Offset+v.Bounds().H, h)
	rowR := core.MinFloat32(radius, 6)
	for i := start; i < end; i++ {
		row := v.rows[i]
		r := core.Rect{X: v.Bounds().X, Y: v.Bounds().Y + float32(i)*h - v.Offset, W: v.Bounds().W, H: h}
		if row.id == v.SelectedID {
			c.RoundedRect(r, rowR, c.Theme().Selection)
		}
		indent := float32(row.depth) * 18
		textColor := c.Theme().Text
		if hasDecor {
			if col, ok := decor.NodeColor(row.id, *c.Theme()); ok {
				textColor = col
			}
		}
		if row.children {
			core.PaintChevron(c, core.Rect{X: r.X + indent + 5, Y: r.Y, W: 18, H: r.H}, v.Expanded[row.id], textColor)
		}
		var icon *core.ImageResource
		if hasIcons {
			icon = icons.Icon(row.id)
		}
		rightReserve := float32(30)
		if hasDecor {
			if badgeText, badgeFG, badgeBG, ok := decor.NodeBadge(row.id, *c.Theme()); ok && badgeText != "" {
				bw := core.MaxFloat32(20, v.MeasureText(badgeText, font.Spec{Size: c.Theme().FontSize * 0.82, Weight: 700}).X+10)
				bh := core.MinFloat32(h-6, 18)
				bx := r.X + r.W - bw - 6
				by := r.Y + (h-bh)*0.5
				c.RoundedRect(core.Rect{X: bx, Y: by, W: bw, H: bh}, bh*0.5, badgeBG)
				c.TextStyled(badgeText, core.Rect{X: bx, Y: by, W: bw, H: bh}, font.Spec{Size: c.Theme().FontSize * 0.82, Weight: 700}, core.TextCenter, badgeFG)
				rightReserve = bw + 36
			}
		}
		core.PaintIconLabel(c, icon, v.Model.Label(row.id), core.Rect{X: r.X + indent + 26, Y: r.Y, W: core.MaxFloat32(0, r.W-indent-rightReserve), H: r.H}, hasIcons, textColor, 1)
	}
	v.touch.PaintScrollbars(c, v.Bounds(), 0, 0, v.Offset, float32(len(v.rows))*h)
	if v.Focused() {
		c.RoundedBorder(v.Bounds(), radius, 1, c.Theme().Accent)
	}
}

// SetExpanded expands or collapses node id and rebuilds the visible row list.
func (v *VirtualTree) SetExpanded(id string, expanded bool) {
	if v.Expanded == nil {
		v.Expanded = make(map[string]bool)
	}
	if v.Expanded[id] == expanded && !v.rowsDirty {
		return
	}
	v.Expanded[id] = expanded
	v.ModelChanged()
}

// SetSelected updates [VirtualTree.SelectedID], invalidates paint, and invokes [VirtualTree.OnSelect] if changed.
func (v *VirtualTree) SetSelected(id string) {
	setVirtualSelectedID(&v.State, &v.SelectedID, id, v.OnSelect)
}

// Handle processes pointer selection, chevron toggles, scrolling, and keyboard navigation; implements [core.Component].
func (v *VirtualTree) Handle(e core.Event) bool {
	if consumed, suppressTap := v.touch.HandleTouch(v, v.Manager(), e, false, v.maxOffset() > 0.5, v.applyTouchScroll); consumed || suppressTap {
		return true
	}
	h := v.rowHeight()
	switch e.Type {
	case core.PointerDown:
		if e.Button == core.MouseRight {
			if v.Bounds().Contains(e.X, e.Y) {
				i := int((e.Y - v.Bounds().Y + v.Offset) / h)
				if i >= 0 && i < len(v.rows) {
					v.SetSelected(v.rows[i].id)
				}
			}
			break
		}
		return e.Button == core.MouseLeft
	case core.PointerUp:
		if e.Button == core.MouseLeft && v.Pressed() && v.Bounds().Contains(e.X, e.Y) {
			i := int((e.Y - v.Bounds().Y + v.Offset) / h)
			if i < 0 || i >= len(v.rows) {
				return false
			}
			row := v.rows[i]
			if row.children && e.X < v.Bounds().X+float32(row.depth)*18+25 {
				v.SetExpanded(row.id, !v.Expanded[row.id])
			} else if v.SelectedID == row.id {
				v.InvalidatePaint()
				if v.OnSelect != nil {
					v.OnSelect(row.id)
				}
			} else {
				v.SetSelected(row.id)
			}
			return true
		}
	case core.PointerScroll:
		v.touch.Cancel()
		before := v.Offset
		maxY := v.maxOffset()
		if !v.smoothScrolling {
			v.targetOffset = v.Offset
		}
		v.targetOffset = core.ClampFloat32(v.targetOffset-e.Scroll.Y*48, 0, maxY)
		if v.Manager() == nil {
			v.Offset = v.targetOffset
			v.smoothScrolling = false
		} else {
			v.Offset = core.ClampFloat32(v.Offset+(v.targetOffset-v.Offset)*0.42, 0, maxY)
			v.smoothScrolling = absFloat32(v.targetOffset-v.Offset) > 0.35
		}
		if before != v.Offset || v.smoothScrolling {
			v.InvalidatePaint()
			return true
		}
	case core.KeyDown:
		index := -1
		for i, row := range v.rows {
			if row.id == v.SelectedID {
				index = i
				break
			}
		}
		if e.Key == core.KeyRightArrow && index >= 0 && v.rows[index].children {
			v.SetExpanded(v.SelectedID, true)
			return true
		}
		if e.Key == core.KeyLeftArrow && index >= 0 && v.rows[index].children {
			v.SetExpanded(v.SelectedID, false)
			return true
		}
		switch e.Key {
		case core.KeyDownArrow:
			index++
		case core.KeyUpArrow:
			index--
		default:
			break
		}
		if len(v.rows) == 0 {
			return false
		}
		index = max(0, min(len(v.rows)-1, index))
		v.SetSelected(v.rows[index].id)
		v.smoothScrolling = false
		v.touch.Cancel()
		v.Offset = scrollRowIntoView(v.Offset, float32(index)*h, h, v.Bounds().H)
		v.targetOffset = v.Offset
		v.InvalidatePaint()
		return true
	}
	return v.State.Handle(e)
}
