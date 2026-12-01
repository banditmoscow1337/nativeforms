package vulkan

import (
	"fmt"
	"image"
	"strconv"
	"unsafe"

	"github.com/banditmoscow1337/minivk/vk"
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

const vertexSize = int(unsafe.Sizeof(core.Vertex{}))

// Compile-time ABI assertions verifying core.Vertex matches the GPU shader layout.
var (
	_ [32 - unsafe.Sizeof(core.Vertex{})]byte
	_ [unsafe.Sizeof(core.Vertex{}) - 32]byte
	_ [unsafe.Offsetof(core.Vertex{}.X) - 0]byte
	_ [unsafe.Offsetof(core.Vertex{}.U) - 8]byte
	_ [8 - unsafe.Offsetof(core.Vertex{}.U)]byte
	_ [unsafe.Offsetof(core.Vertex{}.R) - 16]byte
	_ [16 - unsafe.Offsetof(core.Vertex{}.R)]byte
)

const maxVertices = 64 * 1024
const vulkanGlyphAtlasSize = 1024

// Renderer adapts a host Vulkan engine to [Backend].
//
// CreateTexture must return a positive texture ID on success, or <= 0 on
// failure. Pipelines created by [Backend] expect:
//   - Vertex input binding 0 with 32-byte [core.Vertex] stride:
//     location 0 = vec2 position (offset 0),
//     location 1 = vec2 UV (offset 8),
//     location 2 = vec4 RGBA color (offset 16).
//   - Descriptor set 0, binding 0 as VK_DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER
//     matching QuadSetLayout and QuadPipelineLayout.
//   - Dynamic viewport and scissor states and no push constants.
type Renderer interface {
	Device() uintptr
	QuadPipelineLayout() uint64
	FramesInFlight() uint32
	CreateBufferHelper(size uint64, usage, props uint32) (uint64, uint64)
	MapBufferHelper(buffer, offset, size uint64) unsafe.Pointer
	CreateTexture(name string, img image.Image) int
	SwapchainFormat() uint32
	SwapRenderPass() uint64
	QuadSetLayout() uint64
	DefaultSampler() uint64
	TextureImageViewByID(id uint32) (uint64, bool)
	DestroyTexture(uint32)
	TextureReady(id uint32) bool
	CurrentFrameIndex() uint32
	DestroyBufferHelper(uint64)
	DescriptorPool() uint64
}

// ShaderPaths locates the compiled SPIR-V vertex and fragment shaders used by
// [Backend] graphics pipelines (both expecting entry point "main").
type ShaderPaths struct{ Vertex, Fragment string }

// Backend renders nativeForms UI frames and display lists into a host Vulkan
// command buffer.
type Backend struct {
	renderer                                        Renderer
	shaders                                         ShaderPaths
	device                                          uintptr
	pipeline, pipelineLayout, descriptorSet, buffer uint64
	imagePipeline, nearestSampler, linearSampler    uint64
	textures                                        *render.TextureCache
	descriptors                                     map[descriptorKey]uint64
	setsByTexture                                   map[uint32][]uint64
	serial                                          uint64
	pipelineFormat                                  uint32
	mapped                                          unsafe.Pointer
	frameStride                                     uint64
	frameCapacity                                   int
	atlasTextureID                                  uint32
	glyphAtlas                                      *render.GlyphAtlas
	glyphVersion                                    uint64
	glyphKey                                        render.TextureKey
	glyphImage                                      *image.NRGBA
	batchSets                                       []uint64
	retiredBuffers                                  []retiredBuffer
	mesh                                            render.Mesh
	// OnWarning, if non-nil, receives non-fatal cleanup errors from Destroy
	// and texture retirement instead of writing to the standard logger.
	OnWarning func(error)
}

func (backend *Backend) warn(err error) {
	if backend != nil && backend.OnWarning != nil && err != nil {
		backend.OnWarning(err)
	}
}

type retiredBuffer struct {
	handle uint64
	serial uint64
}

type descriptorKey struct {
	texture uint32
	filter  core.ImageFilter
}

// SubmittedSerial is the sequence assigned to the latest RenderList call.
// An engine implementing CompletedUISerial must report completion in this
// sequence, after the submission fence signals.
func (backend *Backend) SubmittedSerial() uint64 {
	if backend == nil {
		return 0
	}
	return backend.serial
}

// New initializes a Vulkan UI [Backend] using renderer and compiled SPIR-V
// shaders.
func New(renderer Renderer, shaders ShaderPaths) (*Backend, error) {
	if renderer == nil || shaders.Vertex == "" || shaders.Fragment == "" {
		return nil, fmt.Errorf("vulkan: renderer and shader paths are required")
	}
	if renderer.FramesInFlight() == 0 {
		return nil, fmt.Errorf("vulkan: renderer has no frames in flight")
	}
	backend := &Backend{renderer: renderer, shaders: shaders,
		textures: render.NewTextureCache(64 << 20), descriptors: make(map[descriptorKey]uint64),
		setsByTexture: make(map[uint32][]uint64), glyphAtlas: render.NewGlyphAtlas(vulkanGlyphAtlasSize)}
	if err := backend.initSurface(); err != nil {
		backend.Destroy()
		return nil, err
	}
	return backend, nil
}

// Render freezes frame into a display list and records draw commands into
// commandBuffer.
func (backend *Backend) Render(commandBuffer uintptr, frame core.Frame) error {
	if frame.Width <= 0 || frame.Height <= 0 || len(frame.Commands) == 0 {
		return nil
	}
	list, err := render.Freeze(frame, nil)
	if err != nil {
		return err
	}
	return backend.RenderList(commandBuffer, list)
}

// RenderList consumes a stable frame independently of Manager's reused buffer.
func (backend *Backend) RenderList(commandBuffer uintptr, list *render.DisplayList) error {
	if list == nil || list.Size().X <= 0 || list.Size().Y <= 0 {
		return nil
	}
	if backend.renderer == nil || backend.textures == nil {
		return fmt.Errorf("vulkan: UI backend is closed")
	}
	if err := backend.ensurePipeline(); err != nil {
		return err
	}
	if backend.mapped == nil || !backend.renderer.TextureReady(backend.atlasTextureID) {
		return fmt.Errorf("vulkan: UI resources are unavailable")
	}
	var err error
	hadPriorGlyphs := backend.glyphAtlas.EntryCount() > 0
	prevOverflows := backend.glyphAtlas.Overflows()
	backend.mesh, err = render.BuildWithAtlas(list, backend.mesh, backend.glyphAtlas)
	if err != nil {
		return err
	}
	if backend.glyphAtlas.Overflows() > prevOverflows && hadPriorGlyphs {
		backend.glyphAtlas.Reset()
		backend.mesh, err = render.BuildWithAtlas(list, backend.mesh, backend.glyphAtlas)
		if err != nil {
			return err
		}
	}
	if len(backend.mesh.Vertices) == 0 {
		return nil
	}
	if err := backend.ensureVertexCapacity(len(backend.mesh.Vertices)); err != nil {
		return err
	}
	if backend.renderer.CurrentFrameIndex() >= backend.renderer.FramesInFlight() {
		return fmt.Errorf("vulkan: frame index out of range")
	}
	backend.serial++
	completed := backend.completedSerial()
	backend.collectRetiredBuffers(completed)
	for _, texture := range backend.textures.Collect(completed) {
		backend.retireTexture(texture)
	}
	if dirty, sheet, stride := backend.glyphAtlas.TakeDirtySheet(); !dirty.Empty() && len(sheet) > 0 {
		size := backend.glyphAtlas.Size()
		snap := backend.glyphImage
		if snap == nil || snap.Rect.Dx() != size || snap.Rect.Dy() != size {
			snap = image.NewNRGBA(image.Rect(0, 0, size, size))
			backend.glyphImage = snap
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
		backend.glyphVersion++
		backend.glyphKey = render.TextureKey{ID: render.MaskTexture.ID, Version: backend.glyphVersion}
		backend.textures.Request(backend.glyphKey, backend.glyphImage, backend.serial)
	}
	for _, batch := range backend.mesh.Batches {
		if batch.Image != nil {
			backend.textures.Request(batch.Texture, batch.Image, backend.serial)
		} else if batch.Texture == render.MaskTexture && backend.glyphImage != nil {
			backend.textures.Request(backend.glyphKey, backend.glyphImage, backend.serial)
		}
	}
	backend.textures.Trim(backend.serial)
	for _, upload := range backend.textures.DrainUploads() {
		name := "__ui_image_" + strconv.FormatUint(upload.Key.ID, 10) + "_" + strconv.FormatUint(upload.Key.Version, 10)
		id := backend.renderer.CreateTexture(name, upload.Image)
		if id <= 0 {
			return fmt.Errorf("vulkan: upload UI image %s failed", name)
		}
		if !backend.textures.Commit(upload, uint32(id)) {
			backend.renderer.DestroyTexture(uint32(id))
			return fmt.Errorf("vulkan: stale UI image upload %s", name)
		}
	}
	if cap(backend.batchSets) < len(backend.mesh.Batches) {
		backend.batchSets = make([]uint64, len(backend.mesh.Batches))
	} else {
		backend.batchSets = backend.batchSets[:len(backend.mesh.Batches)]
	}
	sets := backend.batchSets
	for i, batch := range backend.mesh.Batches {
		sets[i] = backend.descriptorSet
		if batch.Texture == render.MaskTexture {
			if backend.glyphImage == nil {
				return fmt.Errorf("vulkan: UI glyph atlas is not initialized")
			}
			id, resident := backend.textures.Request(backend.glyphKey, backend.glyphImage, backend.serial)
			if !resident || !backend.renderer.TextureReady(id) {
				return fmt.Errorf("vulkan: UI glyph atlas %d is not ready", backend.glyphVersion)
			}
			sets[i], err = backend.descriptorFor(id, core.FilterBilinear)
			if err != nil {
				return err
			}
			continue
		}
		if batch.Image == nil {
			continue
		}
		id, resident := backend.textures.Request(batch.Texture, batch.Image, backend.serial)
		if !resident || !backend.renderer.TextureReady(id) {
			return fmt.Errorf("vulkan: UI image %d/%d is not ready", batch.Texture.ID, batch.Texture.Version)
		}
		sets[i], err = backend.descriptorFor(id, batch.Filter)
		if err != nil {
			return err
		}
	}
	bytesToCopy := len(backend.mesh.Vertices) * vertexSize
	bufferOffset := uint64(backend.renderer.CurrentFrameIndex()) * backend.frameStride
	destination := unsafe.Add(backend.mapped, uintptr(bufferOffset))
	copy(
		unsafe.Slice((*byte)(destination), bytesToCopy),
		unsafe.Slice((*byte)(unsafe.Pointer(&backend.mesh.Vertices[0])), bytesToCopy),
	)

	viewport := vk.VkViewport{Width: float32(list.Size().X), Height: float32(list.Size().Y), MinDepth: 0, MaxDepth: 1}
	scissor := vk.VkRect2D{Extent: vk.VkExtent2D{Width: uint32(list.Size().X), Height: uint32(list.Size().Y)}}
	vk.VkCmdSetViewport(commandBuffer, 0, 1, &viewport)
	vk.VkCmdSetScissor(commandBuffer, 0, 1, &scissor)
	vk.VkCmdBindVertexBuffers(commandBuffer, 0, 1, &backend.buffer, &bufferOffset)
	var lastPipeline, lastSet uint64
	for i, batch := range backend.mesh.Batches {
		pipeline := backend.pipeline
		if batch.Image != nil {
			pipeline = backend.imagePipeline
		}
		if pipeline != lastPipeline {
			vk.VkCmdBindPipeline(commandBuffer, vk.VK_PIPELINE_BIND_POINT_GRAPHICS, pipeline)
			lastPipeline = pipeline
		}
		if sets[i] != lastSet {
			vk.VkCmdBindDescriptorSets(commandBuffer, vk.VK_PIPELINE_BIND_POINT_GRAPHICS,
				backend.pipelineLayout, 0, 1, &sets[i], 0, nil)
			lastSet = sets[i]
		}
		vk.VkCmdDraw(commandBuffer, uint32(batch.Count), 1, uint32(batch.First), 0)
	}
	return nil
}

func (backend *Backend) completedSerial() uint64 {
	if fence, ok := backend.renderer.(interface{ CompletedUISerial() uint64 }); ok {
		return fence.CompletedUISerial()
	}
	frames := uint64(backend.renderer.FramesInFlight())
	if backend.serial > frames {
		return backend.serial - frames
	}
	return 0
}

func (backend *Backend) collectRetiredBuffers(completed uint64) {
	remaining := backend.retiredBuffers[:0]
	for _, rb := range backend.retiredBuffers {
		if rb.serial <= completed {
			backend.renderer.DestroyBufferHelper(rb.handle)
		} else {
			remaining = append(remaining, rb)
		}
	}
	backend.retiredBuffers = remaining
}

// A text mask can produce many small triangles. Grow the buffer when needed,
// deferring destruction of the old buffer until in-flight frames complete.
func (backend *Backend) ensureVertexCapacity(required int) error {
	if required <= backend.frameCapacity {
		return nil
	}
	capacity := required
	if backend.frameCapacity <= int(^uint(0)>>1)/2 {
		capacity = max(capacity, backend.frameCapacity*2)
	}
	frames := uint64(backend.renderer.FramesInFlight())
	if uint64(capacity) > ^uint64(0)/uint64(vertexSize)/frames {
		return fmt.Errorf("vulkan: UI vertex buffer size overflow: %d vertices", required)
	}
	stride := uint64(capacity) * uint64(vertexSize)
	buffer, _ := backend.renderer.CreateBufferHelper(stride*frames,
		vk.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
		vk.VK_MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.VK_MEMORY_PROPERTY_HOST_COHERENT_BIT)
	if buffer == 0 {
		return fmt.Errorf("vulkan: failed to grow UI vertex buffer for %d vertices", required)
	}
	mapped := backend.renderer.MapBufferHelper(buffer, 0, stride*frames)
	if mapped == nil {
		backend.renderer.DestroyBufferHelper(buffer)
		return fmt.Errorf("vulkan: failed to map grown UI vertex buffer")
	}
	if backend.buffer != 0 {
		backend.retiredBuffers = append(backend.retiredBuffers, retiredBuffer{
			handle: backend.buffer,
			serial: backend.serial,
		})
	}
	backend.buffer, backend.mapped = buffer, mapped
	backend.frameStride, backend.frameCapacity = stride, capacity
	return nil
}

// Destroy waits for device idle and releases all Vulkan pipelines, samplers,
// buffers, and descriptor sets owned by backend.
func (backend *Backend) Destroy() {
	if backend == nil || backend.renderer == nil {
		return
	}
	if backend.device != 0 {
		if result := vk.VkDeviceWaitIdle(backend.device); result != vk.VK_SUCCESS {
			backend.warn(fmt.Errorf("vulkan: wait for UI cleanup: %d", result))
		}
	}
	if backend.textures != nil {
		for _, texture := range backend.textures.Close() {
			backend.retireTexture(texture)
		}
		backend.textures = nil
	}
	for _, rb := range backend.retiredBuffers {
		if rb.handle != 0 {
			backend.renderer.DestroyBufferHelper(rb.handle)
		}
	}
	backend.retiredBuffers = nil
	if backend.buffer != 0 {
		backend.renderer.DestroyBufferHelper(backend.buffer)
		backend.buffer = 0
		backend.mapped = nil
	}
	if backend.pipeline != 0 {
		if backend.device != 0 {
			vk.VkDestroyPipeline(backend.device, backend.pipeline, 0)
		}
		backend.pipeline = 0
		backend.pipelineFormat = 0
	}
	if backend.imagePipeline != 0 {
		if backend.device != 0 {
			vk.VkDestroyPipeline(backend.device, backend.imagePipeline, 0)
		}
		backend.imagePipeline = 0
	}
	if backend.descriptorSet != 0 {
		if backend.device != 0 {
			if result := vk.VkFreeDescriptorSets(
				backend.device, backend.renderer.DescriptorPool(), 1, &backend.descriptorSet,
			); result != vk.VK_SUCCESS {
				backend.warn(fmt.Errorf("vulkan: free UI descriptor set: %d", result))
			}
		}
		backend.descriptorSet = 0
	}
	if backend.atlasTextureID != 0 {
		backend.renderer.DestroyTexture(backend.atlasTextureID)
		backend.atlasTextureID = 0
	}
	if backend.nearestSampler != 0 {
		if backend.device != 0 {
			vk.VkDestroySampler(backend.device, backend.nearestSampler, 0)
		}
		backend.nearestSampler = 0
	}
	if backend.linearSampler != 0 {
		if backend.device != 0 {
			vk.VkDestroySampler(backend.device, backend.linearSampler, 0)
		}
		backend.linearSampler = 0
	}
	backend.glyphImage = nil
	backend.batchSets = nil
	backend.device = 0
	backend.renderer = nil
}

// RecoverDevice is called after the owner recreates a lost Vulkan device.
// Old Vulkan handles are invalid and must not be destroyed on the new device;
// immutable CPU images are reuploaded when next referenced by RenderList.
func (backend *Backend) RecoverDevice(renderer Renderer) error {
	if backend == nil || renderer == nil || renderer.FramesInFlight() == 0 {
		return fmt.Errorf("vulkan: UI recovery needs a live renderer")
	}
	backend.renderer = renderer
	backend.device = 0
	backend.pipeline, backend.imagePipeline, backend.descriptorSet = 0, 0, 0
	backend.buffer, backend.mapped, backend.atlasTextureID = 0, nil, 0
	backend.nearestSampler, backend.linearSampler = 0, 0
	backend.pipelineFormat = 0
	backend.descriptors = make(map[descriptorKey]uint64)
	backend.setsByTexture = make(map[uint32][]uint64)
	backend.retiredBuffers = nil
	backend.glyphImage = nil
	if backend.glyphAtlas == nil {
		backend.glyphAtlas = render.NewGlyphAtlas(vulkanGlyphAtlasSize)
	} else {
		backend.glyphAtlas.Reset()
	}
	if backend.textures == nil {
		backend.textures = render.NewTextureCache(64 << 20)
	} else {
		backend.textures.DeviceLost()
	}
	if err := backend.initSurface(); err != nil {
		backend.Destroy()
		return err
	}
	return nil
}
