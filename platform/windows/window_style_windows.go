//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"math"
	"syscall"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/platform"
)

func (w *Window) windowStyle() uintptr {
	if w.frameless.Load() {
		return wsPopup | wsSysMenu | wsMinimizeBox | wsMaximizeBox | wsClipChildren | wsClipSiblings
	}
	if w.hideControls.Load() {
		return wsOverlapped | wsCaption | wsThickFrame | wsClipChildren | wsClipSiblings
	}
	return wsOverlappedWindow | wsClipChildren | wsClipSiblings
}

func (w *Window) windowExStyle() uintptr {
	var ex uintptr
	if w.options.Floating || w.options.PopoverWindow {
		ex |= wsExTopmost
	}
	if w.options.PopoverWindow {
		ex |= wsExToolWindow
	}
	return ex
}

func (w *Window) adjustRect(r *rect, style uintptr) bool {
	if r == nil {
		return false
	}
	if style&wsPopup != 0 {
		return true
	}
	if win.adjustWindowRectForDpi != 0 {
		if res, _, _ := syscall.SyscallN(win.adjustWindowRectForDpi, uintptr(unsafe.Pointer(r)), style, 0, 0, uintptr(w.dpi)); res != 0 {
			keep(w)
			return true
		}
	}
	res, _, _ := syscall.SyscallN(win.adjustWindowRect, uintptr(unsafe.Pointer(r)), style, 0, 0)
	ok := res != 0
	keep(w)
	return ok
}

func (w *Window) monitorWorkRect(hwnd uintptr) (rect, bool) {
	if win.monitorFromWindow == 0 || win.getMonitorInfo == 0 {
		return rect{}, false
	}
	mon := call(win.monitorFromWindow, hwnd, monitorDefaultToNearest)
	if mon == 0 {
		return rect{}, false
	}
	w.monInfo = monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if res, _, _ := syscall.SyscallN(win.getMonitorInfo, mon, uintptr(unsafe.Pointer(&w.monInfo))); res == 0 {
		keep(w)
		return rect{}, false
	}
	keep(w)
	return w.monInfo.Work, true
}

func (w *Window) applyStyle() {
	hwnd := w.hwnd.Load()
	if hwnd == 0 || win.setWindowLong == 0 {
		return
	}
	zoomed := win.isZoomed != 0 && call(win.isZoomed, hwnd) != 0
	iconic := win.isIconic != 0 && call(win.isIconic, hwnd) != 0

	var haveClient bool
	var clientW, clientH int32
	var screenX, screenY int32
	if !zoomed && !iconic {
		if r, _, _ := syscall.SyscallN(win.getClientRect, hwnd, uintptr(unsafe.Pointer(&w.scratchRect))); r != 0 {
			clientW = w.scratchRect.Right - w.scratchRect.Left
			clientH = w.scratchRect.Bottom - w.scratchRect.Top
			w.scratchPoint = point{X: 0, Y: 0}
			if clientW > 0 && clientH > 0 && win.clientToScreen != 0 {
				if r2, _, _ := syscall.SyscallN(win.clientToScreen, hwnd, uintptr(unsafe.Pointer(&w.scratchPoint))); r2 != 0 {
					screenX, screenY = w.scratchPoint.X, w.scratchPoint.Y
					haveClient = true
				}
			}
		}
	}

	var preserved uintptr
	if win.getWindowLong != 0 {
		cur := call(win.getWindowLong, hwnd, gwlStyle)
		preserved = cur & (wsVisible | wsMinimize | wsMaximize | wsDisabled)
	}
	if !w.hidden.Load() {
		preserved |= wsVisible
	}
	baseStyle := w.windowStyle()
	newStyle := baseStyle | preserved
	call(win.setWindowLong, hwnd, gwlStyle, newStyle)

	posFlags := uintptr(swpNoZOrder | swpNoOwnerZOrder | swpNoActivate | swpFrameChanged)
	if !w.hidden.Load() {
		posFlags |= swpShowWindow
	}
	if haveClient {
		w.scratchRect = rect{
			Left:   screenX,
			Top:    screenY,
			Right:  screenX + clientW,
			Bottom: screenY + clientH,
		}
		if !w.frameless.Load() {
			w.adjustRect(&w.scratchRect, baseStyle)
		}
		call(win.setWindowPos, hwnd, 0,
			uintptr(w.scratchRect.Left), uintptr(w.scratchRect.Top),
			uintptr(w.scratchRect.Right-w.scratchRect.Left), uintptr(w.scratchRect.Bottom-w.scratchRect.Top),
			posFlags)
	} else {
		call(win.setWindowPos, hwnd, 0, 0, 0, 0, 0, posFlags|swpNoMove|swpNoSize)
		if zoomed && !w.hidden.Load() {
			if w.frameless.Load() {
				if work, ok := w.monitorWorkRect(hwnd); ok {
					call(win.setWindowPos, hwnd, 0,
						uintptr(work.Left), uintptr(work.Top),
						uintptr(work.Right-work.Left), uintptr(work.Bottom-work.Top),
						posFlags)
				}
			} else {
				call(win.showWindow, hwnd, swMaximize)
			}
		}
	}
	if win.redrawWindow != 0 {
		call(win.redrawWindow, hwnd, 0, 0, rdwFrame|rdwInvalidate|rdwErase|rdwAllChildren)
	}
	w.dibValid = false
	w.manager.InvalidateLayout()
	w.invalidate()
	keep(w)
}

// SetFrameless toggles borderless mode (no OS titlebar or frame) on w.
func (w *Window) SetFrameless(frameless bool) {
	if w == nil {
		return
	}
	w.frameless.Store(frameless)
	w.runOnUI(w.applyStyle)
}

