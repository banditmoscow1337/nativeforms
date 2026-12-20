//go:build !android

package main

import (
	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildControlsTab() core.Component {
	cs := demokit.NewControlsSuite(d.host, d.shell)
	d.controlsSuite = cs
	d.bindControlsSuiteFields(cs)

	cs.OnIndeterminateChanged = func(v bool) {
		if d.topToolbar != nil {
			d.topToolbar.SetItemActive("indeterminate", v)
		}
	}
	cs.OnScrollTop = func() {
		if d.scrollForm != nil {
			d.scrollForm.ScrollIntoView(cs.BtnCounter)
		}
	}

	d.topToolbar = ui.NewToolbar(
		ui.ToolbarItem{
			ID:         "click",
			LabelKey:   "tb.click",
			TooltipKey: "tb.tip_click",
			Icon:       d.icons[0],
			Action: func() {
				if cs.BtnCounter != nil && cs.BtnCounter.OnClick != nil {
					cs.BtnCounter.OnClick()
				}
			},
		},
		ui.ToolbarItem{
			ID:         "indeterminate",
			LabelKey:   "tb.indeterminate",
			TooltipKey: "tb.tip_indeterminate",
			Icon:       d.icons[1],
			Toggle:     true,
			OnToggle: func(active bool) {
				if cs.CheckBox != nil {
					cs.CheckBox.SetIndeterminate(active)
				}
				if cs.ProgressBar != nil {
					cs.ProgressBar.SetIndeterminate(active)
				}
				if cs.IndeterminateTgl != nil && cs.IndeterminateTgl.Value != active {
					cs.IndeterminateTgl.SetValue(active)
				}
				d.logf("Toolbar Toggle Indeterminate = %v", active)
			},
		},
		ui.ToolbarItem{Separator: true},
		ui.ToolbarItem{
			ID:         "selftest",
			LabelKey:   "tb.selftest",
			TooltipKey: "tb.tip_selftest",
			Icon:       d.icons[2],
			Action:     d.runSelfTests,
		},
		ui.ToolbarItem{Spacer: true},
		ui.ToolbarItem{
			ID:         "lang",
			LabelKey:   "tb.lang",
			TooltipKey: "tb.tip_lang",
			Icon:       d.icons[0],
			Action:     d.toggleLanguage,
		},
		ui.ToolbarItem{
			ID:         "theme",
			LabelKey:   "tb.theme",
			TooltipKey: "tb.tip_theme",
			Icon:       d.icons[3],
			Action:     d.toggleTheme,
		},
	)

	// Left pane: toolbar + basic controls + accordion + overflow
	leftStack := ui.NewStack(core.Vertical, 8)
	leftStack.Padding = core.All(8)
	leftStack.Add(newSectionHeaderKey("ctrl.sec_left"), d.topToolbar)
	leftStack.Add(cs.BuildBasicControls()...)
	leftStack.Add(cs.Accordion)
	leftStack.Add(cs.BuildOverflowSection()...)
	leftStack.Add(ui.NewSpacer(1, 8))
	d.scrollForm = ui.NewScrollPanel(leftStack)
	d.scrollForm.UIState().SetFlex(1)

	// Right pane: color picker + forms + typography/swipe + media/canvas
	rightStack := ui.NewStack(core.Vertical, 8)
	rightStack.Padding = core.All(8)
	rightStack.Add(newSectionHeaderKey("ctrl.sec_right"))
	rightStack.Add(cs.BuildFormsSection()...)
	rightStack.Add(cs.BuildTypographyAndSwipeSection()...)
	rightStack.Add(cs.BuildMediaAndCanvasSection()...)
	rightScroll := ui.NewScrollPanel(rightStack)
	rightScroll.UIState().SetFlex(1)

	d.framelessControls = cs.FramelessTargets(d.topToolbar)
	d.roundedControls = cs.RoundedTargets(d.topToolbar)
	d.autoSizeControls = cs.AutoSizeTargets()

	d.controlsSplit = ui.NewSplitPane(core.Horizontal, d.scrollForm, rightScroll)
	d.controlsSplit.Ratio = 0.48
	d.controlsSplit.UIState().SetFlex(1)
	return d.controlsSplit
}

func (d *demoApp) bindControlsSuiteFields(cs *demokit.ControlsSuite) {
	d.btnCounter = cs.BtnCounter
	d.statusBadge = cs.StatusBadge
	d.spinBox = cs.SpinBox
	d.segmentedCtrl = cs.SegmentedCtrl
	d.labeledSep = cs.LabeledSep
	d.radiusSlider = cs.RadiusSlider
	d.autoSizeToggle = cs.AutoSizeToggle
	d.autoSizeBtn = cs.AutoSizeBtn
	d.autoSizeLabel = cs.AutoSizeLabel
	d.framelessCtrlTgl = cs.FramelessCtrlTgl
	d.toggleSwitch = cs.GameNavTgl
	d.checkBox = cs.CheckBox
	d.indeterminateTgl = cs.IndeterminateTgl
	d.radioGroup = cs.RadioGroup
	d.comboBox = cs.ComboBox
	d.sliderStep = cs.SliderStep
	d.sliderCont = cs.SliderCont
	d.progressBar = cs.ProgressBar
	d.colorPicker = cs.ColorPicker
	d.compactPicker = cs.CompactPicker
	d.autoSizeField = cs.AutoSizeField
	d.validField = cs.ValidField
	d.passwordField = cs.PasswordField
	d.readOnlyField = cs.ReadOnlyField
	d.notesArea = cs.NotesArea
	d.accordion = cs.Accordion
	d.docHyperlink = cs.DocHyperlink
	d.dynamicGrid = cs.DynamicGrid
	d.imageWidget = cs.ImageWidget
	d.overlayBadge = cs.OverlayBadge
	d.canvasWidget = cs.CanvasWidget
	d.strikeLabel = cs.StrikeLabel
	d.clampedLabel = cs.ClampedLabel
	d.swipeCard = cs.SwipeCard
	d.swipeStatus = cs.SwipeStatus
	d.overflowLabel = cs.OverflowLabel
	d.overflowBtn = cs.OverflowBtn
}
