// Package core provides the UI scene graph, event routing, layout primitives,
// theming, localization, and software/GPU draw command recording for nativeForms.
//
// A [Manager] owns the component tree, focus, popups (including mobile bottom
// sheets via [Manager.OpenBottomSheet]), shortcuts, safe-area and IME insets,
// touch/long-press gestures, universal Back navigation ([BackHandler]), and
// frame lifecycle for a single window or surface. All component and [Manager]
// mutations must run on the UI goroutine; background goroutines may schedule UI
// work via [Manager.Post].
//
// Recorded frames ([Frame]) are consumed by rendering backends such as package
// software, package vulkan, native macOS Metal, and Android Vulkan/GLES3 via
// [github.com/banditmoscow1337/nativeforms/render.DisplayList].
package core
