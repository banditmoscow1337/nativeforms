//go:build darwin && (amd64 || arm64)

package darwin

import (
	"fmt"
	"image"
	"sync/atomic"
	"time"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/render"
	"github.com/banditmoscow1337/nativeforms/software"
	"github.com/ebitengine/purego/objc"
)

// Options configures a macOS AppKit [Window] created by [New].
type Options struct {
	Title               string
	Width, Height       int
	X, Y                int
	HasPosition         bool
	MinWidth, MinHeight int
	Scale               float32
	Frameless           bool
	HideWindowControls  bool
	Floating            bool
	PopoverWindow       bool
	OnReady             func(*Window)
	OnFilesDropped      func([]string)
	OnCloseRequest      func(*Window) platform.CloseAction
	OnFocusChanged      func(focused bool)
	Graphics            render.Kind
}

// Window hosts a [github.com/banditmoscow1337/nativeforms/core.Manager] inside
// a native macOS NSWindow backed by Metal or AppKit software rendering.
type Window struct {
	manager                           *ui.Manager
	owner                             *App
	options                           Options
	app, window, view, representation objc.ID
	framebuffer                       *image.RGBA
	renderer                          render.Backend
	fallbackReason                    string
	width, height                     int
	pixelWidth, pixelHeight           int
	geomValid                         bool
	cachedBoundsW, cachedBoundsH      int
	cachedPixelW, cachedPixelH        int
	cachedScale                       float32
	lastFrame                         time.Time
	closing                           atomic.Bool
	frameless                         atomic.Bool
	hideControls                      atomic.Bool
	marked                            string
	markedSelection                   nsRange
	inputIdentity                     *ui.State
	lastInputCaret                    ui.Rect
	lastInputCursor                   int
	lastInputAnchor                   int
	lastInputBase                     int
	currentKey                        ui.Event
	inputHandled                      bool
	wasKey                            bool
}

var _ platform.FileDialogs = (*Window)(nil)

// New creates a macOS [Window] bound to manager without creating the NSWindow
// until [Window.Open] or [App.Run] is called.
func New(manager *ui.Manager, options Options) *Window {
	w := &Window{manager: manager, options: options}
	w.frameless.Store(options.Frameless)
	w.hideControls.Store(options.HideWindowControls)
	return w
}

// Capabilities reports the desktop features supported by the macOS backend.
func Capabilities() platform.Capabilities {
	return platform.Capabilities{
		SoftwareFrame: true, Pointer: true, Keyboard: true, TextInput: true,
		Clipboard: true, FileDialog: true, IME: true, MultipleWindows: true,
		DragDrop: true, Tray: true, Frameless: true,
	}
}

// Capabilities reports the desktop features supported by w.
func (w *Window) Capabilities() platform.Capabilities { return Capabilities() }

