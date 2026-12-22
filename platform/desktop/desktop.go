package desktop

import (
	"fmt"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/render"
)

// Window is the shared desktop API. Use a platform-specific adapter directly
// when an application needs methods outside this interface.
type Window interface {
	platform.FileDialogs
	platform.TextClipboard
	Run() error
	Close()
	Show()
	Hide()
	Minimize()
	Maximize()
	SetSize(width, height int) error
	SetPosition(x, y int)
	SetMinSize(width, height int)
	SetFrameless(frameless bool)
	Frameless() bool
	SetWindowControls(visible bool)
	WindowControlsVisible() bool
	Capabilities() platform.Capabilities
}

// TrayOptions configures the desktop system tray / menu bar status item.
type TrayOptions = platform.TrayOptions

// Options configures a new desktop [Window] created via [New] or [App.NewWindow].
type Options struct {
	Title               string
	Width, Height       int  // Logical client dimensions; zero uses 800x600.
	X, Y                int  // Optional top-left screen position in logical points (no-op on Wayland).
	HasPosition         bool // Forces positioning at (X, Y) even when both are 0 (no-op on Wayland).
	MinWidth, MinHeight int  // Optional minimum logical client size.
	Frameless           bool // Disables standard OS window decorations (titlebar and borders).
	HideWindowControls  bool // Hides standard window control buttons (close/minimize/zoom).
	Floating            bool // Places the window above normal application windows (no-op on Wayland).
	PopoverWindow       bool // Floating, transient window across all Spaces (no-op on Wayland).
	OnReady             func(Window)
	OnFilesDropped      func([]string)
	// OnCloseRequest runs on the UI goroutine when the user asks to close the
	// window. A programmatic Close bypasses this policy.
	OnCloseRequest func(Window) platform.CloseAction
	// OnFocusChanged runs on the UI goroutine when the window gains or loses key focus.
	OnFocusChanged func(focused bool)
	Backend        string      // Linux: "", "x11" or "wayland"; empty selects the session.
	Graphics       render.Kind // "auto", "software", or "hardware" (when installed).
	Scale          float32     // Initial UI/DPI scale factor (1.0 = 100%, 1.5 = 150%, etc.); zero keeps Manager.DisplayScale().
	X11Scale       float32     // Linux X11 only; zero uses the Xft.dpi setting.
}

// App owns the desktop UI loop. Register windows before Run or from a callback
// posted to the running UI goroutine. An App remains alive with no visible
// windows until Quit; this lets a tray integration own the last window.
type App struct{ driver appDriver }

type appDriver interface {
	Run() error
	Post(func())
	Quit()
	Add(Window) error
	SetTray(TrayOptions) error
	RemoveTray()
	TrayAnchor() (ui.Rect, bool)
	SetTrayTitle(title string)
	OnDeepLink(fn func(uri string))
	DarkMode() bool
	OnThemeChanged(fn func(dark bool))
}

// NewApp creates a desktop [App] backed by the current OS windowing driver.
func NewApp() *App { return &App{driver: newAppDriver()} }

// NewWindow creates a desktop [Window] for manager and registers it with a.
// It must be called on the UI goroutine before [App.Run] or from a callback
// posted via [App.Post].
func (a *App) NewWindow(manager *ui.Manager, options Options) (Window, error) {
	if a == nil || a.driver == nil {
		return nil, fmt.Errorf("desktop: nil app")
	}
	w, err := New(manager, options)
	if err != nil {
		return nil, err
	}
	if err := a.driver.Add(w); err != nil {
		w.Close()
		return nil, err
	}
	return w, nil
}

// SetTray installs or updates the application's system tray / status bar item.
func (a *App) SetTray(options TrayOptions) error {
	if a == nil || a.driver == nil {
		return fmt.Errorf("desktop: nil app")
	}
	return a.driver.SetTray(options)
}

// RemoveTray removes the application's system tray / status bar item.
func (a *App) RemoveTray() {
	if a != nil && a.driver != nil {
		a.driver.RemoveTray()
	}
}

// TrayAnchor returns the screen rectangle of the system tray / menu bar item
// in top-left screen coordinates when available.
func (a *App) TrayAnchor() (ui.Rect, bool) {
	if a == nil || a.driver == nil {
		return ui.Rect{}, false
	}
	return a.driver.TrayAnchor()
}

// SetTrayTitle updates the tray / menu bar item's title without recreating its menu.
func (a *App) SetTrayTitle(title string) {
	if a != nil && a.driver != nil {
		a.driver.SetTrayTitle(title)
	}
}

// OnDeepLink registers a callback invoked on the UI goroutine when the OS
// delivers an incoming deep-link URI (such as a custom URL scheme) to the
// application. Any URIs received before a handler is registered are queued and
// delivered once fn is set. Passing nil clears the handler.
func (a *App) OnDeepLink(fn func(uri string)) {
	if a != nil && a.driver != nil {
		a.driver.OnDeepLink(fn)
	}
}

// DarkMode reports whether the operating system currently prefers a dark
// appearance. Applications can opt in to live updates via [App.OnThemeChanged].
func (a *App) DarkMode() bool {
	if a == nil || a.driver == nil {
		return false
	}
	return a.driver.DarkMode()
}

// OnThemeChanged registers a callback invoked on the UI goroutine whenever the
// operating system switches between dark and light appearance. Passing nil
// clears the handler.
func (a *App) OnThemeChanged(fn func(dark bool)) {
	if a != nil && a.driver != nil {
		a.driver.OnThemeChanged(fn)
	}
}

// Run must be called from the main UI goroutine (the main OS thread on macOS).
func (a *App) Run() error {
	if a == nil || a.driver == nil {
		return fmt.Errorf("desktop: nil app")
	}
	return a.driver.Run()
}

// Post schedules a callback on the UI goroutine and wakes the native loop.
func (a *App) Post(fn func()) {
	if a != nil && a.driver != nil {
		a.driver.Post(fn)
	}
}

// Quit ends Run and destroys all registered native windows.
func (a *App) Quit() {
	if a != nil && a.driver != nil {
		a.driver.Quit()
	}
}

// OpenExternal opens a local file path or URL in the default system application.
func OpenExternal(pathOrURL string) error {
	return openExternal(pathOrURL)
}

// New creates a window for the current platform. Run it on the UI goroutine;
// after Run starts, use Manager.Post to call SetSize from another goroutine.
func New(manager *ui.Manager, options Options) (Window, error) {
	return newWindow(manager, options)
}
