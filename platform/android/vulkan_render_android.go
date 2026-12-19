//go:build android && cgo

package android

import (
	"fmt"
	"image"
	"runtime"
	"time"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"
)

func (b *androidVulkanBackend) prepareSlot(slot *vkFrameSlot, bytes int) error {
	waitStart := time.Now()
	if rc := b.vk.waitForFences(b.device, 1, &slot.fence, 1, ^uint64(0)); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkWaitForFences: %d: %w", rc, render.ErrDeviceLost)
	}
	b.stats.GPUWait = time.Since(waitStart)

	if bytes > slot.vertexCap {
		capacity := max(bytes, max(slot.vertexCap*2, 64<<10))
		if capacity > 64<<20 {
			return fmt.Errorf("vulkan: vertex buffer exceeds 64 MiB: %w", render.ErrUnavailable)
		}
		buf, mem, ptr, err := b.createHostBuffer(uint64(capacity), vkBufferUsageVertexBufferBit)
		if err != nil {
			return err
		}
		if slot.vertexBuf != 0 {
			b.vk.unmapMemory(b.device, slot.vertexMem)
			b.vk.destroyBuffer(b.device, slot.vertexBuf, 0)
			b.vk.freeMemory(b.device, slot.vertexMem, 0)
		}
		slot.vertexBuf, slot.vertexMem, slot.vertexPtr, slot.vertexCap = buf, mem, ptr, capacity
	}
	return nil
}

func (b *androidVulkanBackend) RenderAtScale(frame ui.Frame, _ *image.RGBA, scale float32) error {
	b.stats = ui.RenderStats{}
	if b.device == 0 || b.surface == 0 || frame.Width <= 0 || frame.Height <= 0 || !(scale > 0 && scale <= 8) {
		return fmt.Errorf("vulkan: invalid frame or detached surface: %w", render.ErrUnavailable)
	}
	if b.swapchain == 0 || b.swapchainDirty {
		if err := b.recreateSwapchain(b.pixelWidth, b.pixelHeight); err != nil {
			return err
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
	slot := &b.slots[(b.serial-1)%gpuFramesInFlight]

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
	rc := b.vk.acquireNextImageKHR(b.device, b.swapchain, ^uint64(0), slot.imgAvailable, 0, &imgIdx)
	if rc == vkErrorOutOfDateKHR {
		if err := b.recreateSwapchain(b.pixelWidth, b.pixelHeight); err != nil {
			return err
		}
		rc = b.vk.acquireNextImageKHR(b.device, b.swapchain, ^uint64(0), slot.imgAvailable, 0, &imgIdx)
	}
	if rc == vkErrorDeviceLost || rc == vkErrorSurfaceLostKHR {
		return fmt.Errorf("vulkan: acquireNextImage: %d: %w", rc, render.ErrDeviceLost)
	}
	if rc != vkSuccess && rc != vkSuboptimalKHR {
		return fmt.Errorf("vulkan: acquireNextImage: %d", rc)
	}

	b.vk.resetFences(b.device, 1, &slot.fence)
	b.vk.resetCommandBuffer(slot.cmd, 0)
	begin := vkCommandBufferBeginInfo{
		sType: vkStructureTypeCommandBufferBeginInfo,
		flags: vkCommandBufferUsageOneTimeSubmit,
	}
	if rc := b.vk.beginCommandBuffer(slot.cmd, &begin); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkBeginCommandBuffer: %d", rc)
	}

	clearVal := vkClearColorValue{}
	rpBegin := vkRenderPassBeginInfo{
		sType:           vkStructureTypeRenderPassBeginInfo,
		renderPass:      b.renderPass,
		framebuffer:     b.framebuffers[imgIdx],
		renderArea:      vkRect2D{extent: b.swapExtent},
		clearValueCount: 1,
		pClearValues:    &clearVal,
	}
	b.vk.cmdBeginRenderPass(slot.cmd, &rpBegin, vkSubpassContentsInline)

	vp := vkViewport{width: float32(b.swapExtent.width), height: float32(b.swapExtent.height), maxDepth: 1}
	sc := vkRect2D{extent: b.swapExtent}
	b.vk.cmdSetViewport(slot.cmd, 0, 1, &vp)
	b.vk.cmdSetScissor(slot.cmd, 0, 1, &sc)

	if bytes > 0 {
		vb := slot.vertexBuf
		off := uint64(0)
		b.vk.cmdBindVertexBuffers(slot.cmd, 0, 1, &vb, &off)
		pushVP := [2]float32{float32(frame.Width), float32(frame.Height)}
		b.vk.cmdPushConstants(slot.cmd, b.pipelineLayout, vkShaderStageVertexBit, 0, 8, unsafe.Pointer(&pushVP[0]))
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
			b.vk.cmdBindPipeline(slot.cmd, vkPipelineBindPointGraphics, pipe)
			lastPipe = pipe
		}
		if set != lastSet {
			b.vk.cmdBindDescriptorSets(slot.cmd, vkPipelineBindPointGraphics, b.pipelineLayout, 0, 1, &set, 0, nil)
			lastSet = set
		}
		b.vk.cmdDraw(slot.cmd, uint32(count), 1, uint32(first), 0)
		drawCalls++
	}
	b.stats.Batches = drawCalls

	b.vk.cmdEndRenderPass(slot.cmd)
	if rc := b.vk.endCommandBuffer(slot.cmd); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkEndCommandBuffer: %d", rc)
	}

	waitStage := vkPipelineStageColorAttachmentOutputBit
	cmd := slot.cmd
	submit := vkSubmitInfo{
		sType:                vkStructureTypeSubmitInfo,
		waitSemaphoreCount:   1,
		pWaitSemaphores:      &slot.imgAvailable,
		pWaitDstStageMask:    &waitStage,
		commandBufferCount:   1,
		pCommandBuffers:      &cmd,
		signalSemaphoreCount: 1,
		pSignalSemaphores:    &slot.renderDone,
	}
	if rc := b.vk.queueSubmit(b.queue, 1, &submit, slot.fence); rc != vkSuccess {
		return fmt.Errorf("vulkan: vkQueueSubmit: %d: %w", rc, render.ErrDeviceLost)
	}

	present := vkPresentInfoKHR{
		sType:              vkStructureTypePresentInfoKHR,
		waitSemaphoreCount: 1,
		pWaitSemaphores:    &slot.renderDone,
		swapchainCount:     1,
		pSwapchains:        &b.swapchain,
		pImageIndices:      &imgIdx,
	}
	rc = b.vk.queuePresentKHR(b.queue, &present)
	if rc == vkErrorOutOfDateKHR {
		b.swapchainDirty = true
	} else if rc != vkSuccess && rc != vkSuboptimalKHR {
		return fmt.Errorf("vulkan: vkQueuePresentKHR: %d: %w", rc, render.ErrDeviceLost)
	}
	b.trimImages()
	b.stats.Submit = time.Since(start)
	return nil
}
