package core

import "testing"

func TestMobileThemePresets(t *testing.T) {
	dark := MobileTheme()
	light := MobileLightTheme()
	def := DefaultTheme()

	if dark.ControlHeight != 48 || light.ControlHeight != 48 {
		t.Fatalf("expected MobileTheme ControlHeight=48, got dark=%v light=%v", dark.ControlHeight, light.ControlHeight)
	}
	if dark.CornerRadius <= def.CornerRadius || light.CornerRadius <= def.CornerRadius {
		t.Fatalf("expected mobile CornerRadius > desktop (%v), got dark=%v light=%v", def.CornerRadius, dark.CornerRadius, light.CornerRadius)
	}
	if dark.Padding <= def.Padding || light.Padding <= def.Padding {
		t.Fatalf("expected mobile Padding > desktop (%v), got dark=%v light=%v", def.Padding, dark.Padding, light.Padding)
	}
	if !dark.IsMobile() || !light.IsMobile() {
		t.Fatalf("expected IsMobile()=true for mobile presets")
	}
	if def.IsMobile() {
		t.Fatalf("expected DefaultTheme().IsMobile()=false")
	}
	if dark.IsLight() || !light.IsLight() {
		t.Fatalf("expected dark.IsLight()=false and light.IsLight()=true")
	}
}

type hitTestStub struct {
	State
	clicked int
}

func newHitTestStub() *hitTestStub {
	h := &hitTestStub{}
	h.Init(h)
	return h
}

func (h *hitTestStub) Handle(e Event) bool {
	if e.Type == PointerDown && e.Button == MouseLeft && h.HitContains(e.X, e.Y) {
		h.clicked++
		return true
	}
	return h.State.Handle(e)
}

func TestHitTargetExpansionAndExactPrecedence(t *testing.T) {
	m := New()
	m.SetInteractive(true)

	root := &hitTestStub{}
	root.Init(root)
	a := newHitTestStub()
	a.SetMinHitSize(Vec2{X: 44, Y: 44})
	b := newHitTestStub()
	b.SetMinHitSize(Vec2{X: 44, Y: 44})
	root.Add(a, b)
	m.SetRoot(root)
	m.BeginFrame(200, 200, 0)

	// Arrange both as 16x16 controls separated by 4 dp.
	// a is at [20..36, 20..36] -> HitBounds is [6..50, 6..50]
	// b is at [40..56, 20..36] -> HitBounds is [26..70, 6..50]
	a.Arrange(Rect{X: 20, Y: 20, W: 16, H: 16})
	b.Arrange(Rect{X: 40, Y: 20, W: 16, H: 16})

	hb := a.HitBounds()
	if hb.W < 44 || hb.H < 44 {
		t.Fatalf("expected HitBounds >= 44x44, got %+v", hb)
	}

	// Tap in a's expanded padding zone (outside a's 16x16 rect, outside b's rect).
	if !m.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 10, Y: 10}) {
		t.Fatal("expected tap in expanded hit target to be handled")
	}
	m.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, X: 10, Y: 10})
	if a.clicked != 1 || b.clicked != 0 {
		t.Fatalf("expected a=1 b=0, got a=%d b=%d", a.clicked, b.clicked)
	}

	// Tap inside b's exact rect (which also overlaps a's expanded HitBounds).
	// Exact Bounds().Contains must win over a neighbor's hit padding.
	if !m.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 44, Y: 28}) {
		t.Fatal("expected exact tap on b to be handled")
	}
	m.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, X: 44, Y: 28})
	if a.clicked != 1 || b.clicked != 1 {
		t.Fatalf("exact hit on b should beat a's hit padding: got a=%d b=%d", a.clicked, b.clicked)
	}
}

