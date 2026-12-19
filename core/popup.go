package core

import (
	"fmt"
	"time"

	"github.com/banditmoscow1337/nativeforms/font"
)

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

// CompactViewportWidth is the logical width breakpoint (in dp) below which
// dialogs, combo boxes, and color pickers adapt into mobile bottom sheets.
const CompactViewportWidth float32 = 600

type popupEntry struct {
	id             PopupID
	content        Component
	bounds         Rect
	modal          bool
	previous       Component
	passive        bool
	keepFocus      bool
	owner          Component
	anchor         func() Rect
	anchorMode     Anchor
	dismissOnScrim bool
	onKeyDown      func(Event) bool
}

// IsCompactViewport reports whether the laid-out viewport is narrower than
// CompactViewportWidth (600 dp), indicating a phone/compact mobile layout.
func (manager *Manager) IsCompactViewport() bool {
	manager.mu.RLock()
	w := manager.layoutWidth
	manager.mu.RUnlock()
	return w > 0 && float32(w) < CompactViewportWidth
}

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
	manager.InvalidatePaint()
	return true
}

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
	if s.manager == nil {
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

func (manager *Manager) layoutPopups(viewport Rect) {
	for i := range manager.popups {
		entry := &manager.popups[i]
		if entry.anchorMode == AnchorBottom {
			maxW := MaxFloat32(0, viewport.W)
			maxH := MaxFloat32(0, viewport.H*0.85)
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
				Y: viewport.Y + viewport.H - h + dragY,
				W: maxW,
				H: h,
			}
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
		if entry.anchor != nil && bounds.Y+bounds.H > viewport.Y+viewport.H &&
			anchor.Y-bounds.H >= viewport.Y {
			bounds.Y = anchor.Y - bounds.H
		}
		bounds.X = ClampFloat32(bounds.X, viewport.X, viewport.X+viewport.W-bounds.W)
		bounds.Y = ClampFloat32(bounds.Y, viewport.Y, viewport.Y+viewport.H-bounds.H)
		entry.content.Arrange(bounds)
	}
}

func (manager *Manager) Notify(text string, duration ...time.Duration) {
	if text == "" {
		return
	}
	lifetime := 2500 * time.Millisecond
	if len(duration) > 0 {
		lifetime = duration[0]
	}
	if lifetime <= 0 {
		return
	}
	deadline := manager.Now().Add(lifetime)
	manager.notificationMu.Lock()
	if count := len(manager.notifications); count > 0 && manager.notifications[count-1].text == text {
		manager.notifications[count-1].deadline = deadline
		manager.notificationMu.Unlock()
		manager.InvalidatePaint()
		return
	}
	manager.notifications = append(manager.notifications, notification{text: text, deadline: deadline})
	if len(manager.notifications) > 4 {
		manager.notifications = manager.notifications[len(manager.notifications)-4:]
	}
	manager.notificationMu.Unlock()
	manager.InvalidatePaint()
}

func (manager *Manager) Notifyf(format string, args ...any) {
	manager.Notify(fmt.Sprintf(format, args...))
}

func (manager *Manager) ShowMessage(format string, args ...any) {
	if len(args) == 1 {
		var seconds float64
		switch value := args[0].(type) {
		case float64:
			seconds = value
		case float32:
			seconds = float64(value)
		case int:
			seconds = float64(value)
		case int32:
			seconds = float64(value)
		default:
			manager.Notifyf(format, args...)
			return
		}
		manager.Notify(format, time.Duration(seconds*float64(time.Second)))
		return
	}
	manager.Notifyf(format, args...)
}

func (manager *Manager) ClearNotifications() {
	manager.notificationMu.Lock()
	manager.notifications = manager.notifications[:0]
	manager.notificationMu.Unlock()
	manager.InvalidatePaint()
}

func (manager *Manager) paintNotifications(canvas *Canvas, viewport Rect, now time.Time) {
	manager.notificationMu.Lock()
	active := manager.notifications[:0]
	for _, item := range manager.notifications {
		if now.Before(item.deadline) {
			active = append(active, item)
		}
	}
	manager.notifications = active
	var items [4]notification
	count := copy(items[:], active)
	manager.notificationMu.Unlock()

	y := float32(32)
	radius := canvas.theme.CornerRadius
	for _, item := range items[:count] {
		textSize := canvas.MeasureText(item.text, font.Spec{Size: canvas.theme.FontSize})
		width := MinFloat32(viewport.W-32, MaxFloat32(220, textSize.X+36))
		rect := Rect{X: (viewport.W - width) * 0.5, Y: y, W: width, H: MaxFloat32(42, textSize.Y+14)}
		canvas.RoundedRect(rect, radius, canvas.theme.PanelAlt)
		canvas.RoundedBorder(rect, radius, 1, canvas.theme.Accent)
		canvas.Text(item.text, rect.Inset(Symmetric(12, 4)), canvas.theme.FontSize, TextCenter, canvas.theme.Text)
		y += rect.H + 8
	}
}
