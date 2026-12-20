//go:build linux

package linux

import (
	"fmt"
	"os"

	"github.com/banditmoscow1337/nativeforms/platform"
)

// X11Capabilities reports the desktop features supported by [X11Window].
func X11Capabilities() platform.Capabilities {
	return platform.Capabilities{
		SoftwareFrame: true, Pointer: true, Keyboard: true, TextInput: true,
		Clipboard: true, MultipleWindows: true, DragDrop: true,
		Tray: true, Frameless: true,
	}
}

// WaylandCapabilities reports the desktop features supported by [WaylandWindow].
func WaylandCapabilities() platform.Capabilities {
	return platform.Capabilities{
		SoftwareFrame: true, Pointer: true, Keyboard: true, TextInput: true,
		Clipboard: true, MultipleWindows: true, DragDrop: true, Wayland: true,
		Tray: true, Frameless: true,
	}
}

// BackendName inspects WAYLAND_DISPLAY and DISPLAY and returns "wayland" or "x11".
func BackendName() (string, error) {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return "wayland", nil
	}
	if os.Getenv("DISPLAY") != "" {
		return "x11", nil
	}
	return "", fmt.Errorf("linux: neither WAYLAND_DISPLAY nor DISPLAY is set")
}
