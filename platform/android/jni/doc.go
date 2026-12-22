// Package jni implements the direct Android NDK c-shared JNI bridge for
// nativeForms on top of androidjni (without gomobile).
//
// Importing this package registers the NativeFormsHost JNI method lookups via
// jni.OnLoad and exports all Java_dev_nativeforms_androidkit_JniNativeFormsBridge_*
// entry points directly from Go.
//
// Simple applications register a [Factory] with [RegisterFactory] so Kotlin's
// JniNativeFormsBridge(host) constructs sessions automatically. Custom
// applications that create their own session handle (such as apps with
// additional domain JNI methods) call [WrapHost] and [RegisterBridge] and pass
// the resulting handle to JniNativeFormsBridge.fromHandle(handle).
package jni
