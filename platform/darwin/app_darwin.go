//go:build darwin && (amd64 || arm64)

package darwin

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/ebitengine/purego/objc"
)

// Run starts a single-window AppKit [App] loop for w and returns when the window closes.
func (w *Window) Run() error { return Run(w) }

// App owns the AppKit event loop and survives hidden or closed windows.
type App struct {
	queue       platform.AppQueue
	windows     []*Window
	running     atomic.Bool
	started     atomic.Bool
	wakePending atomic.Bool
	sleeping    atomic.Bool
	wakeMu      sync.Mutex
	wakeFn      func()
	autoQuit    bool // legacy Run(windows...)
	trayMu           sync.Mutex
	pendingTray      *TrayOptions
	statusItem       objc.ID
	trayMenu         objc.ID
	trayActions      map[int]func()
	deepLinkMu       sync.Mutex
	onDeepLink       func(string)
	pendingDeepLinks []string
}

// NewApp creates a macOS [App] owning an AppKit event loop.
func NewApp() *App { return &App{} }

// Add registers w with a. While [App.Run] is active, call Add only on the main
// AppKit UI thread (or via [App.Post]).
func (a *App) Add(w *Window) error {
	if a == nil || w == nil || w.manager == nil {
		return fmt.Errorf("darwin: nil app, window or manager")
	}
	if w.owner != nil {
		return fmt.Errorf("darwin: window is already registered")
	}
	if a.running.Load() && onMainThread() == 0 {
		return fmt.Errorf("darwin: Add must run on the AppKit UI thread (use App.Post)")
	}
	if a.queue.Quitting() {
		return fmt.Errorf("darwin: application is quitting")
	}
	for _, other := range a.windows {
		if other.manager == w.manager {
			return fmt.Errorf("darwin: windows must have distinct managers")
		}
	}
	w.owner = a
	a.windows = append(a.windows, w)
	if a.running.Load() {
		if err := w.Open(); err != nil {
			a.remove(w) // Open may already have destroyed and unregistered it.
			w.owner = nil
			return err
		}
	}
	return nil
}

func (a *App) remove(w *Window) {
	for i, existing := range a.windows {
		if existing == w {
			a.windows = append(a.windows[:i], a.windows[i+1:]...)
			return
		}
	}
}

func (a *App) wake() {
	if a == nil {
		return
	}
	a.wakeMu.Lock()
	if a.wakeFn != nil {
		a.wakeFn()
	}
	a.wakeMu.Unlock()
}

// Post schedules fn to run on the AppKit main thread and wakes the event loop.
// It is safe for concurrent use.
func (a *App) Post(fn func()) {
	if a == nil {
		return
	}
	a.queue.Post(fn)
}

// Quit requests termination of [App.Run] and wakes the AppKit event loop.
// It is safe for concurrent use.
func (a *App) Quit() {
	if a == nil {
		return
	}
	a.queue.Quit()
}

// OnDeepLink registers a callback invoked on the AppKit main thread when
// macOS delivers an incoming URL (for example via a custom URL scheme) to the
// application. Any URIs received before a handler is registered are queued and
// delivered once fn is set. Passing nil clears the handler.
func (a *App) OnDeepLink(fn func(uri string)) {
	if a == nil {
		return
	}
	a.deepLinkMu.Lock()
	a.onDeepLink = fn
	var queued []string
	if fn != nil && len(a.pendingDeepLinks) > 0 {
		queued = a.pendingDeepLinks
		a.pendingDeepLinks = nil
	}
	a.deepLinkMu.Unlock()
	if len(queued) == 0 {
		return
	}
	deliver := func() {
		for _, uri := range queued {
			fn(uri)
		}
	}
	if a.running.Load() {
		a.runOnMain(deliver)
	} else {
		deliver()
	}
}

const maxPendingDeepLinks = 64

func (a *App) dispatchDeepLink(rawURI string) {
	if a == nil {
		return
	}
	uri := strings.TrimSpace(rawURI)
	if uri == "" {
		return
	}
	a.deepLinkMu.Lock()
	fn := a.onDeepLink
	if fn == nil {
		if len(a.pendingDeepLinks) < maxPendingDeepLinks {
			a.pendingDeepLinks = append(a.pendingDeepLinks, uri)
		}
		a.deepLinkMu.Unlock()
		return
	}
	a.deepLinkMu.Unlock()
	if a.running.Load() {
		a.runOnMain(func() { fn(uri) })
	} else {
		fn(uri)
	}
}

func (a *App) runOnMain(fn func()) {
	if !a.running.Load() {
		return
	}
	if onMainThread() != 0 {
		fn()
	} else {
		a.Post(fn)
	}
}

type application struct {
	app     objc.ID
	windows map[objc.ID]*Window
	owner   *App
}

var activeApplication *application
var viewWindows = make(map[objc.ID]*Window)

