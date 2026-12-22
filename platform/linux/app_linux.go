//go:build linux

package linux

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
)

// TrayOptions configures the Linux StatusNotifierItem system tray icon and menu.
type TrayOptions = platform.TrayOptions

type appWindow interface {
	appStart() error
	appStep(bool) (time.Time, error)
	appStop()
	appClosed() bool
	appFD() (int, error)
	appManager() *ui.Manager
	appOwner() *App
	appSetApp(*App)
}

// App multiplexes all X11 and Wayland connections on one locked UI thread.
// A pipe wakes the selector for App.Post, Manager.Post, Close and Quit.
type App struct {
	queue    platform.AppQueue
	windows  []appWindow
	running  atomic.Bool
	started  atomic.Bool
	threadID atomic.Int32
	wakeMu   sync.Mutex
	wakeFD   int
	autoQuit bool // legacy Window.Run
	runErr   error
	trayMu       sync.Mutex
	tray         *TrayOptions
	trayHost     *linuxTray
	deepLinks    platform.DeepLinkQueue
	deepLinkMu    sync.Mutex
	deepLinkHost  *linuxDeepLinkHost
	themeMu       sync.Mutex
	themeHandler  func(bool)
	darkMode      atomic.Bool
	darkModeKnown atomic.Bool
	themeMonitor  *linuxThemeMonitor
}

var appMu sync.Mutex

// NewApp creates a Linux [App] multiplexing X11 and Wayland windows on one UI thread.
func NewApp() *App { return &App{wakeFD: -1} }

// SetTray installs or updates the Linux StatusNotifierItem tray icon and DBusMenu.
func (a *App) SetTray(options TrayOptions) error {
	if a == nil {
		return fmt.Errorf("linux: nil app")
	}
	copied := options
	copied.Menu = append([]ui.MenuItem(nil), options.Menu...)
	a.trayMu.Lock()
	host := a.trayHost
	a.trayMu.Unlock()
	if host != nil {
		host.update(copied)
		a.trayMu.Lock()
		a.tray = &copied
		a.trayMu.Unlock()
		return nil
	}
	newHost, err := startLinuxTray(a, copied)
	if err != nil {
		return err
	}
	a.trayMu.Lock()
	if a.trayHost != nil {
		old := a.trayHost
		a.trayHost = newHost
		a.tray = &copied
		a.trayMu.Unlock()
		old.close()
	} else {
		a.trayHost = newHost
		a.tray = &copied
		a.trayMu.Unlock()
	}
	a.wake()
	return nil
}

// RemoveTray unregisters the Linux StatusNotifierItem tray host.
func (a *App) RemoveTray() {
	if a == nil {
		return
	}
	a.trayMu.Lock()
	host := a.trayHost
	a.trayHost = nil
	a.tray = nil
	a.trayMu.Unlock()
	if host != nil {
		host.close()
	}
	a.wake()
}

// TrayAnchor returns false on Linux where StatusNotifierItem does not expose icon geometry.
func (a *App) TrayAnchor() (ui.Rect, bool) { return ui.Rect{}, false }

// SetTrayTitle updates the tray title when a tray item is active.
func (a *App) SetTrayTitle(title string) {
	if a == nil {
		return
	}
	a.trayMu.Lock()
	host := a.trayHost
	var updated TrayOptions
	hasTray := a.tray != nil
	if hasTray {
		a.tray.Title = title
		updated = *a.tray
	}
	a.trayMu.Unlock()
	if hasTray && host != nil {
		host.update(updated)
	}
}

// OnDeepLink registers a callback invoked on the Linux UI thread when the
// application receives an incoming deep-link URI. Any URIs received before a
// handler is registered are queued and delivered once fn is set. Passing nil
// clears the handler.
func (a *App) OnDeepLink(fn func(uri string)) {
	if a == nil {
		return
	}
	var run func(func())
	if a.running.Load() {
		run = a.Post
	}
	a.deepLinks.SetHandler(fn, run)
}

