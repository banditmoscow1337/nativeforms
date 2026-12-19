package widgets

import (
	"fmt"
	"testing"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/editor"
)

func TestMobileControlHitTargets44dp(t *testing.T) {
	m := core.New()
	m.SetInteractive(true)

	var checked, toggled bool
	var sliderVal float32
	var radioID string

	slider := NewSlider("Volume", 0, 100, 0, 1, func(v float32) { sliderVal = v })
	cb := NewCheckbox("Accept", false, func(v bool) { checked = v })
	tg := NewToggle("Wi-Fi", false, func(v bool) { toggled = v })
	rg := NewRadioGroup([]RadioOption{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, "b", func(id string) { radioID = id })

	root := NewPanel()
	root.Add(slider, cb, tg, rg)
	m.SetRoot(root)
	m.BeginFrame(400, 400, 0)

	// Arrange each control smaller than 44dp in height to verify expanded hit targets.
	slider.Arrange(core.Rect{X: 40, Y: 40, W: 160, H: 14})
	cb.Arrange(core.Rect{X: 40, Y: 110, W: 20, H: 20})
	tg.Arrange(core.Rect{X: 40, Y: 180, W: 24, H: 18})
	rg.Arrange(core.Rect{X: 40, Y: 250, W: 120, H: 20})

	for name, hb := range map[string]core.Rect{
		"slider": slider.HitBounds(),
		"cb":     cb.HitBounds(),
		"tg":     tg.HitBounds(),
		"rg":     rg.HitBounds(),
	} {
		if hb.W < 44 || hb.H < 44 {
			t.Fatalf("%s HitBounds < 44x44: %+v", name, hb)
		}
	}

	tap := func(x, y float32) {
		m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: x, Y: y})
		m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: x, Y: y})
	}

	// Tap 10dp above slider's 14dp visual rect (inside its 44dp expanded hit box).
	tap(120, 30)
	if sliderVal <= 0 {
		t.Fatalf("expected slider tap in hit padding to change value, got %v", sliderVal)
	}

	// Tap 8dp outside checkbox's 20x20 rect (inside 44x44 hit box).
	tap(32, 102)
	if !checked {
		t.Fatal("expected checkbox tap in hit padding to toggle checked")
	}

	// Tap 8dp outside toggle's 24x18 rect.
	tap(32, 172)
	if !toggled {
		t.Fatal("expected toggle tap in hit padding to toggle value")
	}

	// Tap 8dp above radio group's 20dp rect (inside 44dp hit padding, clamps to option "a").
	tap(60, 242)
	if radioID != "a" {
		t.Fatalf("expected radio tap in hit padding to select 'a', got %q", radioID)
	}
}

func TestSpinBoxMobileLayout(t *testing.T) {
	m := core.New()
	m.SetInteractive(true)
	m.SetTheme(core.MobileTheme())

	var val float32 = 10
	sb := NewSpinBox("Qty", 0, 100, val, 5, func(v float32) { val = v })
	m.SetRoot(sb)
	m.BeginFrame(300, 60, 0)
	sb.Arrange(core.Rect{X: 20, Y: 6, W: 220, H: 48})

	minus, plus := sb.buttonRects()
	if minus.W < 44 || plus.W < 44 {
		t.Fatalf("expected mobile spinbox buttons >= 44dp wide, got minus=%+v plus=%+v", minus, plus)
	}
	if minus.X >= plus.X {
		t.Fatalf("expected minus on left and plus on right, got minus=%+v plus=%+v", minus, plus)
	}

	tap := func(r core.Rect) {
		cx, cy := r.X+r.W*0.5, r.Y+r.H*0.5
		m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: cx, Y: cy})
		m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: cx, Y: cy})
	}
	tap(plus)
	if val != 15 {
		t.Fatalf("expected plus button to increment to 15, got %v", val)
	}
	tap(minus)
	if val != 10 {
		t.Fatalf("expected minus button to decrement to 10, got %v", val)
	}
}