// Run creates a temporary [App], registers windows, and runs the AppKit event
// loop until all windows and tray items are closed.
func Run(windows ...*Window) error {
	a := NewApp()
	a.autoQuit = true
	for _, w := range windows {
		if err := a.Add(w); err != nil {
			return err
		}
	}
	return a.Run()
}

func (a *App) needsCoreText() bool {
	for _, w := range a.windows {
		if w != nil && w.manager != nil && w.manager.FontContext() == nil {
			return true
		}
	}
	return len(a.windows) == 0
}

// Run executes the AppKit event loop on the main OS thread until [App.Quit] is
// called. Callers must pin the main goroutine with runtime.LockOSThread in init.
func (a *App) Run() error {
	if a == nil {
		return fmt.Errorf("darwin: nil app")
	}
	if !appMu.TryLock() {
		return fmt.Errorf("darwin: application is already running; use Window.Open on its UI goroutine")
	}
	defer appMu.Unlock()
	if !a.started.CompareAndSwap(false, true) {
		return fmt.Errorf("darwin: App.Run may only be called once")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := loadAppKit(); err != nil {
		return err
	}
	if onMainThread() == 0 {
		return fmt.Errorf("darwin: Run must execute on the main OS thread; call runtime.LockOSThread in main's init")
	}
	if a.needsCoreText() {
		if err := EnableCoreText(); err != nil {
			return err
		}
	}
	pool := msgSend0(clsNSAutoreleasePool, selNew)
	defer msgSend0(pool, selDrain)
	app := &application{app: class("NSApplication").Send(selector("sharedApplication")), windows: make(map[objc.ID]*Window), owner: a}
	a.trayMu.Lock()
	initialTray := a.pendingTray
	a.trayMu.Unlock()
	if initialTray != nil && len(a.windows) == 0 {
		// Tray-only startup runs as a menu-bar accessory app without a Dock icon.
		app.app.Send(selector("setActivationPolicy:"), 1)
	} else {
		app.app.Send(selector("setActivationPolicy:"), 0)
	}
	activeApplication = app
	a.running.Store(true)
	// Pre-allocate and retain a single immutable wake NSEvent so background
	// wakeups never allocate Objective-C objects or LockOSThread per call.
	wakeEvent := class("NSEvent").Send(selector("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:"),
		uint64(15), point{}, uint64(0), float64(0), uint64(0), objc.ID(0), int16(0), int64(0), int64(0))
	if wakeEvent != 0 {
		msgSend0(wakeEvent, selRetain)
	}
	a.wakeMu.Lock()
	a.wakeFn = func() {
		a.wakePending.Store(true)
		if wakeEvent != 0 && a.sleeping.CompareAndSwap(true, false) {
			msgSend2(app.app, selPostEventAtStart, uintptr(wakeEvent), 1)
		}
	}
	a.wakeMu.Unlock()
	a.queue.SetWake(a.wake)
	defer func() {
		a.queue.SetWake(nil)
		a.wakeMu.Lock()
		a.wakeFn = nil
		a.wakeMu.Unlock()
		if wakeEvent != 0 {
			msgSend0(wakeEvent, selRelease)
		}
		a.queue.Quit()
		if appDelegateID != 0 {
			app.app.Send(selector("setDelegate:"), objc.ID(0))
		}
		a.removeTrayOnMain()
		a.running.Store(false)
		for _, w := range app.windows {
			w.destroy()
		}
		activeApplication = nil
	}()
	if initialTray != nil {
		a.applyTrayOnMain(*initialTray)
	}
	for _, w := range append([]*Window(nil), a.windows...) {
		if err := w.Open(); err != nil {
			return err
		}
	}
	if appDelegateID != 0 {
		app.app.Send(selector("setDelegate:"), appDelegateID)
	}
	app.app.Send(selector("finishLaunching"))
	if len(a.windows) > 0 {
		app.app.Send(selector("activateIgnoringOtherApps:"), true)
	}
	mode := nsString("kCFRunLoopDefaultMode")
	for !a.queue.Drain() {
		if a.autoQuit && len(app.windows) == 0 && a.statusItem == 0 {
			break
		}
		iteration := msgSend0(clsNSAutoreleasePool, selNew)
		err := app.step(mode)
		msgSend0(iteration, selDrain)
		if err != nil {
			return err
		}
	}
	return nil
}

func (w *Window) canRender() bool {
	return w != nil && !w.closing.Load() && w.geomValid &&
		w.cachedBoundsW > 0 && w.cachedBoundsH > 0 &&
		w.cachedPixelW > 0 && w.cachedPixelH > 0
}

func shouldPollImmediately(w *Window) bool {
	return w.canRender() && w.width > 0 && w.height > 0 && w.manager != nil && w.manager.NeedsFrame()
}

func (a *application) step(mode objc.ID) error {
	a.owner.wakePending.Store(false)
	seconds := 1.0
	for _, w := range a.windows {
		if w.closing.Load() {
			w.destroy()
			continue
		}
		w.manager.ProcessPending()
		if !msgSendBool0(w.window, selIsVisible) || msgSendBool0(w.window, selIsMiniaturized) {
			w.geomValid = false
			continue
		}
		if !w.geomValid || w.cachedBoundsW <= 0 || w.cachedBoundsH <= 0 {
			key := msgSendBool0(w.window, selIsKeyWindow)
			if w.wasKey && !key {
				w.cancelMarked()
				w.manager.CancelPointerCapture()
			}
			w.wasKey = key
			bounds := msgSendRect0(w.view, selBounds)
			backing := msgSendRect1(w.view, selConvertToBacking, bounds)
			scale := float32(msgSendFloat0(w.window, selBackingScale))
			if !(scale > 0 && scale <= 8) {
				scale = 1
			}
			w.cachedBoundsW = int(math.Ceil(bounds.Size.W))
			w.cachedBoundsH = int(math.Ceil(bounds.Size.H))
			w.cachedPixelW = int(math.Round(backing.Size.W))
			w.cachedPixelH = int(math.Round(backing.Size.H))
			w.cachedScale = scale
			w.geomValid = w.cachedBoundsW > 0 && w.cachedBoundsH > 0 && w.cachedPixelW > 0 && w.cachedPixelH > 0
		}
		if !w.canRender() {
			continue
		}
		w.syncInputFocus()
		scale := w.cachedScale
		w.manager.SetBackingScale(scale)
		uiScale := w.uiScale()
		width := platform.LogicalSize(w.cachedBoundsW, uiScale)
		height := platform.LogicalSize(w.cachedBoundsH, uiScale)
		pixelWidth, pixelHeight := w.cachedPixelW, w.cachedPixelH
		renderScale := min(scale*uiScale, 8)
		if width > 0 && height > 0 && pixelWidth > 0 && pixelHeight > 0 &&
			(w.manager.NeedsFrame() || width != w.width || height != w.height || pixelWidth != w.pixelWidth || pixelHeight != w.pixelHeight) {
			paintPool := msgSend0(clsNSAutoreleasePool, selNew)
			err := w.paint(width, height, pixelWidth, pixelHeight, renderScale)
			msgSend0(paintPool, selDrain)
			if err != nil {
				return err
			}
		}
		if next, scheduled := w.manager.NextFrameDeadline(); width > 0 && height > 0 && scheduled {
			if delay := time.Until(next).Seconds(); delay < seconds {
				seconds = max(0.001, delay)
			}
		}
	}
	for _, w := range a.windows {
		w.manager.ProcessPending()
		if shouldPollImmediately(w) {
			seconds = 0
			break
		}
	}
	var event objc.ID
	if seconds > 0 {
		a.owner.sleeping.Store(true)
		if a.owner.wakePending.Swap(false) || a.owner.queue.HasPending() {
			a.owner.sleeping.Store(false)
			seconds = 0
		}
	}
	if seconds > 0 {
		date := msgSendFloat1(clsNSDate, selDateWithInterval, seconds)
		event = msgSend4(a.app, selNextEvent, ^uintptr(0), uintptr(date), uintptr(mode), 1)
		a.owner.sleeping.Store(false)
		a.owner.wakePending.Store(false)
	} else {
		event = msgSend4(a.app, selNextEvent, ^uintptr(0), 0, uintptr(mode), 1)
	}
	if event == 0 {
		return nil
	}
	for event != 0 {
		typ := msgSendUint0(event, selEventType)
		if typ != 15 { // 15 is App.Post's application-defined wake event.
			id := msgSend0(event, selEventWindow)
			w := a.windows[id]
			handled := false
			if w != nil {
				boundsH := w.cachedBoundsH
				if boundsH <= 0 {
					boundsH = w.height
				}
				if typ == 10 || typ == 11 || typ == 12 {
					w.event(event, boundsH)
					handled = true
				} else {
					switch typ {
					case 1, 2, 3, 4, 5, 6, 7, 9, 22, 25, 26, 27:
						p := msgSendPoint0(event, selLocationInWindow)
						if p.Y >= 0 && p.Y <= float64(boundsH) || typ == 2 || typ == 4 || typ == 6 || typ == 7 || typ == 9 || typ == 26 || typ == 27 {
							w.event(event, boundsH)
							if typ == 22 || typ == 5 || typ == 6 || typ == 7 {
								handled = true
							}
						}
					}
				}
			}
			if !handled {
				msgSend1(a.app, selSendEvent, uintptr(event))
			}
		}
		// Drain any other queued events before rendering the next frame.
		event = msgSend4(a.app, selNextEvent, ^uintptr(0), 0, uintptr(mode), 1)
	}
	return nil
}
