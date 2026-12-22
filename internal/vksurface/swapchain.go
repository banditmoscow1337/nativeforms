package vksurface

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/banditmoscow1337/minivk/vk"
	ui "github.com/banditmoscow1337/nativeforms/core"
)

func (b *Backend) destroySwapchain() {
	for _, fb := range b.framebuffers {
		if fb != 0 {
			vk.VkDestroyFramebuffer(b.device, fb, 0)
		}
	}
	b.framebuffers = nil
	for _, v := range b.swapViews {
		if v != 0 {
			vk.VkDestroyImageView(b.device, v, 0)
		}
	}
	b.swapViews = nil
	b.swapImages = nil
	if b.swapchain != 0 {
		vk.VkDestroySwapchainKHR(b.device, b.swapchain, 0)
		b.swapchain = 0
	}
}

func chooseSwapExtent(caps vk.VkSurfaceCapabilitiesKHR, width, height int) vk.VkExtent2D {
	if caps.CurrentExtent.Width != 0xFFFFFFFF && caps.CurrentExtent.Height != 0xFFFFFFFF &&
		caps.CurrentExtent.Width > 0 && caps.CurrentExtent.Height > 0 {
		return caps.CurrentExtent
	}
	w := uint32(max(1, width))
	h := uint32(max(1, height))
	if caps.MinImageExtent.Width > 0 && w < caps.MinImageExtent.Width {
		w = caps.MinImageExtent.Width
	}
	if caps.MaxImageExtent.Width > 0 && w > caps.MaxImageExtent.Width {
		w = caps.MaxImageExtent.Width
	}
	if caps.MinImageExtent.Height > 0 && h < caps.MinImageExtent.Height {
		h = caps.MinImageExtent.Height
	}
	if caps.MaxImageExtent.Height > 0 && h > caps.MaxImageExtent.Height {
		h = caps.MaxImageExtent.Height
	}
	return vk.VkExtent2D{Width: w, Height: h}
}

func chooseCompositeAlpha(supported uint32) uint32 {
	for _, candidate := range []uint32{
		vk.VK_COMPOSITE_ALPHA_OPAQUE_BIT_KHR,
		vk.VK_COMPOSITE_ALPHA_PRE_MULTIPLIED_BIT_KHR,
		vk.VK_COMPOSITE_ALPHA_POST_MULTIPLIED_BIT_KHR,
		vk.VK_COMPOSITE_ALPHA_INHERIT_BIT_KHR,
	} {
		if supported&candidate != 0 {
			return candidate
		}
	}
	return vk.VK_COMPOSITE_ALPHA_OPAQUE_BIT_KHR
}

