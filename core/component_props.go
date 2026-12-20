package core

// ThemeColorRole identifies a semantic color slot in a Theme so panels and
// labels can migrate deterministically across arbitrary custom themes without
// relying on RGB heuristics.
type ThemeColorRole uint8

// Semantic [ThemeColorRole] slots mapped by [Theme.ColorForRole].
const (
	ThemeRoleNone ThemeColorRole = iota
	ThemeRolePanel
	ThemeRolePanelAlt
	ThemeRoleHeader
	ThemeRoleControl
	ThemeRoleTooltip
	ThemeRoleBorder
	ThemeRoleAccent
	ThemeRoleText
	ThemeRoleMutedText
	ThemeRoleDanger
	ThemeRoleSelection
)

// ColorForRole returns the Theme's color for the given semantic role.
func (t Theme) ColorForRole(role ThemeColorRole) (Color, bool) {
	switch role {
	case ThemeRolePanel:
		return t.Panel, true
	case ThemeRolePanelAlt:
		return t.PanelAlt, true
	case ThemeRoleHeader:
		return t.Header, true
	case ThemeRoleControl:
		return t.Control, true
	case ThemeRoleTooltip:
		return t.Tooltip, true
	case ThemeRoleBorder:
		return t.Border, true
	case ThemeRoleAccent:
		return t.Accent, true
	case ThemeRoleText:
		return t.Text, true
	case ThemeRoleMutedText:
		return t.MutedText, true
	case ThemeRoleDanger:
		return t.Danger, true
	case ThemeRoleSelection:
		return t.Selection, true
	default:
		return Color{}, false
	}
}

// Parent returns the parent [Component], or nil for root and detached nodes.
func (state *State) Parent() Component { return state.parent }

// Bounds returns the component's last arranged rectangle in logical pixels.
func (state *State) Bounds() Rect { return state.rect }

// Visible reports whether the component participates in layout, painting, and input.
func (state *State) Visible() bool { return !state.hidden }

// Enabled reports whether the component accepts user interaction.
func (state *State) Enabled() bool { return !state.disabled }

// Focusable reports whether the component can receive keyboard focus.
func (state *State) Focusable() bool { return state.focusable }

// Hovered reports whether the pointer is currently over the component.
func (state *State) Hovered() bool { return state.hovered }

// Pressed reports whether the primary pointer button is currently pressed on the component.
func (state *State) Pressed() bool { return state.pressed }

// Focused reports whether the component currently holds keyboard focus.
func (state *State) Focused() bool { return state.focused }

// Clipped reports whether painting and hit-testing of children are clipped to [State.Bounds].
func (state *State) Clipped() bool { return state.clip }

// Frameless reports whether the component suppresses its default border and background chrome.
func (state *State) Frameless() bool { return state.frameless }

// CornerRadius returns the explicit corner rounding radius in logical pixels.
func (state *State) CornerRadius() float32 { return state.cornerRadius }

// AutoSize reports whether the component automatically sizes itself to fit its text.
func (state *State) AutoSize() bool { return state.autoSize }

// Flex returns the flex grow factor used by flex containers.
func (state *State) Flex() float32 { return state.flex }

// Margin returns the outer spacing around the component.
func (state *State) Margin() Insets { return state.margin }

// PreferredSize returns the explicit preferred dimensions (zero axes use natural size).
func (state *State) PreferredSize() Vec2 { return state.preferred }

// MinimumSize returns the minimum size enforced during measurement.
func (state *State) MinimumSize() Vec2 { return state.minimum }

// MaximumSize returns the maximum size enforced during measurement (zero axes are unbounded).
func (state *State) MaximumSize() Vec2 { return state.maximum }

// Theme returns the component's applied [Theme], or [DefaultTheme] if none was applied.
func (state *State) Theme() Theme {
	if state.themed {
		return state.theme
	}
	return DefaultTheme()
}

