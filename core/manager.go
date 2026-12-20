package core

import (
	"sync"
	"time"

	"github.com/banditmoscow1337/nativeforms/font"
)

// NotificationPosition selects whether a toast or snackbar is anchored at the
// top or bottom edge of the viewport.
type NotificationPosition uint8

// Viewport edge positions for [Manager.Notify] and [Manager.ShowMessage].
const (
	NotificationTop NotificationPosition = iota
	NotificationBottom
)

type notification struct {
	id          uint64
	text        string
	deadline    time.Time
	ActionLabel string
	OnAction    func()
	Position    NotificationPosition
	rect        Rect
	actionRect  Rect
}

// SmoothScroller is optionally implemented by scrollable widgets that animate
// scroll offsets across frames.
type SmoothScroller interface {
	StepSmoothScroll(dt float64) bool
}

func stepSmoothTree(component Component, dt float64) bool {
	if component == nil {
		return false
	}
	state := component.UIState()
	if !state.Visible() {
		return false
	}
	active := false
	if scroller, ok := component.(SmoothScroller); ok {
		if scroller.StepSmoothScroll(dt) {
			active = true
		}
	}
	for _, child := range state.children {
		if stepSmoothTree(child, dt) {
			active = true
		}
	}
	return active
}

// Frame holds the recorded [DrawCommand] list and viewport size for one frame.
type Frame struct {
	Width, Height int
	Commands      []DrawCommand
}

// Manager coordinates layout, painting, input routing, focus, popups, themes,
// and localization for a window's component tree.
type Manager struct {
	mu                   sync.RWMutex
	root                 Component
	visible              bool
	interactive          bool
	unhandled            func(Event) bool
	theme                Theme
	fonts                *font.Context
	lang                 *LanguageManager
	displayScale         float32
	backingScale         float32
	focused              Component
	hovered              Component
	captured             Component
	capturedButton       MouseButton
	pointer              Vec2
	consumeUnhandled     bool
	gameNavigation       bool
	dirtyLayout          bool
	dirtyPaint           bool
	smoothActive         bool
	smoothDue            time.Time
	layoutGen            uint64
	wake                 func()
	clipboardRead        func() (string, error)
	clipboardWrite       func(string) error
	clock                func() time.Time
	frameObserver        func(FrameSample)
	frameObserverOptions FrameObserverOptions
	frameTrace           *FrameTrace
	caretDue             time.Time
	longPressTarget      Component
	longPressPos         Vec2
	longPressID          int32
	longPressKind        PointerKind
	longPressDue         time.Time
	lastTouchDownTime    time.Time
	lastTouchDownPos     Vec2
	lastTouchClicks      int
	activeTouchClicks    int
	drag                 dragState
	safeAreaInsets       Insets
	imeInsets            Insets
	textInputFocusChange func(focused bool)
	popups               []popupEntry
	nextPopup            PopupID
	tooltipID            PopupID
	shortcuts            map[ShortcutID]Shortcut
	nextShortcut         ShortcutID
	postMu               sync.Mutex
	pending              []func()

	notificationMu sync.Mutex
	notifications  []notification
	nextNotifID    uint64

	frame        Frame
	prevCmdCount int
	clips        []Rect
	clipStorage  [16]Rect
	frameTheme   Theme
	canvas       Canvas
	traceStorage FrameTrace
	layoutWidth  int
	layoutHeight int
}

// New creates a [Manager] initialized with [DefaultTheme] and scale 1.0.
func New() *Manager {
	m := &Manager{
		visible:      true,
		theme:        DefaultTheme(),
		displayScale: 1,
		backingScale: 1,
		dirtyLayout:  true,
		dirtyPaint:   true,
		layoutGen:    1,
		clock:        time.Now,
	}
	m.clips = m.clipStorage[:0]
	return m
}

// Close detaches and releases the root component tree, closes all popups, and
// clears retained references held by the Manager.
func (manager *Manager) Close() {
	if manager == nil {
		return
	}
	for manager.CloseTopPopup() {
	}
	manager.mu.Lock()
	_, dragClean := manager.clearInteractionLocked()
	oldRoot := manager.root
	manager.root = nil
	manager.wake = nil
	manager.clipboardRead, manager.clipboardWrite = nil, nil
	manager.unhandled = nil
	manager.textInputFocusChange = nil
	manager.frameObserver = nil
	manager.lang = nil
	clear(manager.shortcuts)
	manager.mu.Unlock()
	manager.finishCancelDrag(dragClean, false)

	manager.ClearNotifications()
	manager.postMu.Lock()
	manager.pending = nil
	manager.postMu.Unlock()

	if oldRoot != nil {
		BindTree(oldRoot, nil, nil)
		ReleaseComponent(oldRoot)
	}
	manager.clearPinnedCommandPointers(0, max(len(manager.frame.Commands), manager.prevCmdCount))
	manager.frame.Commands = nil
	manager.prevCmdCount = 0
}