// Open creates and shows w's native NSWindow and renderer on the running AppKit
// main thread.
func (w *Window) Open() error {
	if w == nil || w.manager == nil {
		return fmt.Errorf("darwin: nil window or manager")
	}
	app := activeApplication
	if app == nil || onMainThread() == 0 {
		return fmt.Errorf("darwin: Open needs the running AppKit UI goroutine")
	}
	if w.window != 0 {
		return fmt.Errorf("darwin: window is already open")
	}
	for _, other := range app.windows {
		if other.manager == w.manager {
			return fmt.Errorf("darwin: windows must have distinct managers")
		}
	}
	if w.owner != nil && w.owner != app.owner {
		return fmt.Errorf("darwin: window belongs to another app")
	}
	if w.owner == nil {
		w.owner = app.owner
		app.owner.windows = append(app.owner.windows, w)
	}
	w.closing.Store(false)
	w.geomValid = false
	w.app = app.app
	width, height := w.options.Width, w.options.Height
	if width <= 0 {
		width = 800
	}
	if height <= 0 {
		height = 600
	}
	if width > 16384 || height > 16384 {
		return fmt.Errorf("darwin: window dimensions exceed 16384")
	}
	winCls := objc.ID(nativeWindowClass)
	if winCls == 0 {
		winCls = class("NSWindow")
	}
	w.window = winCls.Send(selector("alloc")).Send(selector("initWithContentRect:styleMask:backing:defer:"), makeRect(float64(width), float64(height)), w.styleMask(), 2, false)
	if w.window == 0 {
		return fmt.Errorf("darwin: NSWindow initialization failed")
	}
	w.window.Send(selector("setReleasedWhenClosed:"), false)
	w.view = objc.ID(nativeViewClass).Send(selector("alloc")).Send(selector("initWithFrame:"), makeRect(float64(width), float64(height)))
	if w.view == 0 {
		w.destroy()
		return fmt.Errorf("darwin: view initialization failed")
	}
	viewWindows[w.view] = w
	app.windows[w.window] = w
	w.view.Send(selector("setUserInterfaceLayoutDirection:"), uint64(0))
	title := w.options.Title
	if title == "" {
		title = "nativeForms"
	}
	w.window.Send(selector("setTitle:"), nsString(title))
	w.window.Send(selector("setAcceptsMouseMovedEvents:"), true)
	w.view.Send(selector("setAutoresizingMask:"), uint64(2|16))
	w.window.Send(selector("setContentView:"), w.view)
	w.window.Send(selector("setDelegate:"), w.view)
	w.applyWindowControls()
	if w.options.MinWidth > 0 || w.options.MinHeight > 0 {
		minW := max(0, w.options.MinWidth)
		minH := max(0, w.options.MinHeight)
		w.window.Send(selector("setContentMinSize:"), size{W: float64(minW), H: float64(minH)})
	}
	if w.options.Floating || w.options.PopoverWindow {
		w.window.Send(selector("setLevel:"), nsFloatingWindowLevel)
	}
	if w.options.PopoverWindow {
		w.window.Send(selector("setCollectionBehavior:"), nsWindowCollectionBehaviorCanJoinAllSpaces|nsWindowCollectionBehaviorTransient|nsWindowCollectionBehaviorIgnoresCycle)
	}
	if w.options.HasPosition || w.options.X != 0 || w.options.Y != 0 {
		pt := topLeftToAppKitPoint(w.options.X, w.options.Y, primaryScreenHeight())
		w.window.Send(selector("setFrameTopLeftPoint:"), pt)
	} else {
		w.window.Send(selector("center"))
	}
	w.window.Send(selector("makeFirstResponder:"), w.view)
	if w.options.OnFilesDropped != nil {
		types := class("NSMutableArray").Send(selector("array"))
		types.Send(selector("addObject:"), nsString("public.file-url"))
		types.Send(selector("addObject:"), nsString("NSFilenamesPboardType"))
		w.view.Send(selector("registerForDraggedTypes:"), types)
	}
	selection, err := software.Open(w.options.Graphics, func() (render.Backend, error) { return newMetalBackend(w.view) })
	if err != nil {
		w.destroy()
		return err
	}
	w.renderer = selection.Backend
	w.fallbackReason = selection.FallbackReason()
	if w.app != 0 {
		w.app.Send(selector("activateIgnoringOtherApps:"), true)
	}
	w.window.Send(selector("makeKeyAndOrderFront:"), objc.ID(0))
	w.lastFrame = time.Now()
	if w.options.Scale > 0 && w.options.Scale <= 8 {
		w.manager.SetDisplayScale(w.options.Scale)
	}
	w.manager.SetInteractive(true)
	w.manager.InvalidateLayout()
	w.manager.SetWakeHandler(w.owner.wake)
	w.manager.SetClipboardHandlers(w.ClipboardText, w.SetClipboardText)
	if w.options.OnReady != nil {
		w.options.OnReady(w)
	}
	return nil
}

func (w *Window) destroy() {
	if w.window == 0 {
		return
	}
	if w.renderer != nil {
		_ = w.renderer.Close()
		w.renderer = nil
	}
	w.cancelMarked()
	w.manager.SetWakeHandler(nil)
	w.manager.SetClipboardHandlers(nil, nil)
	w.manager.ClearInteraction()
	w.manager.SetInteractive(false)
	w.window.Send(selector("setDelegate:"), objc.ID(0))
	if activeApplication != nil {
		delete(activeApplication.windows, w.window)
	}
	if w.owner != nil {
		w.owner.remove(w)
	}
	delete(viewWindows, w.view)
	if msgSendBool0(w.window, selIsVisible) {
		w.window.Send(selector("close"))
	}
	if w.representation != 0 {
		w.representation.Send(selRelease)
		w.representation = 0
	}
	w.window.Send(selRelease)
	w.window = 0
	if w.view != 0 {
		w.view.Send(selRelease)
		w.view = 0
	}
	w.framebuffer = nil
	w.inputIdentity = nil
	w.geomValid = false
}

// Close programmatically schedules destruction of w's NSWindow, bypassing
// OnCloseRequest. It is safe to call from any goroutine.
func (w *Window) Close() {
	if w != nil {
		w.closing.Store(true)
		if w.owner != nil {
			w.owner.Post(func() {})
		}
	}
}

// Show brings w to front and makes it key. It is safe to call from any goroutine.
func (w *Window) Show() { w.setVisible(true) }