// EffectiveCornerRadius returns the resolved corner radius, preferring the
// component's own radius, then theme, then the state's applied theme.
func (state *State) EffectiveCornerRadius(theme *Theme) float32 {
	if state.cornerRadius > 0 {
		return state.cornerRadius
	}
	if theme != nil && theme.CornerRadius > 0 {
		return theme.CornerRadius
	}
	if state.themed && state.theme.CornerRadius > 0 {
		return state.theme.CornerRadius
	}
	return 0
}

// SetVisible toggles visibility, clearing subtree interaction when hiding and
// invalidating layout.
func (state *State) SetVisible(visible bool) {
	if state.hidden == !visible {
		return
	}
	if !visible && state.manager != nil {
		state.manager.ClearSubtreeInteraction(state)
	}
	state.hidden = !visible
	state.InvalidateLayout()
}

// SetEnabled toggles interactivity, clearing subtree interaction when disabling
// and invalidating paint.
func (state *State) SetEnabled(enabled bool) {
	if state.disabled == !enabled {
		return
	}
	if !enabled && state.manager != nil {
		state.manager.ClearSubtreeInteraction(state)
	}
	state.disabled = !enabled
	state.InvalidatePaint()
}

// SetFocusable controls whether the component can receive keyboard focus,
// clearing focus if disabled while focused, and invalidating paint.
func (state *State) SetFocusable(focusable bool) {
	state.focusable = focusable
	if !focusable && state.manager != nil && SameComponent(state.owner, state.manager.focused) {
		state.manager.SetFocus(nil)
	}
	state.InvalidatePaint()
}

// SetClip enables or disables clipping children to [State.Bounds] and invalidates paint.
func (state *State) SetClip(clip bool) { state.clip = clip; state.InvalidatePaint() }

// SetFrameless toggles frameless rendering and invalidates paint.
func (state *State) SetFrameless(frameless bool) {
	if state.frameless == frameless {
		return
	}
	state.frameless = frameless
	state.InvalidatePaint()
}

// SetCornerRadius sets the corner rounding radius in logical pixels.
func (state *State) SetCornerRadius(radius float32) {
	radius = MaxFloat32(0, radius)
	if state.cornerRadius == radius {
		return
	}
	state.cornerRadius = radius
	state.InvalidatePaint()
}

// SetAutoSize enables or disables automatic element resizing to fit its text
// whenever the text changes or layout is measured.
func (state *State) SetAutoSize(autoSize bool) {
	if state.autoSize == autoSize {
		return
	}
	state.autoSize = autoSize
	state.InvalidateLayout()
}

// SizeToText measures the element's natural text-fitted size on demand,
// updates its preferred and current bounds to fit the text, and invalidates layout.
func (state *State) SizeToText() Vec2 {
	var desired Vec2
	if state.owner != nil {
		if m, ok := state.owner.(TextSizeMeasurer); ok {
			desired = m.MeasureTextSize()
		} else {
			prevAuto := state.autoSize
			state.autoSize = true
			desired = state.owner.Measure(Constraints{})
			state.autoSize = prevAuto
		}
	}
	if state.maximum.X > 0 {
		desired.X = MinFloat32(desired.X, state.maximum.X)
	}
	if state.maximum.Y > 0 {
		desired.Y = MinFloat32(desired.Y, state.maximum.Y)
	}
	state.preferred = desired
	if state.minimum.X > desired.X {
		state.minimum.X = desired.X
	}
	if state.minimum.Y > desired.Y {
		state.minimum.Y = desired.Y
	}
	state.rect.W = desired.X
	state.rect.H = desired.Y
	state.InvalidateLayout()
	return desired
}

// SetFlex sets the non-negative flex grow factor and invalidates layout.
func (state *State) SetFlex(flex float32) { state.flex = MaxFloat32(0, flex); state.InvalidateLayout() }

// SetFlexBasis sets the non-negative flex basis size and invalidates layout.
func (state *State) SetFlexBasis(basis float32) {
	state.basis = MaxFloat32(0, basis)
	state.InvalidateLayout()
}

