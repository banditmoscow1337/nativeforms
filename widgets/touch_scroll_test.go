package widgets

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/editor"
)

func touchEvent(kind core.EventType, x, y float32, id int32) core.Event {
	return core.Event{
		Type:        kind,
		X:           x,
		Y:           y,
		Button:      core.MouseLeft,
		PointerKind: core.PointerTouch,
		PointerID:   id,
	}
}

func makeClock(start time.Time) (func() time.Time, func(time.Duration)) {
	now := start
	return func() time.Time { return now }, func(d time.Duration) { now = now.Add(d) }
}

func TestTouchScrollControllerStateMachineAndVelocityWindow(t *testing.T) {
	nowFn, advance := makeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetClock(nowFn)

	var ctrl touchScrollController
	var offsetY float32
	apply := func(_, dy float32) (bool, bool) {
		before := offsetY
		offsetY = core.ClampFloat32(offsetY+dy, 0, 2000)
		return false, offsetY != before
	}

	if ctrl.TouchMode() || ctrl.IsDragging() || ctrl.IsFlinging() {
		t.Fatalf("expected clean idle initial state")
	}

	// PointerDown -> pending
	consumed, suppress := ctrl.HandleTouch(nil, mgr, touchEvent(core.PointerDown, 50, 200, 1), false, true, apply)
	if consumed || suppress {
		t.Fatalf("PointerDown in idle should stay pending without consuming: consumed=%v suppress=%v", consumed, suppress)
	}
	if !ctrl.TouchMode() || ctrl.state != touchScrollPending {
		t.Fatalf("expected touchMode=true and state=pending, got touchMode=%v state=%v", ctrl.TouchMode(), ctrl.state)
	}

	// Movement < 8 dp stays pending
	advance(16 * time.Millisecond)
	consumed, _ = ctrl.HandleTouch(nil, mgr, touchEvent(core.PointerMove, 50, 194, 1), false, true, apply)
	if consumed || ctrl.state != touchScrollPending || offsetY != 0 {
		t.Fatalf("movement < 8dp must stay pending: consumed=%v state=%v offsetY=%v", consumed, ctrl.state, offsetY)
	}

	// Stale pause (>80 ms) before fast swipe: velocity window must ignore pre-pause sample
	advance(120 * time.Millisecond)
	consumed, suppress = ctrl.HandleTouch(nil, mgr, touchEvent(core.PointerMove, 50, 180, 1), false, true, apply)
	if !consumed || !suppress || !ctrl.IsDragging() {
		t.Fatalf("crossing 8dp slop must enter dragging: consumed=%v suppress=%v state=%v", consumed, suppress, ctrl.state)
	}
	if offsetY <= 0 {
		t.Fatalf("expected positive vertical scroll, got %v", offsetY)
	}

	// Push 5 fast samples inside 80 ms window
	y := float32(180)
	for i := 0; i < 5; i++ {
		advance(12 * time.Millisecond)
		y -= 24
		ctrl.HandleTouch(nil, mgr, touchEvent(core.PointerMove, 50, y, 1), false, true, apply)
	}

	// PointerUp -> flinging
	advance(10 * time.Millisecond)
	consumed, suppress = ctrl.HandleTouch(nil, mgr, touchEvent(core.PointerUp, 50, y, 1), false, true, apply)
	if !consumed || !suppress || !ctrl.IsFlinging() {
		t.Fatalf("fast swipe release must enter flinging: consumed=%v suppress=%v state=%v", consumed, suppress, ctrl.state)
	}
	if ctrl.velY <= 500 {
		t.Fatalf("expected strong positive fling velocity, got %v", ctrl.velY)
	}

	// Step until fling stops
	offsetAtRelease := offsetY
	for i := 0; i < 200 && ctrl.IsFlinging(); i++ {
		ctrl.Step(1.0/60.0, false, true, apply)
	}
	if ctrl.IsFlinging() {
		t.Fatalf("fling did not decay to idle within 200 frames, velY=%v", ctrl.velY)
	}
	if offsetY <= offsetAtRelease+30 {
		t.Fatalf("expected fling momentum to advance scroll offset: release=%v final=%v", offsetAtRelease, offsetY)
	}

	// Scrollbar remains visible during ~600 ms hold, then fades to 0
	if ctrl.ScrollbarAlpha() < 0.99 {
		t.Fatalf("expected full scrollbar alpha immediately after stop, got %v", ctrl.ScrollbarAlpha())
	}
	for i := 0; i < 30; i++ { // 500 ms < 600 ms
		anim, _ := ctrl.Step(1.0/60.0, false, true, apply)
		if !anim {
			t.Fatalf("expected scrollbar hold timer to keep animating at frame %d", i)
		}
	}
	if ctrl.ScrollbarAlpha() < 0.99 {
		t.Fatalf("scrollbar started fading before 600 ms hold delay: alpha=%v", ctrl.ScrollbarAlpha())
	}
	anim := true
	for i := 0; i < 40 && anim; i++ {
		anim, _ = ctrl.Step(1.0/60.0, false, true, apply)
	}
	if anim || ctrl.ScrollbarAlpha() != 0 {
		t.Fatalf("expected touch scrollbar to auto-hide completely, anim=%v alpha=%v", anim, ctrl.ScrollbarAlpha())
	}

	// Mouse event exits touch mode
	ctrl.HandleTouch(nil, mgr, core.Event{Type: core.PointerMove, X: 10, Y: 10, PointerKind: core.PointerMouse}, false, true, apply)
	if ctrl.TouchMode() {
		t.Fatalf("mouse pointer event must exit touch mode")
	}
}

