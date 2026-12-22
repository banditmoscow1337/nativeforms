package android

import (
	"errors"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
)

// Bridge exposes the flat Kotlin -> Go entry points for gomobile bind.
type Bridge struct {
	app *App
}

// NewBridge wraps app in a [Bridge] suitable for forwarding from Kotlin.
func NewBridge(app *App) *Bridge {
	return &Bridge{app: app}
}

// OnSurfaceCreated attaches a native ANativeWindow pointer obtained from
// android.view.Surface and schedules the first frame.
func (b *Bridge) OnSurfaceCreated(windowPtr int64, width, height int32, density float32) {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return
	}
	a := b.app
	d := clampDensity(density)

	a.mu.Lock()
	oldWin := a.windowPtr
	r := a.renderer
	a.windowPtr = uintptr(windowPtr)
	a.density = d
	a.pixelWidth = int(width)
	a.pixelHeight = int(height)
	a.surfaceReady = width > 0 && height > 0
	a.lastFrameNanos = 0
	fireReady := !a.readyFired
	a.readyFired = true
	ins, insetsChanged := a.recomputeInsetsLocked()
	a.mu.Unlock()

	if oldWin != 0 && oldWin != uintptr(windowPtr) {
		if gpu, ok := r.(gpuBackend); ok {
			gpu.DetachSurface()
		}
		if a.presenter != nil {
			a.presenter.release(oldWin)
		}
		a.mu.Lock()
		a.surfaceAttached = false
		a.mu.Unlock()
	}
	if gpu, ok := r.(gpuBackend); ok && windowPtr != 0 && width > 0 && height > 0 {
		if err := gpu.AttachSurface(uintptr(windowPtr), int(width), int(height)); err != nil {
			a.failoverToSoftware(gpu, err)
		} else {
			a.mu.Lock()
			a.surfaceAttached = true
			a.mu.Unlock()
		}
	}
	a.manager.SetBackingScale(d)
	if insetsChanged {
		a.applyInsets(ins)
	}
	a.manager.InvalidateLayout()
	if fireReady && a.options.OnReady != nil {
		a.options.OnReady(a)
	}
	a.requestFrame()
}

// OnSurfaceChanged updates the physical surface dimensions and display density.
func (b *Bridge) OnSurfaceChanged(width, height int32, density float32) {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return
	}
	a := b.app
	d := clampDensity(density)

	a.mu.Lock()
	a.pixelWidth = int(width)
	a.pixelHeight = int(height)
	a.density = d
	a.surfaceReady = width > 0 && height > 0
	win := a.windowPtr
	attached := a.surfaceAttached
	r := a.renderer
	ins, insetsChanged := a.recomputeInsetsLocked()
	a.mu.Unlock()

	if gpu, ok := r.(gpuBackend); ok && width > 0 && height > 0 {
		if !attached && win != 0 {
			if err := gpu.AttachSurface(win, int(width), int(height)); err != nil {
				a.failoverToSoftware(gpu, err)
			} else {
				a.mu.Lock()
				a.surfaceAttached = true
				a.mu.Unlock()
			}
		} else {
			gpu.SetDrawableSize(int(width), int(height))
		}
	}
	a.manager.SetBackingScale(d)
	if insetsChanged {
		a.applyInsets(ins)
	}
	a.manager.InvalidateLayout()
	a.requestFrame()
}

// OnSurfaceDestroyed detaches and releases the ANativeWindow while keeping the
// core.Manager and widget tree alive across backgrounding or rotation.
func (b *Bridge) OnSurfaceDestroyed() {
	if b == nil || b.app == nil {
		return
	}
	a := b.app
	a.mu.Lock()
	win := a.windowPtr
	r := a.renderer
	a.windowPtr = 0
	a.surfaceReady = false
	a.surfaceAttached = false
	a.framebuffer = nil
	a.pointerActive = false
	a.composing = false
	a.composingText = ""
	a.mu.Unlock()

	a.manager.CancelPointerCapture()
	if gpu, ok := r.(gpuBackend); ok {
		gpu.DetachSurface()
	}
	if win != 0 && a.presenter != nil {
		a.presenter.release(win)
	}
}

