package android

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"sync"
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
	"github.com/banditmoscow1337/nativeforms/widgets"
)

type fakeGPUBackend struct {
	mu          sync.Mutex
	name        string
	attachCalls int
	detachCalls int
	renderCalls int
	closeCalls  int
	lastWindow  uintptr
	lastWidth   int
	lastHeight  int
	lastScale   float32
	attachErr   error
	renderErr   error
	stats       ui.RenderStats
	events      []string
}

func (g *fakeGPUBackend) Kind() render.Kind { return render.Hardware }

func (g *fakeGPUBackend) BackendName() string {
	if g.name != "" {
		return g.name
	}
	return "vulkan/android"
}

func (g *fakeGPUBackend) AttachSurface(window uintptr, width, height int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.attachCalls++
	g.lastWindow = window
	g.lastWidth = width
	g.lastHeight = height
	g.events = append(g.events, "attach")
	return g.attachErr
}

func (g *fakeGPUBackend) DetachSurface() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.detachCalls++
	g.lastWindow = 0
	g.events = append(g.events, "detach")
}

func (g *fakeGPUBackend) SetDrawableSize(width, height int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lastWidth = width
	g.lastHeight = height
}

func (g *fakeGPUBackend) Render(frame ui.Frame, target *image.RGBA) error {
	return g.RenderAtScale(frame, target, 1)
}

func (g *fakeGPUBackend) RenderAtScale(frame ui.Frame, _ *image.RGBA, scale float32) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.renderCalls++
	g.lastScale = scale
	g.events = append(g.events, "render")
	return g.renderErr
}

func (g *fakeGPUBackend) RenderStats() ui.RenderStats {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.stats
}

func (g *fakeGPUBackend) Close() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.closeCalls++
	g.events = append(g.events, "close")
	return nil
}

var _ gpuBackend = (*fakeGPUBackend)(nil)

func TestEmbeddedSPIRVShaders(t *testing.T) {
	const spirvMagic uint32 = 0x07230203
	shaders := map[string][]byte{
		"native.vert.spv":       nativeVertSPV,
		"native_atlas.frag.spv": nativeAtlasFragSPV,
		"native_image.frag.spv": nativeImageFragSPV,
	}
	for name, data := range shaders {
		if len(data) < 20 {
			t.Fatalf("%s too small: %d bytes", name, len(data))
		}
		if len(data)%4 != 0 {
			t.Fatalf("%s length %d is not 4-byte aligned", name, len(data))
		}
		if got := binary.LittleEndian.Uint32(data[:4]); got != spirvMagic {
			t.Fatalf("%s magic = 0x%08x, want 0x%08x", name, got, spirvMagic)
		}
	}
}

