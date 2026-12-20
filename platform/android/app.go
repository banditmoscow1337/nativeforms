package android

import (
	"errors"
	"fmt"
	"image"
	"math"
	"strings"
	"sync"
	"sync/atomic"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/render"
	"github.com/banditmoscow1337/nativeforms/software"
)

// Options configures an Android [App] instance.
type Options struct {
	// Scale sets the initial logical UI display scale multiplier (clamped to (0, 8], default 1).
	Scale float32
	// Graphics selects the preferred rendering backend (auto-selects Vulkan -> GLES3 -> software when unset).
	Graphics render.Kind
	// DisableNativeTextShaper disables the Kotlin StaticLayout text shaper and uses the pure-Go font rasterizer.
	DisableNativeTextShaper bool
	// OnReady is invoked once when the first valid ANativeWindow surface is attached.
	OnReady func(*App)
	// OnInsetsChanged is invoked whenever system bar, cutout, or IME insets change (in logical dp).
	OnInsetsChanged func(Insets)
	// OnBackPressed is an optional fallback invoked when KeyBack is not consumed by any popup or [core.BackHandler].
	OnBackPressed func() bool
	// OnThemeChanged overrides default dark/light theme switching when Android's uiMode changes.
	OnThemeChanged func(dark bool)
	// OnFontScaleChanged is invoked after Android's Configuration.fontScale changes.
	OnFontScaleChanged func(fontScale float32)
	// OnDeepLink is invoked when Android delivers an incoming deep-link URI.
	OnDeepLink func(uri string)
	// OnLifecycle is invoked on Activity lifecycle or timezone transitions.
	OnLifecycle func(LifecycleState)
}

type surfacePresenter interface {
	present(window uintptr, img *image.RGBA) error
	release(window uintptr)
}

type fileDialogResult struct {
	path string
	err  error
}

// App owns the nativeForms UI manager, thread-safe callback queue, renderer,
// and surface lifecycle on Android.
type App struct {
	manager *ui.Manager
	options Options
	host    HostCallbacks
	queue   platform.AppQueue
	shaper  font.ScaledTextShaper

	presenter      surfacePresenter
	renderer       render.Backend
	fallbackReason string
	framebuffer    *image.RGBA

	mu              sync.Mutex
	windowPtr       uintptr
	pixelWidth      int
	pixelHeight     int
	logicalWidth    int
	logicalHeight   int
	density         float32
	baseScale       float32
	fontScale       float32
	darkMode        bool
	darkModeSet     bool
	surfaceReady    bool
	surfaceAttached bool
	readyFired      bool
	lastFrameNanos  int64
	rawInsets       Insets
	hasRawInsets    bool
	insets          Insets
	activePointerID int32
	pointerActive   bool
	keyboardVisible bool
	lastInputType   int32
	lastCaret       ui.Rect
	composing       bool
	composingText   string

	frameRequested atomic.Bool
	closed         atomic.Bool

	dialogMu     sync.Mutex
	nextDialogID atomic.Int32
	dialogWaiter map[int32]chan fileDialogResult
}

var (
	_ platform.FileDialogs   = (*App)(nil)
	_ platform.TextClipboard = (*App)(nil)
)

// NewApp creates an Android [App] bound to manager and host callbacks.
// If manager has no font context yet, [LoadSystemFonts] is installed.
func NewApp(manager *ui.Manager, host HostCallbacks, options Options) (*App, error) {
	return newAppWithHardware(manager, host, options, newDefaultHardwareBackend)
}

func newAppWithHardware(manager *ui.Manager, host HostCallbacks, options Options, hardware render.Constructor) (*App, error) {
	if manager == nil {
		return nil, fmt.Errorf("android: nil manager")
	}
	selection, err := software.Open(options.Graphics, hardware)
	if err != nil {
		return nil, fmt.Errorf("android: open renderer: %w", err)
	}
	if manager.FontContext() == nil {
		manager.SetFontContext(LoadSystemFonts())
	}
	baseScale := float32(1)
	if options.Scale > 0 && options.Scale <= 8 {
		baseScale = options.Scale
		manager.SetDisplayScale(baseScale)
	}
	app := &App{
		manager:        manager,
		options:        options,
		host:           host,
		presenter:      newDefaultPresenter(),
		renderer:       selection.Backend,
		fallbackReason: selection.FallbackReason(),
		density:        1,
		baseScale:      baseScale,
		fontScale:      1,
		dialogWaiter:   make(map[int32]chan fileDialogResult),
	}
	if host != nil && !options.DisableNativeTextShaper {
		app.shaper = NewTextShaper(host)
		font.SetTextShaper(app.shaper)
	}
	app.queue.SetWake(app.requestFrame)
	manager.SetWakeHandler(app.requestFrame)
	manager.SetClipboardHandlers(app.ClipboardText, app.SetClipboardText)
	manager.SetTextInputFocusHandler(func(bool) { app.syncInputMethod() })
	manager.SetInteractive(true)
	return app, nil
}

