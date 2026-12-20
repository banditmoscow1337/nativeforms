package core

import "github.com/banditmoscow1337/nativeforms/font"

// Component is the core interface implemented by all UI widgets and containers.
type Component interface {
	UIState() *State
	Measure(Constraints) Vec2
	Arrange(Rect)
	Paint(*Canvas)
	Handle(Event) bool
}

// ViewportCuller may skip painting its entire subtree for an effective clip.
// Cull returns true only when neither the component nor its children or
// overlay can produce pixels inside viewport.
type ViewportCuller interface {
	Cull(viewport Rect) bool
}

// TextSizeMeasurer is implemented by text-bearing widgets to report their
// natural size fitted tightly to their current text content.
type TextSizeMeasurer interface {
	MeasureTextSize() Vec2
}

// LayoutCapacityReserver is optionally implemented by containers that pre-size
// internal layout slices before measuring.
type LayoutCapacityReserver interface {
	EnsureLayoutCapacity(int)
}

// Releasable is optionally implemented by components that own native or
// pooled resources released when [Manager.Close] runs.
type Releasable interface {
	ReleaseDetached()
}

// CommandCountEstimator is optionally implemented by components to hint how
// many draw commands they expect to emit per frame.
type CommandCountEstimator interface {
	EstimateCommandCount() (count int, includeChildren bool)
}

// State provides shared layout, hierarchy, styling, focus, and event state
// embedded by widgets implementing [Component].
type State struct {
	owner    Component
	parent   Component
	manager  *Manager
	children []Component
	rect     Rect
	theme    Theme
	themed   bool

	preferred    Vec2
	minimum      Vec2
	maximum      Vec2
	margin       Insets
	hitPadding   Insets
	minHitSize   Vec2
	offset       Vec2
	anchor       Anchor
	flex         float32
	basis        float32
	shrink       float32
	shrinkSet    bool
	cornerRadius float32
	autoSize     bool

	hidden    bool
	disabled  bool
	focusable bool
	clip      bool
	frameless bool
	hovered   bool
	pressed   bool
	focused   bool

	onEvent          func(Event) bool
	contextMenu      []MenuItem
	contextMenuFunc  func(x, y float32) []MenuItem
	tooltip          string
	textKey          string
	tooltipKey       string
	placeholderKey   string
	localeSizePolicy LocaleSizePolicy
	baseMinSize      Vec2
	baseMinCaptured  bool
	onLocaleChange   func(*LanguageManager)
	accessibleID     AccessibleID
	accessibility    AccessibilityInfo
}

// UIState returns state itself, implementing [Component].
func (state *State) UIState() *State { return state }

// Init binds the embedded State to its owning Component.
func (state *State) Init(owner Component) { state.owner = owner }

// Manager returns the owning Manager, or nil if detached.
func (state *State) Manager() *Manager { return state.manager }

// SetBounds updates the component's arranged rectangle directly.
func (state *State) SetBounds(r Rect) { state.rect = r }

// ShiftBounds translates the arranged rectangle by (dx, dy).
func (state *State) ShiftBounds(dx, dy float32) { state.rect.X += dx; state.rect.Y += dy }

// Anchor returns the overlay anchor alignment.
func (state *State) Anchor() Anchor { return state.anchor }

// Offset returns the overlay offset vector.
func (state *State) Offset() Vec2 { return state.offset }

// FlexBasis returns the flex basis size.
func (state *State) FlexBasis() float32 { return state.basis }

// FlexShrink returns the flex shrink factor and whether it was explicitly set.
func (state *State) FlexShrink() (float32, bool) { return state.shrink, state.shrinkSet }

// EventHandler returns the custom event handler callback, if any.
func (state *State) EventHandler() func(Event) bool { return state.onEvent }

// HasTheme reports whether an explicit theme has been applied to this state.
func (state *State) HasTheme() bool { return state.themed }

// ChildrenSlice returns the underlying children slice without copying for layout containers.
func (state *State) ChildrenSlice() []Component { return state.children }

// SetChildrenSlice replaces the underlying children slice directly for virtualized containers.
func (state *State) SetChildrenSlice(children []Component) { state.children = children }

// FontContext returns the owning [Manager]'s font context, or nil if detached.
func (state *State) FontContext() *font.Context {
	if state.manager == nil {
		return nil
	}
	return state.manager.FontContext()
}

// EffectiveFontSpec fills in spec.Scale from the owning [Manager] when unset.
func (state *State) EffectiveFontSpec(spec font.Spec) font.Spec {
	if spec.Scale <= 0 && state.manager != nil {
		if s := state.manager.EffectiveScale(); s > 0 {
			spec.Scale = s
		}
	}
	return spec
}

