package widgets

import "github.com/banditmoscow1337/nativeforms/core"

// SwatchGrid renders a scrollable multi-column grid of color swatches with
// hover outlines, active selection ring, optional center indicator dot, and
// keyboard navigation.
type SwatchGrid struct {
	core.State
	Colors        []core.Color
	Selected      core.Color
	Columns       int
	CellSize      float32
	Gap           float32
	ScrollY       float32
	ShowActiveDot bool
	OnSelect      func(index int, color core.Color)

	hoveredIdx int
}

// NewSwatchGrid creates a [SwatchGrid] populated with palette colors.
func NewSwatchGrid(colors []core.Color, selected core.Color, onSelect func(index int, color core.Color)) *SwatchGrid {
	sg := &SwatchGrid{
		Colors:        append([]core.Color(nil), colors...),
		Selected:      selected,
		Columns:       8,
		CellSize:      24,
		Gap:           5,
		ShowActiveDot: true,
		OnSelect:      onSelect,
		hoveredIdx:    -1,
	}
	sg.Init(sg)
	sg.SetFocusable(true)
	sg.SetClip(true)
	return sg
}

// SetColors replaces the palette colors and invalidates layout.
func (sg *SwatchGrid) SetColors(colors []core.Color) {
	sg.Colors = append(sg.Colors[:0], colors...)
	sg.hoveredIdx = -1
	sg.InvalidateLayout()
}

// SetSelected updates [SwatchGrid.Selected] and invalidates paint if changed.
func (sg *SwatchGrid) SetSelected(color core.Color) {
	if core.SameRGB(sg.Selected, color) && sg.Selected.A == color.A {
		return
	}
	sg.Selected = color
	sg.InvalidatePaint()
}

// SelectedIndex returns the index of the first swatch matching [SwatchGrid.Selected] by RGB, or -1 if none matches.
func (sg *SwatchGrid) SelectedIndex() int {
	for i, c := range sg.Colors {
		if core.SameRGB(c, sg.Selected) {
			return i
		}
	}
	return -1
}

func (sg *SwatchGrid) cols() int {
	if sg.Columns > 0 {
		return sg.Columns
	}
	return 8
}

func (sg *SwatchGrid) cellMetrics(width float32) (cols int, cell float32, gap float32, rows int, contentH float32) {
	cols = sg.cols()
	gap = sg.Gap
	if gap < 0 {
		gap = 4
	}
	cell = sg.CellSize
	if cell <= 0 {
		cell = 24
	}
	if width > 0 {
		avail := core.MaxFloat32(0, width-float32(cols-1)*gap-4)
		if avail > 0 {
			cell = core.MaxFloat32(14, core.MinFloat32(32, avail/float32(cols)))
		}
	}
	n := len(sg.Colors)
	rows = (n + cols - 1) / cols
	if rows < 1 {
		rows = 1
	}
	contentH = float32(rows)*cell + float32(max(0, rows-1))*gap + 4
	return cols, cell, gap, rows, contentH
}

// Measure computes the swatch grid size from its column layout under constraints; implements [core.Component].
func (sg *SwatchGrid) Measure(constraints core.Constraints) core.Vec2 {
	w := constraints.Max.X
	if !constraints.HasMaxX() || w <= 0 {
		w = float32(sg.cols())*24 + float32(sg.cols()-1)*5 + 4
	}
	_, _, _, _, contentH := sg.cellMetrics(w)
	desiredH := core.MinFloat32(175, core.MaxFloat32(32, contentH))
	return core.MeasureWithState(&sg.State, core.Vec2{X: w, Y: desiredH}, constraints)
}

func (sg *SwatchGrid) maxScrollY() float32 {
	_, _, _, _, contentH := sg.cellMetrics(sg.Bounds().W)
	return core.MaxFloat32(0, contentH-sg.Bounds().H)
}

func (sg *SwatchGrid) indexAt(x, y float32) int {
	if !sg.Bounds().Contains(x, y) || len(sg.Colors) == 0 {
		return -1
	}
	cols, cell, gap, _, _ := sg.cellMetrics(sg.Bounds().W)
	stride := cell + gap
	relX := x - (sg.Bounds().X + 2)
	relY := y - (sg.Bounds().Y + 2) + sg.ScrollY
	if relX < 0 || relY < 0 {
		return -1
	}
	col := int(relX / stride)
	row := int(relY / stride)
	if col < 0 || col >= cols || relX-float32(col)*stride > cell || relY-float32(row)*stride > cell {
		return -1
	}
	idx := row*cols + col
	if idx < 0 || idx >= len(sg.Colors) {
		return -1
	}
	return idx
}

