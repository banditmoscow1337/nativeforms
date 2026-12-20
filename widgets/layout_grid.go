package widgets

import "github.com/banditmoscow1337/nativeforms/core"

// TrackMode specifies how a [Grid] row or column track computes its size.
type TrackMode uint8

const (
	// TrackAuto sizes the track to fit its children's intrinsic size.
	TrackAuto TrackMode = iota
	// TrackFixed sizes the track to a fixed logical pixel dimension.
	TrackFixed
	// TrackStar distributes remaining space proportionally by weight.
	TrackStar
)

// Track defines the sizing mode and value of a [Grid] row or column.
type Track struct {
	Mode  TrackMode
	Value float32
}
type gridItem struct {
	child                      core.Component
	row, col, rowSpan, colSpan int
}

// Grid arranges child components in a two-dimensional grid of rows and columns.
type Grid struct {
	core.State
	Columns, Rows     []Track
	ColumnGap, RowGap float32
	items             []gridItem

	colSizes   []float32
	rowSizes   []float32
	colOffsets []float32
	rowOffsets []float32
}

// NewGrid creates a [Grid] with the given column tracks and cell gap.
func NewGrid(columns ...Track) *Grid {
	g := &Grid{Columns: append([]Track(nil), columns...)}
	g.Init(g)
	return g
}

// AddAt places child at the given row and column with rowSpan and colSpan, expanding tracks as needed.
func (g *Grid) AddAt(child core.Component, row, col, rowSpan, colSpan int) {
	if child == nil || row < 0 || col < 0 {
		return
	}
	if core.SameComponent(child.UIState().Parent(), g) {
		g.Remove(child)
	}
	if rowSpan < 1 {
		rowSpan = 1
	}
	if colSpan < 1 {
		colSpan = 1
	}
	for len(g.Rows) < row+rowSpan {
		g.Rows = append(g.Rows, Track{Mode: TrackAuto})
	}
	for len(g.Columns) < col+colSpan {
		g.Columns = append(g.Columns, Track{Mode: TrackAuto})
	}
	g.items = append(g.items, gridItem{child, row, col, rowSpan, colSpan})
	g.State.Add(child)
}

// Remove detaches child from the grid and clears its cell placement, returning true if removed.
func (g *Grid) Remove(child core.Component) bool {
	if !g.State.Remove(child) {
		return false
	}
	for i := 0; i < len(g.items); i++ {
		if core.SameComponent(g.items[i].child, child) {
			g.items = append(g.items[:i], g.items[i+1:]...)
			i--
		}
	}
	return true
}

// AddRow appends a new two-column row containing label in column 0 and control in column 1.
func (g *Grid) AddRow(label, control core.Component) {
	row := len(g.Rows)
	g.AddAt(label, row, 0, 1, 1)
	g.AddAt(control, row, 1, 1, 1)
}

// NewForm creates a two-column [Grid] suited for label-and-control forms.
func NewForm(labelWidth float32) *Grid {
	first := Track{Mode: TrackAuto}
	if labelWidth > 0 {
		first = Track{Mode: TrackFixed, Value: labelWidth}
	}
	return NewGrid(first, Track{Mode: TrackStar, Value: 1})
}

func trackSizesInto(tracks []Track, dst []float32) []float32 {
	if cap(dst) < len(tracks) {
		dst = make([]float32, len(tracks))
	} else {
		dst = dst[:len(tracks)]
		clear(dst)
	}
	for i, t := range tracks {
		if t.Mode == TrackFixed {
			dst[i] = core.MaxFloat32(0, t.Value)
		}
	}
	return dst
}

func distributeTracks(tracks []Track, sizes []float32, space float32) {
	base := float32(0)
	weight := float32(0)
	for i, t := range tracks {
		base += sizes[i]
		if t.Mode == TrackStar {
			weight += core.MaxFloat32(0, t.Value)
		}
	}
	if weight > 0 && space > base {
		for i, t := range tracks {
			if t.Mode == TrackStar {
				sizes[i] += (space - base) * core.MaxFloat32(0, t.Value) / weight
			}
		}
	}
	if space < base {
		deficit := base - space
		for _, mode := range [...]TrackMode{TrackStar, TrackAuto} {
			capacity := float32(0)
			for i, t := range tracks {
				if t.Mode == mode {
					capacity += sizes[i]
				}
			}
			if capacity <= 0 {
				continue
			}
			reduce := core.MinFloat32(deficit, capacity)
			for i, t := range tracks {
				if t.Mode == mode {
					sizes[i] -= reduce * sizes[i] / capacity
				}
			}
			deficit -= reduce
			if deficit <= 0 {
				break
			}
		}
	}
}
func sumTracks(sizes []float32, gap float32) float32 {
	total := float32(0)
	for _, size := range sizes {
		total += size
	}
	if len(sizes) > 1 {
		total += float32(len(sizes)-1) * gap
	}
	return total
}

