package widgets

import (
	"math"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

func visibleRowEnd(count int, bottom, height float32) int {
	return min(count, int(math.Ceil(float64(bottom/height))))
}

func scrollRowIntoView(offset, pos, size, viewport float32) float32 {
	if pos < offset {
		return pos
	}
	if pos+size > offset+viewport {
		return pos + size - viewport
	}
	return offset
}

func defaultRowHeight(h float32) float32 {
	if h > 0 {
		return h
	}
	return 32
}

// invalidateVirtualModel avoids a full layout pass when a flex virtual list
// already has non-empty bounds, because its viewport size does not depend on
// row count.
func invalidateVirtualModel(state *core.State) {
	if state.Flex() > 0 && !state.Bounds().Empty() {
		state.InvalidatePaint()
		return
	}
	state.InvalidateLayout()
}

func setVirtualSelectedID(state *core.State, current *string, id string, onSelect func(string)) {
	if *current == id {
		return
	}
	*current = id
	state.InvalidatePaint()
	if onSelect != nil {
		onSelect(id)
	}
}

func stepSelectedIndex(count, step int, match func(int) bool) int {
	i := -1
	for row := 0; row < count; row++ {
		if match(row) {
			i = row
			break
		}
	}
	return max(0, min(count-1, i+step))
}

// ListModel supplies item count, IDs, and labels for a [VirtualList].
type ListModel interface {
	Len() int
	ID(index int) string
	Label(index int) string
}

// ListIconModel is optional. Implement it to provide row icons; nil icons keep
// their space so labels in the same list stay aligned.
type ListIconModel interface {
	Icon(index int) *core.ImageResource
}

// ListDecorationModel optionally supplies custom text color and a right-aligned
// status badge for list rows.
type ListDecorationModel interface {
	ItemColor(index int, theme core.Theme) (core.Color, bool)
	ItemBadge(index int, theme core.Theme) (text string, fg core.Color, bg core.Color, ok bool)
}

// VirtualList renders large scrollable lists by painting only visible rows.
type VirtualList struct {
	core.State
	Model           ListModel
	RowHeight       float32
	Offset          float32
	SelectedID      string
	OnSelect        func(string)
	targetOffset    float32
	smoothScrolling bool
	touch           touchScrollController
}

var _ core.TouchInterceptor = (*VirtualList)(nil)

// NewVirtualList creates a [VirtualList] backed by model.
func NewVirtualList(model ListModel) *VirtualList {
	v := &VirtualList{Model: model, RowHeight: 32}
	v.Init(v)
	v.SetFocusable(true)
	v.SetClip(true)
	return v
}

func (v *VirtualList) rowHeight() float32 { return defaultRowHeight(v.RowHeight) }

func (v *VirtualList) count() int {
	if v.Model == nil {
		return 0
	}
	return max(0, v.Model.Len())
}

func (v *VirtualList) maxOffset() float32 {
	return core.MaxFloat32(0, float32(v.count())*v.rowHeight()-v.Bounds().H)
}

func (v *VirtualList) applyTouchScroll(_, dy float32) (bool, bool) {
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
func (v *VirtualList) InterceptTouch(event core.Event) bool {
	return v.touch.InterceptTouch(v, v.Manager(), event, false, v.maxOffset() > 0.5, v.applyTouchScroll)
}

// Measure computes the list size from its model row count under c; implements [core.Component].
func (v *VirtualList) Measure(c core.Constraints) core.Vec2 {
	return core.MeasureWithState(&v.State, core.Vec2{X: 160, Y: core.MinFloat32(400, float32(v.count())*v.rowHeight())}, c)
}

// Arrange updates the list bounds and clamps [VirtualList.Offset]; implements [core.Component].
func (v *VirtualList) Arrange(r core.Rect) {
	v.SetBounds(r)
	maxY := v.maxOffset()
	v.Offset = core.ClampFloat32(v.Offset, 0, maxY)
	if !v.smoothScrolling {
		v.targetOffset = v.Offset
	} else {
		v.targetOffset = core.ClampFloat32(v.targetOffset, 0, maxY)
	}
}

// StepSmoothScroll advances wheel smooth-scroll and touch momentum by dt seconds, returning true while animating.
func (v *VirtualList) StepSmoothScroll(dt float64) bool {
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

// ModelChanged invalidates rows after the backing model changes.
// It clamps the scroll position immediately so a shortened model remains usable.
func (v *VirtualList) ModelChanged() {
	v.Arrange(v.Bounds())
	invalidateVirtualModel(&v.State)
}

// Paint draws visible list rows, selection highlight, icons, badges, and touch scrollbars; implements [core.Component].
func (v *VirtualList) Paint(c *core.Canvas) {
	radius := v.EffectiveCornerRadius(c.Theme())
	c.RoundedRect(v.Bounds(), radius, c.Theme().Panel)
	icons, hasIcons := v.Model.(ListIconModel)
	decor, hasDecor := v.Model.(ListDecorationModel)
	h := v.rowHeight()
	start := max(0, int(v.Offset/h))
	end := visibleRowEnd(v.count(), v.Offset+v.Bounds().H, h)
	rowR := core.MinFloat32(radius, 6)
	for i := start; i < end; i++ {
		r := core.Rect{X: v.Bounds().X, Y: v.Bounds().Y + float32(i)*h - v.Offset, W: v.Bounds().W, H: h}
		if v.SelectedID != "" && v.Model.ID(i) == v.SelectedID {
			c.RoundedRect(r, rowR, c.Theme().Selection)
		}
		var icon *core.ImageResource
		if hasIcons {
			icon = icons.Icon(i)
		}
		textColor := c.Theme().Text
		if hasDecor {
			if col, ok := decor.ItemColor(i, *c.Theme()); ok {
				textColor = col
			}
		}
		labelRect := r.Inset(core.Symmetric(9, 0))
		if hasDecor {
			if badgeText, badgeFG, badgeBG, ok := decor.ItemBadge(i, *c.Theme()); ok && badgeText != "" {
				bw := core.MaxFloat32(20, v.MeasureText(badgeText, font.Spec{Size: c.Theme().FontSize * 0.82, Weight: 700}).X+10)
				bh := core.MinFloat32(h-6, 18)
				bx := r.X + r.W - bw - 6
				by := r.Y + (h-bh)*0.5
				c.RoundedRect(core.Rect{X: bx, Y: by, W: bw, H: bh}, bh*0.5, badgeBG)
				c.TextStyled(badgeText, core.Rect{X: bx, Y: by, W: bw, H: bh}, font.Spec{Size: c.Theme().FontSize * 0.82, Weight: 700}, core.TextCenter, badgeFG)
				labelRect.W = core.MaxFloat32(0, labelRect.W-bw-8)
			}
		}
		core.PaintIconLabel(c, icon, v.Model.Label(i), labelRect, hasIcons, textColor, 1)
	}
	v.touch.PaintScrollbars(c, v.Bounds(), 0, 0, v.Offset, float32(v.count())*h)
	if v.Focused() {
		c.RoundedBorder(v.Bounds(), radius, 1, c.Theme().Accent)
	}
}

func (v *VirtualList) indexAt(y float32) int {
	i := int((y - v.Bounds().Y + v.Offset) / v.rowHeight())
	if y < v.Bounds().Y || y >= v.Bounds().Y+v.Bounds().H || i < 0 || i >= v.count() {
		return -1
	}
	return i
}

// SetSelected updates [VirtualList.SelectedID], invalidates paint, and invokes [VirtualList.OnSelect] if changed.
func (v *VirtualList) SetSelected(id string) {
	setVirtualSelectedID(&v.State, &v.SelectedID, id, v.OnSelect)
}

// ScrollTo scrolls the list minimally to bring row index into view.
func (v *VirtualList) ScrollTo(index int) {
	if index < 0 || index >= v.count() {
		return
	}
	h := v.rowHeight()
	before := v.Offset
	v.smoothScrolling = false
	v.touch.Cancel()
	v.Offset = scrollRowIntoView(v.Offset, float32(index)*h, h, v.Bounds().H)
	v.Arrange(v.Bounds())
	if v.Offset != before {
		v.InvalidatePaint()
	}
}

func (v *VirtualList) move(step int) bool {
	if v.count() == 0 {
		return false
	}
	i := stepSelectedIndex(v.count(), step, func(j int) bool {
		return v.Model.ID(j) == v.SelectedID
	})
	v.SetSelected(v.Model.ID(i))
	v.ScrollTo(i)
	return true
}

// Handle processes pointer clicks, wheel/touch scrolling, and Up/Down selection; implements [core.Component].
func (v *VirtualList) Handle(e core.Event) bool {
	if consumed, suppressTap := v.touch.HandleTouch(v, v.Manager(), e, false, v.maxOffset() > 0.5, v.applyTouchScroll); consumed || suppressTap {
		return true
	}
	switch e.Type {
	case core.PointerDown:
		if e.Button == core.MouseRight {
			if i := v.indexAt(e.Y); i >= 0 {
				v.SetSelected(v.Model.ID(i))
			}
			break
		}
		return e.Button == core.MouseLeft
	case core.PointerUp:
		if e.Button == core.MouseLeft && v.Pressed() {
			if i := v.indexAt(e.Y); i >= 0 {
				id := v.Model.ID(i)
				if v.SelectedID == id {
					v.InvalidatePaint()
					if v.OnSelect != nil {
						v.OnSelect(id)
					}
				} else {
					v.SetSelected(id)
				}
				return true
			}
		}
	case core.PointerScroll:
		v.touch.Cancel()
		previous := v.Offset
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
		if previous != v.Offset || v.smoothScrolling {
			v.InvalidatePaint()
			return true
		}
	case core.KeyDown:
		if e.Key == core.KeyDownArrow {
			return v.move(1)
		}
		if e.Key == core.KeyUpArrow {
			return v.move(-1)
		}
	}
	return v.State.Handle(e)
}
