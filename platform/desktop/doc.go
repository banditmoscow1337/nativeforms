// Package desktop selects the native window adapter for the current OS.
// Applications can keep one main package for Windows, macOS and Linux.
//
// On macOS, importing this package calls runtime.LockOSThread in init so the
// main goroutine remains pinned to the startup OS thread required by AppKit.
// Background goroutines must schedule UI mutations via [App.Post] or
// [github.com/banditmoscow1337/nativeforms/core.Manager.Post].
package desktop
