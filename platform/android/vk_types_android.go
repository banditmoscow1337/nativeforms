//go:build android && cgo

package android

// Vulkan C ABI structs.
type vkApplicationInfo struct {
	sType              uint32
	pNext              uintptr
	pApplicationName   *byte
	applicationVersion uint32
	pEngineName        *byte
	engineVersion      uint32
	apiVersion         uint32
}

type vkInstanceCreateInfo struct {
	sType                   uint32
	pNext                   uintptr
	flags                   uint32
	pApplicationInfo        *vkApplicationInfo
	enabledLayerCount       uint32
	ppEnabledLayerNames     **byte
	enabledExtensionCount   uint32
	ppEnabledExtensionNames **byte
}

type vkAndroidSurfaceCreateInfoKHR struct {
	sType  uint32
	pNext  uintptr
	flags  uint32
	window uintptr
}

type vkQueueFamilyProperties struct {
	queueFlags                  uint32
	queueCount                  uint32
	timestampValidBits          uint32
	minImageTransferGranularity [3]uint32
}

type vkDeviceQueueCreateInfo struct {
	sType            uint32
	pNext            uintptr
	flags            uint32
	queueFamilyIndex uint32
	queueCount       uint32
	pQueuePriorities *float32
}

type vkDeviceCreateInfo struct {
	sType                   uint32
	pNext                   uintptr
	flags                   uint32
	queueCreateInfoCount    uint32
	pQueueCreateInfos       *vkDeviceQueueCreateInfo
	enabledLayerCount       uint32
	ppEnabledLayerNames     **byte
	enabledExtensionCount   uint32
	ppEnabledExtensionNames **byte
	pEnabledFeatures        uintptr
}

type vkExtent2D struct {
	width  uint32
	height uint32
}

type vkExtent3D struct {
	width  uint32
	height uint32
	depth  uint32
}

type vkOffset2D struct {
	x int32
	y int32
}

type vkOffset3D struct {
	x int32
	y int32
	z int32
}

type vkRect2D struct {
	offset vkOffset2D
	extent vkExtent2D
}

type vkViewport struct {
	x        float32
	y        float32
	width    float32
	height   float32
	minDepth float32
	maxDepth float32
}

type vkSurfaceCapabilitiesKHR struct {
	minImageCount           uint32
	maxImageCount           uint32
	currentExtent           vkExtent2D
	minImageExtent          vkExtent2D
	maxImageExtent          vkExtent2D
	maxImageArrayLayers     uint32
	supportedTransforms     uint32
	currentTransform        uint32
	supportedCompositeAlpha uint32
	supportedUsageFlags     uint32
}

type vkSurfaceFormatKHR struct {
	format     uint32
	colorSpace uint32
}

type vkSwapchainCreateInfoKHR struct {
	sType                 uint32
	pNext                 uintptr
	flags                 uint32
	surface               uint64
	minImageCount         uint32
	imageFormat           uint32
	imageColorSpace       uint32
	imageExtent           vkExtent2D
	imageArrayLayers      uint32
	imageUsage            uint32
	imageSharingMode      uint32
	queueFamilyIndexCount uint32
	pQueueFamilyIndices   *uint32
	preTransform          uint32
	compositeAlpha        uint32
	presentMode           uint32
	clipped               uint32
	oldSwapchain          uint64
}

type vkComponentMapping struct {
	r, g, b, a uint32
}

type vkImageSubresourceRange struct {
	aspectMask     uint32
	baseMipLevel   uint32
	levelCount     uint32
	baseArrayLayer uint32
	layerCount     uint32
}

type vkImageSubresourceLayers struct {
	aspectMask     uint32
	mipLevel       uint32
	baseArrayLayer uint32
	layerCount     uint32
}

type vkImageViewCreateInfo struct {
	sType            uint32
	pNext            uintptr
	flags            uint32
	image            uint64
	viewType         uint32
	format           uint32
	components       vkComponentMapping
	subresourceRange vkImageSubresourceRange
}

type vkImageCreateInfo struct {
	sType                 uint32
	pNext                 uintptr
	flags                 uint32
	imageType             uint32
	format                uint32
	extent                vkExtent3D
	mipLevels             uint32
	arrayLayers           uint32
	samples               uint32
	tiling                uint32
	usage                 uint32
	sharingMode           uint32
	queueFamilyIndexCount uint32
	pQueueFamilyIndices   *uint32
	initialLayout         uint32
}

type vkBufferCreateInfo struct {
	sType                 uint32
	pNext                 uintptr
	flags                 uint32
	size                  uint64
	usage                 uint32
	sharingMode           uint32
	queueFamilyIndexCount uint32
	pQueueFamilyIndices   *uint32
}

type vkMemoryRequirements struct {
	size           uint64
	alignment      uint64
	memoryTypeBits uint32
}

type vkMemoryType struct {
	propertyFlags uint32
	heapIndex     uint32
}

type vkMemoryHeap struct {
	size  uint64
	flags uint32
}

type vkPhysicalDeviceMemoryProperties struct {
	memoryTypeCount uint32
	memoryTypes     [32]vkMemoryType
	memoryHeapCount uint32
	memoryHeaps     [16]vkMemoryHeap
}

type vkMemoryAllocateInfo struct {
	sType           uint32
	pNext           uintptr
	allocationSize  uint64
	memoryTypeIndex uint32
}
