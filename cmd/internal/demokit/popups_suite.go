package demokit

import (
	"fmt"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

// PopupsSuite owns shared popup, notification, drag-and-drop, clipboard field,
// Quick-Add popover, and Accessibility inspection logic for both demos.
type PopupsSuite struct {
	Host  *Host
	Shell *ShellState

	UnfocusedPopupID core.PopupID
	SuspendedNotif   *core.NotificationState

	DragCard    *DragCard
	DropSlot    *DropSlot
	ClipField   *ui.TextField
	A11ySummary *ui.Label
}

// NewPopupsSuite initializes shared popup state, DragCard/DropSlot, ClipField, and A11ySummary.
func NewPopupsSuite(h *Host, shell *ShellState) *PopupsSuite {
	p := &PopupsSuite{
		Host:  h,
		Shell: shell,
	}

	p.DragCard = NewDragCard("JIRA-42 Fix sync", h.Compact)
	p.DropSlot = NewDropSlot(h.Compact, func(title string) {
		h.Haptic(HapticMedium)
		if h.Manager != nil {
			h.Manager.NotifyAction("Scheduled "+title, "Undo", func() {
				p.DropSlot.Reset()
			})
		}
	})

	p.ClipField = ui.NewTextField("", nil)
	p.ClipField.SetTextKey("popup.clip_init")
	if h.Compact {
		p.A11ySummary = ui.NewLabel("Tap below to inspect AccessibilityTree & run AccessibilityIncrement.")
		p.A11ySummary.Wrap = true
	} else {
		p.A11ySummary = ui.NewLabelKey("popup.a11y_hint")
		p.A11ySummary.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
	}

	return p
}

func (p *PopupsSuite) iconAt(i int) *core.ImageResource {
	if i >= 0 && i < len(p.Host.Icons) {
		return p.Host.Icons[i]
	}
	return nil
}

// OpenModalDialog opens a localized modal confirmation dialog.
func (p *PopupsSuite) OpenModalDialog(width, height float32) core.PopupID {
	h := p.Host
	if h.Manager == nil {
		return 0
	}
	var popupID core.PopupID
	body := ui.NewLabelKey("popup.dlg_body")
	body.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
	okBtn := ui.NewButtonKey("popup.dlg_confirm", func() {
		h.Manager.ClosePopup(popupID)
		if h.Compact {
			h.Manager.Notify("Dialog confirmed")
		} else {
			h.Manager.Notify(h.Tr("popup.dlg_confirmed"))
		}
		h.Sync()
	})
	okBtn.SetIcon(p.iconAt(2))
	cancelBtn := ui.NewButtonKey("popup.dlg_cancel", func() {
		h.Manager.ClosePopup(popupID)
		h.Sync()
	})
	dlg := ui.NewDialog(h.Tr("popup.dlg_title"), body, okBtn, cancelBtn)
	popupID = h.Manager.OpenDialog(dlg, width, height)
	h.Sync()
	return popupID
}

// OpenBottomSheet opens a BottomSheet overlay with an optional set of extra child components.
func (p *PopupsSuite) OpenBottomSheet(height float32, extraContent ...core.Component) core.PopupID {
	h := p.Host
	if h.Manager == nil {
		return 0
	}
	gap := float32(8)
	if h.Compact {
		gap = 10
	}
	sheetBody := ui.NewStack(core.Vertical, gap)
	sheetBody.Padding = core.All(14)

	var sheetID core.PopupID
	if h.Compact {
		lbl := ui.NewLabelKey("popup.sheet_body")
		lbl.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
		btnNested := ui.NewButton("Open Context Menu on Sheet", func() {
			b := sheetBody.Bounds()
			h.Manager.OpenContextMenu([]core.MenuItem{
				{ID: "a", Label: "Action A (Toast)", Icon: p.iconAt(0), Action: func() { h.Manager.Notify("Sheet Menu A") }},
				{ID: "b", Label: "Action B (Haptic)", Icon: p.iconAt(1), Action: func() { h.Haptic(HapticMedium) }},
			}, b.X+40, b.Y+40)
		})
		btnClose := ui.NewButtonKey("popup.dlg_cancel", func() {
			h.Manager.ClosePopup(sheetID)
			h.Sync()
		})
		sheetBody.Add(lbl, btnNested)
		if len(extraContent) > 0 {
			sheetBody.Add(extraContent...)
		}
		sheetBody.Add(btnClose)
	} else {
		lbl := ui.NewLabel("BottomSheet overlay (drag handle or click Close to dismiss).")
		lbl.Wrap = true
		closeBtn := ui.NewButton("Close Sheet", func() {
			h.Manager.ClosePopup(sheetID)
			h.Sync()
		})
		sheetBody.Add(lbl)
		if len(extraContent) > 0 {
			sheetBody.Add(extraContent...)
		}
		sheetBody.Add(closeBtn)
	}
	sheetID = h.Manager.OpenBottomSheet(sheetBody, height)
	h.Sync()
	return sheetID
}

// OpenContextMenu opens the showcase context menu at (x, y).
func (p *PopupsSuite) OpenContextMenu(x, y float32, onNewTab func()) {
	h := p.Host
	if h.Manager == nil {
		return
	}
	if onNewTab == nil && p.Shell != nil {
		onNewTab = p.Shell.OpenDynamicTab
	}
	if h.Compact {
		h.Manager.OpenContextMenu([]core.MenuItem{
			{ID: "notify", Label: "Show Toast", Icon: p.iconAt(0), Action: func() { h.Manager.Notify("ContextMenu Toast") }},
			{ID: "newtab", Label: "Open Dynamic Tab", Icon: p.iconAt(1), Action: onNewTab},
			{Separator: true},
			{ID: "checked", Label: "Checked Item", Checked: true, Action: func() { h.Log("Checked item tapped") }},
			{ID: "disabled", Label: "Disabled Item", Icon: p.iconAt(3), Disabled: true},
			{ID: "clear", Label: "Clear Toasts", Icon: p.iconAt(2), Action: func() { h.Manager.ClearNotifications() }},
		}, x, y)
	} else {
		h.Manager.OpenContextMenu([]core.MenuItem{
			{ID: "notify", LabelKey: "popup.ctx_notify", Icon: p.iconAt(0), Shortcut: "Ctrl+N", Action: func() { h.Manager.Notify(h.Tr("popup.ctx_notify_msg")) }},
			{ID: "newtab", LabelKey: "popup.ctx_newtab", Icon: p.iconAt(1), Shortcut: "Ctrl+T", Action: onNewTab},
			{Separator: true},
			{ID: "checked", LabelKey: "popup.ctx_checked", Checked: true, Action: func() { h.Log("Checked item selected") }},
			{ID: "disabled", LabelKey: "popup.ctx_disabled", Icon: p.iconAt(3), Disabled: true},
			{ID: "clear", LabelKey: "popup.ctx_clear", Icon: p.iconAt(2), Action: func() { h.Manager.ClearNotifications() }},
		}, x, y)
	}
	h.Sync()
}

// OpenAnchoredMenu opens a menu anchored to the given rect.
func (p *PopupsSuite) OpenAnchoredMenu(anchor core.Rect) {
	h := p.Host
	if h.Manager == nil {
		return
	}
	if h.Compact {
		h.Manager.OpenMenu([]core.MenuItem{
			{ID: "m1", Label: "Anchored Item #1", Icon: p.iconAt(0), Action: func() { h.Log("OpenMenu #1") }},
			{ID: "m2", Label: "Anchored Item #2", Icon: p.iconAt(1), Action: func() { h.Log("OpenMenu #2") }},
		}, anchor)
	} else {
		h.Manager.OpenMenu([]core.MenuItem{
			{ID: "m1", LabelKey: "popup.anc_item1", Icon: p.iconAt(0), Action: func() { h.Log("OpenMenu: item #1") }},
			{ID: "m2", LabelKey: "popup.anc_item2", Icon: p.iconAt(1), Action: func() { h.Log("OpenMenu: item #2") }},
		}, anchor)
	}
	h.Sync()
}

// ToggleUnfocusedPopup opens or closes the non-focus-stealing popup anchored below anchor.
func (p *PopupsSuite) ToggleUnfocusedPopup(anchor core.Rect, owner core.Component) {
	h := p.Host
	if h.Manager == nil {
		return
	}
	if p.UnfocusedPopupID != 0 && h.Manager.ClosePopup(p.UnfocusedPopupID) {
		p.UnfocusedPopupID = 0
		h.Sync()
		return
	}
	if owner != nil {
		h.Manager.Focus(owner)
	}
	card := ui.NewStack(core.Vertical, 6)
	card.Padding = core.All(10)
	card.Background = h.Manager.Theme().PanelAlt
	card.Border = h.Manager.Theme().Accent
	card.BorderWidth = 1

	lbl := ui.NewLabelKey("popup.unfocused_body")
	lbl.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)

	var closeBtn *ui.Button
	if h.Compact {
		closeBtn = ui.NewButton("Close", func() {
			h.Manager.ClosePopup(p.UnfocusedPopupID)
			p.UnfocusedPopupID = 0
			h.Sync()
		})
	} else {
		closeBtn = ui.NewButton("", func() {
			h.Manager.ClosePopup(p.UnfocusedPopupID)
			p.UnfocusedPopupID = 0
			h.Sync()
		})
		closeBtn.SetTextKey("popup.unfocused_close")
	}
	card.Add(lbl, closeBtn)

	w, ht := float32(300), float32(110)
	if h.Compact {
		w, ht = 280, 112
	}
	p.UnfocusedPopupID = h.Manager.OpenUnfocusedPopup(card, core.PopupOptions{
		Owner:  owner,
		Bounds: core.Rect{X: anchor.X, Y: anchor.Y + anchor.H + 4, W: w, H: ht},
	})
	h.Sync()
}

