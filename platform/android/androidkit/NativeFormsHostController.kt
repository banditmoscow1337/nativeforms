package dev.nativeforms.androidkit

import android.content.BroadcastReceiver
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.net.Uri
import android.os.Build
import android.os.Looper
import android.webkit.MimeTypeMap
import androidx.activity.ComponentActivity
import androidx.activity.OnBackPressedCallback
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.FileProvider
import androidx.lifecycle.DefaultLifecycleObserver
import androidx.lifecycle.LifecycleOwner
import java.io.File
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicReference

/**
 * Activity-scoped host controller implementing [NativeFormsHost]:
 * - Wires [OnBackPressedCallback] to [NativeFormsBridge.onBackPressed]
 * - Observes Activity [onResume]/[onPause] and [Intent.ACTION_TIMEZONE_CHANGED]
 *   to forward lifecycle transitions via [NativeFormsBridge.onLifecycle]
 * - Forwards initial and [onNewIntent] deep links via [NativeFormsBridge.onDeepLink]
 * - Bridges [ClipboardManager] for UTF-8 text
 * - Bridges Storage Access Framework (SAF) for open/folder/save dialogs
 * - Bridges [Intent.ACTION_VIEW] and [FileProvider] for [openExternal]
 * - Bridges [AndroidTextShaper] (StaticLayout + Bitmap) for native text shaping
 * - Delegates frame scheduling, keyboard, cursor rect, and haptics to [NativeFormsView]
 */
class NativeFormsHostController(
    private val activity: ComponentActivity,
    private val view: NativeFormsView,
    private val fileProviderAuthority: String = "${activity.packageName}.fileprovider"
) : NativeFormsHost {

    private var bridge: NativeFormsBridge? = null
    private var pendingDialogRequestId: Int = 0
    private var pendingDeepLink: String? = null
    private var timeZoneReceiverRegistered: Boolean = false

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

    private val timeZoneReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context?, intent: Intent?) {
            if (intent?.action == Intent.ACTION_TIMEZONE_CHANGED) {
                bridge?.onLifecycle(NativeFormsBridge.LIFECYCLE_TIMEZONE_CHANGED)
            }
        }
    }

    private val lifecycleObserver = object : DefaultLifecycleObserver {
        override fun onResume(owner: LifecycleOwner) {
            bridge?.onLifecycle(NativeFormsBridge.LIFECYCLE_RESUMED)
        }

        override fun onPause(owner: LifecycleOwner) {
            bridge?.onLifecycle(NativeFormsBridge.LIFECYCLE_PAUSED)
        }

        override fun onDestroy(owner: LifecycleOwner) {
            unregisterTimeZoneReceiver()
        }
    }

    init {
        activity.onBackPressedDispatcher.addCallback(activity, backCallback)
        activity.lifecycle.addObserver(lifecycleObserver)
        registerTimeZoneReceiver()
        pendingDeepLink = activity.intent?.dataString
    }

    fun attachBridge(bridge: NativeFormsBridge) {
        this.bridge = bridge
        view.attachBridge(bridge)
        val uri = pendingDeepLink
        if (!uri.isNullOrEmpty()) {
            pendingDeepLink = null
            bridge.onDeepLink(uri)
        }
    }

    /**
     * Forwards an [Intent] delivered to [ComponentActivity.onNewIntent] into
     * [NativeFormsBridge.onDeepLink] when the intent carries a data URI.
     */
    fun onNewIntent(intent: Intent?) {
        val uri = intent?.dataString ?: return
        if (uri.isEmpty()) return
        val activeBridge = bridge
        if (activeBridge != null) {
            activeBridge.onDeepLink(uri)
        } else {
            pendingDeepLink = uri
        }
    }

    private fun registerTimeZoneReceiver() {
        if (timeZoneReceiverRegistered) return
        val filter = IntentFilter(Intent.ACTION_TIMEZONE_CHANGED)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            activity.registerReceiver(timeZoneReceiver, filter, Context.RECEIVER_NOT_EXPORTED)
        } else {
            @Suppress("UnspecifiedRegisterReceiverFlag")
            activity.registerReceiver(timeZoneReceiver, filter)
        }
        timeZoneReceiverRegistered = true
    }

    private fun unregisterTimeZoneReceiver() {
        if (!timeZoneReceiverRegistered) return
        try {
            activity.unregisterReceiver(timeZoneReceiver)
        } catch (_: IllegalArgumentException) {
            // Already unregistered by the system.
        }
        timeZoneReceiverRegistered = false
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

    @Throws(Exception::class)
    override fun openExternal(uriOrPath: String, mimeType: String) {
        val target = uriOrPath.trim()
        if (target.isEmpty()) {
            throw IllegalArgumentException("empty path or URI")
        }
        val parsed = Uri.parse(target)
        val scheme = parsed.scheme
        val intent = if (!scheme.isNullOrEmpty() && scheme.length >= 2 && scheme != "file") {
            Intent(Intent.ACTION_VIEW).apply {
                if (mimeType.isNotBlank()) {
                    setDataAndType(parsed, mimeType)
                } else {
                    data = parsed
                }
                if (scheme == "content") {
                    addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                }
            }
        } else {
            val filePath = if (scheme == "file") parsed.path.orEmpty() else target
            val file = File(filePath)
            val contentUri = FileProvider.getUriForFile(activity, fileProviderAuthority, file)
            val resolvedMime = mimeType.ifBlank {
                val ext = file.extension.lowercase()
                if (ext.isNotEmpty()) {
                    MimeTypeMap.getSingleton().getMimeTypeFromExtension(ext) ?: "*/*"
                } else {
                    "*/*"
                }
            }
            Intent(Intent.ACTION_VIEW).apply {
                setDataAndType(contentUri, resolvedMime)
                addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            }
        }
        if (Looper.myLooper() == Looper.getMainLooper()) {
            activity.startActivity(intent)
            return
        }
        val errorRef = AtomicReference<Throwable?>(null)
        val latch = CountDownLatch(1)
        activity.runOnUiThread {
            try {
                activity.startActivity(intent)
            } catch (t: Throwable) {
                errorRef.set(t)
            } finally {
                latch.countDown()
            }
        }
        latch.await(2, TimeUnit.SECONDS)
        errorRef.get()?.let { throw (it as? Exception ?: RuntimeException(it)) }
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
