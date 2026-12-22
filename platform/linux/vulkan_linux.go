//go:build linux

package linux

import (
	"fmt"

	"github.com/banditmoscow1337/nativeforms/internal/vksurface"
	"github.com/banditmoscow1337/nativeforms/render"
	"github.com/ebitengine/purego"
)

func openXlibVulkanSurface(windowID uint32, width, height int) (*vksurface.Backend, error) {
	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("xlib: %v: %w", err, render.ErrUnavailable)
	}
	openSym, err := purego.Dlsym(lib, "XOpenDisplay")
	if err != nil {
		return nil, fmt.Errorf("xlib: XOpenDisplay: %v: %w", err, render.ErrUnavailable)
	}
	closeSym, err := purego.Dlsym(lib, "XCloseDisplay")
	if err != nil {
		return nil, fmt.Errorf("xlib: XCloseDisplay: %v: %w", err, render.ErrUnavailable)
	}
	var xOpenDisplay func(uintptr) uintptr
	var xCloseDisplay func(uintptr) int32
	purego.RegisterFunc(&xOpenDisplay, openSym)
	purego.RegisterFunc(&xCloseDisplay, closeSym)

	dpy := xOpenDisplay(0)
	if dpy == 0 {
		return nil, fmt.Errorf("xlib: XOpenDisplay returned nil: %w", render.ErrUnavailable)
	}
	ext, err := vksurface.SurfaceExtension("xlib")
	if err != nil {
		xCloseDisplay(dpy)
		return nil, err
	}
	b, err := vksurface.New(ext)
	if err != nil {
		xCloseDisplay(dpy)
		return nil, err
	}
	b.SetOnClose(func() { xCloseDisplay(dpy) })
	if err := b.AttachSurface(vksurface.SurfaceHandle{
		Backend: "xlib",
		Display: dpy,
		Handle:  uintptr(windowID),
	}, width, height); err != nil {
		_ = b.Close()
		return nil, err
	}
	return b, nil
}

func openXcbVulkanSurface(windowID uint32, width, height int) (*vksurface.Backend, error) {
	lib, err := purego.Dlopen("libxcb.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("xcb: %v: %w", err, render.ErrUnavailable)
	}
	connSym, err := purego.Dlsym(lib, "xcb_connect")
	if err != nil {
		return nil, fmt.Errorf("xcb: xcb_connect: %v: %w", err, render.ErrUnavailable)
	}
	errSym, err := purego.Dlsym(lib, "xcb_connection_has_error")
	if err != nil {
		return nil, fmt.Errorf("xcb: xcb_connection_has_error: %v: %w", err, render.ErrUnavailable)
	}
	discSym, err := purego.Dlsym(lib, "xcb_disconnect")
	if err != nil {
		return nil, fmt.Errorf("xcb: xcb_disconnect: %v: %w", err, render.ErrUnavailable)
	}
	var xcbConnect func(uintptr, uintptr) uintptr
	var xcbHasError func(uintptr) int32
	var xcbDisconnect func(uintptr)
	purego.RegisterFunc(&xcbConnect, connSym)
	purego.RegisterFunc(&xcbHasError, errSym)
	purego.RegisterFunc(&xcbDisconnect, discSym)

	conn := xcbConnect(0, 0)
	if conn == 0 {
		return nil, fmt.Errorf("xcb: xcb_connect returned nil: %w", render.ErrUnavailable)
	}
	if rc := xcbHasError(conn); rc != 0 {
		xcbDisconnect(conn)
		return nil, fmt.Errorf("xcb: connection error %d: %w", rc, render.ErrUnavailable)
	}
	ext, err := vksurface.SurfaceExtension("xcb")
	if err != nil {
		xcbDisconnect(conn)
		return nil, err
	}
	b, err := vksurface.New(ext)
	if err != nil {
		xcbDisconnect(conn)
		return nil, err
	}
	b.SetOnClose(func() { xcbDisconnect(conn) })
	if err := b.AttachSurface(vksurface.SurfaceHandle{
		Backend: "xcb",
		Display: conn,
		Handle:  uintptr(windowID),
	}, width, height); err != nil {
		_ = b.Close()
		return nil, err
	}
	return b, nil
}

func newX11VulkanBackend(windowID uint32, width, height int) (render.Backend, error) {
	if windowID == 0 {
		return nil, fmt.Errorf("x11: missing window ID for Vulkan surface: %w", render.ErrUnavailable)
	}
	if b, err := openXlibVulkanSurface(windowID, width, height); err == nil {
		return b, nil
	} else if b, xcbErr := openXcbVulkanSurface(windowID, width, height); xcbErr == nil {
		return b, nil
	} else {
		return nil, fmt.Errorf("x11: vulkan unavailable (xlib: %v; xcb: %v): %w", err, xcbErr, render.ErrUnavailable)
	}
}

func newWaylandVulkanBackend(displayPtr, surfacePtr uintptr, width, height int) (render.Backend, error) {
	if displayPtr == 0 || surfacePtr == 0 {
		return nil, fmt.Errorf("wayland: VK_KHR_wayland_surface requires libwayland-client wl_display/wl_surface: %w", render.ErrUnavailable)
	}
	ext, err := vksurface.SurfaceExtension("wayland")
	if err != nil {
		return nil, err
	}
	b, err := vksurface.New(ext)
	if err != nil {
		return nil, err
	}
	if err := b.AttachSurface(vksurface.SurfaceHandle{
		Backend: "wayland",
		Display: displayPtr,
		Handle:  surfacePtr,
	}, width, height); err != nil {
		_ = b.Close()
		return nil, err
	}
	return b, nil
}
