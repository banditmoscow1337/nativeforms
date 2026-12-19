//go:build android && cgo

package android

import (
	"fmt"
	"runtime"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func (b *androidVulkanBackend) destroySwapchain() {
	for _, fb := range b.framebuffers {
		if fb != 0 {
			b.vk.destroyFramebuffer(b.device, fb, 0)
		}
	}
	b.framebuffers = nil
	for _, v := range b.swapViews {
		if v != 0 {
			b.vk.destroyImageView(b.device, v, 0)
		}
	}
	b.swapViews = nil
	b.swapImages = nil
	if b.swapchain != 0 {
		b.vk.destroySwapchainKHR(b.device, b.swapchain, 0)
		b.swapchain = 0
	}
}

func (b *androidVulkanBackend) recreateSwapchain(width, height int) error {
	if b.surface == 0 || width <= 0 || height <= 0 {
		return nil
	}
	b.vk.deviceWaitIdle(b.device)
	b.destroySwapchain()

	var caps vkSurfaceCapabilitiesKHR
	if rc := b.vk.getPhysicalDeviceSurfaceCapsKHR(b.physDevice, b.surface, &caps); rc != vkSuccess {
		return fmt.Errorf("vulkan: get surface capabilities: %d", rc)
	}
	var fmtCount uint32
	b.vk.getPhysicalDeviceSurfaceFormatsKHR(b.physDevice, b.surface, &fmtCount, nil)
	if fmtCount == 0 {
		return fmt.Errorf("vulkan: no surface formats")
	}
	formats := make([]vkSurfaceFormatKHR, fmtCount)
	b.vk.getPhysicalDeviceSurfaceFormatsKHR(b.physDevice, b.surface, &fmtCount, &formats[0])
	chosen := formats[0]
	for _, f := range formats {
		if f.format == vkFormatR8G8B8A8UNorm || f.format == vkFormatB8G8R8A8UNorm {
			chosen = f
			break
		}
	}
	extent := vkExtent2D{
		width:  uint32(max(int(caps.minImageExtent.width), min(width, int(caps.maxImageExtent.width)))),
		height: uint32(max(int(caps.minImageExtent.height), min(height, int(caps.maxImageExtent.height)))),
	}
	if extent.width == 0 || extent.height == 0 {
		extent = caps.currentExtent
	}
	imgCount := max(caps.minImageCount+1, uint32(gpuFramesInFlight))
	if caps.maxImageCount > 0 && imgCount > caps.maxImageCount {
		imgCount = caps.maxImageCount
	}
	// Use IDENTITY preTransform so SurfaceFlinger handles display rotation
	// without requiring rotated vertex coordinates or swapped extents.
	preTransform := vkSurfaceTransformIdentityBitKHR
	if (caps.supportedTransforms & vkSurfaceTransformIdentityBitKHR) == 0 {
		preTransform = caps.currentTransform
	}
	compAlpha := vkCompositeAlphaOpaqueBitKHR
	if (caps.supportedCompositeAlpha & vkCompositeAlphaOpaqueBitKHR) == 0 {
		compAlpha = vkCompositeAlphaInheritBitKHR
	}
	scInfo := vkSwapchainCreateInfoKHR{
		sType:            vkStructureTypeSwapchainCreateInfoKHR,
		surface:          b.surface,
		minImageCount:    imgCount,
		imageFormat:      chosen.format,
		imageColorSpace:  chosen.colorSpace,
		imageExtent:      extent,
		imageArrayLayers: 1,
		imageUsage:       vkImageUsageColorAttachmentBit,
		imageSharingMode: vkSharingModeExclusive,
		preTransform:     preTransform,
		compositeAlpha:   compAlpha,
		presentMode:      vkPresentModeFIFOKHR,
		clipped:          1,
	}
	if rc := b.vk.createSwapchainKHR(b.device, &scInfo, 0, &b.swapchain); rc != vkSuccess || b.swapchain == 0 {
		return fmt.Errorf("vulkan: vkCreateSwapchainKHR: %d", rc)
	}
	b.swapExtent = extent
	if b.swapFormat != chosen.format || b.renderPass == 0 || b.atlasPipeline == 0 {
		b.swapFormat = chosen.format
		if err := b.rebuildPipelines(); err != nil {
			return err
		}
	}

	var count uint32
	b.vk.getSwapchainImagesKHR(b.device, b.swapchain, &count, nil)
	b.swapImages = make([]uint64, count)
	b.vk.getSwapchainImagesKHR(b.device, b.swapchain, &count, &b.swapImages[0])
	b.swapViews = make([]uint64, count)
	b.framebuffers = make([]uint64, count)
	for i, img := range b.swapImages {
		vInfo := vkImageViewCreateInfo{
			sType:    vkStructureTypeImageViewCreateInfo,
			image:    img,
			viewType: vkImageViewType2D,
			format:   b.swapFormat,
			subresourceRange: vkImageSubresourceRange{
				aspectMask: vkImageAspectColorBit,
				levelCount: 1,
				layerCount: 1,
			},
		}
		if rc := b.vk.createImageView(b.device, &vInfo, 0, &b.swapViews[i]); rc != vkSuccess {
			return fmt.Errorf("vulkan: swapchain image view: %d", rc)
		}
		att := b.swapViews[i]
		fbInfo := vkFramebufferCreateInfo{
			sType:           vkStructureTypeFramebufferCreateInfo,
			renderPass:      b.renderPass,
			attachmentCount: 1,
			pAttachments:    &att,
			width:           extent.width,
			height:          extent.height,
			layers:          1,
		}
		if rc := b.vk.createFramebuffer(b.device, &fbInfo, 0, &b.framebuffers[i]); rc != vkSuccess {
			return fmt.Errorf("vulkan: vkCreateFramebuffer: %d", rc)
		}
	}
	b.swapchainDirty = false
	return nil
}

func (b *androidVulkanBackend) createShaderModule(code []byte) (uint64, error) {
	if len(code) == 0 || len(code)%4 != 0 {
		return 0, fmt.Errorf("vulkan: invalid SPIR-V length %d", len(code))
	}
	words := make([]uint32, len(code)/4)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), len(code)), code)
	info := vkShaderModuleCreateInfo{
		sType:    vkStructureTypeShaderModuleCreateInfo,
		codeSize: uintptr(len(code)),
		pCode:    &words[0],
	}
	var mod uint64
	if rc := b.vk.createShaderModule(b.device, &info, 0, &mod); rc != vkSuccess || mod == 0 {
		return 0, fmt.Errorf("vulkan: vkCreateShaderModule: %d", rc)
	}
	runtime.KeepAlive(words)
	return mod, nil
}