// Now returns the current time from the manager's configured clock.
func (manager *Manager) Now() time.Time {
	if manager.clock != nil {
		return manager.clock()
	}
	return time.Now()
}

func estimateTreeCommands(component Component) int {
	if component == nil {
		return 0
	}
	count := 2
	includeChildren := true
	if est, ok := component.(CommandCountEstimator); ok {
		count, includeChildren = est.EstimateCommandCount()
	}
	if !includeChildren {
		return count
	}
	for _, child := range component.UIState().children {
		count += estimateTreeCommands(child)
	}
	return count
}

// SetRoot replaces the root [Component], closing open popups, clearing
// interaction state, binding and theming the new tree, and invalidating layout.
func (manager *Manager) SetRoot(root Component) {
	for manager.CloseTopPopup() {
	}
	manager.mu.Lock()
	blurred, dragClean := manager.clearInteractionLocked()
	if manager.root != nil && !SameComponent(manager.root, root) {
		BindTree(manager.root, nil, nil)
	}
	manager.root = root
	BindTree(root, nil, manager)
	ApplyTheme(root, manager.theme)
	lm := manager.lang
	if est := estimateTreeCommands(root); est > cap(manager.frame.Commands) {
		manager.frame.Commands = make([]DrawCommand, 0, est+64)
		manager.prevCmdCount = 0
	}
	_, wasText := blurred.(TextInputClient)
	onTextFocus := manager.textInputFocusChange
	manager.mu.Unlock()
	manager.finishCancelDrag(dragClean, true)
	if lm != nil && root != nil {
		applyLocale(root, lm)
	}
	if blurred != nil {
		blurred.Handle(Event{Type: FocusLost})
	}
	if wasText && onTextFocus != nil {
		onTextFocus(false)
	}
	manager.InvalidateLayout()
}

// LayoutGeneration returns the monotonic layout counter incremented on every layout pass.
func (manager *Manager) LayoutGeneration() uint64 { return manager.layoutGen }

// Focused returns the currently focused component, if any.
func (manager *Manager) Focused() Component { return manager.focused }

// PopupCount returns the number of currently open popups.
func (manager *Manager) PopupCount() int {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return len(manager.popups)
}

// PopupContent returns the content component of the i-th open popup.
// For bottom sheets opened via [Manager.OpenBottomSheet], this unwraps the
// internal sheet chrome and returns the user-supplied content component.
func (manager *Manager) PopupContent(index int) Component {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	if index < 0 || index >= len(manager.popups) {
		return nil
	}
	content := manager.popups[index].content
	if sheet, ok := content.(*bottomSheetContainer); ok {
		return sheet.content
	}
	return content
}

// PopupAnchor returns the anchor mode of the i-th open popup (e.g. [AnchorBottom]
// for bottom sheets).
func (manager *Manager) PopupAnchor(index int) Anchor {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	if index < 0 || index >= len(manager.popups) {
		return AnchorTopLeft
	}
	return manager.popups[index].anchorMode
}

// Captured returns the component currently holding pointer capture, if any.
func (manager *Manager) Captured() Component { return manager.captured }

// SetHovered sets the currently hovered component (primarily for testing).
func (manager *Manager) SetHovered(c Component) { manager.hovered = c }

// SetClock overrides the clock used for animations, carets, and notifications.
func (manager *Manager) SetClock(fn func() time.Time) { manager.clock = fn }

// NotificationCount returns the number of active notifications.
func (manager *Manager) NotificationCount() int {
	manager.notificationMu.Lock()
	defer manager.notificationMu.Unlock()
	return len(manager.notifications)
}

// NotificationText returns the text of the i-th active notification.
func (manager *Manager) NotificationText(index int) string {
	manager.notificationMu.Lock()
	defer manager.notificationMu.Unlock()
	if index < 0 || index >= len(manager.notifications) {
		return ""
	}
	return manager.notifications[index].text
}

// Root returns the currently mounted root [Component], or nil if none is set.
func (manager *Manager) Root() Component {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.root
}

