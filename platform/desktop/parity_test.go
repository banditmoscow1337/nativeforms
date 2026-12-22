package desktop

import (
	"runtime"
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func TestNewWindowOptionsAndLifecycleContract(t *testing.T) {
	if _, err := New(nil, Options{}); err == nil {
		t.Fatal("New(nil, ...) succeeded, want error")
	}

	mgr := ui.New()
	opts := Options{
		Title:              "Parity",
		Width:              960,
		Height:             640,
		X:                  120,
		Y:                  80,
		HasPosition:        true,
		MinWidth:           480,
		MinHeight:          320,
		Frameless:          true,
		HideWindowControls: true,
		Floating:           true,
		PopoverWindow:      true,
		OnFocusChanged:     func(bool) {},
		OnFilesDropped:     func([]string) {},
	}
	if runtime.GOOS == "linux" {
		opts.Backend = "x11"
	}

	w, err := New(mgr, opts)
	if err != nil {
		t.Fatalf("New failed on %s: %v", runtime.GOOS, err)
	}
	if !w.Frameless() {
		t.Fatal("Frameless() = false, want true")
	}
	if w.WindowControlsVisible() {
		t.Fatal("WindowControlsVisible() = true, want false")
	}
	w.SetFrameless(false)
	w.SetWindowControls(true)
	if w.Frameless() || !w.WindowControlsVisible() {
		t.Fatalf("after toggle: frameless=%v controls=%v", w.Frameless(), w.WindowControlsVisible())
	}
	w.SetPosition(200, 150)
	w.SetMinSize(600, 400)
	if err := w.SetSize(1024, 700); err != nil {
		t.Fatalf("SetSize failed: %v", err)
	}

	app := NewApp()
	app.OnDeepLink(func(string) {})
	app.OnDeepLink(nil)
	if _, ok := app.TrayAnchor(); ok {
		t.Fatal("non-running App.TrayAnchor should return false")
	}
}