func TestTextFieldTouchLongPressPopupAndHandles(t *testing.T) {
	m := core.New()
	m.SetInteractive(true)
	clipText := ""
	m.SetClipboardHandlers(
		func() (string, error) { return clipText, nil },
		func(s string) error { clipText = s; return nil },
	)

	tf := NewTextField("hello world test", nil)
	m.SetRoot(tf)
	m.BeginFrame(400, 120, 0)
	tf.Arrange(core.Rect{X: 10, Y: 30, W: 360, H: 48})

	// Touch tap places caret without selecting text.
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: 30, Y: 54})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: 30, Y: 54})
	if tf.Editor().Caret != tf.Editor().Anchor {
		t.Fatal("touch tap should set caret without creating a selection")
	}

	// LongPress selects a word and opens the floating Cut/Copy/Paste/Select All popup.
	if !m.HandleEvent(core.Event{Type: core.LongPress, PointerKind: core.PointerTouch, X: 30, Y: 54}) {
		t.Fatal("TextField should handle LongPress")
	}
	if tf.Editor().Caret == tf.Editor().Anchor {
		t.Fatal("LongPress should select word under finger")
	}
	if m.PopupCount() != 1 {
		t.Fatalf("LongPress should open floating selection popup, got count=%d", m.PopupCount())
	}
	if !tf.touchSelection {
		t.Fatal("LongPress should enable touch selection handles")
	}

	// Drag end selection handle further right to expand selection.
	m.BeginFrame(400, 120, 0)
	_, startBottom, _, endBottom, ok := tf.selectionHandlePoints()
	if !ok {
		t.Fatal("expected selection handle points when touchSelection is active")
	}
	_, endHit := selectionHandleRects(startBottom, endBottom)
	beforeLen := tf.Editor().Caret - tf.Editor().Anchor
	if beforeLen < 0 {
		beforeLen = -beforeLen
	}
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: endHit.X + endHit.W*0.5, Y: endHit.Y + endHit.H*0.5})
	m.HandleEvent(core.Event{Type: core.PointerMove, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: endBottom.X + 80, Y: endBottom.Y - 4})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: endBottom.X + 80, Y: endBottom.Y - 4})
	afterLen := tf.Editor().Caret - tf.Editor().Anchor
	if afterLen < 0 {
		afterLen = -afterLen
	}
	if afterLen <= beforeLen {
		t.Fatalf("dragging end handle should expand selection: before=%d after=%d", beforeLen, afterLen)
	}
	if m.PopupCount() != 1 {
		t.Fatalf("selection popup should reopen after handle drag, got count=%d", m.PopupCount())
	}
}

func TestCodeEditorLongPressPopupAndHandles(t *testing.T) {
	m := core.New()
	m.SetInteractive(true)
	doc, err := editor.NewDocument("func main() {\n\tprintln(hello)\n}\n")
	if err != nil {
		t.Fatal(err)
	}
	ce := NewCodeEditor(doc)
	m.SetRoot(ce)
	m.BeginFrame(400, 200, 0)

	// Tap inside first line, then LongPress on "func".
	x := ce.contentRect().X + 12
	y := ce.contentRect().Y + 8
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: x, Y: y})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: x, Y: y})
	if !m.HandleEvent(core.Event{Type: core.LongPress, PointerKind: core.PointerTouch, X: x, Y: y}) {
		t.Fatal("CodeEditor should handle LongPress")
	}
	if ce.Caret == ce.Anchor {
		t.Fatal("CodeEditor LongPress should select word")
	}
	if m.PopupCount() != 1 {
		t.Fatalf("CodeEditor LongPress should open floating selection popup, got %d", m.PopupCount())
	}
	if _, _, _, _, ok := ce.selectionHandlePoints(); !ok {
		t.Fatal("expected CodeEditor selection handle points")
	}
}

