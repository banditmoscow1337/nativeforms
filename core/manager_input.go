package core

import "time"

const (
	longPressDuration = 450 * time.Millisecond
	touchSlopDP       = float32(8)
	doubleTapWindow   = 300 * time.Millisecond
	doubleTapRadiusDP = float32(24)
)

// HandleEvent processes pending callbacks and routes event through popups,
// focused/hit components, shortcuts, and the unhandled-event fallback.
func (manager *Manager) HandleEvent(event Event) bool {
	manager.ProcessPending()
	manager.mu.RLock()
	root := manager.root
	visible := manager.visible
	interactive := manager.interactive
	unhandled := manager.unhandled
	consumeUnhandled := manager.consumeUnhandled
	gameNavigation := manager.gameNavigation
	manager.mu.RUnlock()

	if event.IsPointer() {
		manager.pointer = Vec2{X: event.X, Y: event.Y}
	}
	handled := false
	if visible && interactive && root != nil {
		handled = manager.handleTreeEvent(root, event, gameNavigation)
	}
	if !handled && unhandled != nil {
		handled = unhandled(event)
	}
	if visible && interactive && root != nil && (event.Type == PointerDown || event.Type == PointerUp || event.Type == PointerCancel) {
		manager.InvalidatePaint()
	}
	return handled || (visible && interactive && root != nil && consumeUnhandled)
}

// SetConsumeUnhandledInput controls whether [Manager.HandleEvent] reports
// unhandled events as consumed whenever the UI is visible and interactive.
func (manager *Manager) SetConsumeUnhandledInput(consume bool) {
	manager.mu.Lock()
	manager.consumeUnhandled = consume
	manager.mu.Unlock()
}

// SetGameNavigation enables or disables W/S and Up/Down arrow focus traversal.
func (manager *Manager) SetGameNavigation(enabled bool) {
	manager.mu.Lock()
	manager.gameNavigation = enabled
	manager.mu.Unlock()
}

