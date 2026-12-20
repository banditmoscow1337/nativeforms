package core

import "testing"

type testPopoverContainer struct {
	State
}

func newTestPopoverContainer(w, h float32) *testPopoverContainer {
	c := &testPopoverContainer{}
	c.Init(c)
	c.SetPreferredSize(Vec2{X: w, Y: h})
	return c
}

func (c *testPopoverContainer) Arrange(r Rect) {
	c.SetBounds(r)
	for _, child := range c.ChildrenSlice() {
		child.Arrange(r.Inset(Symmetric(8, 8)))
	}
}

func TestOpenAnchoredPopoverFourSideFlipAndClamp(t *testing.T) {
	const vpW, vpH = 400, 300
	const popW, popH = float32(120), float32(80)
	const offset = float32(6)

	cases := []struct {
		name      string
		anchor    Rect
		preferred PopoverSide
		want      Rect
	}{
		{
			name:      "BottomFits",
			anchor:    Rect{X: 100, Y: 50, W: 60, H: 30},
			preferred: PopoverSideBottom,
			want:      Rect{X: 100, Y: 50 + 30 + offset, W: popW, H: popH},
		},
		{
			name:      "BottomFlipsToTopAndClampsRight",
			anchor:    Rect{X: 330, Y: 240, W: 50, H: 30},
			preferred: PopoverSideBottom,
			want:      Rect{X: vpW - popW, Y: 240 - offset - popH, W: popW, H: popH},
		},
		{
			name:      "TopFits",
			anchor:    Rect{X: 100, Y: 150, W: 60, H: 30},
			preferred: PopoverSideTop,
			want:      Rect{X: 100, Y: 150 - offset - popH, W: popW, H: popH},
		},
		{
			name:      "TopFlipsToBottom",
			anchor:    Rect{X: 100, Y: 20, W: 60, H: 30},
			preferred: PopoverSideTop,
			want:      Rect{X: 100, Y: 20 + 30 + offset, W: popW, H: popH},
		},
		{
			name:      "RightFits",
			anchor:    Rect{X: 80, Y: 100, W: 50, H: 30},
			preferred: PopoverSideRight,
			want:      Rect{X: 80 + 50 + offset, Y: 100, W: popW, H: popH},
		},
		{
			name:      "RightFlipsToLeft",
			anchor:    Rect{X: 320, Y: 100, W: 50, H: 30},
			preferred: PopoverSideRight,
			want:      Rect{X: 320 - offset - popW, Y: 100, W: popW, H: popH},
		},
		{
			name:      "LeftFits",
			anchor:    Rect{X: 200, Y: 100, W: 50, H: 30},
			preferred: PopoverSideLeft,
			want:      Rect{X: 200 - offset - popW, Y: 100, W: popW, H: popH},
		},
		{
			name:      "LeftFlipsToRightAndClampsBottom",
			anchor:    Rect{X: 20, Y: 260, W: 50, H: 30},
			preferred: PopoverSideLeft,
			want:      Rect{X: 20 + 50 + offset, Y: vpH - popH, W: popW, H: popH},
		},
		{
			name:      "AutoDefaultsToBottom",
			anchor:    Rect{X: 100, Y: 40, W: 60, H: 30},
			preferred: PopoverSideAuto,
			want:      Rect{X: 100, Y: 40 + 30 + offset, W: popW, H: popH},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mgr := New()
			defer mgr.Close()
			mgr.SetInteractive(true)
			mgr.SetRoot(newTestWidget(false))
			mgr.BeginFrame(vpW, vpH, 0)

			content := newTestPopoverContainer(popW, popH)
			anchor := tc.anchor
			id := mgr.OpenAnchoredPopover(content, PopoverOptions{
				Anchor:        func() Rect { return anchor },
				PreferredSide: tc.preferred,
				Offset:        offset,
			})
			if id == 0 || !mgr.IsPopupOpen(id) {
				t.Fatalf("expected popover to open, id=%d", id)
			}
			mgr.BeginFrame(vpW, vpH, 0)
			if got := content.Bounds(); got != tc.want {
				t.Fatalf("bounds = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestOpenAnchoredPopoverFocusAndOutsideDismiss(t *testing.T) {
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)

	root := newTestWidget(false)
	prevFocus := newTestWidget(true)
	root.Add(prevFocus)
	mgr.SetRoot(root)
	mgr.BeginFrame(500, 400, 0)
	prevFocus.SetBounds(Rect{X: 10, Y: 10, W: 80, H: 30})
	mgr.SetFocus(prevFocus)

	var textFocusEvents []bool
	mgr.SetTextInputFocusHandler(func(focused bool) {
		textFocusEvents = append(textFocusEvents, focused)
	})

	// 1) AutoFocus: true focuses TextInputClient inside popover immediately.
	pop1 := newTestPopoverContainer(200, 100)
	input1 := newFakeTextClient()
	pop1.Add(input1)
	closedCount := 0

	id1 := mgr.OpenAnchoredPopover(pop1, PopoverOptions{
		Anchor:                func() Rect { return Rect{X: 100, Y: 50, W: 60, H: 24} },
		PreferredSide:         PopoverSideBottom,
		Offset:                4,
		DismissOnOutsideClick: true,
		AutoFocus:             true,
		OnClose:               func() { closedCount++ },
	})
	mgr.BeginFrame(500, 400, 0)

	if !SameComponent(mgr.Focused(), input1) {
		t.Fatalf("expected AutoFocus on input1, got focused=%v", mgr.Focused())
	}
	if len(textFocusEvents) != 1 || !textFocusEvents[0] {
		t.Fatalf("expected text input focus notification [true], got %v", textFocusEvents)
	}

	// Clicking inside popover keeps it open and keeps focus on input1.
	insideX := pop1.Bounds().X + 20
	insideY := pop1.Bounds().Y + 20
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: insideX, Y: insideY})
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, X: insideX, Y: insideY})
	if !mgr.IsPopupOpen(id1) {
		t.Fatal("click inside popover should not dismiss it")
	}
	if !SameComponent(mgr.Focused(), input1) {
		t.Fatal("click inside popover should keep focus on TextInputClient")
	}

	// Clicking outside popover closes it, fires OnClose, and restores focus.
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 450, Y: 350})
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, X: 450, Y: 350})
	if mgr.IsPopupOpen(id1) {
		t.Fatal("click outside popover with DismissOnOutsideClick=true should close it")
	}
	if closedCount != 1 {
		t.Fatalf("expected OnClose called once, got %d", closedCount)
	}

	// 2) AutoFocus: false + DismissOnOutsideClick: false:
	//    Does not steal focus on open; clicking TextInputClient inside focuses it;
	//    clicking outside does NOT close it; Escape closes it.
	mgr.SetFocus(prevFocus)
	pop2 := newTestPopoverContainer(200, 100)
	input2 := newFakeTextClient()
	pop2.Add(input2)
	id2 := mgr.OpenAnchoredPopover(pop2, PopoverOptions{
		Anchor:                func() Rect { return Rect{X: 100, Y: 50, W: 60, H: 24} },
		PreferredSide:         PopoverSideBottom,
		Offset:                4,
		DismissOnOutsideClick: false,
		AutoFocus:             false,
	})
	mgr.BeginFrame(500, 400, 0)

	if !SameComponent(mgr.Focused(), prevFocus) {
		t.Fatal("AutoFocus=false should preserve previous focus on open")
	}

	// Click TextInputClient inside popover -> gains focus cleanly.
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: pop2.Bounds().X + 20, Y: pop2.Bounds().Y + 20})
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, X: pop2.Bounds().X + 20, Y: pop2.Bounds().Y + 20})
	if !SameComponent(mgr.Focused(), input2) {
		t.Fatal("clicking TextInputClient inside popover should focus it")
	}

	// Click outside -> stays open because DismissOnOutsideClick=false.
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 450, Y: 350})
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, X: 450, Y: 350})
	if !mgr.IsPopupOpen(id2) {
		t.Fatal("DismissOnOutsideClick=false should keep popover open on outside click")
	}

	// Escape closes it.
	if !mgr.HandleEvent(Event{Type: KeyDown, Key: KeyEscape}) || mgr.IsPopupOpen(id2) {
		t.Fatal("KeyEscape should close anchored popover")
	}
}

func TestOpenAnchoredPopoverTracksMovingAnchor(t *testing.T) {
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetRoot(newTestWidget(false))
	mgr.BeginFrame(500, 400, 0)

	anchor := Rect{X: 50, Y: 50, W: 40, H: 20}
	pop := newTestPopoverContainer(100, 60)
	mgr.OpenAnchoredPopover(pop, PopoverOptions{
		Anchor:        func() Rect { return anchor },
		PreferredSide: PopoverSideBottom,
		Offset:        8,
	})
	mgr.BeginFrame(500, 400, 0)
	if pop.Bounds() != (Rect{X: 50, Y: 78, W: 100, H: 60}) {
		t.Fatalf("initial bounds = %+v", pop.Bounds())
	}

	anchor = Rect{X: 200, Y: 120, W: 40, H: 20}
	mgr.BeginFrame(500, 400, 0)
	if pop.Bounds() != (Rect{X: 200, Y: 148, W: 100, H: 60}) {
		t.Fatalf("updated bounds = %+v", pop.Bounds())
	}
}