func (manager *Manager) finishClearInteraction(blurred Component, dragClean dragCleanup) {
	manager.finishCancelDrag(dragClean, true)
	if blurred != nil {
		blurred.Handle(Event{Type: FocusLost})
		manager.closeUnfocusedPopupsOutside(nil)
		if _, wasText := blurred.(TextInputClient); wasText {
			manager.notifyTextInputFocus(false)
		}
	}
	manager.InvalidatePaint()
}

func (manager *Manager) updateActiveFlag(field *bool, value bool) {
	manager.mu.Lock()
	*field = value
	var blurred Component
	var dragClean dragCleanup
	if !value {
		blurred, dragClean = manager.clearInteractionLocked()
	}
	manager.mu.Unlock()
	manager.finishClearInteraction(blurred, dragClean)
}

// SetVisible toggles rendering visibility of the UI tree, clearing active
// interaction when hidden and invalidating paint.
func (manager *Manager) SetVisible(visible bool) {
	manager.updateActiveFlag(&manager.visible, visible)
}

// Visible reports whether the UI tree is currently visible.
func (manager *Manager) Visible() bool {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.visible
}

// SetInteractive toggles whether the UI accepts pointer and keyboard input,
// clearing active interaction when disabled.
func (manager *Manager) SetInteractive(interactive bool) {
	manager.updateActiveFlag(&manager.interactive, interactive)
}

// Interactive reports whether the UI currently accepts input events.
func (manager *Manager) Interactive() bool {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.interactive
}

// WantsCursor reports whether the UI is visible, interactive, and has a root.
func (manager *Manager) WantsCursor() bool {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.visible && manager.interactive && manager.root != nil
}

// SetUnhandledEventHandler installs a fallback callback invoked for events
// not consumed by any component or popup.
func (manager *Manager) SetUnhandledEventHandler(handler func(Event) bool) {
	manager.mu.Lock()
	manager.unhandled = handler
	manager.mu.Unlock()
}

// UnhandledEventHandler returns the fallback unhandled-event callback, if any.
func (manager *Manager) UnhandledEventHandler() func(Event) bool {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.unhandled
}

// SetTheme applies theme to the root tree, open popups, and any active drag
// preview, invalidating layout or paint as needed.
func (manager *Manager) SetTheme(theme Theme) {
	manager.mu.Lock()
	prev := manager.theme
	manager.theme = theme
	ApplyTheme(manager.root, theme)
	for _, popup := range manager.popups {
		ApplyTheme(popup.content, theme)
	}
	if manager.drag.active && manager.drag.payload != nil && manager.drag.payload.Preview != nil {
		ApplyTheme(manager.drag.payload.Preview, theme)
	}
	lm := manager.lang
	manager.mu.Unlock()
	if prev.FontSize != theme.FontSize || prev.ControlHeight != theme.ControlHeight {
		if lm != nil {
			manager.RefreshLocale()
		} else {
			manager.InvalidateLayout()
		}
	} else {
		manager.InvalidatePaint()
	}
}

// Theme returns the manager's active [Theme].
func (manager *Manager) Theme() Theme {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.theme
}

// SetFontContext replaces the [font.Context] used for text measurement and
// rendering, refreshing locale layout or invalidating layout.
func (manager *Manager) SetFontContext(ctx *font.Context) {
	manager.mu.Lock()
	manager.fonts = ctx
	lm := manager.lang
	manager.mu.Unlock()
	if lm != nil {
		manager.RefreshLocale()
	} else {
		manager.InvalidateLayout()
	}
}

// FontContext returns the manager's active [font.Context], or nil if unset.
func (manager *Manager) FontContext() *font.Context {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.fonts
}

// SetDisplayScale sets the UI/DPI scale factor (1.0 = 100%, 1.5 = 150%, etc.).
// Desktop backends scale the logical viewport and glyph rasterization accordingly.
func (manager *Manager) SetDisplayScale(scale float32) {
	if !(scale > 0 && scale <= 8) {
		scale = 1
	}
	manager.mu.Lock()
	changed := manager.displayScale != scale
	manager.displayScale = scale
	lm := manager.lang
	manager.mu.Unlock()
	if changed {
		if lm != nil {
			manager.RefreshLocale()
		} else {
			manager.InvalidateLayout()
		}
	}
}

// DisplayScale returns the configured logical UI scale factor (default 1.0).
func (manager *Manager) DisplayScale() float32 {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	if !(manager.displayScale > 0 && manager.displayScale <= 8) {
		return 1
	}
	return manager.displayScale
}

