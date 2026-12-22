//go:build linux

package desktop

import (
	"errors"
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform/linux"
)

func TestExplicitLinuxBackendNeedsNoSessionProbe(t *testing.T) {
	for _, backend := range []string{"x11", "wayland"} {
		window, err := New(ui.New(), Options{Backend: backend})
		if err != nil {
			t.Fatal(err)
		}
		switch backend {
		case "x11":
			if _, ok := window.(*linux.X11Window); !ok {
				t.Fatalf("got %T for x11", window)
			}
		case "wayland":
			if _, ok := window.(*linux.WaylandWindow); !ok {
				t.Fatalf("got %T for wayland", window)
			}
		}
		if err := window.SetSize(1024, 768); err != nil {
			t.Fatalf("%s pre-run SetSize: %v", backend, err)
		}
		if err := window.SetSize(-1, 768); err == nil {
			t.Fatalf("%s accepted negative width", backend)
		}
	}
	if _, err := New(ui.New(), Options{Backend: "missing"}); err == nil {
		t.Fatal("unknown backend was accepted")
	}
}

type failingAddDriver struct {
	err   error
	added Window
}

func (d *failingAddDriver) Run() error                    { return nil }
func (d *failingAddDriver) Post(func())                   {}
func (d *failingAddDriver) Quit()                         {}
func (d *failingAddDriver) SetTray(TrayOptions) error     { return nil }
func (d *failingAddDriver) RemoveTray()                   {}
func (d *failingAddDriver) TrayAnchor() (ui.Rect, bool)   { return ui.Rect{}, false }
func (d *failingAddDriver) SetTrayTitle(string)           {}
func (d *failingAddDriver) OnDeepLink(func(string))       {}
func (d *failingAddDriver) DarkMode() bool                { return false }
func (d *failingAddDriver) OnThemeChanged(func(bool))     {}
func (d *failingAddDriver) Add(w Window) error {
	d.added = w
	return d.err
}

func TestAppNewWindowClosesOnAddError(t *testing.T) {
	wantErr := errors.New("add failed")
	drv := &failingAddDriver{err: wantErr}
	app := &App{driver: drv}
	w, err := app.NewWindow(ui.New(), Options{Backend: "x11"})
	if !errors.Is(err, wantErr) || w != nil {
		t.Fatalf("NewWindow() = (%v, %v), want (nil, %v)", w, err, wantErr)
	}
	if drv.added == nil {
		t.Fatal("driver.Add was not called")
	}
	// If Close() was called, linux.App.Add rejects the closed window.
	if err := linux.NewApp().Add(drv.added); err == nil {
		t.Fatal("window was not closed after App.Add error")
	}
}
