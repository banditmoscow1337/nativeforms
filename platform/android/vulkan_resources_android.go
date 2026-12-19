//go:build android && cgo

package android

import (
	"fmt"
	"image"
	"runtime"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/banditmoscow1337/nativeforms/render"
)

type vkTexture struct {
	image         uint64
	memory        uint64
	view          uint64
	linearSet     uint64
	nearestSet    uint64
	width, height int
	format        uint32
	bytes         int64
	last          uint64
}

func (b *androidVulkanBackend) findMemoryType(typeBits, properties uint32) (uint32, error) {
	for i := uint32(0); i < b.memProps.memoryTypeCount; i++ {
		if (typeBits&(1<<i)) != 0 && (b.memProps.memoryTypes[i].propertyFlags&properties) == properties {
			return i, nil
		}
	}
	return 0, fmt.Errorf("vulkan: no suitable memory type (bits=0x%x props=0x%x)", typeBits, properties)
}

func (b *androidVulkanBackend) createHostBuffer(size uint64, usage uint32) (buf, mem uint64, mapped unsafe.Pointer, err error) {
	info := vkBufferCreateInfo{
		sType:       vkStructureTypeBufferCreateInfo,
		size:        size,
		usage:       usage,
		sharingMode: vkSharingModeExclusive,
	}
	if rc := b.vk.createBuffer(b.device, &info, 0, &buf); rc != vkSuccess {
		return 0, 0, nil, fmt.Errorf("vulkan: vkCreateBuffer: %d", rc)
	}
	var reqs vkMemoryRequirements
	b.vk.getBufferMemoryReqs(b.device, buf, &reqs)
	memType, err := b.findMemoryType(reqs.memoryTypeBits, vkMemoryPropertyHostVisibleBit|vkMemoryPropertyHostCoherentBit)
	if err != nil {
		b.vk.destroyBuffer(b.device, buf, 0)
		return 0, 0, nil, err
	}
	alloc := vkMemoryAllocateInfo{
		sType:           vkStructureTypeMemoryAllocateInfo,
		allocationSize:  reqs.size,
		memoryTypeIndex: memType,
	}
	if rc := b.vk.allocateMemory(b.device, &alloc, 0, &mem); rc != vkSuccess {
		b.vk.destroyBuffer(b.device, buf, 0)
		return 0, 0, nil, fmt.Errorf("vulkan: vkAllocateMemory: %d", rc)
	}
	if rc := b.vk.bindBufferMemory(b.device, buf, mem, 0); rc != vkSuccess {
		b.vk.freeMemory(b.device, mem, 0)
		b.vk.destroyBuffer(b.device, buf, 0)
		return 0, 0, nil, fmt.Errorf("vulkan: vkBindBufferMemory: %d", rc)
	}
	if rc := b.vk.mapMemory(b.device, mem, 0, size, 0, &mapped); rc != vkSuccess {
		b.vk.freeMemory(b.device, mem, 0)
		b.vk.destroyBuffer(b.device, buf, 0)
		return 0, 0, nil, fmt.Errorf("vulkan: vkMapMemory: %d", rc)
	}
	return buf, mem, mapped, nil
}

func (b *androidVulkanBackend) ensureStaging(size uint64) error {
	if size <= b.stagingCap && b.stagingBuf != 0 {
		return nil
	}
	capSize := max(size, max(b.stagingCap*2, 256<<10))
	if b.stagingBuf != 0 {
		b.vk.queueWaitIdle(b.queue)
		b.vk.unmapMemory(b.device, b.stagingMem)
		b.vk.destroyBuffer(b.device, b.stagingBuf, 0)
		b.vk.freeMemory(b.device, b.stagingMem, 0)
		b.stagingBuf, b.stagingMem, b.stagingPtr, b.stagingCap = 0, 0, nil, 0
	}
	buf, mem, ptr, err := b.createHostBuffer(capSize, vkBufferUsageTransferSrcBit)
	if err != nil {
		return err
	}
	b.stagingBuf, b.stagingMem, b.stagingPtr, b.stagingCap = buf, mem, ptr, capSize
	return nil
}

