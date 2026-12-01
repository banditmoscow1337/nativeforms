//go:build windows && (amd64 || arm64)

package windows

import (
	"strings"
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
)

func TestWindowCapabilitiesAndFlags(t *testing.T) {
	caps := Capabilities()
	if !caps.SoftwareFrame || !caps.Pointer || !caps.Keyboard || !caps.TextInput ||
		!caps.Clipboard || !caps.IME || !caps.MultipleWindows || !caps.DragDrop ||
		!caps.FileDialog || !caps.Tray || !caps.Frameless {
		t.Fatalf("unexpected Windows capabilities: %+v", caps)
	}

	w := New(ui.New(), Options{Title: "test", Frameless: true, HideWindowControls: true})
	if !w.Frameless() || w.WindowControlsVisible() {
		t.Fatalf("unexpected initial window flags: frameless=%v controls=%v", w.Frameless(), w.WindowControlsVisible())
	}
	w.SetFrameless(false)
	w.SetWindowControls(true)
	if w.Frameless() || !w.WindowControlsVisible() {
		t.Fatalf("updated window flags not reflected: frameless=%v controls=%v", w.Frameless(), w.WindowControlsVisible())
	}
}

func TestWindowSetSizeAndDPIScale(t *testing.T) {
	var nilWin *Window
	if err := nilWin.SetSize(800, 600); err == nil {
		t.Fatal("nil Window.SetSize succeeded")
	}

	mgr := ui.New()
	w := New(mgr, Options{Title: "scale", Width: 800, Height: 600})
	w.dpi = 96
	if got := w.scale(); got != 1 {
		t.Fatalf("96 DPI scale = %v, want 1", got)
	}

	w.dpi = 144
	if got := w.dpiScale(); got != 1.5 {
		t.Fatalf("144 DPI dpiScale = %v, want 1.5", got)
	}
	mgr.SetDisplayScale(2)
	if got := w.scale(); got != 3 {
		t.Fatalf("combined 1.5x * 2.0x scale = %v, want 3", got)
	}

	// Scale clamps at 8.
	w.dpi = 96 * 6
	if got := w.scale(); got != 8 {
		t.Fatalf("clamped scale = %v, want 8", got)
	}

	w.dpi = 96
	mgr.SetDisplayScale(1)
	if err := w.SetSize(0, 600); err == nil {
		t.Fatal("SetSize accepted zero width")
	}
	if err := w.SetSize(-10, 600); err == nil {
		t.Fatal("SetSize accepted negative width")
	}
	if err := w.SetSize(20000, 600); err == nil {
		t.Fatal("SetSize accepted oversized width")
	}
	if err := w.SetSize(1024, 768); err != nil {
		t.Fatalf("valid SetSize(1024, 768) failed: %v", err)
	}
	if w.options.Width != 1024 || w.options.Height != 768 {
		t.Fatalf("SetSize did not store logical size: %dx%d", w.options.Width, w.options.Height)
	}
}

func TestWindowCloseActionAndClipboardValidation(t *testing.T) {
	w := New(ui.New(), Options{})
	if got := w.closeAction(); got != platform.CloseWindow {
		t.Fatalf("default closeAction = %v, want CloseWindow", got)
	}
	for _, want := range []platform.CloseAction{platform.HideWindow, platform.CancelClose, platform.QuitApp} {
		w.options.OnCloseRequest = func(*Window) platform.CloseAction { return want }
		if got := w.closeAction(); got != want {
			t.Fatalf("closeAction = %v, want %v", got, want)
		}
	}

	if err := w.SetClipboardText("hello"); err == nil {
		t.Fatal("SetClipboardText succeeded while window is not running")
	}
	if _, err := w.ClipboardText(); err == nil {
		t.Fatal("ClipboardText succeeded while window is not running")
	}
	if err := platform.ValidateClipboardText("ok\x00nul"); err == nil {
		t.Fatal("ValidateClipboardText accepted NUL byte")
	}
	if err := platform.ValidateClipboardText(string([]byte{0xff, 0xfe})); err == nil {
		t.Fatal("ValidateClipboardText accepted invalid UTF-8")
	}
	if err := platform.ValidateClipboardText(strings.Repeat("a", platform.ClipboardTextLimit+1)); err == nil {
		t.Fatal("ValidateClipboardText accepted oversized payload")
	}
}

func TestAppAddValidationAndQueue(t *testing.T) {
	var nilApp *App
	if err := nilApp.Add(New(ui.New(), Options{})); err == nil {
		t.Fatal("nil App.Add succeeded")
	}

	app := NewApp()
	if err := app.Add(nil); err == nil {
		t.Fatal("App.Add(nil) succeeded")
	}
	sharedMgr := ui.New()
	w1 := New(sharedMgr, Options{Title: "one"})
	w2 := New(sharedMgr, Options{Title: "two"})
	if err := app.Add(w1); err != nil {
		t.Fatalf("App.Add(w1) = %v", err)
	}
	if err := app.Add(w1); err == nil {
		t.Fatal("duplicate App.Add(w1) succeeded")
	}
	if err := app.Add(w2); err == nil {
		t.Fatal("App.Add with shared manager succeeded")
	}

	called := false
	app.Post(func() { called = true })
	if app.queue.Drain() {
		t.Fatal("queue reported quitting before Quit")
	}
	if !called {
		t.Fatal("App.Post callback did not run on Drain")
	}
	app.Quit()
	if !app.queue.Drain() {
		t.Fatal("queue did not report quitting after Quit")
	}
}
