package vksurface

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"github.com/banditmoscow1337/minivk/vk"
	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

// Compile-time ABI assertions verifying ui.Vertex matches the Vulkan shader layout.
var (
	_ [32 - unsafe.Sizeof(ui.Vertex{})]byte
	_ [unsafe.Sizeof(ui.Vertex{}) - 32]byte
	_ [unsafe.Offsetof(ui.Vertex{}.X) - 0]byte
	_ [unsafe.Offsetof(ui.Vertex{}.U) - 8]byte
	_ [8 - unsafe.Offsetof(ui.Vertex{}.U)]byte
	_ [unsafe.Offsetof(ui.Vertex{}.R) - 16]byte
	_ [16 - unsafe.Offsetof(ui.Vertex{}.R)]byte
)

const (
	// AtlasSize is the width and height in texels of the R8 glyph mask atlas.
	AtlasSize = 1024
	// FramesInFlight is the number of swapchain frame slots pipelined on the GPU.
	FramesInFlight = 3
	// TextureBudget is the byte budget for cached RGBA image textures.
	TextureBudget = 4 << 20
)

// SurfaceHandle implements [vk.SurfaceProvider] for any OS window surface.
type SurfaceHandle struct {
	Backend string
	Display uintptr
	Handle  uintptr
	Extra   uintptr
}

// VulkanSurfaceHandle returns the native WSI backend name and OS handles.
func (s SurfaceHandle) VulkanSurfaceHandle() (string, uintptr, uintptr, uintptr) {
	return s.Backend, s.Display, s.Handle, s.Extra
}

// SurfaceExtension returns the Vulkan WSI instance extension required for backend.
func SurfaceExtension(backend string) (string, error) {
	switch backend {
	case "android":
		return "VK_KHR_android_surface", nil
	case "win32":
		return "VK_KHR_win32_surface", nil
	case "xlib":
		return "VK_KHR_xlib_surface", nil
	case "xcb":
		return "VK_KHR_xcb_surface", nil
	case "wayland":
		return "VK_KHR_wayland_surface", nil
	default:
		return "", fmt.Errorf("vulkan: unsupported surface backend %q: %w", backend, render.ErrUnavailable)
	}
}

type frameSlot struct {
	cmd          uintptr
	fence        uint64
	imgAvailable uint64
	renderDone   uint64
	vertexBuf    uint64
	vertexMem    uint64
	vertexPtr    unsafe.Pointer
	vertexCap    int
}

// Backend implements a hardware Vulkan 1.0 swapchain renderer for [render.Backend].
// Device resources (pipelines, glyph mask atlas, and cached image textures)
// survive [Backend.DetachSurface] / [Backend.AttachSurface] across resizes and
// lifecycle surface recreations.
type Backend struct {
	instance    uintptr
	physDevice  uintptr
	device      uintptr
	queue       uintptr
	queueFamily uint32
	memProps    vk.VkPhysicalDeviceMemoryProperties

	cmdPool        uint64
	uploadCmd      uintptr
	descPool       uint64
	setLayout      uint64
	pipelineLayout uint64
	linearSampler  uint64
	nearestSampler uint64

	// Surface & swapchain state (recreated across attach/detach and resize).
	surface        uint64
	swapchain      uint64
	swapFormat     uint32
	swapExtent     vk.VkExtent2D
	swapImages     []uint64
	swapViews      []uint64
	framebuffers   []uint64
	renderPass     uint64
	atlasPipeline  uint64
	imagePipeline  uint64
	swapchainDirty bool
	pixelWidth     int
	pixelHeight    int

	// Persistent resources surviving surface detach/reattach.
	slots                [FramesInFlight]frameSlot
	stagingBuf           uint64
	stagingMem           uint64
	stagingPtr           unsafe.Pointer
	stagingCap           uint64
	maskTex              vkTexture
	maskInitialized      bool
	atlasTex             vkTexture
	atlasLoaded          bool
	images               map[render.TextureKey]vkTexture
	imagesDirty          bool
	usedBytes            int64
	mesh                 render.Mesh
	masks                *render.GlyphAtlas
	maskUpdates          int
	atlasOverflowedFresh bool
	batchSets            []uint64
	batchPipelines       []uint64
	serial               uint64
	stats                ui.RenderStats
	onClose              func()
}

