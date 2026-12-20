package mobile

import (
	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func newSectionHeaderKey(key string) *ui.Label {
	return demokit.NewSectionHeaderKey(key)
}

func newFlexButtonKey(key string, onClick func()) *ui.Button {
	return demokit.NewFlexButtonKey(key, true, onClick)
}

func newFlexButton(label string, onClick func()) *ui.Button {
	return demokit.NewFlexButton(label, true, onClick)
}

func (d *demoApp) buildControlsTab() core.Component {
	cs := demokit.NewControlsSuite(d.host, d.shell)
	d.controlsSuite = cs
	d.bindControlsSuiteFields(cs)

	cs.OnIndeterminateChanged = func(v bool) {
		if d.topToolbar != nil {
			d.topToolbar.SetItemActive("indet", v)
		}
	}
	cs.OnScrollTop = func() {
		if d.scrollForm != nil {
			d.scrollForm.ScrollIntoView(cs.BtnCounter)
		}
	}

	stack := ui.NewStack(core.Vertical, 10)
	stack.Padding = core.All(12)

	// --- Section 1: Toolbar, MenuBar & Core Controls ---
	sec1 := newSectionHeaderKey("ctrl.sec_basic")

	d.menuBar = ui.NewMenuBar(
		ui.MenuBarItem{
			ID:    "file",
			Label: "File",
			Icon:  d.icons[0],
			Items: []core.MenuItem{
				{ID: "new-tab", Label: "New Dynamic Tab", Icon: d.icons[2], Action: d.openDynamicTab},
				{ID: "open-saf", Label: "OpenFile (SAF)", Icon: d.icons[1], Action: func() { d.runFileDialogAsync("open") }},
				{Separator: true},
				{ID: "drawer", Label: "Open Drawer", Icon: d.icons[3], Action: func() { d.drawer.Open() }},
			},
		},
		ui.MenuBarItem{
			ID:    "view",
			Label: "View",
			Items: []core.MenuItem{
				{ID: "theme", Label: "Toggle Theme", Icon: d.icons[0], Action: d.toggleTheme},
				{ID: "lang", Label: "Switch EN / RU", Icon: d.icons[2], Action: d.toggleLanguage},
				{Separator: true},
				{ID: "scale-100", Label: "Scale 1.0x", Action: func() { d.setDisplayScale(1.0) }},
				{ID: "scale-125", Label: "Scale 1.25x", Action: func() { d.setDisplayScale(1.25) }},
				{ID: "scale-150", Label: "Scale 1.5x", Action: func() { d.setDisplayScale(1.5) }},
			},
		},
		ui.MenuBarItem{
			ID:    "tools",
			Label: "Tools",
			Items: []core.MenuItem{
				{ID: "selftest", Label: "Run Self-Test", Icon: d.icons[2], Action: func() { d.runSelfTests() }},
				{ID: "stress", Label: "Toggle Stress", Icon: d.icons[3], Action: func() { d.setStressMode(!d.stressRunning.Load()) }},
			},
		},
	)

	d.topToolbar = ui.NewToolbar(
		ui.ToolbarItem{
			ID:       "click",
			LabelKey: "tb.click",
			Icon:     d.icons[0],
			Action: func() {
				if cs.BtnCounter != nil && cs.BtnCounter.OnClick != nil {
					cs.BtnCounter.OnClick()
				}
			},
		},
		ui.ToolbarItem{
			ID:       "indet",
			LabelKey: "tb.indet",
			Icon:     d.icons[1],
			Toggle:   true,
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
				d.logf("Indeterminate = %v", active)
			},
		},
		ui.ToolbarItem{Separator: true},
		ui.ToolbarItem{
			ID:       "test",
			LabelKey: "tb.test",
			Icon:     d.icons[2],
			Action:   func() { d.runSelfTests() },
		},
	)

	// --- Section 1..5 layout ---
	basic := cs.BuildBasicControls()
	stack.Add(sec1, d.menuBar, d.topToolbar)
	stack.Add(basic[:3]...) // CounterRow, SpinBox, SegmentedCtrl
	stack.Add(newSectionHeaderKey("ctrl.sec_style"))
	stack.Add(basic[3:]...) // LabeledSep .. ProgressBar

	stack.Add(newSectionHeaderKey("ctrl.sec_forms"))
	stack.Add(cs.BuildFormsSection()...)
	stack.Add(cs.BuildTypographyAndSwipeSection()...)

	stack.Add(newSectionHeaderKey("ctrl.sec_media"))
	stack.Add(cs.BuildMediaAndCanvasSection()...)

	stack.Add(newSectionHeaderKey("ctrl.sec_creative"))
	stack.Add(cs.BuildCreativeSection()...)
	stack.Add(cs.BuildOverflowSection()...)
	stack.Add(ui.NewSpacer(1, 16))

	d.framelessControls = cs.FramelessTargets(d.topToolbar)
	d.roundedControls = cs.RoundedTargets(d.topToolbar)
	d.autoSizeControls = cs.AutoSizeTargets()

	d.scrollForm = ui.NewScrollPanel(stack)
	d.scrollForm.UIState().SetFlex(1)
	return d.scrollForm
}

func (d *demoApp) bindControlsSuiteFields(cs *demokit.ControlsSuite) {
	d.btnCounter = cs.BtnCounter
	d.compactBtn = cs.CompactBtn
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
	d.interactiveCanvas = cs.InteractiveCanvas
	d.swatchGrid = cs.SwatchGrid
	d.layerList = cs.LayerList
	d.frameStrip = cs.FrameStrip
	d.overflowLabel = cs.OverflowLabel
	d.overflowBtn = cs.OverflowBtn
	d.strikeLabel = cs.StrikeLabel
	d.clampedLabel = cs.ClampedLabel
	d.swipeCard = cs.SwipeCard
	d.swipeStatus = cs.SwipeStatus
}
