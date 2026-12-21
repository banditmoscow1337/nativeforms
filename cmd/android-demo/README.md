# nativeForms Android Demo

Full-featured Android showcase application for **nativeForms**, matching the desktop `cmd/demo` suite across five bottom-anchored tabs plus a slide-over navigation drawer:

1. **Controls** — buttons, badges, toggles, checkboxes, radio groups, combo boxes, sliders, spin boxes, color pickers, text inputs with touch selection handles, accordion, hyperlink, dynamic grid, images, and creative widgets (`InteractiveCanvas`, `SwatchGrid`, `LayerList`, `FrameStrip`).
2. **Editor** — syntax-highlighted `CodeEditor` paired with an interactive `OutputPanel` in a `SplitPane`.
3. **Virtual** — `VirtualList`, `VirtualTable`, `VirtualTree`, and `VirtualStack` with touch fling scrolling.
4. **Nav & Platform** — `NavStack`, `Drawer`, bottom sheets, modal/unfocused popups, universal `BackHandler` playground, Android SAF file dialogs, clipboard, haptics, insets, and accessibility inspection.
5. **Profiler** — live `FrameObserver` metrics, allocation tracking, stress toggle, and built-in self-tests.

Includes runtime EN/RU localization and Mobile Dark / Mobile Light themes (synced with Android system UI mode).

## Prerequisites

- Go matching root `go.mod`
- Android SDK (API 24–35) and Android NDK (`ANDROID_HOME` and `ANDROID_NDK_HOME` set)
- Gradle 8.x (or Android Studio)

No `gomobile` or `gobind` installation is required: the Go demo is compiled directly into `libnativeforms_demo.so` via `go build -buildmode=c-shared` using the Android NDK `clang` toolchain.

## Build & Install

Using the `Makefile`:

```bash
# Build debug .so + APK (pass ANDROID_ABIS=arm64-v8a for faster local builds)
make -C cmd/android-demo debug ANDROID_ABIS=arm64-v8a

# Install and launch on a connected device/emulator
make -C cmd/android-demo run ANDROID_ABIS=arm64-v8a

# Run Go unit & race tests for the Android bridge and mobile demo package
make -C cmd/android-demo test
```

Or using `build.sh`:

```bash
./cmd/android-demo/build.sh ANDROID_ABIS=arm64-v8a
adb install -r cmd/android-demo/android/app/build/outputs/apk/debug/app-debug.apk
```

## Runtime Environment Overrides

- `NATIVEFORMS_ANDROID_GPU=vulkan|gles` — force Vulkan or OpenGL ES 3.0 instead of the default Vulkan → GLES3 → software selection chain.
- `NATIVEFORMS_VK_VALIDATION=1` — enable Vulkan validation layers when available on the device.

## Structure

- `mobile/` — testable Go library package implementing `Session` and `HostCallbacks`.
- `cshared/` — `package main` `-buildmode=c-shared` entry point and thin manual JNI bridge (`jni_bridge.c`) compiled directly into `libnativeforms_demo.so`.
- `android/` — Gradle Kotlin DSL project referencing `platform/android/androidkit` (including `JniNativeFormsBridge.kt`) and the generated `app/src/main/jniLibs/<abi>/libnativeforms_demo.so`.