func TestScrollPanelTouchInterceptCancelsChildButton(t *testing.T) {
	nowFn, advance := makeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetClock(nowFn)

	content := NewPanel(core.Vertical)
	content.Gap = 8
	clicks := 0
	var firstBtn *Button
	for i := 0; i < 20; i++ {
		btn := NewButton("Item "+strconv.Itoa(i), func() { clicks++ })
		btn.SetMinimumSize(core.Vec2{X: 280, Y: 48})
		if i == 0 {
			firstBtn = btn
		}
		content.Add(btn)
	}
	scroll := NewScrollPanel(content)
	mgr.SetRoot(scroll)
	mgr.BeginFrame(320, 240, 0)

	btnCenterX := firstBtn.Bounds().X + firstBtn.Bounds().W*0.5
	btnCenterY := firstBtn.Bounds().Y + firstBtn.Bounds().H*0.5

	// 1. Short tap (< 8 dp) clicks the button and does not scroll.
	mgr.HandleEvent(touchEvent(core.PointerDown, btnCenterX, btnCenterY, 1))
	if !firstBtn.Pressed() {
		t.Fatalf("expected child button to be pressed on PointerDown")
	}
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, btnCenterX, btnCenterY-4, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, btnCenterX, btnCenterY-4, 1))
	if clicks != 1 {
		t.Fatalf("short tap (<8dp) should click child button: clicks=%d", clicks)
	}
	if scroll.Offset != 0 {
		t.Fatalf("short tap should not scroll: OffsetY=%v", scroll.Offset)
	}

	// 2. Vertical drag (> 8 dp) over button steals capture, unpresses button, scrolls, and suppresses click.
	clicks = 0
	mgr.HandleEvent(touchEvent(core.PointerDown, btnCenterX, btnCenterY+80, 2))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, btnCenterX, btnCenterY+60, 2)) // 20 dp upward drag
	if !scroll.touch.IsDragging() {
		t.Fatalf("expected ScrollPanel to intercept touch and enter dragging")
	}
	if firstBtn.Pressed() {
		t.Fatalf("child button must not remain pressed after gesture interception")
	}
	if scroll.Offset <= 0 {
		t.Fatalf("expected ScrollPanel.OffsetY > 0 after drag, got %v", scroll.Offset)
	}
	// Continue fast drag to build fling velocity
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, btnCenterX, btnCenterY+30, 2))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, btnCenterX, btnCenterY, 2))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, btnCenterX, btnCenterY, 2))

	if clicks != 0 {
		t.Fatalf("intercepted drag must not trigger child OnClick: clicks=%d", clicks)
	}
	if !scroll.touch.IsFlinging() {
		t.Fatalf("expected ScrollPanel to enter flinging after fast swipe")
	}

	// Advance a couple frames of fling
	beforeFling := scroll.Offset
	mgr.BeginFrame(320, 240, 1.0/60.0)
	mgr.BeginFrame(320, 240, 1.0/60.0)
	if scroll.Offset <= beforeFling {
		t.Fatalf("expected fling to advance ScrollPanel.OffsetY: before=%v after=%v", beforeFling, scroll.Offset)
	}

	// 3. Tapping while flinging arrests momentum without clicking a child button.
	mgr.HandleEvent(touchEvent(core.PointerDown, btnCenterX, 120, 3))
	if scroll.touch.IsFlinging() {
		t.Fatalf("tapping during fling must stop momentum")
	}
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, btnCenterX, 120, 3))
	if clicks != 0 {
		t.Fatalf("tapping to arrest fling must not click child button: clicks=%d", clicks)
	}
}

