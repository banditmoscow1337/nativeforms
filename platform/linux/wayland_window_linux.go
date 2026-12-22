//go:build linux

package linux

import (
	"fmt"
	"image"
	"sync/atomic"
	"time"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/render"
)

// WaylandOptions configures a native Wayland [WaylandWindow] created by [NewWayland].
type WaylandOptions struct {
	Title               string
	Width, Height       int
	MinWidth, MinHeight int
	Scale               float32
	Frameless           bool
	HideWindowControls  bool
	OnReady             func(*WaylandWindow)
	OnFilesDropped      func([]string)
	OnCloseRequest      func(*WaylandWindow) platform.CloseAction
	OnFocusChanged      func(focused bool)
	Graphics            render.Kind
}

// WaylandWindow hosts a [github.com/banditmoscow1337/nativeforms/core.Manager]
// over the Wayland xdg-shell wire protocol.
type WaylandWindow struct {
	Manager                                                              *ui.Manager
	app                                                                  *App
	Options                                                              WaylandOptions
	wire                                                                 *waylandWire
	compositor, shm, wm, surface, xdg, toplevel, seat, pointer, keyboard uint32
	decorationManager, decoration                                        uint32
	deferredEvents                                                       []waylandDeferredEvent
	width, height                                                        int
	compositorVersion                                                    int
	scale, preferredScale, lastUIScale                                   float32
	viewporter, viewport, fractionalManager, fractional                  uint32
	framebuffer                                                          *image.RGBA
	prevList                                                             *render.DisplayList
	prevDamage                                                           image.Rectangle
	renderer                                                             render.Backend
	fallbackReason                                                       string
	wlDisplayPtr, wlSurfacePtr                                           uintptr
	firstFrameDone                                                       bool
	buffers                                                              map[uint32]*wlBuffer
	current                                                              [2]*wlBuffer
	ready                                                                bool
	maximized, activated                                                 bool
	closing                                                              atomic.Bool
	hidden                                                               atomic.Bool
	lastFrame                                                            time.Time
	pointerPos                                                           ui.Vec2
	pressed                                                              map[uint32]bool
	globals                                                              map[uint32]string
	outputs                                                              map[uint32]*wlOutput
	keymap                                                               waylandSymbols
	keyGroup                                                             uint32
	keyMods                                                              uint32
	compose                                                              composeState
	repeatCode                                                           uint32
	repeatAt                                                             time.Time
	repeatRate, repeatDelay                                              int
	modal, portal                                                        bool
	dialogKind, dialogHelper                                             string
	textManager, textInput                                               uint32
	input                                                                wlTextInput
	dataManager, dataDevice, ownSource, serial, dragOffer                uint32
	dataOffers                                                           map[uint32]map[string]bool
	dataSources                                                          map[uint32]string
	selection                                                            uint32
	ownedText                                                            string
	receivingDrag                                                        bool
}

// NewWayland creates a [WaylandWindow] bound to manager without connecting to
// the compositor until added to an [App] or started with [WaylandWindow.Run].
func NewWayland(manager *ui.Manager, options WaylandOptions) *WaylandWindow {
	return &WaylandWindow{Manager: manager, Options: options}
}

type waylandDeferredEvent struct {
	object  uint32
	opcode  uint16
	payload []byte
}

func (w *WaylandWindow) applyDecorationMode() {
	if w.wire == nil || w.decoration == 0 || w.closing.Load() {
		return
	}
	mode := uint32(2) // server-side decorations
	if w.Options.Frameless || w.Options.HideWindowControls {
		mode = 1 // client-side / frameless
	}
	_ = w.wire.send(w.decoration, 1, wlWord(mode))
	_ = w.wire.send(w.surface, 6, nil)
}

// SetFrameless toggles client-side/frameless decoration mode on w via zxdg_toplevel_decoration.
func (w *WaylandWindow) SetFrameless(frameless bool) {
	if w == nil {
		return
	}
	w.Options.Frameless = frameless
	if w.app != nil {
		w.app.Post(w.applyDecorationMode)
	}
	if w.Manager != nil {
		w.Manager.InvalidateLayout()
	}
}

// Frameless reports whether w is configured without server-side window chrome.
func (w *WaylandWindow) Frameless() bool {
	if w == nil {
		return false
	}
	return w.Options.Frameless
}

// SetWindowControls toggles server-side titlebar controls on w.
func (w *WaylandWindow) SetWindowControls(visible bool) {
	if w == nil {
		return
	}
	w.Options.HideWindowControls = !visible
	if w.app != nil {
		w.app.Post(w.applyDecorationMode)
	}
	if w.Manager != nil {
		w.Manager.InvalidatePaint()
	}
}

// WindowControlsVisible reports whether server-side titlebar controls are visible.
func (w *WaylandWindow) WindowControlsVisible() bool {
	if w == nil {
		return false
	}
	return !w.Options.HideWindowControls && !w.Options.Frameless
}

