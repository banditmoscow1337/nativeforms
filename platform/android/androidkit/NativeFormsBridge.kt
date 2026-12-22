package dev.nativeforms.androidkit

/**
 * Kotlin -> Go contract matching platform/android.Bridge.
 *
 * Applications using gomobile bind wrap the generated Go Session/Bridge in a
 * trivial adapter implementing this interface.
 */
interface NativeFormsBridge {
    fun onSurfaceCreated(windowPtr: Long, width: Int, height: Int, density: Float)
    fun onSurfaceChanged(width: Int, height: Int, density: Float)
    fun onSurfaceDestroyed()
    fun onConfigurationChanged(darkMode: Boolean, fontScale: Float)
    fun onFrame(nowNanos: Long): Boolean
    fun onTouch(action: Int, pointerId: Int, x: Float, y: Float)
    fun onInsetsChanged(top: Float, right: Float, bottom: Float, left: Float, imeBottom: Float)
    fun onBackPressed(): Boolean
    fun onKeyEvent(action: Int, keyCode: Int, metaState: Int, unicodeChar: Int, repeat: Boolean): Boolean
    fun onCommitText(text: String)
    fun onSetComposing(text: String, cursorPos: Int)
    fun onFinishComposing()
    fun onDeleteSurrounding(beforeLength: Int, afterLength: Int)
    fun onSetSelection(start: Int, end: Int)
    fun onFileDialogResult(requestId: Int, path: String, errMsg: String)
    fun onDeepLink(uri: String)
    fun onLifecycle(state: Int)
    fun getTextBeforeCursor(maxLen: Int): String
    fun getTextAfterCursor(maxLen: Int): String
    fun getSelectedText(): String
    fun getSelectionStart(): Int
    fun getSelectionEnd(): Int

    companion object {
        const val ACTION_DOWN = 0
        const val ACTION_UP = 1
        const val ACTION_MOVE = 2
        const val ACTION_CANCEL = 3

        const val KEY_ACTION_DOWN = 0
        const val KEY_ACTION_UP = 1

        const val INPUT_TYPE_TEXT = 0
        const val INPUT_TYPE_PASSWORD = 1
        const val INPUT_TYPE_MULTILINE = 2

        const val HAPTIC_LIGHT = 0
        const val HAPTIC_MEDIUM = 1
        const val HAPTIC_SELECTION = 2

        const val FILE_DIALOG_OPEN_FILE = 0
        const val FILE_DIALOG_OPEN_FOLDER = 1
        const val FILE_DIALOG_SAVE_FILE = 2

        const val LIFECYCLE_RESUMED = 0
        const val LIFECYCLE_PAUSED = 1
        const val LIFECYCLE_TIMEZONE_CHANGED = 2
    }
}

/**
 * Go -> Kotlin host callbacks matching platform/android.HostCallbacks.
 */
interface NativeFormsHost {
    fun requestFrame()
    fun setKeyboardVisible(visible: Boolean, inputType: Int)
    fun updateCursorRect(x: Float, y: Float, w: Float, h: Float)
    fun clipboardRead(): String
    fun clipboardWrite(text: String)
    fun haptic(kind: Int)
    fun openFileDialog(requestId: Int, mode: Int, defaultName: String)
    @Throws(Exception::class)
    fun openExternal(uriOrPath: String, mimeType: String)
    fun shapeText(text: String, size: Float, scale: Float): ByteArray?
}
