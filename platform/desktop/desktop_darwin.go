//go:build darwin && (amd64 || arm64)

package desktop

import (
	"fmt"
	"runtime"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/platform/darwin"
)

type darwinDriver struct{ *darwin.App }

func newAppDriver() appDriver { return darwinDriver{darwin.NewApp()} }
func (a darwinDriver) Add(w Window) error {
	native, ok := w.(*darwin.Window)
	if !ok {
		return fmt.Errorf("desktop: expected a macOS window, got %T", w)
	}
	return a.App.Add(native)
}
func (a darwinDriver) SetTray(options TrayOptions) error { return a.App.SetTray(options) }

// AppKit needs main to remain on its startup OS thread. Package initialization
// runs on that thread before main, so applications need no platform-specific init.
func init() { runtime.LockOSThread() }

func newWindow(manager *ui.Manager, options Options) (Window, error) {
	if manager == nil {
		return nil, fmt.Errorf("desktop: nil manager")
	}
	if options.Backend != "" {
		return nil, fmt.Errorf("desktop: backend %q is only available on Linux", options.Backend)
	}
	return darwin.New(manager, darwin.Options{
		Title: options.Title, Width: options.Width, Height: options.Height,
		X: options.X, Y: options.Y, HasPosition: options.HasPosition,
		MinWidth: options.MinWidth, MinHeight: options.MinHeight,
		Scale: options.Scale, Graphics: options.Graphics,
		Frameless: options.Frameless, HideWindowControls: options.HideWindowControls,
		Floating: options.Floating, PopoverWindow: options.PopoverWindow,
		OnReady: func(w *darwin.Window) {
			if options.OnReady != nil {
				options.OnReady(w)
			}
		}, OnFilesDropped: options.OnFilesDropped,
		OnCloseRequest: func(w *darwin.Window) platform.CloseAction {
			if options.OnCloseRequest != nil {
				return options.OnCloseRequest(w)
			}
			return platform.CloseWindow
		},
		OnFocusChanged: options.OnFocusChanged,
	}), nil
}

func openExternal(pathOrURL string) error {
	return darwin.OpenExternal(pathOrURL)
}