func expandTrackSpan(tracks []Track, sizes []float32, start, end int, required float32) {
	if start >= end {
		return
	}
	current := float32(0)
	for i := start; i < end; i++ {
		current += sizes[i]
	}
	if current < required {
		share := (required - current) / float32(end-start)
		for i := start; i < end; i++ {
			if tracks[i].Mode != TrackFixed {
				sizes[i] += share
			}
		}
	}
}

func (g *Grid) intrinsic() ([]float32, []float32) {
	cols := trackSizesInto(g.Columns, g.colSizes)
	rows := trackSizesInto(g.Rows, g.rowSizes)
	g.colSizes, g.rowSizes = cols, rows
	for _, item := range g.items {
		if !item.child.UIState().Visible() || !core.SameComponent(item.child.UIState().Parent(), g) {
			continue
		}
		size := item.child.Measure(core.Constraints{})
		margin := item.child.UIState().Margin()
		expandTrackSpan(g.Columns, cols, item.col, min(item.col+item.colSpan, len(cols)), size.X+margin.Left+margin.Right)
		expandTrackSpan(g.Rows, rows, item.row, min(item.row+item.rowSpan, len(rows)), size.Y+margin.Top+margin.Bottom)
	}
	return cols, rows
}

func (g *Grid) measureRowHeights(cols, rows []float32, includeColGap bool) {
	for _, item := range g.items {
		if !item.child.UIState().Visible() || !core.SameComponent(item.child.UIState().Parent(), g) {
			continue
		}
		width := float32(0)
		for i := item.col; i < min(item.col+item.colSpan, len(cols)); i++ {
			width += cols[i]
		}
		if includeColGap {
			width += g.ColumnGap * float32(max(0, item.colSpan-1))
		}
		margin := item.child.UIState().Margin()
		size := item.child.Measure(core.Constraints{Max: core.Vec2{X: core.MaxFloat32(0, width-margin.Left-margin.Right)}, BoundedX: true})
		height := size.Y + margin.Top + margin.Bottom
		rowEnd := min(item.row+item.rowSpan, len(rows))
		current := float32(0)
		for i := item.row; i < rowEnd; i++ {
			current += rows[i]
		}
		if height > current {
			share := (height - current) / float32(item.rowSpan)
			for i := item.row; i < rowEnd; i++ {
				if g.Rows[i].Mode != TrackFixed {
					rows[i] += share
				}
			}
		}
	}
}

// Measure computes the grid size from its tracks and children under c; implements [core.Component].
func (g *Grid) Measure(c core.Constraints) core.Vec2 {
	cols, rows := g.intrinsic()
	if c.HasMaxX() {
		distributeTracks(g.Columns, cols, core.MaxFloat32(0, c.Max.X-g.ColumnGap*float32(max(0, len(cols)-1))))
	}
	g.measureRowHeights(cols, rows, true)
	return core.MeasureWithState(&g.State, core.Vec2{X: sumTracks(cols, g.ColumnGap), Y: sumTracks(rows, g.RowGap)}, c)
}

