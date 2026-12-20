//go:build android && cgo

package android

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"github.com/banditmoscow1337/minivk/vk"
	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

type androidSurfaceProvider uintptr

func (w androidSurfaceProvider) VulkanSurfaceHandle() (string, uintptr, uintptr, uintptr) {
	return "android", 0, uintptr(w), 0
}

type vkFrameSlot struct {
	cmd          uintptr
	fence        uint64
	imgAvailable uint64
	renderDone   uint64
	vertexBuf    uint64
	vertexMem    uint64
	vertexPtr    unsafe.Pointer
	vertexCap    int
}

type androidVulkanBackend struct {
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

	// Surface & swapchain state (recreated across OnSurfaceDestroyed/Created and resize).
	windowPtr      uintptr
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
	slots                [gpuFramesInFlight]vkFrameSlot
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
}

var _ gpuBackend = (*androidVulkanBackend)(nil)

func newAndroidVulkanBackend() (*androidVulkanBackend, error) {
	b := &androidVulkanBackend{
		images: make(map[render.TextureKey]vkTexture),
		masks:  render.NewGlyphAtlas(gpuAtlasSize),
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
	extAndroid := vk.CString("VK_KHR_android_surface")
	exts := [2]*byte{&extSurface[0], &extAndroid[0]}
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
		// Fall back without validation layers when the layer .so is not packaged.
		instInfo.EnabledLayerCount = 0
		instInfo.PpEnabledLayerNames = nil
		rc = vk.VkCreateInstance(&instInfo, 0, &b.instance)
	}
	if rc != vk.VK_SUCCESS || b.instance == 0 {
		err = fmt.Errorf("vulkan: vkCreateInstance: %d: %w", rc, render.ErrUnavailable)
		return nil, err
	}
	runtime.KeepAlive(appName)
	runtime.KeepAlive(engineName)
	runtime.KeepAlive(extSurface)
	runtime.KeepAlive(extAndroid)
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
	b.physDevice = physDevs[0]

	var qCount uint32
	vk.VkGetPhysicalDeviceQueueFamilyProperties(b.physDevice, &qCount, nil)
	if qCount == 0 {
		err = fmt.Errorf("vulkan: no queue families: %w", render.ErrUnavailable)
		return nil, err
	}
	qProps := make([]vk.VkQueueFamilyProperties, qCount)
	vk.VkGetPhysicalDeviceQueueFamilyProperties(b.physDevice, &qCount, &qProps[0])
	foundQueue := false
	for i, qp := range qProps {
		if qp.QueueCount > 0 && (qp.QueueFlags&vk.VK_QUEUE_GRAPHICS_BIT) != 0 {
			b.queueFamily = uint32(i)
			foundQueue = true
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

func (b *androidVulkanBackend) initDeviceResources() error {
	poolInfo := vk.VkCommandPoolCreateInfo{
		SType:            vk.VK_STRUCTURE_TYPE_COMMAND_POOL_CREATE_INFO,
		Flags:            vk.VK_COMMAND_POOL_CREATE_RESET_COMMAND_BUFFER_BIT,
		QueueFamilyIndex: b.queueFamily,
	}
	if rc := vk.VkCreateCommandPool(b.device, &poolInfo, 0, &b.cmdPool); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkCreateCommandPool: %d", rc)
	}
	cmds := make([]uintptr, gpuFramesInFlight+1)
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
	for i := 0; i < gpuFramesInFlight; i++ {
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
	b.maskTex, err = b.createTexture(gpuAtlasSize, gpuAtlasSize, vk.VK_FORMAT_R8_UNORM)
	if err != nil {
		return err
	}
	if err := b.initMaskAtlasWhiteTexel(); err != nil {
		return err
	}
	b.maskInitialized = true
	return nil
}

func (b *androidVulkanBackend) Kind() render.Kind           { return render.Hardware }
func (b *androidVulkanBackend) BackendName() string         { return "hardware/vulkan" }
func (b *androidVulkanBackend) RenderStats() ui.RenderStats { return b.stats }

func (b *androidVulkanBackend) SetDrawableSize(width, height int) {
	if width != b.pixelWidth || height != b.pixelHeight {
		b.pixelWidth, b.pixelHeight = width, height
		b.swapchainDirty = true
	}
}

func (b *androidVulkanBackend) AttachSurface(window uintptr, width, height int) error {
	if window == 0 {
		return fmt.Errorf("vulkan: nil ANativeWindow")
	}
	b.DetachSurface()
	b.windowPtr = window
	b.pixelWidth, b.pixelHeight = width, height

	surf, err := vk.CreateSurface(b.instance, androidSurfaceProvider(window), 0)
	if err != nil || surf == 0 {
		return fmt.Errorf("vulkan: create Android surface: %w", err)
	}
	b.surface = surf
	var supported uint32
	if rc := vk.VkGetPhysicalDeviceSurfaceSupportKHR(b.physDevice, b.queueFamily, b.surface, &supported); rc != vk.VK_SUCCESS || supported == 0 {
		b.DetachSurface()
		return fmt.Errorf("vulkan: queue family does not support Android surface")
	}
	return b.recreateSwapchain(width, height)
}

func (b *androidVulkanBackend) DetachSurface() {
	if b.device != 0 {
		vk.VkDeviceWaitIdle(b.device)
	}
	b.destroySwapchain()
	if b.surface != 0 && b.instance != 0 {
		vk.VkDestroySurfaceKHR(b.instance, b.surface, 0)
		b.surface = 0
	}
	b.windowPtr = 0
}

func (b *androidVulkanBackend) Close() error {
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
			*s = vkFrameSlot{}
		}
		if b.atlasPipeline != 0 {
			vk.VkDestroyPipeline(b.device, b.atlasPipeline, 0)
		}
		if b.imagePipeline != 0 {
			vk.VkDestroyPipeline(b.device, b.imagePipeline, 0)
		}
		if b.renderPass != 0 {
			vk.VkDestroyRenderPass(b.device, b.renderPass, 0)
		}
		if b.linearSampler != 0 {
			vk.VkDestroySampler(b.device, b.linearSampler, 0)
		}
		if b.nearestSampler != 0 {
			vk.VkDestroySampler(b.device, b.nearestSampler, 0)
		}
		if b.descPool != 0 {
			vk.VkDestroyDescriptorPool(b.device, b.descPool, 0)
		}
		if b.pipelineLayout != 0 {
			vk.VkDestroyPipelineLayout(b.device, b.pipelineLayout, 0)
		}
		if b.setLayout != 0 {
			vk.VkDestroyDescriptorSetLayout(b.device, b.setLayout, 0)
		}
		if b.cmdPool != 0 {
			vk.VkDestroyCommandPool(b.device, b.cmdPool, 0)
		}
		vk.VkDestroyDevice(b.device, 0)
		b.device = 0
	}
	if b.instance != 0 {
		vk.VkDestroyInstance(b.instance, 0)
		b.instance = 0
	}
	return nil
}
