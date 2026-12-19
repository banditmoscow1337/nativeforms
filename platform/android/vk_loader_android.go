//go:build android && cgo

package android

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type vkAPI struct {
	getInstanceProcAddr func(instance uintptr, name *byte) uintptr
	getDeviceProcAddr   func(device uintptr, name *byte) uintptr

	createInstance                    func(pCreateInfo *vkInstanceCreateInfo, pAllocator uintptr, pInstance *uintptr) int32
	destroyInstance                   func(instance uintptr, pAllocator uintptr)
	enumeratePhysicalDevices          func(instance uintptr, pCount *uint32, pDevices *uintptr) int32
	getPhysicalDeviceQueueFamilyProps func(phys uintptr, pCount *uint32, pProps *vkQueueFamilyProperties)
	getPhysicalDeviceMemoryProps      func(phys uintptr, pProps *vkPhysicalDeviceMemoryProperties)
	createDevice                      func(phys uintptr, pCreateInfo *vkDeviceCreateInfo, pAllocator uintptr, pDevice *uintptr) int32
	destroyDevice                     func(device uintptr, pAllocator uintptr)
	getDeviceQueue                    func(device uintptr, familyIndex, queueIndex uint32, pQueue *uintptr)
	deviceWaitIdle                    func(device uintptr) int32
	queueWaitIdle                     func(queue uintptr) int32

	createAndroidSurfaceKHR            func(instance uintptr, pCreateInfo *vkAndroidSurfaceCreateInfoKHR, pAllocator uintptr, pSurface *uint64) int32
	destroySurfaceKHR                  func(instance uintptr, surface uint64, pAllocator uintptr)
	getPhysicalDeviceSurfaceSupportKHR func(phys uintptr, family uint32, surface uint64, pSupported *uint32) int32
	getPhysicalDeviceSurfaceCapsKHR    func(phys uintptr, surface uint64, pCaps *vkSurfaceCapabilitiesKHR) int32
	getPhysicalDeviceSurfaceFormatsKHR func(phys uintptr, surface uint64, pCount *uint32, pFormats *vkSurfaceFormatKHR) int32
	createSwapchainKHR                 func(device uintptr, pCreateInfo *vkSwapchainCreateInfoKHR, pAllocator uintptr, pSwapchain *uint64) int32
	destroySwapchainKHR                func(device uintptr, swapchain uint64, pAllocator uintptr)
	getSwapchainImagesKHR              func(device uintptr, swapchain uint64, pCount *uint32, pImages *uint64) int32
	acquireNextImageKHR                func(device uintptr, swapchain uint64, timeout uint64, semaphore, fence uint64, pImageIndex *uint32) int32
	queuePresentKHR                    func(queue uintptr, pPresentInfo *vkPresentInfoKHR) int32

	createImageView            func(device uintptr, pInfo *vkImageViewCreateInfo, pAlloc uintptr, pView *uint64) int32
	destroyImageView           func(device uintptr, view uint64, pAlloc uintptr)
	createImage                func(device uintptr, pInfo *vkImageCreateInfo, pAlloc uintptr, pImage *uint64) int32
	destroyImage               func(device uintptr, img uint64, pAlloc uintptr)
	getImageMemoryRequirements func(device uintptr, img uint64, pReqs *vkMemoryRequirements)
	bindImageMemory            func(device uintptr, img, mem, offset uint64) int32
	createBuffer               func(device uintptr, pInfo *vkBufferCreateInfo, pAlloc uintptr, pBuf *uint64) int32
	destroyBuffer              func(device uintptr, buf uint64, pAlloc uintptr)
	getBufferMemoryReqs        func(device uintptr, buf uint64, pReqs *vkMemoryRequirements)
	bindBufferMemory           func(device uintptr, buf, mem, offset uint64) int32
	allocateMemory             func(device uintptr, pInfo *vkMemoryAllocateInfo, pAlloc uintptr, pMem *uint64) int32
	freeMemory                 func(device uintptr, mem uint64, pAlloc uintptr)
	mapMemory                  func(device uintptr, mem, offset, size uint64, flags uint32, ppData *unsafe.Pointer) int32
	unmapMemory                func(device uintptr, mem uint64)

	createShaderModule         func(device uintptr, pInfo *vkShaderModuleCreateInfo, pAlloc uintptr, pMod *uint64) int32
	destroyShaderModule        func(device uintptr, mod uint64, pAlloc uintptr)
	createDescriptorSetLayout  func(device uintptr, pInfo *vkDescriptorSetLayoutCreateInfo, pAlloc uintptr, pLayout *uint64) int32
	destroyDescriptorSetLayout func(device uintptr, layout uint64, pAlloc uintptr)
	createPipelineLayout       func(device uintptr, pInfo *vkPipelineLayoutCreateInfo, pAlloc uintptr, pLayout *uint64) int32
	destroyPipelineLayout      func(device uintptr, layout uint64, pAlloc uintptr)
	createRenderPass           func(device uintptr, pInfo *vkRenderPassCreateInfo, pAlloc uintptr, pPass *uint64) int32
	destroyRenderPass          func(device uintptr, pass uint64, pAlloc uintptr)
	createGraphicsPipelines    func(device uintptr, cache uint64, count uint32, pInfos *vkGraphicsPipelineCreateInfo, pAlloc uintptr, pPipelines *uint64) int32
	destroyPipeline            func(device uintptr, pipeline uint64, pAlloc uintptr)
	createFramebuffer          func(device uintptr, pInfo *vkFramebufferCreateInfo, pAlloc uintptr, pFB *uint64) int32
	destroyFramebuffer         func(device uintptr, fb uint64, pAlloc uintptr)
	createSampler              func(device uintptr, pInfo *vkSamplerCreateInfo, pAlloc uintptr, pSampler *uint64) int32
	destroySampler             func(device uintptr, sampler uint64, pAlloc uintptr)
	createDescriptorPool       func(device uintptr, pInfo *vkDescriptorPoolCreateInfo, pAlloc uintptr, pPool *uint64) int32
	destroyDescriptorPool      func(device uintptr, pool uint64, pAlloc uintptr)
	allocateDescriptorSets     func(device uintptr, pInfo *vkDescriptorSetAllocateInfo, pSets *uint64) int32
	freeDescriptorSets         func(device uintptr, pool uint64, count uint32, pSets *uint64) int32
	updateDescriptorSets       func(device uintptr, writeCount uint32, pWrites *vkWriteDescriptorSet, copyCount uint32, pCopies uintptr)

	createCommandPool     func(device uintptr, pInfo *vkCommandPoolCreateInfo, pAlloc uintptr, pPool *uint64) int32
	destroyCommandPool    func(device uintptr, pool uint64, pAlloc uintptr)
	allocateCommandBufs   func(device uintptr, pInfo *vkCommandBufferAllocateInfo, pBufs *uintptr) int32
	resetCommandBuffer    func(cmd uintptr, flags uint32) int32
	beginCommandBuffer    func(cmd uintptr, pInfo *vkCommandBufferBeginInfo) int32
	endCommandBuffer      func(cmd uintptr) int32
	cmdBeginRenderPass    func(cmd uintptr, pInfo *vkRenderPassBeginInfo, contents uint32)
	cmdEndRenderPass      func(cmd uintptr)
	cmdBindPipeline       func(cmd uintptr, bindPoint uint32, pipeline uint64)
	cmdSetViewport        func(cmd uintptr, first, count uint32, pViewports *vkViewport)
	cmdSetScissor         func(cmd uintptr, first, count uint32, pScissors *vkRect2D)
	cmdBindVertexBuffers  func(cmd uintptr, first, count uint32, pBufs *uint64, pOffsets *uint64)
	cmdBindDescriptorSets func(cmd uintptr, bindPoint uint32, layout uint64, first, count uint32, pSets *uint64, dynCount uint32, pDynOffsets *uint32)
	cmdPushConstants      func(cmd uintptr, layout uint64, stageFlags, offset, size uint32, pValues unsafe.Pointer)
	cmdDraw               func(cmd uintptr, vertexCount, instanceCount, firstVertex, firstInstance uint32)
	cmdPipelineBarrier    func(cmd uintptr, srcStage, dstStage, depFlags, memCount uint32, pMem uintptr, bufCount uint32, pBuf uintptr, imgCount uint32, pImg *vkImageMemoryBarrier)
	cmdCopyBufferToImage  func(cmd uintptr, srcBuf, dstImg uint64, dstLayout, regionCount uint32, pRegions *vkBufferImageCopy)

	createSemaphore  func(device uintptr, pInfo *vkSemaphoreCreateInfo, pAlloc uintptr, pSem *uint64) int32
	destroySemaphore func(device uintptr, sem uint64, pAlloc uintptr)
	createFence      func(device uintptr, pInfo *vkFenceCreateInfo, pAlloc uintptr, pFence *uint64) int32
	destroyFence     func(device uintptr, fence uint64, pAlloc uintptr)
	waitForFences    func(device uintptr, count uint32, pFences *uint64, waitAll uint32, timeout uint64) int32
	resetFences      func(device uintptr, count uint32, pFences *uint64) int32
	queueSubmit      func(queue uintptr, count uint32, pSubmits *vkSubmitInfo, fence uint64) int32
}

