package widgets

import "github.com/banditmoscow1337/nativeforms/core"

// Panel is a flex-style container that lays out children horizontally or vertically.
type Panel struct {
	core.State
	Direction      core.Direction
	Align          core.Align
	Gap            float32
	Padding        core.Insets
	Background     core.Color
	BackgroundRole core.ThemeColorRole
	Border         core.Color
	BorderRole     core.ThemeColorRole
	BorderWidth    float32
	CornerRadius   float32

	layoutChildren []core.Component
	layoutSizes    []core.Vec2
	layoutWeights  []float32
	layoutActive   []bool

	measuredGen    uint64
	measuredInnerW float32
	measuredInnerH float32
	measuredBoundX bool
	measuredBoundY bool
	measuredCount  int
}

// NewPanel creates a [Panel] with an optional layout direction (defaulting to vertical).
func NewPanel(direction ...core.Direction) *Panel {
	panel := &Panel{Align: core.AlignStretch}
	if len(direction) > 0 {
		panel.Direction = direction[0]
	}
	panel.Init(panel)
	return panel
}

// NewStack creates a [Panel] with the given layout direction and child gap.
func NewStack(direction core.Direction, gap float32) *Panel {
	panel := NewPanel(direction)
	panel.Gap = gap
	return panel
}

// SetDirection sets the child layout [core.Direction] and invalidates layout.
func (panel *Panel) SetDirection(direction core.Direction) {
	if panel.Direction == direction {
		return
	}
	panel.Direction = direction
	panel.InvalidateLayout()
}

// SetAlign sets the cross-axis child [core.Align] and invalidates layout.
func (panel *Panel) SetAlign(align core.Align) {
	if panel.Align == align {
		return
	}
	panel.Align = align
	panel.InvalidateLayout()
}

// SetGap sets the spacing between adjacent children and invalidates layout.
func (panel *Panel) SetGap(gap float32) {
	if panel.Gap == gap {
		return
	}
	panel.Gap = gap
	panel.InvalidateLayout()
}

// SetPadding sets inner container padding and invalidates layout.
func (panel *Panel) SetPadding(padding core.Insets) {
	if panel.Padding == padding {
		return
	}
	panel.Padding = padding
	panel.InvalidateLayout()
}

// SetBackground sets an explicit fill color, clearing [Panel.BackgroundRole], and invalidates paint.
func (panel *Panel) SetBackground(color core.Color) {
	if panel.Background == color && panel.BackgroundRole == core.ThemeRoleNone {
		return
	}
	panel.Background = color
	panel.BackgroundRole = core.ThemeRoleNone
	panel.InvalidatePaint()
}

// SetBackgroundRole binds the fill color to a semantic [core.ThemeColorRole] and invalidates paint.
func (panel *Panel) SetBackgroundRole(role core.ThemeColorRole) {
	panel.BackgroundRole = role
	if c, ok := panel.Theme().ColorForRole(role); ok {
		panel.Background = c
	}
	panel.InvalidatePaint()
}

// SetBorder sets an explicit border color and width, clearing [Panel.BorderRole], and invalidates paint.
func (panel *Panel) SetBorder(color core.Color, width float32) {
	if panel.Border == color && panel.BorderWidth == width && panel.BorderRole == core.ThemeRoleNone {
		return
	}
	panel.Border = color
	panel.BorderWidth = width
	panel.BorderRole = core.ThemeRoleNone
	panel.InvalidatePaint()
}

// SetBorderRole binds the border color to a semantic [core.ThemeColorRole] and invalidates paint.
func (panel *Panel) SetBorderRole(role core.ThemeColorRole, width float32) {
	panel.BorderRole = role
	panel.BorderWidth = width
	if c, ok := panel.Theme().ColorForRole(role); ok {
		panel.Border = c
	}
	panel.InvalidatePaint()
}

// EnsureLayoutCapacity implements [core.LayoutCapacityReserver].
func (panel *Panel) EnsureLayoutCapacity(n int) {
	if n <= 0 {
		return
	}
	if cap(panel.layoutChildren) < n {
		panel.layoutChildren = make([]core.Component, 0, n)
	}
	if cap(panel.layoutSizes) < n {
		panel.layoutSizes = make([]core.Vec2, 0, n)
	}
	if cap(panel.layoutWeights) < n {
		panel.layoutWeights = make([]float32, n)
	}
	if cap(panel.layoutActive) < n {
		panel.layoutActive = make([]bool, n)
	}
}