func (a *App) dispatchDeepLink(rawURI string) {
	if a == nil {
		return
	}
	var run func(func())
	if a.running.Load() {
		run = a.Post
	}
	a.deepLinks.Dispatch(rawURI, run)
}

// Tray returns the currently configured [TrayOptions] and whether a tray item is active.
func (a *App) Tray() (TrayOptions, bool) {
	if a == nil {
		return TrayOptions{}, false
	}
	a.trayMu.Lock()
	defer a.trayMu.Unlock()
	if a.tray == nil {
		return TrayOptions{}, false
	}
	return *a.tray, true
}

// Add accepts an X11Window or WaylandWindow. Call it before Run or on the UI
// thread inside App.Post; distinct windows must have distinct managers.
func (a *App) Add(window any) error {
	if a == nil {
		return fmt.Errorf("linux: nil app")
	}
	w, ok := window.(appWindow)
	if !ok || window == (*X11Window)(nil) || window == (*WaylandWindow)(nil) || w.appManager() == nil {
		return fmt.Errorf("linux: expected a non-nil X11Window or WaylandWindow")
	}
	if w.appOwner() != nil || w.appClosed() {
		return fmt.Errorf("linux: window is already registered or closed")
	}
	if a.running.Load() && int32(syscall.Gettid()) != a.threadID.Load() {
		return fmt.Errorf("linux: Add must run on the App UI thread (use App.Post)")
	}
	if a.queue.Quitting() {
		return fmt.Errorf("linux: application is quitting")
	}
	for _, other := range a.windows {
		if other == w || other.appManager() == w.appManager() {
			return fmt.Errorf("linux: window already registered or manager shared")
		}
	}
	w.appSetApp(a)
	a.windows = append(a.windows, w)
	if a.running.Load() {
		if err := w.appStart(); err != nil {
			w.appStop()
			a.remove(w)
			w.appSetApp(nil)
			return err
		}
	}
	a.wake()
	return nil
}

func (a *App) remove(w appWindow) {
	for i, other := range a.windows {
		if other == w {
			a.windows = append(a.windows[:i], a.windows[i+1:]...)
			return
		}
	}
}

func (a *App) wake() {
	a.wakeMu.Lock()
	if a.wakeFD >= 0 {
		_, _ = syscall.Write(a.wakeFD, []byte{1}) // EAGAIN means a wake is pending.
	}
	a.wakeMu.Unlock()
}

// Post schedules fn to run on the Linux UI thread and wakes the epoll loop.
// It is safe for concurrent use.
func (a *App) Post(fn func()) { a.queue.Post(fn) }

// Quit requests termination of [App.Run] and wakes the epoll loop.
// It is safe for concurrent use.
func (a *App) Quit() { a.queue.Quit() }

func (a *App) fail(err error) {
	if a.runErr == nil {
		a.runErr = err
	}
	a.Quit()
}

