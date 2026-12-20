package widgets

import (
	"testing"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
)

func TestChipClickDismissAndCount(t *testing.T) {
	clicked := 0
	dismissed := 0
	chip := NewChip("18 окт", func() { clicked++ })
	chip.SetIcon("📅")
	chip.SetCount(3)
	chip.SetOnDismiss(func() { dismissed++ })

	if got := chip.displayLabel(); got != "📅 18 окт (3)" {
		t.Fatalf("displayLabel = %q, want %q", got, "📅 18 окт (3)")
	}
	chip.SetCount(0)
	if got := chip.displayLabel(); got != "📅 18 окт" {
		t.Fatalf("displayLabel with count 0 = %q, want %q", got, "📅 18 окт")
	}
	chip.SetShowCount(true)
	if got := chip.displayLabel(); got != "📅 18 окт (0)" {
		t.Fatalf("displayLabel with ShowCount = %q, want %q", got, "📅 18 окт (0)")
	}

	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetFontContext(font.NewSystemContext())
	root := NewPanel(core.Horizontal)
	root.Add(chip)
	mgr.SetRoot(root)
	mgr.BeginFrame(300, 60, 0)

	b := chip.Bounds()
	// Click chip body (left side) -> OnClick, not OnDismiss.
	bodyX, bodyY := b.X+16, b.Y+b.H*0.5
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: bodyX, Y: bodyY, Button: core.MouseLeft})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: bodyX, Y: bodyY, Button: core.MouseLeft})
	if clicked != 1 || dismissed != 0 {
		t.Fatalf("after body click: clicked=%d dismissed=%d, want 1, 0", clicked, dismissed)
	}

	// Click dismiss button ("×") -> OnDismiss, not OnClick.
	dr := chip.dismissRect()
	dx, dy := dr.X+dr.W*0.5, dr.Y+dr.H*0.5
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: dx, Y: dy, Button: core.MouseLeft})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: dx, Y: dy, Button: core.MouseLeft})
	if clicked != 1 || dismissed != 1 {
		t.Fatalf("after dismiss click: clicked=%d dismissed=%d, want 1, 1", clicked, dismissed)
	}

	// Keyboard activation and dismiss.
	mgr.SetFocus(chip)
	mgr.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyEnter})
	mgr.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBackspace})
	if clicked != 2 || dismissed != 2 {
		t.Fatalf("after keyboard: clicked=%d dismissed=%d, want 2, 2", clicked, dismissed)
	}
}

func TestWrapFlowLayout(t *testing.T) {
	c1 := NewChip("📅 18 окт", nil)
	c2 := NewChip("🔔 16:00", nil)
	c3 := NewChip("↻ Пн", nil)
	c4 := NewChip("📎 Файл", nil)
	for _, c := range []*Chip{c1, c2, c3, c4} {
		c.SetAutoSize(false)
		c.SetPreferredSize(core.Vec2{X: 80, Y: 30})
	}

	wrap := NewWrap(8, 6, c1, c2, c3, c4)
	// Width 180 fits 2 chips per row (80 + 8 + 80 = 168 <= 180), so 2 rows -> height 30 + 6 + 30 = 66.
	sz := wrap.Measure(core.Constraints{Max: core.Vec2{X: 180, Y: 400}, BoundedX: true})
	if sz.Y != 66 {
		t.Fatalf("wrapped height = %v, want 66", sz.Y)
	}
	wrap.Arrange(core.Rect{X: 0, Y: 0, W: 180, H: 100})
	if c1.Bounds().Y != 0 || c2.Bounds().Y != 0 {
		t.Fatalf("row 0 Y mismatch: c1=%+v c2=%+v", c1.Bounds(), c2.Bounds())
	}
	if c2.Bounds().X != 88 {
		t.Fatalf("c2.X = %v, want 88", c2.Bounds().X)
	}
	if c3.Bounds().Y != 36 || c4.Bounds().Y != 36 {
		t.Fatalf("row 1 Y mismatch: c3=%+v c4=%+v", c3.Bounds(), c4.Bounds())
	}
	if c3.Bounds().X != 0 || c4.Bounds().X != 88 {
		t.Fatalf("row 1 X mismatch: c3=%+v c4=%+v", c3.Bounds(), c4.Bounds())
	}

	// Wide width fits all 4 chips on 1 row.
	szWide := wrap.Measure(core.Constraints{Max: core.Vec2{X: 500, Y: 400}, BoundedX: true})
	if szWide.Y != 30 {
		t.Fatalf("single-row height = %v, want 30", szWide.Y)
	}
}