func (manager *Manager) handleTreeEvent(root Component, event Event, gameNavigation bool) bool {
	switch event.Type {
	case PointerMove:
		if manager.handleDragMove(event) {
			return true
		}
		manager.checkLongPressSlop(event)
		manager.checkTouchTapSlop(event)
		if event.PointerKind == PointerTouch && manager.captured != nil {
			if interceptTouchAncestors(manager.captured, event) {
				manager.resetTouchTap()
				return true
			}
		}
		if manager.maybeStartDrag(event) {
			return true
		}
		target, blocked := manager.popupHit(event.X, event.Y)
		manager.setHoveredFor(target, event.PointerKind)
		if manager.captured != nil {
			target = manager.captured
		}
		return dispatchEvent(target, event) || blocked
	case PointerDown:
		if manager.Dragging() {
			if event.Button == MouseRight {
				manager.CancelDrag()
			}
			return true
		}
		if event.Button == MouseLeft && manager.handleNotificationClick(event.X, event.Y) {
			manager.resetTouchTap()
			return true
		}
		if manager.captured != nil && event.Button != manager.capturedButton {
			if event.Button == MouseRight {
				manager.clearPendingDrag()
			}
			return dispatchEvent(manager.captured, event)
		}
		if event.PointerKind == PointerTouch && event.Button == MouseLeft {
			manager.recordTouchTap(&event)
		}
		target, blocked := manager.popupHit(event.X, event.Y)
		if top := manager.topInteractivePopup(); top != nil && !top.modal &&
			(!top.anchoredPopover || top.dismissOnOutsideClick) &&
			!ContainsComponent(top.content, target) &&
			!top.resolvedBounds.Contains(event.X, event.Y) {
			manager.ClosePopup(top.id)
			target, blocked = manager.popupHit(event.X, event.Y)
		}
		manager.setHoveredFor(target, event.PointerKind)
		if target == nil {
			manager.cancelLongPress()
			manager.clearPendingDrag()
			if blocked {
				if modal := manager.topModal(); modal != nil && modal.dismissOnScrim {
					manager.ClosePopup(modal.id)
				}
			} else {
				manager.SetFocus(nil)
			}
			return blocked
		}
		if event.PointerKind == PointerTouch {
			if interceptTouchAncestors(target, event) {
				manager.resetTouchTap()
				return true
			}
		}
		if manager.unfocusedPopupFor(target) == nil {
			if target.UIState().Focusable() {
				manager.SetFocus(target)
			} else {
				manager.SetFocus(nil)
			}
		}
		manager.captured = target
		manager.capturedButton = event.Button
		target.UIState().pressed = event.Button == MouseLeft
		if event.Button == MouseLeft {
			manager.armPendingDrag(target, event)
		} else {
			manager.clearPendingDrag()
		}
		if event.PointerKind == PointerTouch {
			manager.armLongPress(target, event)
		} else {
			manager.cancelLongPress()
		}
		return dispatchEvent(target, event)
	case PointerUp:
		manager.cancelLongPress()
		manager.clearPendingDrag()
		if event.PointerKind == PointerTouch && event.Clicks == 0 {
			manager.mu.Lock()
			if manager.activeTouchClicks > 0 {
				event.Clicks = manager.activeTouchClicks
			}
			manager.activeTouchClicks = 0
			manager.mu.Unlock()
		}
		if manager.Dragging() {
			if event.Button == MouseRight {
				manager.CancelDrag()
				return true
			}
			return manager.finishDragDrop(Vec2{X: event.X, Y: event.Y})
		}
		if manager.captured != nil && event.Button != manager.capturedButton {
			return dispatchEvent(manager.captured, event)
		}
		target := manager.captured
		blocked := false
		if target == nil {
			target, blocked = manager.popupHit(event.X, event.Y)
		}
		handled := dispatchEvent(target, event)
		if event.PointerKind == PointerTouch && target != nil {
			interceptTouchAncestors(target, event)
		}
		if manager.captured != nil {
			manager.captured.UIState().pressed = false
		}
		manager.captured = nil
		if event.PointerKind == PointerTouch {
			manager.setHoveredFor(nil, PointerTouch)
		}
		return handled || blocked
	case PointerCancel:
		manager.cancelLongPress()
		manager.clearPendingDrag()
		manager.resetTouchTap()
		if manager.Dragging() {
			manager.CancelDrag()
			return true
		}
		if event.PointerKind == PointerTouch {
			manager.setHoveredFor(nil, PointerTouch)
		}
		target := manager.captured
		if target == nil {
			return false
		}
		target.UIState().pressed = false
		manager.captured = nil
		handled := dispatchEvent(target, event)
		if event.PointerKind == PointerTouch {
			interceptTouchAncestors(target, event)
		}
		return handled
	case LongPress:
		target := manager.captured
		if target == nil {
			target, _ = manager.popupHit(event.X, event.Y)
		}
		return dispatchEvent(target, event)
	case PointerScroll:
		target, blocked := manager.popupHit(event.X, event.Y)
		if target == nil {
			return blocked
		}
		return dispatchScroll(target, event)
	case TextInput, CompositionStart, CompositionUpdate, CompositionEnd:
		return dispatchEvent(manager.focused, event)
	case KeyDown, KeyUp:
		if event.Type == KeyDown && (event.Key == KeyEscape || event.Key == KeyBack) && manager.Dragging() {
			return manager.CancelDrag()
		}
		if event.Type == KeyDown && (event.Key == KeyEscape || event.Key == KeyBack) {
			if client, ok := manager.textInputClient(); ok && client.TextInputComposing() && dispatchEvent(manager.focused, event) {
				return true
			}
		}
		if event.Type == KeyDown && manager.popupKey(event) {
			return true
		}
		if event.Type == KeyDown && (event.Key == KeyEscape || event.Key == KeyBack) {
			if top := manager.topInteractivePopup(); top != nil {
				return manager.ClosePopup(top.id)
			}
		}
		if event.Type == KeyDown && event.Key == KeyBack {
			if dispatchBack(root) {
				return true
			}
		}
		for target := manager.focused; target != nil; target = target.UIState().parent {
			if !target.UIState().Enabled() {
				continue
			}
			if target.Handle(event) {
				return true
			}
			if event.Type == KeyDown && manager.handleShortcut(event, target) {
				return true
			}
		}
		if event.Type == KeyDown {
			if manager.handleShortcut(event, nil) {
				return true
			}
			if modal := manager.topModal(); modal != nil {
				root = modal.content
			} else if top := manager.topInteractivePopup(); top != nil {
				root = top.content
			}
			switch event.Key {
			case KeyTab:
				if event.Mods&ModShift != 0 {
					return manager.focusNext(root, -1)
				}
				return manager.focusNext(root, 1)
			case KeyDownArrow, KeyS:
				if gameNavigation && event.Mods == 0 {
					return manager.focusNext(root, 1)
				}
			case KeyUpArrow, KeyW:
				if gameNavigation && event.Mods == 0 {
					return manager.focusNext(root, -1)
				}
			}
		}
		if manager.focused == nil {
			return dispatchEvent(root, event)
		}
	}
	return false
}

