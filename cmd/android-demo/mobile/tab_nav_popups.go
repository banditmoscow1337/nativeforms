package mobile

import (
	"fmt"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform/android"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildNavAndPlatformTab() core.Component {
	rootContent := ui.NewStack(core.Vertical, 10)
	rootContent.Padding = core.All(12)

	// --- Section 1: Universal Back, Drawer & NavStack ---
	secNav := newSectionHeaderKey("nav.sec_nav")

	d.backStatusLabel = ui.NewLabel("Back: depth=1 | drawer=closed | popups=0 | handled=0")
	d.backStatusLabel.Wrap = true

	navRow1 := ui.NewStack(core.Horizontal, 6)
	navRow1.Add(
		newFlexButtonKey("nav.btn_drawer", func() {
			d.drawer.Open()
			d.updateBackStatus()
		}),
		newFlexButtonKey("nav.btn_push", func() {
			d.pushDemoNavScreen()
		}),
	)

	navRow2 := ui.NewStack(core.Horizontal, 6)
	navRow2.Add(
		newFlexButtonKey("nav.btn_replace", func() {
			depth := d.navStack.Depth()
			d.navStack.Replace(d.makeNavRoute(depth, fmt.Sprintf("Replaced #%d", depth)))
			d.updateBackStatus()
		}),
		newFlexButtonKey("nav.btn_poptoroot", func() {
			d.navStack.PopToRoot()
			d.updateBackStatus()
		}),
	)

	d.backReturnTabToggle = ui.NewToggleKey("nav.tgl_back_tab", false, func(v bool) {
		d.backReturnToControls = v
		d.logf("Back at root -> return to Controls tab: %v", v)
	})
	d.backReturnTabToggle.SetMinimumSize(core.Vec2{})

	// --- Section 2: Dialogs, BottomSheets, Menus & Toasts ---
	secPop := newSectionHeaderKey("nav.sec_popups")

	btnModal := ui.NewButtonKey("nav.btn_modal", func() {
		var popupID core.PopupID
		body := ui.NewLabelKey("nav.dlg_body")
		body.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
		okBtn := ui.NewButtonKey("nav.dlg_ok", func() {
			d.manager.ClosePopup(popupID)
			d.manager.Notify("Dialog confirmed")
			d.updateBackStatus()
		})
		okBtn.SetIcon(d.icons[2])
		cancelBtn := ui.NewButtonKey("nav.dlg_cancel", func() {
			d.manager.ClosePopup(popupID)
			d.updateBackStatus()
		})
		dlg := ui.NewDialog(d.tr("nav.dlg_title"), body, okBtn, cancelBtn)
		popupID = d.manager.OpenDialog(dlg, 420, 260)
		d.updateBackStatus()
	})

	btnSheet := ui.NewButtonKey("nav.btn_sheet", func() {
		sheetBody := ui.NewStack(core.Vertical, 10)
		sheetBody.Padding = core.All(14)
		lbl := ui.NewLabelKey("nav.sheet_body")
		lbl.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
		var sheetID core.PopupID
		btnNested := ui.NewButton("Open Context Menu on Sheet", func() {
			b := sheetBody.Bounds()
			d.manager.OpenContextMenu([]core.MenuItem{
				{ID: "a", Label: "Action A (Toast)", Icon: d.icons[0], Action: func() { d.manager.Notify("Sheet Menu A") }},
				{ID: "b", Label: "Action B (Haptic)", Icon: d.icons[1], Action: func() { d.haptic(android.HapticMedium) }},
			}, b.X+40, b.Y+40)
		})
		btnClose := ui.NewButtonKey("nav.dlg_cancel", func() {
			d.manager.ClosePopup(sheetID)
			d.updateBackStatus()
		})
		sheetBody.Add(lbl, btnNested, btnClose)
		sheetID = d.manager.OpenBottomSheet(sheetBody, 280)
		d.updateBackStatus()
	})

	menuRow := ui.NewStack(core.Horizontal, 6)
	btnCtx := newFlexButtonKey("nav.btn_ctx_menu", func() {
		b := d.tabs.Bounds()
		d.manager.OpenContextMenu([]core.MenuItem{
			{ID: "notify", Label: "Show Toast", Icon: d.icons[0], Action: func() { d.manager.Notify("ContextMenu Toast") }},
			{ID: "newtab", Label: "Open Dynamic Tab", Icon: d.icons[1], Action: d.openDynamicTab},
			{Separator: true},
			{ID: "checked", Label: "Checked Item", Checked: true, Action: func() { d.logf("Checked item tapped") }},
			{ID: "disabled", Label: "Disabled Item", Icon: d.icons[3], Disabled: true},
			{ID: "clear", Label: "Clear Toasts", Icon: d.icons[2], Action: func() { d.manager.ClearNotifications() }},
		}, b.X+60, b.Y+80)
		d.updateBackStatus()
	})
	var btnAnchored *ui.Button
	btnAnchored = newFlexButtonKey("nav.btn_anchored", func() {
		d.manager.OpenMenu([]core.MenuItem{
			{ID: "m1", Label: "Anchored Item #1", Icon: d.icons[0], Action: func() { d.logf("OpenMenu #1") }},
			{ID: "m2", Label: "Anchored Item #2", Icon: d.icons[1], Action: func() { d.logf("OpenMenu #2") }},
		}, btnAnchored.Bounds())
		d.updateBackStatus()
	})
	menuRow.Add(btnCtx, btnAnchored)

	popupRow := ui.NewStack(core.Horizontal, 6)
	var btnUnfocused *ui.Button
	btnUnfocused = newFlexButtonKey("nav.btn_unfocused", func() {
		if d.unfocusedPopupID != 0 && d.manager.ClosePopup(d.unfocusedPopupID) {
			d.unfocusedPopupID = 0
			d.updateBackStatus()
			return
		}
		d.manager.Focus(d.clipField)
		card := ui.NewStack(core.Vertical, 6)
		card.Padding = core.All(10)
		card.Background = d.manager.Theme().PanelAlt
		card.Border = d.manager.Theme().Accent
		card.BorderWidth = 1
		lbl := ui.NewLabelKey("nav.unfocused_body")
		lbl.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
		closeBtn := ui.NewButton("Close", func() {
			d.manager.ClosePopup(d.unfocusedPopupID)
			d.unfocusedPopupID = 0
			d.updateBackStatus()
		})
		card.Add(lbl, closeBtn)
		b := btnUnfocused.Bounds()
		d.unfocusedPopupID = d.manager.OpenUnfocusedPopup(card, core.PopupOptions{
			Owner:  d.clipField,
			Bounds: core.Rect{X: b.X, Y: b.Y + b.H + 4, W: 280, H: 112},
		})
		d.updateBackStatus()
	})
	btnTooltip := newFlexButtonKey("nav.btn_tooltip", func() {
		b := btnUnfocused.Bounds()
		d.manager.ShowTooltip("Passive Tooltip — does not block touches or Back", core.Rect{X: b.X, Y: max(40, b.Y-48), W: 300, H: 40})
	})
	popupRow.Add(btnUnfocused, btnTooltip)

	notifRow := ui.NewStack(core.Horizontal, 6)
	notifRow.Add(
		newFlexButtonKey("nav.btn_notify", func() {
			d.manager.Notify("Android Toast notification (3s)", 3*time.Second)
		}),
		newFlexButtonKey("nav.btn_suspend", func() {
			if d.suspendedNotif == nil {
				st := d.manager.SuspendNotifications()
				d.suspendedNotif = &st
				d.logf("Notifications suspended")
			} else {
				d.manager.RestoreNotifications(*d.suspendedNotif)
				d.suspendedNotif = nil
				d.logf("Notifications restored")
			}
		}),
	)

	tabRow := ui.NewStack(core.Horizontal, 6)
	tabRow.Add(
		newFlexButtonKey("nav.btn_dyn_tab", d.openDynamicTab),
		newFlexButtonKey("nav.btn_move_tab", func() {
			if len(d.tabs.Tabs) <= 5 {
				d.openDynamicTab()
			}
			lastID := d.tabs.Tabs[len(d.tabs.Tabs)-1].ID
			d.tabs.Move(lastID, 1)
			d.logf("Moved tab %s to index 1", lastID)
		}),
	)

	// --- Section 3: Android Haptics, Clipboard, SAF & Accessibility ---
	secPlat := newSectionHeaderKey("nav.sec_platform")

	hapticRow := ui.NewStack(core.Horizontal, 6)
	hapticRow.Add(
		newFlexButtonKey("nav.btn_h_light", func() { d.haptic(android.HapticLight); d.logf("HapticLight") }),
		newFlexButtonKey("nav.btn_h_med", func() { d.haptic(android.HapticMedium); d.logf("HapticMedium") }),
		newFlexButtonKey("nav.btn_h_sel", func() { d.haptic(android.HapticSelection); d.logf("HapticSelection") }),
	)

	d.clipField = ui.NewTextField("", nil)
	d.clipField.SetTextKey("nav.clip_init")

	clipRow := ui.NewStack(core.Horizontal, 6)
	clipRow.Add(
		newFlexButtonKey("nav.btn_copy", func() {
			d.copyToClipboard(d.clipField.Text)
		}),
		newFlexButtonKey("nav.btn_paste", func() {
			if d.app == nil {
				return
			}
			txt, err := d.app.ClipboardText()
			if err == nil {
				d.clipField.SetText(txt)
				d.manager.Notify("Pasted from clipboard")
			}
			d.logf("ClipboardText: %q (err=%v)", txt, err)
		}),
	)

	safRow := ui.NewStack(core.Horizontal, 6)
	safRow.Add(
		newFlexButton("OpenFile", func() { d.runFileDialogAsync("open") }),
		newFlexButton("OpenFolder", func() { d.runFileDialogAsync("folder") }),
		newFlexButton("SaveFile", func() { d.runFileDialogAsync("save") }),
	)

	d.a11ySummary = ui.NewLabel("Tap below to inspect AccessibilityTree & run AccessibilityIncrement.")
	d.a11ySummary.Wrap = true
	btnA11y := ui.NewButtonKey("nav.btn_a11y", func() {
		tree := d.manager.AccessibilitySnapshot()
		roles := make(map[core.AccessibleRole]int)
		for _, node := range tree.Nodes {
			roles[node.Role]++
		}
		acted := false
		if d.sliderStep != nil {
			acted = d.manager.PerformAccessibilityAction(d.sliderStep.UIState().AccessibilityID(), core.AccessibilityIncrement, "")
		}
		msg := fmt.Sprintf("A11y: roots=%d nodes=%d focused=%d | btn=%d field=%d slider=%d | inc=%v",
			len(tree.Roots), len(tree.Nodes), tree.Focused,
			roles[core.RoleButton], roles[core.RoleTextField], roles[core.RoleSlider], acted)
		d.a11ySummary.SetText(msg)
		d.logf("%s", msg)
	})

	d.insetsLabel = ui.NewLabel("Insets: top=0 right=0 bottom=0 left=0 ime=0")
	d.insetsLabel.Wrap = true

	caps := android.Capabilities()
	d.capSummary = ui.NewLabel(fmt.Sprintf(
		"Android Capabilities: SoftwareFrame=%v | Pointer=%v | Keyboard=%v | TextInput=%v | IME=%v | Clipboard=%v | FileDialog(SAF)=%v | Tray=%v | MultiWin=%v",
		caps.SoftwareFrame, caps.Pointer, caps.Keyboard, caps.TextInput,
		caps.IME, caps.Clipboard, caps.FileDialog, caps.Tray, caps.MultipleWindows,
	))
	d.capSummary.Wrap = true

	rootContent.Add(
		secNav, d.backStatusLabel, navRow1, navRow2, d.backReturnTabToggle,
		secPop, btnModal, btnSheet, menuRow, popupRow, notifRow, tabRow,
		secPlat, hapticRow, d.clipField, clipRow, safRow, btnA11y, d.a11ySummary,
		d.insetsLabel, d.capSummary,
		ui.NewSpacer(1, 16),
	)

	rootScroll := ui.NewScrollPanel(rootContent)
	rootScroll.UIState().SetFlex(1)

	d.navStack = ui.NewNavStack(ui.NavRoute{
		ID:      "nav-root",
		Title:   "NavStack Root (Depth 1)",
		Content: rootScroll,
	})
	d.navStack.UIState().SetFlex(1)
	d.navStack.OnChange = func(r ui.NavRoute) {
		d.updateBackStatus()
		d.logf("NavStack -> %s (depth=%d)", r.Title, d.navStack.Depth())
	}
	return d.navStack
}

