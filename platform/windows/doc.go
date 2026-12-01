// Package windows implements the Win32 window, input, IME, clipboard,
// file-dialog, drag-and-drop, and system-tray adapter for nativeForms in pure
// Go without CGo.
//
// [App.Run] pumps the Win32 message queue on a single locked UI thread.
// Background goroutines must dispatch UI updates via [App.Post] or
// [github.com/banditmoscow1337/nativeforms/core.Manager.Post].
package windows