func (b *Backend) recreateSwapchain(width, height int) error {
	if b.surface == 0 || width <= 0 || height <= 0 {
		return nil
	}
	vk.VkDeviceWaitIdle(b.device)
	b.destroySwapchain()

	var caps vk.VkSurfaceCapabilitiesKHR
	if rc := vk.VkGetPhysicalDeviceSurfaceCapabilitiesKHR(b.physDevice, b.surface, &caps); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: get surface capabilities: %d", rc)
	}
	var fmtCount uint32
	vk.VkGetPhysicalDeviceSurfaceFormatsKHR(b.physDevice, b.surface, &fmtCount, nil)
	if fmtCount == 0 {
		return fmt.Errorf("vulkan: no surface formats")
	}
	formats := make([]vk.VkSurfaceFormatKHR, fmtCount)
	vk.VkGetPhysicalDeviceSurfaceFormatsKHR(b.physDevice, b.surface, &fmtCount, &formats[0])
	chosen := formats[0]
	for _, f := range formats {
		if f.Format == vk.VK_FORMAT_B8G8R8A8_UNORM || f.Format == vk.VK_FORMAT_R8G8B8A8_UNORM {
			chosen = f
			break
		}
	}
	extent := chooseSwapExtent(caps, width, height)
	if extent.Width == 0 || extent.Height == 0 {
		return nil
	}
	imgCount := max(caps.MinImageCount+1, uint32(FramesInFlight))
	if caps.MaxImageCount > 0 && imgCount > caps.MaxImageCount {
		imgCount = caps.MaxImageCount
	}
	// Use IDENTITY preTransform when supported so mobile compositors handle
	// display rotation without requiring rotated vertex coordinates.
	preTransform := uint32(vk.VK_SURFACE_TRANSFORM_IDENTITY_BIT_KHR)
	if (caps.SupportedTransforms & vk.VK_SURFACE_TRANSFORM_IDENTITY_BIT_KHR) == 0 {
		preTransform = caps.CurrentTransform
	}
	compAlpha := chooseCompositeAlpha(caps.SupportedCompositeAlpha)
	scInfo := vk.VkSwapchainCreateInfoKHR{
		SType:            vk.VK_STRUCTURE_TYPE_SWAPCHAIN_CREATE_INFO_KHR,
		Surface:          b.surface,
		MinImageCount:    imgCount,
		ImageFormat:      chosen.Format,
		ImageColorSpace:  chosen.ColorSpace,
		ImageExtent:      extent,
		ImageArrayLayers: 1,
		ImageUsage:       vk.VK_IMAGE_USAGE_COLOR_ATTACHMENT_BIT,
		ImageSharingMode: vk.VK_SHARING_MODE_EXCLUSIVE,
		PreTransform:     preTransform,
		CompositeAlpha:   compAlpha,
		PresentMode:      vk.VK_PRESENT_MODE_FIFO_KHR,
		Clipped:          1,
	}
	if rc := vk.VkCreateSwapchainKHR(b.device, &scInfo, 0, &b.swapchain); rc != vk.VK_SUCCESS || b.swapchain == 0 {
		return fmt.Errorf("vulkan: vkCreateSwapchainKHR: %d", rc)
	}
	b.swapExtent = extent
	if b.swapFormat != chosen.Format || b.renderPass == 0 || b.atlasPipeline == 0 {
		b.swapFormat = chosen.Format
		if err := b.rebuildPipelines(); err != nil {
			return err
		}
	}

	var count uint32
	vk.VkGetSwapchainImagesKHR(b.device, b.swapchain, &count, nil)
	b.swapImages = make([]uint64, count)
	vk.VkGetSwapchainImagesKHR(b.device, b.swapchain, &count, &b.swapImages[0])
	b.swapViews = make([]uint64, count)
	b.framebuffers = make([]uint64, count)
	for i, img := range b.swapImages {
		vInfo := vk.VkImageViewCreateInfo{
			SType:            vk.VK_STRUCTURE_TYPE_IMAGE_VIEW_CREATE_INFO,
			Image:            img,
			ViewType:         vk.VK_IMAGE_VIEW_TYPE_2D,
			Format:           b.swapFormat,
			SubresourceRange: [5]uint32{vk.VK_IMAGE_ASPECT_COLOR_BIT, 0, 1, 0, 1},
		}
		if rc := vk.VkCreateImageView(b.device, &vInfo, 0, &b.swapViews[i]); rc != vk.VK_SUCCESS {
			return fmt.Errorf("vulkan: swapchain image view: %d", rc)
		}
		att := b.swapViews[i]
		fbInfo := vk.VkFramebufferCreateInfo{
			SType:           vk.VK_STRUCTURE_TYPE_FRAMEBUFFER_CREATE_INFO,
			RenderPass:      b.renderPass,
			AttachmentCount: 1,
			PAttachments:    &att,
			Width:           extent.Width,
			Height:          extent.Height,
			Layers:          1,
		}
		if rc := vk.VkCreateFramebuffer(b.device, &fbInfo, 0, &b.framebuffers[i]); rc != vk.VK_SUCCESS {
			return fmt.Errorf("vulkan: vkCreateFramebuffer: %d", rc)
		}
	}
	b.swapchainDirty = false
	return nil
}

