//go:build android && cgo

package android

/*
#cgo LDFLAGS: -landroid
#include <jni.h>
#include <stdint.h>

int64_t nativeforms_window_from_surface(JNIEnv* env, jobject surface);
*/
import "C"
