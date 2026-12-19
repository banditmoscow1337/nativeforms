//go:build android && cgo

package android

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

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
	vk          vkAPI
	instance    uintptr
	physDevice  uintptr
	device      uintptr
	queue       uintptr
	queueFamily uint32
	memProps    vkPhysicalDeviceMemoryProperties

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
	swapExtent     vkExtent2D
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
	if err := b.vk.loadGlobal(); err != nil {
		return nil, fmt.Errorf("%w: %v", render.ErrUnavailable, err)
	}
	var err error
	defer func() {
		if err != nil {
			_ = b.Close()
		}
	}()

	appName := cstr("nativeForms")
	engineName := cstr("nativeForms")
	appInfo := vkApplicationInfo{
		sType:            vkStructureTypeApplicationInfo,
		pApplicationName: &appName[0],
		pEngineName:      &engineName[0],
		apiVersion:       (1 << 22), // VK_API_VERSION_1_0
	}
	extSurface := cstr("VK_KHR_surface")
	extAndroid := cstr("VK_KHR_android_surface")
	exts := [2]*byte{&extSurface[0], &extAndroid[0]}
	instInfo := vkInstanceCreateInfo{
		sType:                   vkStructureTypeInstanceCreateInfo,
		pApplicationInfo:        &appInfo,
		enabledExtensionCount:   2,
		ppEnabledExtensionNames: &exts[0],
	}
	var validationLayer []byte
	var layers [1]*byte
	if os.Getenv("NATIVEFORMS_VK_VALIDATION") == "1" {
		validationLayer = cstr("VK_LAYER_KHRONOS_validation")
		layers[0] = &validationLayer[0]
		instInfo.enabledLayerCount = 1
		instInfo.ppEnabledLayerNames = &layers[0]
	}
	rc := b.vk.createInstance(&instInfo, 0, &b.instance)
	if (rc != vkSuccess || b.instance == 0) && instInfo.enabledLayerCount > 0 {
		// Fall back without validation layers when the layer .so is not packaged.
		instInfo.enabledLayerCount = 0
		instInfo.ppEnabledLayerNames = nil
		rc = b.vk.createInstance(&instInfo, 0, &b.instance)
	}
	if rc != vkSuccess || b.instance == 0 {
		err = fmt.Errorf("vulkan: vkCreateInstance: %d: %w", rc, render.ErrUnavailable)
		return nil, err
	}
	runtime.KeepAlive(appName)
	runtime.KeepAlive(engineName)
	runtime.KeepAlive(extSurface)
	runtime.KeepAlive(extAndroid)
	runtime.KeepAlive(validationLayer)
	runtime.KeepAlive(layers)

	if err = b.vk.loadInstance(b.instance); err != nil {
		err = fmt.Errorf("%w: %v", render.ErrUnavailable, err)
		return nil, err
	}

	var devCount uint32
	if rc := b.vk.enumeratePhysicalDevices(b.instance, &devCount, nil); rc != vkSuccess || devCount == 0 {
		err = fmt.Errorf("vulkan: no physical devices (%d): %w", rc, render.ErrUnavailable)
		return nil, err
	}
	physDevs := make([]uintptr, devCount)
	if rc := b.vk.enumeratePhysicalDevices(b.instance, &devCount, &physDevs[0]); rc != vkSuccess {
		err = fmt.Errorf("vulkan: enumerate physical devices: %d: %w", rc, render.ErrUnavailable)
		return nil, err
	}
	b.physDevice = physDevs[0]

	var qCount uint32
	b.vk.getPhysicalDeviceQueueFamilyProps(b.physDevice, &qCount, nil)
	if qCount == 0 {
		err = fmt.Errorf("vulkan: no queue families: %w", render.ErrUnavailable)
		return nil, err
	}
	qProps := make([]vkQueueFamilyProperties, qCount)
	b.vk.getPhysicalDeviceQueueFamilyProps(b.physDevice, &qCount, &qProps[0])
	foundQueue := false
	for i, qp := range qProps {
		if qp.queueCount > 0 && (qp.queueFlags&vkQueueGraphicsBit) != 0 {
			b.queueFamily = uint32(i)
			foundQueue = true
			break
		}
	}
	if !foundQueue {
		err = fmt.Errorf("vulkan: no graphics queue family: %w", render.ErrUnavailable)
		return nil, err
	}
	b.vk.getPhysicalDeviceMemoryProps(b.physDevice, &b.memProps)

	priority := float32(1.0)
	queueInfo := vkDeviceQueueCreateInfo{
		sType:            vkStructureTypeDeviceQueueCreateInfo,
		queueFamilyIndex: b.queueFamily,
		queueCount:       1,
		pQueuePriorities: &priority,
	}
	extSwapchain := cstr("VK_KHR_swapchain")
	devExts := [1]*byte{&extSwapchain[0]}
	devInfo := vkDeviceCreateInfo{
		sType:                   vkStructureTypeDeviceCreateInfo,
		queueCreateInfoCount:    1,
		pQueueCreateInfos:       &queueInfo,
		enabledExtensionCount:   1,
		ppEnabledExtensionNames: &devExts[0],
	}
	if rc := b.vk.createDevice(b.physDevice, &devInfo, 0, &b.device); rc != vkSuccess || b.device == 0 {
		err = fmt.Errorf("vulkan: vkCreateDevice: %d: %w", rc, render.ErrUnavailable)
		return nil, err
	}
	runtime.KeepAlive(extSwapchain)
	if err = b.vk.loadDevice(b.device); err != nil {
		err = fmt.Errorf("%w: %v", render.ErrUnavailable, err)
		return nil, err
	}
	b.vk.getDeviceQueue(b.device, b.queueFamily, 0, &b.queue)

	if err = b.initDeviceResources(); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *androidVulkanBackend) initDeviceResources() error {
	poolInfo := vkCommandPoolCreateInfo{
		sType:            vkStructureTypeCommandPoolCreateInfo,
		flags:            vkCommandPoolCreateResetCmdBufBit,
		queueFamilyIndex: b.queueFamily,
	}
	if rc := b.vk.createCommandPool(b.device, &poolInfo, 0, &b.cmdPool); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkCreateCommandPool: %d", rc)
	}
	cmds := make([]uintptr, gpuFramesInFlight+1)
	cmdAlloc := vkCommandBufferAllocateInfo{
		sType:              vkStructureTypeCommandBufferAllocateInfo,
		commandPool:        b.cmdPool,
		level:              vkCommandBufferLevelPrimary,
		commandBufferCount: uint32(len(cmds)),
	}
	if rc := b.vk.allocateCommandBufs(b.device, &cmdAlloc, &cmds[0]); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkAllocateCommandBuffers: %d", rc)
	}
	b.uploadCmd = cmds[0]
	for i := 0; i < gpuFramesInFlight; i++ {
		b.slots[i].cmd = cmds[i+1]
		semInfo := vkSemaphoreCreateInfo{sType: vkStructureTypeSemaphoreCreateInfo}
		if rc := b.vk.createSemaphore(b.device, &semInfo, 0, &b.slots[i].imgAvailable); rc != vkSuccess {
			return fmt.Errorf("vulkan: vkCreateSemaphore(avail): %d", rc)
		}
		if rc := b.vk.createSemaphore(b.device, &semInfo, 0, &b.slots[i].renderDone); rc != vkSuccess {
			return fmt.Errorf("vulkan: vkCreateSemaphore(done): %d", rc)
		}
		fenceInfo := vkFenceCreateInfo{sType: vkStructureTypeFenceCreateInfo, flags: vkFenceCreateSignaledBit}
		if rc := b.vk.createFence(b.device, &fenceInfo, 0, &b.slots[i].fence); rc != vkSuccess {
			return fmt.Errorf("vulkan: vkCreateFence: %d", rc)
		}
	}

	binding := vkDescriptorSetLayoutBinding{
		binding:         0,
		descriptorType:  vkDescriptorTypeCombinedImageSampler,
		descriptorCount: 1,
		stageFlags:      vkShaderStageFragmentBit,
	}
	setLayoutInfo := vkDescriptorSetLayoutCreateInfo{
		sType:        vkStructureTypeDescriptorSetLayoutInfo,
		bindingCount: 1,
		pBindings:    &binding,
	}
	if rc := b.vk.createDescriptorSetLayout(b.device, &setLayoutInfo, 0, &b.setLayout); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkCreateDescriptorSetLayout: %d", rc)
	}
	pushRange := vkPushConstantRange{
		stageFlags: vkShaderStageVertexBit,
		offset:     0,
		size:       8, // vec2 viewport
	}
	pipeLayoutInfo := vkPipelineLayoutCreateInfo{
		sType:                  vkStructureTypePipelineLayoutCreateInfo,
		setLayoutCount:         1,
		pSetLayouts:            &b.setLayout,
		pushConstantRangeCount: 1,
		pPushConstantRanges:    &pushRange,
	}
	if rc := b.vk.createPipelineLayout(b.device, &pipeLayoutInfo, 0, &b.pipelineLayout); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkCreatePipelineLayout: %d", rc)
	}

	poolSize := vkDescriptorPoolSize{
		typ:             vkDescriptorTypeCombinedImageSampler,
		descriptorCount: 256,
	}
	descPoolInfo := vkDescriptorPoolCreateInfo{
		sType:         vkStructureTypeDescriptorPoolCreateInfo,
		flags:         vkDescriptorPoolCreateFreeSetBit,
		maxSets:       256,
		poolSizeCount: 1,
		pPoolSizes:    &poolSize,
	}
	if rc := b.vk.createDescriptorPool(b.device, &descPoolInfo, 0, &b.descPool); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkCreateDescriptorPool: %d", rc)
	}

	for _, s := range []struct {
		filter uint32
		dest   *uint64
	}{
		{vkFilterLinear, &b.linearSampler},
		{vkFilterNearest, &b.nearestSampler},
	} {
		sInfo := vkSamplerCreateInfo{
			sType:        vkStructureTypeSamplerCreateInfo,
			magFilter:    s.filter,
			minFilter:    s.filter,
			mipmapMode:   vkSamplerMipmapModeNearest,
			addressModeU: vkSamplerAddressClampEdge,
			addressModeV: vkSamplerAddressClampEdge,
			addressModeW: vkSamplerAddressClampEdge,
		}
		if rc := b.vk.createSampler(b.device, &sInfo, 0, s.dest); rc != vkSuccess {
			return fmt.Errorf("vulkan: vkCreateSampler: %d", rc)
		}
	}

	var err error
	b.maskTex, err = b.createTexture(gpuAtlasSize, gpuAtlasSize, vkFormatR8UNorm)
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

	surfInfo := vkAndroidSurfaceCreateInfoKHR{
		sType:  vkStructureTypeAndroidSurfaceCreateInfoKHR,
		window: window,
	}
	if rc := b.vk.createAndroidSurfaceKHR(b.instance, &surfInfo, 0, &b.surface); rc != vkSuccess || b.surface == 0 {
		return fmt.Errorf("vulkan: vkCreateAndroidSurfaceKHR: %d", rc)
	}
	var supported uint32
	if rc := b.vk.getPhysicalDeviceSurfaceSupportKHR(b.physDevice, b.queueFamily, b.surface, &supported); rc != vkSuccess || supported == 0 {
		b.DetachSurface()
		return fmt.Errorf("vulkan: queue family does not support Android surface")
	}
	return b.recreateSwapchain(width, height)
}