// SetBackingScale records the OS monitor pixel-per-point backing scale (such as
// 2.0 on Retina displays) without overwriting the user/application DisplayScale.
func (manager *Manager) SetBackingScale(scale float32) {
	if !(scale > 0 && scale <= 8) {
		scale = 1
	}
	manager.mu.Lock()
	changed := manager.backingScale != scale
	manager.backingScale = scale
	manager.mu.Unlock()
	if changed {
		manager.InvalidateLayout()
	}
}

// BackingScale returns the OS monitor pixel-per-point backing scale (default 1.0).
func (manager *Manager) BackingScale() float32 {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	if !(manager.backingScale > 0 && manager.backingScale <= 8) {
		return 1
	}
	return manager.backingScale
}

func (manager *Manager) effectiveScaleLocked() float32 {
	ds := manager.displayScale
	if !(ds > 0 && ds <= 8) {
		ds = 1
	}
	bs := manager.backingScale
	if !(bs > 0 && bs <= 8) {
		bs = 1
	}
	return MinFloat32(ds*bs, 8)
}

// EffectiveScale returns the combined physical pixel scale (DisplayScale * BackingScale).
func (manager *Manager) EffectiveScale() float32 {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.effectiveScaleLocked()
}

// SetCaretDue schedules the next caret-blink repaint deadline.
func (manager *Manager) SetCaretDue(due time.Time) {
	manager.mu.Lock()
	manager.caretDue = due
	manager.mu.Unlock()
}

func (manager *Manager) caretDueTime() time.Time {
	manager.mu.RLock()
	due := manager.caretDue
	manager.mu.RUnlock()
	return due
}

// ClipboardHandlers returns the installed clipboard read and write callbacks.
func (manager *Manager) ClipboardHandlers() (func() (string, error), func(string) error) {
	manager.mu.RLock()
	read, write := manager.clipboardRead, manager.clipboardWrite
	manager.mu.RUnlock()
	return read, write
}

func clampInsets(in Insets) Insets {
	return Insets{
		Top:    MaxFloat32(0, in.Top),
		Right:  MaxFloat32(0, in.Right),
		Bottom: MaxFloat32(0, in.Bottom),
		Left:   MaxFloat32(0, in.Left),
	}
}

// SetSafeAreaInsets records system bar, display cutout, and gesture insets in logical dp.
func (manager *Manager) SetSafeAreaInsets(insets Insets) {
	insets = clampInsets(insets)
	manager.mu.Lock()
	changed := manager.safeAreaInsets != insets
	manager.safeAreaInsets = insets
	manager.mu.Unlock()
	if changed {
		manager.InvalidateLayout()
	}
}

// SafeAreaInsets returns the current safe area insets in logical dp.
func (manager *Manager) SafeAreaInsets() Insets {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.safeAreaInsets
}

// SetIMEInsets records soft keyboard occlusion insets in logical dp.
// When the keyboard expands while a TextInputClient is focused, enclosing
// scroll containers automatically reveal the focused component above the IME.
func (manager *Manager) SetIMEInsets(insets Insets) {
	insets = clampInsets(insets)
	manager.mu.Lock()
	changed := manager.imeInsets != insets
	manager.imeInsets = insets
	focused := manager.focused
	manager.mu.Unlock()
	if !changed {
		return
	}
	if insets.Bottom > 0 {
		if _, ok := focused.(TextInputClient); ok {
			manager.scrollFocusedIntoView(focused)
		}
	}
	manager.InvalidateLayout()
}

// IMEInsets returns the current soft keyboard occlusion insets in logical dp.
func (manager *Manager) IMEInsets() Insets {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.imeInsets
}

// ViewportSize returns the most recently laid-out logical viewport dimensions.
func (manager *Manager) ViewportSize() (int, int) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	return manager.layoutWidth, manager.layoutHeight
}

// SetTextInputFocusHandler registers a callback invoked whenever focus enters
// or leaves a TextInputClient (used by mobile backends to toggle the soft keyboard).
func (manager *Manager) SetTextInputFocusHandler(fn func(focused bool)) {
	manager.mu.Lock()
	manager.textInputFocusChange = fn
	manager.mu.Unlock()
}

func (manager *Manager) notifyTextInputFocus(focused bool) {
	manager.mu.RLock()
	fn := manager.textInputFocusChange
	manager.mu.RUnlock()
	if fn != nil {
		fn(focused)
	}
}