// Arrange distributes grid tracks within bounds and positions each child cell; implements [core.Component].
func (g *Grid) Arrange(bounds core.Rect) {
	g.SetBounds(bounds)
	cols, rows := g.intrinsic()
	distributeTracks(g.Columns, cols, core.MaxFloat32(0, bounds.W-g.ColumnGap*float32(max(0, len(cols)-1))))
	g.measureRowHeights(cols, rows, false)
	distributeTracks(g.Rows, rows, core.MaxFloat32(0, bounds.H-g.RowGap*float32(max(0, len(rows)-1))))

	if cap(g.colOffsets) < len(cols)+1 {
		g.colOffsets = make([]float32, len(cols)+1)
	} else {
		g.colOffsets = g.colOffsets[:len(cols)+1]
	}
	colOffsets := g.colOffsets
	colOffsets[0] = bounds.X
	for i, w := range cols {
		colOffsets[i+1] = colOffsets[i] + w + g.ColumnGap
	}

	if cap(g.rowOffsets) < len(rows)+1 {
		g.rowOffsets = make([]float32, len(rows)+1)
	} else {
		g.rowOffsets = g.rowOffsets[:len(rows)+1]
	}
	rowOffsets := g.rowOffsets
	rowOffsets[0] = bounds.Y
	for i, h := range rows {
		rowOffsets[i+1] = rowOffsets[i] + h + g.RowGap
	}

	for _, item := range g.items {
		if !item.child.UIState().Visible() || !core.SameComponent(item.child.UIState().Parent(), g) {
			continue
		}
		colStart, colEnd := min(item.col, len(cols)), min(item.col+item.colSpan, len(cols))
		rowStart, rowEnd := min(item.row, len(rows)), min(item.row+item.rowSpan, len(rows))
		x, y := colOffsets[colStart], rowOffsets[rowStart]
		width := core.MaxFloat32(0, colOffsets[colEnd]-x-g.ColumnGap)
		height := core.MaxFloat32(0, rowOffsets[rowEnd]-y-g.RowGap)
		childRect := (core.Rect{X: x, Y: y, W: width, H: height}).Inset(item.child.UIState().Margin())
		if item.child.UIState().AutoSize() && item.child.UIState().Flex() == 0 {
			fit := item.child.Measure(core.Constraints{Max: core.Vec2{X: childRect.W, Y: childRect.H}, BoundedX: true, BoundedY: true})
			childRect.W = core.MinFloat32(childRect.W, fit.X)
			childRect.H = core.MinFloat32(childRect.H, fit.Y)
		}
		item.child.Arrange(childRect)
	}
}

// SplitPane divides space between two child components with a draggable divider.
type SplitPane struct {
	core.State
	First, Second       core.Component
	Direction           core.Direction
	Ratio               float32
	Divider             float32
	MinFirst, MinSecond float32
	dragging            bool
}

// NewSplitPane creates a [SplitPane] along direction containing first and second.
func NewSplitPane(direction core.Direction, first, second core.Component) *SplitPane {
	p := &SplitPane{Direction: direction, First: first, Second: second, Ratio: 0.5, Divider: 6}
	p.Init(p)
	p.Add(first, second)
	return p
}

// SetRatio clamps ratio to [0, 1], updates the split position, and invalidates layout.
func (p *SplitPane) SetRatio(ratio float32) {
	ratio = core.ClampFloat32(ratio, 0, 1)
	if p.Ratio == ratio {
		return
	}
	p.Ratio = ratio
	if !p.Bounds().Empty() {
		p.Arrange(p.Bounds())
		p.InvalidatePaint()
	} else {
		p.InvalidateLayout()
	}
}

// SetMinSizes sets the minimum pixel sizes for the first and second panes.
func (p *SplitPane) SetMinSizes(minFirst, minSecond float32) {
	minFirst = core.MaxFloat32(0, minFirst)
	minSecond = core.MaxFloat32(0, minSecond)
	if p.MinFirst == minFirst && p.MinSecond == minSecond {
		return
	}
	p.MinFirst, p.MinSecond = minFirst, minSecond
	p.InvalidateLayout()
}

// SetDivider sets the divider bar thickness in logical pixels.
func (p *SplitPane) SetDivider(divider float32) {
	divider = core.MaxFloat32(0, divider)
	if p.Divider == divider {
		return
	}
	p.Divider = divider
	p.InvalidateLayout()
}

func (p *SplitPane) visibleChildren() (firstVis, secondVis bool) {
	firstVis = p.First != nil && p.First.UIState().Visible()
	secondVis = p.Second != nil && p.Second.UIState().Visible()
	return firstVis, secondVis
}

// Measure computes the combined size of visible panes and divider under c; implements [core.Component].
func (p *SplitPane) Measure(c core.Constraints) core.Vec2 {
	firstVis, secondVis := p.visibleChildren()
	a, b := core.Vec2{}, core.Vec2{}
	if firstVis {
		a = p.First.Measure(c)
	}
	if secondVis {
		b = p.Second.Measure(c)
	}
	div := p.Divider
	if !firstVis || !secondVis {
		div = 0
	}
	if p.Direction == core.Vertical {
		return core.MeasureWithState(&p.State, core.Vec2{X: core.MaxFloat32(a.X, b.X), Y: a.Y + b.Y + div}, c)
	}
	return core.MeasureWithState(&p.State, core.Vec2{X: a.X + b.X + div, Y: core.MaxFloat32(a.Y, b.Y)}, c)
}

