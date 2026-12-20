package android

// Touch action codes matching Android MotionEvent.ACTION_* constants.
const (
	ActionDown   int32 = 0
	ActionUp     int32 = 1
	ActionMove   int32 = 2
	ActionCancel int32 = 3
)

// Soft keyboard input type hints passed to [HostCallbacks.SetKeyboardVisible].
const (
	InputTypeText      int32 = 0
	InputTypePassword  int32 = 1
	InputTypeMultiline int32 = 2
)

// Haptic feedback kinds passed to [HostCallbacks.Haptic].
const (
	HapticLight     int32 = 0
	HapticMedium    int32 = 1
	HapticSelection int32 = 2
)

// File dialog modes passed to [HostCallbacks.OpenFileDialog].
const (
	FileDialogOpenFile   int32 = 0
	FileDialogOpenFolder int32 = 1
	FileDialogSaveFile   int32 = 2
)

// LifecycleState represents an Android Activity or system lifecycle event
// delivered via [Bridge.OnLifecycle].
type LifecycleState int32

const (
	// LifecycleResumed corresponds to Activity.onResume.
	LifecycleResumed LifecycleState = 0
	// LifecyclePaused corresponds to Activity.onPause.
	LifecyclePaused LifecycleState = 1
	// LifecycleTimeZoneChanged corresponds to Intent.ACTION_TIMEZONE_CHANGED.
	LifecycleTimeZoneChanged LifecycleState = 2
)

// HostCallbacks defines the Go -> Kotlin callback contract.
//
// All parameter and return types are restricted to gomobile-bindable
// primitives (bool, int32, float32, string, []byte, error) so a thin mobile
// package can expose the same interface directly to Kotlin/Java.
type HostCallbacks interface {
	// RequestFrame asks the Android host to schedule the next Choreographer vsync callback.
	RequestFrame()
	// SetKeyboardVisible shows or hides the soft keyboard using an InputType* hint.
	SetKeyboardVisible(visible bool, inputType int32)
	// UpdateCursorRect reports the focused text caret rectangle in physical surface pixels.
	UpdateCursorRect(x, y, w, h float32)
	// ClipboardRead returns the current UTF-8 plain-text contents of the Android clipboard.
	ClipboardRead() string
	// ClipboardWrite copies text to the Android clipboard.
	ClipboardWrite(text string)
	// Haptic triggers tactile feedback matching one of the Haptic* constants.
	Haptic(kind int32)
	// OpenFileDialog launches a Storage Access Framework picker for mode (FileDialog*)
	// and delivers the result asynchronously via [Bridge.OnFileDialogResult].
	OpenFileDialog(requestID int32, mode int32, defaultName string)
	// OpenExternal opens a local file path or URI in an external Android app
	// via Intent.ACTION_VIEW (using FileProvider for local paths).
	OpenExternal(uriOrPath, mimeType string) error
	// ShapeText shapes and rasterizes a single line of text via Android's
	// StaticLayout + Bitmap, returning an NFST-encoded binary payload or nil
	// to fall back to the pure-Go font rasterizer.
	ShapeText(text string, size, scale float32) []byte
}

// Insets stores system bar, display cutout, and IME insets in logical dp.
type Insets struct {
	Top       float32 // Top safe area (status bar / display cutout).
	Right     float32 // Right safe area (landscape cutout / navigation bar).
	Bottom    float32 // Bottom safe area (gesture/navigation bar).
	Left      float32 // Left safe area (landscape cutout / navigation bar).
	IMEBottom float32 // Soft keyboard bottom occlusion height.
}
