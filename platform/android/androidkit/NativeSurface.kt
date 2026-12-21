package dev.nativeforms.androidkit

import android.view.Surface

/**
 * Minimal JNI bridge calling ANativeWindow_fromSurface in
 * platform/android/surface_android.c (compiled into the app's c-shared .so).
 */
internal object NativeSurface {
    @JvmStatic
    external fun nativeWindowFromSurface(surface: Surface): Long
}