// Minimize requests that the Wayland compositor minimize w via xdg_toplevel.set_minimized.
func (w *WaylandWindow) Minimize() {
	if w == nil || w.app == nil {
		return
	}
	w.app.Post(func() {
		if w.wire != nil && w.toplevel != 0 && !w.closing.Load() {
			_ = w.wire.send(w.toplevel, 12, nil) // xdg_toplevel.set_minimized
		}
	})
}

// Maximize toggles w between maximized and unmaximized states via xdg_toplevel.
func (w *WaylandWindow) Maximize() {
	if w == nil || w.app == nil {
		return
	}
	w.app.Post(func() {
		if w.wire != nil && w.toplevel != 0 && !w.closing.Load() {
			opcode := uint16(9) // xdg_toplevel.set_maximized
			if w.maximized {
				opcode = 10 // xdg_toplevel.unset_maximized
			}
			_ = w.wire.send(w.toplevel, opcode, nil)
		}
	})
}

// SetSize requests a new logical surface size. Wayland compositors may override
// this request with a later configure event. Call it on the window's UI goroutine.
func (w *WaylandWindow) SetSize(width, height int) error {
	if w == nil || w.Manager == nil {
		return fmt.Errorf("wayland: nil window or manager")
	}
	if err := platform.ValidateSize(width, height, w.scale); err != nil {
		return err
	}
	w.Options.Width, w.Options.Height = width, height
	if w.wire != nil {
		w.width, w.height = width, height
		w.Manager.InvalidateLayout()
	}
	return nil
}

// SetPosition is a no-op on Wayland, where compositors own window placement.
func (w *WaylandWindow) SetPosition(_, _ int) {}

// SetMinSize requests a minimum logical surface size from the compositor.
func (w *WaylandWindow) SetMinSize(width, height int) {
	if w == nil {
		return
	}
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	w.Options.MinWidth, w.Options.MinHeight = width, height
	if w.app != nil {
		w.app.Post(func() {
			if w.wire != nil && w.toplevel != 0 && !w.closing.Load() {
				args := append(wlWord(uint32(width)), wlWord(uint32(height))...)
				_ = w.wire.send(w.toplevel, 8, args) // xdg_toplevel.set_min_size
			}
		})
	}
}

// Capabilities reports the live desktop features supported by w's compositor session.
func (w *WaylandWindow) Capabilities() platform.Capabilities {
	c := WaylandCapabilities()
	c.Clipboard = w.dataDevice != 0
	c.DragDrop = w.dataDevice != 0
	c.IME = w.textInput != 0
	c.FileDialog = w.portal || w.dialogHelper != ""
	return c
}

// Close programmatically marks w for shutdown and wakes its [App] loop, bypassing
// OnCloseRequest. It is safe to call from any goroutine.
func (w *WaylandWindow) Close() {
	if w == nil {
		return
	}
	w.closing.Store(true)
	if w.app != nil {
		w.app.wake()
	}
}

// Show maps w by committing its surface to request a fresh configure event.
func (w *WaylandWindow) Show() { w.setVisible(true) }

// Hide unmaps w by attaching a null buffer without destroying its xdg_surface role.
func (w *WaylandWindow) Hide() { w.setVisible(false) }
func (w *WaylandWindow) setVisible(visible bool) {
	if w == nil {
		return
	}
	w.hidden.Store(!visible)
	if w.app != nil {
		w.app.Post(func() {
			if w.wire == nil || w.closing.Load() {
				return
			}
			if visible {
				// An empty commit requests a new xdg_surface configure after unmap.
				for _, buffer := range w.current {
					if buffer != nil {
						buffer.valid = false
					}
				}
				w.Manager.InvalidatePaint()
				if err := w.wire.send(w.surface, 6, nil); err != nil {
					w.app.fail(err)
				}
			} else {
				w.Manager.ClearInteraction()
				w.ready = false
				// A null buffer unmaps the xdg_surface without dropping its role.
				args := append(wlWord(0), wlWord(0)...)
				args = append(args, wlWord(0)...)
				if err := w.wire.send(w.surface, 1, args); err != nil {
					w.app.fail(err)
					return
				}
				if err := w.wire.send(w.surface, 6, nil); err != nil {
					w.app.fail(err)
				}
			}
		})
	}
}

func (w *WaylandWindow) closeAction() {
	decision := platform.CloseWindow
	if w.Options.OnCloseRequest != nil {
		decision = w.Options.OnCloseRequest(w)
	}
	applyCloseDecision(decision, w.app, w.Hide, w.Close)
}

// Run starts a single-window Linux [App] loop for w and returns when the window closes.
func (w *WaylandWindow) Run() error {
	a := NewApp()
	a.autoQuit = true
	if err := a.Add(w); err != nil {
		return err
	}
	return a.Run()
}
