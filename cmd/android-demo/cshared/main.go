//go:build android && cgo

// Command cshared builds the nativeForms Android demo as a direct NDK
// c-shared library (libnativeforms_demo.so) with a thin manual JNI bridge,
// eliminating the gomobile/gobind toolchain dependency.
package main

/*
#cgo LDFLAGS: -landroid -llog
#include <stdlib.h>
#include <string.h>
#include "jni_bridge.h"
*/
import "C"

import (
	"errors"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/cmd/android-demo/mobile"
)

func main() {}

type sessionEntry struct {
	session *mobile.Session
	hostRef C.uintptr_t
}

var (
	sessionsMu  sync.RWMutex
	sessions    = map[int64]*sessionEntry{}
	nextSession atomic.Int64
)

func lookupSession(handle int64) *mobile.Session {
	if handle == 0 {
		return nil
	}
	sessionsMu.RLock()
	entry := sessions[handle]
	sessionsMu.RUnlock()
	if entry == nil {
		return nil
	}
	return entry.session
}

func cStringToGo(ptr *C.char, length C.int32_t) string {
	if ptr == nil || length <= 0 {
		return ""
	}
	return C.GoStringN(ptr, C.int(length))
}

func goStringToCOut(s string, outBuf **C.char, outLen *C.int32_t) {
	if len(s) == 0 {
		*outBuf = nil
		*outLen = 0
		return
	}
	n := C.size_t(len(s))
	buf := (*C.char)(C.malloc(n))
	if buf == nil {
		*outBuf = nil
		*outLen = 0
		return
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(buf)), len(s)), s)
	*outBuf = buf
	*outLen = C.int32_t(len(s))
}

func goStringBytesPtr(s string) (*C.char, C.int32_t) {
	if len(s) == 0 {
		return nil, 0
	}
	// Allocate C copy so the pointer satisfies cgo pointer-passing rules.
	buf := (*C.char)(C.malloc(C.size_t(len(s))))
	if buf == nil {
		return nil, 0
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(buf)), len(s)), s)
	return buf, C.int32_t(len(s))
}

// jniHost implements mobile.HostCallbacks by calling into Kotlin NativeFormsHost via JNI.
type jniHost struct {
	ref C.uintptr_t
}

func (h *jniHost) RequestFrame() {
	C.nf_host_request_frame(h.ref)
}

func (h *jniHost) SetKeyboardVisible(visible bool, inputType int32) {
	vis := C.int(0)
	if visible {
		vis = 1
	}
	C.nf_host_set_keyboard_visible(h.ref, vis, C.int32_t(inputType))
}

func (h *jniHost) UpdateCursorRect(x, y, w, hRect float32) {
	C.nf_host_update_cursor_rect(h.ref, C.float(x), C.float(y), C.float(w), C.float(hRect))
}

func (h *jniHost) ClipboardRead() string {
	var buf *C.char
	var n C.int32_t
	C.nf_host_clipboard_read(h.ref, &buf, &n)
	if buf == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(buf))
	return cStringToGo(buf, n)
}

func (h *jniHost) ClipboardWrite(text string) {
	ptr, n := goStringBytesPtr(text)
	if ptr != nil {
		defer C.free(unsafe.Pointer(ptr))
	}
	C.nf_host_clipboard_write(h.ref, ptr, n)
}

func (h *jniHost) Haptic(kind int32) {
	C.nf_host_haptic(h.ref, C.int32_t(kind))
}

func (h *jniHost) OpenFileDialog(requestID, mode int32, defaultName string) {
	ptr, n := goStringBytesPtr(defaultName)
	if ptr != nil {
		defer C.free(unsafe.Pointer(ptr))
	}
	C.nf_host_open_file_dialog(h.ref, C.int32_t(requestID), C.int32_t(mode), ptr, n)
}

