//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"image"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/render"
	"github.com/banditmoscow1337/nativeforms/software"
)

// Options configures a Win32 [Window] created by [New].
type Options struct {
	Title              string
	Width, Height      int
	Scale              float32
	Frameless          bool
	HideWindowControls bool
	OnReady            func(*Window)
	OnFilesDropped     func([]string)
	OnCloseRequest     func(*Window) platform.CloseAction
	Graphics           render.Kind
}

// Window hosts a [github.com/banditmoscow1337/nativeforms/core.Manager] inside
// a native Win32 HWND.
type Window struct {
	manager         *ui.Manager
	app             *App
	options         Options
	hwnd            atomic.Uintptr
	hidden          atomic.Bool
	frameless       atomic.Bool
	hideControls    atomic.Bool
	wakePending     atomic.Bool
	dpi             uint32
	renderer        render.Backend
	fallbackReason  string
	framebuffer     *image.RGBA
	fbPix           []byte
	fbWidth         int
	fbHeight        int
	dib             []byte
	dibFallback     []byte
	dibValid        bool
	prevList        *render.DisplayList
	memDC           uintptr
	dibBitmap       uintptr
	oldBitmap       uintptr
	dibBitsPtr      unsafe.Pointer
	lastRenderScale float32
	lastFrame       time.Time
	lastCaretRect   ui.Rect
	lastCaretScale  float32
	highSurrogate   uint16
	suppressSysChar bool
	captureButton   ui.MouseButton
	hasCapture      bool
	painting        bool
	inEvent         bool
	err             error

	// Heap-allocated Win32 scratch structs so goroutine stack growth never
	// invalidates pointers passed across syscalls.
	ps           paintStruct
	clientRect   rect
	scratchRect  rect
	scratchPoint point
	monInfo      monitorInfo
	bmi          bitmapInfo
	trackEvent   trackMouseEvent
	candForm     candidateForm
}

// New creates a Win32 [Window] bound to manager without opening the native HWND
// until added to an [App] or started with [Window.Run].
func New(manager *ui.Manager, options Options) *Window {
	w := &Window{manager: manager, options: options}
	w.frameless.Store(options.Frameless)
	w.hideControls.Store(options.HideWindowControls)
	return w
}

func (w *Window) runOnUI(fn func()) {
	if w == nil || fn == nil || w.app == nil || !w.app.running.Load() {
		return
	}
	if uint32(call(win.getCurrentThreadId)) == w.app.threadID.Load() && !w.painting && !w.inEvent {
		fn()
		return
	}
	w.app.Post(fn)
}

var windowsMu sync.RWMutex
var windowsByHandle = make(map[uintptr]*Window)
var pendingWindows = make(map[uintptr]*Window)
var nextCreateToken atomic.Uintptr
var apiOnce sync.Once
var apiError error
var classOnce sync.Once
var classError error
var className []uint16
var windowCallback uintptr
var wndClass windowClass

// Run starts a single-window [App] loop for w and returns when the window closes.
func (w *Window) Run() error {
	app := NewApp()
	app.autoQuit = true
	if err := app.Add(w); err != nil {
		return err
	}
	return app.Run()
}

func (w *Window) open() error {
	if w == nil || w.manager == nil {
		return fmt.Errorf("windows: nil window or manager")
	}
	if win.setDpi != 0 {
		call(win.setDpi, ^uintptr(3))
	} // per-monitor v2, when available
	width, height := w.options.Width, w.options.Height
	if width <= 0 {
		width = 800
	}
	if height <= 0 {
		height = 600
	}
	title := w.options.Title
	if title == "" {
		title = "nativeForms"
	}
	name, err := wide(title)
	if err != nil {
		return err
	}
	selection, err := software.Open(w.options.Graphics, nil)
	if err != nil {
		return err
	}
	w.renderer = selection.Backend
	w.fallbackReason = selection.FallbackReason()
	w.lastFrame = time.Now()
	w.dpi = 96
	w.err = nil
	style := w.windowStyle()
	initX, initY := uintptr(cwUseDefault), uintptr(cwUseDefault)
	if w.frameless.Load() {
		initX, initY = 100, 100
		if win.getSystemMetrics != 0 {
			sw := int(call(win.getSystemMetrics, smCxScreen))
			sh := int(call(win.getSystemMetrics, smCyScreen))
			if sw > width {
				initX = uintptr((sw - width) / 2)
			}
			if sh > height {
				initY = uintptr((sh - height) / 2)
			}
		}
	}
	token := nextCreateToken.Add(1)
	windowsMu.Lock()
	pendingWindows[token] = w
	windowsMu.Unlock()
	hwnd, _, _ := syscall.SyscallN(win.createWindow, 0, uintptr(unsafe.Pointer(&className[0])), uintptr(unsafe.Pointer(&name[0])), style,
		initX, initY, uintptr(width), uintptr(height), 0, 0,
		call(win.getModuleHandle, 0), token)
	windowsMu.Lock()
	delete(pendingWindows, token)
	if hwnd != 0 {
		w.hwnd.Store(hwnd)
		windowsByHandle[hwnd] = w
	}
	windowsMu.Unlock()
	keep(name, className, w)
	if hwnd == 0 {
		return fmt.Errorf("windows: CreateWindowExW failed")
	}
	call(win.dragAcceptFiles, hwnd, 1)
	if win.getDpi != 0 {
		if dpi := uint32(call(win.getDpi, hwnd)); dpi != 0 {
			w.dpi = dpi
		}
	}
	w.manager.SetBackingScale(w.dpiScale())
	if w.options.Scale > 0 && w.options.Scale <= 8 {
		w.manager.SetDisplayScale(w.options.Scale)
	}
	if err := w.sizeClient(hwnd, width, height); err != nil {
		call(win.destroyWindow, hwnd)
		return err
	}
	w.manager.SetWakeHandler(func() {
		if h := w.hwnd.Load(); h != 0 && w.wakePending.CompareAndSwap(false, true) {
			call(win.postMessage, h, wmWake, 0, 0)
		}
	})
	w.manager.SetClipboardHandlers(w.ClipboardText, w.SetClipboardText)
	w.manager.SetInteractive(true)
	if !w.hidden.Load() {
		call(win.showWindow, hwnd, swShow)
	}
	if w.options.OnReady != nil {
		w.options.OnReady(w)
	}
	w.invalidate()
	return nil
}

