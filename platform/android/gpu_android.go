//go:build android && cgo

package android

import (
	"fmt"
	"os"

	"github.com/banditmoscow1337/nativeforms/render"
)

// newDefaultHardwareBackend tries Vulkan first, then falls back to OpenGL ES 3.0
// before letting software.Open drop to the CPU software backend.
func newDefaultHardwareBackend() (render.Backend, error) {
	switch os.Getenv("NATIVEFORMS_ANDROID_GPU") {
	case "gles":
		return newAndroidGLESBackend()
	case "vulkan":
		return newAndroidVulkanBackend()
	}
	if vkBackend, err := newAndroidVulkanBackend(); err == nil {
		return vkBackend, nil
	} else if glesBackend, glesErr := newAndroidGLESBackend(); glesErr == nil {
		return glesBackend, nil
	} else {
		return nil, fmt.Errorf("android: hardware GPU unavailable (vulkan: %v; gles3: %v): %w", err, glesErr, render.ErrUnavailable)
	}
}
