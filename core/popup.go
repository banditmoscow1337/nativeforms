package core

import "github.com/banditmoscow1337/nativeforms/font"

// PopupID uniquely identifies an open popup layer in a [Manager].
type PopupID uint64

// PopupOptions configures an overlay that stays owned by the focused component.
// Anchor is evaluated during layout, so a popup follows a moving caret. Bounds
// supplies the size; when either dimension is zero the content is measured.
// Passive popups let pointer events reach the content underneath them.
type PopupOptions struct {
	Owner     Component
	Anchor    func() Rect
	Bounds    Rect
	Passive   bool
	OnKeyDown func(Event) bool
}

// PopoverSide selects the preferred placement side relative to an anchor rect
// for popovers opened via [Manager.OpenAnchoredPopover].
type PopoverSide uint8

// Preferred placement sides for [PopoverOptions.PreferredSide].
const (
	PopoverSideAuto PopoverSide = iota
	PopoverSideBottom
	PopoverSideTop
	PopoverSideRight
	PopoverSideLeft
)

// PopoverOptions configures an anchored popover opened via
// [Manager.OpenAnchoredPopover].
type PopoverOptions struct {
	// Anchor returns the anchor rectangle in viewport coordinates.
	// Evaluated on every layout pass so the popover tracks moving anchors.
	Anchor func() Rect
	// PreferredSide selects the preferred side relative to Anchor.
	// PopoverSideAuto tries Bottom, Top, Right, Left in order.
	PreferredSide PopoverSide
	// Offset is the gap in logical dp between the anchor edge and the popover.
	Offset float32
	// Size optionally constrains the popover width/height; zero dimensions are
	// measured from content.
	Size Vec2
	// DismissOnOutsideClick closes the popover when the user clicks outside its
	// laid-out bounds.
	DismissOnOutsideClick bool
	// AutoFocus moves keyboard and text input focus to the first focusable
	// component inside content when the popover opens.
	AutoFocus bool
	// OnClose is an optional callback invoked after the popover closes.
	OnClose func()
}

// CompactViewportWidth is the logical width breakpoint (in dp) below which
// dialogs, combo boxes, and color pickers adapt into mobile bottom sheets.
const CompactViewportWidth float32 = 600

type popupEntry struct {
	id                    PopupID
	content               Component
	bounds                Rect
	resolvedBounds        Rect
	modal                 bool
	previous              Component
	passive               bool
	keepFocus             bool
	anchoredPopover       bool
	popoverSide           PopoverSide
	popoverOffset         float32
	dismissOnOutsideClick bool
	onClose               func()
	owner                 Component
	anchor                func() Rect
	anchorMode            Anchor
	dismissOnScrim        bool
	onKeyDown             func(Event) bool
}

// IsCompactViewport reports whether the laid-out viewport is narrower than
// CompactViewportWidth (600 dp), indicating a phone/compact mobile layout.
func (manager *Manager) IsCompactViewport() bool {
	manager.mu.RLock()
	w := manager.layoutWidth
	manager.mu.RUnlock()
	return w > 0 && float32(w) < CompactViewportWidth
}

// OpenPopup mounts content as a popup layer at bounds (modal or non-modal),
// moves focus into it, and returns its [PopupID] (0 if content is nil).
func (manager *Manager) OpenPopup(content Component, bounds Rect, modal bool) PopupID {
	if content == nil {
		return 0
	}
	manager.CancelPointerCapture()
	if modal {
		manager.setHovered(nil)
	}
	if manager.tooltipID != 0 {
		manager.ClosePopup(manager.tooltipID)
		manager.tooltipID = 0
	}
	manager.nextPopup++
	id := manager.nextPopup
	BindTree(content, nil, manager)
	ApplyTheme(content, manager.theme)
	if manager.lang != nil {
		applyLocale(content, manager.lang)
	}
	manager.mu.Lock()
	manager.popups = append(manager.popups, popupEntry{id: id, content: content, bounds: bounds,
		modal: modal, previous: manager.focused})
	manager.mu.Unlock()
	if menu, ok := content.(*Menu); ok {
		menu.popup = id
	}
	var stackFocus [16]Component
	focusables := stackFocus[:0]
	CollectFocusable(content, &focusables)
	if len(focusables) > 0 {
		manager.SetFocus(focusables[0])
	} else {
		manager.SetFocus(nil)
	}
	manager.InvalidateLayout()
	return id
}