// SetFlexShrink sets the non-negative flex shrink factor and invalidates layout.
func (state *State) SetFlexShrink(shrink float32) {
	state.shrink = MaxFloat32(0, shrink)
	state.shrinkSet = true
	state.InvalidateLayout()
}

// SetMargin sets the outer spacing around the component and invalidates layout.
func (state *State) SetMargin(margin Insets) { state.margin = margin; state.InvalidateLayout() }

// SetHitPadding expands the component's pointer hit-test region beyond its visual Bounds.
func (state *State) SetHitPadding(padding Insets) { state.hitPadding = clampInsets(padding) }

// HitPadding returns the extra pointer hit-test padding around Bounds.
func (state *State) HitPadding() Insets { return state.hitPadding }

// SetMinHitSize enforces a minimum pointer hit-test size (e.g., 44x44 dp on touch) centered on Bounds.
func (state *State) SetMinHitSize(size Vec2) {
	state.minHitSize = Vec2{X: MaxFloat32(0, size.X), Y: MaxFloat32(0, size.Y)}
}

// MinHitSize returns the minimum pointer hit-test size enforced by HitBounds.
func (state *State) MinHitSize() Vec2 { return state.minHitSize }

// SetOffset sets the overlay position offset and invalidates layout.
func (state *State) SetOffset(offset Vec2) { state.offset = offset; state.InvalidateLayout() }

// SetAnchor sets the overlay [Anchor] alignment and invalidates layout.
func (state *State) SetAnchor(anchor Anchor) { state.anchor = anchor; state.InvalidateLayout() }

// SetPreferredSize sets the preferred component size and invalidates layout.
func (state *State) SetPreferredSize(size Vec2) { state.preferred = size; state.InvalidateLayout() }

// SetMinimumSize sets the minimum component size and invalidates layout.
func (state *State) SetMinimumSize(size Vec2) { state.minimum = size; state.InvalidateLayout() }

// SetMaximumSize sets the maximum component size and invalidates layout.
func (state *State) SetMaximumSize(size Vec2) { state.maximum = size; state.InvalidateLayout() }

// SetEventHandler installs a custom event interceptor run before default handling.
func (state *State) SetEventHandler(fn func(Event) bool) { state.onEvent = fn }

// SetTooltip sets the hover tooltip text displayed for the component.
func (state *State) SetTooltip(text string) { state.tooltip = text }

// Tooltip returns the component's hover tooltip text.
func (state *State) Tooltip() string { return state.tooltip }

// HitBounds returns the effective pointer hit-test rectangle, expanding Bounds
// by HitPadding and symmetrically enforcing MinHitSize (e.g., 44x44 dp on touch).
func (state *State) HitBounds() Rect {
	r := state.rect
	if r.Empty() {
		return r
	}
	if state.hitPadding != (Insets{}) {
		r.X -= state.hitPadding.Left
		r.Y -= state.hitPadding.Top
		r.W += state.hitPadding.Left + state.hitPadding.Right
		r.H += state.hitPadding.Top + state.hitPadding.Bottom
	}
	if state.minHitSize.X > 0 && r.W < state.minHitSize.X {
		extra := (state.minHitSize.X - r.W) * 0.5
		r.X -= extra
		r.W = state.minHitSize.X
	}
	if state.minHitSize.Y > 0 && r.H < state.minHitSize.Y {
		extra := (state.minHitSize.Y - r.H) * 0.5
		r.Y -= extra
		r.H = state.minHitSize.Y
	}
	return r
}

// HitContains reports whether (x, y) lies inside the component's HitBounds.
func (state *State) HitContains(x, y float32) bool {
	return state.HitBounds().Contains(x, y)
}

func (state *State) hasHitExpansion() bool {
	return state.hitPadding != (Insets{}) || state.minHitSize.X > 0 || state.minHitSize.Y > 0
}

// InvalidateLayout marks the owning [Manager] as needing a layout pass.
func (state *State) InvalidateLayout() {
	if state.manager != nil {
		state.manager.InvalidateLayout()
	}
}

// InvalidatePaint marks the owning [Manager] as needing a repaint.
func (state *State) InvalidatePaint() {
	if state.manager != nil {
		state.manager.InvalidatePaint()
	}
}