// Arrange splits r between [SplitPane.First] and [SplitPane.Second] according to [SplitPane.Ratio]; implements [core.Component].
func (p *SplitPane) Arrange(r core.Rect) {
	p.SetBounds(r)
	firstVis, secondVis := p.visibleChildren()
	if firstVis && !secondVis {
		p.First.Arrange(r)
		if p.Second != nil {
			p.Second.Arrange(core.Rect{X: r.X + r.W, Y: r.Y, W: 0, H: 0})
		}
		return
	}
	if !firstVis && secondVis {
		if p.First != nil {
			p.First.Arrange(core.Rect{X: r.X, Y: r.Y, W: 0, H: 0})
		}
		p.Second.Arrange(r)
		return
	}
	space := core.MaxFloat32(0, r.W-p.Divider)
	if p.Direction == core.Vertical {
		space = core.MaxFloat32(0, r.H-p.Divider)
	}
	minFirst := core.MinFloat32(p.MinFirst, space)
	maxFirst := core.MaxFloat32(minFirst, space-p.MinSecond)
	first := core.ClampFloat32(space*p.Ratio, minFirst, maxFirst)
	if space > 0 {
		p.Ratio = first / space
	}
	if p.Direction == core.Vertical {
		if p.First != nil {
			p.First.Arrange(core.Rect{X: r.X, Y: r.Y, W: r.W, H: first})
		}
		if p.Second != nil {
			p.Second.Arrange(core.Rect{X: r.X, Y: r.Y + first + p.Divider, W: r.W, H: core.MaxFloat32(0, space-first)})
		}
	} else {
		if p.First != nil {
			p.First.Arrange(core.Rect{X: r.X, Y: r.Y, W: first, H: r.H})
		}
		if p.Second != nil {
			p.Second.Arrange(core.Rect{X: r.X + first + p.Divider, Y: r.Y, W: core.MaxFloat32(0, space-first), H: r.H})
		}
	}
}

// Paint draws the divider bar when both panes are visible; implements [core.Component].
func (p *SplitPane) Paint(c *core.Canvas) {
	firstVis, secondVis := p.visibleChildren()
	if !firstVis || !secondVis {
		return
	}
	space := p.Bounds().W - p.Divider
	if p.Direction == core.Vertical {
		space = p.Bounds().H - p.Divider
	}
	start := core.MaxFloat32(0, space) * p.Ratio
	radius := p.EffectiveCornerRadius(c.Theme())
	if p.Direction == core.Vertical {
		c.RoundedRect(core.Rect{X: p.Bounds().X, Y: p.Bounds().Y + start, W: p.Bounds().W, H: p.Divider}, radius, c.Theme().Border)
	} else {
		c.RoundedRect(core.Rect{X: p.Bounds().X + start, Y: p.Bounds().Y, W: p.Divider, H: p.Bounds().H}, radius, c.Theme().Border)
	}
}

// Handle processes pointer dragging on the divider bar; implements [core.Component].
func (p *SplitPane) Handle(e core.Event) bool {
	firstVis, secondVis := p.visibleChildren()
	if !firstVis || !secondVis {
		p.dragging = false
		return p.State.Handle(e)
	}
	coord := e.X - p.Bounds().X
	space := p.Bounds().W - p.Divider
	if p.Direction == core.Vertical {
		coord = e.Y - p.Bounds().Y
		space = p.Bounds().H - p.Divider
	}
	start := space * p.Ratio
	switch e.Type {
	case core.PointerDown:
		if e.Button == core.MouseLeft && coord >= start-2 && coord <= start+p.Divider+2 {
			p.dragging = true
			return true
		}
	case core.PointerMove:
		if p.dragging && space > 0 {
			p.Ratio = core.ClampFloat32(coord-p.Divider/2, p.MinFirst, core.MaxFloat32(p.MinFirst, space-p.MinSecond)) / space
			p.Arrange(p.Bounds())
			p.InvalidatePaint()
			return true
		}
	case core.PointerUp:
		if p.dragging && e.Button == core.MouseLeft {
			p.dragging = false
			return true
		}
	}
	return p.State.Handle(e)
}
