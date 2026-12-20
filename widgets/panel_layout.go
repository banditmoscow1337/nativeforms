package widgets

import "github.com/banditmoscow1337/nativeforms/core"

func (panel *Panel) arrangeStack(inner core.Rect) {
	panel.EnsureLayoutCapacity(len(panel.ChildrenSlice()))
	isVert := panel.Direction == core.Vertical
	mainAvailable := inner.W
	if isVert {
		mainAvailable = inner.H
	}
	reuseMeasured := panel.Manager() != nil && panel.measuredGen != 0 &&
		panel.measuredGen == panel.Manager().LayoutGeneration() &&
		len(panel.layoutChildren) == panel.measuredCount &&
		len(panel.layoutSizes) == panel.measuredCount &&
		((isVert && panel.measuredBoundX && panel.measuredInnerW == inner.W) ||
			(!isVert && panel.measuredBoundY && panel.measuredInnerH == inner.H))

	var children []core.Component
	var sizes []core.Vec2
	total := float32(0)
	if reuseMeasured {
		children = panel.layoutChildren
		sizes = panel.layoutSizes
		for i, child := range children {
			size := sizes[i]
			needRemeasure := false
			if isVert {
				if panel.measuredBoundY && size.Y >= panel.measuredInnerH && panel.measuredInnerH > 0 {
					needRemeasure = true
				}
			} else {
				if panel.measuredBoundX && size.X >= panel.measuredInnerW && panel.measuredInnerW > 0 {
					needRemeasure = true
				}
			}
			if needRemeasure {
				limits := core.Constraints{Max: core.Vec2{X: inner.W, Y: inner.H}}
				if isVert {
					limits.BoundedX = true
					limits.Max.Y = 0
				} else {
					limits.BoundedY = true
					limits.Max.X = 0
				}
				size = child.Measure(limits)
			}
			state := child.UIState()
			if state.FlexBasis() > 0 {
				if isVert {
					size.Y = state.FlexBasis()
				} else {
					size.X = state.FlexBasis()
				}
			}
			sizes[i] = size
			if isVert {
				total += size.Y + state.Margin().Top + state.Margin().Bottom
			} else {
				total += size.X + state.Margin().Left + state.Margin().Right
			}
		}
	} else {
		children = panel.layoutChildren[:0]
		sizes = panel.layoutSizes[:0]
		for _, child := range panel.ChildrenSlice() {
			if child == nil || !child.UIState().Visible() {
				continue
			}
			limits := core.Constraints{Max: core.Vec2{X: inner.W, Y: inner.H}}
			if isVert {
				limits.BoundedX = true
				limits.Max.Y = 0
			} else {
				limits.BoundedY = true
				limits.Max.X = 0
			}
			size := child.Measure(limits)
			state := child.UIState()
			if state.FlexBasis() > 0 {
				if isVert {
					size.Y = state.FlexBasis()
				} else {
					size.X = state.FlexBasis()
				}
			}
			children = append(children, child)
			sizes = append(sizes, size)
			if isVert {
				total += size.Y + state.Margin().Top + state.Margin().Bottom
			} else {
				total += size.X + state.Margin().Left + state.Margin().Right
			}
		}
		panel.layoutChildren, panel.layoutSizes = children, sizes
	}
	if len(children) > 1 {
		total += panel.Gap * float32(len(children)-1)
	}
	delta := mainAvailable - total
	weights := panel.layoutWeights[:len(children)]
	active := panel.layoutActive[:len(children)]
	weight := float32(0)
	hasFlexShrinkable := false
	if delta < 0 {
		for _, child := range children {
			st := child.UIState()
			if sh, set := st.FlexShrink(); st.Flex() > 0 && (!set || sh > 0) {
				hasFlexShrinkable = true
				break
			}
		}
	}
	for i, child := range children {
		state := child.UIState()
		if delta >= 0 {
			weights[i] = state.Flex()
		} else {
			shrink := float32(1)
			if sh, set := state.FlexShrink(); set {
				shrink = sh
			} else if hasFlexShrinkable && state.Flex() == 0 {
				shrink = 0
			}
			base := sizes[i].X
			if isVert {
				base = sizes[i].Y
			}
			weights[i] = shrink * base
		}
		active[i] = weights[i] > 0
		weight += weights[i]
	}
	remaining := delta
	for weight > 0 {
		frozen := false
		for i, child := range children {
			if !active[i] {
				continue
			}
			state := child.UIState()
			base, low, high := sizes[i].X, state.MinimumSize().X, state.MaximumSize().X
			if isVert {
				base, low, high = sizes[i].Y, state.MinimumSize().Y, state.MaximumSize().Y
			}
			if state.AutoSize() {
				low = 0
			}
			proposed := base + remaining*weights[i]/weight
			bounded := core.MaxFloat32(low, proposed)
			if high > 0 {
				bounded = core.MinFloat32(bounded, high)
			}
			if bounded != proposed {
				if isVert {
					sizes[i].Y = bounded
				} else {
					sizes[i].X = bounded
				}
				remaining -= bounded - base
				weight -= weights[i]
				active[i] = false
				frozen = true
			}
		}
		if frozen {
			continue
		}
		invWeight := remaining / weight
		for i := range children {
			if !active[i] {
				continue
			}
			if isVert {
				sizes[i].Y += weights[i] * invWeight
			} else {
				sizes[i].X += weights[i] * invWeight
			}
		}
		break
	}
	baseline := float32(0)
	if panel.Align == core.AlignBaseline && !isVert {
		for i, child := range children {
			height := child.Measure(core.Constraints{Max: core.Vec2{X: sizes[i].X, Y: inner.H}, BoundedX: true, BoundedY: true}).Y
			sizes[i].Y = height
			value := childBaseline(child, height)
			baseline = core.MaxFloat32(baseline, value+child.UIState().Margin().Top)
		}
	}
	cursor := inner.X
	if isVert {
		cursor = inner.Y
	}
	for i, child := range children {
		state := child.UIState()
		margin := state.Margin()
		size := sizes[i]
		crossAlign := panel.Align
		if state.AutoSize() && crossAlign == core.AlignStretch && state.Flex() == 0 {
			crossAlign = core.AlignStart
		}
		if !isVert {
			cursor += margin.Left
			cross := core.MaxFloat32(0, inner.H-margin.Top-margin.Bottom)
			y, height := alignCross(inner.Y+margin.Top, cross, size.Y, crossAlign)
			if panel.Align == core.AlignBaseline {
				y = inner.Y + baseline - childBaseline(child, size.Y)
				height = size.Y
			}
			child.Arrange(core.Rect{X: cursor, Y: y, W: core.MaxFloat32(0, size.X), H: height})
			cursor += size.X + margin.Right + panel.Gap
		} else {
			cursor += margin.Top
			cross := core.MaxFloat32(0, inner.W-margin.Left-margin.Right)
			x, width := alignCross(inner.X+margin.Left, cross, size.X, crossAlign)
			child.Arrange(core.Rect{X: x, Y: cursor, W: width, H: core.MaxFloat32(0, size.Y)})
			cursor += size.Y + margin.Bottom + panel.Gap
		}
	}
}

