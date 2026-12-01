// Package vulkan provides a Vulkan graphics backend ([Backend]) that renders
// [github.com/banditmoscow1337/nativeforms/core.Frame] and
// [github.com/banditmoscow1337/nativeforms/render.DisplayList] draw batches
// into a host application's swapchain render pass via [github.com/banditmoscow1337/minivk/vk].
//
// All [Backend] methods are expected to run on the host's render thread while
// recording or managing the active Vulkan device.
package vulkan
