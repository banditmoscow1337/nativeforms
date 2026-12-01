// Package software provides a pure-Go CPU rasterizer ([Renderer]) for
// [github.com/banditmoscow1337/nativeforms/core.Frame] draw lists.
//
// It serves both as the zero-dependency fallback backend for desktop windows
// and as a headless renderer for tests and off-screen image generation. Call
// [Open] to integrate with [github.com/banditmoscow1337/nativeforms/render.Factory].
package software
