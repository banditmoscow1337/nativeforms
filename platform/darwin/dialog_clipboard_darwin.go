//go:build darwin && (amd64 || arm64)

package darwin

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/ebitengine/purego/objc"
)

// ClipboardText reads UTF-8 plain text from the macOS general NSPasteboard.
func (w *Window) ClipboardText() (string, error) {
	if w == nil || w.window == 0 {
		return "", fmt.Errorf("darwin: clipboard needs a running window")
	}
	board := class("NSPasteboard").Send(selector("generalPasteboard"))
	value := board.Send(selector("stringForType:"), nsString("public.utf8-plain-text"))
	if value == 0 {
		return "", nil
	}
	if objc.Send[uintptr](value, selector("lengthOfBytesUsingEncoding:"), uint64(4)) > platform.ClipboardTextLimit {
		return "", fmt.Errorf("darwin: clipboard text is too large")
	}
	text := stringValue(value)
	if err := platform.ValidateClipboardText(text); err != nil {
		return "", err
	}
	return text, nil
}

// SetClipboardText writes validated UTF-8 plain text to the macOS general NSPasteboard.
func (w *Window) SetClipboardText(value string) error {
	if w == nil || w.window == 0 {
		return fmt.Errorf("darwin: clipboard needs a running window")
	}
	if err := platform.ValidateClipboardText(value); err != nil {
		return err
	}
	board := class("NSPasteboard").Send(selector("generalPasteboard"))
	board.Send(selector("clearContents"))
	if !objc.Send[bool](board, selector("setString:forType:"), nsString(value), nsString("public.utf8-plain-text")) {
		return fmt.Errorf("darwin: clipboard write failed")
	}
	return nil
}

func (w *Window) openModalPanel(chooseFiles, chooseDirs bool, label string) (string, error) {
	if w == nil || w.window == 0 {
		return "", fmt.Errorf("darwin: %s dialog needs a running window", label)
	}
	panel := class("NSOpenPanel").Send(selector("openPanel"))
	if panel == 0 {
		return "", fmt.Errorf("darwin: NSOpenPanel unavailable")
	}
	panel.Send(selector("setCanChooseDirectories:"), chooseDirs)
	panel.Send(selector("setCanChooseFiles:"), chooseFiles)
	panel.Send(selector("setAllowsMultipleSelection:"), false)
	if objc.Send[int64](panel, selector("runModal")) != 1 {
		return "", nil
	}
	return stringValue(panel.Send(selector("URL")).Send(selector("path"))), nil
}

// OpenFile displays a native macOS NSOpenPanel for selecting a file, returning
// the chosen path or an empty string if canceled.
func (w *Window) OpenFile() (string, error) {
	return w.openModalPanel(true, false, "file")
}

// OpenFolder chooses a project directory with a native macOS panel.
func (w *Window) OpenFolder() (string, error) {
	return w.openModalPanel(false, true, "folder")
}

// SaveFile displays a native macOS NSSavePanel prefilled with defaultName,
// returning the chosen path or an empty string if canceled.
func (w *Window) SaveFile(defaultName string) (string, error) {
	if w == nil || w.window == 0 {
		return "", fmt.Errorf("darwin: file dialog needs a running window")
	}
	panel := class("NSSavePanel").Send(selector("savePanel"))
	if panel == 0 {
		return "", fmt.Errorf("darwin: NSSavePanel unavailable")
	}
	if defaultName != "" {
		panel.Send(selector("setNameFieldStringValue:"), nsString(defaultName))
	}
	if objc.Send[int64](panel, selector("runModal")) != 1 {
		return "", nil
	}
	return stringValue(panel.Send(selector("URL")).Send(selector("path"))), nil
}

func isExternalURL(target string) bool {
	u, err := url.Parse(target)
	if err != nil || len(u.Scheme) < 2 {
		return false
	}
	return true
}

// OpenExternal opens a local file path or URL in the default macOS application
// via NSWorkspace.sharedWorkspace.openURL:.
func OpenExternal(pathOrURL string) error {
	target := strings.TrimSpace(pathOrURL)
	if target == "" {
		return fmt.Errorf("darwin: empty path or URL")
	}
	if err := loadAppKit(); err != nil {
		return err
	}
	var nsURL objc.ID
	if isExternalURL(target) {
		nsURL = class("NSURL").Send(selector("URLWithString:"), nsString(target))
	} else {
		nsURL = class("NSURL").Send(selector("fileURLWithPath:"), nsString(target))
	}
	if nsURL == 0 {
		return fmt.Errorf("darwin: invalid URL or path %q", pathOrURL)
	}
	ws := class("NSWorkspace").Send(selector("sharedWorkspace"))
	if ws == 0 {
		return fmt.Errorf("darwin: NSWorkspace unavailable")
	}
	if !objc.Send[bool](ws, selector("openURL:"), nsURL) {
		return fmt.Errorf("darwin: failed to open %q", pathOrURL)
	}
	return nil
}
