//go:build android && cgo

package android

import (
	"fmt"
	"image"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/internal/vksurface"
	"github.com/banditmoscow1337/nativeforms/render"
)

type androidVulkanBackend struct {
	backend *vksurface.Backend
}

var _ gpuBackend = (*androidVulkanBackend)(nil)

func newAndroidVulkanBackend() (*androidVulkanBackend, error) {
	ext, err := vksurface.SurfaceExtension("android")
	if err != nil {
		return nil, err
	}
	b, err := vksurface.New(ext)
	if err != nil {
		return nil, err
	}
	return &androidVulkanBackend{backend: b}, nil
}

func (b *androidVulkanBackend) Kind() render.Kind           { return b.backend.Kind() }
func (b *androidVulkanBackend) BackendName() string         { return b.backend.BackendName() }
func (b *androidVulkanBackend) RenderStats() ui.RenderStats { return b.backend.RenderStats() }
func (b *androidVulkanBackend) SetDrawableSize(w, h int)    { b.backend.SetDrawableSize(w, h) }
func (b *androidVulkanBackend) DetachSurface()              { b.backend.DetachSurface() }
func (b *androidVulkanBackend) Close() error                { return b.backend.Close() }

func (b *androidVulkanBackend) AttachSurface(window uintptr, width, height int) error {
	if window == 0 {
		return fmt.Errorf("vulkan: nil ANativeWindow")
	}
	return b.backend.AttachSurface(vksurface.SurfaceHandle{
		Backend: "android",
		Handle:  window,
	}, width, height)
}

func (b *androidVulkanBackend) RenderAtScale(frame ui.Frame, dst *image.RGBA, scale float32) error {
	return b.backend.RenderAtScale(frame, dst, scale)
}
