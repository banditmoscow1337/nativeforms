package core

const (
	bottomSheetHandleHeight     float32 = 24
	bottomSheetDismissThreshold float32 = 64
)

type bottomSheetContainer struct {
	State
	content     Component
	popupID     PopupID
	dragOffsetY float32
	dragging    bool
	dragStartY  float32
	pointerID   int32
}

var _ TouchInterceptor = (*bottomSheetContainer)(nil)

func newBottomSheetContainer(content Component) *bottomSheetContainer {
	s := &bottomSheetContainer{content: content}
	s.Init(s)
	s.Add(content)
	return s
}

func (s *bottomSheetContainer) safeBottom() float32 {
	if s.manager == nil || s.manager.IMEInsets().Bottom > 0 {
		return 0
	}
	return s.manager.SafeAreaInsets().Bottom
}

func (s *bottomSheetContainer) Measure(constraints Constraints) Vec2 {
	safeB := s.safeBottom()
	chrome := bottomSheetHandleHeight + safeB
	childC := constraints
	if childC.HasMaxY() {
		childC.Max.Y = MaxFloat32(0, childC.Max.Y-chrome)
		childC.Min.Y = MinFloat32(childC.Min.Y, childC.Max.Y)
	}
	size := Vec2{X: constraints.Max.X, Y: chrome}
	if s.content != nil {
		cs := s.content.Measure(childC)
		size.X = MaxFloat32(size.X, cs.X)
		size.Y = cs.Y + chrome
	}
	return constraints.Constrain(size)
}

func (s *bottomSheetContainer) Arrange(r Rect) {
	s.SetBounds(r)
	if s.content != nil {
		safeB := s.safeBottom()
		s.content.Arrange(Rect{
			X: r.X,
			Y: r.Y + bottomSheetHandleHeight,
			W: r.W,
			H: MaxFloat32(0, r.H-bottomSheetHandleHeight-safeB),
		})
	}
}

func (s *bottomSheetContainer) Paint(canvas *Canvas) {
	if s.Bounds().Empty() {
		return
	}
	theme := canvas.Theme()
	r := s.Bounds()
	radius := MaxFloat32(12, theme.CornerRadius)
	bg := theme.PanelAlt
	bg.A = 1
	canvas.RoundedRect(r, radius, bg)
	canvas.RoundedBorder(r, radius, 1, theme.Border)
	// Top drag handle pill
	pillW, pillH := float32(36), float32(4)
	pill := Rect{X: r.X + (r.W-pillW)*0.5, Y: r.Y + (bottomSheetHandleHeight-pillH)*0.5, W: pillW, H: pillH}
	canvas.RoundedRect(pill, 2, theme.MutedText.WithAlpha(0.55))
}

func (s *bottomSheetContainer) InterceptTouch(event Event) bool {
	if event.PointerKind != PointerTouch {
		return false
	}
	switch event.Type {
	case PointerDown:
		if event.Button == MouseLeft && s.Bounds().Contains(event.X, event.Y) {
			s.dragStartY = event.Y
			s.pointerID = event.PointerID
		}
	case PointerMove:
		if event.PointerID == s.pointerID && !s.dragging {
			dy := event.Y - s.dragStartY
			if dy >= touchSlopDP && s.dragStartY <= s.Bounds().Y+bottomSheetHandleHeight+24 {
				s.dragging = true
				s.dragOffsetY = MaxFloat32(0, dy)
				if s.manager != nil {
					s.manager.CapturePointer(s, MouseLeft)
				}
				s.InvalidateLayout()
				return true
			}
		}
	}
	return false
}

func (s *bottomSheetContainer) Handle(event Event) bool {
	switch event.Type {
	case PointerDown:
		if event.Button == MouseLeft && s.Bounds().Contains(event.X, event.Y) && event.Y <= s.Bounds().Y+bottomSheetHandleHeight {
			s.dragging = true
			s.dragStartY = event.Y
			s.pointerID = event.PointerID
			s.dragOffsetY = 0
			return true
		}
	case PointerMove:
		if s.dragging {
			s.dragOffsetY = MaxFloat32(0, event.Y-s.dragStartY)
			s.InvalidateLayout()
			return true
		}
	case PointerUp, PointerCancel:
		if s.dragging {
			dismiss := event.Type == PointerUp && s.dragOffsetY >= bottomSheetDismissThreshold
			s.dragging = false
			s.dragOffsetY = 0
			if dismiss && s.manager != nil && s.popupID != 0 {
				s.manager.ClosePopup(s.popupID)
				return true
			}
			s.InvalidateLayout()
			return true
		}
	}
	return s.State.Handle(event)
}