func (b *androidVulkanBackend) DetachSurface() {
	if b.device != 0 {
		b.vk.deviceWaitIdle(b.device)
	}
	b.destroySwapchain()
	if b.surface != 0 && b.instance != 0 {
		b.vk.destroySurfaceKHR(b.instance, b.surface, 0)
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
		b.vk.deviceWaitIdle(b.device)
		for key, tex := range b.images {
			b.destroyTexture(&tex)
			delete(b.images, key)
		}
		b.destroyTexture(&b.maskTex)
		b.destroyTexture(&b.atlasTex)
		if b.stagingBuf != 0 {
			b.vk.unmapMemory(b.device, b.stagingMem)
			b.vk.destroyBuffer(b.device, b.stagingBuf, 0)
			b.vk.freeMemory(b.device, b.stagingMem, 0)
			b.stagingBuf, b.stagingMem, b.stagingPtr = 0, 0, nil
		}
		for i := range b.slots {
			s := &b.slots[i]
			if s.vertexBuf != 0 {
				b.vk.unmapMemory(b.device, s.vertexMem)
				b.vk.destroyBuffer(b.device, s.vertexBuf, 0)
				b.vk.freeMemory(b.device, s.vertexMem, 0)
			}
			if s.fence != 0 {
				b.vk.destroyFence(b.device, s.fence, 0)
			}
			if s.imgAvailable != 0 {
				b.vk.destroySemaphore(b.device, s.imgAvailable, 0)
			}
			if s.renderDone != 0 {
				b.vk.destroySemaphore(b.device, s.renderDone, 0)
			}
			*s = vkFrameSlot{}
		}
		if b.atlasPipeline != 0 {
			b.vk.destroyPipeline(b.device, b.atlasPipeline, 0)
		}
		if b.imagePipeline != 0 {
			b.vk.destroyPipeline(b.device, b.imagePipeline, 0)
		}
		if b.renderPass != 0 {
			b.vk.destroyRenderPass(b.device, b.renderPass, 0)
		}
		if b.linearSampler != 0 {
			b.vk.destroySampler(b.device, b.linearSampler, 0)
		}
		if b.nearestSampler != 0 {
			b.vk.destroySampler(b.device, b.nearestSampler, 0)
		}
		if b.descPool != 0 {
			b.vk.destroyDescriptorPool(b.device, b.descPool, 0)
		}
		if b.pipelineLayout != 0 {
			b.vk.destroyPipelineLayout(b.device, b.pipelineLayout, 0)
		}
		if b.setLayout != 0 {
			b.vk.destroyDescriptorSetLayout(b.device, b.setLayout, 0)
		}
		if b.cmdPool != 0 {
			b.vk.destroyCommandPool(b.device, b.cmdPool, 0)
		}
		b.vk.destroyDevice(b.device, 0)
		b.device = 0
	}
	if b.instance != 0 {
		b.vk.destroyInstance(b.instance, 0)
		b.instance = 0
	}
	return nil
}