// BindTree recursively binds component and its descendants to parent and manager.
func BindTree(component Component, parent Component, manager *Manager) {
	if component == nil {
		return
	}
	state := component.UIState()
	state.owner = component
	state.parent = parent
	state.manager = manager
	if manager != nil {
		if r, ok := component.(LayoutCapacityReserver); ok && len(state.children) > 0 {
			r.EnsureLayoutCapacity(len(state.children))
		}
	}
	for _, child := range state.children {
		BindTree(child, component, manager)
	}
}

// SameRGB reports whether a and b are both non-transparent with identical RGB channels.
func SameRGB(a, b Color) bool {
	return a.A > 0 && b.A > 0 && a.R == b.R && a.G == b.G && a.B == b.B
}

func matchesThemeSlot(c, prev, dark, light Color) bool {
	return SameRGB(c, prev) || SameRGB(c, dark) || SameRGB(c, light)
}

// InferPanelBackgroundRole matches bg against panel background slots in prev,
// dark, and light themes, returning [ThemeRoleNone] if no slot matches.
func InferPanelBackgroundRole(bg Color, prev, dark, light Theme) ThemeColorRole {
	switch {
	case matchesThemeSlot(bg, prev.Panel, dark.Panel, light.Panel):
		return ThemeRolePanel
	case matchesThemeSlot(bg, prev.PanelAlt, dark.PanelAlt, light.PanelAlt):
		return ThemeRolePanelAlt
	case matchesThemeSlot(bg, prev.Header, dark.Header, light.Header):
		return ThemeRoleHeader
	case matchesThemeSlot(bg, prev.Control, dark.Control, light.Control):
		return ThemeRoleControl
	case matchesThemeSlot(bg, prev.Tooltip, dark.Tooltip, light.Tooltip):
		return ThemeRoleTooltip
	default:
		return ThemeRoleNone
	}
}

// InferBorderRole matches bd against border and accent slots in prev, dark,
// and light themes, returning [ThemeRoleNone] if no slot matches.
func InferBorderRole(bd Color, prev, dark, light Theme) ThemeColorRole {
	switch {
	case matchesThemeSlot(bd, prev.Border, dark.Border, light.Border):
		return ThemeRoleBorder
	case matchesThemeSlot(bd, prev.Accent, dark.Accent, light.Accent):
		return ThemeRoleAccent
	default:
		return ThemeRoleNone
	}
}

// ThemeApplier lets a widget update role-bound colors when the active theme changes.
type ThemeApplier interface {
	ApplyTheme(prev, next Theme)
}

// ApplyTheme recursively applies theme to component and its descendants,
// invoking [ThemeApplier.ApplyTheme] on widgets that implement it.
func ApplyTheme(component Component, theme Theme) {
	if component == nil {
		return
	}
	state := component.UIState()
	prev := DefaultTheme()
	if state.themed {
		prev = state.theme
	}
	if applier, ok := component.(ThemeApplier); ok {
		applier.ApplyTheme(prev, theme)
	}
	state.theme = theme
	state.themed = true
	for _, child := range state.children {
		ApplyTheme(child, theme)
	}
}

// MeasureWithState applies state's preferred, minimum, and maximum size hints
// to desired and clamps the result with constraints.
func MeasureWithState(state *State, desired Vec2, constraints Constraints) Vec2 {
	if !state.autoSize {
		if state.preferred.X > 0 {
			desired.X = state.preferred.X
		}
		if state.preferred.Y > 0 {
			desired.Y = state.preferred.Y
		}
		desired.X = MaxFloat32(desired.X, state.minimum.X)
		desired.Y = MaxFloat32(desired.Y, state.minimum.Y)
	}
	if state.maximum.X > 0 {
		desired.X = MinFloat32(desired.X, state.maximum.X)
	}
	if state.maximum.Y > 0 {
		desired.Y = MinFloat32(desired.Y, state.maximum.Y)
	}
	return constraints.Constrain(desired)
}
