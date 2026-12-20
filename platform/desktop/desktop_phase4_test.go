package desktop

import (
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func TestDesktopPhase4API(t *testing.T) {
	app := NewApp()
	if _, ok := app.TrayAnchor(); ok {
		t.Fatal("non-running App.TrayAnchor should return false")
	}
	app.SetTrayTitle("15:30 Созвон")

	mgr := ui.New()
	var focusEvents []bool
	w, err := New(mgr, Options{
		Title:          "TimeGrid Popover",
		Width:          380,
		Height:         520,
		X:              900,
		Y:              28,
		MinWidth:       320,
		MinHeight:      400,
		Floating:       true,
		PopoverWindow:  true,
		OnFocusChanged: func(focused bool) { focusEvents = append(focusEvents, focused) },
	})
	if err != nil {
		t.Fatalf("desktop.New failed: %v", err)
	}
	w.SetPosition(920, 32)
	w.SetMinSize(320, 420)

	if err := OpenExternal(""); err == nil {
		t.Fatal("OpenExternal(\"\") should return error")
	}
	_ = focusEvents
}