func (d *demoApp) pushDemoNavScreen() {
	if d.navStack == nil {
		return
	}
	nextDepth := d.navStack.Depth() + 1
	route := d.makeNavRoute(nextDepth, fmt.Sprintf("Screen Level %d", nextDepth))
	d.navStack.Push(route)
	d.updateBackStatus()
}

func (d *demoApp) makeNavRoute(depth int, title string) ui.NavRoute {
	page := ui.NewStack(core.Vertical, 10)
	page.Padding = core.All(14)

	info := ui.NewLabel(fmt.Sprintf(
		"NavStack Depth %d — Press system Back (or ← above) to pop. Open a BottomSheet or Drawer here to verify Back priority: Popup -> Drawer -> NavStack -> Root.",
		depth,
	))
	info.Wrap = true

	// TextField on pushed route tests IME + focus cleanup on NavStack.Pop() via Back!
	field := ui.NewTextField(fmt.Sprintf("Route %d input (test IME + Back)", depth), nil)

	btnPushMore := ui.NewButton("Push Next Level", func() {
		d.pushDemoNavScreen()
	})
	btnSheet := ui.NewButton("Open BottomSheet on this Screen", func() {
		sheet := ui.NewStack(core.Vertical, 8)
		sheet.Padding = core.All(14)
		sheetLbl := ui.NewLabel("Press Back once to close this sheet; press Back again to pop NavStack!")
		sheetLbl.Wrap = true
		sheet.Add(sheetLbl)
		d.manager.OpenBottomSheet(sheet, 200)
		d.updateBackStatus()
	})
	btnDrawer := ui.NewButton("Open Drawer from this Screen", func() {
		d.drawer.Open()
		d.updateBackStatus()
	})
	btnPop := ui.NewButton("Pop This Screen", func() {
		d.navStack.Pop()
	})
	btnRoot := ui.NewButton("Pop To Root", func() {
		d.navStack.PopToRoot()
	})

	page.Add(info, field, btnPushMore, btnSheet, btnDrawer, btnPop, btnRoot)
	scroll := ui.NewScrollPanel(page)
	scroll.UIState().SetFlex(1)
	return ui.NavRoute{
		ID:      fmt.Sprintf("nav-level-%d", depth),
		Title:   title,
		Content: scroll,
	}
}

func (d *demoApp) updateBackStatus() {
	if d.backStatusLabel == nil {
		return
	}
	depth := 1
	if d.navStack != nil {
		depth = d.navStack.Depth()
	}
	drawerState := "closed"
	if d.drawer != nil && d.drawer.IsOpen() {
		drawerState = "OPEN"
	}
	d.backStatusLabel.SetText(fmt.Sprintf(
		"Back: depth=%d | drawer=%s | popups=%d | handled=%d",
		depth, drawerState, d.manager.PopupCount(), d.backHandledCount.Load(),
	))
}
