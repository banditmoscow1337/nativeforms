package widgets

import (
	"math"

	"github.com/banditmoscow1337/nativeforms/core"
)

// TableModel supplies columns, row count, and cell values for a [VirtualTable].
type TableModel interface {
	Len() int
	ID(row int) string
	Columns() int
	Header(column int) string
	Cell(row, column int) string
}

// TableIconModel optionally supplies an icon for each cell. Every cell keeps
// the same icon column when this interface is implemented.
type TableIconModel interface {
	CellIcon(row, column int) *core.ImageResource
}

// VirtualTable renders large tabular datasets by painting only visible rows.
type VirtualTable struct {
	core.State
	Model                                TableModel
	RowHeight, HeaderHeight, ColumnWidth float32
	Offset, OffsetX                      float32
	SelectedID                           string
	OnSelect                             func(string)
	targetY, targetX                     float32
	smoothScrolling                      bool
	touch                                touchScrollController
}

var _ core.TouchInterceptor = (*VirtualTable)(nil)

// NewVirtualTable creates a [VirtualTable] backed by model.
func NewVirtualTable(model TableModel) *VirtualTable {
	v := &VirtualTable{Model: model, RowHeight: 32, HeaderHeight: 36, ColumnWidth: 150}
	v.Init(v)
	v.SetFocusable(true)
	v.SetClip(true)
	return v
}

func (v *VirtualTable) dimensions() (int, int, float32, float32, float32) {
	rows, cols := 0, 0
	if v.Model != nil {
		rows = max(0, v.Model.Len())
		cols = max(0, v.Model.Columns())
	}
	h := defaultRowHeight(v.RowHeight)
	header, width := v.HeaderHeight, v.ColumnWidth
	if header <= 0 {
		header = 36
	}
	if width <= 0 {
		width = 150
	}
	return rows, cols, h, header, width
}

func (v *VirtualTable) maxScroll() (maxX, maxY float32) {
	rows, cols, h, header, w := v.dimensions()
	maxY = core.MaxFloat32(0, float32(rows)*h-core.MaxFloat32(0, v.Bounds().H-header))
	maxX = core.MaxFloat32(0, float32(cols)*w-v.Bounds().W)
	return maxX, maxY
}

func (v *VirtualTable) applyTouchScroll(dx, dy float32) (bool, bool) {
	v.smoothScrolling = false
	maxX, maxY := v.maxScroll()
	beforeX, beforeY := v.OffsetX, v.Offset
	v.OffsetX = core.ClampFloat32(v.OffsetX+dx, 0, maxX)
	v.Offset = core.ClampFloat32(v.Offset+dy, 0, maxY)
	v.targetX, v.targetY = v.OffsetX, v.Offset
	if v.OffsetX != beforeX || v.Offset != beforeY {
		v.InvalidatePaint()
		return v.OffsetX != beforeX, v.Offset != beforeY
	}
	return false, false
}

// InterceptTouch intercepts touch drag gestures for 2D scrolling; implements [core.TouchInterceptor].
func (v *VirtualTable) InterceptTouch(event core.Event) bool {
	maxX, maxY := v.maxScroll()
	return v.touch.InterceptTouch(v, v.Manager(), event, maxX > 0.5, maxY > 0.5, v.applyTouchScroll)
}

// Measure computes the table size from its model rows, columns, and header under c; implements [core.Component].
func (v *VirtualTable) Measure(c core.Constraints) core.Vec2 {
	rows, cols, h, header, w := v.dimensions()
	return core.MeasureWithState(&v.State, core.Vec2{X: core.MinFloat32(640, float32(cols)*w), Y: core.MinFloat32(480, float32(rows)*h+header)}, c)
}

// Arrange updates the table bounds and clamps horizontal and vertical scroll offsets; implements [core.Component].
func (v *VirtualTable) Arrange(r core.Rect) {
	v.SetBounds(r)
	rows, cols, h, header, w := v.dimensions()
	maxY := core.MaxFloat32(0, float32(rows)*h-core.MaxFloat32(0, r.H-header))
	maxX := core.MaxFloat32(0, float32(cols)*w-r.W)
	v.Offset = core.ClampFloat32(v.Offset, 0, maxY)
	v.OffsetX = core.ClampFloat32(v.OffsetX, 0, maxX)
	if !v.smoothScrolling {
		v.targetY, v.targetX = v.Offset, v.OffsetX
	} else {
		v.targetY = core.ClampFloat32(v.targetY, 0, maxY)
		v.targetX = core.ClampFloat32(v.targetX, 0, maxX)
	}
}