// OpenUnfocusedPopup keeps keyboard and text input focus on options.Owner.
// The overlay may still receive pointer events and selected keyboard commands.
func (manager *Manager) OpenUnfocusedPopup(content Component, options PopupOptions) PopupID {
	if content == nil || options.Owner == nil || options.Owner.UIState().manager != manager ||
		!manager.visible || !manager.interactive || !ContainsComponent(options.Owner, manager.focused) {
		return 0
	}
	if manager.tooltipID != 0 {
		manager.ClosePopup(manager.tooltipID)
		manager.tooltipID = 0
	}
	manager.nextPopup++
	id := manager.nextPopup
	BindTree(content, nil, manager)
	ApplyTheme(content, manager.theme)
	if manager.lang != nil {
		applyLocale(content, manager.lang)
	}
	manager.mu.Lock()
	manager.popups = append(manager.popups, popupEntry{
		id: id, content: content, bounds: options.Bounds, passive: options.Passive,
		keepFocus: true, owner: options.Owner, anchor: options.Anchor, onKeyDown: options.OnKeyDown,
	})
	manager.mu.Unlock()
	if menu, ok := content.(*Menu); ok {
		menu.popup = id
	}
	manager.InvalidateLayout()
	return id
}

// OpenAnchoredPopover opens a non-modal popover anchored to opts.Anchor that
// allows keyboard and text input focus inside content (such as TextField) and
// automatically flips and clamps against all four viewport edges during layout.
func (manager *Manager) OpenAnchoredPopover(content Component, opts PopoverOptions) PopupID {
	if content == nil {
		return 0
	}
	manager.CancelPointerCapture()
	if manager.tooltipID != 0 {
		manager.ClosePopup(manager.tooltipID)
		manager.tooltipID = 0
	}
	manager.nextPopup++
	id := manager.nextPopup
	BindTree(content, nil, manager)
	ApplyTheme(content, manager.theme)
	if manager.lang != nil {
		applyLocale(content, manager.lang)
	}
	offset := MaxFloat32(0, opts.Offset)
	manager.mu.Lock()
	manager.popups = append(manager.popups, popupEntry{
		id:                    id,
		content:               content,
		bounds:                Rect{W: opts.Size.X, H: opts.Size.Y},
		previous:              manager.focused,
		anchoredPopover:       true,
		anchor:                opts.Anchor,
		popoverSide:           opts.PreferredSide,
		popoverOffset:         offset,
		dismissOnOutsideClick: opts.DismissOnOutsideClick,
		onClose:               opts.OnClose,
	})
	manager.mu.Unlock()
	if menu, ok := content.(*Menu); ok {
		menu.popup = id
	}
	if opts.AutoFocus {
		var stackFocus [16]Component
		focusables := stackFocus[:0]
		CollectFocusable(content, &focusables)
		if len(focusables) > 0 {
			manager.SetFocus(focusables[0])
		}
	}
	manager.InvalidateLayout()
	return id
}

// ClosePopup closes the popup identified by id, restores previous focus when
// appropriate, invokes its close callback, and returns true if found.
func (manager *Manager) ClosePopup(id PopupID) bool {
	manager.mu.Lock()
	idx := -1
	for i := len(manager.popups) - 1; i >= 0; i-- {
		if manager.popups[i].id == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		manager.mu.Unlock()
		return false
	}
	entry := manager.popups[idx]
	manager.popups = append(manager.popups[:idx], manager.popups[idx+1:]...)
	if manager.tooltipID == id {
		manager.tooltipID = 0
	}
	manager.mu.Unlock()

	manager.ClearSubtreeInteraction(entry.content.UIState())
	BindTree(entry.content, nil, nil)
	previous := entry.previous
	if !entry.keepFocus && previous != nil && previous.UIState().manager == manager && previous.UIState().Visible() && previous.UIState().Enabled() {
		manager.SetFocus(previous)
	} else if !entry.keepFocus && manager.topModal() != nil {
		var stackFocus [16]Component
		focusables := stackFocus[:0]
		CollectFocusable(manager.topModal().content, &focusables)
		if len(focusables) > 0 {
			manager.SetFocus(focusables[0])
		}
	}
	if entry.onClose != nil {
		entry.onClose()
	}
	manager.InvalidatePaint()
	return true
}

// CloseTopPopup closes the topmost open popup, returning false when none are open.
func (manager *Manager) CloseTopPopup() bool {
	manager.mu.RLock()
	if len(manager.popups) == 0 {
		manager.mu.RUnlock()
		return false
	}
	id := manager.popups[len(manager.popups)-1].id
	manager.mu.RUnlock()
	return manager.ClosePopup(id)
}

