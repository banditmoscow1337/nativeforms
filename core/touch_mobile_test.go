package core

import (
	"testing"
	"time"
)

type touchProbe struct {
	State
	events []Event
}

func newTouchProbe() *touchProbe {
	p := &touchProbe{}
	p.Init(p)
	p.SetFocusable(true)
	return p
}

func (p *touchProbe) Handle(event Event) bool {
	p.events = append(p.events, event)
	return event.Type == PointerDown || event.Type == PointerUp || event.Type == PointerCancel || event.Type == LongPress
}

type fakeTextClient struct {
	State
}

func newFakeTextClient() *fakeTextClient {
	c := &fakeTextClient{}
	c.Init(c)
	c.SetFocusable(true)
	return c
}

func (c *fakeTextClient) TextInputSnapshot(int) (TextInputState, bool) { return TextInputState{}, true }
func (c *fakeTextClient) ReplaceTextRange(int, int, string) bool       { return false }
func (c *fakeTextClient) SelectTextRange(int, int) bool                { return false }
func (c *fakeTextClient) CaretRect() Rect                              { return Rect{} }
func (c *fakeTextClient) TextInputComposing() bool                     { return false }
func (c *fakeTextClient) ResetCaretBlink()                             {}
func (c *fakeTextClient) BlinkCaret()                                  {}

func TestTouchNoHoverAndNoTooltip(t *testing.T) {
	mgr := New()
	mgr.SetInteractive(true)
	probe := newTouchProbe()
	probe.SetTooltip("Hover hint")
	mgr.SetRoot(probe)
	mgr.BeginFrame(200, 100, 0)

	// Touch must neither mark hovered nor open a hover tooltip.
	mgr.HandleEvent(Event{Type: PointerMove, PointerKind: PointerTouch, PointerID: 1, X: 50, Y: 50})
	if probe.UIState().Hovered() {
		t.Fatalf("PointerTouch should not set hovered")
	}
	if mgr.PopupCount() != 0 {
		t.Fatalf("PointerTouch should not open hover tooltip, got %d popups", mgr.PopupCount())
	}

	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 1, X: 50, Y: 50})
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 1, X: 50, Y: 50})
	if probe.UIState().Hovered() {
		t.Fatalf("PointerTouch should not remain hovered after PointerUp")
	}

	// Mouse still sets hovered and opens tooltip (100% desktop compatibility).
	mgr.HandleEvent(Event{Type: PointerMove, X: 50, Y: 50})
	if !probe.UIState().Hovered() {
		t.Fatalf("PointerMouse should set hovered")
	}
	if mgr.PopupCount() == 0 {
		t.Fatalf("PointerMouse should open hover tooltip")
	}
}

func TestPointerCancelClearsPressedAndDispatches(t *testing.T) {
	mgr := New()
	mgr.SetInteractive(true)
	probe := newTouchProbe()
	mgr.SetRoot(probe)
	mgr.BeginFrame(200, 100, 0)

	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 7, X: 40, Y: 40})
	if !probe.UIState().Pressed() || !SameComponent(mgr.Captured(), probe) {
		t.Fatalf("expected pressed and captured after PointerDown")
	}

	handled := mgr.HandleEvent(Event{Type: PointerCancel, PointerKind: PointerTouch, PointerID: 7, X: 40, Y: 40})
	if !handled {
		t.Fatalf("expected PointerCancel to be delivered to captured widget")
	}
	if probe.UIState().Pressed() {
		t.Fatalf("pressed should be cleared on PointerCancel")
	}
	if mgr.Captured() != nil {
		t.Fatalf("captured should be cleared on PointerCancel")
	}
	if len(probe.events) == 0 || probe.events[len(probe.events)-1].Type != PointerCancel {
		t.Fatalf("expected PointerCancel in widget events, got %+v", probe.events)
	}
}

func TestLongPressRecognitionAndSlop(t *testing.T) {
	now := time.Unix(1000, 0)
	mgr := New()
	mgr.SetClock(func() time.Time { return now })
	mgr.SetInteractive(true)
	probe := newTouchProbe()
	mgr.SetRoot(probe)
	mgr.BeginFrame(200, 100, 0)

	// 1) Long press fires after 450ms with small jitter inside 8dp touch slop.
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 2, X: 50, Y: 50})
	if _, scheduled := mgr.NextFrameDeadline(); !scheduled {
		t.Fatalf("expected long-press deadline to be scheduled")
	}
	mgr.HandleEvent(Event{Type: PointerMove, PointerKind: PointerTouch, PointerID: 2, X: 54, Y: 53})
	now = now.Add(450 * time.Millisecond)
	mgr.BeginFrame(200, 100, 0.45)

	gotLongPress := false
	for _, ev := range probe.events {
		if ev.Type == LongPress && ev.PointerID == 2 && ev.PointerKind == PointerTouch {
			gotLongPress = true
		}
	}
	if !gotLongPress {
		t.Fatalf("expected LongPress event after 450ms, got %+v", probe.events)
	}

	// 2) Moving beyond 8dp touch slop cancels long press.
	probe.events = nil
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 2, X: 54, Y: 53})
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 3, X: 50, Y: 50})
	mgr.HandleEvent(Event{Type: PointerMove, PointerKind: PointerTouch, PointerID: 3, X: 65, Y: 50})
	now = now.Add(500 * time.Millisecond)
	mgr.BeginFrame(200, 100, 0.5)

	for _, ev := range probe.events {
		if ev.Type == LongPress {
			t.Fatalf("LongPress should be cancelled when finger moves past touch slop")
		}
	}
}

