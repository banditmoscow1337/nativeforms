package platform

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

// ErrUnsupported is returned when a desktop backend does not implement a
// requested [Feature].
var ErrUnsupported = errors.New("nativeforms: platform feature is unsupported")

// Feature names an optional desktop platform capability.
type Feature string

// Optional desktop platform features queried via [Capabilities.Supports].
const (
	FeatureClipboard       Feature = "clipboard"        // Native UTF-8 clipboard read/write.
	FeatureIME             Feature = "ime"              // Input method editor composition.
	FeatureMultipleWindows Feature = "multiple-windows" // Multiple top-level windows per app.
	FeatureDragDrop        Feature = "drag-drop"        // OS file drag-and-drop onto windows.
	FeatureFileDialog      Feature = "file-dialog"      // Native open/save file and folder dialogs.
	FeatureWayland         Feature = "wayland"          // Linux Wayland display server backend.
	FeatureTray            Feature = "tray"             // System tray / menu bar status item.
	FeatureFrameless       Feature = "frameless"        // Borderless / custom-chrome windows.
)

// Capabilities reports which windowing, input, and OS features a backend supports.
type Capabilities struct {
	SoftwareFrame, Pointer, Keyboard, TextInput bool
	Clipboard, IME, MultipleWindows             bool
	DragDrop, FileDialog, Wayland               bool
	Tray, Frameless                             bool
}

// TrayOptions configures the desktop system tray / menu bar status item.
type TrayOptions struct {
	Title   string
	Tooltip string
	Icon    *ui.ImageResource
	Menu    []ui.MenuItem
	OnClick func()
}

// FileDialogs exposes native open-file, open-folder, and save-file dialogs.
type FileDialogs interface {
	OpenFile() (string, error)
	OpenFolder() (string, error)
	SaveFile(defaultName string) (string, error)
}

// TextClipboard exposes the same UTF-8 text clipboard operations on every
// desktop adapter. A backend may require a running window or an input serial.
type TextClipboard interface {
	ClipboardText() (string, error)
	SetClipboardText(value string) error
}

// ClipboardTextLimit is the maximum UTF-8 byte length accepted by
// [ValidateClipboardText] (16 MiB).
const ClipboardTextLimit = 16 << 20

// ValidateClipboardText verifies that value is valid UTF-8, contains no NUL
// bytes, and does not exceed [ClipboardTextLimit].
func ValidateClipboardText(value string) error {
	if len(value) > ClipboardTextLimit || !utf8.ValidString(value) || strings.IndexByte(value, 0) >= 0 {
		return fmt.Errorf("nativeforms: clipboard text must be UTF-8 without NUL and at most 16 MiB")
	}
	return nil
}

// ValidateSize checks a requested logical client size against the renderer limit.
func ValidateSize(width, height int, scale float32) error {
	if width < 1 || height < 1 || width > 16384 || height > 16384 {
		return fmt.Errorf("nativeforms: invalid client size %dx%d at scale %g", width, height, scale)
	}
	pw, ph := PixelSize(width, scale), PixelSize(height, scale)
	if pw < 1 || ph < 1 || pw > 16384 || ph > 16384 || int64(pw)*int64(ph) > 64*1024*1024 {
		return fmt.Errorf("nativeforms: invalid client size %dx%d at scale %g", width, height, scale)
	}
	return nil
}

// Supports reports whether the backend advertises feature.
func (c Capabilities) Supports(feature Feature) bool {
	switch feature {
	case FeatureClipboard:
		return c.Clipboard
	case FeatureIME:
		return c.IME
	case FeatureMultipleWindows:
		return c.MultipleWindows
	case FeatureDragDrop:
		return c.DragDrop
	case FeatureFileDialog:
		return c.FileDialog
	case FeatureWayland:
		return c.Wayland
	case FeatureTray:
		return c.Tray
	case FeatureFrameless:
		return c.Frameless
	}
	return false
}

// Unsupported wraps [ErrUnsupported] with backend and feature context.
func Unsupported(backend string, feature Feature) error {
	return fmt.Errorf("%s: %s: %w", backend, feature, ErrUnsupported)
}