var _ render.Backend = (*Backend)(nil)

// New initializes a Vulkan 1.0 instance, physical/logical device, and shared
// device resources with the given WSI surfaceExtension (for example
// "VK_KHR_win32_surface", "VK_KHR_xlib_surface", "VK_KHR_xcb_surface",
// "VK_KHR_wayland_surface", or "VK_KHR_android_surface").
func New(surfaceExtension string) (*Backend, error) {
	if surfaceExtension == "" {
		return nil, fmt.Errorf("vulkan: empty surface extension: %w", render.ErrUnavailable)
	}
	b := &Backend{
		images: make(map[render.TextureKey]vkTexture),
		masks:  render.NewGlyphAtlas(AtlasSize),
	}
	if err := vk.Init(); err != nil {
		return nil, fmt.Errorf("%w: %v", render.ErrUnavailable, err)
	}
	var err error
	defer func() {
		if err != nil {
			_ = b.Close()
		}
	}()

	appName := vk.CString("nativeForms")
	engineName := vk.CString("nativeForms")
	appInfo := vk.VkApplicationInfo{
		SType:            vk.VK_STRUCTURE_TYPE_APPLICATION_INFO,
		PApplicationName: &appName[0],
		PEngineName:      &engineName[0],
		ApiVersion:       vk.MakeVersion(1, 0, 0),
	}
	extSurface := vk.CString("VK_KHR_surface")
	extWSI := vk.CString(surfaceExtension)
	exts := [2]*byte{&extSurface[0], &extWSI[0]}
	instInfo := vk.VkInstanceCreateInfo{
		SType:                   vk.VK_STRUCTURE_TYPE_INSTANCE_CREATE_INFO,
		PApplicationInfo:        &appInfo,
		EnabledExtensionCount:   2,
		PpEnabledExtensionNames: &exts[0],
	}
	var validationLayer []byte
	var layers [1]*byte
	if os.Getenv("NATIVEFORMS_VK_VALIDATION") == "1" {
		validationLayer = vk.CString("VK_LAYER_KHRONOS_validation")
		layers[0] = &validationLayer[0]
		instInfo.EnabledLayerCount = 1
		instInfo.PpEnabledLayerNames = &layers[0]
	}
	rc := vk.VkCreateInstance(&instInfo, 0, &b.instance)
	if (rc != vk.VK_SUCCESS || b.instance == 0) && instInfo.EnabledLayerCount > 0 {
		// Fall back without validation layers when the layer library is unavailable.
		instInfo.EnabledLayerCount = 0
		instInfo.PpEnabledLayerNames = nil
		rc = vk.VkCreateInstance(&instInfo, 0, &b.instance)
	}
	if rc != vk.VK_SUCCESS || b.instance == 0 {
		err = fmt.Errorf("vulkan: vkCreateInstance(%s): %d: %w", surfaceExtension, rc, render.ErrUnavailable)
		return nil, err
	}
	runtime.KeepAlive(appName)
	runtime.KeepAlive(engineName)
	runtime.KeepAlive(extSurface)
	runtime.KeepAlive(extWSI)
	runtime.KeepAlive(validationLayer)
	runtime.KeepAlive(layers)

	if err = vk.LoadInstance(b.instance); err != nil {
		err = fmt.Errorf("%w: %v", render.ErrUnavailable, err)
		return nil, err
	}

	var devCount uint32
	if rc := vk.VkEnumeratePhysicalDevices(b.instance, &devCount, nil); rc != vk.VK_SUCCESS || devCount == 0 {
		err = fmt.Errorf("vulkan: no physical devices (%d): %w", rc, render.ErrUnavailable)
		return nil, err
	}
	physDevs := make([]uintptr, devCount)
	if rc := vk.VkEnumeratePhysicalDevices(b.instance, &devCount, &physDevs[0]); rc != vk.VK_SUCCESS {
		err = fmt.Errorf("vulkan: enumerate physical devices: %d: %w", rc, render.ErrUnavailable)
		return nil, err
	}
	foundQueue := false
	for _, dev := range physDevs {
		var qCount uint32
		vk.VkGetPhysicalDeviceQueueFamilyProperties(dev, &qCount, nil)
		if qCount == 0 {
			continue
		}
		qProps := make([]vk.VkQueueFamilyProperties, qCount)
		vk.VkGetPhysicalDeviceQueueFamilyProperties(dev, &qCount, &qProps[0])
		for i, qp := range qProps {
			if qp.QueueCount > 0 && (qp.QueueFlags&vk.VK_QUEUE_GRAPHICS_BIT) != 0 {
				b.physDevice = dev
				b.queueFamily = uint32(i)
				foundQueue = true
				break
			}
		}
		if foundQueue {
			break
		}
	}
	if !foundQueue {
		err = fmt.Errorf("vulkan: no graphics queue family: %w", render.ErrUnavailable)
		return nil, err
	}
	vk.VkGetPhysicalDeviceMemoryProperties(b.physDevice, &b.memProps)

	priority := float32(1.0)
	queueInfo := vk.VkDeviceQueueCreateInfo{
		SType:            vk.VK_STRUCTURE_TYPE_DEVICE_QUEUE_CREATE_INFO,
		QueueFamilyIndex: b.queueFamily,
		QueueCount:       1,
		PQueuePriorities: &priority,
	}
	extSwapchain := vk.CString("VK_KHR_swapchain")
	devExts := [1]*byte{&extSwapchain[0]}
	devInfo := vk.VkDeviceCreateInfo{
		SType:                   vk.VK_STRUCTURE_TYPE_DEVICE_CREATE_INFO,
		QueueCreateInfoCount:    1,
		PQueueCreateInfos:       &queueInfo,
		EnabledExtensionCount:   1,
		PpEnabledExtensionNames: &devExts[0],
	}
	if rc := vk.VkCreateDevice(b.physDevice, &devInfo, 0, &b.device); rc != vk.VK_SUCCESS || b.device == 0 {
		err = fmt.Errorf("vulkan: vkCreateDevice: %d: %w", rc, render.ErrUnavailable)
		return nil, err
	}
	runtime.KeepAlive(extSwapchain)
	if err = vk.LoadDevice(b.device); err != nil {
		err = fmt.Errorf("%w: %v", render.ErrUnavailable, err)
		return nil, err
	}
	vk.VkGetDeviceQueue(b.device, b.queueFamily, 0, &b.queue)

	if err = b.initDeviceResources(); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *Backend) initDeviceResources() error {
	poolInfo := vk.VkCommandPoolCreateInfo{
		SType:            vk.VK_STRUCTURE_TYPE_COMMAND_POOL_CREATE_INFO,
		Flags:            vk.VK_COMMAND_POOL_CREATE_RESET_COMMAND_BUFFER_BIT,
		QueueFamilyIndex: b.queueFamily,
	}
	if rc := vk.VkCreateCommandPool(b.device, &poolInfo, 0, &b.cmdPool); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkCreateCommandPool: %d", rc)
	}
	cmds := make([]uintptr, FramesInFlight+1)
	cmdAlloc := vk.VkCommandBufferAllocateInfo{
		SType:              vk.VK_STRUCTURE_TYPE_COMMAND_BUFFER_ALLOCATE_INFO,
		CommandPool:        b.cmdPool,
		Level:              vk.VK_COMMAND_BUFFER_LEVEL_PRIMARY,
		CommandBufferCount: uint32(len(cmds)),
	}
	if rc := vk.VkAllocateCommandBuffers(b.device, &cmdAlloc, &cmds[0]); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkAllocateCommandBuffers: %d", rc)
	}
	b.uploadCmd = cmds[0]
	for i := 0; i < FramesInFlight; i++ {
		b.slots[i].cmd = cmds[i+1]
		semInfo := vk.VkSemaphoreCreateInfo{SType: vk.VK_STRUCTURE_TYPE_SEMAPHORE_CREATE_INFO}
		if rc := vk.VkCreateSemaphore(b.device, &semInfo, 0, &b.slots[i].imgAvailable); rc != vk.VK_SUCCESS {
			return fmt.Errorf("vulkan: vkCreateSemaphore(avail): %d", rc)
		}
		if rc := vk.VkCreateSemaphore(b.device, &semInfo, 0, &b.slots[i].renderDone); rc != vk.VK_SUCCESS {
			return fmt.Errorf("vulkan: vkCreateSemaphore(done): %d", rc)
		}
		fenceInfo := vk.VkFenceCreateInfo{SType: vk.VK_STRUCTURE_TYPE_FENCE_CREATE_INFO, Flags: vk.VK_FENCE_CREATE_SIGNALED_BIT}
		if rc := vk.VkCreateFence(b.device, &fenceInfo, 0, &b.slots[i].fence); rc != vk.VK_SUCCESS {
			return fmt.Errorf("vulkan: vkCreateFence: %d", rc)
		}
	}

	binding := vk.VkDescriptorSetLayoutBinding{
		Binding:         0,
		DescriptorType:  vk.VK_DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
		DescriptorCount: 1,
		StageFlags:      vk.VK_SHADER_STAGE_FRAGMENT_BIT,
	}
	setLayoutInfo := vk.VkDescriptorSetLayoutCreateInfo{
		SType:        vk.VK_STRUCTURE_TYPE_DESCRIPTOR_SET_LAYOUT_CREATE_INFO,
		BindingCount: 1,
		PBindings:    &binding,
	}
	if rc := vk.VkCreateDescriptorSetLayout(b.device, &setLayoutInfo, 0, &b.setLayout); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkCreateDescriptorSetLayout: %d", rc)
	}
	pushRange := vk.VkPushConstantRange{
		StageFlags: vk.VK_SHADER_STAGE_VERTEX_BIT,
		Offset:     0,
		Size:       8, // vec2 viewport
	}
	pipeLayoutInfo := vk.VkPipelineLayoutCreateInfo{
		SType:                  vk.VK_STRUCTURE_TYPE_PIPELINE_LAYOUT_CREATE_INFO,
		SetLayoutCount:         1,
		PSetLayouts:            &b.setLayout,
		PushConstantRangeCount: 1,
		PPushConstantRanges:    &pushRange,
	}
	if rc := vk.VkCreatePipelineLayout(b.device, &pipeLayoutInfo, 0, &b.pipelineLayout); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkCreatePipelineLayout: %d", rc)
	}

	poolSize := vk.VkDescriptorPoolSize{
		Type:            vk.VK_DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
		DescriptorCount: 256,
	}
	descPoolInfo := vk.VkDescriptorPoolCreateInfo{
		SType:         vk.VK_STRUCTURE_TYPE_DESCRIPTOR_POOL_CREATE_INFO,
		Flags:         vk.VK_DESCRIPTOR_POOL_CREATE_FREE_DESCRIPTOR_SET_BIT,
		MaxSets:       256,
		PoolSizeCount: 1,
		PPoolSizes:    &poolSize,
	}
	if rc := vk.VkCreateDescriptorPool(b.device, &descPoolInfo, 0, &b.descPool); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkCreateDescriptorPool: %d", rc)
	}

	for _, s := range []struct {
		filter uint32
		dest   *uint64
	}{
		{vk.VK_FILTER_LINEAR, &b.linearSampler},
		{vk.VK_FILTER_NEAREST, &b.nearestSampler},
	} {
		sInfo := vk.VkSamplerCreateInfo{
			SType:        vk.VK_STRUCTURE_TYPE_SAMPLER_CREATE_INFO,
			MagFilter:    s.filter,
			MinFilter:    s.filter,
			MipmapMode:   vk.VK_SAMPLER_MIPMAP_MODE_NEAREST,
			AddressModeU: vk.VK_SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
			AddressModeV: vk.VK_SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
			AddressModeW: vk.VK_SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
		}
		if rc := vk.VkCreateSampler(b.device, &sInfo, 0, s.dest); rc != vk.VK_SUCCESS {
			return fmt.Errorf("vulkan: vkCreateSampler: %d", rc)
		}
	}

	var err error
	b.maskTex, err = b.createTexture(AtlasSize, AtlasSize, vk.VK_FORMAT_R8_UNORM)
	if err != nil {
		return err
	}
	if err := b.initMaskAtlasWhiteTexel(); err != nil {
		return err
	}
	b.maskInitialized = true
	return nil
}