func (b *androidVulkanBackend) allocateDescriptorSet(view, sampler uint64) (uint64, error) {
	layout := b.setLayout
	alloc := vkDescriptorSetAllocateInfo{
		sType:              vkStructureTypeDescriptorSetAllocateInfo,
		descriptorPool:     b.descPool,
		descriptorSetCount: 1,
		pSetLayouts:        &layout,
	}
	var set uint64
	if rc := b.vk.allocateDescriptorSets(b.device, &alloc, &set); rc != vkSuccess || set == 0 {
		return 0, fmt.Errorf("vulkan: vkAllocateDescriptorSets: %d", rc)
	}
	imgInfo := vkDescriptorImageInfo{
		sampler:     sampler,
		imageView:   view,
		imageLayout: vkImageLayoutShaderReadOnlyOptimal,
	}
	write := vkWriteDescriptorSet{
		sType:           vkStructureTypeWriteDescriptorSet,
		dstSet:          set,
		dstBinding:      0,
		descriptorCount: 1,
		descriptorType:  vkDescriptorTypeCombinedImageSampler,
		pImageInfo:      &imgInfo,
	}
	b.vk.updateDescriptorSets(b.device, 1, &write, 0, 0)
	runtime.KeepAlive(imgInfo)
	return set, nil
}

func (b *androidVulkanBackend) createTexture(width, height int, format uint32) (vkTexture, error) {
	info := vkImageCreateInfo{
		sType:         vkStructureTypeImageCreateInfo,
		imageType:     vkImageType2D,
		format:        format,
		extent:        vkExtent3D{width: uint32(width), height: uint32(height), depth: 1},
		mipLevels:     1,
		arrayLayers:   1,
		samples:       vkSampleCount1Bit,
		tiling:        vkImageTilingOptimal,
		usage:         vkImageUsageTransferDstBit | vkImageUsageSampledBit,
		sharingMode:   vkSharingModeExclusive,
		initialLayout: vkImageLayoutUndefined,
	}
	var img uint64
	if rc := b.vk.createImage(b.device, &info, 0, &img); rc != vkSuccess {
		return vkTexture{}, fmt.Errorf("vulkan: vkCreateImage: %d", rc)
	}
	var reqs vkMemoryRequirements
	b.vk.getImageMemoryRequirements(b.device, img, &reqs)
	memType, err := b.findMemoryType(reqs.memoryTypeBits, vkMemoryPropertyDeviceLocalBit)
	if err != nil {
		b.vk.destroyImage(b.device, img, 0)
		return vkTexture{}, err
	}
	alloc := vkMemoryAllocateInfo{
		sType:           vkStructureTypeMemoryAllocateInfo,
		allocationSize:  reqs.size,
		memoryTypeIndex: memType,
	}
	var mem uint64
	if rc := b.vk.allocateMemory(b.device, &alloc, 0, &mem); rc != vkSuccess {
		b.vk.destroyImage(b.device, img, 0)
		return vkTexture{}, fmt.Errorf("vulkan: vkAllocateMemory(image): %d", rc)
	}
	if rc := b.vk.bindImageMemory(b.device, img, mem, 0); rc != vkSuccess {
		b.vk.freeMemory(b.device, mem, 0)
		b.vk.destroyImage(b.device, img, 0)
		return vkTexture{}, fmt.Errorf("vulkan: vkBindImageMemory: %d", rc)
	}
	viewInfo := vkImageViewCreateInfo{
		sType:    vkStructureTypeImageViewCreateInfo,
		image:    img,
		viewType: vkImageViewType2D,
		format:   format,
		subresourceRange: vkImageSubresourceRange{
			aspectMask: vkImageAspectColorBit,
			levelCount: 1,
			layerCount: 1,
		},
	}
	var view uint64
	if rc := b.vk.createImageView(b.device, &viewInfo, 0, &view); rc != vkSuccess {
		b.vk.freeMemory(b.device, mem, 0)
		b.vk.destroyImage(b.device, img, 0)
		return vkTexture{}, fmt.Errorf("vulkan: vkCreateImageView: %d", rc)
	}
	linSet, err := b.allocateDescriptorSet(view, b.linearSampler)
	if err != nil {
		b.vk.destroyImageView(b.device, view, 0)
		b.vk.freeMemory(b.device, mem, 0)
		b.vk.destroyImage(b.device, img, 0)
		return vkTexture{}, err
	}
	nearSet, err := b.allocateDescriptorSet(view, b.nearestSampler)
	if err != nil {
		b.vk.freeDescriptorSets(b.device, b.descPool, 1, &linSet)
		b.vk.destroyImageView(b.device, view, 0)
		b.vk.freeMemory(b.device, mem, 0)
		b.vk.destroyImage(b.device, img, 0)
		return vkTexture{}, err
	}
	bpp := int64(4)
	if format == vkFormatR8UNorm {
		bpp = 1
	}
	return vkTexture{
		image:      img,
		memory:     mem,
		view:       view,
		linearSet:  linSet,
		nearestSet: nearSet,
		width:      width,
		height:     height,
		format:     format,
		bytes:      max(int64(4096), int64(width)*int64(height)*bpp),
	}, nil
}

