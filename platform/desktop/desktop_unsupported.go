//go:build (!linux && !windows && !darwin) || (windows && !amd64 && !arm64) || (darwin && !amd64 && !arm64)

package desktop

import (
	"fmt"
	"runtime"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
)

func newWindow(_ *ui.Manager, _ Options) (Window, error) {
	return nil, fmt.Errorf("desktop: unsupported target %s/%s", runtime.GOOS, runtime.GOARCH)
}

func openExternal(_ string) error {
	return platform.ErrUnsupported
}

type unsupportedApp struct{}

func newAppDriver() appDriver { return unsupportedApp{} }
func (unsupportedApp) Run() error {
	return fmt.Errorf("desktop: unsupported target %s/%s", runtime.GOOS, runtime.GOARCH)
}
func (unsupportedApp) Add(Window) error {
	return fmt.Errorf("desktop: unsupported target %s/%s", runtime.GOOS, runtime.GOARCH)
}
func (unsupportedApp) SetTray(TrayOptions) error {
	return fmt.Errorf("desktop: unsupported target %s/%s", runtime.GOOS, runtime.GOARCH)
}
func (unsupportedApp) RemoveTray()                 {}
func (unsupportedApp) TrayAnchor() (ui.Rect, bool) { return ui.Rect{}, false }
func (unsupportedApp) SetTrayTitle(string)         {}
func (unsupportedApp) OnDeepLink(func(string))     {}
func (unsupportedApp) Post(func())                 {}
func (unsupportedApp) Quit()                       {}