// SetOnClose registers a cleanup callback invoked after the Vulkan surface,
// device, and instance are destroyed (for example to close a native X11 Display).
func (b *Backend) SetOnClose(fn func()) {
	if b != nil {
		b.onClose = fn
	}
}

// Kind reports [render.Hardware].
func (b *Backend) Kind() render.Kind { return render.Hardware }

// BackendName returns the FrameTrace backend identifier ("hardware/vulkan").
func (b *Backend) BackendName() string { return "hardware/vulkan" }

// RenderStats returns per-frame GPU statistics recorded during the last RenderAtScale.
func (b *Backend) RenderStats() ui.RenderStats { return b.stats }

// SetDrawableSize marks the swapchain dirty when the physical drawable size changes.
func (b *Backend) SetDrawableSize(width, height int) {
	if width != b.pixelWidth || height != b.pixelHeight {
		b.pixelWidth, b.pixelHeight = width, height
		b.swapchainDirty = true
	}
}

func createSurface(instance uintptr, provider vk.SurfaceProvider) (uint64, error) {
	if provider == nil {
		return 0, fmt.Errorf("vulkan: nil surface provider")
	}
	backend, display, handle, _ := provider.VulkanSurfaceHandle()
	if backend == "xcb" {
		if err := vk.BindInstance(&vk.VkCreateXcbSurfaceKHR, instance, "vkCreateXcbSurfaceKHR"); err != nil {
			return 0, err
		}
		info := vk.VkXcbSurfaceCreateInfoKHR{
			SType:      vk.VK_STRUCTURE_TYPE_XCB_SURFACE_CREATE_INFO_KHR,
			Connection: display,
			Window:     uint32(handle),
		}
		var surface uint64
		if rc := vk.VkCreateXcbSurfaceKHR(instance, &info, 0, &surface); rc != vk.VK_SUCCESS || surface == 0 {
			return 0, fmt.Errorf("vkCreateXcbSurfaceKHR failed with VkResult %d", rc)
		}
		return surface, nil
	}
	return vk.CreateSurface(instance, provider, 0)
}