func (b *androidVulkanBackend) destroyTexture(t *vkTexture) {
	if t == nil || t.image == 0 {
		return
	}
	if t.linearSet != 0 {
		b.vk.freeDescriptorSets(b.device, b.descPool, 1, &t.linearSet)
	}
	if t.nearestSet != 0 {
		b.vk.freeDescriptorSets(b.device, b.descPool, 1, &t.nearestSet)
	}
	if t.view != 0 {
		b.vk.destroyImageView(b.device, t.view, 0)
	}
	if t.image != 0 {
		b.vk.destroyImage(b.device, t.image, 0)
	}
	if t.memory != 0 {
		b.vk.freeMemory(b.device, t.memory, 0)
	}
	*t = vkTexture{}
}

func (b *androidVulkanBackend) uploadTextureRegion(dstImage uint64, x, y, w, h, bpp int, pixels []byte, srcStride int, initial bool) error {
	rowBytes := w * bpp
	totalBytes := uint64(rowBytes * h)
	if totalBytes == 0 {
		return nil
	}
	if err := b.ensureStaging(totalBytes); err != nil {
		return err
	}
	dst := unsafe.Slice((*byte)(b.stagingPtr), int(totalBytes))
	if srcStride == rowBytes {
		copy(dst, pixels[:int(totalBytes)])
	} else {
		for row := 0; row < h; row++ {
			copy(dst[row*rowBytes:(row+1)*rowBytes], pixels[row*srcStride:row*srcStride+rowBytes])
		}
	}

	b.vk.resetCommandBuffer(b.uploadCmd, 0)
	begin := vkCommandBufferBeginInfo{
		sType: vkStructureTypeCommandBufferBeginInfo,
		flags: vkCommandBufferUsageOneTimeSubmit,
	}
	if rc := b.vk.beginCommandBuffer(b.uploadCmd, &begin); rc != vkSuccess {
		return fmt.Errorf("vulkan: begin upload cmd: %d", rc)
	}
	oldLayout := vkImageLayoutShaderReadOnlyOptimal
	srcStage := vkPipelineStageFragmentShaderBit
	srcAccess := vkAccessShaderReadBit
	if initial {
		oldLayout = vkImageLayoutUndefined
		srcStage = vkPipelineStageTopOfPipeBit
		srcAccess = 0
	}
	toDst := vkImageMemoryBarrier{
		sType:               vkStructureTypeImageMemoryBarrier,
		srcAccessMask:       srcAccess,
		dstAccessMask:       vkAccessTransferWriteBit,
		oldLayout:           oldLayout,
		newLayout:           vkImageLayoutTransferDstOptimal,
		srcQueueFamilyIndex: vkQueueFamilyIgnored,
		dstQueueFamilyIndex: vkQueueFamilyIgnored,
		image:               dstImage,
		subresourceRange: vkImageSubresourceRange{
			aspectMask: vkImageAspectColorBit,
			levelCount: 1,
			layerCount: 1,
		},
	}
	b.vk.cmdPipelineBarrier(b.uploadCmd, srcStage, vkPipelineStageTransferBit, 0, 0, 0, 0, 0, 1, &toDst)

	region := vkBufferImageCopy{
		imageSubresource: vkImageSubresourceLayers{
			aspectMask: vkImageAspectColorBit,
			layerCount: 1,
		},
		imageOffset: vkOffset3D{x: int32(x), y: int32(y)},
		imageExtent: vkExtent3D{width: uint32(w), height: uint32(h), depth: 1},
	}
	b.vk.cmdCopyBufferToImage(b.uploadCmd, b.stagingBuf, dstImage, vkImageLayoutTransferDstOptimal, 1, &region)

	toRead := vkImageMemoryBarrier{
		sType:               vkStructureTypeImageMemoryBarrier,
		srcAccessMask:       vkAccessTransferWriteBit,
		dstAccessMask:       vkAccessShaderReadBit,
		oldLayout:           vkImageLayoutTransferDstOptimal,
		newLayout:           vkImageLayoutShaderReadOnlyOptimal,
		srcQueueFamilyIndex: vkQueueFamilyIgnored,
		dstQueueFamilyIndex: vkQueueFamilyIgnored,
		image:               dstImage,
		subresourceRange: vkImageSubresourceRange{
			aspectMask: vkImageAspectColorBit,
			levelCount: 1,
			layerCount: 1,
		},
	}
	b.vk.cmdPipelineBarrier(b.uploadCmd, vkPipelineStageTransferBit, vkPipelineStageFragmentShaderBit, 0, 0, 0, 0, 0, 1, &toRead)
	if rc := b.vk.endCommandBuffer(b.uploadCmd); rc != vkSuccess {
		return fmt.Errorf("vulkan: end upload cmd: %d", rc)
	}
	cmd := b.uploadCmd
	submit := vkSubmitInfo{
		sType:              vkStructureTypeSubmitInfo,
		commandBufferCount: 1,
		pCommandBuffers:    &cmd,
	}
	if rc := b.vk.queueSubmit(b.queue, 1, &submit, 0); rc != vkSuccess {
		return fmt.Errorf("vulkan: submit upload cmd: %d", rc)
	}
	b.vk.queueWaitIdle(b.queue)
	return nil
}