// Run locks the calling goroutine to an OS thread, starts registered windows,
// and runs the epoll event loop until [App.Quit] is called.
func (a *App) Run() error {
	if a == nil {
		return fmt.Errorf("linux: nil app")
	}
	if !appMu.TryLock() {
		return fmt.Errorf("linux: an application is already running")
	}
	defer appMu.Unlock()
	if !a.started.CompareAndSwap(false, true) {
		return fmt.Errorf("linux: App.Run may only be called once")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var pipe [2]int
	if err := syscall.Pipe2(pipe[:], syscall.O_NONBLOCK|syscall.O_CLOEXEC); err != nil {
		return err
	}
	a.wakeMu.Lock()
	a.wakeFD = pipe[1]
	a.wakeMu.Unlock()
	a.threadID.Store(int32(syscall.Gettid()))
	a.running.Store(true)
	a.queue.SetWake(a.wake)
	defer func() {
		a.stopThemeMonitor()
		a.stopDeepLinkHost()
		a.RemoveTray()
		a.queue.SetWake(nil)
		a.queue.Quit()
		for _, w := range a.windows {
			w.appStop()
		}
		a.running.Store(false)
		a.threadID.Store(0)
		a.wakeMu.Lock()
		a.wakeFD = -1
		_ = syscall.Close(pipe[1])
		a.wakeMu.Unlock()
		_ = syscall.Close(pipe[0])
	}()
	for _, w := range append([]appWindow(nil), a.windows...) {
		if err := w.appStart(); err != nil {
			return err
		}
	}
	a.startThemeMonitor()
	a.startDeepLinkHost()
	a.dispatchLaunchArgs(os.Args[1:])
	epfd, err := syscall.EpollCreate1(syscall.EPOLL_CLOEXEC)
	if err != nil {
		return err
	}
	defer syscall.Close(epfd)
	if err := syscall.EpollCtl(epfd, syscall.EPOLL_CTL_ADD, pipe[0], &syscall.EpollEvent{
		Events: syscall.EPOLLIN,
		Fd:     int32(pipe[0]),
	}); err != nil {
		return err
	}
	ready := make(map[appWindow]bool, 8)
	windowToFD := make(map[appWindow]int, 8)
	fdToWindow := make(map[int]appWindow, 8)
	iterWindows := make([]appWindow, 0, 8)
	var events [64]syscall.EpollEvent
	untrack := func(w appWindow) {
		if fd, ok := windowToFD[w]; ok {
			_ = syscall.EpollCtl(epfd, syscall.EPOLL_CTL_DEL, fd, nil)
			delete(windowToFD, w)
			delete(fdToWindow, fd)
		}
	}
	for !a.queue.Drain() {
		deadline := time.Now().Add(50 * time.Millisecond)
		iterWindows = append(iterWindows[:0], a.windows...)
		for _, w := range iterWindows {
			if w.appClosed() {
				untrack(w)
				w.appStop()
				a.remove(w)
				continue
			}
			next, err := w.appStep(ready[w])
			if err != nil {
				return err
			}
			if w.appClosed() {
				untrack(w)
				w.appStop()
				a.remove(w)
			} else if !next.IsZero() && next.Before(deadline) {
				deadline = next
			}
		}
		if a.runErr != nil {
			return a.runErr
		}
		a.trayMu.Lock()
		hasTray := a.trayHost != nil
		a.trayMu.Unlock()
		if a.autoQuit && len(a.windows) == 0 && !hasTray {
			break
		}
		if a.queue.Drain() {
			break
		}
		clear(ready)
		for _, w := range a.windows {
			fd, err := w.appFD()
			if err != nil {
				return err
			}
			if prevFD, ok := windowToFD[w]; !ok || prevFD != fd {
				if ok {
					_ = syscall.EpollCtl(epfd, syscall.EPOLL_CTL_DEL, prevFD, nil)
					delete(fdToWindow, prevFD)
				}
				if err := syscall.EpollCtl(epfd, syscall.EPOLL_CTL_ADD, fd, &syscall.EpollEvent{
					Events: syscall.EPOLLIN,
					Fd:     int32(fd),
				}); err != nil {
					return err
				}
				windowToFD[w] = fd
				fdToWindow[fd] = w
			}
		}
		wait := max(time.Duration(0), time.Until(deadline))
		timeoutMs := int(wait / time.Millisecond)
		if wait > 0 && timeoutMs == 0 {
			timeoutMs = 1
		}
		n, err := syscall.EpollWait(epfd, events[:], timeoutMs)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return err
		}
		for i := 0; i < n; i++ {
			fd := int(events[i].Fd)
			if fd == pipe[0] {
				var buf [256]byte
				for {
					if _, err := syscall.Read(pipe[0], buf[:]); err != nil {
						break // nonblocking EAGAIN
					}
				}
				continue
			}
			if w, ok := fdToWindow[fd]; ok {
				ready[w] = true
			}
		}
	}
	return a.runErr
}

func unixFD(conn *net.UnixConn) (int, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, err
	}
	var fd int
	err = raw.Control(func(value uintptr) { fd = int(value) })
	return fd, err
}
