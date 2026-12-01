// Package darwin implements the macOS AppKit window, input, IME, clipboard,
// file-dialog, system-tray, CoreText, and Metal rendering adapter for
// nativeForms without CGo.
//
// AppKit requires the UI loop ([App.Run]) to execute on the process's main OS
// thread (via runtime.LockOSThread in init). Background goroutines must
// schedule UI work through [App.Post] or
// [github.com/banditmoscow1337/nativeforms/core.Manager.Post].
package darwin
