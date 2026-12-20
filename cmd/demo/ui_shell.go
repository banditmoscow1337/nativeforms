//go:build !android

package main

import (
	"runtime"

	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/banditmoscow1337/nativeforms/platform"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func newSectionHeaderKey(key string) *ui.Label {
	return demokit.NewSectionHeaderKey(key)
}

func newFlexButtonKey(key string, onClick func()) *ui.Button {
	return demokit.NewFlexButtonKey(key, false, onClick)
}

func (d *demoApp) buildMenuBar() *ui.MenuBar {
	return ui.NewMenuBar(
		ui.MenuBarItem{
			ID:       "file",
			LabelKey: "menu.file",
			Icon:     d.icons[0],
			Items: []core.MenuItem{
				{ID: "new-tab", LabelKey: "menu.file.new_tab", Icon: d.icons[2], Shortcut: "Ctrl+T", Action: d.openDynamicTab},
				{ID: "open-file", LabelKey: "menu.file.open", Icon: d.icons[1], Action: func() {
					if d.window != nil {
						path, err := d.window.OpenFile()
						d.logf("MenuBar OpenFile: path=%q err=%v", path, err)
					} else {
						d.logf("MenuBar OpenFile (headless)")
					}
				}},
				{ID: "save-heap", LabelKey: "menu.file.save_heap", Icon: d.icons[0], Action: func() {
					_ = writeHeapProfile("heap.pprof")
					d.manager.Notify("heap.pprof saved")
				}},
				{Separator: true},
				{ID: "quit", LabelKey: "menu.file.quit", Icon: d.icons[3], Shortcut: "Cmd/Ctrl+Q", Action: func() {
					if d.app != nil {
						d.app.Quit()
					}
				}},
			},
		},
		ui.MenuBarItem{
			ID:       "edit",
			LabelKey: "menu.edit",
			Items: []core.MenuItem{
				{ID: "undo", LabelKey: "menu.edit.undo", Shortcut: "Ctrl+Z", Action: func() {
					d.codeEditor.Handle(core.Event{Type: core.KeyDown, Key: core.KeyZ, Mods: core.ModControl})
					d.updateEditorInfo()
				}},
				{ID: "redo", LabelKey: "menu.edit.redo", Shortcut: "Ctrl+Y", Action: func() {
					d.codeEditor.Handle(core.Event{Type: core.KeyDown, Key: core.KeyY, Mods: core.ModControl})
					d.updateEditorInfo()
				}},
				{Separator: true},
				{ID: "copy", LabelKey: "menu.edit.copy", Shortcut: "Ctrl+C", Action: func() {
					if d.window != nil && d.window.Capabilities().Supports(platform.FeatureClipboard) {
						_ = d.window.SetClipboardText(d.clipField.Text)
						d.manager.Notify("Copied to clipboard")
					}
				}},
			},
		},
		ui.MenuBarItem{
			ID:       "view",
			LabelKey: "menu.view",
			Items: []core.MenuItem{
				{ID: "theme", LabelKey: "menu.view.theme", Icon: d.icons[0], Shortcut: "F2", Action: d.toggleTheme},
				{ID: "lang", LabelKey: "menu.view.lang", Icon: d.icons[2], Shortcut: "F3", Action: d.toggleLanguage},
				{ID: "frameless-controls", LabelKey: "menu.view.frameless", Icon: d.icons[1], Action: func() {
					next := !d.framelessCtrlTgl.Value
					d.framelessCtrlTgl.SetValue(next)
					d.setFramelessControls(next)
				}},
				{ID: "rounded-controls", LabelKey: "menu.view.rounded", Icon: d.icons[2], Action: func() {
					next := float32(10)
					if d.radiusSlider != nil && d.radiusSlider.Value > 0 {
						next = 0
					}
					if d.radiusSlider != nil {
						d.radiusSlider.SetValue(next)
					}
					d.setControlsCornerRadius(next)
				}},
				{ID: "autosize-controls", LabelKey: "menu.view.autosize", Icon: d.icons[3], Action: func() {
					next := !d.autoSizeToggle.Value
					d.autoSizeToggle.SetValue(next)
					d.setControlsAutoSize(next)
				}},
				{Separator: true},
				{ID: "scale-100", LabelKey: "menu.view.scale_100", Action: func() { d.setDisplayScale(1.0) }},
				{ID: "scale-125", LabelKey: "menu.view.scale_125", Action: func() { d.setDisplayScale(1.25) }},
				{ID: "scale-150", LabelKey: "menu.view.scale_150", Action: func() { d.setDisplayScale(1.5) }},
				{ID: "scale-200", LabelKey: "menu.view.scale_200", Action: func() { d.setDisplayScale(2.0) }},
			},
		},
		ui.MenuBarItem{
			ID:       "window",
			LabelKey: "menu.window",
			Items: []core.MenuItem{
				{ID: "win-frameless", LabelKey: "menu.window.frameless", Action: func() {
					next := !d.winFramelessToggle.Value
					d.winFramelessToggle.SetValue(next)
					d.setWindowFrameless(next)
				}},
				{ID: "win-controls", LabelKey: "menu.window.controls", Action: func() {
					next := !d.winControlsToggle.Value
					d.winControlsToggle.SetValue(next)
					d.setWindowControlsVisible(next)
				}},
				{ID: "win-min", LabelKey: "menu.window.minimize", Action: func() {
					if d.window != nil {
						d.window.Minimize()
					}
				}},
				{ID: "win-max", LabelKey: "menu.window.maximize", Action: func() {
					if d.window != nil {
						d.window.Maximize()
					}
				}},
				{Separator: true},
				{ID: "tray-toggle", LabelKey: "menu.window.tray", Icon: d.icons[2], Action: func() {
					d.setTrayEnabled(!d.trayActive)
				}},
				{ID: "second-win", LabelKey: "menu.window.second", Icon: d.icons[1], Action: d.toggleSecondWindow},
			},
		},
		ui.MenuBarItem{
			ID:       "tools",
			LabelKey: "menu.tools",
			Items: []core.MenuItem{
				{ID: "selftest", LabelKey: "menu.tools.selftest", Icon: d.icons[2], Shortcut: "F5", Action: d.runSelfTests},
				{ID: "stress", LabelKey: "menu.tools.stress", Icon: d.icons[3], Shortcut: "F6", Action: func() {
					d.setStressMode(!d.stressRunning.Load())
				}},
				{ID: "gc", LabelKey: "menu.tools.gc", Shortcut: "Ctrl+G", Action: func() {
					runtime.GC()
					d.manager.Notify("runtime.GC() executed")
				}},
			},
		},
	)
}

