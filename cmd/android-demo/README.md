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
- `gomobile` & `gobind` (`make -C cmd/android-demo setup-gomobile`)
- Gradle 8.x (or Android Studio)

## Build & Install

Using the `Makefile`:

```bash
# Build debug AAR + APK (pass ANDROID_TARGETS=android/arm64 for faster local builds)
make -C cmd/android-demo debug ANDROID_TARGETS=android/arm64

# Install and launch on a connected device/emulator
make -C cmd/android-demo run ANDROID_TARGETS=android/arm64

# Run Go unit & race tests for the mobile demo package
make -C cmd/android-demo test
```

Or using `build.sh`:

```bash
./cmd/android-demo/build.sh
adb install -r cmd/android-demo/android/app/build/outputs/apk/debug/app-debug.apk
```

## Runtime Environment Overrides

- `NATIVEFORMS_ANDROID_GPU=vulkan|gles` — force Vulkan or OpenGL ES 3.0 instead of the default Vulkan → GLES3 → software selection chain.
- `NATIVEFORMS_VK_VALIDATION=1` — enable Vulkan validation layers when available on the device.

## Structure

- `mobile/` — `gomobile bind`-compatible Go package exposing `Session` and `HostCallbacks` using only primitive types.
- `android/` — Gradle Kotlin DSL project referencing `platform/android/androidkit` and the generated `nativeforms-demo.aar`.
