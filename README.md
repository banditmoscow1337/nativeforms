# nativeForms

[![Go Reference](https://pkg.go.dev/badge/github.com/banditmoscow1337/nativeforms.svg)](https://pkg.go.dev/github.com/banditmoscow1337/nativeforms)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**nativeForms** is a cross-platform desktop and Android GUI framework written in Go. On desktop it is **100% pure-Go with zero CGo** (Win32 on Windows, AppKit/Metal/CoreText via `purego` on macOS, and X11/Wayland/D-Bus wire protocols on Linux). On Android it pairs a flat `gomobile bind` bridge and Kotlin `androidkit` host with `purego` Vulkan / OpenGL ES 3.0 / `ANativeWindow` rendering. It ships with a complete widget toolkit, mobile navigation and touch gestures, virtualized views, a piece-tree code editor, pure-Go TrueType shaping/rasterization, and software/GPU rendering backends.

## Highlights

- **Zero CGo on Desktop**: Builds cleanly with `CGO_ENABLED=0` across Windows, macOS, and Linux (including cross-compilation).
- **Native Android Support**: `platform/android` + `androidkit` provide Vulkan → OpenGL ES 3.0 → CPU software failover, `Choreographer` vsync, `InputConnection` IME & UTF-16 selection sync, `StaticLayout` text shaping, `AFontMatcher` system fonts, Storage Access Framework (SAF) file dialogs, safe-area/IME insets, haptics, and universal `BackHandler` navigation.
- **Rich Desktop & Mobile Widget Set**: Panels, flex/grid/split-pane layouts, buttons, toggles, checkboxes, radio groups, combo boxes, sliders, spin boxes, tabs (top or bottom-anchored), menu bars, toolbars, accordions, color pickers, dialogs, bottom sheets, `Drawer`, `NavStack`, interactive canvases, and an interactive `OutputPanel` — with unified touch scrolling, fling inertia, and touch selection handles.
- **Virtualized Views & Code Editor**: `VirtualList`, `VirtualTable`, `VirtualTree`, `VirtualStack`, and a syntax-highlighted `CodeEditor` backed by an indexed piece-tree (`editor.Document`) with undo/redo and LSP UTF-16 position mapping.
- **Built-in i18n, Theming & Accessibility**: Dynamic `LanguageManager` with locale-aware layout sizing policies, desktop and mobile themes (`DefaultTheme`, `LightTheme`, `MobileTheme`, `MobileLightTheme`), DPI scaling, and an accessibility tree snapshot API.
- **Pluggable Rendering**: Zero-dependency CPU `software` renderer everywhere, native Metal on macOS, native Vulkan/GLES3 on Android, and an optional desktop `vulkan` submodule (`vulkan/go.mod`) for integrating UI into Vulkan engines.

## Platform Support Matrix

| Feature | Windows (`amd64`/`arm64`) | macOS (`amd64`/`arm64`) | Linux X11 | Linux Wayland | Android (`arm64`/`arm`/`amd64`/`386`) |
| :--- | :---: | :---: | :---: | :---: | :---: |
| Native Windowing | Win32 | AppKit | X11 wire | Wayland wire | `ANativeWindow` + `androidkit` |
| Rendering Backends | Software, Vulkan* | Metal, Software | Software, Vulkan* | Software, Vulkan* | Vulkan, GLES3, Software |
| Multi-Window (`App`) | Yes | Yes | Yes | Yes | No (`ErrUnsupported`) |
| HiDPI / Scaling | Yes | Yes | Yes | Yes | Yes (density + `fontScale`) |
| Touch / Gestures | Pointer | Pointer | Pointer | Pointer | Full Touch, Fling, Long-Press, Back |
| Clipboard (UTF-8) | Yes | Yes | Yes | Yes | Yes |
| Drag & Drop (Files) | Yes | Yes | Yes | Yes | No (`ErrUnsupported`) |
| Native File Dialogs | Yes | Yes | Portal / CLI | Portal / CLI | Yes (SAF) |
| IME / Text Input | Yes | Yes | IBus / Compose | text-input / IBus | Yes (`InputConnection`) |
| Frameless Windows | Yes | Yes | Yes | Yes | Edge-to-edge Insets |
| System Tray (`SetTray`) | Yes | Yes (Menu Bar) | Planned (`ErrUnsupported`) | Planned (`ErrUnsupported`) | No (`ErrUnsupported`) |

\* The desktop Vulkan backend lives in the separate submodule `github.com/banditmoscow1337/nativeforms/vulkan` so applications using `software` or Metal do not pull in `miniVK`.

## Requirements & Installation

Requires **Go 1.26** or newer (matching `go.mod`).

```bash
go get github.com/banditmoscow1337/nativeforms@latest
```

To use the optional desktop Vulkan backend in a Vulkan host engine:

```bash
go get github.com/banditmoscow1337/nativeforms/vulkan@latest
```

## Quickstart

```go
package main

import (
	"fmt"
	"log"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform/desktop"
	"github.com/banditmoscow1337/nativeforms/widgets"
)

func main() {
	mgr := core.New()
	defer mgr.Close()

	clicks := 0
	status := widgets.NewLabel("Clicks: 0")
	btn := widgets.NewButton("Increment", func() {
		clicks++
		status.SetText(fmt.Sprintf("Clicks: %d", clicks))
	})

	root := widgets.NewStack(core.Vertical, 12)
	root.Padding = core.Insets{Top: 20, Right: 20, Bottom: 20, Left: 20}
	root.Add(status, btn)
	mgr.SetRoot(root)

	app := desktop.NewApp()
	if _, err := app.NewWindow(mgr, desktop.Options{
		Title:  "nativeForms Quickstart",
		Width:  480,
		Height: 240,
	}); err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

### Threading Model

All widget, `core.Manager`, and `editor.Document` mutations must run on the UI goroutine. Background goroutines should schedule UI updates via `mgr.Post(fn)` or `app.Post(fn)`.

On macOS, importing `platform/desktop` calls `runtime.LockOSThread()` in `init()` so `main` stays pinned to the startup OS thread required by AppKit.

## Demo Applications

### Desktop Demo

Run the full interactive desktop showcase (controls, code editor, virtualized views, platform features, and live profiler):

```bash
go run ./cmd/demo
```

Useful flags:

```bash
# Force software rendering or select a Linux backend explicitly
go run ./cmd/demo -graphics=software
go run ./cmd/demo -backend=wayland

# Run offscreen in headless mode and save a rendered PNG screenshot
go run ./cmd/demo -headless -duration=2s -screenshot=demo.png
```

### Android Demo

Build and run the 5-tab Android showcase (`cmd/android-demo`, see [cmd/android-demo/README.md](cmd/android-demo/README.md) for prerequisites):

```bash
make -C cmd/android-demo debug ANDROID_TARGETS=android/arm64
make -C cmd/android-demo run ANDROID_TARGETS=android/arm64
```

## Package Architecture

| Package | Description |
| :--- | :--- |
| `core` | Scene graph (`Manager`, `Component`, `State`), event routing, touch/Back handling, layout primitives, desktop/mobile theming, `LanguageManager`, popups/bottom sheets, shortcuts, accessibility, and draw command recording (`Frame`). |
| `widgets` | Desktop and mobile widgets, flex/grid/split-pane containers, `Drawer` and `NavStack`, touch scroll/fling, virtualized list/table/tree/stack views, syntax-highlighted `CodeEditor`, and `OutputPanel`. |
| `editor` | Indexed piece-tree text buffer (`Document`) with transactional edits, undo/redo history, line indexing, and UTF-16 LSP position conversion. |
| `font` | Pure-Go TrueType parser, text shaping, grapheme segmentation, line wrapping, glyph rasterization, and font atlas management. |
| `render` | Shared `DisplayList`, glyph atlas, texture cache, batching, and renderer `Factory` contracts. |
| `software` | Pure-Go CPU rasterizer implementing `render.Backend` for desktop/Android fallback and headless rendering. |
| `platform` | Shared `Capabilities`, `TrayOptions`, DPI scaling, clipboard/dialog interfaces, and thread-safe `AppQueue`. |
| `platform/desktop` | Cross-platform `App` and `Window` facade selecting Windows, macOS, or Linux automatically. |
| `platform/{windows,darwin,linux}` | OS-specific zero-CGo native desktop windowing, input, IME, clipboard, dialog, and rendering adapters. |
| `platform/android` | Android `App`/`Bridge`/`HostCallbacks`, Vulkan & GLES3 `purego` backends, `StaticLayout` shaper, `AFontMatcher` fonts, and companion Kotlin `androidkit`. |
| `vulkan` *(submodule)* | Optional desktop Vulkan `Backend` rendering `core.Frame` / `render.DisplayList` into a host Vulkan render pass via `miniVK`. |

## License

`nativeForms` is licensed under the [MIT License](LICENSE).

Linux X11 keysym tables in `platform/linux/keysym_data_linux.go` include third-party X11 keysym definitions distributed under The Open Group license; see [platform/linux/keysym-LICENSE.txt](platform/linux/keysym-LICENSE.txt).
