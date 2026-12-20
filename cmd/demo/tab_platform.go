//go:build !android

package main

import (
	"fmt"
	"time"

	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/platform/desktop"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildPopupsAndPlatformTab() core.Component {
	ps := demokit.NewPopupsSuite(d.host, d.shell)
	d.popupsSuite = ps
	d.dragCard = ps.DragCard
	d.dropSlot = ps.DropSlot
	d.clipField = ps.ClipField
	d.a11ySummary = ps.A11ySummary

	columns := ui.NewStack(core.Horizontal, 12)
	columns.Padding = core.All(8)

	left := ui.NewStack(core.Vertical, 8)
	left.UIState().SetFlex(1)

	lblPopup := newSectionHeaderKey("plat.sec_popups")

	modalRow := ui.NewStack(core.Horizontal, 6)
	btnModal := newFlexButtonKey("plat.btn_modal", func() {
		ps.OpenModalDialog(460, 220)
	})
	btnSheet := ui.NewButton("OpenBottomSheet()", func() {
		ps.OpenBottomSheet(220)
	})
	btnSheet.UIState().SetFlex(1)
	modalRow.Add(btnModal, btnSheet)

	menuRow := ui.NewStack(core.Horizontal, 6)
	btnMenu := newFlexButtonKey("plat.btn_ctx_menu", func() {
		b := d.tabs.Bounds()
		ps.OpenContextMenu(b.X+120, b.Y+120, d.openDynamicTab)
	})

	var btnAnchoredMenu *ui.Button
	btnAnchoredMenu = newFlexButtonKey("plat.btn_anchored", func() {
		ps.OpenAnchoredMenu(btnAnchoredMenu.Bounds())
	})
	menuRow.Add(btnMenu, btnAnchoredMenu)

	popupRow := ui.NewStack(core.Horizontal, 6)
	var btnUnfocused *ui.Button
	btnUnfocused = newFlexButtonKey("plat.btn_unfocused", func() {
		ps.ToggleUnfocusedPopup(btnUnfocused.Bounds(), nil)
	})

	btnTooltip := newFlexButtonKey("plat.btn_tooltip", func() {
		ps.ShowTooltip(core.Rect{X: 280, Y: 180, W: 360, H: 40})
	})
	popupRow.Add(btnUnfocused, btnTooltip)

	notifRow := ui.NewStack(core.Horizontal, 6)
	btnNotify := newFlexButtonKey("plat.btn_notify", func() {
		d.manager.ShowMessage(d.tr("plat.notify_fmt"), 3.0)
	})
	btnSuspend := newFlexButtonKey("plat.btn_suspend", ps.ToggleSuspendNotifications)
	notifRow.Add(btnNotify, btnSuspend)

	tabRow := ui.NewStack(core.Horizontal, 6)
	btnDynTab := newFlexButtonKey("plat.btn_tab_open", d.openDynamicTab)
	btnMoveTab := newFlexButtonKey("plat.btn_tab_move", func() {
		if len(d.tabs.Tabs) > 5 {
			lastID := d.tabs.Tabs[len(d.tabs.Tabs)-1].ID
			d.tabs.Move(lastID, 1)
			d.logf("Tab %s moved to index 1", lastID)
		} else {
			d.openDynamicTab()
			lastID := d.tabs.Tabs[len(d.tabs.Tabs)-1].ID
			d.tabs.Move(lastID, 1)
		}
	})
	tabRow.Add(btnDynTab, btnMoveTab)

	lblTrayWin := newSectionHeaderKey("plat.sec_tray")

	d.trayToggle = ui.NewToggleKey("plat.tgl_tray", true, func(v bool) {
		d.setTrayEnabled(v)
	})
	d.trayToggle.SetIcon(d.icons[2])

	d.winFramelessToggle = ui.NewToggleKey("plat.tgl_win_frame", d.flags.frameless, func(v bool) {
		d.setWindowFrameless(v)
	})
	d.winFramelessToggle.SetIcon(d.icons[0])

	d.winControlsToggle = ui.NewToggleKey("plat.tgl_win_controls", !d.flags.hideWindowControls, func(v bool) {
		d.setWindowControlsVisible(v)
	})
	d.winControlsToggle.SetIcon(d.icons[1])

	winActionRow := ui.NewStack(core.Horizontal, 6)
	btnMin := newFlexButtonKey("Minimize()", func() {
		if d.window != nil {
			d.window.Minimize()
		}
		d.logf("Window.Minimize() called")
	})

	btnMax := newFlexButtonKey("Maximize()", func() {
		if d.window != nil {
			d.window.Maximize()
		}
		d.logf("Window.Maximize() called")
	})

	btnHideShow := newFlexButtonKey("plat.btn_hide_show", func() {
		if d.window != nil {
			d.window.Hide()
			time.AfterFunc(time.Second, func() {
				if d.window != nil {
					d.window.Show()
				}
			})
		}
		d.logf("Window.Hide() called with 1s auto Show()")
	})

	btnSecondWin := newFlexButtonKey("plat.btn_second_win", d.toggleSecondWindow)
	winActionRow.Add(btnMin, btnMax, btnHideShow, btnSecondWin)

	left.Add(
		lblPopup, modalRow, menuRow, popupRow, notifRow, tabRow,
		lblTrayWin, d.trayToggle, d.winFramelessToggle, d.winControlsToggle, winActionRow,
	)

	right := ui.NewStack(core.Vertical, 8)
	right.UIState().SetFlex(1)

	lblPlat := newSectionHeaderKey("plat.sec_policy")

	d.closePolicyRadio = ui.NewRadioGroup([]ui.RadioOption{
		{ID: "quit", LabelKey: "plat.pol_quit", Icon: d.icons[3]},
		{ID: "hide", LabelKey: "plat.pol_hide", Icon: d.icons[2]},
		{ID: "cancel", LabelKey: "plat.pol_cancel", Icon: d.icons[0]},
	}, "quit", func(id string) {
		switch id {
		case "quit":
			d.closePolicy = platform.QuitApp
		case "hide":
			d.closePolicy = platform.HideWindow
			if !d.trayActive {
				d.setTrayEnabled(true)
			}
		case "cancel":
			d.closePolicy = platform.CancelClose
		}
		d.logf("Close policy set to: %s", id)
	})

	btnA11y := ui.NewButton("", func() {
		ps.InspectAccessibility(d.sliderStep)
	})
	btnA11y.SetTextKey("plat.btn_a11y")

	d.scopedShortcutID = d.manager.AddShortcut(core.Shortcut{
		Key:   core.KeyK,
		Mods:  core.ModControl,
		Scope: ps.ClipField,
		Action: func() {
			ps.ClipField.SetText("")
			d.logf("Scoped shortcut (Ctrl+K) cleared clipboard field")
		},
	})

	clipRow := ui.NewStack(core.Horizontal, 6)
	btnCopy := newFlexButtonKey("plat.btn_copy", func() {
		if d.window != nil && d.window.Capabilities().Supports(platform.FeatureClipboard) {
			err := d.window.SetClipboardText(ps.ClipField.Text)
			d.logf("SetClipboardText: err=%v", err)
		} else {
			d.logf("Platform clipboard unavailable in current mode")
		}
	})

	btnPaste := newFlexButtonKey("plat.btn_paste", func() {
		if d.window != nil && d.window.Capabilities().Supports(platform.FeatureClipboard) {
			txt, err := d.window.ClipboardText()
			if err == nil {
				ps.ClipField.SetText(txt)
			}
			d.logf("ClipboardText: %q (err=%v)", txt, err)
		} else {
			d.logf("Platform clipboard unavailable in current mode")
		}
	})
	clipRow.Add(btnCopy, btnPaste)

	dialogRow := ui.NewStack(core.Horizontal, 6)
	btnOpenFile := ui.NewButton("OpenFile()", func() {
		if d.window == nil {
			d.logf("OpenFile skipped (headless mode)")
			return
		}
		path, err := d.window.OpenFile()
		d.logf("OpenFile: path=%q err=%v", path, err)
	})
	btnOpenFile.UIState().SetMinimumSize(core.Vec2{X: 110})
	btnOpenFile.UIState().SetFlex(1)

	btnOpenFolder := ui.NewButton("OpenFolder()", func() {
		if d.window == nil {
			d.logf("OpenFolder skipped (headless mode)")
			return
		}
		path, err := d.window.OpenFolder()
		d.logf("OpenFolder: path=%q err=%v", path, err)
	})
	btnOpenFolder.UIState().SetMinimumSize(core.Vec2{X: 110})
	btnOpenFolder.UIState().SetFlex(1)

	btnSaveFile := ui.NewButton("SaveFile()", func() {
		if d.window == nil {
			d.logf("SaveFile skipped (headless mode)")
			return
		}
		path, err := d.window.SaveFile("report.jsonl")
		d.logf("SaveFile: path=%q err=%v", path, err)
	})
	btnSaveFile.UIState().SetMinimumSize(core.Vec2{X: 110})
	btnSaveFile.UIState().SetFlex(1)

	btnOpenExt := ui.NewButton("OpenExternal()", func() {
		const target = "https://github.com/banditmoscow1337/nativeforms"
		if d.window == nil {
			d.logf("OpenExternal(%q) skipped (headless mode)", target)
			return
		}
		err := desktop.OpenExternal(target)
		d.logf("OpenExternal(%q): err=%v", target, err)
	})
	btnOpenExt.UIState().SetMinimumSize(core.Vec2{X: 110})
	btnOpenExt.UIState().SetFlex(1)
	dialogRow.Add(btnOpenFile, btnOpenFolder, btnSaveFile, btnOpenExt)

	var cachedCapText string
	d.capSummary = ui.NewLabel("")
	d.capSummary.Wrap = true
	d.capSummary.TextFunc = func() string {
		if d.window == nil {
			return d.tr("plat.cap_headless")
		}
		if cachedCapText == "" {
			c := d.window.Capabilities()
			cachedCapText = fmt.Sprintf(
				"Capabilities: SoftwareFrame=%v | Pointer=%v | Keyboard=%v | TextInput=%v | Clipboard=%v | IME=%v | MultiWin=%v | DragDrop=%v | FileDialog=%v | Tray=%v | Frameless=%v | Wayland=%v",
				c.SoftwareFrame, c.Pointer, c.Keyboard, c.TextInput,
				c.Clipboard, c.IME, c.MultipleWindows, c.DragDrop, c.FileDialog, c.Tray, c.Frameless, c.Wayland,
			)
		}
		return cachedCapText
	}

	dndRow := ui.NewStack(core.Horizontal, 8)
	ps.DragCard.UIState().SetFlex(1)
	ps.DropSlot.UIState().SetFlex(1)
	dndRow.Add(ps.DragCard, ps.DropSlot)

	tgRow := ui.NewStack(core.Horizontal, 6)
	btnTrayPop := ui.NewButton("Tray Popover", d.toggleTrayPopover)
	btnTrayPop.UIState().SetFlex(1)
	var btnQuickPop *ui.Button
	btnQuickPop = ui.NewButton("Quick-Add Popover", func() {
		ps.OpenQuickAddPopover(func() core.Rect { return btnQuickPop.Bounds() }, false)
	})
	btnQuickPop.UIState().SetFlex(1)
	tgRow.Add(btnTrayPop, btnQuickPop)

	right.Add(lblPlat, d.closePolicyRadio, btnA11y, ps.A11ySummary, ps.ClipField, clipRow, dialogRow, dndRow, tgRow, d.capSummary)

	leftScroll := ui.NewScrollPanel(left)
	leftScroll.UIState().SetFlex(1)
	rightScroll := ui.NewScrollPanel(right)
	rightScroll.UIState().SetFlex(1)
	columns.Add(leftScroll, rightScroll)
	return columns
}
