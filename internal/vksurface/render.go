package vksurface

import (
	"fmt"
	"image"
	"runtime"
	"time"
	"unsafe"

	"github.com/banditmoscow1337/minivk/vk"
	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

func (b *Backend) prepareSlot(slot *frameSlot, bytes int) error {
	waitStart := time.Now()
	if rc := vk.VkWaitForFences(b.device, 1, &slot.fence, 1, ^uint64(0)); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkWaitForFences: %d: %w", rc, render.ErrDeviceLost)
	}
	b.stats.GPUWait = time.Since(waitStart)

	if bytes > slot.vertexCap {
		capacity := max(bytes, max(slot.vertexCap*2, 64<<10))
		if capacity > 64<<20 {
			return fmt.Errorf("vulkan: vertex buffer exceeds 64 MiB: %w", render.ErrUnavailable)
		}
		buf, mem, ptr, err := b.createHostBuffer(uint64(capacity), vk.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT)
		if err != nil {
			return err
		}
		if slot.vertexBuf != 0 {
			vk.VkUnmapMemory(b.device, slot.vertexMem)
			vk.VkDestroyBuffer(b.device, slot.vertexBuf, 0)
			vk.VkFreeMemory(b.device, slot.vertexMem, 0)
		}
		slot.vertexBuf, slot.vertexMem, slot.vertexPtr, slot.vertexCap = buf, mem, ptr, capacity
	}
	return nil
}

