// Package platform defines shared platform capabilities, lifecycle policies,
// DPI scaling helpers, clipboard and file-dialog interfaces, and the
// thread-safe [AppQueue] used by desktop and mobile platform adapters.
//
// Applications that target Windows, macOS, and Linux with one codebase should
// typically import [github.com/banditmoscow1337/nativeforms/platform/desktop]
// rather than OS-specific subpackages directly. Android applications import
// [github.com/banditmoscow1337/nativeforms/platform/android] and expose a flat
// gomobile-bindable session to Kotlin.
package platform