// Frameless reports whether w is configured without standard OS window chrome.
func (w *Window) Frameless() bool {
	if w == nil {
		return false
	}
	return w.frameless.Load()
}

// SetWindowControls shows or hides the standard Win32 titlebar control buttons.
func (w *Window) SetWindowControls(visible bool) {
	if w == nil {
		return
	}
	w.hideControls.Store(!visible)
	w.runOnUI(w.applyStyle)
}

// WindowControlsVisible reports whether standard titlebar control buttons are visible.
func (w *Window) WindowControlsVisible() bool {
	if w == nil {
		return false
	}
	return !w.hideControls.Load() && !w.frameless.Load()
}

// Minimize minimizes w to the Windows taskbar.
func (w *Window) Minimize() {
	if w == nil || w.app == nil {
		return
	}
	w.runOnUI(func() {
		if h := w.hwnd.Load(); h != 0 {
			call(win.showWindow, h, swMinimize)
		}
	})
}

// Maximize toggles w between maximized and restored states.
func (w *Window) Maximize() {
	if w == nil || w.app == nil {
		return
	}
	w.runOnUI(func() {
		if h := w.hwnd.Load(); h != 0 {
			mode := uintptr(swMaximize)
			if win.isZoomed != 0 && call(win.isZoomed, h) != 0 {
				mode = swRestore
			}
			call(win.showWindow, h, mode)
			w.dibValid = false
			w.manager.InvalidateLayout()
			w.invalidate()
		}
	})
}

// SetSize changes the logical client size. Call it on the window's UI goroutine
// after Run starts (for example from OnReady or Manager.Post).
func (w *Window) SetSize(width, height int) error {
	if w == nil || w.manager == nil {
		return fmt.Errorf("windows: nil window or manager")
	}
	if err := platform.ValidateSize(width, height, w.scale()); err != nil {
		return err
	}
	if hwnd := w.hwnd.Load(); hwnd != 0 {
		if err := w.sizeClient(hwnd, width, height); err != nil {
			return err
		}
	}
	w.options.Width, w.options.Height = width, height
	return nil
}

func logicalToPhysicalPos(x, y int, dpiScale float32) (int32, int32) {
	if !(dpiScale > 0 && dpiScale <= 8) {
		dpiScale = 1
	}
	return int32(math.Round(float64(x) * float64(dpiScale))), int32(math.Round(float64(y) * float64(dpiScale)))
}

// SetPosition moves the window's top-left corner to (x, y) in logical screen coordinates.
func (w *Window) SetPosition(x, y int) {
	if w == nil {
		return
	}
	w.options.X, w.options.Y = x, y
	w.options.HasPosition = true
	w.runOnUI(func() {
		if hwnd := w.hwnd.Load(); hwnd != 0 && win.setWindowPos != 0 {
			px, py := logicalToPhysicalPos(x, y, w.dpiScale())
			call(win.setWindowPos, hwnd, 0, uintptr(px), uintptr(py), 0, 0, swpNoSize|swpNoZOrder|swpNoOwnerZOrder|swpNoActivate)
		}
	})
}

// SetMinSize sets the minimum logical client dimensions enforced via WM_GETMINMAXINFO.
func (w *Window) SetMinSize(width, height int) {
	if w == nil {
		return
	}
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	w.options.MinWidth, w.options.MinHeight = width, height
	w.minWidth.Store(int32(width))
	w.minHeight.Store(int32(height))
}

func (w *Window) minTrackSize() (int32, int32, bool) {
	minW := int(w.minWidth.Load())
	minH := int(w.minHeight.Load())
	if minW <= 0 && minH <= 0 {
		return 0, 0, false
	}
	scale := w.scale()
	pw, ph := int32(0), int32(0)
	if minW > 0 {
		pw = int32(platform.PixelSize(minW, scale))
	}
	if minH > 0 {
		ph = int32(platform.PixelSize(minH, scale))
	}
	if !w.frameless.Load() && (win.adjustWindowRectForDpi != 0 || win.adjustWindowRect != 0) {
		w.scratchRect = rect{Right: pw, Bottom: ph}
		if w.adjustRect(&w.scratchRect, w.windowStyle()) {
			if minW > 0 {
				pw = w.scratchRect.Right - w.scratchRect.Left
			}
			if minH > 0 {
				ph = w.scratchRect.Bottom - w.scratchRect.Top
			}
		}
	}
	return pw, ph, true
}

func (w *Window) sizeClient(hwnd uintptr, width, height int) error {
	scale := w.scale()
	pw, ph := platform.PixelSize(width, scale), platform.PixelSize(height, scale)
	if pw < 1 || ph < 1 || pw > 16384 || ph > 16384 || int64(pw)*int64(ph) > 64*1024*1024 {
		return fmt.Errorf("windows: requested client size exceeds framebuffer limit")
	}
	w.scratchRect = rect{Right: int32(pw), Bottom: int32(ph)}
	style := w.windowStyle()
	if !w.frameless.Load() && !w.adjustRect(&w.scratchRect, style) {
		return fmt.Errorf("windows: could not size client area")
	}
	wDiff := uintptr(w.scratchRect.Right - w.scratchRect.Left)
	hDiff := uintptr(w.scratchRect.Bottom - w.scratchRect.Top)
	if call(win.setWindowPos, hwnd, 0, 0, 0, wDiff, hDiff, swpNoMove|swpNoZOrder|swpNoOwnerZOrder|swpNoActivate) == 0 {
		keep(w)
		return fmt.Errorf("windows: could not size client area")
	}
	keep(w)
	return nil
}