// OnConfigurationChanged updates the UI theme (Android uiMode night/day) and
// display scale (Android Configuration.fontScale).
func (b *Bridge) OnConfigurationChanged(darkMode bool, fontScale float32) {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return
	}
	a := b.app

	a.mu.Lock()
	themeChanged := !a.darkModeSet || a.darkMode != darkMode
	a.darkMode = darkMode
	a.darkModeSet = true

	var scaleChanged bool
	var effectiveScale float32
	if fs, ok := clampFontScale(fontScale); ok && fs != a.fontScale {
		a.fontScale = fs
		effectiveScale = min(a.baseScale*fs, 8)
		scaleChanged = true
	}
	appliedFontScale := a.fontScale
	a.mu.Unlock()

	if scaleChanged {
		a.manager.SetDisplayScale(effectiveScale)
		a.mu.Lock()
		ins, insetsChanged := a.recomputeInsetsLocked()
		a.mu.Unlock()
		if insetsChanged {
			a.applyInsets(ins)
		}
		a.manager.InvalidateLayout()
		if a.options.OnFontScaleChanged != nil {
			a.options.OnFontScaleChanged(appliedFontScale)
		}
	}
	if themeChanged {
		if a.options.OnThemeChanged != nil {
			a.options.OnThemeChanged(darkMode)
		} else {
			prev := a.manager.Theme()
			var next ui.Theme
			switch {
			case prev.IsMobile() && darkMode:
				next = ui.MobileTheme()
			case prev.IsMobile():
				next = ui.MobileLightTheme()
			case darkMode:
				next = ui.DefaultTheme()
			default:
				next = ui.LightTheme()
			}
			if prev.FontSize > 0 {
				next.FontSize = prev.FontSize
			}
			if prev.ControlHeight > 0 {
				next.ControlHeight = prev.ControlHeight
			}
			if prev.Padding > 0 {
				next.Padding = prev.Padding
			}
			next.CornerRadius = prev.CornerRadius
			a.manager.SetTheme(next)
		}
	}
	if scaleChanged || themeChanged {
		a.requestFrame()
	}
}

// OnFrame runs one vsync step from Choreographer.FrameCallback.
// It returns true if another vsync callback should be scheduled.
func (b *Bridge) OnFrame(nowNanos int64) bool {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return false
	}
	a := b.app
	a.frameRequested.Store(false)

	if a.queue.Drain() {
		return false
	}
	a.manager.ProcessPending()

	a.mu.Lock()
	if !a.surfaceReady || a.pixelWidth <= 0 || a.pixelHeight <= 0 || a.renderer == nil {
		a.mu.Unlock()
		return false
	}
	pw, ph := a.pixelWidth, a.pixelHeight
	if pw > 16384 || ph > 16384 || int64(pw)*int64(ph) > 64*1024*1024 {
		a.mu.Unlock()
		return false
	}
	renderScale := a.renderScaleLocked()
	lw := platform.LogicalSize(pw, renderScale)
	lh := platform.LogicalSize(ph, renderScale)
	sizeChanged := lw != a.logicalWidth || lh != a.logicalHeight
	a.logicalWidth, a.logicalHeight = lw, lh

	var dt float64
	if a.lastFrameNanos > 0 && nowNanos > a.lastFrameNanos {
		dt = float64(nowNanos-a.lastFrameNanos) / 1e9
		if dt > 0.1 {
			dt = 0.1
		}
	}
	a.lastFrameNanos = nowNanos
	win := a.windowPtr
	renderer := a.renderer
	fallbackReason := a.fallbackReason
	a.mu.Unlock()

	if sizeChanged {
		a.manager.InvalidateLayout()
	}

	if a.manager.NeedsFrame() || sizeChanged {
		a.manager.BeginFrame(lw, lh, dt)
		trace := a.manager.FrameTrace()
		frame := a.manager.Frame()

		if gpu, ok := renderer.(gpuBackend); ok {
			gpu.SetDrawableSize(pw, ph)
			rasterStart := trace.Start()
			err := gpu.RenderAtScale(frame, nil, renderScale)
			trace.Record(ui.PhaseRaster, rasterStart)
			if err == nil {
				trace.RecordRenderStats(gpu.RenderStats())
				trace.RecordDamage(pw, ph)
				trace.Finish(gpu.BackendName(), fallbackReason)
			} else if sw := a.failoverToSoftware(gpu, err); sw != nil {
				fb := a.ensureFramebuffer(pw, ph)
				swStart := trace.Start()
				swErr := sw.RenderAtScale(frame, fb, renderScale)
				trace.Record(ui.PhaseRaster, swStart)
				if swErr == nil && win != 0 && a.presenter != nil {
					presentStart := trace.Start()
					_ = a.presenter.present(win, fb)
					trace.Record(ui.PhasePresent, presentStart)
				}
				trace.RecordDamage(pw, ph)
				trace.Finish("software/android", err.Error())
			}
		} else {
			fb := a.ensureFramebuffer(pw, ph)
			rasterStart := trace.Start()
			err := renderer.RenderAtScale(frame, fb, renderScale)
			trace.Record(ui.PhaseRaster, rasterStart)
			if err == nil && win != 0 && a.presenter != nil {
				presentStart := trace.Start()
				_ = a.presenter.present(win, fb)
				trace.Record(ui.PhasePresent, presentStart)
			}
			trace.RecordDamage(pw, ph)
			trace.Finish("software/android", fallbackReason)
		}
	}

	a.syncInputMethod()

	if a.queue.HasPending() || a.manager.NeedsFrame() {
		return true
	}
	_, scheduled := a.manager.NextFrameDeadline()
	return scheduled
}

