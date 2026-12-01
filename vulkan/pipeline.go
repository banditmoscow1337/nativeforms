package vulkan

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/banditmoscow1337/minivk/vk"
	"github.com/banditmoscow1337/nativeforms/core"

	"github.com/banditmoscow1337/nativeforms/font"
)

func (backend *Backend) initSurface() error {
	backend.device = backend.renderer.Device()
	backend.pipelineLayout = backend.renderer.QuadPipelineLayout()
	backend.frameCapacity = maxVertices
	backend.frameStride = uint64(maxVertices * vertexSize)
	bufferSize := backend.frameStride * uint64(backend.renderer.FramesInFlight())
	backend.buffer, _ = backend.renderer.CreateBufferHelper(
		bufferSize,
		vk.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
		vk.VK_MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.VK_MEMORY_PROPERTY_HOST_COHERENT_BIT,
	)
	if backend.buffer == 0 {
		return fmt.Errorf("vulkan: failed to create UI vertex buffer")
	}
	backend.mapped = backend.renderer.MapBufferHelper(backend.buffer, 0, bufferSize)
	if backend.mapped == nil {
		return fmt.Errorf("vulkan: failed to map UI vertex buffer")
	}
	atlasID := backend.renderer.CreateTexture("__ui_font_atlas", font.Atlas())
	if atlasID <= 0 {
		return fmt.Errorf("vulkan: failed to create UI font atlas")
	}
	backend.atlasTextureID = uint32(atlasID)
	if err := backend.initPipeline(); err != nil {
		return err
	}
	if err := backend.initDescriptor(); err != nil {
		return err
	}
	return backend.initSamplers()
}