func (b *Backend) rebuildPipelines() error {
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

	att := vk.VkAttachmentDescription{
		Format:         b.swapFormat,
		Samples:        vk.VK_SAMPLE_COUNT_1_BIT,
		LoadOp:         vk.VK_ATTACHMENT_LOAD_OP_CLEAR,
		StoreOp:        vk.VK_ATTACHMENT_STORE_OP_STORE,
		StencilLoadOp:  vk.VK_ATTACHMENT_LOAD_OP_DONT_CARE,
		StencilStoreOp: vk.VK_ATTACHMENT_STORE_OP_DONT_CARE,
		InitialLayout:  vk.VK_IMAGE_LAYOUT_UNDEFINED,
		FinalLayout:    vk.VK_IMAGE_LAYOUT_PRESENT_SRC_KHR,
	}
	attRef := vk.VkAttachmentReference{Attachment: 0, Layout: vk.VK_IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL}
	subpass := vk.VkSubpassDescription{
		PipelineBindPoint:    vk.VK_PIPELINE_BIND_POINT_GRAPHICS,
		ColorAttachmentCount: 1,
		PColorAttachments:    &attRef,
	}
	dep := vk.VkSubpassDependency{
		SrcSubpass:    vk.VK_SUBPASS_EXTERNAL,
		DstSubpass:    0,
		SrcStageMask:  vk.VK_PIPELINE_STAGE_COLOR_ATTACHMENT_OUTPUT_BIT,
		DstStageMask:  vk.VK_PIPELINE_STAGE_COLOR_ATTACHMENT_OUTPUT_BIT,
		DstAccessMask: vk.VK_ACCESS_COLOR_ATTACHMENT_WRITE_BIT,
	}
	rpInfo := vk.VkRenderPassCreateInfo{
		SType:           vk.VK_STRUCTURE_TYPE_RENDER_PASS_CREATE_INFO,
		AttachmentCount: 1,
		PAttachments:    &att,
		SubpassCount:    1,
		PSubpasses:      &subpass,
		DependencyCount: 1,
		PDependencies:   &dep,
	}
	if rc := vk.VkCreateRenderPass(b.device, &rpInfo, 0, &b.renderPass); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkCreateRenderPass: %d", rc)
	}

	vertMod, err := vk.CreateShaderModule(b.device, nativeVertSPV)
	if err != nil {
		return err
	}
	defer vk.VkDestroyShaderModule(b.device, vertMod, 0)
	atlasMod, err := vk.CreateShaderModule(b.device, nativeAtlasFragSPV)
	if err != nil {
		return err
	}
	defer vk.VkDestroyShaderModule(b.device, atlasMod, 0)
	imageMod, err := vk.CreateShaderModule(b.device, nativeImageFragSPV)
	if err != nil {
		return err
	}
	defer vk.VkDestroyShaderModule(b.device, imageMod, 0)

	entry := vk.CString("main")
	binding := vk.VkVertexInputBindingDescription{Binding: 0, Stride: uint32(unsafe.Sizeof(ui.Vertex{})), InputRate: 0}
	attrs := [3]vk.VkVertexInputAttributeDescription{
		{Location: 0, Binding: 0, Format: vk.VK_FORMAT_R32G32_SFLOAT, Offset: 0},
		{Location: 1, Binding: 0, Format: vk.VK_FORMAT_R32G32_SFLOAT, Offset: 8},
		{Location: 2, Binding: 0, Format: vk.VK_FORMAT_R32G32B32A32_SFLOAT, Offset: 16},
	}
	vInput := vk.VkPipelineVertexInputStateCreateInfo{
		SType:                           vk.VK_STRUCTURE_TYPE_PIPELINE_VERTEX_INPUT_STATE_CREATE_INFO,
		VertexBindingDescriptionCount:   1,
		PVertexBindingDescriptions:      &binding,
		VertexAttributeDescriptionCount: 3,
		PVertexAttributeDescriptions:    &attrs[0],
	}
	iAsm := vk.VkPipelineInputAssemblyStateCreateInfo{
		SType:    vk.VK_STRUCTURE_TYPE_PIPELINE_INPUT_ASSEMBLY_STATE_CREATE_INFO,
		Topology: vk.VK_PRIMITIVE_TOPOLOGY_TRIANGLE_LIST,
	}
	vpState := vk.VkPipelineViewportStateCreateInfo{
		SType:         vk.VK_STRUCTURE_TYPE_PIPELINE_VIEWPORT_STATE_CREATE_INFO,
		ViewportCount: 1,
		ScissorCount:  1,
	}
	rast := vk.VkPipelineRasterizationStateCreateInfo{
		SType:       vk.VK_STRUCTURE_TYPE_PIPELINE_RASTERIZATION_STATE_CREATE_INFO,
		PolygonMode: vk.VK_POLYGON_MODE_FILL,
		CullMode:    vk.VK_CULL_MODE_NONE,
		FrontFace:   vk.VK_FRONT_FACE_CLOCKWISE,
		LineWidth:   1,
	}
	ms := vk.VkPipelineMultisampleStateCreateInfo{
		SType:                vk.VK_STRUCTURE_TYPE_PIPELINE_MULTISAMPLE_STATE_CREATE_INFO,
		RasterizationSamples: vk.VK_SAMPLE_COUNT_1_BIT,
	}
	blendAtt := vk.VkPipelineColorBlendAttachmentState{
		BlendEnable:         1,
		SrcColorBlendFactor: vk.VK_BLEND_FACTOR_ONE,
		DstColorBlendFactor: vk.VK_BLEND_FACTOR_ONE_MINUS_SRC_ALPHA,
		ColorBlendOp:        vk.VK_BLEND_OP_ADD,
		SrcAlphaBlendFactor: vk.VK_BLEND_FACTOR_ONE,
		DstAlphaBlendFactor: vk.VK_BLEND_FACTOR_ONE_MINUS_SRC_ALPHA,
		AlphaBlendOp:        vk.VK_BLEND_OP_ADD,
		ColorWriteMask:      0xF,
	}
	blend := vk.VkPipelineColorBlendStateCreateInfo{
		SType:           vk.VK_STRUCTURE_TYPE_PIPELINE_COLOR_BLEND_STATE_CREATE_INFO,
		AttachmentCount: 1,
		PAttachments:    &blendAtt,
	}
	dynStates := [2]uint32{vk.VK_DYNAMIC_STATE_VIEWPORT, vk.VK_DYNAMIC_STATE_SCISSOR}
	dyn := vk.VkPipelineDynamicStateCreateInfo{
		SType:             vk.VK_STRUCTURE_TYPE_PIPELINE_DYNAMIC_STATE_CREATE_INFO,
		DynamicStateCount: 2,
		PDynamicStates:    &dynStates[0],
	}

	makePipe := func(fragMod uint64) (uint64, error) {
		stages := [2]vk.VkPipelineShaderStageCreateInfo{
			{SType: vk.VK_STRUCTURE_TYPE_PIPELINE_SHADER_STAGE_CREATE_INFO, Stage: vk.VK_SHADER_STAGE_VERTEX_BIT, Module: vertMod, PName: &entry[0]},
			{SType: vk.VK_STRUCTURE_TYPE_PIPELINE_SHADER_STAGE_CREATE_INFO, Stage: vk.VK_SHADER_STAGE_FRAGMENT_BIT, Module: fragMod, PName: &entry[0]},
		}
		info := vk.VkGraphicsPipelineCreateInfo{
			SType:               vk.VK_STRUCTURE_TYPE_GRAPHICS_PIPELINE_CREATE_INFO,
			StageCount:          2,
			PStages:             &stages[0],
			PVertexInputState:   &vInput,
			PInputAssemblyState: &iAsm,
			PViewportState:      &vpState,
			PRasterizationState: &rast,
			PMultisampleState:   &ms,
			PColorBlendState:    &blend,
			PDynamicState:       &dyn,
			Layout:              b.pipelineLayout,
			RenderPass:          b.renderPass,
		}
		var pipe uint64
		if rc := vk.VkCreateGraphicsPipelines(b.device, 0, 1, &info, 0, &pipe); rc != vk.VK_SUCCESS || pipe == 0 {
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