// OpenBottomSheet opens content inside a modal bottom sheet anchored to the
// bottom of the viewport with a dimmed scrim, swipe-down dismiss, scrim-tap
// dismiss, and Back/Escape key dismissal.
func (manager *Manager) OpenBottomSheet(content Component, maxHeight float32) PopupID {
	if content == nil {
		return 0
	}
	manager.CancelPointerCapture()
	manager.setHovered(nil)
	if manager.tooltipID != 0 {
		manager.ClosePopup(manager.tooltipID)
		manager.tooltipID = 0
	}
	sheet := newBottomSheetContainer(content)
	manager.nextPopup++
	id := manager.nextPopup
	sheet.popupID = id
	BindTree(sheet, nil, manager)
	ApplyTheme(sheet, manager.theme)
	if manager.lang != nil {
		applyLocale(sheet, manager.lang)
	}
	manager.mu.Lock()
	manager.popups = append(manager.popups, popupEntry{
		id:             id,
		content:        sheet,
		bounds:         Rect{H: maxHeight},
		modal:          true,
		previous:       manager.focused,
		anchorMode:     AnchorBottom,
		dismissOnScrim: true,
	})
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

func placeAnchoredPopover(anchor, viewport Rect, w, h, offset float32, preferred PopoverSide) Rect {
	var order [4]PopoverSide
	switch preferred {
	case PopoverSideTop:
		order = [4]PopoverSide{PopoverSideTop, PopoverSideBottom, PopoverSideRight, PopoverSideLeft}
	case PopoverSideRight:
		order = [4]PopoverSide{PopoverSideRight, PopoverSideLeft, PopoverSideBottom, PopoverSideTop}
	case PopoverSideLeft:
		order = [4]PopoverSide{PopoverSideLeft, PopoverSideRight, PopoverSideBottom, PopoverSideTop}
	default: // PopoverSideAuto, PopoverSideBottom
		order = [4]PopoverSide{PopoverSideBottom, PopoverSideTop, PopoverSideRight, PopoverSideLeft}
	}

	vx0, vy0 := viewport.X, viewport.Y
	vx1, vy1 := viewport.X+viewport.W, viewport.Y+viewport.H

	chosen := order[0]
	foundFit := false
	bestSpace := float32(-1e9)
	for _, side := range order {
		var fits bool
		var space float32
		switch side {
		case PopoverSideBottom:
			space = vy1 - (anchor.Y + anchor.H + offset)
			fits = space >= h
		case PopoverSideTop:
			space = (anchor.Y - offset) - vy0
			fits = space >= h
		case PopoverSideRight:
			space = vx1 - (anchor.X + anchor.W + offset)
			fits = space >= w
		case PopoverSideLeft:
			space = (anchor.X - offset) - vx0
			fits = space >= w
		}
		if fits {
			chosen = side
			foundFit = true
			break
		}
		if !foundFit && space > bestSpace {
			bestSpace = space
			chosen = side
		}
	}

	var x, y float32
	switch chosen {
	case PopoverSideTop:
		x = anchor.X
		y = anchor.Y - offset - h
	case PopoverSideRight:
		x = anchor.X + anchor.W + offset
		y = anchor.Y
	case PopoverSideLeft:
		x = anchor.X - offset - w
		y = anchor.Y
	default: // PopoverSideBottom
		x = anchor.X
		y = anchor.Y + anchor.H + offset
	}
	x = ClampFloat32(x, vx0, vx1-w)
	y = ClampFloat32(y, vy0, vy1-h)
	return Rect{X: x, Y: y, W: w, H: h}
}

func (manager *Manager) layoutPopups(viewport Rect) {
	for i := range manager.popups {
		entry := &manager.popups[i]
		if entry.anchorMode == AnchorBottom {
			imeB := manager.IMEInsets().Bottom
			availBottom := MaxFloat32(viewport.Y, viewport.Y+viewport.H-imeB)
			availH := MaxFloat32(0, availBottom-viewport.Y)
			maxW := MaxFloat32(0, viewport.W)
			maxH := availH
			if imeB <= 0 {
				maxH = MaxFloat32(0, availH*0.85)
			} else {
				topSafe := manager.SafeAreaInsets().Top
				if availH > topSafe {
					maxH = availH - topSafe
				}
			}
			if entry.bounds.H > 0 {
				maxH = MinFloat32(maxH, entry.bounds.H)
			}
			size := entry.content.Measure(Constraints{
				Min:      Vec2{X: maxW},
				Max:      Vec2{X: maxW, Y: maxH},
				BoundedX: true,
				BoundedY: true,
			})
			h := MinFloat32(maxH, MaxFloat32(0, size.Y))
			dragY := float32(0)
			if sheet, ok := entry.content.(*bottomSheetContainer); ok {
				dragY = sheet.dragOffsetY
			}
			bounds := Rect{
				X: viewport.X,
				Y: availBottom - h + dragY,
				W: maxW,
				H: h,
			}
			entry.resolvedBounds = bounds
			entry.content.Arrange(bounds)
			continue
		}
		bounds := entry.bounds
		var anchor Rect
		if entry.anchor != nil {
			anchor = entry.anchor()
			bounds.X, bounds.Y = anchor.X, anchor.Y+anchor.H
		}
		maxWidth := MaxFloat32(0, viewport.W)
		maxHeight := MaxFloat32(0, viewport.H)
		if bounds.W <= 0 || bounds.H <= 0 {
			size := entry.content.Measure(Constraints{Max: Vec2{X: maxWidth, Y: maxHeight}, BoundedX: true, BoundedY: true})
			if bounds.W <= 0 {
				bounds.W = size.X
			}
			if bounds.H <= 0 {
				bounds.H = size.Y
			}
		}
		bounds.W = MinFloat32(maxWidth, MaxFloat32(0, bounds.W))
		bounds.H = MinFloat32(maxHeight, MaxFloat32(0, bounds.H))
		if entry.anchoredPopover && entry.anchor != nil {
			bounds = placeAnchoredPopover(anchor, viewport, bounds.W, bounds.H, entry.popoverOffset, entry.popoverSide)
		} else {
			if entry.anchor != nil && bounds.Y+bounds.H > viewport.Y+viewport.H &&
				anchor.Y-bounds.H >= viewport.Y {
				bounds.Y = anchor.Y - bounds.H
			}
			bounds.X = ClampFloat32(bounds.X, viewport.X, viewport.X+viewport.W-bounds.W)
			bounds.Y = ClampFloat32(bounds.Y, viewport.Y, viewport.Y+viewport.H-bounds.H)
		}
		entry.resolvedBounds = bounds
		entry.content.Arrange(bounds)
	}
}
