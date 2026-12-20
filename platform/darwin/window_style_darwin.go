//go:build darwin && (amd64 || arm64)

package darwin

import (
	"fmt"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/ebitengine/purego/objc"
)

func (w *Window) styleMask() uint64 {
	if w.frameless.Load() {
		return uint64(8) // NSWindowStyleMaskBorderless | NSWindowStyleMaskResizable
	}
	return uint64(1 | 2 | 4 | 8)
}

func (w *Window) applyWindowControls() {
	if w.window == 0 {
		return
	}
	hidden := w.hideControls.Load() || w.frameless.Load()
	for btnIndex := uint64(0); btnIndex <= 2; btnIndex++ {
		btn := w.window.Send(selector("standardWindowButton:"), btnIndex)
		if btn != 0 {
			btn.Send(selector("setHidden:"), hidden)
		}
	}
}

func (w *Window) runOnMain(fn func()) {
	if w.owner != nil && w.owner.running.Load() && onMainThread() == 0 {
		w.owner.Post(fn)
		return
	}
	fn()
}

// SetFrameless toggles borderless NSWindow style (no titlebar or chrome) on w.
func (w *Window) SetFrameless(frameless bool) {
	if w == nil {
		return
	}
	w.frameless.Store(frameless)
	w.runOnMain(func() {
		if w.window == 0 || w.closing.Load() {
			return
		}
		w.geomValid = false
		w.window.Send(selector("setStyleMask:"), w.styleMask())
		w.applyWindowControls()
		if w.view != 0 {
			w.window.Send(selector("makeFirstResponder:"), w.view)
		}
		w.manager.InvalidateLayout()
	})
}

// Frameless reports whether w is configured without standard OS window chrome.
func (w *Window) Frameless() bool {
	if w == nil {
		return false
	}
	return w.frameless.Load()
}

// SetWindowControls shows or hides the standard macOS traffic-light buttons.
func (w *Window) SetWindowControls(visible bool) {
	if w == nil {
		return
	}
	w.hideControls.Store(!visible)
	w.runOnMain(func() {
		if w.window == 0 || w.closing.Load() {
			return
		}
		w.applyWindowControls()
		w.manager.InvalidatePaint()
	})
}

// WindowControlsVisible reports whether the standard macOS traffic-light buttons are visible.
func (w *Window) WindowControlsVisible() bool {
	if w == nil {
		return false
	}
	return !w.hideControls.Load() && !w.frameless.Load()
}

// Minimize miniaturizes w to the macOS Dock.
func (w *Window) Minimize() {
	if w == nil || w.owner == nil {
		return
	}
	w.owner.Post(func() {
		if w.window != 0 && !w.closing.Load() {
			w.geomValid = false
			w.window.Send(selector("miniaturize:"), objc.ID(0))
		}
	})
}

// Maximize toggles w's zoomed state.
func (w *Window) Maximize() {
	if w == nil || w.owner == nil {
		return
	}
	w.owner.Post(func() {
		if w.window != 0 && !w.closing.Load() {
			w.geomValid = false
			w.window.Send(selector("zoom:"), objc.ID(0))
		}
	})
}

const (
	nsFloatingWindowLevel                      = int64(3)
	nsWindowCollectionBehaviorCanJoinAllSpaces = uint64(1 << 0)
	nsWindowCollectionBehaviorTransient        = uint64(1 << 3)
	nsWindowCollectionBehaviorIgnoresCycle     = uint64(1 << 6)
)

func topLeftToAppKitPoint(x, y int, screenHeight float64) point {
	return point{X: float64(x), Y: screenHeight - float64(y)}
}

func appKitRectToTopLeft(r rect, screenHeight float64) ui.Rect {
	return ui.Rect{
		X: float32(r.Origin.X),
		Y: float32(screenHeight - (r.Origin.Y + r.Size.H)),
		W: float32(r.Size.W),
		H: float32(r.Size.H),
	}
}

func primaryScreenHeight() float64 {
	screens := class("NSScreen").Send(selector("screens"))
	if screens != 0 && objc.Send[uint64](screens, selector("count")) > 0 {
		primary := screens.Send(selector("objectAtIndex:"), uint64(0))
		if primary != 0 {
			return msgSendRect0(primary, selector("frame")).Size.H
		}
	}
	if main := class("NSScreen").Send(selector("mainScreen")); main != 0 {
		return msgSendRect0(main, selector("frame")).Size.H
	}
	return 0
}

// SetSize changes the logical client size. Call it on the AppKit UI goroutine
// after Run starts (for example from OnReady or Manager.Post).
func (w *Window) SetSize(width, height int) error {
	if w == nil || w.manager == nil {
		return fmt.Errorf("darwin: nil window or manager")
	}
	if err := platform.ValidateSize(width, height, w.manager.DisplayScale()); err != nil {
		return err
	}
	w.geomValid = false
	if w.window != 0 {
		w.window.Send(selector("setContentSize:"), size{W: float64(width), H: float64(height)})
		w.manager.InvalidateLayout()
	}
	w.options.Width, w.options.Height = width, height
	return nil
}

// SetPosition moves the window so its top-left corner is at (x, y) in top-left
// screen coordinates (points relative to the primary display).
func (w *Window) SetPosition(x, y int) {
	if w == nil {
		return
	}
	w.options.X, w.options.Y = x, y
	w.options.HasPosition = true
	w.runOnMain(func() {
		if w.window == 0 || w.closing.Load() {
			return
		}
		pt := topLeftToAppKitPoint(x, y, primaryScreenHeight())
		w.window.Send(selector("setFrameTopLeftPoint:"), pt)
	})
}

// SetMinSize sets the minimum logical client size of the window.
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
	w.runOnMain(func() {
		if w.window == 0 || w.closing.Load() {
			return
		}
		w.window.Send(selector("setContentMinSize:"), size{W: float64(width), H: float64(height)})
	})
}
