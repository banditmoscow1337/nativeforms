//go:build android && cgo

package jni

/*
#cgo LDFLAGS: -landroid -llog
#include <stdint.h>
*/
import "C"

import (
	"sync"

	androidjni "github.com/banditmoscow1337/androidjni"
)

type bridgeEntry struct {
	bridge  Bridge
	hostRef androidjni.GlobalRef
	onClose func()
}

var (
	factoryMu sync.RWMutex
	factory   Factory

	bridges = androidjni.NewHandleTable[*bridgeEntry]()
)

// RegisterFactory sets the session factory invoked when Kotlin constructs
// JniNativeFormsBridge(host) directly.
func RegisterFactory(fn Factory) {
	factoryMu.Lock()
	factory = fn
	factoryMu.Unlock()
}

// RegisterBridge registers an existing [Bridge] in the JniNativeFormsBridge
// handle table and returns a handle suitable for JniNativeFormsBridge.fromHandle.
// The optional onClose callback runs when [UnregisterBridge] or nativeCloseSession
// releases the handle.
func RegisterBridge(b Bridge, onClose func()) int64 {
	if b == nil {
		return 0
	}
	return bridges.Add(&bridgeEntry{
		bridge:  b,
		onClose: onClose,
	})
}

// UnregisterBridge removes handle from the JniNativeFormsBridge table, runs its
// optional onClose callback, and releases any owned host GlobalRef.
func UnregisterBridge(handle int64) {
	entry, ok := bridges.Delete(handle)
	if !ok || entry == nil {
		return
	}
	if entry.onClose != nil {
		entry.onClose()
	}
	if entry.hostRef != 0 {
		_ = androidjni.WithEnv(func(env androidjni.Env) error {
			env.DeleteGlobalRef(entry.hostRef)
			return nil
		})
	}
}

func lookupBridge(handle int64) Bridge {
	entry, ok := bridges.Get(handle)
	if !ok || entry == nil {
		return nil
	}
	return entry.bridge
}

