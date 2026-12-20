package core

const (
	dragSlopDP = float32(5)
)

var defaultDragPreviewOffset = Vec2{X: 12, Y: 12}

// DragPayload describes an in-app drag operation initiated by a [DragSource].
type DragPayload struct {
	// Kind identifies the semantic payload type (e.g. "jira-issue", "task-card").
	Kind string
	// Data holds arbitrary application-defined payload data.
	Data any
	// Preview is an optional detached component rendered in the top overlay
	// layer following the pointer during the drag.
	Preview Component
	// PaintPreview is an optional custom drawing callback used when Preview is nil.
	// pos is the current pointer position plus PreviewOffset.
	PaintPreview func(canvas *Canvas, pos Vec2)
	// PreviewOffset shifts the preview relative to the pointer. When Preview is
	// non-nil and PreviewOffset is zero, a default (12, 12) dp offset is applied
	// so the cursor does not obscure the top-left corner of the preview.
	PreviewOffset Vec2
	// OnEnd is an optional callback invoked when the drag concludes; dropped is
	// true only when a DropTarget accepted the drop via OnDrop.
	OnEnd func(dropped bool)
}

// DragSource is optionally implemented by components that can initiate an
// in-app drag operation when the user presses and drags past drag slop (~5 dp).
type DragSource interface {
	DragPayloadAt(pos Vec2) *DragPayload
}

// DropTarget is optionally implemented by components that can accept in-app
// drag payloads dropped onto them. OnDragLeave is invoked when the pointer
// leaves the target or when the drag is cancelled; on release over an active
// target, OnDrop is invoked instead.
type DropTarget interface {
	CanDrop(payload *DragPayload, pos Vec2) bool
	OnDragOver(payload *DragPayload, pos Vec2)
	OnDragLeave()
	OnDrop(payload *DragPayload, pos Vec2) bool
}

type dragState struct {
	pendingTarget Component
	pendingOrigin Vec2
	pendingButton MouseButton
	pendingKind   PointerKind
	pendingID     int32

	active       bool
	source       Component
	payload      *DragPayload
	pos          Vec2
	target       DropTarget
	targetComp   Component
	previewBound bool
}

type dragCleanup struct {
	wasActive    bool
	target       DropTarget
	payload      *DragPayload
	preview      Component
	previewBound bool
}

// Dragging reports whether an in-app drag operation is currently active.
func (manager *Manager) Dragging() bool {
	if manager == nil {
		return false
	}
	manager.mu.RLock()
	active := manager.drag.active
	manager.mu.RUnlock()
	return active
}

// DragPayload returns the payload of the active in-app drag operation, or nil.
func (manager *Manager) DragPayload() *DragPayload {
	if manager == nil {
		return nil
	}
	manager.mu.RLock()
	var payload *DragPayload
	if manager.drag.active {
		payload = manager.drag.payload
	}
	manager.mu.RUnlock()
	return payload
}

// DragPosition returns the current pointer position of the active drag operation.
func (manager *Manager) DragPosition() Vec2 {
	if manager == nil {
		return Vec2{}
	}
	manager.mu.RLock()
	var pos Vec2
	if manager.drag.active {
		pos = manager.drag.pos
	}
	manager.mu.RUnlock()
	return pos
}

// CancelDrag cancels any active or pending in-app drag operation, notifies the
// active DropTarget via OnDragLeave and the payload via OnEnd(false), and
// returns true if an active drag was cancelled.
func (manager *Manager) CancelDrag() bool {
	if manager == nil {
		return false
	}
	manager.mu.Lock()
	cleanup := manager.cancelDragLocked()
	manager.mu.Unlock()
	manager.finishCancelDrag(cleanup, true)
	if cleanup.wasActive {
		manager.InvalidatePaint()
	}
	return cleanup.wasActive
}

func (manager *Manager) cancelDragLocked() dragCleanup {
	var cleanup dragCleanup
	if manager.drag.active {
		cleanup = dragCleanup{
			wasActive:    true,
			target:       manager.drag.target,
			payload:      manager.drag.payload,
			previewBound: manager.drag.previewBound,
		}
		if manager.drag.payload != nil {
			cleanup.preview = manager.drag.payload.Preview
		}
	}
	manager.drag = dragState{}
	return cleanup
}