var (
	vkLibOnce sync.Once
	vkLibErr  error
	vkLib     uintptr
	vkGetProc func(instance uintptr, name *byte) uintptr
)

func loadVulkanLib() error {
	vkLibOnce.Do(func() {
		lib, err := purego.Dlopen("libvulkan.so", purego.RTLD_LAZY)
		if err != nil {
			vkLibErr = fmt.Errorf("android: dlopen libvulkan.so: %w", err)
			return
		}
		vkLib = lib
		purego.RegisterLibFunc(&vkGetProc, lib, "vkGetInstanceProcAddr")
	})
	return vkLibErr
}

func cstr(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

func (api *vkAPI) loadInstanceProc(instance uintptr, fptr any, name string) error {
	cname := cstr(name)
	fn := api.getInstanceProcAddr(instance, &cname[0])
	if fn == 0 {
		return fmt.Errorf("vulkan: missing instance symbol %s", name)
	}
	purego.RegisterFunc(fptr, fn)
	return nil
}

func (api *vkAPI) loadDeviceProc(device uintptr, fptr any, name string) error {
	cname := cstr(name)
	fn := api.getDeviceProcAddr(device, &cname[0])
	if fn == 0 {
		return fmt.Errorf("vulkan: missing device symbol %s", name)
	}
	purego.RegisterFunc(fptr, fn)
	return nil
}

func (api *vkAPI) loadGlobal() error {
	if err := loadVulkanLib(); err != nil {
		return err
	}
	api.getInstanceProcAddr = vkGetProc
	return api.loadInstanceProc(0, &api.createInstance, "vkCreateInstance")
}

func (api *vkAPI) loadInstance(instance uintptr) error {
	for _, s := range []struct {
		ptr  any
		name string
	}{
		{&api.destroyInstance, "vkDestroyInstance"},
		{&api.enumeratePhysicalDevices, "vkEnumeratePhysicalDevices"},
		{&api.getPhysicalDeviceQueueFamilyProps, "vkGetPhysicalDeviceQueueFamilyProperties"},
		{&api.getPhysicalDeviceMemoryProps, "vkGetPhysicalDeviceMemoryProperties"},
		{&api.createDevice, "vkCreateDevice"},
		{&api.getDeviceProcAddr, "vkGetDeviceProcAddr"},
		{&api.createAndroidSurfaceKHR, "vkCreateAndroidSurfaceKHR"},
		{&api.destroySurfaceKHR, "vkDestroySurfaceKHR"},
		{&api.getPhysicalDeviceSurfaceSupportKHR, "vkGetPhysicalDeviceSurfaceSupportKHR"},
		{&api.getPhysicalDeviceSurfaceCapsKHR, "vkGetPhysicalDeviceSurfaceCapabilitiesKHR"},
		{&api.getPhysicalDeviceSurfaceFormatsKHR, "vkGetPhysicalDeviceSurfaceFormatsKHR"},
	} {
		if err := api.loadInstanceProc(instance, s.ptr, s.name); err != nil {
			return err
		}
	}
	return nil
}

func (api *vkAPI) loadDevice(device uintptr) error {
	for _, s := range []struct {
		ptr  any
		name string
	}{
		{&api.destroyDevice, "vkDestroyDevice"},
		{&api.getDeviceQueue, "vkGetDeviceQueue"},
		{&api.deviceWaitIdle, "vkDeviceWaitIdle"},
		{&api.queueWaitIdle, "vkQueueWaitIdle"},
		{&api.createSwapchainKHR, "vkCreateSwapchainKHR"},
		{&api.destroySwapchainKHR, "vkDestroySwapchainKHR"},
		{&api.getSwapchainImagesKHR, "vkGetSwapchainImagesKHR"},
		{&api.acquireNextImageKHR, "vkAcquireNextImageKHR"},
		{&api.queuePresentKHR, "vkQueuePresentKHR"},
		{&api.createImageView, "vkCreateImageView"},
		{&api.destroyImageView, "vkDestroyImageView"},
		{&api.createImage, "vkCreateImage"},
		{&api.destroyImage, "vkDestroyImage"},
		{&api.getImageMemoryRequirements, "vkGetImageMemoryRequirements"},
		{&api.bindImageMemory, "vkBindImageMemory"},
		{&api.createBuffer, "vkCreateBuffer"},
		{&api.destroyBuffer, "vkDestroyBuffer"},
		{&api.getBufferMemoryReqs, "vkGetBufferMemoryRequirements"},
		{&api.bindBufferMemory, "vkBindBufferMemory"},
		{&api.allocateMemory, "vkAllocateMemory"},
		{&api.freeMemory, "vkFreeMemory"},
		{&api.mapMemory, "vkMapMemory"},
		{&api.unmapMemory, "vkUnmapMemory"},
		{&api.createShaderModule, "vkCreateShaderModule"},
		{&api.destroyShaderModule, "vkDestroyShaderModule"},
		{&api.createDescriptorSetLayout, "vkCreateDescriptorSetLayout"},
		{&api.destroyDescriptorSetLayout, "vkDestroyDescriptorSetLayout"},
		{&api.createPipelineLayout, "vkCreatePipelineLayout"},
		{&api.destroyPipelineLayout, "vkDestroyPipelineLayout"},
		{&api.createRenderPass, "vkCreateRenderPass"},
		{&api.destroyRenderPass, "vkDestroyRenderPass"},
		{&api.createGraphicsPipelines, "vkCreateGraphicsPipelines"},
		{&api.destroyPipeline, "vkDestroyPipeline"},
		{&api.createFramebuffer, "vkCreateFramebuffer"},
		{&api.destroyFramebuffer, "vkDestroyFramebuffer"},
		{&api.createSampler, "vkCreateSampler"},
		{&api.destroySampler, "vkDestroySampler"},
		{&api.createDescriptorPool, "vkCreateDescriptorPool"},
		{&api.destroyDescriptorPool, "vkDestroyDescriptorPool"},
		{&api.allocateDescriptorSets, "vkAllocateDescriptorSets"},
		{&api.freeDescriptorSets, "vkFreeDescriptorSets"},
		{&api.updateDescriptorSets, "vkUpdateDescriptorSets"},
		{&api.createCommandPool, "vkCreateCommandPool"},
		{&api.destroyCommandPool, "vkDestroyCommandPool"},
		{&api.allocateCommandBufs, "vkAllocateCommandBuffers"},
		{&api.resetCommandBuffer, "vkResetCommandBuffer"},
		{&api.beginCommandBuffer, "vkBeginCommandBuffer"},
		{&api.endCommandBuffer, "vkEndCommandBuffer"},
		{&api.cmdBeginRenderPass, "vkCmdBeginRenderPass"},
		{&api.cmdEndRenderPass, "vkCmdEndRenderPass"},
		{&api.cmdBindPipeline, "vkCmdBindPipeline"},
		{&api.cmdSetViewport, "vkCmdSetViewport"},
		{&api.cmdSetScissor, "vkCmdSetScissor"},
		{&api.cmdBindVertexBuffers, "vkCmdBindVertexBuffers"},
		{&api.cmdBindDescriptorSets, "vkCmdBindDescriptorSets"},
		{&api.cmdPushConstants, "vkCmdPushConstants"},
		{&api.cmdDraw, "vkCmdDraw"},
		{&api.cmdPipelineBarrier, "vkCmdPipelineBarrier"},
		{&api.cmdCopyBufferToImage, "vkCmdCopyBufferToImage"},
		{&api.createSemaphore, "vkCreateSemaphore"},
		{&api.destroySemaphore, "vkDestroySemaphore"},
		{&api.createFence, "vkCreateFence"},
		{&api.destroyFence, "vkDestroyFence"},
		{&api.waitForFences, "vkWaitForFences"},
		{&api.resetFences, "vkResetFences"},
		{&api.queueSubmit, "vkQueueSubmit"},
	} {
		if err := api.loadDeviceProc(device, s.ptr, s.name); err != nil {
			return err
		}
	}
	return nil
}
