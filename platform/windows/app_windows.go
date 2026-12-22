//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/platform"
)

// TrayOptions configures the Windows system tray icon and context menu.
type TrayOptions = platform.TrayOptions

// App owns the Win32 message queue, independent of its windows.
type App struct {
	queue        platform.AppQueue
	windows      []*Window // UI goroutine only after Run begins
	running      atomic.Bool
	started      atomic.Bool
	wakePending  atomic.Bool
	threadID     atomic.Uint32
	autoQuit     bool // legacy Window.Run
	runErr       error
	trayMu       sync.Mutex
	tray         *TrayOptions
	trayAdded    bool
	trayHWND     uintptr
	trayHostHWND uintptr
	trayIcon      uintptr
	deepLinks     platform.DeepLinkQueue
	themeMu       sync.Mutex
	themeHandler  func(bool)
	darkMode      atomic.Bool
	darkModeKnown atomic.Bool

	// Heap-allocated Win32 message & tray structs so stack moves never
	// invalidate pointers passed to Win32 syscalls.
	msg        message
	nid        notifyIconData
	trayIdent  notifyIconIdentifier
	trayRect   rect
	trayCursor point
	iconInfo   iconInfo
	iconBMI    bitmapInfo
}

var (
	appMu            sync.Mutex
	trayAppsMu       sync.RWMutex
	trayAppsByHandle = make(map[uintptr]*App)
)

// NewApp creates a Windows [App] owning a Win32 message loop.
func NewApp() *App { return &App{} }