func (manager *Manager) finishCancelDrag(cleanup dragCleanup, invokeCallbacks bool) {
	if !cleanup.wasActive {
		return
	}
	if cleanup.previewBound && cleanup.preview != nil {
		BindTree(cleanup.preview, nil, nil)
	}
	if !invokeCallbacks {
		return
	}
	if cleanup.target != nil {
		cleanup.target.OnDragLeave()
	}
	if cleanup.payload != nil && cleanup.payload.OnEnd != nil {
		cleanup.payload.OnEnd(false)
	}
}

func hasDragSourceAncestor(component Component) bool {
	for c := component; c != nil; c = c.UIState().parent {
		if !c.UIState().Enabled() || !c.UIState().Visible() {
			continue
		}
		if _, ok := c.(DragSource); ok {
			return true
		}
	}
	return false
}

func findDragPayload(component Component, origin Vec2) (Component, *DragPayload) {
	for c := component; c != nil; c = c.UIState().parent {
		if !c.UIState().Enabled() || !c.UIState().Visible() {
			continue
		}
		if src, ok := c.(DragSource); ok {
			if payload := src.DragPayloadAt(origin); payload != nil {
				return c, payload
			}
		}
	}
	return nil, nil
}

func (manager *Manager) armPendingDrag(target Component, event Event) {
	if target == nil || !hasDragSourceAncestor(target) {
		manager.clearPendingDrag()
		return
	}
	manager.mu.Lock()
	manager.drag.pendingTarget = target
	manager.drag.pendingOrigin = Vec2{X: event.X, Y: event.Y}
	manager.drag.pendingButton = event.Button
	manager.drag.pendingKind = event.PointerKind
	manager.drag.pendingID = event.PointerID
	manager.mu.Unlock()
}

func (manager *Manager) clearPendingDrag() {
	manager.mu.Lock()
	manager.drag.pendingTarget = nil
	manager.mu.Unlock()
}

func (manager *Manager) handleDragMove(event Event) bool {
	manager.mu.Lock()
	if !manager.drag.active {
		manager.mu.Unlock()
		return false
	}
	if event.PointerKind == PointerTouch && event.PointerID != manager.drag.pendingID {
		manager.mu.Unlock()
		return true
	}
	pos := Vec2{X: event.X, Y: event.Y}
	manager.drag.pos = pos
	manager.mu.Unlock()

	manager.updateDragTarget(pos)
	manager.InvalidatePaint()
	return true
}

func (manager *Manager) maybeStartDrag(event Event) bool {
	manager.mu.Lock()
	if manager.drag.active || manager.drag.pendingTarget == nil {
		manager.mu.Unlock()
		return false
	}
	if event.PointerKind == PointerTouch && event.PointerID != manager.drag.pendingID {
		manager.mu.Unlock()
		return false
	}
	dx := event.X - manager.drag.pendingOrigin.X
	dy := event.Y - manager.drag.pendingOrigin.Y
	if dx*dx+dy*dy < dragSlopDP*dragSlopDP {
		manager.mu.Unlock()
		return false
	}
	pendingTarget := manager.drag.pendingTarget
	origin := manager.drag.pendingOrigin
	manager.drag.pendingTarget = nil
	manager.mu.Unlock()

	source, payload := findDragPayload(pendingTarget, origin)
	if payload == nil {
		return false
	}

	manager.cancelLongPress()
	manager.resetTouchTap()
	manager.setHovered(nil)

	if prevCaptured := manager.captured; prevCaptured != nil {
		prevCaptured.UIState().pressed = false
		manager.captured = nil
		dispatchEvent(prevCaptured, Event{
			Type:        PointerCancel,
			X:           event.X,
			Y:           event.Y,
			PointerKind: event.PointerKind,
			PointerID:   event.PointerID,
		})
	}

	previewBound := false
	if payload.Preview != nil && payload.Preview.UIState().manager == nil {
		BindTree(payload.Preview, nil, manager)
		manager.mu.RLock()
		theme := manager.theme
		lm := manager.lang
		manager.mu.RUnlock()
		ApplyTheme(payload.Preview, theme)
		if lm != nil {
			applyLocale(payload.Preview, lm)
		}
		previewBound = true
	}

	pos := Vec2{X: event.X, Y: event.Y}
	manager.mu.Lock()
	manager.drag.active = true
	manager.drag.source = source
	manager.drag.payload = payload
	manager.drag.pos = pos
	manager.drag.previewBound = previewBound
	manager.mu.Unlock()

	manager.updateDragTarget(pos)
	manager.InvalidatePaint()
	return true
}

