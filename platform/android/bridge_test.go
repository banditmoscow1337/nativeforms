package android

import (
	"errors"
	"image"
	"sync"
	"sync/atomic"
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/widgets"
)

type fakeHost struct {
	mu               sync.Mutex
	frameRequests    atomic.Int32
	keyboardVisible  bool
	keyboardType     int32
	keyboardChanges  int
	lastCursor       ui.Rect
	cursorUpdates    int
	clipboard        string
	haptics          []int32
	onOpenFileDialog func(reqID, mode int32, defaultName string)
	onOpenExternal   func(uriOrPath, mimeType string) error
	onShapeText      func(text string, size, scale float32) []byte
}

func (h *fakeHost) RequestFrame() {
	h.frameRequests.Add(1)
}

func (h *fakeHost) SetKeyboardVisible(visible bool, inputType int32) {
	h.mu.Lock()
	h.keyboardVisible = visible
	h.keyboardType = inputType
	h.keyboardChanges++
	h.mu.Unlock()
}

func (h *fakeHost) UpdateCursorRect(x, y, w, hRect float32) {
	h.mu.Lock()
	h.lastCursor = ui.Rect{X: x, Y: y, W: w, H: hRect}
	h.cursorUpdates++
	h.mu.Unlock()
}

func (h *fakeHost) ClipboardRead() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.clipboard
}

func (h *fakeHost) ClipboardWrite(text string) {
	h.mu.Lock()
	h.clipboard = text
	h.mu.Unlock()
}

func (h *fakeHost) Haptic(kind int32) {
	h.mu.Lock()
	h.haptics = append(h.haptics, kind)
	h.mu.Unlock()
}

func (h *fakeHost) OpenFileDialog(requestID, mode int32, defaultName string) {
	if h.onOpenFileDialog != nil {
		h.onOpenFileDialog(requestID, mode, defaultName)
	}
}

func (h *fakeHost) OpenExternal(uriOrPath, mimeType string) error {
	if h.onOpenExternal != nil {
		return h.onOpenExternal(uriOrPath, mimeType)
	}
	return nil
}

func (h *fakeHost) ShapeText(text string, size, scale float32) []byte {
	if h.onShapeText != nil {
		return h.onShapeText(text, size, scale)
	}
	return nil
}

type fakePresenter struct {
	mu           sync.Mutex
	presents     int
	lastWindow   uintptr
	lastWidth    int
	lastHeight   int
	nonZeroPixel bool
	released     []uintptr
}

func (p *fakePresenter) present(window uintptr, img *image.RGBA) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.presents++
	p.lastWindow = window
	if img != nil {
		p.lastWidth = img.Bounds().Dx()
		p.lastHeight = img.Bounds().Dy()
		for _, b := range img.Pix {
			if b != 0 {
				p.nonZeroPixel = true
				break
			}
		}
	}
	return nil
}

func (p *fakePresenter) release(window uintptr) {
	p.mu.Lock()
	p.released = append(p.released, window)
	p.mu.Unlock()
}

func TestCapabilities(t *testing.T) {
	caps := Capabilities()
	if !caps.SoftwareFrame || !caps.Pointer || !caps.TextInput || !caps.IME || !caps.Clipboard || !caps.FileDialog {
		t.Fatalf("unexpected Android capabilities: %+v", caps)
	}
	for _, unsupported := range []platform.Feature{
		platform.FeatureMultipleWindows,
		platform.FeatureTray,
		platform.FeatureDragDrop,
		platform.FeatureFrameless,
		platform.FeatureWayland,
	} {
		if caps.Supports(unsupported) {
			t.Fatalf("desktop-only capability %q should be false on Android", unsupported)
		}
		if err := CheckFeature(unsupported); !errors.Is(err, platform.ErrUnsupported) {
			t.Fatalf("CheckFeature(%q) = %v, want ErrUnsupported", unsupported, err)
		}
	}
	for _, supported := range []platform.Feature{
		platform.FeatureClipboard,
		platform.FeatureIME,
		platform.FeatureFileDialog,
	} {
		if err := CheckFeature(supported); err != nil {
			t.Fatalf("CheckFeature(%q) = %v, want nil", supported, err)
		}
	}

	app, err := NewApp(ui.New(), &fakeHost{}, Options{})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()
	for name, err := range map[string]error{
		"SetTray":        app.SetTray(platform.TrayOptions{}),
		"OpenWindow":     app.OpenWindow(),
		"SetFrameless":   app.SetFrameless(true),
		"EnableDragDrop": app.EnableDragDrop(),
	} {
		if !errors.Is(err, platform.ErrUnsupported) {
			t.Fatalf("%s returned %v, want ErrUnsupported", name, err)
		}
	}
}

