package widgets

import "github.com/banditmoscow1337/nativeforms/core"

// Wrap arranges visible child components horizontally in a flow layout,
// wrapping onto new rows whenever the next child would exceed the available width.
type Wrap struct {
	core.State
	GapX, GapY float32
	Padding    core.Insets
	Align      core.Align
}

// NewWrap creates a horizontal flow [Wrap] container with horizontal and vertical gaps.
func NewWrap(gapX, gapY float32, children ...core.Component) *Wrap {
	w := &Wrap{
		GapX: core.MaxFloat32(0, gapX),
		GapY: core.MaxFloat32(0, gapY),
	}
	w.Init(w)
	if len(children) > 0 {
		w.Add(children...)
	}
	return w
}

// SetGap sets the horizontal and vertical spacing between wrapped children and invalidates layout.
func (w *Wrap) SetGap(gapX, gapY float32) {
	gapX = core.MaxFloat32(0, gapX)
	gapY = core.MaxFloat32(0, gapY)
	if w.GapX == gapX && w.GapY == gapY {
		return
	}
	w.GapX, w.GapY = gapX, gapY
	w.InvalidateLayout()
}

// SetPadding sets the inner padding insets and invalidates layout.
func (w *Wrap) SetPadding(padding core.Insets) {
	if w.Padding == padding {
		return
	}
	w.Padding = padding
	w.InvalidateLayout()
}

// SetAlign sets the vertical alignment of children within each wrapped row and invalidates layout.
func (w *Wrap) SetAlign(align core.Align) {
	if w.Align == align {
		return
	}
	w.Align = align
	w.InvalidateLayout()
}

// Measure computes the wrapped flow size of visible children under c; implements [core.Component].
func (w *Wrap) Measure(c core.Constraints) core.Vec2 {
	availW := float32(0)
	if c.HasMaxX() {
		availW = core.MaxFloat32(0, c.Max.X-w.Padding.Left-w.Padding.Right)
	}
	var totalW, totalH float32
	var rowW, rowH float32
	rowCount := 0
	rowIdx := 0

	for _, child := range w.ChildrenSlice() {
		if child == nil || !child.UIState().Visible() {
			continue
		}
		margin := child.UIState().Margin()
		childC := core.Constraints{}
		if c.HasMaxX() {
			childC.Max.X = core.MaxFloat32(0, availW-margin.Left-margin.Right)
			childC.BoundedX = true
		}
		sz := child.Measure(childC)
		itemW := sz.X + margin.Left + margin.Right
		itemH := sz.Y + margin.Top + margin.Bottom

		if rowCount > 0 && c.HasMaxX() && rowW+w.GapX+itemW > availW {
			totalW = core.MaxFloat32(totalW, rowW)
			if rowIdx > 0 {
				totalH += w.GapY
			}
			totalH += rowH
			rowIdx++
			rowW = itemW
			rowH = itemH
			rowCount = 1
		} else {
			if rowCount > 0 {
				rowW += w.GapX
			}
			rowW += itemW
			rowH = core.MaxFloat32(rowH, itemH)
			rowCount++
		}
	}
	if rowCount > 0 {
		totalW = core.MaxFloat32(totalW, rowW)
		if rowIdx > 0 {
			totalH += w.GapY
		}
		totalH += rowH
	}
	natural := core.Vec2{
		X: totalW + w.Padding.Left + w.Padding.Right,
		Y: totalH + w.Padding.Top + w.Padding.Bottom,
	}
	return core.MeasureWithState(&w.State, natural, c)
}

type wrapMeasuredChild struct {
	child  core.Component
	size   core.Vec2
	margin core.Insets
}

// Arrange flows visible children into wrapped horizontal rows within bounds; implements [core.Component].
func (w *Wrap) Arrange(bounds core.Rect) {
	w.SetBounds(bounds)
	inner := bounds.Inset(w.Padding)
	children := w.ChildrenSlice()
	if len(children) == 0 {
		return
	}

	var stack [32]wrapMeasuredChild
	row := stack[:0]
	rowW, rowH := float32(0), float32(0)
	y := inner.Y

	flushRow := func() {
		if len(row) == 0 {
			return
		}
		x := inner.X
		for i, item := range row {
			if i > 0 {
				x += w.GapX
			}
			itemW := item.size.X
			itemH := item.size.Y
			cy := y + item.margin.Top
			availH := core.MaxFloat32(0, rowH-item.margin.Top-item.margin.Bottom)
			switch w.Align {
			case core.AlignCenter:
				cy += (availH - itemH) * 0.5
			case core.AlignEnd:
				cy += availH - itemH
			case core.AlignStretch:
				itemH = availH
			}
			item.child.Arrange(core.Rect{
				X: x + item.margin.Left,
				Y: cy,
				W: core.MinFloat32(itemW, core.MaxFloat32(0, inner.X+inner.W-(x+item.margin.Left)-item.margin.Right)),
				H: core.MaxFloat32(0, itemH),
			})
			x += item.size.X + item.margin.Left + item.margin.Right
		}
		y += rowH + w.GapY
		row = row[:0]
		rowW, rowH = 0, 0
	}

	for _, child := range children {
		if child == nil || !child.UIState().Visible() {
			continue
		}
		margin := child.UIState().Margin()
		childC := core.Constraints{
			Max:      core.Vec2{X: core.MaxFloat32(0, inner.W-margin.Left-margin.Right)},
			BoundedX: true,
		}
		sz := child.Measure(childC)
		itemW := sz.X + margin.Left + margin.Right
		itemH := sz.Y + margin.Top + margin.Bottom
		if len(row) > 0 && rowW+w.GapX+itemW > inner.W {
			flushRow()
		}
		if len(row) > 0 {
			rowW += w.GapX
		}
		rowW += itemW
		rowH = core.MaxFloat32(rowH, itemH)
		row = append(row, wrapMeasuredChild{child: child, size: sz, margin: margin})
	}
	flushRow()
}
