package vulkan

import (
	"errors"
	"image"
	"strings"
	"testing"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

type mockRenderer struct {
	device           uintptr
	framesInFlight   uint32
	currentFrame     uint32
	swapchainFormat  uint32
	nextBufferHandle uint64
	nextTextureID    int
	failBuffer       bool
	failMap          bool
	failTexture      bool
	textureReady     bool
	completedSerial  uint64
	useCompleted     bool
	destroyedBuffers []uint64
	destroyedTex     []uint32
	mappedBuf        []byte
}

func newMockRenderer() *mockRenderer {
	return &mockRenderer{
		framesInFlight:   2,
		swapchainFormat:  44,
		nextBufferHandle: 100,
		nextTextureID:    1,
		textureReady:     true,
	}
}

func (m *mockRenderer) Device() uintptr            { return m.device }
func (m *mockRenderer) QuadPipelineLayout() uint64 { return 1 }
func (m *mockRenderer) FramesInFlight() uint32     { return m.framesInFlight }
func (m *mockRenderer) SwapchainFormat() uint32    { return m.swapchainFormat }
func (m *mockRenderer) SwapRenderPass() uint64     { return 1 }
func (m *mockRenderer) QuadSetLayout() uint64      { return 1 }
func (m *mockRenderer) DefaultSampler() uint64     { return 1 }
func (m *mockRenderer) CurrentFrameIndex() uint32  { return m.currentFrame }
func (m *mockRenderer) DescriptorPool() uint64     { return 1 }

func (m *mockRenderer) CreateBufferHelper(size uint64, usage, props uint32) (uint64, uint64) {
	if m.failBuffer {
		return 0, 0
	}
	m.nextBufferHandle++
	return m.nextBufferHandle, m.nextBufferHandle + 1000
}

func (m *mockRenderer) MapBufferHelper(buffer, offset, size uint64) unsafe.Pointer {
	if m.failMap {
		return nil
	}
	if uint64(len(m.mappedBuf)) < size {
		m.mappedBuf = make([]byte, size)
	}
	return unsafe.Pointer(&m.mappedBuf[0])
}

func (m *mockRenderer) CreateTexture(name string, img image.Image) int {
	if m.failTexture {
		return 0
	}
	id := m.nextTextureID
	m.nextTextureID++
	return id
}

func (m *mockRenderer) TextureImageViewByID(id uint32) (uint64, bool) {
	if id == 0 {
		return 0, false
	}
	return uint64(id) + 500, true
}

func (m *mockRenderer) DestroyTexture(id uint32) {
	m.destroyedTex = append(m.destroyedTex, id)
}

func (m *mockRenderer) TextureReady(id uint32) bool {
	return m.textureReady && id != 0
}

func (m *mockRenderer) DestroyBufferHelper(handle uint64) {
	m.destroyedBuffers = append(m.destroyedBuffers, handle)
}

func (m *mockRenderer) CompletedUISerial() uint64 {
	if m.useCompleted {
		return m.completedSerial
	}
	return 0
}

func TestNewValidationErrors(t *testing.T) {
	shaders := ShaderPaths{Vertex: "hud.vert.spv", Fragment: "hud.frag.spv"}

	if _, err := New(nil, shaders); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("New(nil) error = %v, want vulkan: prefix", err)
	}
	if _, err := New(newMockRenderer(), ShaderPaths{}); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("New(empty shaders) error = %v, want vulkan: prefix", err)
	}

	zeroFrames := newMockRenderer()
	zeroFrames.framesInFlight = 0
	if _, err := New(zeroFrames, shaders); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("New(0 frames) error = %v, want vulkan: prefix", err)
	}

	failBuf := newMockRenderer()
	failBuf.failBuffer = true
	if _, err := New(failBuf, shaders); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("New(failBuffer) error = %v, want vulkan: prefix", err)
	}

	failMap := newMockRenderer()
	failMap.failMap = true
	if _, err := New(failMap, shaders); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("New(failMap) error = %v, want vulkan: prefix", err)
	}
	if len(failMap.destroyedBuffers) != 1 {
		t.Fatalf("expected failed initSurface to destroy allocated buffer, got %v", failMap.destroyedBuffers)
	}

	failTex := newMockRenderer()
	failTex.failTexture = true
	if _, err := New(failTex, shaders); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("New(failTexture) error = %v, want vulkan: prefix", err)
	}
}

func TestRenderListValidationAndNilSafety(t *testing.T) {
	var nilBackend *Backend
	if nilBackend.SubmittedSerial() != 0 {
		t.Fatal("nil Backend.SubmittedSerial() != 0")
	}
	nilBackend.Destroy()

	// Closed backend rejects non-empty display list.
	closed := &Backend{}
	list, err := render.Freeze(core.Frame{
		Width:  100,
		Height: 100,
		Commands: []core.DrawCommand{
			{Kind: core.CommandQuad, Rect: core.Rect{W: 10, H: 10}, Clip: core.Rect{W: 100, H: 100}, Tint: core.RGBA(255, 0, 0, 255)},
		},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.RenderList(0, nil); err != nil {
		t.Fatalf("RenderList(nil) = %v, want nil", err)
	}
	if err := closed.RenderList(0, list); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("closed RenderList error = %v, want vulkan: prefix", err)
	}

	// Unready resources rejected cleanly without touching Vulkan C calls.
	mock := newMockRenderer()
	mock.textureReady = false
	b := &Backend{
		renderer:       mock,
		textures:       render.NewTextureCache(1 << 20),
		glyphAtlas:     render.NewGlyphAtlas(64),
		pipeline:       1,
		imagePipeline:  2,
		pipelineFormat: mock.swapchainFormat,
		atlasTextureID: 1,
	}
	if err := b.RenderList(0, list); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("unready RenderList error = %v, want vulkan: prefix", err)
	}

	// Out-of-range frame index rejected cleanly.
	mock.textureReady = true
	mock.currentFrame = mock.framesInFlight
	b.mapped = mock.MapBufferHelper(1, 0, 64*uint64(vertexSize))
	b.frameCapacity = 64
	b.frameStride = 64 * uint64(vertexSize)
	if err := b.RenderList(0, list); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("frame index out of range error = %v, want vulkan: prefix", err)
	}

	b.Destroy()
	if b.renderer != nil || b.textures != nil || b.glyphImage != nil {
		t.Fatal("Destroy did not clear backend state")
	}
}

