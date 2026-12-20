//go:build !android

package main

import (
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/platform/desktop"
	"github.com/banditmoscow1337/nativeforms/render"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) toggleTrayPopover() {
	if d.app == nil {
		d.logf("Tray popover requires desktop mode (skipped in headless)")
		return
	}
	if d.trayPopoverWin != nil {
		d.trayPopoverWin.Close()
		if d.trayPopoverMgr != nil {
			d.trayPopoverMgr.Close()
			d.trayPopoverMgr = nil
		}
		d.trayPopoverWin = nil
		return
	}
	d.app.SetTrayTitle("15:30 Созвон")
	popMgr := core.New()
	popMgr.SetTheme(d.shell.ActiveTheme())
	popMgr.SetFontContext(d.fonts)
	popRoot := ui.NewStack(core.Vertical, 8)
	popRoot.Padding = core.All(12)
	popRoot.Background = popMgr.Theme().Panel
	popRoot.Add(
		ui.NewLabel("TimeGrid Tray Popover"),
		ui.NewMiniCalendar(time.Now(), nil),
	)
	popMgr.SetRoot(popRoot)

	const popW, popH = 290, 320
	opts := desktop.Options{
		Title:         "Tray Popover",
		Width:         popW,
		Height:        popH,
		Frameless:     true,
		PopoverWindow: true,
		Graphics:      render.Kind(d.flags.graphics),
		OnFocusChanged: func(focused bool) {
			if !focused && d.trayPopoverWin != nil {
				d.trayPopoverWin.Hide()
			}
		},
		OnCloseRequest: func(desktop.Window) platform.CloseAction {
			popMgr.Close()
			d.trayPopoverMgr = nil
			d.trayPopoverWin = nil
			return platform.CloseWindow
		},
	}
	if anchor, ok := d.app.TrayAnchor(); ok {
		opts.X = int(anchor.X + anchor.W*0.5 - popW*0.5)
		opts.Y = int(anchor.Y + anchor.H + 6)
		opts.HasPosition = true
	}
	w, err := d.app.NewWindow(popMgr, opts)
	if err != nil {
		popMgr.Close()
		d.logf("Tray popover error: %v", err)
		return
	}
	d.trayPopoverMgr = popMgr
	d.trayPopoverWin = w
	d.logf("Tray popover opened (HasPosition=%v at %d,%d)", opts.HasPosition, opts.X, opts.Y)
}

func (d *demoApp) setTrayEnabled(enabled bool) {
	d.trayActive = enabled
	if d.trayToggle != nil && d.trayToggle.Value != enabled {
		d.trayToggle.SetValue(enabled)
	}
	if d.app == nil {
		d.logf("System tray: enabled=%v (headless mode)", enabled)
		return
	}
	if !enabled {
		d.app.RemoveTray()
		d.logf("System tray icon removed (App.RemoveTray)")
		return
	}
	err := d.app.SetTray(desktop.TrayOptions{
		Title:   "NF",
		Tooltip: "nativeForms Showcase & Profiler",
		Icon:    d.icons[0],
		OnClick: func() {
			d.trayClicks++
			if d.window != nil {
				d.window.Show()
			}
			d.logf("Tray icon click #%d", d.trayClicks)
		},
		Menu: []core.MenuItem{
			{ID: "show", Label: d.tr("plat.tray_show"), Action: func() {
				if d.window != nil {
					d.window.Show()
				}
			}},
			{ID: "hide", Label: d.tr("plat.tray_hide"), Action: func() {
				if d.window != nil {
					d.window.Hide()
				}
			}},
			{Separator: true},
			{ID: "theme", Label: d.tr("plat.tray_theme"), Shortcut: "F2", Action: d.toggleTheme},
			{ID: "lang", Label: d.tr("plat.tray_lang"), Shortcut: "F3", Action: d.toggleLanguage},
			{ID: "selftest", Label: d.tr("plat.tray_selftest"), Shortcut: "F5", Action: d.runSelfTests},
			{Separator: true},
			{ID: "quit", Label: d.tr("plat.tray_quit"), Shortcut: "Cmd+Q", Action: func() {
				if d.app != nil {
					d.app.Quit()
				}
			}},
		},
	})
	d.logf("System tray updated (App.SetTray): err=%v", err)
}

func (d *demoApp) setWindowFrameless(frameless bool) {
	if d.window != nil {
		d.window.SetFrameless(frameless)
	}
	d.logf("Window.SetFrameless: %v", frameless)
}

func (d *demoApp) setWindowControlsVisible(visible bool) {
	if d.window != nil {
		d.window.SetWindowControls(visible)
	}
	d.logf("Window.SetWindowControls: %v", visible)
}

func (d *demoApp) toggleSecondWindow() {
	if d.app == nil {
		d.logf("Secondary window is only available in desktop mode")
		return
	}
	if d.secondWin != nil {
		d.secondWin.Close()
		if d.subMgr != nil {
			d.subMgr.Close()
			d.subMgr = nil
		}
		d.secondWin = nil
		d.logf("Secondary window closed")
		return
	}
	subMgr := core.New()
	subMgr.SetTheme(d.shell.ActiveTheme())
	subMgr.SetFontContext(d.fonts)
	subMgr.SetLanguageManager(d.langMgr)
	subRoot := ui.NewStack(core.Vertical, 10)
	subRoot.Padding = core.All(16)
	subRoot.Background = subMgr.Theme().Panel
	subTitle := ui.NewLabelKey("plat.sub_title")
	subTitle.Font = font.Spec{Size: 16, Weight: 700}
	subInfo := ui.NewLabelKey("plat.sub_info")
	subInfo.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
	var subWin desktop.Window
	btnToggleSubFrame := ui.NewButton("", func() {
		if subWin != nil {
			subWin.SetFrameless(!subWin.Frameless())
		}
	})
	btnToggleSubFrame.SetTextKey("plat.sub_btn_frame")
	btnCloseSub := ui.NewButton("", func() {
		if subWin != nil {
			subWin.Close()
			subMgr.Close()
			d.subMgr = nil
			d.secondWin = nil
		}
	})
	btnCloseSub.SetTextKey("plat.sub_btn_close")
	subRoot.Add(subTitle, subInfo, btnToggleSubFrame, btnCloseSub)
	subMgr.SetRoot(subRoot)

	w, err := d.app.NewWindow(subMgr, desktop.Options{
		Title:    d.tr("app.second_title"),
		Width:    460,
		Height:   260,
		Graphics: render.Kind(d.flags.graphics),
		OnCloseRequest: func(w desktop.Window) platform.CloseAction {
			subMgr.Close()
			d.subMgr = nil
			d.secondWin = nil
			return platform.CloseWindow
		},
	})
	if err != nil {
		subMgr.Close()
		d.logf("Error opening secondary window: %v", err)
		return
	}
	subWin = w
	d.subMgr = subMgr
	d.secondWin = w
	d.logf("Secondary window opened (App.NewWindow)")
}