// Manager returns the underlying [core.Manager].
func (a *App) Manager() *ui.Manager { return a.manager }

// Capabilities reports the features supported by the Android backend.
func (a *App) Capabilities() platform.Capabilities { return Capabilities() }

// DarkMode reports whether Android's system UI mode is currently dark.
func (a *App) DarkMode() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.darkMode
}

// FontScale reports the most recently applied Android system font scale.
func (a *App) FontScale() float32 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.fontScale
}

// Insets returns the most recently reported system/IME insets in logical dp.
func (a *App) Insets() Insets {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.insets
}

// Post schedules fn to run on the next UI frame.
func (a *App) Post(fn func()) {
	if a == nil || fn == nil {
		return
	}
	a.queue.Post(fn)
}

// SetTray returns [platform.ErrUnsupported] because Android has no desktop system tray.
func (a *App) SetTray(platform.TrayOptions) error {
	return platform.Unsupported("android", platform.FeatureTray)
}

// OpenWindow returns [platform.ErrUnsupported] because Android does not support
// multiple independent desktop windows.
func (a *App) OpenWindow() error {
	return platform.Unsupported("android", platform.FeatureMultipleWindows)
}

// SetFrameless returns [platform.ErrUnsupported] because Android windows are
// managed by the Activity and edge-to-edge WindowInsets.
func (a *App) SetFrameless(bool) error {
	return platform.Unsupported("android", platform.FeatureFrameless)
}

// EnableDragDrop returns [platform.ErrUnsupported] because desktop file
// drag-and-drop is not supported on Android.
func (a *App) EnableDragDrop() error {
	return platform.Unsupported("android", platform.FeatureDragDrop)
}

// Quit marks the app queue as quitting and releases renderer resources.
func (a *App) Quit() {
	if a == nil || !a.closed.CompareAndSwap(false, true) {
		return
	}
	a.queue.Quit()
	a.queue.SetWake(nil)
	a.manager.SetWakeHandler(nil)
	a.manager.SetClipboardHandlers(nil, nil)
	a.manager.SetTextInputFocusHandler(nil)
	a.manager.ClearInteraction()
	a.manager.SetInteractive(false)
	if a.shaper != nil {
		font.SetTextShaper(nil)
	}

	a.dialogMu.Lock()
	for id, ch := range a.dialogWaiter {
		ch <- fileDialogResult{err: errors.New("android: app closed")}
		delete(a.dialogWaiter, id)
	}
	a.dialogMu.Unlock()

	a.mu.Lock()
	win := a.windowPtr
	a.windowPtr = 0
	a.surfaceReady = false
	a.surfaceAttached = false
	a.framebuffer = nil
	a.composing = false
	a.composingText = ""
	r := a.renderer
	a.renderer = nil
	a.mu.Unlock()

	if gpu, ok := r.(gpuBackend); ok {
		gpu.DetachSurface()
	}
	if win != 0 && a.presenter != nil {
		a.presenter.release(win)
	}
	if r != nil {
		_ = r.Close()
	}
}

func (a *App) failoverToSoftware(gpu gpuBackend, failure error) render.Backend {
	sw, err := render.Failover(gpu, failure, func() (render.Backend, error) {
		return software.New(), nil
	})
	if err != nil {
		return nil
	}
	a.mu.Lock()
	if a.renderer == gpu {
		a.renderer = sw
		if failure != nil {
			a.fallbackReason = failure.Error()
		}
	} else {
		_ = sw.Close()
		sw = nil
	}
	a.mu.Unlock()
	return sw
}

func (a *App) ensureFramebuffer(pw, ph int) *image.RGBA {
	a.mu.Lock()
	defer a.mu.Unlock()
	fb := a.framebuffer
	if fb == nil || fb.Bounds().Dx() != pw || fb.Bounds().Dy() != ph {
		fb = image.NewRGBA(image.Rect(0, 0, pw, ph))
		a.framebuffer = fb
	}
	return fb
}

