package core

import "time"

const (
	longPressDuration = 450 * time.Millisecond
	touchSlopDP       = float32(8)
)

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

func (manager *Manager) SetConsumeUnhandledInput(consume bool) {
	manager.mu.Lock()
	manager.consumeUnhandled = consume
	manager.mu.Unlock()
}

func (manager *Manager) SetGameNavigation(enabled bool) {
	manager.mu.Lock()
	manager.gameNavigation = enabled
	manager.mu.Unlock()
}

func (manager *Manager) handleTreeEvent(root Component, event Event, gameNavigation bool) bool {
	switch event.Type {
	case PointerMove:
		manager.checkLongPressSlop(event)
		if event.PointerKind == PointerTouch && manager.captured != nil {
			if interceptTouchAncestors(manager.captured, event) {
				return true
			}
		}
		target, blocked := manager.popupHit(event.X, event.Y)
		manager.setHoveredFor(target, event.PointerKind)
		if manager.captured != nil {
			target = manager.captured
		}
		return dispatchEvent(target, event) || blocked
	case PointerDown:
		if manager.captured != nil && event.Button != manager.capturedButton {
			return dispatchEvent(manager.captured, event)
		}
		target, blocked := manager.popupHit(event.X, event.Y)
		if top := manager.topInteractivePopup(); !blocked && top != nil && !top.modal && !ContainsComponent(top.content, target) {
			manager.ClosePopup(top.id)
			target, blocked = manager.popupHit(event.X, event.Y)
		}
		manager.setHoveredFor(target, event.PointerKind)
		if target == nil {
			manager.cancelLongPress()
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
		if event.PointerKind == PointerTouch {
			manager.armLongPress(target, event)
		} else {
			manager.cancelLongPress()
		}
		return dispatchEvent(target, event)
	case PointerUp:
		manager.cancelLongPress()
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

func (manager *Manager) setHovered(component Component) {
	manager.setHoveredFor(component, PointerMouse)
}

func (manager *Manager) setHoveredFor(component Component, kind PointerKind) {
	if kind == PointerTouch {
		component = nil
	}
	if SameComponent(manager.hovered, component) {
		return
	}
	if manager.hovered != nil {
		manager.hovered.UIState().hovered = false
	}
	if manager.tooltipID != 0 {
		manager.ClosePopup(manager.tooltipID)
		manager.tooltipID = 0
	}
	manager.hovered = component
	if component != nil {
		component.UIState().hovered = true
		if value := component.UIState().tooltip; value != "" && manager.topModal() == nil {
			manager.tooltipID = manager.ShowTooltip(value, Rect{X: manager.pointer.X + 14, Y: manager.pointer.Y + 18})
		}
	}
	manager.InvalidatePaint()
}

func (manager *Manager) armLongPress(target Component, event Event) {
	manager.mu.Lock()
	manager.longPressTarget = target
	manager.longPressPos = Vec2{X: event.X, Y: event.Y}
	manager.longPressID = event.PointerID
	manager.longPressKind = event.PointerKind
	manager.longPressDue = manager.Now().Add(longPressDuration)
	wake := manager.wake
	manager.mu.Unlock()
	if wake != nil {
		wake()
	}
}

func (manager *Manager) cancelLongPress() {
	manager.mu.Lock()
	manager.longPressTarget = nil
	manager.longPressDue = time.Time{}
	manager.mu.Unlock()
}

func (manager *Manager) checkLongPressSlop(event Event) {
	manager.mu.Lock()
	if manager.longPressTarget == nil || event.PointerID != manager.longPressID {
		manager.mu.Unlock()
		return
	}
	dx := event.X - manager.longPressPos.X
	dy := event.Y - manager.longPressPos.Y
	if dx*dx+dy*dy > touchSlopDP*touchSlopDP {
		manager.longPressTarget = nil
		manager.longPressDue = time.Time{}
	}
	manager.mu.Unlock()
}

func (manager *Manager) fireLongPressIfDue(now time.Time) {
	manager.mu.Lock()
	if manager.longPressTarget == nil || manager.longPressDue.IsZero() || now.Before(manager.longPressDue) {
		manager.mu.Unlock()
		return
	}
	target := manager.longPressTarget
	pos := manager.longPressPos
	id := manager.longPressID
	kind := manager.longPressKind
	manager.longPressTarget = nil
	manager.longPressDue = time.Time{}
	unhandled := manager.unhandled
	manager.mu.Unlock()

	if manager.captured == nil || !SameComponent(manager.captured, target) {
		return
	}
	evt := Event{
		Type:        LongPress,
		X:           pos.X,
		Y:           pos.Y,
		PointerKind: kind,
		PointerID:   id,
	}
	handled := dispatchEvent(target, evt)
	if !handled && unhandled != nil {
		unhandled(evt)
	}
	manager.InvalidatePaint()
}

func (manager *Manager) scrollFocusedIntoView(component Component) {
	if component == nil {
		return
	}
	for ancestor := component.UIState().parent; ancestor != nil; ancestor = ancestor.UIState().parent {
		if scroll, ok := ancestor.(Scrollable); ok {
			scroll.ScrollIntoView(component)
		} else if scroll, ok := ancestor.(interface{ ScrollIntoView(Component) bool }); ok {
			scroll.ScrollIntoView(component)
		}
	}
}

// Focus assigns keyboard and text input focus to component (or clears focus if nil).
func (manager *Manager) Focus(component Component) {
	if manager == nil {
		return
	}
	manager.SetFocus(component)
}

func (manager *Manager) SetFocus(component Component) {
	if modal := manager.topModal(); modal != nil && component != nil && !ContainsComponent(modal.content, component) {
		return
	}
	if SameComponent(manager.focused, component) {
		if client, ok := manager.textInputClient(); ok {
			client.ResetCaretBlink()
			manager.SetCaretDue(manager.Now().Add(500 * time.Millisecond))
		}
		manager.InvalidatePaint()
		return
	}
	_, wasText := manager.focused.(TextInputClient)
	if manager.focused != nil {
		manager.focused.UIState().focused = false
		manager.focused.Handle(Event{Type: FocusLost})
	}
	manager.focused = component
	if component != nil {
		component.UIState().focused = true
		manager.scrollFocusedIntoView(component)
	}
	manager.closeUnfocusedPopupsOutside(component)
	manager.SetCaretDue(time.Time{})
	client, isText := manager.textInputClient()
	if isText {
		client.ResetCaretBlink()
		manager.SetCaretDue(manager.Now().Add(500 * time.Millisecond))
	}
	if wasText != isText {
		manager.notifyTextInputFocus(isText)
	}
	manager.InvalidatePaint()
}

func (manager *Manager) focusNext(root Component, direction int) bool {
	var stackComponents [32]Component
	components := stackComponents[:0]
	CollectFocusable(root, &components)
	if len(components) == 0 {
		return false
	}
	index := -1
	for candidateIndex, candidate := range components {
		if SameComponent(candidate, manager.focused) {
			index = candidateIndex
			break
		}
	}
	if direction < 0 {
		if index < 0 {
			index = 0
		}
		index = (index - 1 + len(components)) % len(components)
	} else {
		index = (index + 1) % len(components)
	}
	manager.SetFocus(components[index])
	return true
}

func SameComponent(left, right Component) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.UIState() == right.UIState()
}

func CollectFocusable(component Component, result *[]Component) {
	if component == nil {
		return
	}
	state := component.UIState()
	if !state.Visible() || !state.Enabled() {
		return
	}
	if state.Focusable() {
		*result = append(*result, component)
	}
	for _, child := range state.children {
		CollectFocusable(child, result)
	}
}

func (manager *Manager) clearInteractionLocked() Component {
	blurred := manager.focused
	if manager.focused != nil {
		manager.focused.UIState().focused = false
	}
	if manager.hovered != nil {
		manager.hovered.UIState().hovered = false
	}
	if manager.captured != nil {
		manager.captured.UIState().pressed = false
	}
	manager.focused = nil
	manager.hovered = nil
	manager.captured = nil
	manager.caretDue = time.Time{}
	manager.longPressTarget = nil
	manager.longPressDue = time.Time{}
	return blurred
}

func (manager *Manager) ClearInteraction() {
	manager.mu.Lock()
	blurred := manager.clearInteractionLocked()
	manager.mu.Unlock()
	manager.finishClearInteraction(blurred)
}

func stateInSubtree(root *State, component Component) bool {
	if root == nil || component == nil {
		return false
	}
	for state := component.UIState(); state != nil; {
		if state == root {
			return true
		}
		if state.parent == nil {
			break
		}
		state = state.parent.UIState()
	}
	return false
}

func (manager *Manager) ClearSubtreeInteraction(root *State) {
	if stateInSubtree(root, manager.focused) {
		manager.SetFocus(nil)
	}
	if stateInSubtree(root, manager.hovered) {
		manager.setHovered(nil)
	}
	if stateInSubtree(root, manager.captured) {
		manager.captured.UIState().pressed = false
		manager.captured = nil
	}
	manager.InvalidatePaint()
}

func (manager *Manager) TextInputFocused() bool {
	_, ok := manager.textInputClient()
	return ok
}

func (manager *Manager) FocusedCaretRect() (Rect, bool) {
	client, ok := manager.textInputClient()
	if !ok {
		return Rect{}, false
	}
	return client.CaretRect(), true
}

func (manager *Manager) HoveredTextInput() bool {
	_, ok := manager.hovered.(TextInputClient)
	return ok
}

// TouchInterceptor is optionally implemented by scrollable containers that
// observe touch streams over descendants and may claim pointer capture once
// movement exceeds touch slop along an active scroll axis.
type TouchInterceptor interface {
	InterceptTouch(event Event) bool
}

func interceptTouchAncestors(target Component, event Event) bool {
	if target == nil {
		return false
	}
	for ancestor := target.UIState().parent; ancestor != nil; ancestor = ancestor.UIState().parent {
		if !ancestor.UIState().Enabled() {
			continue
		}
		if interceptor, ok := ancestor.(TouchInterceptor); ok {
			if interceptor.InterceptTouch(event) {
				return true
			}
		}
	}
	return false
}

func (manager *Manager) CancelPointerCapture() {
	manager.cancelLongPress()
	if manager.captured != nil {
		manager.captured.UIState().pressed = false
		manager.captured = nil
		manager.InvalidatePaint()
	}
}

// CapturePointer transfers pointer capture to component, releasing any
// previously captured component via CancelPointerCapture first.
func (manager *Manager) CapturePointer(component Component, button MouseButton) {
	manager.CancelPointerCapture()
	if component == nil {
		return
	}
	manager.captured = component
	manager.capturedButton = button
	component.UIState().pressed = button == MouseLeft
	manager.InvalidatePaint()
}
