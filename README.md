# nativeForms

[![Go Reference](https://pkg.go.dev/badge/github.com/banditmoscow1337/nativeforms.svg)](https://pkg.go.dev/github.com/banditmoscow1337/nativeforms)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**nativeForms** is a pure-Go, zero-CGo cross-platform desktop GUI framework. It drives native OS windowing APIs directly from Go (Win32 on Windows, AppKit/Metal/CoreText via `purego` on macOS, and X11/Wayland/D-Bus wire protocols on Linux) and ships with a complete widget toolkit, virtualized views, a piece-tree code editor, pure-Go TrueType shaping/rasterization, and software/GPU rendering backends.

## Highlights

- **Zero CGo**: Builds cleanly with `CGO_ENABLED=0` across Windows, macOS, and Linux (including cross-compilation).
- **Rich Widget Set**: Panels, flex/grid/split-pane layouts, buttons, toggles, checkboxes, radio groups, combo boxes, sliders, spin boxes, tabs, menu bars, toolbars, accordions, color pickers, dialogs, interactive canvases, and an interactive `OutputPanel`.
- **Virtualized Views & Code Editor**: `VirtualList`, `VirtualTable`, `VirtualTree`, `VirtualStack`, and a syntax-highlighted `CodeEditor` backed by an indexed piece-tree (`editor.Document`) with undo/redo and LSP UTF-16 position mapping.
- **Built-in i18n, Theming & Accessibility**: Dynamic `LanguageManager` with locale-aware layout sizing policies, customizable themes, DPI scaling, and an accessibility tree snapshot API.
- **Pluggable Rendering**: Zero-dependency CPU `software` renderer everywhere, native Metal on macOS, and an optional `vulkan` submodule (`vulkan/go.mod`) for integrating UI into Vulkan engines.

## Platform Support Matrix

| Feature | Windows (`amd64`/`arm64`) | macOS (`amd64`/`arm64`) | Linux X11 | Linux Wayland |
| :--- | :---: | :---: | :---: | :---: |
| Native Windowing | Win32 | AppKit | X11 wire | Wayland wire |
| Rendering Backends | Software, Vulkan* | Metal, Software | Software, Vulkan* | Software, Vulkan* |
| Multi-Window (`App`) | Yes | Yes | Yes | Yes |
| HiDPI / Scaling | Yes | Yes | Yes | Yes |
| Clipboard (UTF-8) | Yes | Yes | Yes | Yes |
| Drag & Drop (Files) | Yes | Yes | Yes | Yes |
| Native File Dialogs | Yes | Yes | Portal / CLI | Portal / CLI |
| IME / Text Input | Yes | Yes | IBus / Compose | text-input / IBus |
| Frameless Windows | Yes | Yes | Yes | Yes |
| System Tray (`SetTray`) | Yes | Yes (Menu Bar) | Planned (`ErrUnsupported`) | Planned (`ErrUnsupported`) |

\* The Vulkan backend lives in the separate submodule `github.com/banditmoscow1337/nativeforms/vulkan` so applications using `software` or Metal do not pull in `miniVK`.

## Requirements & Installation

Requires **Go 1.24** or newer.

```bash
go get github.com/banditmoscow1337/nativeforms@latest
```

To use the optional Vulkan backend in a Vulkan host engine:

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

## Demo Application

Run the full interactive showcase (controls, code editor, virtualized views, platform features, and live profiler):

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

## Package Architecture

| Package | Description |
| :--- | :--- |
| `core` | Scene graph (`Manager`, `Component`, `State`), event routing, layout primitives, theming, `LanguageManager`, popups, shortcuts, accessibility, and draw command recording (`Frame`). |
| `widgets` | Standard desktop widgets, flex/grid/split-pane containers, virtualized list/table/tree/stack views, syntax-highlighted `CodeEditor`, and `OutputPanel`. |
| `editor` | Indexed piece-tree text buffer (`Document`) with transactional edits, undo/redo history, line indexing, and UTF-16 LSP position conversion. |
| `font` | Pure-Go TrueType parser, text shaping, grapheme segmentation, line wrapping, glyph rasterization, and font atlas management. |
| `render` | Shared `DisplayList`, glyph atlas, texture cache, batching, and renderer `Factory` contracts. |
| `software` | Pure-Go CPU rasterizer implementing `render.Backend` for desktop fallback and headless rendering. |
| `platform` | Shared `Capabilities`, `TrayOptions`, DPI scaling, clipboard/dialog interfaces, and thread-safe `AppQueue`. |
| `platform/desktop` | Cross-platform `App` and `Window` facade selecting Windows, macOS, or Linux automatically. |
| `platform/{windows,darwin,linux}` | OS-specific zero-CGo native windowing, input, IME, clipboard, dialog, and rendering adapters. |
| `vulkan` *(submodule)* | Optional Vulkan `Backend` rendering `core.Frame` / `render.DisplayList` into a host Vulkan render pass via `miniVK`. |

## License

`nativeForms` is licensed under the [MIT License](LICENSE).

Linux X11 keysym tables in `platform/linux/keysym_data_linux.go` include third-party X11 keysym definitions distributed under The Open Group license; see [platform/linux/keysym-LICENSE.txt](platform/linux/keysym-LICENSE.txt).
