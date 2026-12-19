package android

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