// Hide orders w out without destroying it and cancels active pointer capture.
// It is safe to call from any goroutine.
func (w *Window) Hide() { w.setVisible(false) }
func (w *Window) setVisible(visible bool) {
	if w == nil || w.owner == nil {
		return
	}
	w.owner.Post(func() {
		if w.window == 0 || w.closing.Load() {
			return
		}
		w.geomValid = false
		if visible {
			if w.app != 0 {
				w.app.Send(selector("activateIgnoringOtherApps:"), true)
			}
			w.window.Send(selector("makeKeyAndOrderFront:"), objc.ID(0))
			w.manager.InvalidatePaint()
		} else {
			w.cancelMarked()
			w.manager.CancelPointerCapture()
			w.window.Send(selector("orderOut:"), objc.ID(0))
		}
	})
}

func (w *Window) uiScale() float32 {
	if w != nil && w.manager != nil {
		if s := w.manager.DisplayScale(); s > 0 && s <= 8 {
			return s
		}
	}
	return 1
}

func (w *Window) closeAction() platform.CloseAction {
	if w.options.OnCloseRequest != nil {
		return w.options.OnCloseRequest(w)
	}
	return platform.CloseWindow
}

func (w *Window) paint(width, height, pixelWidth, pixelHeight int, scale float32) error {
	if pixelWidth > 16384 || pixelHeight > 16384 || int64(pixelWidth)*int64(pixelHeight) > 64*1024*1024 {
		return fmt.Errorf("darwin: framebuffer exceeds 64 megapixels")
	}
	w.pixelWidth, w.pixelHeight = pixelWidth, pixelHeight
	if width != w.width || height != w.height {
		w.width, w.height = width, height
		w.manager.InvalidateLayout()
	}
	now := time.Now()
	w.manager.BeginFrame(width, height, now.Sub(w.lastFrame).Seconds())
	w.lastFrame = now
	trace := w.manager.FrameTrace()
	frame := w.manager.Frame()
	if gpu, ok := w.renderer.(*metalBackend); ok {
		gpu.SetDrawableSize(pixelWidth, pixelHeight)
		err := gpu.RenderAtScale(frame, nil, scale)
		trace.RecordRenderStats(gpu.RenderStats())
		if err == nil {
			trace.RecordDamage(pixelWidth, pixelHeight)
			trace.Finish("hardware/metal", w.fallbackReason)
			return nil
		}
		// Present the same frame in software after any Metal failure, including
		// a completed command buffer reporting device loss on slot reuse.
		w.fallbackReason = err.Error()
		fallback, fallbackErr := render.Failover(gpu, err, func() (render.Backend, error) { return software.New(), nil })
		if fallbackErr != nil {
			return fmt.Errorf("darwin: Metal fallback: %w", fallbackErr)
		}
		w.renderer = fallback
	}
	if w.framebuffer == nil || w.framebuffer.Bounds().Dx() != pixelWidth || w.framebuffer.Bounds().Dy() != pixelHeight {
		w.framebuffer = image.NewRGBA(image.Rect(0, 0, pixelWidth, pixelHeight))
		if w.representation != 0 {
			w.representation.Send(selRelease)
			w.representation = 0
		}
		w.representation = class("NSBitmapImageRep").Send(selector("alloc"))
		w.representation = w.representation.Send(selector("initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:colorSpaceName:bytesPerRow:bitsPerPixel:"),
			uintptr(0), pixelWidth, pixelHeight, 8, 4, true, false, nsString("NSDeviceRGBColorSpace"), pixelWidth*4, 32)
		if w.representation == 0 {
			return fmt.Errorf("darwin: bitmap representation failed")
		}
	}
	w.representation.Send(selector("setSize:"), msgSendRect0(w.view, selBounds).Size)
	rasterStart := trace.Start()
	err := w.renderer.RenderAtScale(frame, w.framebuffer, scale)
	trace.Record(ui.PhaseRaster, rasterStart)
	if err != nil {
		return err
	}
	uploadStart := trace.Start()
	pointer := objc.Send[uintptr](w.representation, selector("bitmapData"))
	if pointer == 0 {
		return fmt.Errorf("darwin: bitmapData is nil")
	}
	dst := unsafe.Slice((*byte)(unsafe.Add(nil, pointer)), len(w.framebuffer.Pix))
	copy(dst, w.framebuffer.Pix)
	trace.Record(ui.PhaseUpload, uploadStart)
	presentStart := trace.Start()
	w.view.Send(selector("setNeedsDisplay:"), true)
	trace.Record(ui.PhasePresent, presentStart)
	trace.RecordDamage(pixelWidth, pixelHeight)
	trace.Finish("software/appkit", w.fallbackReason)
	return nil
}