// OnTouch delivers a touch pointer event in physical surface pixels.
func (b *Bridge) OnTouch(action, pointerID int32, x, y float32) {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return
	}
	a := b.app
	a.mu.Lock()
	scale := a.renderScaleLocked()
	switch action {
	case ActionDown:
		if a.pointerActive && a.activePointerID != pointerID {
			a.mu.Unlock()
			return
		}
		a.pointerActive = true
		a.activePointerID = pointerID
	case ActionMove, ActionUp, ActionCancel:
		if a.pointerActive && a.activePointerID != pointerID {
			a.mu.Unlock()
			return
		}
		if action == ActionUp || action == ActionCancel {
			a.pointerActive = false
		}
	default:
		a.mu.Unlock()
		return
	}
	a.mu.Unlock()

	lx, ly := x/scale, y/scale
	switch action {
	case ActionDown:
		a.manager.HandleEvent(ui.Event{Type: ui.PointerMove, PointerKind: ui.PointerTouch, PointerID: pointerID, X: lx, Y: ly})
		a.manager.HandleEvent(ui.Event{Type: ui.PointerDown, Button: ui.MouseLeft, PointerKind: ui.PointerTouch, PointerID: pointerID, X: lx, Y: ly})
	case ActionMove:
		a.manager.HandleEvent(ui.Event{Type: ui.PointerMove, PointerKind: ui.PointerTouch, PointerID: pointerID, X: lx, Y: ly})
	case ActionUp:
		a.manager.HandleEvent(ui.Event{Type: ui.PointerUp, Button: ui.MouseLeft, PointerKind: ui.PointerTouch, PointerID: pointerID, X: lx, Y: ly})
	case ActionCancel:
		a.manager.HandleEvent(ui.Event{Type: ui.PointerCancel, PointerKind: ui.PointerTouch, PointerID: pointerID, X: lx, Y: ly})
	}
	a.syncInputMethod()
	a.requestFrame()
}

// OnInsetsChanged updates system bar, display cutout, and IME insets (physical pixels).
func (b *Bridge) OnInsetsChanged(top, right, bottom, left, imeBottom float32) {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return
	}
	a := b.app
	a.mu.Lock()
	a.rawInsets = Insets{
		Top:       top,
		Right:     right,
		Bottom:    bottom,
		Left:      left,
		IMEBottom: imeBottom,
	}
	a.hasRawInsets = true
	ins, changed := a.recomputeInsetsLocked()
	a.mu.Unlock()

	if changed {
		a.applyInsets(ins)
		a.requestFrame()
	}
}