// RenderAtScale builds GPU batches for frame and presents them to the attached
// Vulkan swapchain. The destination *image.RGBA parameter is ignored.
func (b *Backend) RenderAtScale(frame ui.Frame, _ *image.RGBA, scale float32) error {
	b.stats = ui.RenderStats{}
	if b == nil || b.device == 0 || b.surface == 0 || frame.Width <= 0 || frame.Height <= 0 || !(scale > 0 && scale <= 8) {
		return fmt.Errorf("vulkan: invalid frame or detached surface: %w", render.ErrUnavailable)
	}
	if b.swapchain == 0 || b.swapchainDirty {
		if err := b.recreateSwapchain(b.pixelWidth, b.pixelHeight); err != nil {
			return err
		}
		if b.swapchain == 0 {
			return nil
		}
	}

	start := time.Now()
	hadPriorGlyphs := b.masks.EntryCount() > 0
	prevOverflows := b.masks.Overflows()
	mesh, err := render.BuildFrame(frame, b.mesh, b.masks)
	if err != nil {
		return err
	}
	if b.masks.Overflows() > prevOverflows && hadPriorGlyphs && !b.atlasOverflowedFresh {
		b.waitAllSlots()
		b.masks.Reset()
		b.maskUpdates = 0
		_ = b.initMaskAtlasWhiteTexel()
		prevOverflows = 0
		mesh, err = render.BuildFrame(frame, mesh, b.masks)
		if err != nil {
			return err
		}
		b.atlasOverflowedFresh = b.masks.Overflows() > 0
	} else if b.masks.Overflows() == prevOverflows {
		b.atlasOverflowedFresh = false
	}
	b.mesh = mesh
	b.stats.Build = time.Since(start)
	b.stats.Vertices = len(mesh.Vertices)
	b.stats.MaskAtlasFallbacks = b.masks.Overflows() - prevOverflows

	b.serial++
	slot := &b.slots[(b.serial-1)%FramesInFlight]

	start = time.Now()
	bytes := len(mesh.Vertices) * int(unsafe.Sizeof(ui.Vertex{}))
	if err := b.prepareSlot(slot, bytes); err != nil {
		return err
	}
	if bytes > 0 {
		copy(unsafe.Slice((*byte)(slot.vertexPtr), bytes), unsafe.Slice((*byte)(unsafe.Pointer(&mesh.Vertices[0])), bytes))
		b.stats.UploadBytes += int64(bytes)
	}
	b.uploadMasks()

	if cap(b.batchSets) < len(mesh.Batches) {
		b.batchSets = make([]uint64, len(mesh.Batches))
		b.batchPipelines = make([]uint64, len(mesh.Batches))
	} else {
		b.batchSets = b.batchSets[:len(mesh.Batches)]
		b.batchPipelines = b.batchPipelines[:len(mesh.Batches)]
	}
	for i, batch := range mesh.Batches {
		switch batch.Texture {
		case (render.TextureKey{}):
			if batchUsesBitmapFont(mesh.Vertices, batch) {
				if err := b.ensureFullAtlas(); err != nil {
					return err
				}
				b.batchSets[i] = b.atlasTex.linearSet
				b.batchPipelines[i] = b.imagePipeline
			} else {
				b.batchSets[i] = b.maskTex.linearSet
				b.batchPipelines[i] = b.atlasPipeline
			}
		case render.MaskTexture:
			b.batchSets[i] = b.maskTex.linearSet
			b.batchPipelines[i] = b.atlasPipeline
		default:
			tex, err := b.imageTexture(batch)
			if err != nil {
				return err
			}
			if batch.Filter == ui.FilterBilinear {
				b.batchSets[i] = tex.linearSet
			} else {
				b.batchSets[i] = tex.nearestSet
			}
			b.batchPipelines[i] = b.imagePipeline
		}
	}
	b.stats.Upload = time.Since(start)

	start = time.Now()
	var imgIdx uint32
	rc := vk.VkAcquireNextImageKHR(b.device, b.swapchain, ^uint64(0), slot.imgAvailable, 0, &imgIdx)
	if rc == vk.VK_ERROR_OUT_OF_DATE_KHR {
		if err := b.recreateSwapchain(b.pixelWidth, b.pixelHeight); err != nil {
			return err
		}
		if b.swapchain == 0 {
			return nil
		}
		rc = vk.VkAcquireNextImageKHR(b.device, b.swapchain, ^uint64(0), slot.imgAvailable, 0, &imgIdx)
	}
	if rc == vk.VK_ERROR_DEVICE_LOST || rc == vk.VK_ERROR_SURFACE_LOST_KHR {
		return fmt.Errorf("vulkan: acquireNextImage: %d: %w", rc, render.ErrDeviceLost)
	}
	if rc != vk.VK_SUCCESS && rc != vk.VK_SUBOPTIMAL_KHR {
		return fmt.Errorf("vulkan: acquireNextImage: %d", rc)
	}

	vk.VkResetFences(b.device, 1, &slot.fence)
	vk.VkResetCommandBuffer(slot.cmd, 0)
	begin := vk.VkCommandBufferBeginInfo{
		SType: vk.VK_STRUCTURE_TYPE_COMMAND_BUFFER_BEGIN_INFO,
		Flags: vk.VK_COMMAND_BUFFER_USAGE_ONE_TIME_SUBMIT_BIT,
	}
	if rc := vk.VkBeginCommandBuffer(slot.cmd, &begin); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkBeginCommandBuffer: %d", rc)
	}

	clearVal := vk.VkClearValue{}
	rpBegin := vk.VkRenderPassBeginInfo{
		SType:           vk.VK_STRUCTURE_TYPE_RENDER_PASS_BEGIN_INFO,
		RenderPass:      b.renderPass,
		Framebuffer:     b.framebuffers[imgIdx],
		RenderArea:      vk.VkRect2D{Extent: b.swapExtent},
		ClearValueCount: 1,
		PClearValues:    &clearVal,
	}
	vk.VkCmdBeginRenderPass(slot.cmd, &rpBegin, 0)

	vp := vk.VkViewport{Width: float32(b.swapExtent.Width), Height: float32(b.swapExtent.Height), MaxDepth: 1}
	sc := vk.VkRect2D{Extent: b.swapExtent}
	vk.VkCmdSetViewport(slot.cmd, 0, 1, &vp)
	vk.VkCmdSetScissor(slot.cmd, 0, 1, &sc)

	if bytes > 0 {
		vb := slot.vertexBuf
		off := uint64(0)
		vk.VkCmdBindVertexBuffers(slot.cmd, 0, 1, &vb, &off)
		pushVP := [2]float32{float32(frame.Width), float32(frame.Height)}
		vk.VkCmdPushConstants(slot.cmd, b.pipelineLayout, vk.VK_SHADER_STAGE_VERTEX_BIT, 0, 8, unsafe.Pointer(&pushVP[0]))
		runtime.KeepAlive(pushVP)
	}

	var lastPipe, lastSet uint64
	drawCalls := 0
	for i := 0; i < len(mesh.Batches); {
		pipe := b.batchPipelines[i]
		set := b.batchSets[i]
		first := mesh.Batches[i].First
		count := mesh.Batches[i].Count
		i++
		for i < len(mesh.Batches) && b.batchPipelines[i] == pipe && b.batchSets[i] == set && mesh.Batches[i].First == first+count {
			count += mesh.Batches[i].Count
			i++
		}
		if pipe != lastPipe {
			vk.VkCmdBindPipeline(slot.cmd, vk.VK_PIPELINE_BIND_POINT_GRAPHICS, pipe)
			lastPipe = pipe
		}
		if set != lastSet {
			vk.VkCmdBindDescriptorSets(slot.cmd, vk.VK_PIPELINE_BIND_POINT_GRAPHICS, b.pipelineLayout, 0, 1, &set, 0, nil)
			lastSet = set
		}
		vk.VkCmdDraw(slot.cmd, uint32(count), 1, uint32(first), 0)
		drawCalls++
	}
	b.stats.Batches = drawCalls

	vk.VkCmdEndRenderPass(slot.cmd)
	if rc := vk.VkEndCommandBuffer(slot.cmd); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkEndCommandBuffer: %d", rc)
	}

	waitStage := uint32(vk.VK_PIPELINE_STAGE_COLOR_ATTACHMENT_OUTPUT_BIT)
	cmd := slot.cmd
	submit := vk.VkSubmitInfo{
		SType:                vk.VK_STRUCTURE_TYPE_SUBMIT_INFO,
		WaitSemaphoreCount:   1,
		PWaitSemaphores:      &slot.imgAvailable,
		PWaitDstStageMask:    &waitStage,
		CommandBufferCount:   1,
		PCommandBuffers:      &cmd,
		SignalSemaphoreCount: 1,
		PSignalSemaphores:    &slot.renderDone,
	}
	if rc := vk.VkQueueSubmit(b.queue, 1, &submit, slot.fence); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: vkQueueSubmit: %d: %w", rc, render.ErrDeviceLost)
	}

	present := vk.VkPresentInfoKHR{
		SType:              vk.VK_STRUCTURE_TYPE_PRESENT_INFO_KHR,
		WaitSemaphoreCount: 1,
		PWaitSemaphores:    &slot.renderDone,
		SwapchainCount:     1,
		PSwapchains:        &b.swapchain,
		PImageIndices:      &imgIdx,
	}
	rc = vk.VkQueuePresentKHR(b.queue, &present)
	if rc == vk.VK_ERROR_OUT_OF_DATE_KHR {
		b.swapchainDirty = true
	} else if rc != vk.VK_SUCCESS && rc != vk.VK_SUBOPTIMAL_KHR {
		return fmt.Errorf("vulkan: vkQueuePresentKHR: %d: %w", rc, render.ErrDeviceLost)
	}
	b.trimImages()
	b.stats.Submit = time.Since(start)
	return nil
}
