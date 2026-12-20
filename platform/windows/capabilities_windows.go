//go:build windows && (amd64 || arm64)

package windows

import "github.com/banditmoscow1337/nativeforms/platform"

// Capabilities reports the desktop features supported by the Windows backend.
func Capabilities() platform.Capabilities {
	return platform.Capabilities{
		SoftwareFrame: true, Pointer: true, Keyboard: true, TextInput: true,
		Clipboard: true, IME: true, MultipleWindows: true, DragDrop: true,
		FileDialog: true, Tray: true, Frameless: true,
	}
}

// Capabilities reports the desktop features supported by w.
func (w *Window) Capabilities() platform.Capabilities { return Capabilities() }