func (b *androidVulkanBackend) initMaskAtlasWhiteTexel() error {
	opaque := [4]byte{255, 255, 255, 255}
	return b.uploadTextureRegion(b.maskTex.image, 0, 0, 2, 2, 1, opaque[:], 2, !b.maskInitialized)
}

func (b *androidVulkanBackend) uploadMasks() {
	updates := b.masks.UpdatesSince(b.maskUpdates)
	if len(updates) == 0 {
		return
	}
	if dirty, sheet, stride := b.masks.TakeDirtySheet(); !dirty.Empty() && len(sheet) > 0 {
		off := dirty.Min.Y*stride + dirty.Min.X
		if err := b.uploadTextureRegion(b.maskTex.image, dirty.Min.X, dirty.Min.Y, dirty.Dx(), dirty.Dy(), 1, sheet[off:], stride, false); err == nil {
			b.stats.TextureUploads++
			b.stats.UploadBytes += int64(dirty.Dx() * dirty.Dy())
		}
		b.maskUpdates = b.masks.UpdateCount()
		return
	}
	for i := range updates {
		r, mask := updates[i].Rect, updates[i].Mask
		if r.Empty() || mask == nil {
			continue
		}
		off := mask.PixOffset(mask.Rect.Min.X, mask.Rect.Min.Y)
		if err := b.uploadTextureRegion(b.maskTex.image, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 1, mask.Pix[off:], mask.Stride, false); err == nil {
			b.stats.TextureUploads++
			b.stats.UploadBytes += int64(r.Dx() * r.Dy())
		}
	}
	b.maskUpdates = b.masks.UpdateCount()
}

