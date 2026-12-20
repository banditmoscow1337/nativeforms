package dev.nativeforms.demo

import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.enableEdgeToEdge
import dev.nativeforms.androidkit.NativeFormsBridge
import dev.nativeforms.androidkit.NativeFormsHost
import dev.nativeforms.androidkit.NativeFormsHostController
import dev.nativeforms.androidkit.NativeFormsView
import mobile.HostCallbacks
import mobile.Mobile
import mobile.Session

class MainActivity : ComponentActivity() {

    private var session: Session? = null
    private var hostController: NativeFormsHostController? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            window.attributes.layoutInDisplayCutoutMode =
                WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_ALWAYS
        } else if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            window.attributes.layoutInDisplayCutoutMode =
                WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
        }

        val view = NativeFormsView(this)
        val controller = NativeFormsHostController(this, view)
        hostController = controller

        val goSession = Mobile.newSession(HostAdapter(controller))
        session = goSession

        controller.attachBridge(SessionAdapter(goSession))
        setContentView(view)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        hostController?.onNewIntent(intent)
    }

    override fun onDestroy() {
        session?.close()
        session = null
        super.onDestroy()
    }

    private class HostAdapter(private val host: NativeFormsHost) : HostCallbacks {
        override fun requestFrame() = host.requestFrame()
        override fun setKeyboardVisible(visible: Boolean, inputType: Int) =
            host.setKeyboardVisible(visible, inputType)
        override fun updateCursorRect(x: Float, y: Float, w: Float, h: Float) =
            host.updateCursorRect(x, y, w, h)
        override fun clipboardRead(): String = host.clipboardRead()
        override fun clipboardWrite(text: String) = host.clipboardWrite(text)
        override fun haptic(kind: Int) = host.haptic(kind)
        override fun openFileDialog(requestId: Int, mode: Int, defaultName: String) =
            host.openFileDialog(requestId, mode, defaultName)
        override fun openExternal(uriOrPath: String, mimeType: String) =
            host.openExternal(uriOrPath, mimeType)
        override fun shapeText(text: String, size: Float, scale: Float): ByteArray? =
            host.shapeText(text, size, scale)
    }

    private class SessionAdapter(private val session: Session) : NativeFormsBridge {
        override fun onSurfaceCreated(windowPtr: Long, width: Int, height: Int, density: Float) =
            session.onSurfaceCreated(windowPtr, width, height, density)
        override fun onSurfaceChanged(width: Int, height: Int, density: Float) =
            session.onSurfaceChanged(width, height, density)
        override fun onSurfaceDestroyed() = session.onSurfaceDestroyed()
        override fun onConfigurationChanged(darkMode: Boolean, fontScale: Float) =
            session.onConfigurationChanged(darkMode, fontScale)
        override fun onFrame(nowNanos: Long): Boolean = session.onFrame(nowNanos)
        override fun onTouch(action: Int, pointerId: Int, x: Float, y: Float) =
            session.onTouch(action, pointerId, x, y)
        override fun onInsetsChanged(
            top: Float, right: Float, bottom: Float, left: Float, imeBottom: Float
        ) = session.onInsetsChanged(top, right, bottom, left, imeBottom)
        override fun onBackPressed(): Boolean = session.onBackPressed()
        override fun onCommitText(text: String) = session.onCommitText(text)
        override fun onSetComposing(text: String, cursorPos: Int) =
            session.onSetComposing(text, cursorPos)
        override fun onFinishComposing() = session.onFinishComposing()
        override fun onDeleteSurrounding(beforeLength: Int, afterLength: Int) =
            session.onDeleteSurrounding(beforeLength, afterLength)
        override fun onSetSelection(start: Int, end: Int) = session.onSetSelection(start, end)
        override fun onFileDialogResult(requestId: Int, path: String, errMsg: String) =
            session.onFileDialogResult(requestId, path, errMsg)
        override fun onDeepLink(uri: String) = session.onDeepLink(uri)
        override fun onLifecycle(state: Int) = session.onLifecycle(state)
        override fun getTextBeforeCursor(maxLen: Int): String = session.getTextBeforeCursor(maxLen)
        override fun getTextAfterCursor(maxLen: Int): String = session.getTextAfterCursor(maxLen)
        override fun getSelectedText(): String = session.getSelectedText()
        override fun getSelectionStart(): Int = session.getSelectionStart()
        override fun getSelectionEnd(): Int = session.getSelectionEnd()
    }
}