func TestOpenDialogCompactBottomSheetAndDismissal(t *testing.T) {
	m := New()
	m.SetInteractive(true)
	root := newHitTestStub()
	m.SetRoot(root)

	// Desktop viewport (>= 600 dp): centered modal popup, NOT AnchorBottom.
	m.BeginFrame(800, 600, 0)
	if m.IsCompactViewport() {
		t.Fatal("800dp viewport should not be compact")
	}
	desktopContent := newHitTestStub()
	id := m.OpenDialog(desktopContent, 300, 200)
	if m.PopupAnchor(0) == AnchorBottom {
		t.Fatal("desktop dialog should not use AnchorBottom")
	}
	m.ClosePopup(id)

	// Compact viewport (< 600 dp): opens as bottom sheet with scrim.
	m.BeginFrame(390, 844, 0)
	if !m.IsCompactViewport() {
		t.Fatal("390dp viewport should be compact")
	}

	openSheet := func() *hitTestStub {
		content := newHitTestStub()
		content.SetMinimumSize(Vec2{X: 200, Y: 240})
		m.OpenDialog(content, 0, 300)
		m.BeginFrame(390, 844, 0)
		if m.PopupCount() != 1 || m.PopupAnchor(0) != AnchorBottom {
			t.Fatalf("expected bottom sheet popup, count=%d anchor=%v", m.PopupCount(), m.PopupAnchor(0))
		}
		if m.PopupContent(0) != content {
			t.Fatal("PopupContent should unwrap bottomSheetContainer")
		}
		return content
	}

	// 1. Dismiss on KeyBack.
	openSheet()
	if !m.HandleEvent(Event{Type: KeyDown, Key: KeyBack}) {
		t.Fatal("KeyBack should dismiss bottom sheet")
	}
	if m.PopupCount() != 0 {
		t.Fatalf("expected popup closed on KeyBack, got %d", m.PopupCount())
	}

	// 2. Dismiss on scrim tap (top of screen above sheet).
	openSheet()
	if !m.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, PointerKind: PointerTouch, X: 100, Y: 40}) {
		t.Fatal("scrim tap should be handled")
	}
	if m.PopupCount() != 0 {
		t.Fatalf("expected popup closed on scrim tap, got %d", m.PopupCount())
	}

	// 3. Swipe down on drag handle >= 64 dp dismisses sheet.
	content := openSheet()
	handleY := content.Bounds().Y - 12
	m.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 1, X: 195, Y: handleY})
	m.HandleEvent(Event{Type: PointerMove, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 1, X: 195, Y: handleY + 90})
	m.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 1, X: 195, Y: handleY + 90})
	if m.PopupCount() != 0 {
		t.Fatalf("expected swipe-down >= 64dp to dismiss bottom sheet, got %d", m.PopupCount())
	}
}

func TestBottomSheetRespectsIMEInsets(t *testing.T) {
	const vpW, vpH = 390, 844
	const topSafe, bottomSafe = float32(44), float32(34)
	const imeBottom = float32(300)

	m := New()
	defer m.Close()
	m.SetInteractive(true)
	m.SetSafeAreaInsets(Insets{Top: topSafe, Bottom: bottomSafe})
	m.SetRoot(newHitTestStub())
	m.BeginFrame(vpW, vpH, 0)

	content := newHitTestStub()
	content.SetPreferredSize(Vec2{X: vpW, Y: 220})
	m.OpenBottomSheet(content, 0)
	m.BeginFrame(vpW, vpH, 0)

	// Without IME: content sits above the bottom safe-area inset.
	if got := content.Bounds().Y + content.Bounds().H; got != vpH-bottomSafe {
		t.Fatalf("without IME content bottom = %v, want %v", got, vpH-bottomSafe)
	}

	// With IME active: sheet shifts above keyboard and safeBottom() becomes 0 (no double gap).
	m.SetIMEInsets(Insets{Bottom: imeBottom})
	m.BeginFrame(vpW, vpH, 0)
	wantBottom := vpH - imeBottom
	if got := content.Bounds().Y + content.Bounds().H; got != wantBottom {
		t.Fatalf("with IME content bottom = %v, want %v", got, wantBottom)
	}
	if content.Bounds().H != 220 {
		t.Fatalf("with IME content height = %v, want 220", content.Bounds().H)
	}

	// Tall content with IME active is clamped between top safe area and keyboard top.
	content.SetPreferredSize(Vec2{X: vpW, Y: 600})
	m.InvalidateLayout()
	m.BeginFrame(vpW, vpH, 0)
	wantSheetH := (vpH - imeBottom) - topSafe
	wantContentH := wantSheetH - bottomSheetHandleHeight
	if got := content.Bounds().H; got != wantContentH {
		t.Fatalf("clamped content height = %v, want %v", got, wantContentH)
	}
	if got := content.Bounds().Y + content.Bounds().H; got != wantBottom {
		t.Fatalf("clamped content bottom = %v, want %v", got, wantBottom)
	}

	// Closing IME restores bottom safe-area inset.
	content.SetPreferredSize(Vec2{X: vpW, Y: 220})
	m.SetIMEInsets(Insets{})
	m.BeginFrame(vpW, vpH, 0)
	if got := content.Bounds().Y + content.Bounds().H; got != vpH-bottomSafe {
		t.Fatalf("after IME close content bottom = %v, want %v", got, vpH-bottomSafe)
	}
}