// TextWidth measures the single-line advance width of text using spec.
func (state *State) TextWidth(text string, spec font.Spec) float32 {
	if fonts := state.FontContext(); fonts != nil {
		return fonts.Advance(text, state.EffectiveFontSpec(spec))
	}
	return font.MeasureTextLine(text, spec.Size)
}

// MeasureText measures the width and height of text using spec.
func (state *State) MeasureText(text string, spec font.Spec) Vec2 {
	if fonts := state.FontContext(); fonts != nil {
		w, h := fonts.Measure(text, state.EffectiveFontSpec(spec))
		return Vec2{X: w, Y: h}
	}
	w, h := font.MeasureText(text, spec.Size)
	return Vec2{X: w, Y: h}
}

// CaretX returns the horizontal caret offset at rune index in text.
func (state *State) CaretX(text string, spec font.Spec, index int) float32 {
	if fonts := state.FontContext(); fonts != nil {
		return fonts.CaretX(text, state.EffectiveFontSpec(spec), index)
	}
	return font.TextCaretX(text, spec.Size, index)
}

// CaretPositions returns horizontal caret offsets for every rune boundary in text.
func (state *State) CaretPositions(text string, spec font.Spec) []float32 {
	if fonts := state.FontContext(); fonts != nil {
		return fonts.LayoutSharedCarets(text, state.EffectiveFontSpec(spec)).Carets
	}
	return font.TextCaretPositions(text, spec.Size)
}

// CaretPositionsInto writes horizontal caret offsets for text into dst and returns the slice.
func (state *State) CaretPositionsInto(text string, spec font.Spec, dst []float32) []float32 {
	if fonts := state.FontContext(); fonts != nil {
		return fonts.CaretPositionsInto(text, state.EffectiveFontSpec(spec), dst)
	}
	return font.TextCaretPositionsInto(text, spec.Size, dst)
}

// WrapText wraps text to fit within width logical pixels using spec.
func (state *State) WrapText(text string, width float32, spec font.Spec) string {
	if state.FontContext() != nil {
		return font.WrapTextWith(text, width, spec.Size, func(s string, _ float32) float32 { return state.TextWidth(s, spec) })
	}
	return font.WrapText(text, width, spec.Size)
}

// EllipsizeText truncates single-line text with an ellipsis to fit within width.
func (state *State) EllipsizeText(text string, width float32, spec font.Spec) string {
	if fonts := state.FontContext(); fonts != nil {
		return fonts.Ellipsize(text, width, state.EffectiveFontSpec(spec))
	}
	return font.EllipsizeTextWith(text, width, func(s string) float32 { return font.MeasureTextLine(s, spec.Size) }, "…")
}

// TruncateLines wraps and truncates text to at most maxLines lines within width.
func (state *State) TruncateLines(text string, width float32, maxLines int, ellipsis bool, spec font.Spec) string {
	return TruncateLines(text, width, maxLines, ellipsis, state.EffectiveFontSpec(spec), state.FontContext())
}

// Measure computes the component's size under constraints using [MeasureWithState].
func (state *State) Measure(constraints Constraints) Vec2 {
	return MeasureWithState(state, state.preferred, constraints)
}

// Arrange stores rect as the component's arranged bounds.
func (state *State) Arrange(rect Rect) { state.rect = rect }

// Paint is the default no-op [Component.Paint] implementation.
func (state *State) Paint(canvas *Canvas) {}

// Handle dispatches event to the custom event handler or opens the context menu on right-click.
func (state *State) Handle(event Event) bool {
	if state.onEvent != nil && state.onEvent(event) {
		return true
	}
	if event.Type == PointerDown && event.Button == MouseRight {
		return state.OpenContextMenuAt(event.X, event.Y)
	}
	return false
}

// SetContextMenu attaches a static right-click context menu to the component.
func (state *State) SetContextMenu(items []MenuItem) {
	if len(items) == 0 {
		state.contextMenu = nil
		return
	}
	state.contextMenu = append(state.contextMenu[:0], items...)
}

// ContextMenu returns a copy of the component's static context menu items.
func (state *State) ContextMenu() []MenuItem {
	return append([]MenuItem(nil), state.contextMenu...)
}

// SetContextMenuBuilder attaches a dynamic builder invoked on right-click (or
// programmatic context menu activation) with the pointer coordinates.
func (state *State) SetContextMenuBuilder(fn func(x, y float32) []MenuItem) {
	state.contextMenuFunc = fn
}

