package widgets

import (
	"fmt"
	"testing"

	"github.com/banditmoscow1337/nativeforms/core"
)

func TestComboBoxMenuScrollAndSelection(t *testing.T) {
	options := make([]RadioOption, 24)
	for i := range options {
		options[i] = RadioOption{ID: fmt.Sprint(i), Label: fmt.Sprintf("Option %d", i)}
	}
	manager := core.New()
	manager.SetInteractive(true)
	combo := NewComboBox(options, "22", nil)
	manager.SetRoot(combo)
	manager.BeginFrame(240, 200, 0)
	manager.SetFocus(combo)
	manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyDownArrow})
	manager.BeginFrame(240, 200, 0)
	menu := manager.PopupContent(0).(*core.Menu)
	if menu.MaxVisibleItems != 8 || menu.VisibleRows() >= len(options) || menu.FirstVisible() == 0 || menu.ActiveIndex() != 22 {
		t.Fatalf("selected item not initially visible: rows=%d first=%d active=%d", menu.VisibleRows(), menu.FirstVisible(), menu.ActiveIndex())
	}
	first := menu.FirstVisible()
	x, y := menu.Bounds().X+10, menu.Bounds().Y+10
	if !manager.HandleEvent(core.Event{Type: core.PointerScroll, X: x, Y: y, Scroll: core.Vec2{Y: 1}}) {
		t.Fatal("wheel scroll was not handled")
	}
	if menu.FirstVisible() != first-1 {
		t.Fatalf("wheel did not move list: %d -> %d", first, menu.FirstVisible())
	}
	manager.BeginFrame(240, 200, 0)
	if menu.FirstVisible() != first-1 {
		t.Fatal("painting reset the user's scroll position to the active item")
	}
	want := options[menu.FirstVisible()].ID
	manager.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, X: x, Y: y})
	manager.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, X: x, Y: y})
	if combo.SelectedID != want || manager.PopupCount() != 0 {
		t.Fatalf("scrolled row was not selected: got %q, want %q", combo.SelectedID, want)
	}
}

func TestNonClosableTabsKeepSelectionAndCanBeChanged(t *testing.T) {
	guardCalls := 0
	tabs := NewTabs([]Tab{
		{ID: "fixed", Title: "Fixed", NonClosable: true, Content: NewPanel()},
		{ID: "file", Title: "File", Content: NewPanel()},
	}, "file", nil)
	tabs.OnCloseRequest = func(string) bool { guardCalls++; return true }
	manager := core.New()
	manager.SetInteractive(true)
	manager.SetRoot(tabs)
	manager.BeginFrame(400, 200, 0)
	if tabs.Close("fixed") || guardCalls != 0 {
		t.Fatal("programmatic close removed a fixed tab or called its close guard")
	}
	click := func(x float32) {
		manager.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, X: x, Y: 15})
		manager.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, X: x, Y: 15})
	}
	click(90) // The fixed tab has no close hit area, even on its right edge.
	if tabs.SelectedID != "fixed" || len(tabs.Tabs) != 2 {
		t.Fatal("clicking the fixed tab's right edge did not select it")
	}
	click(190)
	if len(tabs.Tabs) != 1 || guardCalls != 1 {
		t.Fatal("closable tab's close button did not close it")
	}
	if !tabs.SetNonClosable("fixed", false) || tabs.SetNonClosable("fixed", false) {
		t.Fatal("changing closeability did not update the tab")
	}
	manager.BeginFrame(400, 200, 0)
	click(90)
	if len(tabs.Tabs) != 0 || guardCalls != 2 {
		t.Fatal("tab did not become closable after SetNonClosable")
	}
}