// Haptic triggers tactile feedback on the Android host.
func (a *App) Haptic(kind int32) {
	if a != nil && a.host != nil {
		a.host.Haptic(kind)
	}
}

// ClipboardText implements [platform.TextClipboard].
func (a *App) ClipboardText() (string, error) {
	if a == nil || a.host == nil {
		return "", platform.Unsupported("android", platform.FeatureClipboard)
	}
	return a.host.ClipboardRead(), nil
}

// SetClipboardText implements [platform.TextClipboard].
func (a *App) SetClipboardText(value string) error {
	if a == nil || a.host == nil {
		return platform.Unsupported("android", platform.FeatureClipboard)
	}
	if err := platform.ValidateClipboardText(value); err != nil {
		return err
	}
	a.host.ClipboardWrite(value)
	return nil
}

// OpenFile implements [platform.FileDialogs].
func (a *App) OpenFile() (string, error) {
	return a.runFileDialog(FileDialogOpenFile, "")
}

// OpenFolder implements [platform.FileDialogs].
func (a *App) OpenFolder() (string, error) {
	return a.runFileDialog(FileDialogOpenFolder, "")
}

// SaveFile implements [platform.FileDialogs].
func (a *App) SaveFile(defaultName string) (string, error) {
	return a.runFileDialog(FileDialogSaveFile, defaultName)
}

// OpenExternal opens a local file path or URI in an external Android application
// via [HostCallbacks.OpenExternal].
func (a *App) OpenExternal(uriOrPath, mimeType string) error {
	if a == nil || a.host == nil {
		return fmt.Errorf("android: OpenExternal: %w", platform.ErrUnsupported)
	}
	if a.closed.Load() {
		return errors.New("android: app closed")
	}
	target := strings.TrimSpace(uriOrPath)
	if target == "" {
		return errors.New("android: empty path or URI")
	}
	return a.host.OpenExternal(target, strings.TrimSpace(mimeType))
}

func (a *App) runFileDialog(mode int32, defaultName string) (string, error) {
	if a == nil || a.host == nil {
		return "", platform.Unsupported("android", platform.FeatureFileDialog)
	}
	if a.closed.Load() {
		return "", errors.New("android: app closed")
	}
	reqID := a.nextDialogID.Add(1)
	ch := make(chan fileDialogResult, 1)
	a.dialogMu.Lock()
	a.dialogWaiter[reqID] = ch
	a.dialogMu.Unlock()

	a.host.OpenFileDialog(reqID, mode, defaultName)
	res := <-ch
	return res.path, res.err
}

func (a *App) requestFrame() {
	if a == nil || a.host == nil || a.closed.Load() {
		return
	}
	if a.frameRequested.CompareAndSwap(false, true) {
		a.host.RequestFrame()
	}
}

func clampDensity(density float32) float32 {
	if !(density > 0 && density <= 8) {
		return 1
	}
	return density
}

func clampFontScale(fontScale float32) (float32, bool) {
	if math.IsNaN(float64(fontScale)) || math.IsInf(float64(fontScale), 0) || fontScale <= 0 {
		return 0, false
	}
	if fontScale < 0.5 {
		return 0.5, true
	}
	if fontScale > 4.0 {
		return 4.0, true
	}
	return fontScale, true
}

func (a *App) renderScaleLocked() float32 {
	uiScale := a.manager.DisplayScale()
	if !(uiScale > 0 && uiScale <= 8) {
		uiScale = 1
	}
	return min(a.density*uiScale, 8)
}

func (a *App) recomputeInsetsLocked() (Insets, bool) {
	if !a.hasRawInsets {
		return Insets{}, false
	}
	scale := a.renderScaleLocked()
	ins := Insets{
		Top:       a.rawInsets.Top / scale,
		Right:     a.rawInsets.Right / scale,
		Bottom:    a.rawInsets.Bottom / scale,
		Left:      a.rawInsets.Left / scale,
		IMEBottom: a.rawInsets.IMEBottom / scale,
	}
	if a.insets == ins {
		return ins, false
	}
	a.insets = ins
	return ins, true
}

func (a *App) applyInsets(ins Insets) {
	a.manager.SetSafeAreaInsets(ui.Insets{Top: ins.Top, Right: ins.Right, Bottom: ins.Bottom, Left: ins.Left})
	a.manager.SetIMEInsets(ui.Insets{Bottom: ins.IMEBottom})
	if a.options.OnInsetsChanged != nil {
		a.options.OnInsetsChanged(ins)
	}
}