// Add registers a window. While Run is active call Add only on its UI thread.
func (a *App) Add(w *Window) error {
	if a == nil || w == nil || w.manager == nil {
		return fmt.Errorf("windows: nil app, window or manager")
	}
	if a.running.Load() && uint32(call(win.getCurrentThreadId)) != a.threadID.Load() {
		return fmt.Errorf("windows: Add must run on the App UI thread (use App.Post)")
	}
	if a.queue.Quitting() {
		return fmt.Errorf("windows: application is quitting")
	}
	if w.app != nil {
		return fmt.Errorf("windows: window is already registered")
	}
	for _, other := range a.windows {
		if other.manager == w.manager {
			return fmt.Errorf("windows: windows must have distinct managers")
		}
	}
	w.app = a
	a.windows = append(a.windows, w)
	if a.running.Load() {
		if err := w.open(); err != nil {
			a.remove(w)
			w.app = nil
			return err
		}
		a.syncTray()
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

func (a *App) closed(w *Window) {
	a.remove(w)
	if w.err != nil && a.runErr == nil {
		a.runErr = w.err
		a.Quit()
	}
	a.trayMu.Lock()
	hasTray := a.tray != nil
	a.trayMu.Unlock()
	if hasTray && a.trayAdded && len(a.windows) > 0 {
		// Rebind the tray icon to a remaining window if the previous owner closed.
		a.syncTray()
	}
	if a.autoQuit && len(a.windows) == 0 && !hasTray {
		a.Quit()
	}
}

// Post schedules fn to run on the Win32 UI thread and wakes the message loop.
// It is safe for concurrent use.
func (a *App) Post(fn func()) { a.queue.Post(fn) }

// Quit requests termination of [App.Run] and wakes the Win32 message loop.
// It is safe for concurrent use.
func (a *App) Quit() { a.queue.Quit() }

// OnDeepLink registers a callback invoked on the Win32 UI thread when the
// application receives an incoming deep-link URI. Any URIs received before a
// handler is registered are queued and delivered once fn is set. Passing nil
// clears the handler.
func (a *App) OnDeepLink(fn func(uri string)) {
	if a == nil {
		return
	}
	var run func(func())
	if a.running.Load() {
		run = a.runOnUI
	}
	a.deepLinks.SetHandler(fn, run)
}

func (a *App) dispatchDeepLink(rawURI string) {
	if a == nil {
		return
	}
	var run func(func())
	if a.running.Load() {
		run = a.runOnUI
	}
	a.deepLinks.Dispatch(rawURI, run)
}

func (a *App) runOnUI(fn func()) {
	if a == nil || fn == nil || !a.running.Load() {
		return
	}
	if uint32(call(win.getCurrentThreadId)) == a.threadID.Load() {
		busy := false
		for _, w := range a.windows {
			if w.painting || w.inEvent {
				busy = true
				break
			}
		}
		if !busy {
			fn()
			return
		}
	}
	a.Post(fn)
}

func (a *App) wake() {
	if !a.wakePending.CompareAndSwap(false, true) {
		return
	}
	for _, w := range a.windows {
		if h := w.hwnd.Load(); h != 0 {
			if call(win.postMessage, h, wmAppWake, 0, 0) != 0 {
				return
			}
		}
	}
	if h := a.trayHostHWND; h != 0 {
		if call(win.postMessage, h, wmAppWake, 0, 0) != 0 {
			return
		}
	}
	if tid := a.threadID.Load(); tid != 0 {
		call(win.postThreadMessage, uintptr(tid), wmAppWake, 0, 0)
	}
}

func (a *App) needsDirectWrite() bool {
	for _, w := range a.windows {
		if w != nil && w.manager != nil && w.manager.FontContext() == nil {
			return true
		}
	}
	return len(a.windows) == 0
}

// Run locks the calling goroutine to an OS thread, opens registered windows,
// and runs the Win32 message loop until [App.Quit] is called.
func (a *App) Run() error {
	if a == nil {
		return fmt.Errorf("windows: nil app")
	}
	if !appMu.TryLock() {
		return fmt.Errorf("windows: an application is already running")
	}
	defer appMu.Unlock()
	if !a.started.CompareAndSwap(false, true) {
		return fmt.Errorf("windows: App.Run may only be called once")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	apiOnce.Do(func() { apiError = load() })
	if apiError != nil {
		return apiError
	}
	classOnce.Do(registerWindowClass)
	if classError != nil {
		return classError
	}
	if a.needsDirectWrite() {
		// Best-effort: if dwrite.dll is unavailable (e.g. stripped headless
		// environment), windows fall back to pure-Go shaping + LoadSystemFonts.
		_ = EnableDirectWrite()
	}
	// PeekMessage creates a queue even if the app starts without a window.
	_, _, _ = syscall.SyscallN(win.peekMessage, uintptr(unsafe.Pointer(&a.msg)), 0, 0, 0, 0)
	a.threadID.Store(uint32(call(win.getCurrentThreadId)))
	a.running.Store(true)
	a.queue.SetWake(a.wake)
	defer func() {
		a.RemoveTray()
		a.syncTray()
		a.destroyTrayHostHWND()
		a.queue.SetWake(nil)
		a.queue.Quit()
		for len(a.windows) > 0 {
			w := a.windows[0]
			if h := w.hwnd.Load(); h != 0 {
				call(win.destroyWindow, h)
			} else {
				a.remove(w)
			}
		}
		a.running.Store(false)
		a.threadID.Store(0)
		a.wakePending.Store(false)
	}()
	for _, w := range append([]*Window(nil), a.windows...) {
		if err := w.open(); err != nil {
			return err
		}
	}
	a.darkMode.Store(querySystemDarkMode())
	a.darkModeKnown.Store(true)
	a.ensureTrayHostHWND()
	a.syncTray()
	a.dispatchLaunchArgs(os.Args[1:])
	for !a.queue.Drain() {
		for _, w := range a.windows {
			w.manager.ProcessPending()
			if w.manager.NeedsFrame() {
				w.invalidate()
			}
		}
		if a.queue.Drain() {
			break
		}
		result, _, _ := syscall.SyscallN(win.getMessage, uintptr(unsafe.Pointer(&a.msg)), 0, 0, 0)
		keep(a)
		if int32(result) == -1 {
			return fmt.Errorf("windows: GetMessageW failed")
		}
		if result == 0 {
			break
		}
		if a.msg.Message == wmAppWake {
			a.wakePending.Store(false)
		}
		if a.msg.HWND != 0 {
			_, _, _ = syscall.SyscallN(win.translateMessage, uintptr(unsafe.Pointer(&a.msg)))
			_, _, _ = syscall.SyscallN(win.dispatchMessage, uintptr(unsafe.Pointer(&a.msg)))
			keep(a)
		}
		// Coalesce queued input/wake bursts before the next frame paint.
		for i := 0; i < 64 && !a.queue.Quitting(); i++ {
			if r, _, _ := syscall.SyscallN(win.peekMessage, uintptr(unsafe.Pointer(&a.msg)), 0, 0, 0, pmRemove); r == 0 {
				break
			}
			keep(a)
			if a.msg.Message == 0x0012 { // WM_QUIT
				a.Quit()
				break
			}
			if a.msg.Message == wmAppWake {
				a.wakePending.Store(false)
			}
			if a.msg.HWND != 0 {
				_, _, _ = syscall.SyscallN(win.translateMessage, uintptr(unsafe.Pointer(&a.msg)))
				_, _, _ = syscall.SyscallN(win.dispatchMessage, uintptr(unsafe.Pointer(&a.msg)))
				keep(a)
			}
		}
	}
	return a.runErr
}