func childBaseline(child core.Component, fallbackHeight float32) float32 {
	if b, ok := child.(interface{ Baseline() float32 }); ok {
		return b.Baseline()
	}
	return fallbackHeight * 0.8
}

func arrangeOverlayChild(child core.Component, inner core.Rect) {
	state := child.UIState()
	available := inner.Inset(state.Margin())
	if state.Anchor() == core.AnchorFill {
		child.Arrange(core.Rect{
			X: available.X + state.Offset().X,
			Y: available.Y + state.Offset().Y,
			W: core.MaxFloat32(0, available.W-state.Offset().X),
			H: core.MaxFloat32(0, available.H-state.Offset().Y),
		})
		return
	}
	size := child.Measure(core.Constraints{Max: core.Vec2{X: available.W, Y: available.H}})
	x, y := available.X, available.Y
	switch state.Anchor() {
	case core.AnchorTop, core.AnchorCenter, core.AnchorBottom:
		x += (available.W - size.X) * 0.5
	case core.AnchorTopRight, core.AnchorRight, core.AnchorBottomRight:
		x += available.W - size.X
	}
	switch state.Anchor() {
	case core.AnchorLeft, core.AnchorCenter, core.AnchorRight:
		y += (available.H - size.Y) * 0.5
	case core.AnchorBottomLeft, core.AnchorBottom, core.AnchorBottomRight:
		y += available.H - size.Y
	}
	child.Arrange(core.Rect{X: x + state.Offset().X, Y: y + state.Offset().Y, W: size.X, H: size.Y})
}

func alignCross(start, available, requested float32, align core.Align) (position, size float32) {
	size = core.MinFloat32(requested, available)
	switch align {
	case core.AlignCenter:
		position = start + (available-size)*0.5
	case core.AlignEnd:
		position = start + available - size
	case core.AlignStretch:
		position = start
		size = available
	default:
		position = start
	}
	return
}
