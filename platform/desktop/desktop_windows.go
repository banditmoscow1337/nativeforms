//go:build windows && (amd64 || arm64)

package desktop

import (
	"fmt"
	"os/exec"
	"strings"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/platform/windows"
)

type windowsDriver struct{ *windows.App }

func newAppDriver() appDriver { return windowsDriver{windows.NewApp()} }
func (a windowsDriver) Add(w Window) error {
	native, ok := w.(*windows.Window)
	if !ok {
		return fmt.Errorf("desktop: expected a Windows window, got %T", w)
	}
	return a.App.Add(native)
}
func (a windowsDriver) SetTray(options TrayOptions) error { return a.App.SetTray(options) }

func newWindow(manager *ui.Manager, options Options) (Window, error) {
	if manager == nil {
		return nil, fmt.Errorf("desktop: nil manager")
	}
	if options.Backend != "" {
		return nil, fmt.Errorf("desktop: backend %q is only available on Linux", options.Backend)
	}
	return windows.New(manager, windows.Options{
		Title: options.Title, Width: options.Width, Height: options.Height,
		X: options.X, Y: options.Y, HasPosition: options.HasPosition,
		MinWidth: options.MinWidth, MinHeight: options.MinHeight,
		Scale: options.Scale, Graphics: options.Graphics,
		Frameless: options.Frameless, HideWindowControls: options.HideWindowControls,
		Floating: options.Floating, PopoverWindow: options.PopoverWindow,
		OnReady: func(w *windows.Window) {
			if options.OnReady != nil {
				options.OnReady(w)
			}
		}, OnFilesDropped: options.OnFilesDropped,
		OnCloseRequest: func(w *windows.Window) platform.CloseAction {
			if options.OnCloseRequest != nil {
				return options.OnCloseRequest(w)
			}
			return platform.CloseWindow
		},
		OnFocusChanged: options.OnFocusChanged,
	}), nil
}

func openExternal(pathOrURL string) error {
	target := strings.TrimSpace(pathOrURL)
	if target == "" {
		return fmt.Errorf("desktop: empty path or URL")
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", target).Start()
}
