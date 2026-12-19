//go:build android && cgo

package android

type vkShaderModuleCreateInfo struct {
	sType    uint32
	pNext    uintptr
	flags    uint32
	codeSize uintptr
	pCode    *uint32
}

type vkDescriptorSetLayoutBinding struct {
	binding            uint32
	descriptorType     uint32
	descriptorCount    uint32
	stageFlags         uint32
	pImmutableSamplers *uint64
}

type vkDescriptorSetLayoutCreateInfo struct {
	sType        uint32
	pNext        uintptr
	flags        uint32
	bindingCount uint32
	pBindings    *vkDescriptorSetLayoutBinding
}

type vkPushConstantRange struct {
	stageFlags uint32
	offset     uint32
	size       uint32
}

type vkPipelineLayoutCreateInfo struct {
	sType                  uint32
	pNext                  uintptr
	flags                  uint32
	setLayoutCount         uint32
	pSetLayouts            *uint64
	pushConstantRangeCount uint32
	pPushConstantRanges    *vkPushConstantRange
}

type vkAttachmentDescription struct {
	flags          uint32
	format         uint32
	samples        uint32
	loadOp         uint32
	storeOp        uint32
	stencilLoadOp  uint32
	stencilStoreOp uint32
	initialLayout  uint32
	finalLayout    uint32
}

type vkAttachmentReference struct {
	attachment uint32
	layout     uint32
}

type vkSubpassDescription struct {
	flags                   uint32
	pipelineBindPoint       uint32
	inputAttachmentCount    uint32
	pInputAttachments       *vkAttachmentReference
	colorAttachmentCount    uint32
	pColorAttachments       *vkAttachmentReference
	pResolveAttachments     *vkAttachmentReference
	pDepthStencilAttachment *vkAttachmentReference
	preserveAttachmentCount uint32
	pPreserveAttachments    *uint32
}

type vkSubpassDependency struct {
	srcSubpass      uint32
	dstSubpass      uint32
	srcStageMask    uint32
	dstStageMask    uint32
	srcAccessMask   uint32
	dstAccessMask   uint32
	dependencyFlags uint32
}

type vkRenderPassCreateInfo struct {
	sType           uint32
	pNext           uintptr
	flags           uint32
	attachmentCount uint32
	pAttachments    *vkAttachmentDescription
	subpassCount    uint32
	pSubpasses      *vkSubpassDescription
	dependencyCount uint32
	pDependencies   *vkSubpassDependency
}

type vkPipelineShaderStageCreateInfo struct {
	sType               uint32
	pNext               uintptr
	flags               uint32
	stage               uint32
	module              uint64
	pName               *byte
	pSpecializationInfo uintptr
}

type vkVertexInputBindingDescription struct {
	binding   uint32
	stride    uint32
	inputRate uint32
}

type vkVertexInputAttributeDescription struct {
	location uint32
	binding  uint32
	format   uint32
	offset   uint32
}

type vkPipelineVertexInputStateCreateInfo struct {
	sType                           uint32
	pNext                           uintptr
	flags                           uint32
	vertexBindingDescriptionCount   uint32
	pVertexBindingDescriptions      *vkVertexInputBindingDescription
	vertexAttributeDescriptionCount uint32
	pVertexAttributeDescriptions    *vkVertexInputAttributeDescription
}

type vkPipelineInputAssemblyStateCreateInfo struct {
	sType                  uint32
	pNext                  uintptr
	flags                  uint32
	topology               uint32
	primitiveRestartEnable uint32
}

type vkPipelineViewportStateCreateInfo struct {
	sType         uint32
	pNext         uintptr
	flags         uint32
	viewportCount uint32
	pViewports    *vkViewport
	scissorCount  uint32
	pScissors     *vkRect2D
}

type vkPipelineRasterizationStateCreateInfo struct {
	sType                   uint32
	pNext                   uintptr
	flags                   uint32
	depthClampEnable        uint32
	rasterizerDiscardEnable uint32
	polygonMode             uint32
	cullMode                uint32
	frontFace               uint32
	depthBiasEnable         uint32
	depthBiasConstantFactor float32
	depthBiasClamp          float32
	depthBiasSlopeFactor    float32
	lineWidth               float32
}

type vkPipelineMultisampleStateCreateInfo struct {
	sType                 uint32
	pNext                 uintptr
	flags                 uint32
	rasterizationSamples  uint32
	sampleShadingEnable   uint32
	minSampleShading      float32
	pSampleMask           *uint32
	alphaToCoverageEnable uint32
	alphaToOneEnable      uint32
}

type vkPipelineColorBlendAttachmentState struct {
	blendEnable         uint32
	srcColorBlendFactor uint32
	dstColorBlendFactor uint32
	colorBlendOp        uint32
	srcAlphaBlendFactor uint32
	dstAlphaBlendFactor uint32
	alphaBlendOp        uint32
	colorWriteMask      uint32
}

type vkPipelineColorBlendStateCreateInfo struct {
	sType           uint32
	pNext           uintptr
	flags           uint32
	logicOpEnable   uint32
	logicOp         uint32
	attachmentCount uint32
	pAttachments    *vkPipelineColorBlendAttachmentState
	blendConstants  [4]float32
}

