package dev.nativeforms.androidkit

import android.annotation.SuppressLint
import android.content.Context
import android.content.res.Configuration
import android.graphics.Matrix
import android.text.InputType
import android.util.AttributeSet
import android.view.Choreographer
import android.view.HapticFeedbackConstants
import android.view.KeyEvent
import android.view.MotionEvent
import android.view.SurfaceHolder
import android.view.SurfaceView
import android.view.inputmethod.BaseInputConnection
import android.view.inputmethod.CursorAnchorInfo
import android.view.inputmethod.EditorInfo
import android.view.inputmethod.InputConnection
import android.view.inputmethod.InputMethodManager
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Thin SurfaceView host for nativeForms.
 *
 * Responsibilities:
 * - Surface lifecycle -> ANativeWindow pointer -> Go Bridge
 * - On-demand Choreographer.FrameCallback vsync loop
 * - Touch event forwarding
 * - WindowInsets (status bar, cutout, nav bar, IME) forwarding
 * - System theme (uiMode) and fontScale forwarding
 * - Soft keyboard & InputConnection bridge
 */
class NativeFormsView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0
) : SurfaceView(context, attrs, defStyleAttr),
    SurfaceHolder.Callback,
    Choreographer.FrameCallback {

    private var bridge: NativeFormsBridge? = null
    private val frameScheduled = AtomicBoolean(false)
    private var surfaceActive = false
    private var currentInputType = NativeFormsBridge.INPUT_TYPE_TEXT
    private val locationOnScreen = IntArray(2)

    init {
        isFocusable = true
        isFocusableInTouchMode = true
        holder.addCallback(this)

        ViewCompat.setOnApplyWindowInsetsListener(this) { _, insets ->
            val sys = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout()
            )
            val ime = insets.getInsets(WindowInsetsCompat.Type.ime())
            bridge?.onInsetsChanged(
                sys.top.toFloat(),
                sys.right.toFloat(),
                sys.bottom.toFloat(),
                sys.left.toFloat(),
                ime.bottom.toFloat()
            )
            insets
        }
    }

    fun attachBridge(bridge: NativeFormsBridge) {
        this.bridge = bridge
        dispatchConfiguration(resources.configuration)
        requestApplyInsets()
        if (surfaceActive) {
            scheduleFrame()
        }
    }

    override fun onConfigurationChanged(newConfig: Configuration?) {
        super.onConfigurationChanged(newConfig)
        if (newConfig != null) {
            dispatchConfiguration(newConfig)
        }
    }

    private fun dispatchConfiguration(config: Configuration) {
        val darkMode = (config.uiMode and Configuration.UI_MODE_NIGHT_MASK) ==
            Configuration.UI_MODE_NIGHT_YES
        bridge?.onConfigurationChanged(darkMode, config.fontScale)
    }

    fun scheduleFrame() {
        if (!surfaceActive) return
        if (frameScheduled.compareAndSet(false, true)) {
            post {
                if (surfaceActive) {
                    Choreographer.getInstance().postFrameCallback(this)
                } else {
                    frameScheduled.set(false)
                }
            }
        }
    }

    fun setKeyboardVisible(visible: Boolean, inputType: Int) {
        post {
            val imm = context.getSystemService(Context.INPUT_METHOD_SERVICE) as? InputMethodManager
                ?: return@post
            val typeChanged = currentInputType != inputType
            currentInputType = inputType
            if (visible) {
                if (!hasFocus()) {
                    requestFocus()
                }
                if (typeChanged) {
                    imm.restartInput(this)
                }
                imm.showSoftInput(this, InputMethodManager.SHOW_IMPLICIT)
            } else {
                imm.hideSoftInputFromWindow(windowToken, 0)
            }
        }
    }

    fun updateCursorRect(x: Float, y: Float, w: Float, h: Float) {
        post {
            val imm = context.getSystemService(Context.INPUT_METHOD_SERVICE) as? InputMethodManager
                ?: return@post
            getLocationOnScreen(locationOnScreen)
            val matrix = Matrix()
            matrix.setTranslate(locationOnScreen[0].toFloat(), locationOnScreen[1].toFloat())
            val builder = CursorAnchorInfo.Builder()
                .setMatrix(matrix)
                .setInsertionMarkerLocation(
                    x,
                    y,
                    y + h,
                    y + h,
                    CursorAnchorInfo.FLAG_HAS_VISIBLE_REGION
                )
            val b = bridge
            if (b != null) {
                val selStart = b.getSelectionStart()
                val selEnd = b.getSelectionEnd()
                if (selStart >= 0 && selEnd >= 0) {
                    builder.setSelectionRange(selStart, selEnd)
                }
            }
            imm.updateCursorAnchorInfo(this, builder.build())
        }
    }

    fun performHaptic(kind: Int) {
        post {
            val flag = when (kind) {
                NativeFormsBridge.HAPTIC_MEDIUM -> HapticFeedbackConstants.LONG_PRESS
                NativeFormsBridge.HAPTIC_SELECTION -> HapticFeedbackConstants.CLOCK_TICK
                else -> HapticFeedbackConstants.KEYBOARD_TAP
            }
            performHapticFeedback(flag)
        }
    }

    // --- SurfaceHolder.Callback ---

    override fun surfaceCreated(holder: SurfaceHolder) {
        surfaceActive = true
        val windowPtr = NativeSurface.nativeWindowFromSurface(holder.surface)
        val rect = holder.surfaceFrame
        val density = resources.displayMetrics.density
        bridge?.onSurfaceCreated(windowPtr, rect.width(), rect.height(), density)
        scheduleFrame()
    }

    override fun surfaceChanged(holder: SurfaceHolder, format: Int, width: Int, height: Int) {
        val density = resources.displayMetrics.density
        bridge?.onSurfaceChanged(width, height, density)
        scheduleFrame()
    }

    override fun surfaceDestroyed(holder: SurfaceHolder) {
        surfaceActive = false
        frameScheduled.set(false)
        Choreographer.getInstance().removeFrameCallback(this)
        bridge?.onSurfaceDestroyed()
    }

    // --- Choreographer.FrameCallback ---

    override fun doFrame(frameTimeNanos: Long) {
        frameScheduled.set(false)
        if (!surfaceActive) return
        val needsMore = bridge?.onFrame(frameTimeNanos) ?: false
        if (needsMore) {
            scheduleFrame()
        }
    }

    // --- Touch input ---

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        val b = bridge ?: return false
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN, MotionEvent.ACTION_POINTER_DOWN -> {
                val idx = event.actionIndex
                b.onTouch(
                    NativeFormsBridge.ACTION_DOWN,
                    event.getPointerId(idx),
                    event.getX(idx),
                    event.getY(idx)
                )
            }
            MotionEvent.ACTION_MOVE -> {
                for (i in 0 until event.pointerCount) {
                    b.onTouch(
                        NativeFormsBridge.ACTION_MOVE,
                        event.getPointerId(i),
                        event.getX(i),
                        event.getY(i)
                    )
                }
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_POINTER_UP -> {
                val idx = event.actionIndex
                b.onTouch(
                    NativeFormsBridge.ACTION_UP,
                    event.getPointerId(idx),
                    event.getX(idx),
                    event.getY(idx)
                )
            }
            MotionEvent.ACTION_CANCEL -> {
                for (i in 0 until event.pointerCount) {
                    b.onTouch(
                        NativeFormsBridge.ACTION_CANCEL,
                        event.getPointerId(i),
                        event.getX(i),
                        event.getY(i)
                    )
                }
            }
            else -> return super.onTouchEvent(event)
        }
        return true
    }

    // --- Hardware keyboard input ---

    override fun onKeyDown(keyCode: Int, event: KeyEvent?): Boolean {
        if (event == null || isSystemKey(keyCode)) {
            return super.onKeyDown(keyCode, event)
        }
        val b = bridge ?: return super.onKeyDown(keyCode, event)
        val handled = b.onKeyEvent(
            NativeFormsBridge.KEY_ACTION_DOWN,
            keyCode,
            event.metaState,
            event.unicodeChar,
            event.repeatCount > 0
        )
        return handled || super.onKeyDown(keyCode, event)
    }

    override fun onKeyUp(keyCode: Int, event: KeyEvent?): Boolean {
        if (event == null || isSystemKey(keyCode)) {
            return super.onKeyUp(keyCode, event)
        }
        val b = bridge ?: return super.onKeyUp(keyCode, event)
        val handled = b.onKeyEvent(
            NativeFormsBridge.KEY_ACTION_UP,
            keyCode,
            event.metaState,
            event.unicodeChar,
            false
        )
        return handled || super.onKeyUp(keyCode, event)
    }

    private fun isSystemKey(keyCode: Int): Boolean = when (keyCode) {
        KeyEvent.KEYCODE_BACK,
        KeyEvent.KEYCODE_HOME,
        KeyEvent.KEYCODE_POWER,
        KeyEvent.KEYCODE_VOLUME_UP,
        KeyEvent.KEYCODE_VOLUME_DOWN,
        KeyEvent.KEYCODE_VOLUME_MUTE,
        KeyEvent.KEYCODE_CAMERA,
        KeyEvent.KEYCODE_APP_SWITCH -> true
        else -> false
    }

    // --- IME / InputConnection ---

    override fun onCheckIsTextEditor(): Boolean = true

    override fun onCreateInputConnection(outAttrs: EditorInfo): InputConnection {
        outAttrs.inputType = when (currentInputType) {
            NativeFormsBridge.INPUT_TYPE_PASSWORD ->
                InputType.TYPE_CLASS_TEXT or
                    InputType.TYPE_TEXT_VARIATION_PASSWORD or
                    InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS
            NativeFormsBridge.INPUT_TYPE_MULTILINE ->
                InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE
            else -> InputType.TYPE_CLASS_TEXT
        }
        outAttrs.imeOptions = EditorInfo.IME_FLAG_NO_EXTRACT_UI
        val b = bridge
        if (b != null) {
            val selStart = b.getSelectionStart()
            val selEnd = b.getSelectionEnd()
            if (selStart >= 0 && selEnd >= 0) {
                outAttrs.initialSelStart = selStart
                outAttrs.initialSelEnd = selEnd
            }
        }
        return NativeFormsInputConnection(this)
    }

    private inner class NativeFormsInputConnection(targetView: NativeFormsView) :
        BaseInputConnection(targetView, false) {

        override fun commitText(text: CharSequence?, newCursorPosition: Int): Boolean {
            bridge?.onCommitText(text?.toString() ?: "")
            return true
        }

        override fun setComposingText(text: CharSequence?, newCursorPosition: Int): Boolean {
            bridge?.onSetComposing(text?.toString() ?: "", newCursorPosition)
            return true
        }

        override fun finishComposingText(): Boolean {
            bridge?.onFinishComposing()
            return true
        }

        override fun deleteSurroundingText(beforeLength: Int, afterLength: Int): Boolean {
            bridge?.onDeleteSurrounding(beforeLength, afterLength)
            return true
        }

        override fun deleteSurroundingTextInCodePoints(beforeLength: Int, afterLength: Int): Boolean {
            // Convert code point counts to UTF-16 code unit counts using surrounding text.
            val b = bridge ?: return false
            val beforeText = if (beforeLength > 0) b.getTextBeforeCursor(beforeLength * 2) else ""
            val afterText = if (afterLength > 0) b.getTextAfterCursor(afterLength * 2) else ""
            val beforeUtf16 = trailingCodePointsToUtf16(beforeText, beforeLength)
            val afterUtf16 = leadingCodePointsToUtf16(afterText, afterLength)
            b.onDeleteSurrounding(beforeUtf16, afterUtf16)
            return true
        }

        override fun setSelection(start: Int, end: Int): Boolean {
            bridge?.onSetSelection(start, end)
            return true
        }

        override fun getTextBeforeCursor(n: Int, flags: Int): CharSequence {
            return bridge?.getTextBeforeCursor(n) ?: ""
        }

        override fun getTextAfterCursor(n: Int, flags: Int): CharSequence {
            return bridge?.getTextAfterCursor(n) ?: ""
        }

        override fun getSelectedText(flags: Int): CharSequence? {
            val sel = bridge?.getSelectedText() ?: ""
            return sel.ifEmpty { null }
        }

        override fun sendKeyEvent(event: KeyEvent?): Boolean {
            if (event != null && event.action == KeyEvent.ACTION_DOWN) {
                when (event.keyCode) {
                    KeyEvent.KEYCODE_DEL -> {
                        bridge?.onDeleteSurrounding(1, 0)
                        return true
                    }
                    KeyEvent.KEYCODE_FORWARD_DEL -> {
                        bridge?.onDeleteSurrounding(0, 1)
                        return true
                    }
                    KeyEvent.KEYCODE_ENTER -> {
                        bridge?.onCommitText("\n")
                        return true
                    }
                }
            }
            return super.sendKeyEvent(event)
        }
    }

    companion object {
        private fun trailingCodePointsToUtf16(s: String, count: Int): Int {
            if (count <= 0 || s.isEmpty()) return 0
            var idx = s.length
            var remaining = count
            while (idx > 0 && remaining > 0) {
                idx = s.offsetByCodePoints(idx, -1)
                remaining--
            }
            return s.length - idx
        }

        private fun leadingCodePointsToUtf16(s: String, count: Int): Int {
            if (count <= 0 || s.isEmpty()) return 0
            var idx = 0
            var remaining = count
            while (idx < s.length && remaining > 0) {
                idx = s.offsetByCodePoints(idx, 1)
                remaining--
            }
            return idx
        }
    }
}
