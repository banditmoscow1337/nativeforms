//go:build linux

package desktop

import (
	"fmt"
	"os/exec"
	"strings"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/platform/linux"
)

type linuxDriver struct{ *linux.App }

func newAppDriver() appDriver            { return linuxDriver{linux.NewApp()} }
func (a linuxDriver) Add(w Window) error { return a.App.Add(w) }
func (a linuxDriver) SetTray(options TrayOptions) error {
	return a.App.SetTray(options)
}

func newWindow(manager *ui.Manager, options Options) (Window, error) {
	if manager == nil {
		return nil, fmt.Errorf("desktop: nil manager")
	}
	backend := options.Backend
	if backend == "" {
		var err error
		backend, err = linux.BackendName()
		if err != nil {
			return nil, err
		}
	}
	switch backend {
	case "wayland":
		return linux.NewWayland(manager, linux.WaylandOptions{
			Title: options.Title, Width: options.Width, Height: options.Height,
			MinWidth: options.MinWidth, MinHeight: options.MinHeight,
			Scale: options.Scale, Graphics: options.Graphics,
			Frameless: options.Frameless, HideWindowControls: options.HideWindowControls,
			OnReady: func(w *linux.WaylandWindow) {
				if options.OnReady != nil {
					options.OnReady(w)
				}
			}, OnFilesDropped: options.OnFilesDropped,
			OnCloseRequest: func(w *linux.WaylandWindow) platform.CloseAction {
				if options.OnCloseRequest != nil {
					return options.OnCloseRequest(w)
				}
				return platform.CloseWindow
			},
			OnFocusChanged: options.OnFocusChanged,
		}), nil
	case "x11":
		x11Scale := options.X11Scale
		if x11Scale <= 0 {
			x11Scale = options.Scale
		}
		return linux.NewX11(manager, linux.X11Options{
			Title: options.Title, Width: options.Width, Height: options.Height,
			X: options.X, Y: options.Y, HasPosition: options.HasPosition,
			MinWidth: options.MinWidth, MinHeight: options.MinHeight,
			Scale: x11Scale, Graphics: options.Graphics,
			Frameless: options.Frameless, HideWindowControls: options.HideWindowControls,
			Floating: options.Floating, PopoverWindow: options.PopoverWindow,
			OnReady: func(w *linux.X11Window) {
				if options.OnReady != nil {
					options.OnReady(w)
				}
			}, OnFilesDropped: options.OnFilesDropped,
			OnCloseRequest: func(w *linux.X11Window) platform.CloseAction {
				if options.OnCloseRequest != nil {
					return options.OnCloseRequest(w)
				}
				return platform.CloseWindow
			},
			OnFocusChanged: options.OnFocusChanged,
		}), nil
	default:
		return nil, fmt.Errorf("desktop: unknown Linux backend %q", backend)
	}
}

func openExternal(pathOrURL string) error {
	target := strings.TrimSpace(pathOrURL)
	if target == "" {
		return fmt.Errorf("desktop: empty path or URL")
	}
	return exec.Command("xdg-open", target).Start()
}