// --- Exported Kotlin -> Go JNI entry points (dev.nativeforms.androidkit.JniNativeFormsBridge) ---

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeNewSession creates a new session via the registered [Factory].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeNewSession
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeNewSession(rawEnv, rawCls uintptr, hostObj uintptr) int64 {
	_ = rawCls
	env := androidjni.Env(rawEnv)
	if hostObj == 0 {
		return 0
	}
	factoryMu.RLock()
	fn := factory
	factoryMu.RUnlock()
	if fn == nil {
		return 0
	}
	hostRef := env.NewGlobalRef(androidjni.Object(hostObj))
	if hostRef == 0 {
		return 0
	}
	b, onClose, err := fn(WrapHost(hostRef))
	if err != nil || b == nil {
		env.DeleteGlobalRef(hostRef)
		if err != nil {
			env.ThrowRuntime(err)
		}
		return 0
	}
	return bridges.Add(&bridgeEntry{
		bridge:  b,
		hostRef: hostRef,
		onClose: onClose,
	})
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeCloseSession closes and unregisters a session handle.
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeCloseSession
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeCloseSession(rawEnv, rawCls uintptr, handle int64) {
	_, _ = rawEnv, rawCls
	UnregisterBridge(handle)
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSurfaceCreated forwards ANativeWindow creation to [Bridge.OnSurfaceCreated].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSurfaceCreated
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSurfaceCreated(rawEnv, rawCls uintptr, handle, windowPtr int64, width, height int32, density float32) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnSurfaceCreated(windowPtr, width, height, density)
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSurfaceChanged forwards surface resize updates to [Bridge.OnSurfaceChanged].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSurfaceChanged
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSurfaceChanged(rawEnv, rawCls uintptr, handle int64, width, height int32, density float32) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnSurfaceChanged(width, height, density)
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSurfaceDestroyed forwards surface teardown to [Bridge.OnSurfaceDestroyed].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSurfaceDestroyed
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSurfaceDestroyed(rawEnv, rawCls uintptr, handle int64) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnSurfaceDestroyed()
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnConfigurationChanged forwards dark mode and font scale updates to [Bridge.OnConfigurationChanged].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnConfigurationChanged
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnConfigurationChanged(rawEnv, rawCls uintptr, handle int64, darkMode uint8, fontScale float32) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnConfigurationChanged(darkMode != 0, fontScale)
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnFrame steps one vsync frame via [Bridge.OnFrame].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnFrame
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnFrame(rawEnv, rawCls uintptr, handle, nowNanos int64) uint8 {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil && b.OnFrame(nowNanos) {
		return 1
	}
	return 0
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnTouch forwards touch pointer events to [Bridge.OnTouch].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnTouch
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnTouch(rawEnv, rawCls uintptr, handle int64, action, pointerID int32, x, y float32) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnTouch(action, pointerID, x, y)
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnInsetsChanged forwards system and IME insets to [Bridge.OnInsetsChanged].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnInsetsChanged
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnInsetsChanged(rawEnv, rawCls uintptr, handle int64, top, right, bottom, left, imeBottom float32) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnInsetsChanged(top, right, bottom, left, imeBottom)
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnBackPressed forwards Android back navigation to [Bridge.OnBackPressed].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnBackPressed
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnBackPressed(rawEnv, rawCls uintptr, handle int64) uint8 {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil && b.OnBackPressed() {
		return 1
	}
	return 0
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnKeyEvent forwards hardware key events to [Bridge.OnKeyEvent].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnKeyEvent
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnKeyEvent(rawEnv, rawCls uintptr, handle int64, action, keyCode, metaState, unicodeChar int32, repeat uint8) uint8 {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil && b.OnKeyEvent(action, keyCode, metaState, unicodeChar, repeat != 0) {
		return 1
	}
	return 0
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnCommitText forwards committed IME text to [Bridge.OnCommitText].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnCommitText
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnCommitText(rawEnv, rawCls uintptr, handle int64, textObj uintptr) {
	_ = rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnCommitText(androidjni.Env(rawEnv).ToGoString(androidjni.Object(textObj)))
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSetComposing forwards IME composing text to [Bridge.OnSetComposing].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSetComposing
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSetComposing(rawEnv, rawCls uintptr, handle int64, textObj uintptr, cursorPos int32) {
	_ = rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnSetComposing(androidjni.Env(rawEnv).ToGoString(androidjni.Object(textObj)), cursorPos)
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnFinishComposing finalizes IME composition via [Bridge.OnFinishComposing].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnFinishComposing
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnFinishComposing(rawEnv, rawCls uintptr, handle int64) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnFinishComposing()
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnDeleteSurrounding deletes text around the caret via [Bridge.OnDeleteSurrounding].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnDeleteSurrounding
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnDeleteSurrounding(rawEnv, rawCls uintptr, handle int64, beforeLen, afterLen int32) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnDeleteSurrounding(beforeLen, afterLen)
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSetSelection updates text selection via [Bridge.OnSetSelection].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSetSelection
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnSetSelection(rawEnv, rawCls uintptr, handle int64, start, end int32) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnSetSelection(start, end)
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnFileDialogResult completes a SAF dialog request via [Bridge.OnFileDialogResult].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnFileDialogResult
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnFileDialogResult(rawEnv, rawCls uintptr, handle int64, requestID int32, pathObj, errObj uintptr) {
	_ = rawCls
	if b := lookupBridge(handle); b != nil {
		env := androidjni.Env(rawEnv)
		b.OnFileDialogResult(requestID, env.ToGoString(androidjni.Object(pathObj)), env.ToGoString(androidjni.Object(errObj)))
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnDeepLink forwards incoming deep links to [Bridge.OnDeepLink].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnDeepLink
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnDeepLink(rawEnv, rawCls uintptr, handle int64, uriObj uintptr) {
	_ = rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnDeepLink(androidjni.Env(rawEnv).ToGoString(androidjni.Object(uriObj)))
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnLifecycle forwards Activity lifecycle events to [Bridge.OnLifecycle].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnLifecycle
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeOnLifecycle(rawEnv, rawCls uintptr, handle int64, state int32) {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		b.OnLifecycle(state)
	}
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetTextBeforeCursor returns text before the cursor via [Bridge.GetTextBeforeCursor].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetTextBeforeCursor
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetTextBeforeCursor(rawEnv, rawCls uintptr, handle int64, maxLen int32) uintptr {
	_ = rawCls
	env := androidjni.Env(rawEnv)
	var s string
	if b := lookupBridge(handle); b != nil {
		s = b.GetTextBeforeCursor(maxLen)
	}
	return uintptr(env.NewJString(s))
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetTextAfterCursor returns text after the cursor via [Bridge.GetTextAfterCursor].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetTextAfterCursor
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetTextAfterCursor(rawEnv, rawCls uintptr, handle int64, maxLen int32) uintptr {
	_ = rawCls
	env := androidjni.Env(rawEnv)
	var s string
	if b := lookupBridge(handle); b != nil {
		s = b.GetTextAfterCursor(maxLen)
	}
	return uintptr(env.NewJString(s))
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetSelectedText returns selected text via [Bridge.GetSelectedText].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetSelectedText
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetSelectedText(rawEnv, rawCls uintptr, handle int64) uintptr {
	_ = rawCls
	env := androidjni.Env(rawEnv)
	var s string
	if b := lookupBridge(handle); b != nil {
		s = b.GetSelectedText()
	}
	return uintptr(env.NewJString(s))
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetSelectionStart returns the selection start offset via [Bridge.GetSelectionStart].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetSelectionStart
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetSelectionStart(rawEnv, rawCls uintptr, handle int64) int32 {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		return b.GetSelectionStart()
	}
	return -1
}

// Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetSelectionEnd returns the selection end offset via [Bridge.GetSelectionEnd].
//
//export Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetSelectionEnd
func Java_dev_nativeforms_androidkit_JniNativeFormsBridge_nativeGetSelectionEnd(rawEnv, rawCls uintptr, handle int64) int32 {
	_, _ = rawEnv, rawCls
	if b := lookupBridge(handle); b != nil {
		return b.GetSelectionEnd()
	}
	return -1
}