func TestSwipeContainerHorizontalAndVerticalScroll(t *testing.T) {
	swipedLeft := 0
	swipedRight := 0
	btnClicks := 0

	btn := NewButton("Task Row", func() { btnClicks++ })
	btn.SetPreferredSize(core.Vec2{X: 300, Y: 80})

	listContent := NewPanel(core.Vertical)
	listContent.Add(btn)
	for i := 0; i < 12; i++ {
		lbl := NewLabel("Row item")
		lbl.SetPreferredSize(core.Vec2{X: 300, Y: 60})
		listContent.Add(lbl)
	}

	scroll := NewScrollPanel(listContent)
	swipe := NewSwipeContainer(scroll, func() { swipedLeft++ }, func() { swipedRight++ })

	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetRoot(swipe)
	mgr.BeginFrame(300, 240, 0)

	// 1. Horizontal swipe left over child button -> intercepts, cancels button click, fires OnSwipeLeft.
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: 200, Y: 40, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1})
	mgr.HandleEvent(core.Event{Type: core.PointerMove, X: 170, Y: 44, PointerKind: core.PointerTouch, PointerID: 1})
	mgr.HandleEvent(core.Event{Type: core.PointerMove, X: 120, Y: 46, PointerKind: core.PointerTouch, PointerID: 1})
	if swipe.DragOffset() != -80 {
		t.Fatalf("DragOffset = %v, want -80", swipe.DragOffset())
	}
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: 120, Y: 46, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 1})
	if swipedLeft != 1 || swipedRight != 0 || btnClicks != 0 {
		t.Fatalf("after swipe left: left=%d right=%d clicks=%d, want 1,0,0", swipedLeft, swipedRight, btnClicks)
	}

	// 2. Horizontal swipe right -> fires OnSwipeRight.
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: 80, Y: 40, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 2})
	mgr.HandleEvent(core.Event{Type: core.PointerMove, X: 160, Y: 45, PointerKind: core.PointerTouch, PointerID: 2})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: 160, Y: 45, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 2})
	if swipedRight != 1 {
		t.Fatalf("after swipe right: right=%d, want 1", swipedRight)
	}

	// 3. Vertical scroll gesture -> SwipeContainer yields to ScrollPanel, scroll offset moves!
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: 150, Y: 180, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 3})
	mgr.HandleEvent(core.Event{Type: core.PointerMove, X: 154, Y: 140, PointerKind: core.PointerTouch, PointerID: 3})
	mgr.HandleEvent(core.Event{Type: core.PointerMove, X: 156, Y: 90, PointerKind: core.PointerTouch, PointerID: 3})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: 156, Y: 90, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 3})
	if swipedLeft != 1 || swipedRight != 1 {
		t.Fatalf("vertical scroll triggered horizontal swipe: left=%d right=%d", swipedLeft, swipedRight)
	}
	if scroll.Offset <= 0 {
		t.Fatalf("expected ScrollPanel to scroll vertically, got Offset=%v", scroll.Offset)
	}

	// 4. Short tap on button -> no swipe, button clicked.
	scroll.ScrollBy(0, -scroll.Offset)
	mgr.BeginFrame(300, 240, 0)
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: 100, Y: 30, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 4})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: 101, Y: 30, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 4})
	if btnClicks != 1 {
		t.Fatalf("expected tap to click child button, got clicks=%d", btnClicks)
	}

	// 5. Sub-threshold horizontal drag -> resets offset without firing callback.
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: 150, Y: 40, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 5})
	mgr.HandleEvent(core.Event{Type: core.PointerMove, X: 120, Y: 41, PointerKind: core.PointerTouch, PointerID: 5})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: 120, Y: 41, Button: core.MouseLeft, PointerKind: core.PointerTouch, PointerID: 5})
	if swipedLeft != 1 || swipe.DragOffset() != 0 {
		t.Fatalf("sub-threshold drag: left=%d offset=%v, want 1, 0", swipedLeft, swipe.DragOffset())
	}
}