type buttonStackModel struct {
	count  int
	clicks *int
}

func (m *buttonStackModel) Len() int             { return m.count }
func (m *buttonStackModel) Key(i int) string     { return strconv.Itoa(i) }
func (m *buttonStackModel) Height(i int) float32 { return 48 }
func (m *buttonStackModel) Build(i int) core.Component {
	return NewButton("Row "+strconv.Itoa(i), func() { *m.clicks++ })
}

func TestScrollPanelWithVirtualStackTouchScrollAndIntercept(t *testing.T) {
	nowFn, advance := makeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetClock(nowFn)

	clicks := 0
	stack := NewVirtualStack(&buttonStackModel{count: 100, clicks: &clicks})
	scroll := NewScrollPanel(stack)
	mgr.SetRoot(scroll)
	mgr.BeginFrame(320, 240, 0)

	mgr.HandleEvent(touchEvent(core.PointerDown, 120, 180, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 120, 140, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 120, 90, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, 120, 90, 1))

	if clicks != 0 {
		t.Fatalf("VirtualStack swipe should not click child button, clicks=%d", clicks)
	}
	if scroll.Offset <= 0 || !scroll.touch.IsFlinging() {
		t.Fatalf("expected VirtualStack ScrollPanel to scroll and fling: OffsetY=%v flinging=%v", scroll.Offset, scroll.touch.IsFlinging())
	}
}

type testListModel int

func (m testListModel) Len() int           { return int(m) }
func (m testListModel) ID(i int) string    { return strconv.Itoa(i) }
func (m testListModel) Label(i int) string { return fmt.Sprintf("Row %d", i) }

func TestVirtualListTouchScrollAndFling(t *testing.T) {
	nowFn, advance := makeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetClock(nowFn)

	list := NewVirtualList(testListModel(200))
	selected := ""
	list.OnSelect = func(id string) { selected = id }
	mgr.SetRoot(list)
	mgr.BeginFrame(300, 240, 0)

	// Tap selects item
	mgr.HandleEvent(touchEvent(core.PointerDown, 80, 48, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, 80, 48, 1))
	if selected != "1" {
		t.Fatalf("expected tap to select row 1, got %q", selected)
	}

	// Swipe scrolls and flings without changing selection
	selected = ""
	mgr.HandleEvent(touchEvent(core.PointerDown, 80, 200, 2))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 80, 160, 2))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 80, 110, 2))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, 80, 110, 2))

	if selected != "" {
		t.Fatalf("swipe must not fire OnSelect, got %q", selected)
	}
	if list.Offset <= 0 || !list.touch.IsFlinging() {
		t.Fatalf("expected VirtualList to scroll and fling: Offset=%v flinging=%v", list.Offset, list.touch.IsFlinging())
	}
	before := list.Offset
	mgr.BeginFrame(300, 240, 1.0/60.0)
	if list.Offset <= before {
		t.Fatalf("expected VirtualList fling to advance offset: before=%v after=%v", before, list.Offset)
	}
}

type testTableModel struct{ rows, cols int }

func (m testTableModel) Len() int             { return m.rows }
func (m testTableModel) ID(row int) string    { return strconv.Itoa(row) }
func (m testTableModel) Columns() int         { return m.cols }
func (m testTableModel) Header(c int) string  { return fmt.Sprintf("Col %d", c) }
func (m testTableModel) Cell(r, c int) string { return fmt.Sprintf("%d:%d", r, c) }