// StepSmoothScroll advances wheel smooth-scroll and touch momentum by dt seconds, returning true while animating.
func (v *VirtualTable) StepSmoothScroll(dt float64) bool {
	animating := false
	maxX, maxY := v.maxScroll()
	if v.smoothScrolling {
		v.targetY = core.ClampFloat32(v.targetY, 0, maxY)
		v.targetX = core.ClampFloat32(v.targetX, 0, maxX)
		dx := v.targetX - v.OffsetX
		dy := v.targetY - v.Offset
		if absFloat32(dx) <= 0.35 && absFloat32(dy) <= 0.35 {
			changed := v.OffsetX != v.targetX || v.Offset != v.targetY
			v.OffsetX, v.Offset = v.targetX, v.targetY
			v.smoothScrolling = false
			if changed {
				v.InvalidatePaint()
			}
		} else {
			if dt <= 0 || dt > 0.1 {
				dt = 1.0 / 120.0
			}
			alpha := core.ClampFloat32(float32(1.0-math.Exp(-dt*28.0)), 0.18, 0.85)
			v.OffsetX = core.ClampFloat32(v.OffsetX+dx*alpha, 0, maxX)
			v.Offset = core.ClampFloat32(v.Offset+dy*alpha, 0, maxY)
			v.InvalidatePaint()
			animating = true
		}
	}
	touchAnim, dirty := v.touch.Step(dt, maxX > 0.5, maxY > 0.5, v.applyTouchScroll)
	if dirty {
		v.InvalidatePaint()
	}
	return animating || touchAnim
}

// ModelChanged refreshes the table after rows, columns, or cell values change.
func (v *VirtualTable) ModelChanged() {
	v.Arrange(v.Bounds())
	invalidateVirtualModel(&v.State)
}

// Paint draws visible table rows, cells, column headers, and selection; implements [core.Component].
func (v *VirtualTable) Paint(c *core.Canvas) {
	rows, cols, h, header, w := v.dimensions()
	radius := v.EffectiveCornerRadius(c.Theme())
	c.RoundedRect(v.Bounds(), radius, c.Theme().Panel)
	icons, hasIcons := v.Model.(TableIconModel)
	firstCol := max(0, int(v.OffsetX/w))
	lastCol := min(cols, int((v.OffsetX+v.Bounds().W)/w)+2)
	start := max(0, int(v.Offset/h))
	end := visibleRowEnd(rows, v.Offset+core.MaxFloat32(0, v.Bounds().H-header), h)
	bodyRect := core.Rect{X: v.Bounds().X, Y: v.Bounds().Y + header, W: v.Bounds().W, H: core.MaxFloat32(0, v.Bounds().H-header)}
	c.PushClip(bodyRect)
	rowR := core.MinFloat32(radius, 6)
	for i := start; i < end; i++ {
		r := core.Rect{X: v.Bounds().X, Y: v.Bounds().Y + header + float32(i)*h - v.Offset, W: v.Bounds().W, H: h}
		if v.SelectedID != "" && v.Model.ID(i) == v.SelectedID {
			c.RoundedRect(r, rowR, c.Theme().Selection)
		}
		for col := firstCol; col < lastCol; col++ {
			cell := core.Rect{X: v.Bounds().X + float32(col)*w - v.OffsetX, Y: r.Y, W: w, H: h}
			var icon *core.ImageResource
			if hasIcons {
				icon = icons.CellIcon(i, col)
			}
			core.PaintIconLabel(c, icon, v.Model.Cell(i, col), cell.Inset(core.Symmetric(8, 0)), hasIcons, c.Theme().Text, 1)
		}
	}
	v.touch.PaintScrollbars(c, bodyRect, v.OffsetX, float32(cols)*w, v.Offset, float32(rows)*h)
	c.PopClip()
	headerRect := core.Rect{X: v.Bounds().X, Y: v.Bounds().Y, W: v.Bounds().W, H: header}
	c.RoundedRect(headerRect, radius, c.Theme().Header)
	c.PushClip(headerRect)
	for col := firstCol; col < lastCol; col++ {
		r := core.Rect{X: v.Bounds().X + float32(col)*w - v.OffsetX, Y: v.Bounds().Y, W: w, H: header}
		c.Text(v.Model.Header(col), r.Inset(core.Symmetric(8, 0)), c.Theme().FontSize, core.TextLeft, c.Theme().Text)
		c.Border(core.Rect{X: r.X + r.W - 1, Y: r.Y, W: 1, H: r.H}, 1, c.Theme().Border)
	}
	c.PopClip()
	c.Line(core.Vec2{X: headerRect.X, Y: headerRect.Y + headerRect.H - 0.5}, core.Vec2{X: headerRect.X + headerRect.W, Y: headerRect.Y + headerRect.H - 0.5}, 1, c.Theme().Border)
	if v.Focused() {
		c.RoundedBorder(v.Bounds(), radius, 1, c.Theme().Accent)
	}
}