// AttachSurface creates a VkSurfaceKHR from provider and initializes the swapchain.
func (b *Backend) AttachSurface(provider vk.SurfaceProvider, width, height int) error {
	if b == nil || b.instance == 0 || b.device == 0 {
		return fmt.Errorf("vulkan: backend not initialized: %w", render.ErrUnavailable)
	}
	if provider == nil {
		return fmt.Errorf("vulkan: nil surface provider: %w", render.ErrUnavailable)
	}
	b.DetachSurface()
	b.pixelWidth, b.pixelHeight = width, height

	surf, err := createSurface(b.instance, provider)
	if err != nil || surf == 0 {
		return fmt.Errorf("vulkan: create surface: %v: %w", err, render.ErrUnavailable)
	}
	b.surface = surf
	var supported uint32
	if rc := vk.VkGetPhysicalDeviceSurfaceSupportKHR(b.physDevice, b.queueFamily, b.surface, &supported); rc != vk.VK_SUCCESS || supported == 0 {
		b.DetachSurface()
		return fmt.Errorf("vulkan: queue family does not support surface: %w", render.ErrUnavailable)
	}
	return b.recreateSwapchain(width, height)
}

// DetachSurface waits for the GPU to go idle and destroys the swapchain and VkSurfaceKHR.
func (b *Backend) DetachSurface() {
	if b == nil {
		return
	}
	if b.device != 0 {
		vk.VkDeviceWaitIdle(b.device)
	}
	b.destroySwapchain()
	if b.surface != 0 && b.instance != 0 {
		vk.VkDestroySurfaceKHR(b.instance, b.surface, 0)
		b.surface = 0
	}
}