func (h *jniHost) OpenExternal(uriOrPath, mimeType string) error {
	uriPtr, uriLen := goStringBytesPtr(uriOrPath)
	if uriPtr != nil {
		defer C.free(unsafe.Pointer(uriPtr))
	}
	mimePtr, mimeLen := goStringBytesPtr(mimeType)
	if mimePtr != nil {
		defer C.free(unsafe.Pointer(mimePtr))
	}
	var errBuf *C.char
	var errLen C.int32_t
	rc := C.nf_host_open_external(h.ref, uriPtr, uriLen, mimePtr, mimeLen, &errBuf, &errLen)
	if errBuf != nil {
		defer C.free(unsafe.Pointer(errBuf))
	}
	if rc != 0 {
		msg := cStringToGo(errBuf, errLen)
		if msg == "" {
			msg = "android openExternal failed"
		}
		return errors.New(msg)
	}
	return nil
}

func (h *jniHost) ShapeText(text string, size, scale float32) []byte {
	ptr, n := goStringBytesPtr(text)
	if ptr != nil {
		defer C.free(unsafe.Pointer(ptr))
	}
	var outBuf *C.uint8_t
	var outLen C.int32_t
	C.nf_host_shape_text(h.ref, ptr, n, C.float(size), C.float(scale), &outBuf, &outLen)
	if outBuf == nil || outLen <= 0 {
		return nil
	}
	defer C.free(unsafe.Pointer(outBuf))
	return C.GoBytes(unsafe.Pointer(outBuf), C.int(outLen))
}

// --- Exported C entry points called by jni_bridge.c ---

//export nfNewSession
func nfNewSession(hostRef C.uintptr_t) C.int64_t {
	sess, err := mobile.NewSession(&jniHost{ref: hostRef})
	if err != nil || sess == nil {
		return 0
	}
	id := nextSession.Add(1)
	sessionsMu.Lock()
	sessions[id] = &sessionEntry{
		session: sess,
		hostRef: hostRef,
	}
	sessionsMu.Unlock()
	return C.int64_t(id)
}

//export nfCloseSession
func nfCloseSession(handle C.int64_t) {
	sessionsMu.Lock()
	entry := sessions[int64(handle)]
	delete(sessions, int64(handle))
	sessionsMu.Unlock()
	if entry == nil {
		return
	}
	entry.session.Close()
	C.nf_host_delete_global(entry.hostRef)
}

//export nfOnSurfaceCreated
func nfOnSurfaceCreated(handle C.int64_t, windowPtr C.int64_t, width, height C.int32_t, density C.float) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnSurfaceCreated(int64(windowPtr), int32(width), int32(height), float32(density))
	}
}

//export nfOnSurfaceChanged
func nfOnSurfaceChanged(handle C.int64_t, width, height C.int32_t, density C.float) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnSurfaceChanged(int32(width), int32(height), float32(density))
	}
}

//export nfOnSurfaceDestroyed
func nfOnSurfaceDestroyed(handle C.int64_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnSurfaceDestroyed()
	}
}

//export nfOnConfigurationChanged
func nfOnConfigurationChanged(handle C.int64_t, darkMode C.int32_t, fontScale C.float) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnConfigurationChanged(darkMode != 0, float32(fontScale))
	}
}

//export nfOnFrame
func nfOnFrame(handle C.int64_t, nowNanos C.int64_t) C.int32_t {
	if s := lookupSession(int64(handle)); s != nil && s.OnFrame(int64(nowNanos)) {
		return 1
	}
	return 0
}

//export nfOnTouch
func nfOnTouch(handle C.int64_t, action, pointerID C.int32_t, x, y C.float) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnTouch(int32(action), int32(pointerID), float32(x), float32(y))
	}
}

//export nfOnInsetsChanged
func nfOnInsetsChanged(handle C.int64_t, top, right, bottom, left, imeBottom C.float) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnInsetsChanged(float32(top), float32(right), float32(bottom), float32(left), float32(imeBottom))
	}
}

//export nfOnBackPressed
func nfOnBackPressed(handle C.int64_t) C.int32_t {
	if s := lookupSession(int64(handle)); s != nil && s.OnBackPressed() {
		return 1
	}
	return 0
}