// ContextMenuBuilder returns the dynamic context menu builder, if any.
func (state *State) ContextMenuBuilder() func(x, y float32) []MenuItem {
	return state.contextMenuFunc
}

// BuildContextMenuItems returns the dynamic or static context menu items for (x, y).
func (state *State) BuildContextMenuItems(x, y float32) []MenuItem {
	if state.contextMenuFunc != nil {
		return state.contextMenuFunc(x, y)
	}
	return state.contextMenu
}

// OpenContextMenuAt opens the component's configured context menu at (x, y).
func (state *State) OpenContextMenuAt(x, y float32) bool {
	if state == nil || state.manager == nil || !state.Enabled() {
		return false
	}
	items := state.BuildContextMenuItems(x, y)
	if len(items) == 0 {
		return false
	}
	return state.manager.OpenContextMenu(items, x, y) != 0
}

// Add appends children to state, reparenting them if needed, propagating theme
// and locale, and invalidating layout. Nil or cyclic children are ignored.
func (state *State) Add(children ...Component) {
	for _, child := range children {
		if child == nil || child.UIState() == state || ComponentContainsState(child, state) {
			continue
		}
		childState := child.UIState()
		if childState.parent != nil {
			childState.parent.UIState().Remove(child)
		}
		childState.parent = state.owner
		state.children = append(state.children, child)
		BindTree(child, state.owner, state.manager)
		if state.themed {
			ApplyTheme(child, state.theme)
		}
		if state.manager != nil && state.manager.lang != nil {
			applyLocale(child, state.manager.lang)
		}
	}
	if state.manager != nil {
		if reserver, ok := state.owner.(LayoutCapacityReserver); ok {
			reserver.EnsureLayoutCapacity(len(state.children))
		}
	}
	state.InvalidateLayout()
}

// ComponentContainsState reports whether target is component's own [State] or
// belongs to any descendant of component.
func ComponentContainsState(component Component, target *State) bool {
	if component == nil {
		return false
	}
	state := component.UIState()
	if state == target {
		return true
	}
	for _, child := range state.children {
		if ComponentContainsState(child, target) {
			return true
		}
	}
	return false
}

// Remove detaches child from state, clears subtree interaction state, and
// invalidates layout, returning true if child was found.
func (state *State) Remove(child Component) bool {
	for index, candidate := range state.children {
		if child == nil || candidate.UIState() != child.UIState() {
			continue
		}
		copy(state.children[index:], state.children[index+1:])
		state.children[len(state.children)-1] = nil
		state.children = state.children[:len(state.children)-1]
		BindTree(child, nil, nil)
		if state.manager != nil {
			state.manager.ClearSubtreeInteraction(child.UIState())
		}
		state.InvalidateLayout()
		return true
	}
	return false
}

// ClearChildren detaches all direct children from state, clears their
// interaction state, and invalidates layout.
func (state *State) ClearChildren() {
	children := state.children
	state.children = nil
	for _, child := range children {
		if child != nil {
			BindTree(child, nil, nil)
			if state.manager != nil {
				state.manager.ClearSubtreeInteraction(child.UIState())
			}
		}
	}
	state.InvalidateLayout()
}

// Children returns a shallow copy of state's direct children.
func (state *State) Children() []Component {
	return append([]Component(nil), state.children...)
}

// ChildCount returns the number of direct child components without allocating.
func (state *State) ChildCount() int {
	return len(state.children)
}

// ChildAt returns the direct child component at index, or nil if out of range.
func (state *State) ChildAt(index int) Component {
	if index < 0 || index >= len(state.children) {
		return nil
	}
	return state.children[index]
}

// ReleaseComponent detaches and clears a component subtree that is no longer
// mounted in a parent or attached to an active Manager, releasing document
// references and cached state on nested widgets (such as TextField and CodeEditor).
func ReleaseComponent(component Component) {
	if component == nil {
		return
	}
	state := component.UIState()
	if state == nil || state.parent != nil || state.manager != nil {
		return
	}
	releaseDetachedSubtree(component)
}

func releaseDetachedSubtree(component Component) {
	if component == nil {
		return
	}
	state := component.UIState()
	if state == nil || state.manager != nil {
		return
	}
	children := state.children
	state.children = nil
	for _, child := range children {
		if child != nil {
			cs := child.UIState()
			if cs != nil {
				cs.parent = nil
				cs.manager = nil
			}
			releaseDetachedSubtree(child)
		}
	}
	if w, ok := component.(Releasable); ok {
		w.ReleaseDetached()
	}
}
