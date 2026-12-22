//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"

	"github.com/banditmoscow1337/nativeforms/internal/vksurface"
	"github.com/banditmoscow1337/nativeforms/render"
)

func newWin32VulkanBackend(hwnd, hinstance uintptr, width, height int) (render.Backend, error) {
	if hwnd == 0 || hinstance == 0 {
		return nil, fmt.Errorf("windows: missing HWND or HINSTANCE for Vulkan surface: %w", render.ErrUnavailable)
	}
	ext, err := vksurface.SurfaceExtension("win32")
	if err != nil {
		return nil, err
	}
	b, err := vksurface.New(ext)
	if err != nil {
		return nil, err
	}
	if err := b.AttachSurface(vksurface.SurfaceHandle{
		Backend: "win32",
		Display: hinstance,
		Handle:  hwnd,
	}, width, height); err != nil {
		_ = b.Close()
		return nil, err
	}
	return b, nil
}