//export nfOnCommitText
func nfOnCommitText(handle C.int64_t, text *C.char, textLen C.int32_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnCommitText(cStringToGo(text, textLen))
	}
}

//export nfOnSetComposing
func nfOnSetComposing(handle C.int64_t, text *C.char, textLen, cursorPos C.int32_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnSetComposing(cStringToGo(text, textLen), int32(cursorPos))
	}
}

//export nfOnFinishComposing
func nfOnFinishComposing(handle C.int64_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnFinishComposing()
	}
}

//export nfOnDeleteSurrounding
func nfOnDeleteSurrounding(handle C.int64_t, beforeLen, afterLen C.int32_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnDeleteSurrounding(int32(beforeLen), int32(afterLen))
	}
}

//export nfOnSetSelection
func nfOnSetSelection(handle C.int64_t, start, end C.int32_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnSetSelection(int32(start), int32(end))
	}
}

//export nfOnFileDialogResult
func nfOnFileDialogResult(handle C.int64_t, requestID C.int32_t, path *C.char, pathLen C.int32_t, errMsg *C.char, errLen C.int32_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnFileDialogResult(int32(requestID), cStringToGo(path, pathLen), cStringToGo(errMsg, errLen))
	}
}

//export nfOnDeepLink
func nfOnDeepLink(handle C.int64_t, uri *C.char, uriLen C.int32_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnDeepLink(cStringToGo(uri, uriLen))
	}
}

//export nfOnLifecycle
func nfOnLifecycle(handle C.int64_t, state C.int32_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.OnLifecycle(int32(state))
	}
}

//export nfGetTextBeforeCursor
func nfGetTextBeforeCursor(handle C.int64_t, maxLen C.int32_t, outBuf **C.char, outLen *C.int32_t) {
	s := lookupSession(int64(handle))
	if s == nil {
		*outBuf = nil
		*outLen = 0
		return
	}
	goStringToCOut(s.GetTextBeforeCursor(int32(maxLen)), outBuf, outLen)
}

//export nfGetTextAfterCursor
func nfGetTextAfterCursor(handle C.int64_t, maxLen C.int32_t, outBuf **C.char, outLen *C.int32_t) {
	s := lookupSession(int64(handle))
	if s == nil {
		*outBuf = nil
		*outLen = 0
		return
	}
	goStringToCOut(s.GetTextAfterCursor(int32(maxLen)), outBuf, outLen)
}

//export nfGetSelectedText
func nfGetSelectedText(handle C.int64_t, outBuf **C.char, outLen *C.int32_t) {
	s := lookupSession(int64(handle))
	if s == nil {
		*outBuf = nil
		*outLen = 0
		return
	}
	goStringToCOut(s.GetSelectedText(), outBuf, outLen)
}

//export nfGetSelectionStart
func nfGetSelectionStart(handle C.int64_t) C.int32_t {
	if s := lookupSession(int64(handle)); s != nil {
		return C.int32_t(s.GetSelectionStart())
	}
	return -1
}

//export nfGetSelectionEnd
func nfGetSelectionEnd(handle C.int64_t) C.int32_t {
	if s := lookupSession(int64(handle)); s != nil {
		return C.int32_t(s.GetSelectionEnd())
	}
	return -1
}

//export nfSelectTab
func nfSelectTab(handle C.int64_t, tabID *C.char, tabIDLen C.int32_t) {
	if s := lookupSession(int64(handle)); s != nil {
		s.SelectTab(cStringToGo(tabID, tabIDLen))
	}
}

//export nfLastFrameSummary
func nfLastFrameSummary(handle C.int64_t, outBuf **C.char, outLen *C.int32_t) {
	s := lookupSession(int64(handle))
	if s == nil {
		*outBuf = nil
		*outLen = 0
		return
	}
	goStringToCOut(s.LastFrameSummary(), outBuf, outLen)
}
