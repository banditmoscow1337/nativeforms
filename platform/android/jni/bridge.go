package jni

import "github.com/banditmoscow1337/nativeforms/platform/android"

// Bridge is the Kotlin -> Go contract exposed by JniNativeFormsBridge.
// Both [*android.Bridge] and custom application sessions wrapping it satisfy Bridge.
type Bridge interface {
	OnSurfaceCreated(windowPtr int64, width, height int32, density float32)
	OnSurfaceChanged(width, height int32, density float32)
	OnSurfaceDestroyed()
	OnConfigurationChanged(darkMode bool, fontScale float32)
	OnFrame(nowNanos int64) bool
	OnTouch(action, pointerID int32, x, y float32)
	OnInsetsChanged(top, right, bottom, left, imeBottom float32)
	OnBackPressed() bool
	OnKeyEvent(action, keyCode, metaState, unicodeChar int32, repeat bool) bool
	OnCommitText(text string)
	OnSetComposing(text string, cursorPos int32)
	OnFinishComposing()
	OnDeleteSurrounding(beforeLength, afterLength int32)
	OnSetSelection(start, end int32)
	OnFileDialogResult(requestID int32, path, errMsg string)
	OnDeepLink(uri string)
	OnLifecycle(state int32)
	GetTextBeforeCursor(maxLen int32) string
	GetTextAfterCursor(maxLen int32) string
	GetSelectedText() string
	GetSelectionStart() int32
	GetSelectionEnd() int32
}

// Compile-time check that *android.Bridge satisfies Bridge.
var _ Bridge = (*android.Bridge)(nil)

// Factory creates a new [Bridge] and optional cleanup callback for a
// JniNativeFormsBridge(host) session created from Kotlin.
type Factory func(host android.HostCallbacks) (bridge Bridge, onClose func(), err error)