type vkPipelineDynamicStateCreateInfo struct {
	sType             uint32
	pNext             uintptr
	flags             uint32
	dynamicStateCount uint32
	pDynamicStates    *uint32
}

type vkGraphicsPipelineCreateInfo struct {
	sType               uint32
	pNext               uintptr
	flags               uint32
	stageCount          uint32
	pStages             *vkPipelineShaderStageCreateInfo
	pVertexInputState   *vkPipelineVertexInputStateCreateInfo
	pInputAssemblyState *vkPipelineInputAssemblyStateCreateInfo
	pTessellationState  uintptr
	pViewportState      *vkPipelineViewportStateCreateInfo
	pRasterizationState *vkPipelineRasterizationStateCreateInfo
	pMultisampleState   *vkPipelineMultisampleStateCreateInfo
	pDepthStencilState  uintptr
	pColorBlendState    *vkPipelineColorBlendStateCreateInfo
	pDynamicState       *vkPipelineDynamicStateCreateInfo
	layout              uint64
	renderPass          uint64
	subpass             uint32
	basePipelineHandle  uint64
	basePipelineIndex   int32
}

type vkFramebufferCreateInfo struct {
	sType           uint32
	pNext           uintptr
	flags           uint32
	renderPass      uint64
	attachmentCount uint32
	pAttachments    *uint64
	width           uint32
	height          uint32
	layers          uint32
}

type vkCommandPoolCreateInfo struct {
	sType            uint32
	pNext            uintptr
	flags            uint32
	queueFamilyIndex uint32
}

type vkCommandBufferAllocateInfo struct {
	sType              uint32
	pNext              uintptr
	commandPool        uint64
	level              uint32
	commandBufferCount uint32
}

type vkCommandBufferBeginInfo struct {
	sType            uint32
	pNext            uintptr
	flags            uint32
	pInheritanceInfo uintptr
}

type vkClearColorValue struct {
	r, g, b, a float32
}

type vkRenderPassBeginInfo struct {
	sType           uint32
	pNext           uintptr
	renderPass      uint64
	framebuffer     uint64
	renderArea      vkRect2D
	clearValueCount uint32
	pClearValues    *vkClearColorValue
}

type vkSemaphoreCreateInfo struct {
	sType uint32
	pNext uintptr
	flags uint32
}

type vkFenceCreateInfo struct {
	sType uint32
	pNext uintptr
	flags uint32
}

type vkSubmitInfo struct {
	sType                uint32
	pNext                uintptr
	waitSemaphoreCount   uint32
	pWaitSemaphores      *uint64
	pWaitDstStageMask    *uint32
	commandBufferCount   uint32
	pCommandBuffers      *uintptr
	signalSemaphoreCount uint32
	pSignalSemaphores    *uint64
}

type vkPresentInfoKHR struct {
	sType              uint32
	pNext              uintptr
	waitSemaphoreCount uint32
	pWaitSemaphores    *uint64
	swapchainCount     uint32
	pSwapchains        *uint64
	pImageIndices      *uint32
	pResults           *int32
}

type vkSamplerCreateInfo struct {
	sType                   uint32
	pNext                   uintptr
	flags                   uint32
	magFilter               uint32
	minFilter               uint32
	mipmapMode              uint32
	addressModeU            uint32
	addressModeV            uint32
	addressModeW            uint32
	mipLodBias              float32
	anisotropyEnable        uint32
	maxAnisotropy           float32
	compareEnable           uint32
	compareOp               uint32
	minLod                  float32
	maxLod                  float32
	borderColor             uint32
	unnormalizedCoordinates uint32
}

type vkDescriptorPoolSize struct {
	typ             uint32
	descriptorCount uint32
}

type vkDescriptorPoolCreateInfo struct {
	sType         uint32
	pNext         uintptr
	flags         uint32
	maxSets       uint32
	poolSizeCount uint32
	pPoolSizes    *vkDescriptorPoolSize
}

type vkDescriptorSetAllocateInfo struct {
	sType              uint32
	pNext              uintptr
	descriptorPool     uint64
	descriptorSetCount uint32
	pSetLayouts        *uint64
}

type vkDescriptorImageInfo struct {
	sampler     uint64
	imageView   uint64
	imageLayout uint32
}

type vkWriteDescriptorSet struct {
	sType            uint32
	pNext            uintptr
	dstSet           uint64
	dstBinding       uint32
	dstArrayElement  uint32
	descriptorCount  uint32
	descriptorType   uint32
	pImageInfo       *vkDescriptorImageInfo
	pBufferInfo      uintptr
	pTexelBufferView uintptr
}

type vkImageMemoryBarrier struct {
	sType               uint32
	pNext               uintptr
	srcAccessMask       uint32
	dstAccessMask       uint32
	oldLayout           uint32
	newLayout           uint32
	srcQueueFamilyIndex uint32
	dstQueueFamilyIndex uint32
	image               uint64
	subresourceRange    vkImageSubresourceRange
}

type vkBufferImageCopy struct {
	bufferOffset      uint64
	bufferRowLength   uint32
	bufferImageHeight uint32
	imageSubresource  vkImageSubresourceLayers
	imageOffset       vkOffset3D
	imageExtent       vkExtent3D
}
