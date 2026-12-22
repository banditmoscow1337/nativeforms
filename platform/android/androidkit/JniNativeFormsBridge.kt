package dev.nativeforms.androidkit

import java.util.concurrent.atomic.AtomicLong

/**
 * Direct JNI implementation of [NativeFormsBridge] backed by a Go
 * `-buildmode=c-shared` library (no gomobile / gobind runtime required).
 *
 * Simple apps construct `JniNativeFormsBridge(host, libraryName)` directly.
 * Apps that manage their own Go session handle (for example with additional
 * domain JNI methods) can wrap a registered UI bridge handle via [fromHandle]
 * and delegate `NativeFormsBridge by uiBridge`.
 */
class JniNativeFormsBridge private constructor(
    initialHandle: Long,
    private val ownsSession: Boolean,
) : NativeFormsBridge, AutoCloseable {

    private val handle = AtomicLong(initialHandle)

    constructor(
        host: NativeFormsHost,
        libraryName: String = DEFAULT_LIBRARY_NAME,
    ) : this(createSession(host, libraryName), ownsSession = true)

    private fun currentHandle(): Long = handle.get()

    override fun onSurfaceCreated(windowPtr: Long, width: Int, height: Int, density: Float) {
        val h = currentHandle()
        if (h != 0L) nativeOnSurfaceCreated(h, windowPtr, width, height, density)
    }

    override fun onSurfaceChanged(width: Int, height: Int, density: Float) {
        val h = currentHandle()
        if (h != 0L) nativeOnSurfaceChanged(h, width, height, density)
    }

    override fun onSurfaceDestroyed() {
        val h = currentHandle()
        if (h != 0L) nativeOnSurfaceDestroyed(h)
    }

    override fun onConfigurationChanged(darkMode: Boolean, fontScale: Float) {
        val h = currentHandle()
        if (h != 0L) nativeOnConfigurationChanged(h, darkMode, fontScale)
    }

    override fun onFrame(nowNanos: Long): Boolean {
        val h = currentHandle()
        return h != 0L && nativeOnFrame(h, nowNanos)
    }

    override fun onTouch(action: Int, pointerId: Int, x: Float, y: Float) {
        val h = currentHandle()
        if (h != 0L) nativeOnTouch(h, action, pointerId, x, y)
    }

    override fun onInsetsChanged(top: Float, right: Float, bottom: Float, left: Float, imeBottom: Float) {
        val h = currentHandle()
        if (h != 0L) nativeOnInsetsChanged(h, top, right, bottom, left, imeBottom)
    }

    override fun onBackPressed(): Boolean {
        val h = currentHandle()
        return h != 0L && nativeOnBackPressed(h)
    }

    override fun onKeyEvent(
        action: Int,
        keyCode: Int,
        metaState: Int,
        unicodeChar: Int,
        repeat: Boolean
    ): Boolean {
        val h = currentHandle()
        return h != 0L && nativeOnKeyEvent(h, action, keyCode, metaState, unicodeChar, repeat)
    }

    override fun onCommitText(text: String) {
        val h = currentHandle()
        if (h != 0L) nativeOnCommitText(h, text)
    }

    override fun onSetComposing(text: String, cursorPos: Int) {
        val h = currentHandle()
        if (h != 0L) nativeOnSetComposing(h, text, cursorPos)
    }

    override fun onFinishComposing() {
        val h = currentHandle()
        if (h != 0L) nativeOnFinishComposing(h)
    }

    override fun onDeleteSurrounding(beforeLength: Int, afterLength: Int) {
        val h = currentHandle()
        if (h != 0L) nativeOnDeleteSurrounding(h, beforeLength, afterLength)
    }

    override fun onSetSelection(start: Int, end: Int) {
        val h = currentHandle()
        if (h != 0L) nativeOnSetSelection(h, start, end)
    }

    override fun onFileDialogResult(requestId: Int, path: String, errMsg: String) {
        val h = currentHandle()
        if (h != 0L) nativeOnFileDialogResult(h, requestId, path, errMsg)
    }

    override fun onDeepLink(uri: String) {
        val h = currentHandle()
        if (h != 0L) nativeOnDeepLink(h, uri)
    }

    override fun onLifecycle(state: Int) {
        val h = currentHandle()
        if (h != 0L) nativeOnLifecycle(h, state)
    }

    override fun getTextBeforeCursor(maxLen: Int): String {
        val h = currentHandle()
        return if (h != 0L) nativeGetTextBeforeCursor(h, maxLen) else ""
    }

    override fun getTextAfterCursor(maxLen: Int): String {
        val h = currentHandle()
        return if (h != 0L) nativeGetTextAfterCursor(h, maxLen) else ""
    }

    override fun getSelectedText(): String {
        val h = currentHandle()
        return if (h != 0L) nativeGetSelectedText(h) else ""
    }

    override fun getSelectionStart(): Int {
        val h = currentHandle()
        return if (h != 0L) nativeGetSelectionStart(h) else -1
    }

    override fun getSelectionEnd(): Int {
        val h = currentHandle()
        return if (h != 0L) nativeGetSelectionEnd(h) else -1
    }

    override fun close() {
        val h = handle.getAndSet(0L)
        if (h != 0L && ownsSession) {
            nativeCloseSession(h)
        }
    }

    companion object {
        const val DEFAULT_LIBRARY_NAME = "nativeforms_demo"

        private val loadedLibs = HashSet<String>()

        @Synchronized
        fun ensureLoaded(libraryName: String) {
            if (loadedLibs.add(libraryName)) {
                System.loadLibrary(libraryName)
            }
        }

        private fun createSession(host: NativeFormsHost, libraryName: String): Long {
            ensureLoaded(libraryName)
            val created = nativeNewSession(host)
            check(created != 0L) { "nativeNewSession failed to initialize Go session" }
            return created
        }

        /**
         * Wraps an existing UI bridge handle registered in Go via
         * `platform/android/jni.RegisterBridge`. Closing the returned wrapper
         * detaches the handle locally without closing the parent Go session
         * unless [ownsSession] is set to true.
         */
        fun fromHandle(
            handle: Long,
            libraryName: String = DEFAULT_LIBRARY_NAME,
            ownsSession: Boolean = false,
        ): JniNativeFormsBridge {
            ensureLoaded(libraryName)
            check(handle != 0L) { "invalid nativeForms bridge handle (0)" }
            return JniNativeFormsBridge(handle, ownsSession)
        }

        @JvmStatic
        private external fun nativeNewSession(host: NativeFormsHost): Long

        @JvmStatic
        private external fun nativeCloseSession(handle: Long)

        @JvmStatic
        private external fun nativeOnSurfaceCreated(
            handle: Long,
            windowPtr: Long,
            width: Int,
            height: Int,
            density: Float
        )

        @JvmStatic
        private external fun nativeOnSurfaceChanged(
            handle: Long,
            width: Int,
            height: Int,
            density: Float
        )

        @JvmStatic
        private external fun nativeOnSurfaceDestroyed(handle: Long)

        @JvmStatic
        private external fun nativeOnConfigurationChanged(
            handle: Long,
            darkMode: Boolean,
            fontScale: Float
        )

        @JvmStatic
        private external fun nativeOnFrame(handle: Long, nowNanos: Long): Boolean

        @JvmStatic
        private external fun nativeOnTouch(
            handle: Long,
            action: Int,
            pointerId: Int,
            x: Float,
            y: Float
        )

        @JvmStatic
        private external fun nativeOnInsetsChanged(
            handle: Long,
            top: Float,
            right: Float,
            bottom: Float,
            left: Float,
            imeBottom: Float
        )

        @JvmStatic
        private external fun nativeOnBackPressed(handle: Long): Boolean

        @JvmStatic
        private external fun nativeOnKeyEvent(
            handle: Long,
            action: Int,
            keyCode: Int,
            metaState: Int,
            unicodeChar: Int,
            repeat: Boolean
        ): Boolean

        @JvmStatic
        private external fun nativeOnCommitText(handle: Long, text: String)

        @JvmStatic
        private external fun nativeOnSetComposing(handle: Long, text: String, cursorPos: Int)

        @JvmStatic
        private external fun nativeOnFinishComposing(handle: Long)

        @JvmStatic
        private external fun nativeOnDeleteSurrounding(
            handle: Long,
            beforeLength: Int,
            afterLength: Int
        )

        @JvmStatic
        private external fun nativeOnSetSelection(handle: Long, start: Int, end: Int)

        @JvmStatic
        private external fun nativeOnFileDialogResult(
            handle: Long,
            requestId: Int,
            path: String,
            errMsg: String
        )

        @JvmStatic
        private external fun nativeOnDeepLink(handle: Long, uri: String)

        @JvmStatic
        private external fun nativeOnLifecycle(handle: Long, state: Int)

        @JvmStatic
        private external fun nativeGetTextBeforeCursor(handle: Long, maxLen: Int): String

        @JvmStatic
        private external fun nativeGetTextAfterCursor(handle: Long, maxLen: Int): String

        @JvmStatic
        private external fun nativeGetSelectedText(handle: Long): String

        @JvmStatic
        private external fun nativeGetSelectionStart(handle: Long): Int

        @JvmStatic
        private external fun nativeGetSelectionEnd(handle: Long): Int
    }
}
