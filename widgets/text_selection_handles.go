package widgets

import "github.com/banditmoscow1337/nativeforms/core"

const (
	selectionHandleRadius    float32 = 7
	selectionHandleHitSize   float32 = 36
	selectionHandleDragNone  uint8   = 0
	selectionHandleDragStart uint8   = 1
	selectionHandleDragEnd   uint8   = 2
)

type textSelectionActions struct {
	CanCut       bool
	CanCopy      bool
	CanPaste     bool
	CanSelectAll bool
	OnCut        func()
	OnCopy       func()
	OnPaste      func()
	OnSelectAll  func()
}

func selectionHandleRects(startBottom, endBottom core.Vec2) (startHit, endHit core.Rect) {
	half := selectionHandleHitSize * 0.5
	startHit = core.Rect{
		X: startBottom.X - half,
		Y: startBottom.Y + selectionHandleRadius - half,
		W: selectionHandleHitSize,
		H: selectionHandleHitSize,
	}
	endHit = core.Rect{
		X: endBottom.X - half,
		Y: endBottom.Y + selectionHandleRadius - half,
		W: selectionHandleHitSize,
		H: selectionHandleHitSize,
	}
	return startHit, endHit
}

func paintSelectionHandles(canvas *core.Canvas, startTop, startBottom, endTop, endBottom core.Vec2) {
	theme := canvas.Theme()
	accent := theme.Accent
	border := theme.Panel
	d := selectionHandleRadius * 2

	// Start stem + teardrop/circle knob
	canvas.Rect(core.Rect{
		X: startTop.X - 1,
		Y: startTop.Y,
		W: 2,
		H: core.MaxFloat32(0, startBottom.Y-startTop.Y),
	}, accent)
	startKnob := core.Rect{
		X: startBottom.X - selectionHandleRadius,
		Y: startBottom.Y,
		W: d,
		H: d,
	}
	canvas.RoundedRect(startKnob, selectionHandleRadius, accent)
	canvas.RoundedBorder(startKnob, selectionHandleRadius, 1.2, border)

	// End stem + teardrop/circle knob
	canvas.Rect(core.Rect{
		X: endTop.X - 1,
		Y: endTop.Y,
		W: 2,
		H: core.MaxFloat32(0, endBottom.Y-endTop.Y),
	}, accent)
	endKnob := core.Rect{
		X: endBottom.X - selectionHandleRadius,
		Y: endBottom.Y,
		W: d,
		H: d,
	}
	canvas.RoundedRect(endKnob, selectionHandleRadius, accent)
	canvas.RoundedBorder(endKnob, selectionHandleRadius, 1.2, border)
}

func openTextSelectionBar(manager *core.Manager, owner core.Component, anchor func() core.Rect, actions textSelectionActions) core.PopupID {
	if manager == nil || owner == nil {
		return 0
	}
	bar := NewStack(core.Horizontal, 4)
	bar.BackgroundRole = core.ThemeRolePanelAlt
	bar.BorderRole = core.ThemeRoleBorder
	bar.BorderWidth = 1
	bar.Padding = core.Symmetric(6, 4)
	bar.CornerRadius = core.MaxFloat32(8, manager.Theme().CornerRadius)

	var popupID core.PopupID
	addBtn := func(label string, enabled bool, fn func()) {
		btn := NewCompactButton(label, func() {
			if popupID != 0 {
				manager.ClosePopup(popupID)
			}
			if fn != nil {
				fn()
			}
		})
		btn.SetEnabled(enabled)
		btn.SetFocusable(false)
		bar.Add(btn)
	}

	addBtn("Cut", actions.CanCut, actions.OnCut)
	addBtn("Copy", actions.CanCopy, actions.OnCopy)
	addBtn("Paste", actions.CanPaste, actions.OnPaste)
	addBtn("Select All", actions.CanSelectAll, actions.OnSelectAll)

	popupID = manager.OpenUnfocusedPopup(bar, core.PopupOptions{
		Owner:  owner,
		Anchor: anchor,
	})
	return popupID
}