func TestMiniCalendarNavigationSelectionAndDots(t *testing.T) {
	initial := time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)
	var picked CalendarDate
	var lastYear int
	var lastMonth time.Month

	mc := NewMiniCalendar(initial, func(d CalendarDate) { picked = d })
	mc.OnMonth = func(y int, m time.Month) { lastYear, lastMonth = y, m }
	dotColor := core.RGBA(255, 160, 40, 255)
	mc.SetDayDot(CalendarDate{Year: 2026, Month: time.December, Day: 15}, dotColor)

	// Dec 1, 2026 is Tuesday -> index 0 is Nov 30 (Monday), index 1 is Dec 1.
	if d0 := mc.cellDate(0); d0 != (CalendarDate{Year: 2026, Month: time.November, Day: 30}) {
		t.Fatalf("cell 0 = %+v, want 2026-11-30", d0)
	}
	if d1 := mc.cellDate(1); d1 != (CalendarDate{Year: 2026, Month: time.December, Day: 1}) {
		t.Fatalf("cell 1 = %+v, want 2026-12-01", d1)
	}

	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetFontContext(font.NewSystemContext())
	mgr.SetRoot(mc)
	mgr.BeginFrame(260, 270, 0)

	// Verify indicator dot rendered.
	dotFound := false
	for _, cmd := range mgr.Frame().Commands {
		if cmd.Kind == core.CommandRoundedRect && cmd.Tint == dotColor {
			dotFound = true
			break
		}
	}
	if !dotFound {
		t.Fatalf("expected day indicator dot with color %+v", dotColor)
	}

	// Click Next Month (>).
	_, prevBtn, nextBtn, _, grid, cellW, cellH := mc.layoutRects()
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: nextBtn.X + nextBtn.W*0.5, Y: nextBtn.Y + nextBtn.H*0.5, Button: core.MouseLeft})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: nextBtn.X + nextBtn.W*0.5, Y: nextBtn.Y + nextBtn.H*0.5, Button: core.MouseLeft})
	if lastYear != 2027 || lastMonth != time.January {
		t.Fatalf("after next month: %d-%v, want 2027-January", lastYear, lastMonth)
	}

	// Click Prev Month (<) back to Dec 2026.
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: prevBtn.X + prevBtn.W*0.5, Y: prevBtn.Y + prevBtn.H*0.5, Button: core.MouseLeft})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: prevBtn.X + prevBtn.W*0.5, Y: prevBtn.Y + prevBtn.H*0.5, Button: core.MouseLeft})
	if lastYear != 2026 || lastMonth != time.December {
		t.Fatalf("after prev month: %d-%v, want 2026-December", lastYear, lastMonth)
	}

	// Click cell 15 (Dec 15, 2026: row 2, col 1).
	cellX := grid.X + 1.5*cellW
	cellY := grid.Y + 2.5*cellH
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: cellX, Y: cellY, Button: core.MouseLeft})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: cellX, Y: cellY, Button: core.MouseLeft})
	want := CalendarDate{Year: 2026, Month: time.December, Day: 15}
	if picked != want || mc.Selected != want {
		t.Fatalf("picked=%+v selected=%+v, want %+v", picked, mc.Selected, want)
	}

	// Keyboard right arrow moves to Dec 16.
	mgr.SetFocus(mc)
	mgr.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyRightArrow})
	wantNext := CalendarDate{Year: 2026, Month: time.December, Day: 16}
	if picked != wantNext {
		t.Fatalf("after KeyRightArrow: picked=%+v, want %+v", picked, wantNext)
	}
}