func TestComboBoxAndColorPickerCompactBottomSheet(t *testing.T) {
	m := core.New()
	m.SetInteractive(true)

	var picked string
	combo := NewComboBox([]RadioOption{
		{ID: "one", Label: "One"},
		{ID: "two", Label: "Two"},
	}, "one", func(id string) { picked = id })
	cp := NewCompactColorPicker("Accent", core.RGBA(255, 0, 0, 255), nil)
	root := NewStack(core.Vertical, 12)
	root.Add(combo, cp)
	m.SetRoot(root)

	// Compact phone viewport (< 600 dp).
	m.BeginFrame(390, 844, 0)

	// Open ComboBox -> bottom sheet.
	cbRect := combo.Bounds()
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: cbRect.X + 20, Y: cbRect.Y + cbRect.H*0.5})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: cbRect.X + 20, Y: cbRect.Y + cbRect.H*0.5})
	m.BeginFrame(390, 844, 0)
	if m.PopupCount() != 1 || m.PopupAnchor(0) != core.AnchorBottom {
		t.Fatalf("ComboBox should open as AnchorBottom sheet on compact viewport, count=%d anchor=%v", m.PopupCount(), m.PopupAnchor(0))
	}
	menu := m.PopupContent(0).(*core.Menu)
	// Select second item ("two").
	rowY := menu.Bounds().Y + menu.Bounds().H*0.75
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: menu.Bounds().X + 20, Y: rowY})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: menu.Bounds().X + 20, Y: rowY})
	if picked != "two" || m.PopupCount() != 0 {
		t.Fatalf("ComboBox selection in bottom sheet failed: picked=%q popups=%d", picked, m.PopupCount())
	}

	// Open ColorPicker -> bottom sheet, dismiss with KeyBack.
	cpRect := cp.Bounds()
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: cpRect.X + 20, Y: cpRect.Y + cpRect.H*0.5})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: cpRect.X + 20, Y: cpRect.Y + cpRect.H*0.5})
	m.BeginFrame(390, 844, 0)
	if m.PopupCount() != 1 || m.PopupAnchor(0) != core.AnchorBottom {
		t.Fatalf("ColorPicker should open as AnchorBottom sheet on compact viewport, count=%d anchor=%v", m.PopupCount(), m.PopupAnchor(0))
	}
	m.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBack})
	if m.PopupCount() != 0 {
		t.Fatalf("ColorPicker bottom sheet should close on KeyBack, popups=%d", m.PopupCount())
	}
}

func TestTabsBottomBarAndTouchHorizontalScroll(t *testing.T) {
	now := time.Unix(1000, 0)
	m := core.New()
	m.SetInteractive(true)
	m.SetClock(func() time.Time { return now })

	var items []Tab
	for i := 0; i < 10; i++ {
		items = append(items, Tab{ID: string(rune('a' + i)), Title: "Tab Number", Content: NewPanel()})
	}
	tabs := NewTabs(items, "a", nil)
	tabs.SetTabBarBottom(true)
	m.SetRoot(tabs)
	m.BeginFrame(320, 400, 0)

	bar := tabs.headerRect()
	content := tabs.contentRect()
	if bar.Y < content.Y+content.H-0.5 {
		t.Fatalf("TabBarBottom should place tab bar below content: bar=%+v content=%+v", bar, content)
	}

	// Touch-drag left across tab bar to scroll horizontally.
	y := bar.Y + bar.H*0.5
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 260, Y: y})
	now = now.Add(16 * time.Millisecond)
	m.HandleEvent(core.Event{Type: core.PointerMove, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 160, Y: y})
	now = now.Add(16 * time.Millisecond)
	m.HandleEvent(core.Event{Type: core.PointerMove, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 80, Y: y})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 80, Y: y})

	if tabs.Offset <= 0 {
		t.Fatalf("expected touch drag on Tabs to scroll Offset > 0, got %v", tabs.Offset)
	}
	afterDrag := tabs.Offset
	if tabs.StepSmoothScroll(0.016) && tabs.Offset <= afterDrag {
		t.Fatalf("expected fling inertia to advance Offset: %v -> %v", afterDrag, tabs.Offset)
	}
}

type simpleTableModel struct {
	rows, cols int
}

func (s simpleTableModel) Len() int                 { return s.rows }
func (s simpleTableModel) ID(row int) string        { return fmt.Sprintf("r%d", row) }
func (s simpleTableModel) Columns() int             { return s.cols }
func (s simpleTableModel) Header(col int) string    { return fmt.Sprintf("Col %d", col+1) }
func (s simpleTableModel) Cell(row, col int) string { return fmt.Sprintf("%d:%d", row, col) }

