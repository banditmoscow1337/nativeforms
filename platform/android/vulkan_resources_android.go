//go:build android && cgo

package android

import (
	"fmt"
	"image"
	"runtime"
	"unsafe"

	"github.com/banditmoscow1337/minivk/vk"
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

func (b *androidVulkanBackend) createHostBuffer(size uint64, usage uint32) (buf, mem uint64, mapped unsafe.Pointer, err error) {
	info := vk.VkBufferCreateInfo{
		SType:       vk.VK_STRUCTURE_TYPE_BUFFER_CREATE_INFO,
		Size:        size,
		Usage:       usage,
		SharingMode: vk.VK_SHARING_MODE_EXCLUSIVE,
	}
	if rc := vk.VkCreateBuffer(b.device, &info, 0, &buf); rc != vk.VK_SUCCESS {
		return 0, 0, nil, fmt.Errorf("vulkan: vkCreateBuffer: %d", rc)
	}
	var reqs vk.VkMemoryRequirements
	vk.VkGetBufferMemoryRequirements(b.device, buf, &reqs)
	memType, err := vk.FindMemoryType(&b.memProps, reqs.MemoryTypeBits, vk.VK_MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.VK_MEMORY_PROPERTY_HOST_COHERENT_BIT)
	if err != nil {
		vk.VkDestroyBuffer(b.device, buf, 0)
		return 0, 0, nil, err
	}
	alloc := vk.VkMemoryAllocateInfo{
		SType:           vk.VK_STRUCTURE_TYPE_MEMORY_ALLOCATE_INFO,
		AllocationSize:  reqs.Size,
		MemoryTypeIndex: memType,
	}
	if rc := vk.VkAllocateMemory(b.device, &alloc, 0, &mem); rc != vk.VK_SUCCESS {
		vk.VkDestroyBuffer(b.device, buf, 0)
		return 0, 0, nil, fmt.Errorf("vulkan: vkAllocateMemory: %d", rc)
	}
	if rc := vk.VkBindBufferMemory(b.device, buf, mem, 0); rc != vk.VK_SUCCESS {
		vk.VkFreeMemory(b.device, mem, 0)
		vk.VkDestroyBuffer(b.device, buf, 0)
		return 0, 0, nil, fmt.Errorf("vulkan: vkBindBufferMemory: %d", rc)
	}
	if rc := vk.VkMapMemory(b.device, mem, 0, size, 0, &mapped); rc != vk.VK_SUCCESS {
		vk.VkFreeMemory(b.device, mem, 0)
		vk.VkDestroyBuffer(b.device, buf, 0)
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
		vk.VkQueueWaitIdle(b.queue)
		vk.VkUnmapMemory(b.device, b.stagingMem)
		vk.VkDestroyBuffer(b.device, b.stagingBuf, 0)
		vk.VkFreeMemory(b.device, b.stagingMem, 0)
		b.stagingBuf, b.stagingMem, b.stagingPtr, b.stagingCap = 0, 0, nil, 0
	}
	buf, mem, ptr, err := b.createHostBuffer(capSize, vk.VK_BUFFER_USAGE_TRANSFER_SRC_BIT)
	if err != nil {
		return err
	}
	b.stagingBuf, b.stagingMem, b.stagingPtr, b.stagingCap = buf, mem, ptr, capSize
	return nil
}

func (b *androidVulkanBackend) allocateDescriptorSet(view, sampler uint64) (uint64, error) {
	layout := b.setLayout
	alloc := vk.VkDescriptorSetAllocateInfo{
		SType:              vk.VK_STRUCTURE_TYPE_DESCRIPTOR_SET_ALLOCATE_INFO,
		DescriptorPool:     b.descPool,
		DescriptorSetCount: 1,
		PSetLayouts:        &layout,
	}
	var set uint64
	if rc := vk.VkAllocateDescriptorSets(b.device, &alloc, &set); rc != vk.VK_SUCCESS || set == 0 {
		return 0, fmt.Errorf("vulkan: vkAllocateDescriptorSets: %d", rc)
	}
	imgInfo := vk.VkDescriptorImageInfo{
		Sampler:     sampler,
		ImageView:   view,
		ImageLayout: vk.VK_IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
	}
	write := vk.VkWriteDescriptorSet{
		SType:           vk.VK_STRUCTURE_TYPE_WRITE_DESCRIPTOR_SET,
		DstSet:          set,
		DstBinding:      0,
		DescriptorCount: 1,
		DescriptorType:  vk.VK_DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
		PImageInfo:      &imgInfo,
	}
	vk.VkUpdateDescriptorSets(b.device, 1, &write, 0, nil)
	runtime.KeepAlive(imgInfo)
	return set, nil
}

func (b *androidVulkanBackend) createTexture(width, height int, format uint32) (vkTexture, error) {
	info := vk.VkImageCreateInfo{
		SType:         vk.VK_STRUCTURE_TYPE_IMAGE_CREATE_INFO,
		ImageType:     vk.VK_IMAGE_TYPE_2D,
		Format:        format,
		Extent:        vk.VkExtent3D{Width: uint32(width), Height: uint32(height), Depth: 1},
		MipLevels:     1,
		ArrayLayers:   1,
		Samples:       vk.VK_SAMPLE_COUNT_1_BIT,
		Tiling:        vk.VK_IMAGE_TILING_OPTIMAL,
		Usage:         vk.VK_IMAGE_USAGE_TRANSFER_DST_BIT | vk.VK_IMAGE_USAGE_SAMPLED_BIT,
		SharingMode:   vk.VK_SHARING_MODE_EXCLUSIVE,
		InitialLayout: vk.VK_IMAGE_LAYOUT_UNDEFINED,
	}
	var img uint64
	if rc := vk.VkCreateImage(b.device, &info, 0, &img); rc != vk.VK_SUCCESS {
		return vkTexture{}, fmt.Errorf("vulkan: vkCreateImage: %d", rc)
	}
	var reqs vk.VkMemoryRequirements
	vk.VkGetImageMemoryRequirements(b.device, img, &reqs)
	memType, err := vk.FindMemoryType(&b.memProps, reqs.MemoryTypeBits, vk.VK_MEMORY_PROPERTY_DEVICE_LOCAL_BIT)
	if err != nil {
		vk.VkDestroyImage(b.device, img, 0)
		return vkTexture{}, err
	}
	alloc := vk.VkMemoryAllocateInfo{
		SType:           vk.VK_STRUCTURE_TYPE_MEMORY_ALLOCATE_INFO,
		AllocationSize:  reqs.Size,
		MemoryTypeIndex: memType,
	}
	var mem uint64
	if rc := vk.VkAllocateMemory(b.device, &alloc, 0, &mem); rc != vk.VK_SUCCESS {
		vk.VkDestroyImage(b.device, img, 0)
		return vkTexture{}, fmt.Errorf("vulkan: vkAllocateMemory(image): %d", rc)
	}
	if rc := vk.VkBindImageMemory(b.device, img, mem, 0); rc != vk.VK_SUCCESS {
		vk.VkFreeMemory(b.device, mem, 0)
		vk.VkDestroyImage(b.device, img, 0)
		return vkTexture{}, fmt.Errorf("vulkan: vkBindImageMemory: %d", rc)
	}
	viewInfo := vk.VkImageViewCreateInfo{
		SType:            vk.VK_STRUCTURE_TYPE_IMAGE_VIEW_CREATE_INFO,
		Image:            img,
		ViewType:         vk.VK_IMAGE_VIEW_TYPE_2D,
		Format:           format,
		SubresourceRange: [5]uint32{vk.VK_IMAGE_ASPECT_COLOR_BIT, 0, 1, 0, 1},
	}
	var view uint64
	if rc := vk.VkCreateImageView(b.device, &viewInfo, 0, &view); rc != vk.VK_SUCCESS {
		vk.VkFreeMemory(b.device, mem, 0)
		vk.VkDestroyImage(b.device, img, 0)
		return vkTexture{}, fmt.Errorf("vulkan: vkCreateImageView: %d", rc)
	}
	linSet, err := b.allocateDescriptorSet(view, b.linearSampler)
	if err != nil {
		vk.VkDestroyImageView(b.device, view, 0)
		vk.VkFreeMemory(b.device, mem, 0)
		vk.VkDestroyImage(b.device, img, 0)
		return vkTexture{}, err
	}
	nearSet, err := b.allocateDescriptorSet(view, b.nearestSampler)
	if err != nil {
		vk.VkFreeDescriptorSets(b.device, b.descPool, 1, &linSet)
		vk.VkDestroyImageView(b.device, view, 0)
		vk.VkFreeMemory(b.device, mem, 0)
		vk.VkDestroyImage(b.device, img, 0)
		return vkTexture{}, err
	}
	bpp := int64(4)
	if format == vk.VK_FORMAT_R8_UNORM {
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
		vk.VkFreeDescriptorSets(b.device, b.descPool, 1, &t.linearSet)
	}
	if t.nearestSet != 0 {
		vk.VkFreeDescriptorSets(b.device, b.descPool, 1, &t.nearestSet)
	}
	if t.view != 0 {
		vk.VkDestroyImageView(b.device, t.view, 0)
	}
	if t.image != 0 {
		vk.VkDestroyImage(b.device, t.image, 0)
	}
	if t.memory != 0 {
		vk.VkFreeMemory(b.device, t.memory, 0)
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

	vk.VkResetCommandBuffer(b.uploadCmd, 0)
	begin := vk.VkCommandBufferBeginInfo{
		SType: vk.VK_STRUCTURE_TYPE_COMMAND_BUFFER_BEGIN_INFO,
		Flags: vk.VK_COMMAND_BUFFER_USAGE_ONE_TIME_SUBMIT_BIT,
	}
	if rc := vk.VkBeginCommandBuffer(b.uploadCmd, &begin); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: begin upload cmd: %d", rc)
	}
	oldLayout := uint32(vk.VK_IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL)
	srcStage := uint32(vk.VK_PIPELINE_STAGE_FRAGMENT_SHADER_BIT)
	srcAccess := uint32(vk.VK_ACCESS_SHADER_READ_BIT)
	if initial {
		oldLayout = vk.VK_IMAGE_LAYOUT_UNDEFINED
		srcStage = vk.VK_PIPELINE_STAGE_TOP_OF_PIPE_BIT
		srcAccess = 0
	}
	toDst := vk.VkImageMemoryBarrier{
		SType:               vk.VK_STRUCTURE_TYPE_IMAGE_MEMORY_BARRIER,
		SrcAccessMask:       srcAccess,
		DstAccessMask:       vk.VK_ACCESS_TRANSFER_WRITE_BIT,
		OldLayout:           oldLayout,
		NewLayout:           vk.VK_IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL,
		SrcQueueFamilyIndex: vk.VK_QUEUE_FAMILY_IGNORED,
		DstQueueFamilyIndex: vk.VK_QUEUE_FAMILY_IGNORED,
		Image:               dstImage,
		SubresourceRange: vk.VkImageSubresourceRange{
			AspectMask: vk.VK_IMAGE_ASPECT_COLOR_BIT,
			LevelCount: 1,
			LayerCount: 1,
		},
	}
	vk.VkCmdPipelineBarrier(b.uploadCmd, srcStage, vk.VK_PIPELINE_STAGE_TRANSFER_BIT, 0, 0, nil, 0, nil, 1, &toDst)

	region := vk.VkBufferImageCopy{
		ImageSubresource: vk.VkImageSubresourceLayers{
			AspectMask: vk.VK_IMAGE_ASPECT_COLOR_BIT,
			LayerCount: 1,
		},
		ImageOffset: vk.VkOffset3D{X: int32(x), Y: int32(y)},
		ImageExtent: vk.VkExtent3D{Width: uint32(w), Height: uint32(h), Depth: 1},
	}
	vk.VkCmdCopyBufferToImage(b.uploadCmd, b.stagingBuf, dstImage, vk.VK_IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL, 1, &region)

	toRead := vk.VkImageMemoryBarrier{
		SType:               vk.VK_STRUCTURE_TYPE_IMAGE_MEMORY_BARRIER,
		SrcAccessMask:       vk.VK_ACCESS_TRANSFER_WRITE_BIT,
		DstAccessMask:       vk.VK_ACCESS_SHADER_READ_BIT,
		OldLayout:           vk.VK_IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL,
		NewLayout:           vk.VK_IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
		SrcQueueFamilyIndex: vk.VK_QUEUE_FAMILY_IGNORED,
		DstQueueFamilyIndex: vk.VK_QUEUE_FAMILY_IGNORED,
		Image:               dstImage,
		SubresourceRange: vk.VkImageSubresourceRange{
			AspectMask: vk.VK_IMAGE_ASPECT_COLOR_BIT,
			LevelCount: 1,
			LayerCount: 1,
		},
	}
	vk.VkCmdPipelineBarrier(b.uploadCmd, vk.VK_PIPELINE_STAGE_TRANSFER_BIT, vk.VK_PIPELINE_STAGE_FRAGMENT_SHADER_BIT, 0, 0, nil, 0, nil, 1, &toRead)
	if rc := vk.VkEndCommandBuffer(b.uploadCmd); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: end upload cmd: %d", rc)
	}
	cmd := b.uploadCmd
	submit := vk.VkSubmitInfo{
		SType:              vk.VK_STRUCTURE_TYPE_SUBMIT_INFO,
		CommandBufferCount: 1,
		PCommandBuffers:    &cmd,
	}
	if rc := vk.VkQueueSubmit(b.queue, 1, &submit, 0); rc != vk.VK_SUCCESS {
		return fmt.Errorf("vulkan: submit upload cmd: %d", rc)
	}
	vk.VkQueueWaitIdle(b.queue)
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
	tex, err := b.createTexture(w, h, vk.VK_FORMAT_R8G8B8A8_UNORM)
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
	tex, err := b.createTexture(w, h, vk.VK_FORMAT_R8G8B8A8_UNORM)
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
	vk.VkDeviceWaitIdle(b.device)
}

var _ image.Image = (*image.RGBA)(nil)
