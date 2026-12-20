package mobile

import (
	"fmt"
	"time"

	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform/android"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildNavAndPlatformTab() core.Component {
	ps := demokit.NewPopupsSuite(d.host, d.shell)
	d.popupsSuite = ps
	d.dragCard = ps.DragCard
	d.dropSlot = ps.DropSlot
	d.clipField = ps.ClipField
	d.a11ySummary = ps.A11ySummary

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
		ps.OpenModalDialog(420, 260)
	})

	btnSheet := ui.NewButtonKey("nav.btn_sheet", func() {
		ps.OpenBottomSheet(280)
	})

	menuRow := ui.NewStack(core.Horizontal, 6)
	btnCtx := newFlexButtonKey("nav.btn_ctx_menu", func() {
		b := d.tabs.Bounds()
		ps.OpenContextMenu(b.X+60, b.Y+80, d.openDynamicTab)
	})
	var btnAnchored *ui.Button
	btnAnchored = newFlexButtonKey("nav.btn_anchored", func() {
		ps.OpenAnchoredMenu(btnAnchored.Bounds())
	})
	menuRow.Add(btnCtx, btnAnchored)

	popupRow := ui.NewStack(core.Horizontal, 6)
	var btnUnfocused *ui.Button
	btnUnfocused = newFlexButtonKey("nav.btn_unfocused", func() {
		ps.ToggleUnfocusedPopup(btnUnfocused.Bounds(), ps.ClipField)
	})
	btnTooltip := newFlexButtonKey("nav.btn_tooltip", func() {
		b := btnUnfocused.Bounds()
		ps.ShowTooltip(core.Rect{X: b.X, Y: max(40, b.Y-48), W: 300, H: 40})
	})
	popupRow.Add(btnUnfocused, btnTooltip)

	notifRow := ui.NewStack(core.Horizontal, 6)
	notifRow.Add(
		newFlexButtonKey("nav.btn_notify", func() {
			d.manager.Notify("Android Toast notification (3s)", 3*time.Second)
		}),
		newFlexButtonKey("nav.btn_suspend", ps.ToggleSuspendNotifications),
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

	clipRow := ui.NewStack(core.Horizontal, 6)
	clipRow.Add(
		newFlexButtonKey("nav.btn_copy", func() {
			d.copyToClipboard(ps.ClipField.Text)
		}),
		newFlexButtonKey("nav.btn_paste", func() {
			if d.app == nil {
				return
			}
			txt, err := d.app.ClipboardText()
			if err == nil {
				ps.ClipField.SetText(txt)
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

	// Quick-Add Anchored Popover, Snackbar NotifyAction, Drag & Drop, and OpenExternal
	var btnQuickPop *ui.Button
	btnQuickPop = newFlexButton("Quick-Add Popover", func() {
		ps.OpenQuickAddPopover(func() core.Rect { return btnQuickPop.Bounds() }, true)
	})
	btnOpenExt := newFlexButton("OpenExternal", func() {
		const target = "https://github.com/banditmoscow1337/nativeforms"
		if d.app == nil {
			return
		}
		err := d.app.OpenExternal(target, "")
		d.logf("OpenExternal(%q): err=%v", target, err)
	})
	btnSnackbar := newFlexButton("Snackbar Undo", func() {
		d.manager.NotifyAction("Actionable Snackbar", "Undo", func() {
			d.logf("Snackbar Undo tapped")
		})
	})
	extraRow := ui.NewStack(core.Horizontal, 6)
	extraRow.Add(btnQuickPop, btnSnackbar, btnOpenExt)

	dndRow := ui.NewStack(core.Horizontal, 8)
	ps.DragCard.UIState().SetFlex(1)
	ps.DropSlot.UIState().SetFlex(1)
	dndRow.Add(ps.DragCard, ps.DropSlot)

	btnA11y := ui.NewButtonKey("nav.btn_a11y", func() {
		ps.InspectAccessibility(d.sliderStep)
	})

	d.insetsLabel = ui.NewLabel("Insets: top=0 right=0 bottom=0 left=0 ime=0")
	d.insetsLabel.Wrap = true

	d.deepLinkLabel = ui.NewLabel("DeepLink: (none)")
	d.deepLinkLabel.Wrap = true

	d.lifecycleLabel = ui.NewLabel("Lifecycle: (initial)")
	d.lifecycleLabel.Wrap = true

	caps := android.Capabilities()
	d.capSummary = ui.NewLabel(fmt.Sprintf(
		"Android Capabilities: SoftwareFrame=%v | Pointer=%v | Keyboard=%v | TextInput=%v | IME=%v | Clipboard=%v | FileDialog(SAF)=%v | Tray=%v | MultiWin=%v",
		caps.SoftwareFrame, caps.Pointer, caps.Keyboard, caps.TextInput,
		caps.IME, caps.Clipboard, caps.FileDialog, caps.Tray, caps.MultipleWindows,
	))
	d.capSummary.Wrap = true

	rootContent.Add(
		secNav, d.backStatusLabel, navRow1, navRow2, d.backReturnTabToggle,
		secPop, btnModal, btnSheet, menuRow, popupRow, notifRow, tabRow, extraRow, dndRow,
		secPlat, hapticRow, ps.ClipField, clipRow, safRow, btnA11y, ps.A11ySummary,
		d.insetsLabel, d.deepLinkLabel, d.lifecycleLabel, d.capSummary,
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