func TestEnsureVertexCapacityGrowthAndRetirement(t *testing.T) {
	mock := newMockRenderer()
	mock.useCompleted = true
	b := &Backend{
		renderer:      mock,
		buffer:        50,
		frameCapacity: 16,
		frameStride:   16 * uint64(vertexSize),
		serial:        3,
	}

	if err := b.ensureVertexCapacity(10); err != nil {
		t.Fatalf("ensureVertexCapacity(10) = %v", err)
	}
	if b.buffer != 50 || len(b.retiredBuffers) != 0 {
		t.Fatal("unexpected buffer reallocation when capacity was sufficient")
	}

	if err := b.ensureVertexCapacity(40); err != nil {
		t.Fatalf("ensureVertexCapacity(40) = %v", err)
	}
	if b.frameCapacity < 40 || b.buffer == 50 || len(b.retiredBuffers) != 1 || b.retiredBuffers[0].handle != 50 {
		t.Fatalf("unexpected growth state: cap=%d buf=%d retired=%+v", b.frameCapacity, b.buffer, b.retiredBuffers)
	}

	// Not yet completed: buffer must stay retired.
	b.collectRetiredBuffers(2)
	if len(b.retiredBuffers) != 1 || len(mock.destroyedBuffers) != 0 {
		t.Fatal("retired buffer destroyed before GPU completion serial")
	}

	// Completed: retired buffer must be destroyed.
	b.collectRetiredBuffers(3)
	if len(b.retiredBuffers) != 0 || len(mock.destroyedBuffers) != 1 || mock.destroyedBuffers[0] != 50 {
		t.Fatalf("retired buffer not collected: retired=%+v destroyed=%v", b.retiredBuffers, mock.destroyedBuffers)
	}
}

func TestGlyphImageReuseAndWarningHook(t *testing.T) {
	var warnings []error
	b := &Backend{
		glyphAtlas: render.NewGlyphAtlas(32),
		OnWarning:  func(err error) { warnings = append(warnings, err) },
	}
	b.warn(errors.New("vulkan: test warning"))
	if len(warnings) != 1 {
		t.Fatalf("OnWarning received %d errors, want 1", len(warnings))
	}

	// Simulate first glyph atlas upload allocating glyphImage once.
	mask := []byte{10, 20, 30, 40}
	if _, ok := b.glyphAtlas.Place(&image.Alpha{Pix: mask, Stride: 2, Rect: image.Rect(0, 0, 2, 2)}); !ok {
		t.Fatal("failed to acquire glyph in atlas")
	}
	syncGlyph := func() {
		if dirty, sheet, stride := b.glyphAtlas.TakeDirtySheet(); !dirty.Empty() && len(sheet) > 0 {
			size := b.glyphAtlas.Size()
			snap := b.glyphImage
			if snap == nil || snap.Rect.Dx() != size || snap.Rect.Dy() != size {
				snap = image.NewNRGBA(image.Rect(0, 0, size, size))
				b.glyphImage = snap
			} else {
				clear(snap.Pix)
			}
			for y := 0; y < size; y++ {
				srcRow := sheet[y*stride : y*stride+size]
				dstRow := snap.Pix[y*snap.Stride : y*snap.Stride+size*4]
				for x, a := range srcRow {
					if a != 0 {
						di := x * 4
						dstRow[di], dstRow[di+1], dstRow[di+2], dstRow[di+3] = 255, 255, 255, a
					}
				}
			}
		}
	}
	syncGlyph()
	firstPtr := b.glyphImage
	if firstPtr == nil {
		t.Fatal("expected glyphImage to be allocated")
	}

	// Second update must reuse the exact same *image.NRGBA buffer.
	mask2 := []byte{50, 60, 70, 80}
	if _, ok := b.glyphAtlas.Place(&image.Alpha{Pix: mask2, Stride: 2, Rect: image.Rect(0, 0, 2, 2)}); !ok {
		t.Fatal("failed to acquire second glyph in atlas")
	}
	syncGlyph()
	if b.glyphImage != firstPtr {
		t.Fatal("glyphImage buffer was reallocated instead of reused")
	}
}

func TestRecoverDeviceValidation(t *testing.T) {
	b := &Backend{}
	if err := b.RecoverDevice(nil); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("RecoverDevice(nil) = %v, want vulkan: prefix", err)
	}
	zero := newMockRenderer()
	zero.framesInFlight = 0
	if err := b.RecoverDevice(zero); err == nil || !strings.HasPrefix(err.Error(), "vulkan:") {
		t.Fatalf("RecoverDevice(0 frames) = %v, want vulkan: prefix", err)
	}
}
