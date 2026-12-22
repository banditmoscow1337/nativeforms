// Package vksurface provides a shared zero-CGo Vulkan 1.0 swapchain renderer
// over github.com/banditmoscow1337/minivk/vk for Android, Windows, and Linux
// (X11 and Wayland) native window surfaces.
package vksurface

import _ "embed"

// Precompiled Vulkan 1.0 SPIR-V shaders built from shaders/*.vert and shaders/*.frag
// via: glslc --target-env=vulkan1.0 -O
var (
	//go:embed shaders/native.vert.spv
	nativeVertSPV []byte

	//go:embed shaders/native_atlas.frag.spv
	nativeAtlasFragSPV []byte

	//go:embed shaders/native_image.frag.spv
	nativeImageFragSPV []byte
)