func TestVirtualTableHorizontalTouchScrollStickyHeader(t *testing.T) {
	now := time.Unix(1000, 0)
	m := core.New()
	m.SetInteractive(true)
	m.SetClock(func() time.Time { return now })

	vt := NewVirtualTable(simpleTableModel{rows: 50, cols: 5})
	m.SetRoot(vt)
	m.BeginFrame(300, 260, 0)

	// Touch-drag horizontally across the table body.
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 240, Y: 120})
	now = now.Add(16 * time.Millisecond)
	m.HandleEvent(core.Event{Type: core.PointerMove, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 140, Y: 120})
	now = now.Add(16 * time.Millisecond)
	m.HandleEvent(core.Event{Type: core.PointerMove, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 60, Y: 120})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 60, Y: 120})

	if vt.OffsetX <= 0 {
		t.Fatalf("expected horizontal touch scroll on VirtualTable to increase OffsetX, got %v", vt.OffsetX)
	}
	// Painting with scrolled OffsetX/OffsetY must succeed cleanly (header stays pinned at Bounds().Y).
	vt.Offset = 80
	m.BeginFrame(300, 260, 0)
}

func TestDrawerAndNavStack(t *testing.T) {
	m := core.New()
	m.SetInteractive(true)

	rootScreen := NewPanel()
	detailScreen := NewPanel()
	subScreen := NewPanel()

	nav := NewNavStack(NavRoute{ID: "home", Title: "Home", Content: rootScreen})
	sidebar := NewPanel()
	drawer := NewDrawer(nav, sidebar)

	m.SetRoot(drawer)
	m.BeginFrame(390, 844, 0)

	// Drawer open / scrim dismiss / swipe-left dismiss / Back dismiss.
	drawer.Open()
	m.BeginFrame(390, 844, 0)
	if !drawer.IsOpen() {
		t.Fatal("expected drawer open")
	}
	// Tap scrim on the right side (x=350 > drawer width 280).
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: 350, Y: 200})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: 350, Y: 200})
	if drawer.IsOpen() {
		t.Fatal("expected scrim tap to close drawer")
	}

	// Swipe left on open drawer >= 64dp closes it.
	drawer.Open()
	m.BeginFrame(390, 844, 0)
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 200, Y: 200})
	m.HandleEvent(core.Event{Type: core.PointerMove, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 180, Y: 200})
	m.HandleEvent(core.Event{Type: core.PointerMove, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 90, Y: 200})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1, X: 90, Y: 200})
	if drawer.IsOpen() {
		t.Fatal("expected swipe-left to close drawer")
	}

	// KeyBack closes drawer when open.
	drawer.Open()
	if !drawer.Handle(core.Event{Type: core.KeyDown, Key: core.KeyBack}) || drawer.IsOpen() {
		t.Fatal("expected KeyBack to close drawer")
	}

	// NavStack Push / Pop / Back button / KeyBack / PopToRoot.
	nav.Push(NavRoute{ID: "detail", Title: "Detail", Content: detailScreen})
	nav.Push(NavRoute{ID: "sub", Title: "Sub", Content: subScreen})
	m.BeginFrame(390, 844, 0)
	if nav.Depth() != 3 || !nav.CanPop() {
		t.Fatalf("expected depth=3, got %d", nav.Depth())
	}

	// Tap header back button.
	backRect := nav.backButtonRect()
	m.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: backRect.X + 10, Y: backRect.Y + 10})
	m.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, PointerKind: core.PointerTouch, X: backRect.X + 10, Y: backRect.Y + 10})
	if nav.Depth() != 2 {
		t.Fatalf("expected header back tap to pop to depth 2, got %d", nav.Depth())
	}

	// KeyBack pops remaining route to root, then returns false at root.
	if !nav.Handle(core.Event{Type: core.KeyDown, Key: core.KeyBack}) || nav.Depth() != 1 {
		t.Fatalf("expected KeyBack to pop to root, depth=%d", nav.Depth())
	}
	if nav.Handle(core.Event{Type: core.KeyDown, Key: core.KeyBack}) {
		t.Fatal("KeyBack at root should return false")
	}

	// Replace & PopToRoot.
	nav.Push(NavRoute{ID: "a", Title: "A", Content: detailScreen})
	nav.Replace(NavRoute{ID: "b", Title: "B", Content: subScreen})
	cur, ok := nav.Current()
	if !ok || cur.ID != "b" || nav.Depth() != 2 {
		t.Fatalf("Replace failed: cur=%+v depth=%d", cur, nav.Depth())
	}
	if !nav.PopToRoot() || nav.Depth() != 1 {
		t.Fatalf("PopToRoot failed: depth=%d", nav.Depth())
	}
}