func TestKeyBackClosesPopupThenUnhandled(t *testing.T) {
	mgr := New()
	mgr.SetInteractive(true)
	root := newTouchProbe()
	mgr.SetRoot(root)
	mgr.BeginFrame(200, 100, 0)

	unhandledBack := 0
	mgr.SetUnhandledEventHandler(func(ev Event) bool {
		if ev.Type == KeyDown && ev.Key == KeyBack {
			unhandledBack++
			return true
		}
		return false
	})

	popup := newTouchProbe()
	mgr.OpenPopup(popup, Rect{X: 10, Y: 10, W: 100, H: 60}, true)
	if mgr.PopupCount() != 1 {
		t.Fatalf("expected 1 open popup")
	}

	// First KeyBack closes popup, does not call unhandled.
	if !mgr.HandleEvent(Event{Type: KeyDown, Key: KeyBack}) {
		t.Fatalf("KeyBack should be handled by closing popup")
	}
	if mgr.PopupCount() != 0 {
		t.Fatalf("popup should be closed by KeyBack")
	}
	if unhandledBack != 0 {
		t.Fatalf("unhandled should not be called when popup consumed KeyBack")
	}

	// Second KeyBack falls through to unhandled.
	if !mgr.HandleEvent(Event{Type: KeyDown, Key: KeyBack}) || unhandledBack != 1 {
		t.Fatalf("expected KeyBack to reach unhandled handler when no popup is open")
	}
}

func TestSafeAreaIMEInsetsAndTextFocusHook(t *testing.T) {
	mgr := New()
	mgr.SetSafeAreaInsets(Insets{Top: 24, Bottom: 16, Left: -5})
	if got := mgr.SafeAreaInsets(); got != (Insets{Top: 24, Bottom: 16}) {
		t.Fatalf("SafeAreaInsets = %+v, want Top=24 Bottom=16", got)
	}
	mgr.SetIMEInsets(Insets{Bottom: 280})
	if got := mgr.IMEInsets(); got.Bottom != 280 {
		t.Fatalf("IMEInsets = %+v, want Bottom=280", got)
	}

	var transitions []bool
	mgr.SetTextInputFocusHandler(func(focused bool) {
		transitions = append(transitions, focused)
	})

	t1 := newFakeTextClient()
	t2 := newFakeTextClient()
	other := newTouchProbe()

	mgr.SetFocus(t1)
	mgr.SetFocus(t2)
	mgr.SetFocus(other)
	mgr.SetFocus(nil)

	if len(transitions) != 2 || !transitions[0] || transitions[1] {
		t.Fatalf("unexpected text-input focus transitions: %v, want [true false]", transitions)
	}
}

func TestTouchDoubleTapRecognitionAndReset(t *testing.T) {
	now := time.Unix(4000, 0)
	mgr := New()
	defer mgr.Close()
	mgr.SetClock(func() time.Time { return now })
	mgr.SetInteractive(true)
	probe := newTouchProbe()
	mgr.SetRoot(probe)
	mgr.BeginFrame(300, 300, 0)

	tap := func(x, y float32, clicks int) (downClicks, upClicks int) {
		probe.events = nil
		mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 1, X: x, Y: y, Clicks: clicks})
		mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 1, X: x, Y: y})
		for _, ev := range probe.events {
			if ev.Type == PointerDown {
				downClicks = ev.Clicks
			}
			if ev.Type == PointerUp {
				upClicks = ev.Clicks
			}
		}
		return downClicks, upClicks
	}

	// 1. Two taps within 300ms and 24dp -> Clicks 1 then 2 (both Down and Up).
	d1, u1 := tap(100, 100, 0)
	if d1 != 1 || u1 != 1 {
		t.Fatalf("first tap clicks = (%d,%d), want (1,1)", d1, u1)
	}
	now = now.Add(200 * time.Millisecond)
	d2, u2 := tap(112, 110, 1) // dist ≈ 15.6dp <= 24dp; Clicks=1 input also upgrades to 2
	if d2 != 2 || u2 != 2 {
		t.Fatalf("second tap clicks = (%d,%d), want (2,2)", d2, u2)
	}

	// 2. Tap after > 300ms resets to Clicks=1.
	now = now.Add(350 * time.Millisecond)
	d3, u3 := tap(112, 110, 0)
	if d3 != 1 || u3 != 1 {
		t.Fatalf("tap after window clicks = (%d,%d), want (1,1)", d3, u3)
	}

	// 3. Tap outside 24dp radius resets to Clicks=1.
	now = now.Add(120 * time.Millisecond)
	d4, _ := tap(150, 110, 0) // dx=38dp > 24dp
	if d4 != 1 {
		t.Fatalf("tap outside radius clicks = %d, want 1", d4)
	}

	// 4. PointerCancel resets double-tap tracking.
	now = now.Add(100 * time.Millisecond)
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 2, X: 150, Y: 110})
	mgr.HandleEvent(Event{Type: PointerCancel, PointerKind: PointerTouch, PointerID: 2, X: 150, Y: 110})
	now = now.Add(100 * time.Millisecond)
	d5, _ := tap(150, 110, 0)
	if d5 != 1 {
		t.Fatalf("tap after PointerCancel clicks = %d, want 1", d5)
	}

	// 5. Moving beyond touch slop (scroll/drag) resets double-tap tracking.
	now = now.Add(100 * time.Millisecond)
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 3, X: 150, Y: 110})
	mgr.HandleEvent(Event{Type: PointerMove, PointerKind: PointerTouch, PointerID: 3, X: 150, Y: 130}) // dy=20dp > 8dp
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, PointerKind: PointerTouch, PointerID: 3, X: 150, Y: 130})
	now = now.Add(100 * time.Millisecond)
	d6, _ := tap(150, 110, 0)
	if d6 != 1 {
		t.Fatalf("tap after drag/scroll slop clicks = %d, want 1", d6)
	}
}