func TestImageToPremultipliedRGBAAndBatchFontDetection(t *testing.T) {
	if _, _, _, err := imageToPremultipliedRGBA(nil); err == nil {
		t.Fatalf("expected error for nil image")
	}

	nrgba := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	nrgba.SetNRGBA(0, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	pix, w, h, err := imageToPremultipliedRGBA(nrgba)
	if err != nil || w != 1 || h != 1 || len(pix) != 4 {
		t.Fatalf("unexpected NRGBA conversion: w=%d h=%d len=%d err=%v", w, h, len(pix), err)
	}
	// 200*128/255 ≈ 100, 100*128/255 ≈ 50, 50*128/255 ≈ 25
	if pix[0] != 100 || pix[1] != 50 || pix[2] != 25 || pix[3] != 128 {
		t.Fatalf("premultiplied pixels = %v, want [100 50 25 128]", pix)
	}

	solidVerts := []ui.Vertex{{U: 0.0005, V: 0.0005}, {U: 0, V: 0}}
	if batchUsesBitmapFont(solidVerts, render.Batch{First: 0, Count: 2}) {
		t.Fatalf("solid white corner texel should not be classified as bitmap font")
	}
	textVerts := []ui.Vertex{{U: 0.25, V: 0.125}}
	if !batchUsesBitmapFont(textVerts, render.Batch{First: 0, Count: 1}) {
		t.Fatalf("glyph UV should be classified as bitmap font")
	}
}

func TestGPUBackendLifecycleAndSurfaceRecreation(t *testing.T) {
	mgr := ui.New()
	root := widgets.NewPanel(ui.Vertical)
	root.Add(widgets.NewLabel("Vulkan GPU"))
	mgr.SetRoot(root)

	gpu := &fakeGPUBackend{
		name:  "vulkan/android",
		stats: ui.RenderStats{Batches: 3, Vertices: 180},
	}
	host := &fakeHost{}
	app, err := newAppWithHardware(mgr, host, Options{Graphics: render.Auto}, func() (render.Backend, error) {
		return gpu, nil
	})
	if err != nil {
		t.Fatalf("newAppWithHardware: %v", err)
	}
	defer app.Quit()

	presenter := &fakePresenter{}
	app.presenter = presenter
	bridge := NewBridge(app)

	var lastFrame ui.FrameSample
	mgr.SetFrameObserver(func(m ui.FrameSample) { lastFrame = m })

	// First surface creation attaches GPU surface without allocating CPU framebuffer.
	const win1 int64 = 0x1001
	bridge.OnSurfaceCreated(win1, 1080, 2400, 3.0)
	if gpu.attachCalls != 1 || gpu.lastWindow != uintptr(win1) || gpu.lastWidth != 1080 || gpu.lastHeight != 2400 {
		t.Fatalf("unexpected GPU attach: calls=%d win=%x size=%dx%d", gpu.attachCalls, gpu.lastWindow, gpu.lastWidth, gpu.lastHeight)
	}

	bridge.OnFrame(16_000_000)
	if gpu.renderCalls != 1 || gpu.lastScale != 3.0 {
		t.Fatalf("expected 1 GPU render at scale 3.0, got calls=%d scale=%v", gpu.renderCalls, gpu.lastScale)
	}
	if presenter.presents != 0 {
		t.Fatalf("software presenter should not be called on GPU path, got %d", presenter.presents)
	}
	if app.framebuffer != nil {
		t.Fatalf("CPU framebuffer should remain nil on GPU path")
	}
	if lastFrame.Backend != "vulkan/android" || lastFrame.Batches != 3 || lastFrame.Vertices != 180 {
		t.Fatalf("unexpected frame trace: backend=%q batches=%d vertices=%d", lastFrame.Backend, lastFrame.Batches, lastFrame.Vertices)
	}

	// Orientation change updates GPU drawable size.
	bridge.OnSurfaceChanged(2400, 1080, 3.0)
	if gpu.lastWidth != 2400 || gpu.lastHeight != 1080 {
		t.Fatalf("expected resized GPU drawable 2400x1080, got %dx%d", gpu.lastWidth, gpu.lastHeight)
	}

	// Backgrounding detaches GPU surface BEFORE releasing ANativeWindow, keeping GPU device alive.
	bridge.OnSurfaceDestroyed()
	if gpu.detachCalls != 1 || gpu.closeCalls != 0 {
		t.Fatalf("expected DetachSurface without Close, got detach=%d close=%d", gpu.detachCalls, gpu.closeCalls)
	}
	if len(presenter.released) != 1 || presenter.released[0] != uintptr(win1) {
		t.Fatalf("expected ANativeWindow release for %x, got %v", win1, presenter.released)
	}

	// Foregrounding re-attaches a new ANativeWindow on the same GPU backend.
	const win2 int64 = 0x2002
	bridge.OnSurfaceCreated(win2, 1080, 2400, 3.0)
	if gpu.attachCalls != 2 || gpu.lastWindow != uintptr(win2) {
		t.Fatalf("expected second GPU attach for %x, got calls=%d win=%x", win2, gpu.attachCalls, gpu.lastWindow)
	}
	bridge.OnFrame(32_000_000)
	if gpu.renderCalls != 2 {
		t.Fatalf("expected 2 GPU renders after resume, got %d", gpu.renderCalls)
	}
}

func TestGPUBackendRuntimeFailoverToSoftware(t *testing.T) {
	mgr := ui.New()
	root := widgets.NewPanel(ui.Vertical)
	root.Add(widgets.NewLabel("Failover test"))
	mgr.SetRoot(root)

	gpu := &fakeGPUBackend{
		name:      "vulkan/android",
		renderErr: render.ErrDeviceLost,
	}
	host := &fakeHost{}
	app, err := newAppWithHardware(mgr, host, Options{Graphics: render.Auto}, func() (render.Backend, error) {
		return gpu, nil
	})
	if err != nil {
		t.Fatalf("newAppWithHardware: %v", err)
	}
	defer app.Quit()

	presenter := &fakePresenter{}
	app.presenter = presenter
	bridge := NewBridge(app)

	var lastFrame ui.FrameSample
	mgr.SetFrameObserver(func(m ui.FrameSample) { lastFrame = m })

	bridge.OnSurfaceCreated(0xABCD, 400, 300, 2.0)
	bridge.OnFrame(16_000_000)

	if gpu.closeCalls != 1 {
		t.Fatalf("expected failed GPU backend to be closed once, got %d", gpu.closeCalls)
	}
	if presenter.presents != 1 || !presenter.nonZeroPixel {
		t.Fatalf("expected same frame to render via software fallback, presents=%d nonZero=%v", presenter.presents, presenter.nonZeroPixel)
	}
	if lastFrame.Backend != "software/android" || lastFrame.FallbackReason == "" {
		t.Fatalf("expected software/android fallback trace, got backend=%q fallback=%q", lastFrame.Backend, lastFrame.FallbackReason)
	}

	// Subsequent frames stay on software without calling the closed GPU backend again.
	mgr.InvalidatePaint()
	bridge.OnFrame(32_000_000)
	if gpu.renderCalls != 1 {
		t.Fatalf("closed GPU backend should not be invoked again, calls=%d", gpu.renderCalls)
	}
	if presenter.presents != 2 {
		t.Fatalf("expected second frame via software presenter, got %d", presenter.presents)
	}
}

func TestGPUBackendAttachErrorFailsOverToSoftware(t *testing.T) {
	mgr := ui.New()
	root := widgets.NewPanel(ui.Vertical)
	root.Add(widgets.NewLabel("Attach failover"))
	mgr.SetRoot(root)

	gpu := &fakeGPUBackend{
		attachErr: errors.New("vkCreateAndroidSurfaceKHR failed"),
	}
	host := &fakeHost{}
	app, err := newAppWithHardware(mgr, host, Options{Graphics: render.Auto}, func() (render.Backend, error) {
		return gpu, nil
	})
	if err != nil {
		t.Fatalf("newAppWithHardware: %v", err)
	}
	defer app.Quit()

	presenter := &fakePresenter{}
	app.presenter = presenter
	bridge := NewBridge(app)

	bridge.OnSurfaceCreated(0xBEEF, 320, 240, 1.0)
	if gpu.closeCalls != 1 {
		t.Fatalf("expected GPU backend to close on AttachSurface error, got %d", gpu.closeCalls)
	}
	bridge.OnFrame(16_000_000)
	if presenter.presents != 1 {
		t.Fatalf("expected software render after attach failover, got %d", presenter.presents)
	}
}

func TestChoreographerIdleVsyncStopsAndWakesOnInvalidate(t *testing.T) {
	mgr := ui.New()
	root := widgets.NewPanel(ui.Vertical)
	root.Add(widgets.NewLabel("Idle test"))
	mgr.SetRoot(root)

	host := &fakeHost{}
	app, err := NewApp(mgr, host, Options{Graphics: render.Software})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()
	app.presenter = &fakePresenter{}
	bridge := NewBridge(app)

	bridge.OnSurfaceCreated(1, 300, 200, 1.0)
	// First frame renders the initial tree.
	needMore := bridge.OnFrame(16_000_000)
	if needMore {
		// One extra settle frame is allowed if layout triggered a second pass; drain it.
		needMore = bridge.OnFrame(32_000_000)
	}
	if needMore {
		t.Fatalf("expected OnFrame to return false when UI is completely idle")
	}

	beforeWake := host.frameRequests.Load()
	mgr.InvalidatePaint()
	if host.frameRequests.Load() <= beforeWake {
		t.Fatalf("expected Manager.InvalidatePaint to wake Choreographer via HostCallbacks.RequestFrame")
	}
}

func TestGPUBackendRotationAndBackgroundStress(t *testing.T) {
	mgr := ui.New()
	root := widgets.NewPanel(ui.Vertical)
	root.Add(widgets.NewLabel("Rotation & Background Stress"))
	mgr.SetRoot(root)

	gpu := &fakeGPUBackend{
		name:  "hardware/vulkan",
		stats: ui.RenderStats{Batches: 1, Vertices: 60},
	}
	host := &fakeHost{}
	app, err := newAppWithHardware(mgr, host, Options{Graphics: render.Auto}, func() (render.Backend, error) {
		return gpu, nil
	})
	if err != nil {
		t.Fatalf("newAppWithHardware: %v", err)
	}
	defer app.Quit()

	presenter := &fakePresenter{}
	app.presenter = presenter
	bridge := NewBridge(app)

	const cycles = 50
	now := int64(16_000_000)
	for i := 1; i <= cycles; i++ {
		win := int64(0x10000 + i)
		bridge.OnSurfaceCreated(win, 1080, 2400, 3.0)
		now += 16_000_000
		bridge.OnFrame(now)

		// Rotate to landscape and back to portrait.
		bridge.OnSurfaceChanged(2400, 1080, 3.0)
		now += 16_000_000
		bridge.OnFrame(now)

		bridge.OnSurfaceChanged(1080, 2400, 3.0)
		now += 16_000_000
		bridge.OnFrame(now)

		// Background app: must detach surface and release ANativeWindow while keeping GPU device alive.
		bridge.OnSurfaceDestroyed()
	}

	if gpu.attachCalls != cycles {
		t.Fatalf("attachCalls = %d, want %d", gpu.attachCalls, cycles)
	}
	if gpu.detachCalls != cycles {
		t.Fatalf("detachCalls = %d, want %d", gpu.detachCalls, cycles)
	}
	if gpu.closeCalls != 0 {
		t.Fatalf("GPU device must stay alive across background/rotation cycles, closeCalls = %d", gpu.closeCalls)
	}
	if len(presenter.released) != cycles {
		t.Fatalf("released ANativeWindows = %d, want %d", len(presenter.released), cycles)
	}
	if gpu.renderCalls != cycles*3 {
		t.Fatalf("renderCalls = %d, want %d", gpu.renderCalls, cycles*3)
	}
}

func BenchmarkAndroidBridgeGPUFrame(b *testing.B) {
	mgr := ui.New()
	root := widgets.NewPanel(ui.Vertical)
	root.Add(widgets.NewLabel("Steady-state GPU frame"))
	mgr.SetRoot(root)

	masks := render.NewGlyphAtlas(gpuAtlasSize)
	var mesh render.Mesh
	gpu := &fakeGPUBackend{name: "hardware/vulkan"}
	host := &fakeHost{}
	app, err := newAppWithHardware(mgr, host, Options{Graphics: render.Auto, DisableNativeTextShaper: true}, func() (render.Backend, error) {
		return gpu, nil
	})
	if err != nil {
		b.Fatalf("newAppWithHardware: %v", err)
	}
	defer app.Quit()

	bridge := NewBridge(app)
	bridge.OnSurfaceCreated(0x1, 1080, 2400, 3.0)
	// Warm up layout, glyph atlas, and mesh buffers.
	for i := 0; i < 4; i++ {
		mgr.InvalidatePaint()
		bridge.OnFrame(int64((i + 1) * 16_000_000))
		mesh, err = render.BuildFrame(mgr.Frame(), mesh, masks)
		if err != nil {
			b.Fatalf("BuildFrame warmup: %v", err)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	now := int64(100_000_000)
	for i := 0; i < b.N; i++ {
		now += 8_333_333
		mgr.InvalidatePaint()
		bridge.OnFrame(now)
		mesh, err = render.BuildFrame(mgr.Frame(), mesh, masks)
		if err != nil {
			b.Fatalf("BuildFrame: %v", err)
		}
	}
}