// Measure implements [core.Component], measuring visible children according to [Panel.Direction].
func (panel *Panel) Measure(constraints core.Constraints) core.Vec2 {
	panel.EnsureLayoutCapacity(len(panel.ChildrenSlice()))
	innerMax := core.Vec2{
		X: core.MaxFloat32(0, constraints.Max.X-panel.Padding.Left-panel.Padding.Right),
		Y: core.MaxFloat32(0, constraints.Max.Y-panel.Padding.Top-panel.Padding.Bottom),
	}
	childConstraints := core.Constraints{Max: innerMax, BoundedX: constraints.HasMaxX(), BoundedY: constraints.HasMaxY()}
	visibleCount := 0
	content := core.Vec2{}
	children := panel.layoutChildren[:0]
	sizes := panel.layoutSizes[:0]

	for _, child := range panel.ChildrenSlice() {
		if child == nil || !child.UIState().Visible() {
			continue
		}
		visibleCount++
		size := child.Measure(childConstraints)
		children = append(children, child)
		sizes = append(sizes, size)
		margin := child.UIState().Margin()
		outerW := size.X + margin.Left + margin.Right
		outerH := size.Y + margin.Top + margin.Bottom
		switch panel.Direction {
		case core.Horizontal:
			content.X += outerW
			content.Y = core.MaxFloat32(content.Y, outerH)
		case core.Vertical:
			content.X = core.MaxFloat32(content.X, outerW)
			content.Y += outerH
		default:
			content.X = core.MaxFloat32(content.X, outerW)
			content.Y = core.MaxFloat32(content.Y, outerH)
		}
	}
	panel.layoutChildren, panel.layoutSizes = children, sizes
	if panel.Manager() != nil {
		panel.measuredGen = panel.Manager().LayoutGeneration()
		panel.measuredInnerW = innerMax.X
		panel.measuredInnerH = innerMax.Y
		panel.measuredBoundX = childConstraints.BoundedX
		panel.measuredBoundY = childConstraints.BoundedY
		panel.measuredCount = visibleCount
	} else {
		panel.measuredGen = 0
	}
	if visibleCount > 1 && panel.Direction != core.Overlay {
		gap := panel.Gap * float32(visibleCount-1)
		if panel.Direction == core.Horizontal {
			content.X += gap
		} else {
			content.Y += gap
		}
	}

	content.X += panel.Padding.Left + panel.Padding.Right
	content.Y += panel.Padding.Top + panel.Padding.Bottom
	return core.MeasureWithState(&panel.State, content, constraints)
}

// Arrange implements [core.Component], positioning children in overlay or flex-stack order.
func (panel *Panel) Arrange(rect core.Rect) {
	panel.SetBounds(rect)
	inner := rect.Inset(panel.Padding)
	if panel.Direction == core.Overlay {
		for _, child := range panel.ChildrenSlice() {
			if child != nil && child.UIState().Visible() {
				arrangeOverlayChild(child, inner)
			}
		}
		return
	}
	panel.arrangeStack(inner)
}

func (panel *Panel) effectiveRadius(theme *core.Theme) float32 {
	if panel.CornerRadius > 0 {
		return panel.CornerRadius
	}
	return panel.EffectiveCornerRadius(theme)
}

// Paint implements [core.Component], rendering the panel background and border unless frameless.
func (panel *Panel) Paint(canvas *core.Canvas) {
	if panel.Frameless() {
		return
	}
	radius := panel.effectiveRadius(canvas.Theme())
	bg := panel.Background
	if bg.A <= 0 && panel.BackgroundRole != core.ThemeRoleNone && canvas.Theme() != nil {
		if c, ok := canvas.Theme().ColorForRole(panel.BackgroundRole); ok {
			bg = c
		}
	}
	if bg.A > 0 {
		canvas.RoundedRect(panel.Bounds(), radius, bg)
	}
	bd := panel.Border
	if bd.A <= 0 && panel.BorderRole != core.ThemeRoleNone && canvas.Theme() != nil {
		if c, ok := canvas.Theme().ColorForRole(panel.BorderRole); ok {
			bd = c
		}
	}
	if panel.BorderWidth > 0 && bd.A > 0 {
		canvas.RoundedBorder(panel.Bounds(), radius, panel.BorderWidth, bd)
	}
}

// Spacer is an empty flexible component that expands to fill available layout space.
type Spacer struct{ core.State }

// NewSpacer creates a [Spacer] with the given flex weight.
func NewSpacer(width, height float32) *Spacer {
	spacer := &Spacer{}
	spacer.Init(spacer)
	spacer.SetPreferredSize(core.Vec2{X: width, Y: height})
	return spacer
}

// ApplyTheme implements [core.ThemeApplier], migrating role-bound background and border colors.
func (p *Panel) ApplyTheme(prev, next core.Theme) {
	defDark := core.DefaultTheme()
	defLight := core.LightTheme()
	if p.BackgroundRole == core.ThemeRoleNone && p.Background.A > 0 {
		p.BackgroundRole = core.InferPanelBackgroundRole(p.Background, prev, defDark, defLight)
	}
	if c, ok := next.ColorForRole(p.BackgroundRole); ok {
		p.Background = c
	}
	if p.BorderRole == core.ThemeRoleNone && p.Border.A > 0 {
		p.BorderRole = core.InferBorderRole(p.Border, prev, defDark, defLight)
	}
	if c, ok := next.ColorForRole(p.BorderRole); ok {
		p.Border = c
	}
}