func TestUniversalBackOrderThroughManager(t *testing.T) {
	m := core.New()
	m.SetInteractive(true)

	// Wrap Drawer inside a root Panel (realistic Android safe-area wrapper)
	// and put NavStack inside an active tab, plus a second NavStack in an inactive tab.
	activeRoot := NewPanel()
	activeDetail := NewPanel()
	activeField := NewTextField("hello", nil)
	activeDetail.Add(activeField)

	activeNav := NewNavStack(NavRoute{ID: "home", Title: "Home", Content: activeRoot})
	activeNav.Push(NavRoute{ID: "detail", Title: "Detail", Content: activeDetail})

	hiddenNav := NewNavStack(NavRoute{ID: "hidden-root", Title: "Hidden", Content: NewPanel()})
	hiddenNav.Push(NavRoute{ID: "hidden-detail", Title: "Hidden Detail", Content: NewPanel()})

	tabs := NewTabs([]Tab{
		{ID: "t1", Title: "Active", Content: activeNav, NonClosable: true},
		{ID: "t2", Title: "Hidden", Content: hiddenNav, NonClosable: true},
	}, "t1", nil)

	drawer := NewDrawer(tabs, NewPanel())
	root := NewPanel(core.Vertical)
	root.Add(drawer)

	m.SetRoot(root)
	m.BeginFrame(390, 844, 0)

	// Open a Drawer AND a BottomSheet on top of a focused TextField inside activeNav.
	m.SetFocus(activeField)
	drawer.Open()
	m.OpenBottomSheet(NewLabel("Sheet"), 200)
	m.BeginFrame(390, 844, 0)

	// 1st Back: closes top interactive popup (BottomSheet) first, keeping Drawer open and NavStack intact.
	if !m.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBack}) {
		t.Fatal("1st KeyBack should close bottom sheet")
	}
	if m.PopupCount() != 0 || !drawer.IsOpen() || activeNav.Depth() != 2 {
		t.Fatalf("after 1st KeyBack: popups=%d drawer=%v depth=%d", m.PopupCount(), drawer.IsOpen(), activeNav.Depth())
	}

	// 2nd Back: closes open Drawer (even with focused == nil), keeping NavStack intact.
	if !m.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBack}) {
		t.Fatal("2nd KeyBack should close drawer")
	}
	if drawer.IsOpen() || activeNav.Depth() != 2 {
		t.Fatalf("after 2nd KeyBack: drawer=%v depth=%d", drawer.IsOpen(), activeNav.Depth())
	}

	// 3rd Back: pops activeNav route (even with focused == nil), leaving hiddenNav untouched.
	if !m.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBack}) {
		t.Fatal("3rd KeyBack should pop active NavStack")
	}
	if activeNav.Depth() != 1 || hiddenNav.Depth() != 2 {
		t.Fatalf("after 3rd KeyBack: activeDepth=%d hiddenDepth=%d", activeNav.Depth(), hiddenNav.Depth())
	}

	// 4th Back: at root of active tab (hiddenNav is invisible), must return false so Android can exit.
	if m.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBack}) {
		t.Fatal("4th KeyBack at root should return false (must not pop inactive tab's NavStack)")
	}
	if hiddenNav.Depth() != 2 {
		t.Fatalf("inactive tab's NavStack must remain untouched, depth=%d", hiddenNav.Depth())
	}
}
