// Package core provides the UI scene graph, event routing, layout primitives,
// theming, localization, and software/GPU draw command recording for nativeForms.
//
// A [Manager] owns the component tree, focus, popups, shortcuts, and frame
// lifecycle for a single window. All component and [Manager] mutations must run
// on the window's UI goroutine; background goroutines may schedule UI work via
// [Manager.Post]. Recorded frames ([Frame]) are consumed by rendering backends
// such as package software, package vulkan, or native Metal renderers via
// [github.com/banditmoscow1337/nativeforms/render.DisplayList].
package core
