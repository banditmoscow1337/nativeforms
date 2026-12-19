//go:build android && cgo

package android

// Vulkan 1.0 + KHR constants used by androidVulkanBackend.
const (
	vkSuccess             int32 = 0
	vkSuboptimalKHR       int32 = 1000001003
	vkErrorOutOfDateKHR   int32 = -1000001004
	vkErrorDeviceLost     int32 = -4
	vkErrorSurfaceLostKHR int32 = -1000000000

	vkStructureTypeApplicationInfo             uint32 = 0
	vkStructureTypeInstanceCreateInfo          uint32 = 1
	vkStructureTypeDeviceQueueCreateInfo       uint32 = 2
	vkStructureTypeDeviceCreateInfo            uint32 = 3
	vkStructureTypeSubmitInfo                  uint32 = 4
	vkStructureTypeMemoryAllocateInfo          uint32 = 5
	vkStructureTypeFenceCreateInfo             uint32 = 8
	vkStructureTypeSemaphoreCreateInfo         uint32 = 9
	vkStructureTypeBufferCreateInfo            uint32 = 12
	vkStructureTypeImageCreateInfo             uint32 = 14
	vkStructureTypeImageViewCreateInfo         uint32 = 15
	vkStructureTypeShaderModuleCreateInfo      uint32 = 16
	vkStructureTypePipelineShaderStageInfo     uint32 = 18
	vkStructureTypePipelineVertexInputInfo     uint32 = 19
	vkStructureTypePipelineInputAssemblyInfo   uint32 = 20
	vkStructureTypePipelineViewportStateInfo   uint32 = 22
	vkStructureTypePipelineRasterizationInfo   uint32 = 23
	vkStructureTypePipelineMultisampleInfo     uint32 = 24
	vkStructureTypePipelineColorBlendInfo      uint32 = 26
	vkStructureTypePipelineDynamicStateInfo    uint32 = 27
	vkStructureTypeGraphicsPipelineCreateInfo  uint32 = 28
	vkStructureTypePipelineLayoutCreateInfo    uint32 = 30
	vkStructureTypeSamplerCreateInfo           uint32 = 31
	vkStructureTypeDescriptorSetLayoutInfo     uint32 = 32
	vkStructureTypeDescriptorPoolCreateInfo    uint32 = 33
	vkStructureTypeDescriptorSetAllocateInfo   uint32 = 34
	vkStructureTypeWriteDescriptorSet          uint32 = 35
	vkStructureTypeFramebufferCreateInfo       uint32 = 37
	vkStructureTypeRenderPassCreateInfo        uint32 = 38
	vkStructureTypeCommandPoolCreateInfo       uint32 = 39
	vkStructureTypeCommandBufferAllocateInfo   uint32 = 40
	vkStructureTypeCommandBufferBeginInfo      uint32 = 42
	vkStructureTypeRenderPassBeginInfo         uint32 = 43
	vkStructureTypeImageMemoryBarrier          uint32 = 45
	vkStructureTypeSwapchainCreateInfoKHR      uint32 = 1000001000
	vkStructureTypePresentInfoKHR              uint32 = 1000001001
	vkStructureTypeAndroidSurfaceCreateInfoKHR uint32 = 1000008000

	vkFormatR8UNorm              uint32 = 9
	vkFormatR8G8B8A8UNorm        uint32 = 37
	vkFormatR8G8B8A8SRGB         uint32 = 43
	vkFormatB8G8R8A8UNorm        uint32 = 44
	vkColorSpaceSRGBNonlinearKHR uint32 = 0

	vkImageType2D          uint32 = 1
	vkImageViewType2D      uint32 = 1
	vkImageTilingOptimal   uint32 = 0
	vkSampleCount1Bit      uint32 = 1
	vkSharingModeExclusive uint32 = 0

	vkImageLayoutUndefined              uint32 = 0
	vkImageLayoutShaderReadOnlyOptimal  uint32 = 5
	vkImageLayoutTransferDstOptimal     uint32 = 7
	vkImageLayoutPresentSrcKHR          uint32 = 1000001002
	vkImageLayoutColorAttachmentOptimal uint32 = 2
	vkImageAspectColorBit               uint32 = 1
	vkImageUsageTransferDstBit          uint32 = 0x00000002
	vkImageUsageSampledBit              uint32 = 0x00000004
	vkImageUsageColorAttachmentBit      uint32 = 0x00000010

	vkBufferUsageTransferSrcBit  uint32 = 0x00000001
	vkBufferUsageVertexBufferBit uint32 = 0x00000080

	vkMemoryPropertyDeviceLocalBit  uint32 = 0x00000001
	vkMemoryPropertyHostVisibleBit  uint32 = 0x00000002
	vkMemoryPropertyHostCoherentBit uint32 = 0x00000004

	vkQueueGraphicsBit uint32 = 0x00000001

	vkCommandPoolCreateResetCmdBufBit uint32 = 0x00000002
	vkCommandBufferLevelPrimary       uint32 = 0
	vkCommandBufferUsageOneTimeSubmit uint32 = 0x00000001
	vkFenceCreateSignaledBit          uint32 = 0x00000001
	vkPresentModeFIFOKHR              uint32 = 2
	vkSurfaceTransformIdentityBitKHR  uint32 = 0x00000001
	vkCompositeAlphaOpaqueBitKHR      uint32 = 0x00000001
	vkCompositeAlphaInheritBitKHR     uint32 = 0x00000008

	vkShaderStageVertexBit   uint32 = 0x00000001
	vkShaderStageFragmentBit uint32 = 0x00000010

	vkPrimitiveTopologyTriangleList uint32 = 3
	vkPolygonModeFill               uint32 = 0
	vkCullModeNone                  uint32 = 0
	vkFrontFaceClockwise            uint32 = 1

	vkBlendFactorOne              uint32 = 1
	vkBlendFactorOneMinusSrcAlpha uint32 = 7
	vkBlendOpAdd                  uint32 = 0
	vkColorComponentAll           uint32 = 0xF

	vkDynamicStateViewport uint32 = 0
	vkDynamicStateScissor  uint32 = 1

	vkFormatR32G32SFloat       uint32 = 103
	vkFormatR32G32B32A32SFloat uint32 = 109

	vkDescriptorTypeCombinedImageSampler uint32 = 1
	vkDescriptorPoolCreateFreeSetBit     uint32 = 0x00000001

	vkFilterNearest            uint32 = 0
	vkFilterLinear             uint32 = 1
	vkSamplerMipmapModeNearest uint32 = 0
	vkSamplerAddressClampEdge  uint32 = 2

	vkAttachmentLoadOpClear     uint32 = 1
	vkAttachmentStoreOpStore    uint32 = 0
	vkAttachmentLoadOpDontCare  uint32 = 2
	vkAttachmentStoreOpDontCare uint32 = 1
	vkPipelineBindPointGraphics uint32 = 0
	vkSubpassContentsInline     uint32 = 0
	vkSubpassExternal           uint32 = ^uint32(0)

	vkPipelineStageTopOfPipeBit             uint32 = 0x00000001
	vkPipelineStageFragmentShaderBit        uint32 = 0x00000080
	vkPipelineStageColorAttachmentOutputBit uint32 = 0x00000400
	vkPipelineStageTransferBit              uint32 = 0x00001000
	vkAccessShaderReadBit                   uint32 = 0x00000020
	vkAccessColorAttachmentWriteBit         uint32 = 0x00000100
	vkAccessTransferWriteBit                uint32 = 0x00001000
	vkQueueFamilyIgnored                    uint32 = ^uint32(0)
)
