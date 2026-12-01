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

const (
	FeatureClipboard       Feature = "clipboard"
	FeatureIME             Feature = "ime"
	FeatureMultipleWindows Feature = "multiple-windows"
	FeatureDragDrop        Feature = "drag-drop"
	FeatureFileDialog      Feature = "file-dialog"
	FeatureWayland         Feature = "wayland"
	FeatureTray            Feature = "tray"
	FeatureFrameless       Feature = "frameless"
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

const ClipboardTextLimit = 16 << 20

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

func Unsupported(backend string, feature Feature) error {
	return fmt.Errorf("%s: %s: %w", backend, feature, ErrUnsupported)
}