func (manager *Manager) updateDragTarget(pos Vec2) {
	manager.mu.RLock()
	active := manager.drag.active
	payload := manager.drag.payload
	prevTarget := manager.drag.target
	prevComp := manager.drag.targetComp
	manager.mu.RUnlock()
	if !active || payload == nil {
		return
	}

	hit, _ := manager.popupHit(pos.X, pos.Y)
	var nextTarget DropTarget
	var nextComp Component
	for c := hit; c != nil; c = c.UIState().parent {
		if !c.UIState().Enabled() || !c.UIState().Visible() {
			continue
		}
		if dt, ok := c.(DropTarget); ok && dt.CanDrop(payload, pos) {
			nextTarget = dt
			nextComp = c
			break
		}
	}

	changed := !SameComponent(prevComp, nextComp)
	if changed {
		manager.mu.Lock()
		if manager.drag.active {
			manager.drag.target = nextTarget
			manager.drag.targetComp = nextComp
		}
		manager.mu.Unlock()
		if prevTarget != nil {
			prevTarget.OnDragLeave()
		}
	}
	if nextTarget != nil {
		nextTarget.OnDragOver(payload, pos)
	}
}

func (manager *Manager) finishDragDrop(pos Vec2) bool {
	manager.updateDragTarget(pos)

	manager.mu.Lock()
	if !manager.drag.active {
		manager.mu.Unlock()
		return false
	}
	target := manager.drag.target
	payload := manager.drag.payload
	previewBound := manager.drag.previewBound
	var preview Component
	if payload != nil {
		preview = payload.Preview
	}
	manager.drag = dragState{}
	manager.mu.Unlock()

	if previewBound && preview != nil {
		BindTree(preview, nil, nil)
	}

	dropped := false
	if target != nil && payload != nil {
		dropped = target.OnDrop(payload, pos)
	}
	if payload != nil && payload.OnEnd != nil {
		payload.OnEnd(dropped)
	}
	manager.InvalidatePaint()
	return true
}

func (manager *Manager) clearSubtreeDrag(root *State) {
	manager.mu.Lock()
	if stateInSubtree(root, manager.drag.pendingTarget) {
		manager.drag.pendingTarget = nil
	}
	if stateInSubtree(root, manager.drag.source) {
		manager.drag.source = nil
	}
	var leftTarget DropTarget
	if stateInSubtree(root, manager.drag.targetComp) {
		leftTarget = manager.drag.target
		manager.drag.target = nil
		manager.drag.targetComp = nil
	}
	manager.mu.Unlock()
	if leftTarget != nil {
		leftTarget.OnDragLeave()
	}
}

func (manager *Manager) paintDragPreview(canvas *Canvas, viewport Rect) {
	manager.mu.RLock()
	active := manager.drag.active
	payload := manager.drag.payload
	pos := manager.drag.pos
	manager.mu.RUnlock()
	if !active || payload == nil {
		return
	}
	if payload.Preview != nil {
		offset := payload.PreviewOffset
		if offset == (Vec2{}) {
			offset = defaultDragPreviewOffset
		}
		size := payload.Preview.Measure(Constraints{
			Max:      Vec2{X: viewport.W, Y: viewport.H},
			BoundedX: true,
			BoundedY: true,
		})
		if size.X <= 0 || size.Y <= 0 {
			return
		}
		bounds := Rect{
			X: pos.X + offset.X,
			Y: pos.Y + offset.Y,
			W: size.X,
			H: size.Y,
		}
		payload.Preview.Arrange(bounds)
		paintComponent(payload.Preview, canvas)
		return
	}
	if payload.PaintPreview != nil {
		payload.PaintPreview(canvas, Vec2{
			X: pos.X + payload.PreviewOffset.X,
			Y: pos.Y + payload.PreviewOffset.Y,
		})
	}
}
