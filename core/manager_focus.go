package core

import "time"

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

func (manager *Manager) recordTouchTap(event *Event) {
	if event.Clicks > 1 {
		manager.mu.Lock()
		manager.lastTouchDownTime = manager.Now()
		manager.lastTouchDownPos = Vec2{X: event.X, Y: event.Y}
		manager.lastTouchClicks = event.Clicks
		manager.activeTouchClicks = event.Clicks
		manager.mu.Unlock()
		return
	}
	now := manager.Now()
	manager.mu.Lock()
	clicks := 1
	if !manager.lastTouchDownTime.IsZero() {
		dt := now.Sub(manager.lastTouchDownTime)
		dx := event.X - manager.lastTouchDownPos.X
		dy := event.Y - manager.lastTouchDownPos.Y
		if dt >= 0 && dt <= doubleTapWindow && dx*dx+dy*dy <= doubleTapRadiusDP*doubleTapRadiusDP {
			clicks = manager.lastTouchClicks + 1
		}
	}
	manager.lastTouchDownTime = now
	manager.lastTouchDownPos = Vec2{X: event.X, Y: event.Y}
	manager.lastTouchClicks = clicks
	manager.activeTouchClicks = clicks
	manager.mu.Unlock()
	event.Clicks = clicks
}

func (manager *Manager) checkTouchTapSlop(event Event) {
	if event.PointerKind != PointerTouch || manager.captured == nil {
		return
	}
	manager.mu.Lock()
	if !manager.lastTouchDownTime.IsZero() {
		dx := event.X - manager.lastTouchDownPos.X
		dy := event.Y - manager.lastTouchDownPos.Y
		if dx*dx+dy*dy > touchSlopDP*touchSlopDP {
			manager.lastTouchDownTime = time.Time{}
			manager.lastTouchClicks = 0
			manager.activeTouchClicks = 0
		}
	}
	manager.mu.Unlock()
}

func (manager *Manager) resetTouchTap() {
	manager.mu.Lock()
	manager.lastTouchDownTime = time.Time{}
	manager.lastTouchClicks = 0
	manager.activeTouchClicks = 0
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

// SetFocus moves keyboard and text input focus to component (or clears it if nil),
// respecting active modal popups and firing [FocusLost] on the previously focused node.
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

// SameComponent reports whether left and right refer to the same underlying [State].
func SameComponent(left, right Component) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.UIState() == right.UIState()
}

// CollectFocusable appends all visible, enabled, focusable components in
// component's subtree to result in pre-order traversal.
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

func (manager *Manager) clearInteractionLocked() (Component, dragCleanup) {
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
	manager.lastTouchDownTime = time.Time{}
	manager.lastTouchClicks = 0
	manager.activeTouchClicks = 0
	return blurred, manager.cancelDragLocked()
}

// ClearInteraction resets focus, hover, pointer capture, touch timers, and
// any active drag operation across the manager.
func (manager *Manager) ClearInteraction() {
	manager.mu.Lock()
	blurred, dragClean := manager.clearInteractionLocked()
	manager.mu.Unlock()
	manager.finishClearInteraction(blurred, dragClean)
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

// ClearSubtreeInteraction clears focus, hover, pointer capture, and drag state
// for any component inside root's subtree.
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
	manager.clearSubtreeDrag(root)
	manager.InvalidatePaint()
}

// TextInputFocused reports whether the currently focused component implements [TextInputClient].
func (manager *Manager) TextInputFocused() bool {
	_, ok := manager.textInputClient()
	return ok
}

// FocusedCaretRect returns the active text caret rectangle in viewport
// coordinates when a [TextInputClient] is focused.
func (manager *Manager) FocusedCaretRect() (Rect, bool) {
	client, ok := manager.textInputClient()
	if !ok {
		return Rect{}, false
	}
	return client.CaretRect(), true
}

// HoveredTextInput reports whether the currently hovered component implements [TextInputClient].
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

// CancelPointerCapture releases any active pointer capture, pending drag, and
// touch timers, and invalidates paint if a component was captured.
func (manager *Manager) CancelPointerCapture() {
	manager.cancelLongPress()
	manager.clearPendingDrag()
	manager.resetTouchTap()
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
