// Package font provides pure-Go TrueType parsing, text shaping, grapheme
// segmentation, line wrapping, glyph rasterization, and font atlas management.
//
// Call [SetData] and [SetFallbackData] before [Atlas] initializes the shared
// bitmap atlas. For per-window or multi-scale text layout, create a [Context]
// and attach it to a [github.com/banditmoscow1337/nativeforms/core.Manager].
package font