func hitTest(component Component, x, y float32) Component {
	return hitTestMode(component, x, y, true)
}

func hitTestMode(component Component, x, y float32, allowHitPad bool) Component {
	if component == nil {
		return nil
	}
	state := component.UIState()
	if !state.Visible() || !state.Enabled() {
		return nil
	}
	if state.clip && !state.rect.Contains(x, y) {
		if allowHitPad && state.hasHitExpansion() && state.HitBounds().Contains(x, y) {
			return component
		}
		return nil
	}
	inRect := state.rect.Contains(x, y)
	if inRect || !state.clip {
		for index := len(state.children) - 1; index >= 0; index-- {
			if target := hitTestMode(state.children[index], x, y, false); target != nil {
				return target
			}
		}
		if allowHitPad {
			for index := len(state.children) - 1; index >= 0; index-- {
				if target := hitTestMode(state.children[index], x, y, true); target != nil {
					return target
				}
			}
		}
	}
	if inRect {
		return component
	}
	if allowHitPad && state.hasHitExpansion() && state.HitBounds().Contains(x, y) {
		return component
	}
	return nil
}

func dispatchEvent(target Component, event Event) bool {
	for target != nil {
		if target.UIState().Enabled() && target.Handle(event) {
			return true
		}
		target = target.UIState().parent
	}
	return false
}

// BackHandler is optionally implemented by visible, enabled components (such as
// slide-over drawers or navigation stacks) that participate in universal Back
// navigation (KeyBack) regardless of keyboard focus.
type BackHandler interface {
	HandleBack() bool
}

// dispatchBack walks the visible, enabled component tree in reverse paint order
// (topmost child first, post-order) so foreground overlays such as an open
// Drawer close before underlying navigation stacks pop.
func dispatchBack(component Component) bool {
	if component == nil {
		return false
	}
	state := component.UIState()
	if !state.Visible() || !state.Enabled() {
		return false
	}
	for i := len(state.children) - 1; i >= 0; i-- {
		if dispatchBack(state.children[i]) {
			return true
		}
	}
	if handler, ok := component.(BackHandler); ok && handler.HandleBack() {
		return true
	}
	return false
}

// Scrollable is implemented by scroll containers that consume wheel deltas and reveal focused descendants.
type Scrollable interface {
	ScrollBy(dx, dy float32) Vec2
	ScrollIntoView(target Component)
}

func dispatchScroll(target Component, event Event) bool {
	remaining := Vec2{X: -event.Scroll.X * 40, Y: -event.Scroll.Y * 40}
	used := false
	for target != nil {
		if target.UIState().Enabled() {
			if panel, ok := target.(Scrollable); ok {
				before := remaining
				remaining = panel.ScrollBy(remaining.X, remaining.Y)
				if remaining != before {
					used = true
				}
				if remaining == (Vec2{}) {
					return true
				}
			} else {
				event.Scroll = Vec2{X: -remaining.X / 40, Y: -remaining.Y / 40}
				if target.Handle(event) {
					return true
				}
			}
		}
		target = target.UIState().parent
	}
	return used
}
