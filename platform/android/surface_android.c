//go:build android && cgo

#include <android/native_window.h>
#include <android/native_window_jni.h>
#include <jni.h>
#include <stdint.h>

int64_t nativeforms_window_from_surface(JNIEnv* env, jobject surface) {
    if (env == NULL || surface == NULL) {
        return 0;
    }
    ANativeWindow* win = ANativeWindow_fromSurface(env, surface);
    return (int64_t)(uintptr_t)win;
}

JNIEXPORT jlong JNICALL
Java_dev_nativeforms_androidkit_NativeSurface_nativeWindowFromSurface(
    JNIEnv* env, jclass clazz, jobject surface) {
    (void)clazz;
    return (jlong)nativeforms_window_from_surface(env, surface);
}