type tooltipBox struct {
	State
	text string
}

func newTooltipBox(text string) *tooltipBox {
	t := &tooltipBox{text: text}
	t.owner = t
	return t
}

func (t *tooltipBox) Measure(constraints Constraints) Vec2 {
	sz := t.MeasureText(t.text, font.Spec{Size: t.Theme().FontSize})
	return MeasureWithState(&t.State, Vec2{X: sz.X + 32, Y: sz.Y + 16}, constraints)
}

func (t *tooltipBox) Paint(canvas *Canvas) {
	theme := canvas.Theme()
	r := t.rect
	radius := theme.CornerRadius
	canvas.RoundedRect(r, radius, theme.Tooltip)
	canvas.RoundedBorder(r, radius, 1, theme.Border)
	canvas.Text(t.text, r.Inset(Symmetric(16, 8)), theme.FontSize, TextLeft, theme.Text)
}

// IsPopupOpen reports whether popup id is currently open.
func (manager *Manager) IsPopupOpen(id PopupID) bool {
	if id == 0 {
		return false
	}
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	for _, p := range manager.popups {
		if p.id == id {
			return true
		}
	}
	return false
}

// ShowTooltip displays a passive tooltip popup with text at bounds and returns its [PopupID].
func (manager *Manager) ShowTooltip(text string, bounds Rect) PopupID {
	box := newTooltipBox(text)
	manager.nextPopup++
	id := manager.nextPopup
	BindTree(box, nil, manager)
	ApplyTheme(box, manager.theme)
	manager.mu.Lock()
	manager.popups = append(manager.popups, popupEntry{id: id, content: box, bounds: bounds, passive: true})
	manager.mu.Unlock()
	manager.InvalidatePaint()
	return id
}

// OpenDialog opens content as a centered modal dialog, or as a bottom sheet on
// compact viewports.
func (manager *Manager) OpenDialog(content Component, width, height float32) PopupID {
	if manager.IsCompactViewport() {
		return manager.OpenBottomSheet(content, height)
	}
	w, h := float32(manager.layoutWidth), float32(manager.layoutHeight)
	if width <= 0 {
		width = MinFloat32(w-32, 480)
	}
	if height <= 0 {
		height = MinFloat32(h-32, 320)
	}
	return manager.OpenPopup(content, Rect{X: (w - width) / 2, Y: (h - height) / 2, W: width, H: height}, true)
}

func (manager *Manager) topModal() *popupEntry {
	for i := len(manager.popups) - 1; i >= 0; i-- {
		if manager.popups[i].modal {
			return &manager.popups[i]
		}
	}
	return nil
}

func (manager *Manager) topInteractivePopup() *popupEntry {
	for i := len(manager.popups) - 1; i >= 0; i-- {
		if !manager.popups[i].passive {
			return &manager.popups[i]
		}
	}
	return nil
}

// ContainsComponent reports whether target equals root or is a descendant of root.
func ContainsComponent(root, target Component) bool {
	if root == nil || target == nil {
		return false
	}
	for component := target; component != nil; component = component.UIState().parent {
		if SameComponent(root, component) {
			return true
		}
	}
	return false
}

func (manager *Manager) unfocusedPopupFor(target Component) *popupEntry {
	for i := len(manager.popups) - 1; i >= 0; i-- {
		entry := &manager.popups[i]
		if entry.keepFocus && ContainsComponent(entry.content, target) {
			return entry
		}
	}
	return nil
}

func (manager *Manager) popupKey(event Event) bool {
	for i := len(manager.popups) - 1; i >= 0; i-- {
		entry := manager.popups[i]
		if entry.keepFocus && entry.onKeyDown != nil && ContainsComponent(entry.owner, manager.focused) {
			return entry.onKeyDown(event)
		}
	}
	return false
}

func (manager *Manager) closeUnfocusedPopupsOutside(focused Component) {
	for i := len(manager.popups) - 1; i >= 0; i-- {
		entry := manager.popups[i]
		if entry.keepFocus && !ContainsComponent(entry.owner, focused) {
			manager.ClosePopup(entry.id)
		}
	}
}

func (manager *Manager) popupHit(x, y float32) (Component, bool) {
	for i := len(manager.popups) - 1; i >= 0; i-- {
		entry := &manager.popups[i]
		if entry.passive {
			continue
		}
		if target := hitTest(entry.content, x, y); target != nil {
			return target, true
		}
		if entry.modal {
			return nil, true
		}
	}
	return hitTest(manager.root, x, y), false
}
