// Package android implements the Android platform backend for nativeForms.
//
// It pairs a flat Go-to-Kotlin bridge compatible with gomobile bind
// ([Bridge] and [HostCallbacks]) and companion Kotlin host helpers under
// platform/android/androidkit with purego calls into libandroid.so
// (ANativeWindow, AFontMatcher), libvulkan.so, and libEGL.so/libGLESv3.so,
// plus a minimal CGo JNI helper (surface_android.c) to obtain an ANativeWindow
// pointer from android.view.Surface.
//
// Rendering automatically selects Vulkan first, falls back to OpenGL ES 3.0,
// and fails over to the CPU software renderer presented via ANativeWindow_lock
// and ANativeWindow_unlockAndPost. GPU backend selection can be overridden with
// NATIVEFORMS_ANDROID_GPU=vulkan|gles, and Vulkan validation layers can be
// enabled with NATIVEFORMS_VK_VALIDATION=1.
//
// The backend integrates Choreographer vsync, touch input, safe-area and IME
// insets, universal Back navigation, Android InputConnection IME composition
// and UTF-16 selection sync, native text shaping via StaticLayout ([NewTextShaper]),
// system font discovery ([LoadSystemFonts]), Storage Access Framework (SAF)
// file dialogs, clipboard, and haptics.
package android