// ShowTooltip displays a passive tooltip at rect.
func (p *PopupsSuite) ShowTooltip(rect core.Rect) {
	h := p.Host
	if h.Manager == nil {
		return
	}
	if h.Compact {
		h.Manager.ShowTooltip("Passive Tooltip — does not block touches or Back", rect)
	} else {
		h.Manager.ShowTooltip(h.Tr("popup.tooltip_text"), rect)
	}
}

// ToggleSuspendNotifications suspends active notifications or restores previously suspended ones.
func (p *PopupsSuite) ToggleSuspendNotifications() {
	h := p.Host
	if h.Manager == nil {
		return
	}
	if p.SuspendedNotif == nil {
		st := h.Manager.SuspendNotifications()
		p.SuspendedNotif = &st
		if h.Compact {
			h.Log("Notifications suspended")
		} else {
			h.Log("Notifications suspended (SuspendNotifications)")
		}
	} else {
		h.Manager.RestoreNotifications(*p.SuspendedNotif)
		p.SuspendedNotif = nil
		if h.Compact {
			h.Log("Notifications restored")
		} else {
			h.Log("Notifications restored (RestoreNotifications)")
		}
	}
}

// OpenQuickAddPopover opens an anchored quick-add popover with TextField highlights, Chips, and TimePicker (plus optional MiniCalendar).
func (p *PopupsSuite) OpenQuickAddPopover(anchor func() core.Rect, includeCalendar bool) core.PopupID {
	h := p.Host
	if h.Manager == nil {
		return 0
	}
	box := ui.NewStack(core.Vertical, 8)
	box.Padding = core.All(10)
	box.Background = h.Manager.Theme().PanelAlt
	box.Border = h.Manager.Theme().Accent
	box.BorderWidth = 1

	qf := ui.NewTextField("Созвон завтра 16:00", nil)
	qf.SetHighlights([]ui.TextHighlightSpan{{
		Start: 7, End: 13,
		Background: core.RGBA(70, 140, 255, 70), Radius: 4,
	}})
	chips := ui.NewWrap(6, 6, ui.NewChip("📅 Завтра", nil), ui.NewChip("🔔 16:00", nil))
	box.Add(qf, chips)
	if includeCalendar {
		cal := ui.NewMiniCalendar(time.Now(), func(day ui.CalendarDate) {
			h.Log("MiniCalendar: %04d-%02d-%02d", day.Year, day.Month, day.Day)
		})
		box.Add(cal)
	}
	tp := ui.NewTimePicker(16, 0, func(hr, min int) {
		if h.Compact {
			h.Log("TimePicker: %02d:%02d", hr, min)
		}
	})
	box.Add(tp)

	pid := h.Manager.OpenAnchoredPopover(box, core.PopoverOptions{
		Anchor:                anchor,
		PreferredSide:         core.PopoverSideBottom,
		Offset:                6,
		DismissOnOutsideClick: true,
		AutoFocus:             true,
	})
	h.Sync()
	return pid
}

