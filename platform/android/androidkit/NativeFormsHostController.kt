package dev.nativeforms.androidkit

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.net.Uri
import android.os.Looper
import androidx.activity.ComponentActivity
import androidx.activity.OnBackPressedCallback
import androidx.activity.result.contract.ActivityResultContracts
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicReference

/**
 * Activity-scoped host controller implementing [NativeFormsHost]:
 * - Wires [OnBackPressedCallback] to [NativeFormsBridge.onBackPressed]
 * - Bridges [ClipboardManager] for UTF-8 text
 * - Bridges Storage Access Framework (SAF) for open/folder/save dialogs
 * - Bridges [AndroidTextShaper] (StaticLayout + Bitmap) for native text shaping
 * - Delegates frame scheduling, keyboard, cursor rect, and haptics to [NativeFormsView]
 */
class NativeFormsHostController(
    private val activity: ComponentActivity,
    private val view: NativeFormsView
) : NativeFormsHost {

    private var bridge: NativeFormsBridge? = null
    private var pendingDialogRequestId: Int = 0

    private val openFileLauncher = activity.registerForActivityResult(
        ActivityResultContracts.OpenDocument()
    ) { uri: Uri? -> completeDialog(uri) }

    private val openFolderLauncher = activity.registerForActivityResult(
        ActivityResultContracts.OpenDocumentTree()
    ) { uri: Uri? -> completeDialog(uri) }

    private val createFileLauncher = activity.registerForActivityResult(
        ActivityResultContracts.CreateDocument("*/*")
    ) { uri: Uri? -> completeDialog(uri) }

    private val backCallback = object : OnBackPressedCallback(true) {
        override fun handleOnBackPressed() {
            val handled = bridge?.onBackPressed() ?: false
            if (!handled) {
                isEnabled = false
                activity.onBackPressedDispatcher.onBackPressed()
                isEnabled = true
            }
        }
    }

    init {
        activity.onBackPressedDispatcher.addCallback(activity, backCallback)
    }

    fun attachBridge(bridge: NativeFormsBridge) {
        this.bridge = bridge
        view.attachBridge(bridge)
    }

    // --- NativeFormsHost ---

    override fun requestFrame() {
        view.scheduleFrame()
    }

    override fun setKeyboardVisible(visible: Boolean, inputType: Int) {
        view.setKeyboardVisible(visible, inputType)
    }

    override fun updateCursorRect(x: Float, y: Float, w: Float, h: Float) {
        view.updateCursorRect(x, y, w, h)
    }

    override fun clipboardRead(): String {
        if (Looper.myLooper() == Looper.getMainLooper()) {
            return readClipboardOnMainThread()
        }
        val result = AtomicReference("")
        val latch = CountDownLatch(1)
        activity.runOnUiThread {
            try {
                result.set(readClipboardOnMainThread())
            } finally {
                latch.countDown()
            }
        }
        latch.await(1, TimeUnit.SECONDS)
        return result.get()
    }

    private fun readClipboardOnMainThread(): String {
        val cm = activity.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager
            ?: return ""
        val clip = cm.primaryClip ?: return ""
        if (clip.itemCount == 0) return ""
        return clip.getItemAt(0).coerceToText(activity)?.toString() ?: ""
    }

    override fun clipboardWrite(text: String) {
        activity.runOnUiThread {
            val cm = activity.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager
                ?: return@runOnUiThread
            cm.setPrimaryClip(ClipData.newPlainText("nativeForms", text))
        }
    }

    override fun haptic(kind: Int) {
        view.performHaptic(kind)
    }

    override fun openFileDialog(requestId: Int, mode: Int, defaultName: String) {
        activity.runOnUiThread {
            pendingDialogRequestId = requestId
            when (mode) {
                NativeFormsBridge.FILE_DIALOG_OPEN_FILE -> openFileLauncher.launch(arrayOf("*/*"))
                NativeFormsBridge.FILE_DIALOG_OPEN_FOLDER -> openFolderLauncher.launch(null)
                NativeFormsBridge.FILE_DIALOG_SAVE_FILE ->
                    createFileLauncher.launch(defaultName.ifEmpty { "untitled" })
                else -> completeDialog(null, "unsupported file dialog mode: $mode")
            }
        }
    }

    override fun shapeText(text: String, size: Float, scale: Float): ByteArray? {
        return AndroidTextShaper.shape(text, size, scale)
    }

    private fun completeDialog(uri: Uri?, error: String = "") {
        val reqId = pendingDialogRequestId
        pendingDialogRequestId = 0
        if (reqId == 0) return
        val path = uri?.toString() ?: ""
        val errMsg = if (path.isEmpty() && error.isEmpty()) "cancelled" else error
        bridge?.onFileDialogResult(reqId, path, errMsg)
    }
}