func (backend *Backend) initPipeline() error {
	if backend.pipeline != 0 || backend.imagePipeline != 0 {
		if result := vk.VkDeviceWaitIdle(backend.device); result != vk.VK_SUCCESS {
			return fmt.Errorf("vulkan: wait before rebuilding UI pipelines: %d", result)
		}
	}
	if backend.pipeline != 0 {
		vk.VkDestroyPipeline(backend.device, backend.pipeline, 0)
		backend.pipeline = 0
	}
	if backend.imagePipeline != 0 {
		vk.VkDestroyPipeline(backend.device, backend.imagePipeline, 0)
		backend.imagePipeline = 0
	}
	backend.pipelineFormat = backend.renderer.SwapchainFormat()

	vertModule, err := vk.LoadShaderModule(backend.device, backend.shaders.Vertex)
	if err != nil {
		return fmt.Errorf("vulkan: load hud.vert.spv: %w", err)
	}
	fragModule, err := vk.LoadShaderModule(backend.device, backend.shaders.Fragment)
	if err != nil {
		vk.VkDestroyShaderModule(backend.device, vertModule, 0)
		return fmt.Errorf("vulkan: load hud.frag.spv: %w", err)
	}
	defer vk.VkDestroyShaderModule(backend.device, vertModule, 0)
	defer vk.VkDestroyShaderModule(backend.device, fragModule, 0)

	entryPoint := append([]byte("main"), 0)
	stages := []vk.VkPipelineShaderStageCreateInfo{
		{
			SType:  vk.VK_STRUCTURE_TYPE_PIPELINE_SHADER_STAGE_CREATE_INFO,
			Stage:  vk.VK_SHADER_STAGE_VERTEX_BIT,
			Module: vertModule,
			PName:  &entryPoint[0],
		},
		{
			SType:  vk.VK_STRUCTURE_TYPE_PIPELINE_SHADER_STAGE_CREATE_INFO,
			Stage:  vk.VK_SHADER_STAGE_FRAGMENT_BIT,
			Module: fragModule,
			PName:  &entryPoint[0],
		},
	}
	bindingDescription := vk.VkVertexInputBindingDescription{
		Binding: 0, Stride: uint32(vertexSize), InputRate: 0,
	}
	attributes := []vk.VkVertexInputAttributeDescription{
		{Location: 0, Binding: 0, Format: vk.VK_FORMAT_R32G32_SFLOAT, Offset: uint32(unsafe.Offsetof(core.Vertex{}.X))},
		{Location: 1, Binding: 0, Format: vk.VK_FORMAT_R32G32_SFLOAT, Offset: uint32(unsafe.Offsetof(core.Vertex{}.U))},
		{Location: 2, Binding: 0, Format: vk.VK_FORMAT_R32G32B32A32_SFLOAT, Offset: uint32(unsafe.Offsetof(core.Vertex{}.R))},
	}
	vertexInput := vk.VkPipelineVertexInputStateCreateInfo{
		SType:                           vk.VK_STRUCTURE_TYPE_PIPELINE_VERTEX_INPUT_STATE_CREATE_INFO,
		VertexBindingDescriptionCount:   1,
		PVertexBindingDescriptions:      &bindingDescription,
		VertexAttributeDescriptionCount: uint32(len(attributes)),
		PVertexAttributeDescriptions:    &attributes[0],
	}
	inputAssembly := vk.VkPipelineInputAssemblyStateCreateInfo{
		SType: vk.VK_STRUCTURE_TYPE_PIPELINE_INPUT_ASSEMBLY_STATE_CREATE_INFO, Topology: vk.VK_PRIMITIVE_TOPOLOGY_TRIANGLE_LIST,
	}
	viewportState := vk.VkPipelineViewportStateCreateInfo{
		SType: vk.VK_STRUCTURE_TYPE_PIPELINE_VIEWPORT_STATE_CREATE_INFO, ViewportCount: 1, ScissorCount: 1,
	}
	rasterization := vk.VkPipelineRasterizationStateCreateInfo{
		SType:       vk.VK_STRUCTURE_TYPE_PIPELINE_RASTERIZATION_STATE_CREATE_INFO,
		PolygonMode: vk.VK_POLYGON_MODE_FILL, CullMode: vk.VK_CULL_MODE_NONE, LineWidth: 1,
	}
	multisample := vk.VkPipelineMultisampleStateCreateInfo{
		SType: vk.VK_STRUCTURE_TYPE_PIPELINE_MULTISAMPLE_STATE_CREATE_INFO, RasterizationSamples: vk.VK_SAMPLE_COUNT_1_BIT,
	}
	blendAttachment := vk.VkPipelineColorBlendAttachmentState{
		BlendEnable:         1,
		SrcColorBlendFactor: vk.VK_BLEND_FACTOR_SRC_ALPHA,
		DstColorBlendFactor: vk.VK_BLEND_FACTOR_ONE_MINUS_SRC_ALPHA,
		ColorBlendOp:        vk.VK_BLEND_OP_ADD,
		SrcAlphaBlendFactor: vk.VK_BLEND_FACTOR_ONE,
		DstAlphaBlendFactor: vk.VK_BLEND_FACTOR_ONE_MINUS_SRC_ALPHA,
		AlphaBlendOp:        vk.VK_BLEND_OP_ADD,
		ColorWriteMask:      0xF,
	}
	blend := vk.VkPipelineColorBlendStateCreateInfo{
		SType:           vk.VK_STRUCTURE_TYPE_PIPELINE_COLOR_BLEND_STATE_CREATE_INFO,
		AttachmentCount: 1, PAttachments: &blendAttachment,
	}
	dynamicStates := []uint32{vk.VK_DYNAMIC_STATE_VIEWPORT, vk.VK_DYNAMIC_STATE_SCISSOR}
	dynamic := vk.VkPipelineDynamicStateCreateInfo{
		SType:             vk.VK_STRUCTURE_TYPE_PIPELINE_DYNAMIC_STATE_CREATE_INFO,
		DynamicStateCount: uint32(len(dynamicStates)), PDynamicStates: &dynamicStates[0],
	}
	info := vk.VkGraphicsPipelineCreateInfo{
		SType:      vk.VK_STRUCTURE_TYPE_GRAPHICS_PIPELINE_CREATE_INFO,
		StageCount: uint32(len(stages)), PStages: &stages[0],
		PVertexInputState: &vertexInput, PInputAssemblyState: &inputAssembly,
		PViewportState: &viewportState, PRasterizationState: &rasterization,
		PMultisampleState: &multisample, PColorBlendState: &blend, PDynamicState: &dynamic,
		Layout: backend.pipelineLayout, RenderPass: backend.renderer.SwapRenderPass(),
	}
	result := vk.VkCreateGraphicsPipelines(backend.device, 0, 1, &info, 0, &backend.pipeline)
	runtime.KeepAlive(info)
	if result != vk.VK_SUCCESS || backend.pipeline == 0 {
		return fmt.Errorf("vulkan: create UI pipeline: %d", result)
	}
	// CPU images store premultiplied RGBA. Their vertex tint is premultiplied
	// as well, so blending uses ONE for source color. Atlas glyph/solid draws
	// keep the original straight-alpha pipeline.
	blendAttachment.SrcColorBlendFactor = vk.VK_BLEND_FACTOR_ONE
	result = vk.VkCreateGraphicsPipelines(backend.device, 0, 1, &info, 0, &backend.imagePipeline)
	runtime.KeepAlive(info)
	runtime.KeepAlive(stages)
	runtime.KeepAlive(entryPoint)
	runtime.KeepAlive(attributes)
	runtime.KeepAlive(dynamicStates)
	if result != vk.VK_SUCCESS || backend.imagePipeline == 0 {
		return fmt.Errorf("vulkan: create UI image pipeline: %d", result)
	}
	return nil
}