// InspectAccessibility captures an AccessibilitySnapshot, increments slider if non-nil, and updates A11ySummary.
func (p *PopupsSuite) InspectAccessibility(slider *ui.Slider) string {
	h := p.Host
	if h.Manager == nil {
		return ""
	}
	tree := h.Manager.AccessibilitySnapshot()
	roles := make(map[core.AccessibleRole]int)
	for _, node := range tree.Nodes {
		roles[node.Role]++
	}
	acted := false
	if slider != nil {
		acted = h.Manager.PerformAccessibilityAction(slider.UIState().AccessibilityID(), core.AccessibilityIncrement, "")
	}
	var summary string
	if h.Compact {
		summary = fmt.Sprintf("A11y: roots=%d nodes=%d focused=%d | btn=%d field=%d slider=%d | inc=%v",
			len(tree.Roots), len(tree.Nodes), tree.Focused,
			roles[core.RoleButton], roles[core.RoleTextField], roles[core.RoleSlider], acted)
	} else {
		summary = h.Trf(
			"popup.a11y_fmt",
			len(tree.Roots), len(tree.Nodes), tree.Focused,
			roles[core.RoleButton], roles[core.RoleTextField], roles[core.RoleSlider], roles[core.RoleMenu], acted,
		)
	}
	if p.A11ySummary != nil {
		p.A11ySummary.SetText(summary)
	}
	h.Log("%s", summary)
	return summary
}
