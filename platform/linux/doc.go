// Package linux implements native X11 and Wayland windowing, input, IBus/IME,
// clipboard, drag-and-drop, and portal/file-dialog adapters for nativeForms in
// pure Go without CGo.
//
// [App.Run] multiplexes all registered [X11Window] and [WaylandWindow]
// instances on a single locked UI thread. Background goroutines must schedule
// UI mutations via [App.Post] or
// [github.com/banditmoscow1337/nativeforms/core.Manager.Post].
package linux