func TestVirtualTableTouchScrollXY(t *testing.T) {
	nowFn, advance := makeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetClock(nowFn)

	table := NewVirtualTable(testTableModel{rows: 100, cols: 10})
	selected := ""
	table.OnSelect = func(id string) { selected = id }
	mgr.SetRoot(table)
	mgr.BeginFrame(300, 240, 0)

	// Diagonal swipe scrolls both X and Y
	mgr.HandleEvent(touchEvent(core.PointerDown, 220, 200, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 180, 160, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 130, 110, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, 130, 110, 1))

	if selected != "" {
		t.Fatalf("table swipe must not trigger OnSelect, got %q", selected)
	}
	if table.OffsetX <= 0 || table.Offset <= 0 {
		t.Fatalf("expected both X and Y scroll on VirtualTable, got X=%v Y=%v", table.OffsetX, table.Offset)
	}
	if !table.touch.IsFlinging() {
		t.Fatalf("expected VirtualTable to fling after diagonal swipe")
	}
}

type testTreeModel int

func (m testTreeModel) Roots() int               { return int(m) }
func (m testTreeModel) Root(i int) string        { return strconv.Itoa(i) }
func (m testTreeModel) Label(id string) string   { return "Node " + id }
func (m testTreeModel) Children(id string) int   { return 0 }
func (m testTreeModel) Child(string, int) string { return "" }

func TestVirtualTreeTouchScrollAndFling(t *testing.T) {
	nowFn, advance := makeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetClock(nowFn)

	tree := NewVirtualTree(testTreeModel(100))
	selected := ""
	tree.OnSelect = func(id string) { selected = id }
	mgr.SetRoot(tree)
	mgr.BeginFrame(300, 240, 0)

	mgr.HandleEvent(touchEvent(core.PointerDown, 100, 200, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 100, 160, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 100, 110, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, 100, 110, 1))

	if selected != "" {
		t.Fatalf("tree swipe must not trigger OnSelect, got %q", selected)
	}
	if tree.Offset <= 0 || !tree.touch.IsFlinging() {
		t.Fatalf("expected VirtualTree to scroll and fling: Offset=%v flinging=%v", tree.Offset, tree.touch.IsFlinging())
	}
}

func TestCodeEditorTouchScrollAndFling(t *testing.T) {
	nowFn, advance := makeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetClock(nowFn)

	var sb strings.Builder
	for i := 0; i < 120; i++ {
		fmt.Fprintf(&sb, "line %03d: %s\n", i, strings.Repeat("abcdefghij", 12))
	}
	doc, err := editor.NewDocument(sb.String())
	if err != nil {
		t.Fatal(err)
	}
	ed := NewCodeEditor(doc)
	mgr.SetRoot(ed)
	mgr.BeginFrame(360, 240, 0)

	mgr.HandleEvent(touchEvent(core.PointerDown, 200, 200, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 160, 160, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 110, 110, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, 110, 110, 1))

	if ed.scrollY <= 0 || ed.scrollX <= 0 {
		t.Fatalf("expected CodeEditor to scroll on both axes: X=%v Y=%v", ed.scrollX, ed.scrollY)
	}
	if !ed.touch.IsFlinging() {
		t.Fatalf("expected CodeEditor to fling after swipe")
	}
	beforeY := ed.scrollY
	mgr.BeginFrame(360, 240, 1.0/60.0)
	if ed.scrollY <= beforeY {
		t.Fatalf("expected CodeEditor fling to advance scrollY: before=%v after=%v", beforeY, ed.scrollY)
	}
}

func TestOutputPanelTouchScrollAndFling(t *testing.T) {
	nowFn, advance := makeClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetClock(nowFn)

	out := NewOutputPanel()
	var sb strings.Builder
	for i := 0; i < 120; i++ {
		fmt.Fprintf(&sb, "log line %03d: %s\n", i, strings.Repeat("0123456789", 10))
	}
	out.AppendText(sb.String())
	mgr.SetRoot(out)
	mgr.BeginFrame(360, 240, 0)
	// Scroll back to top so we can swipe downward through output
	out.scrollY = 0
	out.targetScrollY = 0
	out.syncListOffsetFromScrollY()

	mgr.HandleEvent(touchEvent(core.PointerDown, 200, 200, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 160, 160, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerMove, 110, 110, 1))
	advance(16 * time.Millisecond)
	mgr.HandleEvent(touchEvent(core.PointerUp, 110, 110, 1))

	if out.scrollY <= 0 || out.List.Offset <= 0 {
		t.Fatalf("expected OutputPanel touch scroll to advance scrollY and List.Offset: scrollY=%v List.Offset=%v", out.scrollY, out.List.Offset)
	}
	if !out.touch.IsFlinging() {
		t.Fatalf("expected OutputPanel to fling after swipe")
	}
}
