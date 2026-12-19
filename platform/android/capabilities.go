package android

import "github.com/banditmoscow1337/nativeforms/platform"

// Capabilities reports the platform features supported by the Android backend.
// Desktop-only features (MultipleWindows, Tray, DragDrop, Frameless, Wayland)
// are explicitly false.
func Capabilities() platform.Capabilities {
	return platform.Capabilities{
		SoftwareFrame:   true,
		Pointer:         true,
		Keyboard:        true,
		TextInput:       true,
		Clipboard:       true,
		IME:             true,
		FileDialog:      true,
		MultipleWindows: false,
		Tray:            false,
		DragDrop:        false,
		Frameless:       false,
		Wayland:         false,
	}
}

// CheckFeature reports whether feature is supported on Android, returning an
// error wrapping [platform.ErrUnsupported] when it is not.
func CheckFeature(feature platform.Feature) error {
	if Capabilities().Supports(feature) {
		return nil
	}
	return platform.Unsupported("android", feature)
}
