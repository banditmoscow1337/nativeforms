package dev.nativeforms.demo

import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.enableEdgeToEdge
import dev.nativeforms.androidkit.JniNativeFormsBridge
import dev.nativeforms.androidkit.NativeFormsHostController
import dev.nativeforms.androidkit.NativeFormsView

class MainActivity : ComponentActivity() {

    private var bridge: JniNativeFormsBridge? = null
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

        val jniBridge = JniNativeFormsBridge(controller)
        bridge = jniBridge

        controller.attachBridge(jniBridge)
        setContentView(view)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        hostController?.onNewIntent(intent)
    }

    override fun onDestroy() {
        bridge?.close()
        bridge = null
        super.onDestroy()
    }
}