func TestTimePickerStepPresetsAndManualInput(t *testing.T) {
	var gotH, gotM int
	changes := 0
	tp := NewTimePicker(9, 45, func(h, m int) {
		gotH, gotM = h, m
		changes++
	})

	// Step +15m -> 10:00
	tp.StepMinute(1)
	if tp.TimeString() != "10:00" || gotH != 10 || gotM != 0 {
		t.Fatalf("after +15m: %s (cb %02d:%02d), want 10:00", tp.TimeString(), gotH, gotM)
	}

	// Switch to 5-min step and wrap backward across midnight.
	tp.SetStepMinutes(5)
	tp.SetTime(0, 0)
	tp.StepMinute(-1)
	if tp.TimeString() != "23:55" {
		t.Fatalf("after 00:00 - 5m: %s, want 23:55", tp.TimeString())
	}

	// Click preset chip "19:00".
	mgr := core.New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetRoot(tp)
	mgr.BeginFrame(260, 160, 0)
	if len(tp.presetChips) != 3 {
		t.Fatalf("expected 3 default presets, got %d", len(tp.presetChips))
	}
	preset19 := tp.presetChips[2]
	pb := preset19.Bounds()
	mgr.HandleEvent(core.Event{Type: core.PointerDown, X: pb.X + pb.W*0.5, Y: pb.Y + pb.H*0.5, Button: core.MouseLeft})
	mgr.HandleEvent(core.Event{Type: core.PointerUp, X: pb.X + pb.W*0.5, Y: pb.Y + pb.H*0.5, Button: core.MouseLeft})
	if tp.TimeString() != "19:00" || !preset19.Selected || tp.Input().Text != "19:00" {
		t.Fatalf("after preset 19:00: time=%s selected=%v input=%q", tp.TimeString(), preset19.Selected, tp.Input().Text)
	}

	// Manual input "14:25" updates time and deselects preset.
	beforeChanges := changes
	tp.Input().SetText("14:25")
	if tp.TimeString() != "14:25" || changes != beforeChanges+1 || preset19.Selected {
		t.Fatalf("after manual input: time=%s changes=%d selected=%v", tp.TimeString(), changes, preset19.Selected)
	}

	// Invalid manual submit reverts input to "14:25".
	tp.Input().SetText("99:99")
	tp.Input().OnSubmit("99:99")
	if tp.TimeString() != "14:25" || tp.Input().Text != "14:25" {
		t.Fatalf("invalid submit should revert: time=%s input=%q", tp.TimeString(), tp.Input().Text)
	}

	// Regression: TimePicker opened inside an auto-sized anchored popover on a
	// wide desktop viewport must stay compact (~252 dp) rather than stretching.
	popMgr := core.New()
	defer popMgr.Close()
	popMgr.SetRoot(NewPanel(core.Vertical))
	popPicker := NewTimePicker(16, 0, nil)
	popMgr.OpenAnchoredPopover(popPicker, core.PopoverOptions{
		Anchor:        func() core.Rect { return core.Rect{X: 100, Y: 100, W: 80, H: 30} },
		PreferredSide: core.PopoverSideBottom,
		Offset:        6,
	})
	popMgr.BeginFrame(1280, 800, 0)
	if w := popPicker.Bounds().W; w <= 0 || w > 260 {
		t.Fatalf("TimePicker width in auto-sized popover = %.1f, want compact <= 260", w)
	}
}