func (d *demoApp) buildUI() {
	root := ui.NewStack(core.Vertical, 6)
	root.Padding = core.All(8)
	root.Background = d.darkTheme.Panel
	root.UIState().SetAccessibility(core.AccessibilityInfo{
		Role:        core.RoleGroup,
		Name:        "nativeForms Demo & Profiler Root",
		Description: "Root container hosting MenuBar, all widget tabs, and live telemetry",
		Language:    d.manager.Locale(),
	})

	d.menuBar = d.buildMenuBar()
	d.menuBar.UIState().SetFlexShrink(0)
	d.menuBar.UIState().SetMinimumSize(core.Vec2{Y: 34})
	d.menuBar.UIState().SetPreferredSize(core.Vec2{Y: 34})

	header := ui.NewStack(core.Horizontal, 8)
	header.Padding = core.Symmetric(10, 6)
	header.Background = d.darkTheme.Header
	header.Border = d.darkTheme.Border
	header.BorderWidth = 1
	header.CornerRadius = 6
	header.Align = core.AlignCenter
	header.UIState().SetFlexShrink(0)
	header.UIState().SetMinimumSize(core.Vec2{Y: 50})
	header.UIState().SetPreferredSize(core.Vec2{Y: 50})
	d.header = header

	title := ui.NewLabelKey("shell.header_title")
	title.Font = font.Spec{Size: 16, Weight: 700}
	title.Ellipsis = true
	title.UIState().SetFlex(1)

	d.langSelect = ui.NewSegmentedControl([]ui.RadioOption{
		{ID: "en", Label: "EN"},
		{ID: "ru", Label: "RU"},
	}, d.manager.Locale(), func(id string) {
		d.setLanguage(id)
	})
	d.langSelect.SetLocaleSizePolicy(core.LocaleSizeMaxEnvelope)
	d.langSelect.SetTooltipKey("shell.tip_lang")

	btnTheme := ui.NewButtonKey("shell.btn_theme", func() {
		d.toggleTheme()
	})
	btnTheme.SetIcon(d.icons[0])
	btnTheme.SetTooltipKey("shell.tip_theme")

	btnSelfTest := ui.NewButtonKey("shell.btn_selftest", func() {
		d.runSelfTests()
	})
	btnSelfTest.SetIcon(d.icons[2])
	btnSelfTest.SetTooltipKey("shell.tip_selftest")

	btnStress := ui.NewButtonKey("shell.btn_stress", func() {
		next := !d.stressRunning.Load()
		d.setStressMode(next)
	})
	btnStress.SetIcon(d.icons[3])
	btnStress.SetTooltipKey("shell.tip_stress")

	header.Add(title, d.langSelect, btnTheme, btnSelfTest, btnStress)

	d.tabs = ui.NewTabs([]ui.Tab{
		{
			ID:          "controls",
			TitleKey:    "tab.controls",
			Icon:        d.icons[0],
			NonClosable: true,
			Content:     d.buildControlsTab(),
		},
		{
			ID:          "editor",
			TitleKey:    "tab.editor",
			Icon:        d.icons[1],
			NonClosable: true,
			Content:     d.buildEditorTab(),
		},
		{
			ID:          "virtual",
			TitleKey:    "tab.virtual",
			Icon:        d.icons[2],
			NonClosable: true,
			Content:     d.buildVirtualTab(),
		},
		{
			ID:          "popups",
			TitleKey:    "tab.popups",
			Icon:        d.icons[3],
			NonClosable: true,
			Content:     d.buildPopupsAndPlatformTab(),
		},
		{
			ID:          "profiler",
			TitleKey:    "tab.profiler",
			Icon:        d.icons[1],
			NonClosable: true,
			Content:     d.buildProfilerTab(),
		},
	}, "controls", func(selected string) {
		if !d.stressRunning.Load() {
			d.logf("Tab selected: %s", selected)
		}
	})
	d.tabs.UIState().SetFlex(1)
	d.tabs.OnReorder = func(id string, index int) {
		d.logf("Tab %q moved to index %d", id, index)
	}
	d.tabs.OnCloseRequest = func(id string) bool {
		d.logf("Closing dynamic tab %q", id)
		return true
	}

	footer := ui.NewStack(core.Horizontal, 12)
	footer.Padding = core.Symmetric(10, 4)
	footer.Background = d.darkTheme.Header
	footer.Border = d.darkTheme.Border
	footer.BorderWidth = 1
	footer.CornerRadius = 6
	footer.UIState().SetFlexShrink(0)
	footer.UIState().SetMinimumSize(core.Vec2{Y: 36})
	footer.UIState().SetPreferredSize(core.Vec2{Y: 36})
	d.footer = footer

	d.statusLabel = ui.NewLabelKey("shell.status_ready")
	d.statusLabel.Ellipsis = true
	d.statusLabel.UIState().SetFlex(1)

	d.perfBanner = ui.NewLabel("")
	d.perfBanner.TextFunc = d.shortPerfSummary
	d.perfBanner.Align = core.TextRight
	d.perfBanner.UIState().SetPreferredSize(core.Vec2{X: 480, Y: 26})

	footer.Add(d.statusLabel, d.perfBanner)

	root.Add(d.menuBar, header, d.tabs, footer)
	d.manager.SetRoot(root)

	d.shell.Header = d.header
	d.shell.Footer = d.footer
	d.shell.Tabs = d.tabs
	d.shell.LangSelect = d.langSelect
	d.shell.ComboScale = d.comboBox
	d.shell.CodeEditor = d.codeEditor
	d.shell.ProgressBar = d.progressBar
	d.shell.OverlayBadge = d.overlayBadge
	d.shell.FramelessControls = d.framelessControls
	d.shell.RoundedControls = d.roundedControls
	d.shell.AutoSizeControls = d.autoSizeControls

	d.updateEditorInfo()
}

