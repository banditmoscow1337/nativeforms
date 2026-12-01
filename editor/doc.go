// Package editor implements an indexed piece-tree text buffer ([Document]) with
// transactional edits, undo/redo history, line indexing, and UTF-16 LSP
// position mapping.
//
// [Document] is not safe for concurrent use; background tasks such as language
// server responses should apply edits on the UI goroutine via
// [github.com/banditmoscow1337/nativeforms/core.Manager.Post].
package editor
