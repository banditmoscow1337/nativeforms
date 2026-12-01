// Package widgets provides standard desktop UI controls, layout containers,
// virtualized lists/tables/trees, a syntax-highlighted [CodeEditor], and an
// interactive [OutputPanel] built on [github.com/banditmoscow1337/nativeforms/core].
//
// All widgets implement [github.com/banditmoscow1337/nativeforms/core.Component]
// and must be created and mutated on the owning window's UI goroutine (or via
// [github.com/banditmoscow1337/nativeforms/core.Manager.Post]).
package widgets