func TestSurfaceLifecycleAndSmokeRender(t *testing.T) {
	mgr := ui.New()
	root := widgets.NewPanel(ui.Vertical)
	root.Add(widgets.NewLabel("Hello Android"))
	mgr.SetRoot(root)

	host := &fakeHost{}
	var readyCount int
	app, err := NewApp(mgr, host, Options{
		OnReady: func(*App) { readyCount++ },
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()

	presenter := &fakePresenter{}
	app.presenter = presenter
	bridge := NewBridge(app)

	const winPtr int64 = 0x12345678
	bridge.OnSurfaceCreated(winPtr, 600, 1200, 2.0)
	if readyCount != 1 {
		t.Fatalf("OnReady called %d times, want 1", readyCount)
	}
	if host.frameRequests.Load() != 1 {
		t.Fatalf("expected 1 coalesced RequestFrame, got %d", host.frameRequests.Load())
	}

	_ = bridge.OnFrame(16_000_000)
	if presenter.presents != 1 {
		t.Fatalf("presents = %d, want 1", presenter.presents)
	}
	if presenter.lastWindow != uintptr(winPtr) || presenter.lastWidth != 600 || presenter.lastHeight != 1200 {
		t.Fatalf("unexpected present target: win=%x size=%dx%d", presenter.lastWindow, presenter.lastWidth, presenter.lastHeight)
	}
	if !presenter.nonZeroPixel {
		t.Fatalf("expected smoke renderer to produce non-zero pixels")
	}
	if app.logicalWidth != 300 || app.logicalHeight != 600 {
		t.Fatalf("logical size = %dx%d, want 300x600 at density 2.0", app.logicalWidth, app.logicalHeight)
	}

	bridge.OnSurfaceChanged(800, 400, 2.0)
	_ = bridge.OnFrame(32_000_000)
	if presenter.lastWidth != 800 || presenter.lastHeight != 400 {
		t.Fatalf("resized target = %dx%d, want 800x400", presenter.lastWidth, presenter.lastHeight)
	}

	bridge.OnSurfaceDestroyed()
	if len(presenter.released) != 1 || presenter.released[0] != uintptr(winPtr) {
		t.Fatalf("expected ANativeWindow release for %x, got %v", winPtr, presenter.released)
	}
	if bridge.OnFrame(48_000_000) {
		t.Fatalf("OnFrame should return false when surface is destroyed")
	}
}

func TestTouchRoutingAndCancel(t *testing.T) {
	mgr := ui.New()
	clicks := 0
	btn := widgets.NewButton("Tap me", func() { clicks++ })
	root := widgets.NewPanel(ui.Vertical)
	root.Add(btn)
	mgr.SetRoot(root)

	host := &fakeHost{}
	app, err := NewApp(mgr, host, Options{})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()
	app.presenter = &fakePresenter{}
	bridge := NewBridge(app)

	bridge.OnSurfaceCreated(1, 400, 200, 2.0)
	bridge.OnFrame(16_000_000)

	rect := btn.UIState().Bounds()
	px := (rect.X + rect.W/2) * 2.0
	py := (rect.Y + rect.H/2) * 2.0

	// Cancelled touch should not fire click.
	bridge.OnTouch(ActionDown, 0, px, py)
	bridge.OnTouch(ActionCancel, 0, px, py)
	if clicks != 0 {
		t.Fatalf("cancelled touch triggered click (%d)", clicks)
	}

	// Normal tap should fire click.
	bridge.OnTouch(ActionDown, 0, px, py)
	bridge.OnTouch(ActionUp, 0, px, py)
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
}

func TestInsetsAndBackPressed(t *testing.T) {
	mgr := ui.New()
	mgr.SetRoot(widgets.NewPanel(ui.Vertical))

	host := &fakeHost{}
	var gotInsets Insets
	backCalled := false
	app, err := NewApp(mgr, host, Options{
		OnInsetsChanged: func(in Insets) { gotInsets = in },
		OnBackPressed:   func() bool { backCalled = true; return true },
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()
	app.presenter = &fakePresenter{}
	bridge := NewBridge(app)

	bridge.OnSurfaceCreated(1, 400, 800, 2.0)
	bridge.OnInsetsChanged(48, 0, 32, 0, 600)
	if gotInsets.Top != 24 || gotInsets.Bottom != 16 || gotInsets.IMEBottom != 300 {
		t.Fatalf("unexpected logical insets: %+v", gotInsets)
	}

	if !bridge.OnBackPressed() || !backCalled {
		t.Fatalf("expected OnBackPressed callback to handle back")
	}
}

func TestInsetsRecomputedOnSurfaceCreatedAndScaleChange(t *testing.T) {
	mgr := ui.New()
	mgr.SetRoot(widgets.NewPanel(ui.Vertical))

	host := &fakeHost{}
	var lastInsets Insets
	app, err := NewApp(mgr, host, Options{
		OnInsetsChanged: func(in Insets) { lastInsets = in },
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()
	app.presenter = &fakePresenter{}
	bridge := NewBridge(app)

	// Simulate NativeFormsView.attachBridge() calling requestApplyInsets()
	// before SurfaceHolder.Callback.surfaceCreated() provides display density.
	bridge.OnInsetsChanged(108, 0, 72, 0, 0)
	if app.Insets().Top != 108 || app.Insets().Bottom != 72 {
		t.Fatalf("pre-surface insets = %+v, want top=108 bottom=72 at default density 1.0", app.Insets())
	}

	// Surface arrives with density=3.0 -> raw pixel insets must be rescaled to dp (36, 24).
	bridge.OnSurfaceCreated(1, 1080, 2400, 3.0)
	if lastInsets.Top != 36 || lastInsets.Bottom != 24 {
		t.Fatalf("post-surface OnInsetsChanged = %+v, want top=36 bottom=24", lastInsets)
	}
	if safe := mgr.SafeAreaInsets(); safe.Top != 36 || safe.Bottom != 24 {
		t.Fatalf("SafeAreaInsets = %+v, want top=36 bottom=24", safe)
	}

	// FontScale=1.5 -> render scale = 3.0 * 1.5 = 4.5 -> top=24, bottom=16.
	bridge.OnConfigurationChanged(true, 1.5)
	if lastInsets.Top != 24 || lastInsets.Bottom != 16 {
		t.Fatalf("post-fontScale OnInsetsChanged = %+v, want top=24 bottom=16", lastInsets)
	}
}