func (b *androidVulkanBackend) rebuildPipelines() error {
	if b.atlasPipeline != 0 {
		b.vk.destroyPipeline(b.device, b.atlasPipeline, 0)
		b.atlasPipeline = 0
	}
	if b.imagePipeline != 0 {
		b.vk.destroyPipeline(b.device, b.imagePipeline, 0)
		b.imagePipeline = 0
	}
	if b.renderPass != 0 {
		b.vk.destroyRenderPass(b.device, b.renderPass, 0)
		b.renderPass = 0
	}

	att := vkAttachmentDescription{
		format:         b.swapFormat,
		samples:        vkSampleCount1Bit,
		loadOp:         vkAttachmentLoadOpClear,
		storeOp:        vkAttachmentStoreOpStore,
		stencilLoadOp:  vkAttachmentLoadOpDontCare,
		stencilStoreOp: vkAttachmentStoreOpDontCare,
		initialLayout:  vkImageLayoutUndefined,
		finalLayout:    vkImageLayoutPresentSrcKHR,
	}
	attRef := vkAttachmentReference{attachment: 0, layout: vkImageLayoutColorAttachmentOptimal}
	subpass := vkSubpassDescription{
		pipelineBindPoint:    vkPipelineBindPointGraphics,
		colorAttachmentCount: 1,
		pColorAttachments:    &attRef,
	}
	dep := vkSubpassDependency{
		srcSubpass:    vkSubpassExternal,
		dstSubpass:    0,
		srcStageMask:  vkPipelineStageColorAttachmentOutputBit,
		dstStageMask:  vkPipelineStageColorAttachmentOutputBit,
		dstAccessMask: vkAccessColorAttachmentWriteBit,
	}
	rpInfo := vkRenderPassCreateInfo{
		sType:           vkStructureTypeRenderPassCreateInfo,
		attachmentCount: 1,
		pAttachments:    &att,
		subpassCount:    1,
		pSubpasses:      &subpass,
		dependencyCount: 1,
		pDependencies:   &dep,
	}
	if rc := b.vk.createRenderPass(b.device, &rpInfo, 0, &b.renderPass); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkCreateRenderPass: %d", rc)
	}

	vertMod, err := b.createShaderModule(nativeVertSPV)
	if err != nil {
		return err
	}
	defer b.vk.destroyShaderModule(b.device, vertMod, 0)
	atlasMod, err := b.createShaderModule(nativeAtlasFragSPV)
	if err != nil {
		return err
	}
	defer b.vk.destroyShaderModule(b.device, atlasMod, 0)
	imageMod, err := b.createShaderModule(nativeImageFragSPV)
	if err != nil {
		return err
	}
	defer b.vk.destroyShaderModule(b.device, imageMod, 0)

	entry := cstr("main")
	binding := vkVertexInputBindingDescription{binding: 0, stride: uint32(unsafe.Sizeof(ui.Vertex{})), inputRate: 0}
	attrs := [3]vkVertexInputAttributeDescription{
		{location: 0, binding: 0, format: vkFormatR32G32SFloat, offset: 0},
		{location: 1, binding: 0, format: vkFormatR32G32SFloat, offset: 8},
		{location: 2, binding: 0, format: vkFormatR32G32B32A32SFloat, offset: 16},
	}
	vInput := vkPipelineVertexInputStateCreateInfo{
		sType:                           vkStructureTypePipelineVertexInputInfo,
		vertexBindingDescriptionCount:   1,
		pVertexBindingDescriptions:      &binding,
		vertexAttributeDescriptionCount: 3,
		pVertexAttributeDescriptions:    &attrs[0],
	}
	iAsm := vkPipelineInputAssemblyStateCreateInfo{
		sType:    vkStructureTypePipelineInputAssemblyInfo,
		topology: vkPrimitiveTopologyTriangleList,
	}
	vpState := vkPipelineViewportStateCreateInfo{
		sType:         vkStructureTypePipelineViewportStateInfo,
		viewportCount: 1,
		scissorCount:  1,
	}
	rast := vkPipelineRasterizationStateCreateInfo{
		sType:       vkStructureTypePipelineRasterizationInfo,
		polygonMode: vkPolygonModeFill,
		cullMode:    vkCullModeNone,
		frontFace:   vkFrontFaceClockwise,
		lineWidth:   1,
	}
	ms := vkPipelineMultisampleStateCreateInfo{
		sType:                vkStructureTypePipelineMultisampleInfo,
		rasterizationSamples: vkSampleCount1Bit,
	}
	blendAtt := vkPipelineColorBlendAttachmentState{
		blendEnable:         1,
		srcColorBlendFactor: vkBlendFactorOne,
		dstColorBlendFactor: vkBlendFactorOneMinusSrcAlpha,
		colorBlendOp:        vkBlendOpAdd,
		srcAlphaBlendFactor: vkBlendFactorOne,
		dstAlphaBlendFactor: vkBlendFactorOneMinusSrcAlpha,
		alphaBlendOp:        vkBlendOpAdd,
		colorWriteMask:      vkColorComponentAll,
	}
	blend := vkPipelineColorBlendStateCreateInfo{
		sType:           vkStructureTypePipelineColorBlendInfo,
		attachmentCount: 1,
		pAttachments:    &blendAtt,
	}
	dynStates := [2]uint32{vkDynamicStateViewport, vkDynamicStateScissor}
	dyn := vkPipelineDynamicStateCreateInfo{
		sType:             vkStructureTypePipelineDynamicStateInfo,
		dynamicStateCount: 2,
		pDynamicStates:    &dynStates[0],
	}

	makePipe := func(fragMod uint64) (uint64, error) {
		stages := [2]vkPipelineShaderStageCreateInfo{
			{sType: vkStructureTypePipelineShaderStageInfo, stage: vkShaderStageVertexBit, module: vertMod, pName: &entry[0]},
			{sType: vkStructureTypePipelineShaderStageInfo, stage: vkShaderStageFragmentBit, module: fragMod, pName: &entry[0]},
		}
		info := vkGraphicsPipelineCreateInfo{
			sType:               vkStructureTypeGraphicsPipelineCreateInfo,
			stageCount:          2,
			pStages:             &stages[0],
			pVertexInputState:   &vInput,
			pInputAssemblyState: &iAsm,
			pViewportState:      &vpState,
			pRasterizationState: &rast,
			pMultisampleState:   &ms,
			pColorBlendState:    &blend,
			pDynamicState:       &dyn,
			layout:              b.pipelineLayout,
			renderPass:          b.renderPass,
		}
		var pipe uint64
		if rc := b.vk.createGraphicsPipelines(b.device, 0, 1, &info, 0, &pipe); rc != vkSuccess || pipe == 0 {
			return 0, fmt.Errorf("vulkan: vkCreateGraphicsPipelines: %d", rc)
		}
		runtime.KeepAlive(stages)
		return pipe, nil
	}
	b.atlasPipeline, err = makePipe(atlasMod)
	if err != nil {
		return err
	}
	b.imagePipeline, err = makePipe(imageMod)
	if err != nil {
		return err
	}
	runtime.KeepAlive(entry)
	return nil
}