func (w *Window) cleanup() {
	w.manager.SetWakeHandler(nil)
	w.manager.SetClipboardHandlers(nil, nil)
	w.manager.SetInteractive(false)
	if w.renderer != nil {
		_ = w.renderer.Close()
	}
	w.releaseDIB()
	w.framebuffer, w.fbPix, w.dibFallback, w.renderer = nil, nil, nil, nil
	w.fbWidth, w.fbHeight = 0, 0
}

func registerWindowClass() {
	var err error
	className, err = wide("nativeFormsSoftwareWindow")
	if err != nil {
		classError = err
		return
	}
	windowCallback = syscall.NewCallback(windowProc)
	wndClass = windowClass{
		Size:      uint32(unsafe.Sizeof(windowClass{})),
		Style:     csHRedraw | csVRedraw | csDblClks,
		Proc:      windowCallback,
		Instance:  call(win.getModuleHandle, 0),
		Cursor:    call(win.loadCursor, 0, idcArrow),
		ClassName: &className[0],
	}
	var pinner runtime.Pinner
	defer pinner.Unpin()
	pinner.Pin(&className[0])
	if r, _, _ := syscall.SyscallN(win.registerClass, uintptr(unsafe.Pointer(&wndClass))); r == 0 {
		classError = fmt.Errorf("windows: RegisterClassExW failed")
	}
	keep(className, &wndClass)
}

func (w *Window) dpiScale() float32 {
	scale := float32(w.dpi) / 96
	if !(scale > 0 && scale <= 8) {
		return 1
	}
	return scale
}

func (w *Window) uiScale() float32 {
	if w != nil && w.manager != nil {
		if s := w.manager.DisplayScale(); s > 0 && s <= 8 {
			return s
		}
	}
	return 1
}

func (w *Window) scale() float32 {
	return min(w.dpiScale()*w.uiScale(), 8)
}

func (w *Window) armFrameTimer(hwnd uintptr) {
	call(win.killTimer, hwnd, 1)
	if next, scheduled := w.manager.NextFrameDeadline(); scheduled {
		delay := max(time.Duration(0), time.Until(next))
		ms := uint64(delay / time.Millisecond)
		if delay%time.Millisecond != 0 {
			ms++
		}
		if ms > 0xffffffff {
			ms = 0xffffffff
		}
		call(win.setTimer, hwnd, 1, uintptr(max(uint64(1), ms)), 0)
	}
}

func (w *Window) invalidate() {
	if h := w.hwnd.Load(); h != 0 && !w.hidden.Load() {
		call(win.invalidateRect, h, 0, 0)
	}
}

// Close programmatically destroys w's native HWND, bypassing OnCloseRequest.
// It is safe to call from any goroutine.
func (w *Window) Close() {
	if w != nil {
		if h := w.hwnd.Load(); h != 0 {
			call(win.postMessage, h, wmAppDestroy, 0, 0)
		}
	}
}

func (w *Window) closeAction() platform.CloseAction {
	if w.options.OnCloseRequest != nil {
		return w.options.OnCloseRequest(w)
	}
	return platform.CloseWindow
}

// Show reveals and focuses w. It may be called from any goroutine while [App.Run] is active.
func (w *Window) Show() { w.setVisible(true) }

// Hide hides w without destroying it and cancels active pointer capture.
// It may be called from any goroutine while [App.Run] is active.
func (w *Window) Hide() { w.setVisible(false) }
func (w *Window) setVisible(visible bool) {
	if w == nil {
		return
	}
	w.hidden.Store(!visible)
	w.runOnUI(func() {
		if h := w.hwnd.Load(); h != 0 {
			if visible {
				call(win.showWindow, h, swShow)
				if win.setForegroundWindow != 0 {
					call(win.setForegroundWindow, h)
				}
				w.dibValid = false
				w.manager.InvalidatePaint()
				w.invalidate()
			} else {
				w.manager.CancelPointerCapture()
				w.manager.ClearInteraction()
				call(win.showWindow, h, swHide)
			}
		}
	})
}