func (d *demoApp) setLanguage(locale string)           { d.shell.SetLanguage(locale) }
func (d *demoApp) toggleLanguage()                     { d.shell.ToggleLanguage() }
func (d *demoApp) setDisplayScale(scale float32)       { d.shell.SetDisplayScale(scale) }
func (d *demoApp) setFramelessControls(frameless bool) { d.shell.SetFramelessControls(frameless) }
func (d *demoApp) setControlsCornerRadius(r float32)   { d.shell.SetCornerRadius(r) }
func (d *demoApp) setControlsAutoSize(enabled bool)    { d.shell.SetAutoSize(enabled) }
func (d *demoApp) applyPickedAccentColor(c core.Color) { d.shell.ApplyPickedAccentColor(c) }
func (d *demoApp) openDynamicTab()                     { d.shell.OpenDynamicTab() }

func (d *demoApp) registerShortcuts() {
	d.manager.AddShortcut(core.Shortcut{
		Key:          core.KeyF2,
		AllowInModal: true,
		Action:       d.toggleTheme,
	})
	d.manager.AddShortcut(core.Shortcut{
		Key:          core.KeyF3,
		AllowInModal: true,
		Action:       d.toggleLanguage,
	})
	d.manager.AddShortcut(core.Shortcut{
		Key:          core.KeyF5,
		AllowInModal: true,
		Action:       d.runSelfTests,
	})
	d.manager.AddShortcut(core.Shortcut{
		Key:          core.KeyF6,
		AllowInModal: true,
		Action: func() {
			d.setStressMode(!d.stressRunning.Load())
		},
	})
	d.manager.AddShortcut(core.Shortcut{
		Key:  core.KeyT,
		Mods: core.ModControl,
		Action: func() {
			d.openDynamicTab()
		},
	})
	d.manager.AddShortcut(core.Shortcut{
		Key:  core.KeyG,
		Mods: core.ModControl,
		Action: func() {
			runtime.GC()
			d.manager.Notify("runtime.GC() executed")
		},
	})
}

func (d *demoApp) toggleTheme() { d.shell.ToggleTheme() }