func (backend *Backend) ensurePipeline() error {
	if backend.pipeline == 0 || backend.imagePipeline == 0 || backend.pipelineFormat != backend.renderer.SwapchainFormat() {
		return backend.initPipeline()
	}
	return nil
}

func (backend *Backend) allocateSamplerSet(imageView, sampler uint64, label string) (uint64, error) {
	layout := backend.renderer.QuadSetLayout()
	allocate := vk.VkDescriptorSetAllocateInfo{
		SType:          vk.VK_STRUCTURE_TYPE_DESCRIPTOR_SET_ALLOCATE_INFO,
		DescriptorPool: backend.renderer.DescriptorPool(), DescriptorSetCount: 1, PSetLayouts: &layout,
	}
	var set uint64
	if result := vk.VkAllocateDescriptorSets(backend.device, &allocate, &set); result != vk.VK_SUCCESS || set == 0 {
		return 0, fmt.Errorf("vulkan: allocate %s: %d", label, result)
	}
	imageInfo := vk.VkDescriptorImageInfo{
		Sampler:     sampler,
		ImageView:   imageView,
		ImageLayout: vk.VK_IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
	}
	write := vk.VkWriteDescriptorSet{
		SType:           vk.VK_STRUCTURE_TYPE_WRITE_DESCRIPTOR_SET,
		DstSet:          set,
		DstBinding:      0,
		DescriptorCount: 1,
		DescriptorType:  vk.VK_DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
		PImageInfo:      &imageInfo,
	}
	vk.VkUpdateDescriptorSets(backend.device, 1, &write, 0, nil)
	return set, nil
}

func (backend *Backend) initDescriptor() error {
	vkImageView, ok := backend.renderer.TextureImageViewByID(backend.atlasTextureID)
	if !ok || vkImageView == 0 {
		return fmt.Errorf("vulkan: UI font atlas is unavailable")
	}
	var err error
	backend.descriptorSet, err = backend.allocateSamplerSet(vkImageView, backend.renderer.DefaultSampler(), "UI descriptor set")
	return err
}

func (backend *Backend) initSamplers() error {
	create := func(filter uint32) (uint64, error) {
		info := vk.VkSamplerCreateInfo{
			SType:        vk.VK_STRUCTURE_TYPE_SAMPLER_CREATE_INFO,
			MinFilter:    filter,
			MagFilter:    filter,
			MipmapMode:   vk.VK_SAMPLER_MIPMAP_MODE_NEAREST,
			AddressModeU: vk.VK_SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
			AddressModeV: vk.VK_SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
			AddressModeW: vk.VK_SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
		}
		var sampler uint64
		if result := vk.VkCreateSampler(backend.device, &info, 0, &sampler); result != vk.VK_SUCCESS || sampler == 0 {
			return 0, fmt.Errorf("vulkan: create UI sampler: %d", result)
		}
		return sampler, nil
	}
	var err error
	backend.nearestSampler, err = create(vk.VK_FILTER_NEAREST)
	if err != nil {
		return err
	}
	backend.linearSampler, err = create(vk.VK_FILTER_LINEAR)
	return err
}

func (backend *Backend) descriptorFor(texture uint32, filter core.ImageFilter) (uint64, error) {
	key := descriptorKey{texture, filter}
	if set := backend.descriptors[key]; set != 0 {
		return set, nil
	}
	view, ok := backend.renderer.TextureImageViewByID(texture)
	if !ok || view == 0 {
		return 0, fmt.Errorf("vulkan: UI texture %d has no image view", texture)
	}
	sampler := backend.nearestSampler
	if filter == core.FilterBilinear {
		sampler = backend.linearSampler
	}
	set, err := backend.allocateSamplerSet(view, sampler, "UI image descriptor")
	if err != nil {
		return 0, err
	}
	backend.descriptors[key] = set
	backend.setsByTexture[texture] = append(backend.setsByTexture[texture], set)
	return set, nil
}

func (backend *Backend) retireTexture(texture uint32) {
	for _, set := range backend.setsByTexture[texture] {
		if result := vk.VkFreeDescriptorSets(backend.device, backend.renderer.DescriptorPool(), 1, &set); result != vk.VK_SUCCESS {
			backend.warn(fmt.Errorf("vulkan: free UI image descriptor: %d", result))
		}
	}
	delete(backend.setsByTexture, texture)
	for key := range backend.descriptors {
		if key.texture == texture {
			delete(backend.descriptors, key)
		}
	}
	backend.renderer.DestroyTexture(texture)
}