func (b *androidVulkanBackend) ensureFullAtlas() error {
	if b.atlasLoaded {
		return nil
	}
	atlas := font.Atlas()
	pixels, w, h, err := imageToPremultipliedRGBA(atlas)
	if err != nil {
		return err
	}
	tex, err := b.createTexture(w, h, vkFormatR8G8B8A8UNorm)
	if err != nil {
		return err
	}
	if err := b.uploadTextureRegion(tex.image, 0, 0, w, h, 4, pixels, w*4, true); err != nil {
		b.destroyTexture(&tex)
		return err
	}
	b.destroyTexture(&b.atlasTex)
	b.atlasTex = tex
	b.atlasLoaded = true
	return nil
}

func (b *androidVulkanBackend) imageTexture(batch render.Batch) (vkTexture, error) {
	if batch.Image == nil {
		return vkTexture{}, fmt.Errorf("vulkan: image batch has no resource")
	}
	if entry, ok := b.images[batch.Texture]; ok {
		if entry.last != b.serial {
			entry.last = b.serial
			b.images[batch.Texture] = entry
		}
		return entry, nil
	}
	pixels, w, h, err := imageToPremultipliedRGBA(batch.Image)
	if err != nil {
		return vkTexture{}, err
	}
	for oldKey, oldItem := range b.images {
		if oldKey.ID == batch.Texture.ID && oldKey.Version < batch.Texture.Version &&
			oldItem.last+gpuFramesInFlight <= b.serial && oldItem.width == w && oldItem.height == h {
			if err := b.uploadTextureRegion(oldItem.image, 0, 0, w, h, 4, pixels, w*4, false); err == nil {
				delete(b.images, oldKey)
				oldItem.last = b.serial
				b.images[batch.Texture] = oldItem
				b.stats.TextureUploads++
				b.stats.UploadBytes += int64(w) * int64(h) * 4
				return oldItem, nil
			}
		}
	}
	tex, err := b.createTexture(w, h, vkFormatR8G8B8A8UNorm)
	if err != nil {
		return vkTexture{}, err
	}
	if err := b.uploadTextureRegion(tex.image, 0, 0, w, h, 4, pixels, w*4, true); err != nil {
		b.destroyTexture(&tex)
		return vkTexture{}, err
	}
	tex.last = b.serial
	b.images[batch.Texture] = tex
	b.usedBytes += tex.bytes
	b.imagesDirty = true
	b.stats.TextureUploads++
	b.stats.UploadBytes += int64(w) * int64(h) * 4
	return tex, nil
}

func (b *androidVulkanBackend) trimImages() {
	if !b.imagesDirty && b.usedBytes <= gpuTextureBudget {
		return
	}
	b.imagesDirty = false
	for key, item := range b.images {
		if item.last+gpuFramesInFlight > b.serial {
			continue
		}
		for otherKey := range b.images {
			if otherKey.ID == key.ID && otherKey.Version > key.Version {
				b.usedBytes -= item.bytes
				b.destroyTexture(&item)
				delete(b.images, key)
				break
			}
		}
	}
	for b.usedBytes > gpuTextureBudget {
		var oldest render.TextureKey
		var found bool
		var ts uint64
		for key, item := range b.images {
			if item.last+gpuFramesInFlight <= b.serial && (!found || item.last < ts) {
				oldest, ts, found = key, item.last, true
			}
		}
		if !found {
			return
		}
		item := b.images[oldest]
		b.usedBytes -= item.bytes
		b.destroyTexture(&item)
		delete(b.images, oldest)
	}
}

func (b *androidVulkanBackend) waitAllSlots() {
	if b.device == 0 {
		return
	}
	b.vk.deviceWaitIdle(b.device)
}

var _ image.Image = (*image.RGBA)(nil)