// Close releases all Vulkan surface, swapchain, device, and instance resources.
func (b *Backend) Close() error {
	if b == nil {
		return nil
	}
	b.DetachSurface()
	if b.device != 0 {
		vk.VkDeviceWaitIdle(b.device)
		for key, tex := range b.images {
			b.destroyTexture(&tex)
			delete(b.images, key)
		}
		b.destroyTexture(&b.maskTex)
		b.destroyTexture(&b.atlasTex)
		if b.stagingBuf != 0 {
			vk.VkUnmapMemory(b.device, b.stagingMem)
			vk.VkDestroyBuffer(b.device, b.stagingBuf, 0)
			vk.VkFreeMemory(b.device, b.stagingMem, 0)
			b.stagingBuf, b.stagingMem, b.stagingPtr = 0, 0, nil
		}
		for i := range b.slots {
			s := &b.slots[i]
			if s.vertexBuf != 0 {
				vk.VkUnmapMemory(b.device, s.vertexMem)
				vk.VkDestroyBuffer(b.device, s.vertexBuf, 0)
				vk.VkFreeMemory(b.device, s.vertexMem, 0)
			}
			if s.fence != 0 {
				vk.VkDestroyFence(b.device, s.fence, 0)
			}
			if s.imgAvailable != 0 {
				vk.VkDestroySemaphore(b.device, s.imgAvailable, 0)
			}
			if s.renderDone != 0 {
				vk.VkDestroySemaphore(b.device, s.renderDone, 0)
			}
			*s = frameSlot{}
		}
		if b.atlasPipeline != 0 {
			vk.VkDestroyPipeline(b.device, b.atlasPipeline, 0)
			b.atlasPipeline = 0
		}
		if b.imagePipeline != 0 {
			vk.VkDestroyPipeline(b.device, b.imagePipeline, 0)
			b.imagePipeline = 0
		}
		if b.renderPass != 0 {
			vk.VkDestroyRenderPass(b.device, b.renderPass, 0)
			b.renderPass = 0
		}
		if b.linearSampler != 0 {
			vk.VkDestroySampler(b.device, b.linearSampler, 0)
			b.linearSampler = 0
		}
		if b.nearestSampler != 0 {
			vk.VkDestroySampler(b.device, b.nearestSampler, 0)
			b.nearestSampler = 0
		}
		if b.descPool != 0 {
			vk.VkDestroyDescriptorPool(b.device, b.descPool, 0)
			b.descPool = 0
		}
		if b.pipelineLayout != 0 {
			vk.VkDestroyPipelineLayout(b.device, b.pipelineLayout, 0)
			b.pipelineLayout = 0
		}
		if b.setLayout != 0 {
			vk.VkDestroyDescriptorSetLayout(b.device, b.setLayout, 0)
			b.setLayout = 0
		}
		if b.cmdPool != 0 {
			vk.VkDestroyCommandPool(b.device, b.cmdPool, 0)
			b.cmdPool = 0
		}
		vk.VkDestroyDevice(b.device, 0)
		b.device = 0
	}
	if b.instance != 0 {
		vk.VkDestroyInstance(b.instance, 0)
		b.instance = 0
	}
	if fn := b.onClose; fn != nil {
		b.onClose = nil
		fn()
	}
	return nil
}