// Paint draws visible color swatches, hover outlines, and the active selection ring; implements [core.Component].
func (sg *SwatchGrid) Paint(canvas *core.Canvas) {
	if sg.Bounds().Empty() {
		return
	}
	sg.ScrollY = core.ClampFloat32(sg.ScrollY, 0, sg.maxScrollY())
	cols, cell, gap, _, _ := sg.cellMetrics(sg.Bounds().W)
	stride := cell + gap
	radius := core.MinFloat32(4, sg.EffectiveCornerRadius(canvas.Theme()))

	canvas.PushClip(sg.Bounds())
	defer canvas.PopClip()

	for i, c := range sg.Colors {
		col := i % cols
		row := i / cols
		x := sg.Bounds().X + 2 + float32(col)*stride
		y := sg.Bounds().Y + 2 + float32(row)*stride - sg.ScrollY
		if y+cell < sg.Bounds().Y || y > sg.Bounds().Y+sg.Bounds().H {
			continue
		}
		r := core.Rect{X: x, Y: y, W: cell, H: cell}
		canvas.RoundedRect(r, radius, c)
		chosen := core.SameRGB(c, sg.Selected)
		if chosen {
			canvas.RoundedBorder(r.Inset(core.All(-1)), radius+1, 2, core.RGBA(233, 243, 246, 255))
			if sg.ShowActiveDot {
				dot := core.Rect{X: r.X + r.W*0.5 - 2.5, Y: r.Y + r.H*0.5 - 2.5, W: 5, H: 5}
				canvas.RoundedRect(dot.Inset(core.All(-1)), 3.5, core.RGBA(0, 0, 0, 140))
				canvas.RoundedRect(dot, 2.5, core.RGBA(255, 255, 255, 255))
			}
		} else if i == sg.hoveredIdx && sg.Hovered() && sg.Enabled() {
			canvas.RoundedBorder(r, radius, 2, core.RGBA(255, 255, 255, 255))
		} else {
			canvas.RoundedBorder(r, radius, 1, core.RGBA(255, 255, 255, 28))
		}
	}
}

func (sg *SwatchGrid) selectIndex(idx int) bool {
	if idx < 0 || idx >= len(sg.Colors) {
		return false
	}
	c := sg.Colors[idx]
	sg.Selected = c
	sg.InvalidatePaint()
	if sg.OnSelect != nil {
		sg.OnSelect(idx, c)
	}
	return true
}

// Handle processes swatch clicks, wheel scrolling, and arrow-key navigation; implements [core.Component].
func (sg *SwatchGrid) Handle(event core.Event) bool {
	if !sg.Enabled() || len(sg.Colors) == 0 {
		return false
	}
	switch event.Type {
	case core.PointerMove:
		idx := sg.indexAt(event.X, event.Y)
		if idx != sg.hoveredIdx {
			sg.hoveredIdx = idx
			sg.InvalidatePaint()
		}
		return idx >= 0
	case core.PointerDown:
		if event.Button == core.MouseLeft && sg.Bounds().Contains(event.X, event.Y) {
			if idx := sg.indexAt(event.X, event.Y); idx >= 0 {
				return sg.selectIndex(idx)
			}
			return true
		}
	case core.PointerScroll:
		maxY := sg.maxScrollY()
		if maxY <= 0 {
			return false
		}
		next := core.ClampFloat32(sg.ScrollY-event.Scroll.Y*28, 0, maxY)
		if next != sg.ScrollY {
			sg.ScrollY = next
			sg.InvalidatePaint()
			return true
		}
	case core.KeyDown:
		cur := max(0, sg.SelectedIndex())
		cols := sg.cols()
		switch event.Key {
		case core.KeyRightArrow:
			return sg.selectIndex(min(len(sg.Colors)-1, cur+1))
		case core.KeyLeftArrow:
			return sg.selectIndex(max(0, cur-1))
		case core.KeyDownArrow:
			return sg.selectIndex(min(len(sg.Colors)-1, cur+cols))
		case core.KeyUpArrow:
			return sg.selectIndex(max(0, cur-cols))
		}
	}
	return sg.State.Handle(event)
}
