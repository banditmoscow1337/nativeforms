// Package demokit provides the shared demo widget suites, data models,
// localization tables, procedural assets, and telemetry helpers used by both
// the desktop (cmd/demo) and Android (cmd/android-demo/mobile) showcase apps.
//
// Each platform shell injects its runtime dependencies and callbacks through
// [Host] and shares theme, locale, scale, and navigation coordination via
// [ShellState]. Feature tabs are organized into independent suite files while
// leaving top-level layout (desktop split panes vs. mobile scrollable panels)
// to the host shell:
//
//   - [ControlsSuite] (controls_suite.go, controls_basic.go, controls_forms.go,
//     controls_media.go, controls_extras.go): interactive controls, forms,
//     color pickers, media, typography, swipe gestures, and creative widgets.
//   - [EditorSuite] (editor_suite.go): code editor and text editing showcase.
//   - [VirtualSuite] (virtual_suite.go, models.go): virtualized list, table,
//     tree, and stack views with sample data models and an output log panel.
//   - [PopupsSuite] (popups_suite.go): dialogs, popups, menus, notifications,
//     and drag-and-drop demos.
//
// Supporting files provide EN/RU translations (i18n.go), procedural icons and
// banners (resources.go), custom showcase widgets (widgets.go), and frame
// statistics / throttled text formatting (stats.go).
package demokit