// OnKeyEvent delivers a hardware keyboard key press or release from Android
// View.onKeyDown / View.onKeyUp (action matching [KeyActionDown] or
// [KeyActionUp]). Printable key presses without Ctrl, Alt, or Super also
// emit a [core.TextInput] event when the key-down event is not consumed by
// a shortcut or navigation handler.
func (b *Bridge) OnKeyEvent(action, keyCode, metaState, unicodeChar int32, repeat bool) bool {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return false
	}
	if action != KeyActionDown && action != KeyActionUp {
		return false
	}
	a := b.app
	key := translateKeyCode(keyCode)
	mods := translateModifiers(metaState)
	printable := action == KeyActionDown && isPrintableUnicode(unicodeChar)
	if key == ui.KeyUnknown && !printable {
		return false
	}

	handled := false
	if action == KeyActionDown {
		if key != ui.KeyUnknown {
			handled = a.manager.HandleEvent(ui.Event{
				Type:   ui.KeyDown,
				Key:    key,
				Mods:   mods,
				Repeat: repeat,
			})
		}
		if !handled && mods&(ui.ModControl|ui.ModAlt|ui.ModSuper) == 0 && printable {
			handled = a.manager.HandleEvent(ui.Event{
				Type: ui.TextInput,
				Rune: rune(unicodeChar),
				Mods: mods,
			})
		}
	} else if key != ui.KeyUnknown {
		handled = a.manager.HandleEvent(ui.Event{
			Type: ui.KeyUp,
			Key:  key,
			Mods: mods,
		})
	}
	a.syncInputMethod()
	a.requestFrame()
	return handled
}

// OnBackPressed handles Android back navigation. It routes KeyBack through
// core.Manager (closing the top popup, open drawer, or active NavStack route)
// and falls back to Options.OnBackPressed.
func (b *Bridge) OnBackPressed() bool {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return false
	}
	a := b.app
	if a.manager.HandleEvent(ui.Event{Type: ui.KeyDown, Key: ui.KeyBack}) {
		a.syncInputMethod()
		a.requestFrame()
		return true
	}
	if a.options.OnBackPressed != nil && a.options.OnBackPressed() {
		a.syncInputMethod()
		a.requestFrame()
		return true
	}
	return false
}

// OnFileDialogResult completes a pending [App.OpenFile], [App.OpenFolder], or
// [App.SaveFile] call initiated via [HostCallbacks.OpenFileDialog].
func (b *Bridge) OnFileDialogResult(requestID int32, path, errMsg string) {
	if b == nil || b.app == nil {
		return
	}
	a := b.app
	a.dialogMu.Lock()
	ch := a.dialogWaiter[requestID]
	delete(a.dialogWaiter, requestID)
	a.dialogMu.Unlock()
	if ch == nil {
		return
	}
	var err error
	if errMsg != "" {
		err = errors.New(errMsg)
	}
	ch <- fileDialogResult{path: path, err: err}
}

// OnDeepLink delivers an incoming Android deep-link URI (for example from
// Activity.onCreate or Activity.onNewIntent) to [Options.OnDeepLink].
func (b *Bridge) OnDeepLink(uri string) {
	if b == nil || b.app == nil || b.app.closed.Load() || uri == "" {
		return
	}
	a := b.app
	if a.options.OnDeepLink != nil {
		a.options.OnDeepLink(uri)
		a.requestFrame()
	}
}

// OnLifecycle delivers an Android Activity lifecycle or timezone transition
// matching [LifecycleResumed], [LifecyclePaused], or [LifecycleTimeZoneChanged].
func (b *Bridge) OnLifecycle(state int32) {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return
	}
	s := LifecycleState(state)
	switch s {
	case LifecycleResumed, LifecyclePaused, LifecycleTimeZoneChanged:
	default:
		return
	}
	a := b.app
	if a.options.OnLifecycle != nil {
		a.options.OnLifecycle(s)
	}
	if s == LifecycleResumed || s == LifecycleTimeZoneChanged {
		a.requestFrame()
	}
}
