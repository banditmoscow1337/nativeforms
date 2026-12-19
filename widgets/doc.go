// Package widgets provides cross-platform UI controls, layout containers,
// virtualized lists/tables/trees, a syntax-highlighted [CodeEditor], an
// interactive [OutputPanel], and mobile navigation containers ([Drawer],
// [NavStack]) built on [github.com/banditmoscow1337/nativeforms/core].
//
// Scrollable containers support both desktop mouse/wheel interaction and mobile
// touch scrolling with touch-slop gesture interception, fling inertia, and
// auto-hiding overlay scrollbars. Text inputs and [CodeEditor] adapt to touch
// with draggable selection handles and floating selection toolbars.
//
// All widgets implement [github.com/banditmoscow1337/nativeforms/core.Component]
// and must be created and mutated on the owning window's UI goroutine (or via
// [github.com/banditmoscow1337/nativeforms/core.Manager.Post]).
package widgets