// SetSelected updates [VirtualTable.SelectedID], invalidates paint, and invokes [VirtualTable.OnSelect] if changed.
func (v *VirtualTable) SetSelected(id string) {
	setVirtualSelectedID(&v.State, &v.SelectedID, id, v.OnSelect)
}

// Handle processes row clicks, 2D wheel/touch scrolling, and Up/Down selection; implements [core.Component].
func (v *VirtualTable) Handle(e core.Event) bool {
	maxX, maxY := v.maxScroll()
	if consumed, suppressTap := v.touch.HandleTouch(v, v.Manager(), e, maxX > 0.5, maxY > 0.5, v.applyTouchScroll); consumed || suppressTap {
		return true
	}
	rows, cols, h, header, w := v.dimensions()
	switch e.Type {
	case core.PointerDown:
		if e.Button == core.MouseRight {
			if v.Bounds().Contains(e.X, e.Y) && e.Y >= v.Bounds().Y+header {
				i := int((e.Y - v.Bounds().Y - header + v.Offset) / h)
				if i >= 0 && i < rows {
					v.SetSelected(v.Model.ID(i))
				}
			}
			break
		}
		return e.Button == core.MouseLeft
	case core.PointerUp:
		if e.Button == core.MouseLeft && v.Pressed() && v.Bounds().Contains(e.X, e.Y) && e.Y >= v.Bounds().Y+header {
			i := int((e.Y - v.Bounds().Y - header + v.Offset) / h)
			if i >= 0 && i < rows {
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
		beforeX, beforeY := v.OffsetX, v.Offset
		maxY := core.MaxFloat32(0, float32(rows)*h-core.MaxFloat32(0, v.Bounds().H-header))
		maxX := core.MaxFloat32(0, float32(cols)*w-v.Bounds().W)
		if !v.smoothScrolling {
			v.targetY, v.targetX = v.Offset, v.OffsetX
		}
		v.targetY = core.ClampFloat32(v.targetY-e.Scroll.Y*48, 0, maxY)
		v.targetX = core.ClampFloat32(v.targetX-e.Scroll.X*48, 0, maxX)
		if v.Manager() == nil {
			v.Offset, v.OffsetX = v.targetY, v.targetX
			v.smoothScrolling = false
		} else {
			v.Offset = core.ClampFloat32(v.Offset+(v.targetY-v.Offset)*0.42, 0, maxY)
			v.OffsetX = core.ClampFloat32(v.OffsetX+(v.targetX-v.OffsetX)*0.42, 0, maxX)
			v.smoothScrolling = absFloat32(v.targetY-v.Offset) > 0.35 || absFloat32(v.targetX-v.OffsetX) > 0.35
		}
		if beforeX != v.OffsetX || beforeY != v.Offset || v.smoothScrolling {
			v.InvalidatePaint()
			return true
		}
	case core.KeyDown:
		if e.Key == core.KeyUpArrow || e.Key == core.KeyDownArrow {
			if rows == 0 {
				return false
			}
			step := 1
			if e.Key == core.KeyUpArrow {
				step = -1
			}
			i := stepSelectedIndex(rows, step, func(row int) bool {
				return v.Model.ID(row) == v.SelectedID
			})
			v.SetSelected(v.Model.ID(i))
			v.smoothScrolling = false
			v.touch.Cancel()
			v.Offset = core.ClampFloat32(v.Offset, 0, core.MaxFloat32(0, float32(rows)*h-core.MaxFloat32(0, v.Bounds().H-header)))
			v.Offset = scrollRowIntoView(v.Offset, float32(i)*h, h, v.Bounds().H-header)
			v.Arrange(v.Bounds())
			v.InvalidatePaint()
			return true
		}
	}
	return v.State.Handle(e)
}
