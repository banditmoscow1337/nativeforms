//go:build windows && (amd64 || arm64)

package windows

import (
	"bytes"
	"encoding/binary"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/platform"
)

// DeepLinkCopyDataID is the COPYDATASTRUCT.dwData tag ("NFDL") recognized by
// [App] when receiving a UTF-8 deep-link URI via WM_COPYDATA from a secondary
// launcher process.
const DeepLinkCopyDataID uintptr = 0x4E46444C

const maxCopyDataDeepLinkBytes = 8192

// DispatchDeepLink delivers a deep-link URI to the handler registered via
// [App.OnDeepLink] on the Win32 UI thread, or buffers it until a handler is
// installed. It is safe for concurrent use.
func (a *App) DispatchDeepLink(uri string) {
	a.dispatchDeepLink(uri)
}

func (a *App) dispatchLaunchArgs(args []string) {
	for _, uri := range platform.ExtractDeepLinkURIs(args) {
		a.dispatchDeepLink(uri)
	}
}

func (a *App) handleCopyData(lp uintptr) bool {
	if a == nil || lp == 0 {
		return false
	}
	cds := (*copyDataStruct)(unsafe.Add(nil, lp))
	if cds.LPData == 0 || cds.CBData == 0 || cds.CBData > maxCopyDataDeepLinkBytes {
		return false
	}
	raw := unsafe.Slice((*byte)(unsafe.Add(nil, cds.LPData)), int(cds.CBData))
	uri, ok := parseCopyDataDeepLink(cds.DWData, raw)
	if !ok {
		return false
	}
	a.dispatchDeepLink(uri)
	return true
}

func parseCopyDataDeepLink(dwData uintptr, data []byte) (string, bool) {
	if len(data) == 0 || len(data) > maxCopyDataDeepLinkBytes {
		return "", false
	}
	switch dwData {
	case DeepLinkCopyDataID:
		trimmed := bytes.TrimRight(data, "\x00")
		if len(trimmed) == 0 || !utf8.Valid(trimmed) {
			return "", false
		}
		uri := strings.TrimSpace(string(trimmed))
		if uri == "" {
			return "", false
		}
		return uri, true
	case 0:
		// Accept untagged UTF-8 or UTF-16LE WM_COPYDATA payloads only when
		// they parse as an explicit scheme:// deep-link URI.
		if s, ok := decodeCopyDataText(data); ok && platform.IsDeepLinkURI(s) {
			return strings.TrimSpace(s), true
		}
		return "", false
	default:
		return "", false
	}
}

func decodeCopyDataText(data []byte) (string, bool) {
	// Detect UTF-16LE (even length with zero high bytes typical of ASCII URIs).
	if len(data) >= 4 && len(data)%2 == 0 && bytes.IndexByte(data, 0) >= 0 {
		u16 := make([]uint16, len(data)/2)
		for i := range u16 {
			u16[i] = binary.LittleEndian.Uint16(data[i*2 : i*2+2])
		}
		for len(u16) > 0 && u16[len(u16)-1] == 0 {
			u16 = u16[:len(u16)-1]
		}
		if len(u16) > 0 {
			return string(utf16.Decode(u16)), true
		}
	}
	trimmed := bytes.TrimRight(data, "\x00")
	if len(trimmed) == 0 || !utf8.Valid(trimmed) {
		return "", false
	}
	return string(trimmed), true
}
