package mobile

import (
	"fmt"
	"strconv"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/banditmoscow1337/nativeforms/platform/android"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func newSectionHeaderKey(key string) *ui.Label {
	lbl := ui.NewLabelKey(key)
	lbl.Font = font.Spec{Size: 15, Weight: 700}
	lbl.Wrap = true
	return lbl
}

func newFlexButtonKey(key string, onClick func()) *ui.Button {
	btn := ui.NewCompactButton(key, onClick)
	btn.SetTextKey(key)
	btn.UIState().SetFlex(1)
	return btn
}

func newFlexButton(label string, onClick func()) *ui.Button {
	btn := ui.NewCompactButton(label, onClick)
	btn.UIState().SetFlex(1)
	return btn
}

func (d *demoApp) updateCounterLabels() {
	if d.btnCounter != nil {
		d.btnCounter.SetText(d.trf("ctrl.btn_counter", d.clickCount))
	}
	if d.statusBadge != nil {
		d.statusBadge.SetText(d.trf("ctrl.badge_clicks", d.clickCount))
	}
}

func (d *demoApp) buildControlsTab() core.Component {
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
				if d.btnCounter != nil && d.btnCounter.OnClick != nil {
					d.btnCounter.OnClick()
				}
			},
		},
		ui.ToolbarItem{
			ID:       "indet",
			LabelKey: "tb.indet",
			Icon:     d.icons[1],
			Toggle:   true,
			OnToggle: func(active bool) {
				if d.checkBox != nil {
					d.checkBox.SetIndeterminate(active)
				}
				if d.progressBar != nil {
					d.progressBar.SetIndeterminate(active)
				}
				if d.indeterminateTgl != nil && d.indeterminateTgl.Value != active {
					d.indeterminateTgl.SetValue(active)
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

	counterRow := ui.NewStack(core.Horizontal, 8)
	counterRow.Align = core.AlignCenter
	d.btnCounter = ui.NewButton("", func() {
		d.clickCount++
		d.updateCounterLabels()
		if !d.progressBar.Indeterminate {
			d.progressBar.SetValue(float32(d.clickCount%20) / 20.0)
		} else {
			d.progressBar.StepPhase(0.1)
		}
		d.tabs.SetDirty("controls", d.clickCount%2 == 1)
		d.haptic(android.HapticLight)
		d.logf("Button click #%d", d.clickCount)
	})
	d.btnCounter.SetIcon(d.icons[0])
	d.btnCounter.SetMinimumSize(core.Vec2{})
	d.btnCounter.UIState().SetFlex(1)
	d.btnCounter.SetOnLocaleChange(func(_ *core.LanguageManager) { d.updateCounterLabels() })

	d.compactBtn = ui.NewCompactButton("Compact", func() {
		d.clickCount += 5
		d.updateCounterLabels()
		d.haptic(android.HapticSelection)
		d.logf("CompactButton +5 -> %d", d.clickCount)
	})
	d.compactBtn.SetTextKey("ctrl.compact_btn")

	d.statusBadge = ui.NewBadge("")
	d.statusBadge.SetOnLocaleChange(func(_ *core.LanguageManager) { d.updateCounterLabels() })
	counterRow.Add(d.btnCounter, d.compactBtn, d.statusBadge)

	d.spinBox = ui.NewSpinBox("", 0, 100, 35, 5, func(val float32) {
		if d.sliderStep != nil && d.sliderStep.Value != val {
			d.sliderStep.SetValue(val)
		}
		d.progressBar.SetValue(val / 100.0)
		d.haptic(android.HapticSelection)
		d.logf("SpinBox: %.0f%%", val)
	})
	d.spinBox.Suffix = "%"
	d.spinBox.SetTextKey("ctrl.spinbox")

	d.segmentedCtrl = ui.NewSegmentedControl([]ui.RadioOption{
		{ID: "contain", Label: "Contain", Icon: d.icons[0]},
		{ID: "cover", Label: "Cover", Icon: d.icons[1]},
		{ID: "stretch", Label: "Stretch", Icon: d.icons[2]},
	}, "contain", func(id string) {
		if d.radioGroup != nil && d.radioGroup.SelectedID != id {
			d.radioGroup.SetSelected(id)
		}
		d.applyImageFit(id)
	})

	// --- Section 2: Geometry, AutoSize & States ---
	sec2 := newSectionHeaderKey("ctrl.sec_style")
	d.labeledSep = ui.NewLabeledSeparator("")
	d.labeledSep.SetTextKey("ctrl.sep_geometry")

	var pxLabels [21]string
	for i := range pxLabels {
		pxLabels[i] = fmt.Sprintf("%d px", i)
	}
	d.radiusSlider = ui.NewSlider("", 0, 20, 10, 1, func(val float32) {
		d.setControlsCornerRadius(val)
	})
	d.radiusSlider.SetMinimumSize(core.Vec2{})
	d.radiusSlider.SetTextKey("ctrl.slider_radius")
	d.radiusSlider.FormatValue = func(v float32) string {
		return pxLabels[min(len(pxLabels)-1, max(0, int(v+0.5)))]
	}

	d.autoSizeToggle = ui.NewToggleKey("ctrl.tgl_autosize", true, func(v bool) {
		d.setControlsAutoSize(v)
	})
	d.autoSizeToggle.SetIcon(d.icons[2])

	sampleKeys := [...]string{"ctrl.autosize_0", "ctrl.autosize_1", "ctrl.autosize_2"}
	d.autoSizeBtn = ui.NewButton("", func() {
		d.autoTextStep = (d.autoTextStep + 1) % len(sampleKeys)
		d.autoSizeBtn.SetTextKey(sampleKeys[d.autoTextStep])
		sz := d.autoSizeBtn.SizeToText()
		d.autoSizeLabel.SetText(d.trf("ctrl.autosize_fmt", d.autoTextStep+1, sz.X, sz.Y))
		d.autoSizeLabel.SizeToText()
		d.logf("SizeToText: %.0fx%.0f dp", sz.X, sz.Y)
	})
	d.autoSizeBtn.SetTextKey(sampleKeys[0])
	d.autoSizeBtn.SetLocaleSizePolicy(core.LocaleSizeCurrent)
	d.autoSizeBtn.SetCornerRadius(10)

	d.autoSizeLabel = ui.NewLabelKey("ctrl.autosize_init")
	d.autoSizeLabel.Background = d.darkTheme.Control
	d.autoSizeLabel.Border = d.darkTheme.Accent
	d.autoSizeLabel.Padding = core.Symmetric(10, 4)
	d.autoSizeLabel.SetCornerRadius(8)
	d.autoSizeLabel.SetLocaleSizePolicy(core.LocaleSizeCurrent)

	d.framelessCtrlTgl = ui.NewToggleKey("ctrl.tgl_frameless", false, func(v bool) {
		d.setFramelessControls(v)
	})
	d.framelessCtrlTgl.SetIcon(d.icons[3])

	d.toggleSwitch = ui.NewToggleKey("ctrl.tgl_gamenav", false, func(v bool) {
		d.manager.SetGameNavigation(v)
		d.logf("GameNavigation = %v", v)
	})
	d.toggleSwitch.SetIcon(d.icons[1])

	d.checkBox = ui.NewCheckboxKey("ctrl.chk_enable", true, func(checked bool) {
		for _, comp := range []core.Component{
			d.validField, d.sliderStep, d.spinBox, d.segmentedCtrl,
			d.comboBox, d.colorPicker, d.compactPicker,
		} {
			if comp != nil {
				comp.UIState().SetEnabled(checked)
			}
		}
		d.logf("Controls enabled = %v", checked)
	})
	d.checkBox.SetIcon(d.icons[2])

	d.indeterminateTgl = ui.NewToggleKey("ctrl.tgl_indet", false, func(v bool) {
		d.checkBox.SetIndeterminate(v)
		d.progressBar.SetIndeterminate(v)
		if d.topToolbar != nil {
			d.topToolbar.SetItemActive("indet", v)
		}
	})

	d.radioGroup = ui.NewRadioGroup([]ui.RadioOption{
		{ID: "contain", Label: "ImageFit: Contain", Icon: d.icons[0]},
		{ID: "cover", Label: "ImageFit: Cover", Icon: d.icons[1]},
		{ID: "stretch", Label: "ImageFit: Stretch", Icon: d.icons[2]},
	}, "contain", func(id string) {
		if d.segmentedCtrl != nil && d.segmentedCtrl.SelectedID != id {
			d.segmentedCtrl.SetSelected(id)
		}
		d.applyImageFit(id)
	})

	comboOpts := make([]ui.RadioOption, 12)
	for i := range comboOpts {
		scale := 0.875 + float64(i)*0.125
		comboOpts[i] = ui.RadioOption{
			ID:    fmt.Sprintf("%.3f", scale),
			Label: fmt.Sprintf("Opt #%02d — Scale %.3fx", i+1, scale),
			Icon:  d.icons[i%len(d.icons)],
		}
	}
	d.comboBox = ui.NewComboBox(comboOpts, fmt.Sprintf("%.3f", d.manager.DisplayScale()), func(id string) {
		if val, err := strconv.ParseFloat(id, 32); err == nil {
			d.setDisplayScale(float32(val))
		}
	})
	d.comboBox.SetOnLocaleChange(func(lm *core.LanguageManager) {
		for i := range d.comboBox.Options {
			scale := 0.875 + float64(i)*0.125
			d.comboBox.Options[i].Label = lm.Trf("ctrl.combo_opt_fmt", i+1, scale)
		}
	})

	var pctLabels [21]string
	for i := 0; i <= 20; i++ {
		pctLabels[i] = fmt.Sprintf("%d%%", i*5)
	}
	d.sliderStep = ui.NewSlider("", 0, 100, 35, 5, func(val float32) {
		if d.spinBox != nil && d.spinBox.Value != val {
			d.spinBox.SetValue(val)
		}
		d.progressBar.SetValue(val / 100.0)
	})
	d.sliderStep.SetMinimumSize(core.Vec2{})
	d.sliderStep.SetTextKey("ctrl.slider_step")
	d.sliderStep.FormatValue = func(v float32) string {
		return pctLabels[min(20, max(0, int(v/5+0.5)))]
	}

	var radLabels [64]string
	for i := range radLabels {
		radLabels[i] = fmt.Sprintf("%.2f rad", float64(i)*0.1)
	}
	d.sliderCont = ui.NewSlider("", 0, 6.28318, 0.8, 0.1, func(val float32) {
		if d.canvasWidget != nil {
			d.canvasWidget.phase = val
			d.manager.InvalidatePaint()
		}
	})
	d.sliderCont.SetMinimumSize(core.Vec2{})
	d.sliderCont.SetTextKey("ctrl.slider_wave")
	d.sliderCont.FormatValue = func(v float32) string {
		return radLabels[min(len(radLabels)-1, max(0, int(v*10+0.5)))]
	}

	d.progressBar = ui.NewProgressBar(0.35)
	d.progressBar.ShowValue = true

	// --- Section 3: ColorPicker, Forms & Text Inputs ---
	sec3 := newSectionHeaderKey("ctrl.sec_forms")

	d.colorPicker = ui.NewColorPicker("", d.darkTheme.Accent, func(c core.Color) {
		d.applyPickedAccentColor(c)
	})
	d.colorPicker.SetTextKey("ctrl.colorpicker")
	d.colorPicker.SetCornerRadius(10)

	d.compactPicker = ui.NewCompactColorPicker("", core.RGBA(52, 120, 226, 255), func(c core.Color) {
		if d.autoSizeLabel != nil {
			d.autoSizeLabel.Background = c.WithAlpha(0.45)
			d.manager.InvalidatePaint()
		}
		d.logf("CompactColorPicker: %s", c.HexAlpha())
	})
	d.compactPicker.SetTextKey("ctrl.compact_picker")
	d.compactPicker.SetCornerRadius(8)

	form := ui.NewLocalizedForm()
	d.autoSizeField = ui.NewTextField("", func(s string) {
		d.logf("AutoField (%d): %q", len(s), s)
	})
	d.autoSizeField.SetTextKey("ctrl.val_autofield")
	d.autoSizeField.SetPlaceholderKey("ctrl.ph_autofield")
	d.autoSizeField.SetAutoSize(true)

	d.validField = ui.NewTextField("12345", func(s string) {
		d.logf("Digits: %q", s)
	})
	d.validField.SetPlaceholderKey("ctrl.ph_digits")
	d.validField.Validate = func(next string) bool {
		for _, r := range next {
			if r < '0' || r > '9' {
				return false
			}
		}
		return true
	}
	d.validField.OnSubmit = func(s string) {
		d.manager.Notifyf("Submitted: %s", s)
	}

	d.passwordField = ui.NewTextField("secret2026", nil)
	d.passwordField.Password = true
	d.passwordField.SetPlaceholderKey("ctrl.ph_password")

	d.readOnlyField = ui.NewTextField("", nil)
	d.readOnlyField.ReadOnly = true
	d.readOnlyField.SetTextKey("ctrl.val_readonly")

	form.AddLocalizedRow("ctrl.lbl_autofield", d.autoSizeField)
	lblDigits := form.AddLocalizedRow("ctrl.lbl_digits", d.validField)
	form.AddLocalizedRow("ctrl.lbl_password", d.passwordField)
	form.AddLocalizedRow("ctrl.lbl_readonly", d.readOnlyField)

	d.validField.UIState().SetAccessibility(core.AccessibilityInfo{
		Role:       core.RoleTextField,
		LabelledBy: lblDigits,
	})

	d.notesArea = ui.NewTextArea("", func(_ string) {
		d.tabs.SetDirty("controls", true)
	})
	d.notesArea.SetTextKey("ctrl.val_notes")
	d.notesArea.Editor().Limit = 64
	d.notesArea.UIState().SetPreferredSize(core.Vec2{X: 300, Y: 96})

	// --- Section 4: Accordion, Image, Grid & Canvas ---
	sec4 := newSectionHeaderKey("ctrl.sec_media")

	accBody1 := ui.NewStack(core.Vertical, 6)
	accLbl1 := ui.NewLabelKey("ctrl.acc_1_body")
	accLbl1.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
	d.docHyperlink = ui.NewHyperlink("", "https://github.com/banditmoscow1337/nativeforms", func(url string) {
		d.manager.Notifyf("Link: %s", url)
		d.logf("Hyperlink: %s", url)
	})
	d.docHyperlink.SetTextKey("ctrl.acc_link")
	accBody1.Add(accLbl1, d.docHyperlink)

	accBody2 := ui.NewLabelKey("ctrl.acc_2_body")
	accBody2.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)

	accSec1 := ui.NewCollapsible("", accBody1, true, nil)
	accSec1.SetTextKey("ctrl.acc_1_title")
	accSec1.Icon = d.icons[0]
	accSec2 := ui.NewCollapsible("", accBody2, false, nil)
	accSec2.SetTextKey("ctrl.acc_2_title")
	accSec2.Icon = d.icons[1]
	d.accordion = ui.NewAccordion(true, accSec1, accSec2)

	d.dynamicGrid = ui.NewGrid(
		ui.Track{Mode: ui.TrackFixed, Value: 136},
		ui.Track{Mode: ui.TrackStar, Value: 1},
	)
	d.dynamicGrid.ColumnGap = 8
	d.dynamicGrid.RowGap = 6

	overlayContainer := ui.NewPanel(core.Overlay)
	overlayContainer.UIState().SetPreferredSize(core.Vec2{X: 136, Y: 88})
	overlayContainer.Border = d.darkTheme.Border
	overlayContainer.BorderWidth = 1
	overlayContainer.CornerRadius = 8

	d.imageWidget = ui.NewImage(d.bannerImg)
	d.imageWidget.UIState().SetAnchor(core.AnchorFill)

	d.overlayBadge = ui.NewLabel("OVERLAY")
	d.overlayBadge.Font = font.Spec{Size: 11, Weight: 700}
	d.overlayBadge.Background = d.darkTheme.Accent.WithAlpha(0.85)
	d.overlayBadge.Color = core.RGBA(15, 18, 24, 255)
	d.overlayBadge.Padding = core.Symmetric(6, 2)
	d.overlayBadge.SetCornerRadius(4)
	d.overlayBadge.UIState().SetAnchor(core.AnchorBottomRight)
	d.overlayBadge.UIState().SetOffset(core.Vec2{X: -4, Y: -4})
	overlayContainer.Add(d.imageWidget, d.overlayBadge)

	imgActions := ui.NewStack(core.Vertical, 6)
	btnSwapImg := ui.NewButton("", func() {
		d.usingAltImg = !d.usingAltImg
		if d.usingAltImg {
			if replaced, err := d.bannerImg.Replace(d.altBanner); err == nil {
				d.bannerImg = replaced
				d.imageWidget.SetImage(replaced)
			}
			d.imageWidget.SetFilter(core.FilterNearest)
			d.imageWidget.SetTint(core.RGBA(225, 255, 225, 255))
		} else {
			d.imageWidget.SetFilter(core.FilterBilinear)
			d.imageWidget.SetTint(core.RGBA(255, 255, 255, 255))
		}
		d.logf("ImageResource swapped (v=%d)", d.bannerImg.Version())
	})
	btnSwapImg.SetTextKey("ctrl.btn_swap_img")

	btnScrollTop := ui.NewButton("", func() {
		d.scrollForm.ScrollIntoView(d.btnCounter)
	})
	btnScrollTop.SetTextKey("ctrl.btn_scroll_top")
	imgActions.Add(btnSwapImg, btnScrollTop)

	d.dynamicGrid.AddAt(overlayContainer, 0, 0, 1, 1)
	d.dynamicGrid.AddAt(imgActions, 0, 1, 1, 1)

	d.canvasWidget = newCustomCanvasWidget(d.icons[1])
	d.canvasWidget.SetCornerRadius(10)

	// InteractiveCanvas widget
	var tapPt core.Vec2
	hasTap := false
	d.interactiveCanvas = ui.NewInteractiveCanvas(func(canvas *core.Canvas, bounds core.Rect) {
		canvas.RoundedRect(bounds, 10, canvas.Theme().PanelAlt)
		canvas.RoundedBorder(bounds, 10, 1, canvas.Theme().Border)
		canvas.Text("InteractiveCanvas — tap or drag here", bounds.Inset(core.All(8)), 13, core.TextLeft, canvas.Theme().MutedText)
		if hasTap {
			dot := core.Rect{X: tapPt.X - 8, Y: tapPt.Y - 8, W: 16, H: 16}
			canvas.RoundedRect(dot, 8, canvas.Theme().Accent)
		}
	})
	d.interactiveCanvas.SetPreferredSize(core.Vec2{X: 300, Y: 72})
	d.interactiveCanvas.OnPointerDown = func(e core.Event, _ core.Vec2) bool {
		tapPt = core.Vec2{X: e.X, Y: e.Y}
		hasTap = true
		d.interactiveCanvas.InvalidatePaint()
		return true
	}
	d.interactiveCanvas.OnPointerMove = func(e core.Event, _ core.Vec2) bool {
		if hasTap {
			tapPt = core.Vec2{X: e.X, Y: e.Y}
			d.interactiveCanvas.InvalidatePaint()
			return true
		}
		return false
	}

	// --- Section 5: Creative Widgets (SwatchGrid, LayerList, FrameStrip) ---
	sec5 := newSectionHeaderKey("ctrl.sec_creative")

	d.swatchGrid = ui.NewSwatchGrid(swatchDemoColors(), d.darkTheme.Accent, func(idx int, c core.Color) {
		d.applyPickedAccentColor(c)
		d.logf("SwatchGrid #%d -> %s", idx, c.HexAlpha())
	})
	d.swatchGrid.Columns = 8
	d.swatchGrid.CellSize = 30

	layerItems := []ui.LayerItem{
		{ID: "bg", Name: "Background Sky", Meta: "100% · Normal", Visible: true, Opacity: 1.0, Thumbnail: d.bannerImg},
		{ID: "fg", Name: "Hero Sprite", Meta: "90% · Overlay", Visible: true, Locked: false, Opacity: 0.9, Thumbnail: d.icons[0]},
		{ID: "fx", Name: "Glow FX Layer", Meta: "65% · Additive", Visible: true, Locked: true, Opacity: 0.65, Thumbnail: d.icons[2]},
	}
	d.layerList = ui.NewLayerList(func(idx int) {
		d.logf("LayerList selected #%d", idx)
	})
	d.layerList.OnToggleVis = func(idx int) {
		layerItems[idx].Visible = !layerItems[idx].Visible
		d.layerList.SetItems(layerItems, d.layerList.SelectedIndex)
		d.logf("Layer %q visible=%v", layerItems[idx].Name, layerItems[idx].Visible)
	}
	d.layerList.OnToggleLock = func(idx int) {
		layerItems[idx].Locked = !layerItems[idx].Locked
		d.layerList.SetItems(layerItems, d.layerList.SelectedIndex)
		d.logf("Layer %q locked=%v", layerItems[idx].Name, layerItems[idx].Locked)
	}
	d.layerList.SetItems(layerItems, 0)
	d.layerList.SetPreferredSize(core.Vec2{X: 300, Y: 148})

	frameItems := make([]ui.FrameStripItem, 8)
	for i := range frameItems {
		frameItems[i] = ui.FrameStripItem{
			ID:        fmt.Sprintf("f-%d", i+1),
			Header:    fmt.Sprintf("%02d · 16ms", i+1),
			Title:     fmt.Sprintf("Frame %d", i+1),
			Thumbnail: d.icons[i%len(d.icons)],
		}
	}
	d.frameStrip = ui.NewFrameStrip(func(idx int) {
		d.frameStrip.PlayingIndex = idx
		d.logf("FrameStrip selected #%d", idx+1)
	})
	d.frameStrip.SetItems(frameItems, 0, 0)

	// Overflow test controls
	d.overflowLabel = ui.NewLabelKey("ctrl.overflow_lbl")
	d.overflowLabel.Font = font.Spec{Size: 18, Weight: 700}
	d.overflowLabel.Ellipsis = true

	d.overflowBtn = ui.NewButton("", func() {
		d.logf("Overflow button tapped")
	})
	d.overflowBtn.SetTextKey("ctrl.overflow_btn")
	d.overflowBtn.Font = font.Spec{Size: 18, Weight: 600}

	stack.Add(
		sec1,
		d.menuBar,
		d.topToolbar,
		counterRow,
		d.spinBox,
		d.segmentedCtrl,
		sec2,
		d.labeledSep,
		d.radiusSlider,
		d.autoSizeToggle,
		d.autoSizeBtn,
		d.autoSizeLabel,
		d.framelessCtrlTgl,
		d.toggleSwitch,
		d.checkBox,
		d.indeterminateTgl,
		d.radioGroup,
		d.comboBox,
		d.sliderStep,
		d.sliderCont,
		d.progressBar,
		sec3,
		d.colorPicker,
		d.compactPicker,
		ui.NewSeparator(),
		form,
		d.notesArea,
		sec4,
		d.accordion,
		d.dynamicGrid,
		d.canvasWidget,
		d.interactiveCanvas,
		sec5,
		d.swatchGrid,
		d.layerList,
		d.frameStrip,
		d.overflowLabel,
		d.overflowBtn,
		ui.NewSpacer(1, 16),
	)

	d.framelessControls = []core.Component{
		d.topToolbar, d.btnCounter, d.compactBtn, d.statusBadge, d.spinBox,
		d.segmentedCtrl, d.radiusSlider, d.autoSizeToggle, d.autoSizeBtn,
		d.autoSizeLabel, d.toggleSwitch, d.checkBox, d.indeterminateTgl,
		d.radioGroup, d.comboBox, d.sliderStep, d.sliderCont, d.progressBar,
		d.colorPicker, d.compactPicker, d.autoSizeField, d.validField,
		d.passwordField, d.readOnlyField, d.notesArea, d.canvasWidget,
	}
	d.roundedControls = append([]core.Component{btnSwapImg, btnScrollTop, d.overflowBtn}, d.framelessControls...)
	d.autoSizeControls = []core.Component{d.autoSizeBtn, d.autoSizeLabel, d.autoSizeField, d.statusBadge}

	d.scrollForm = ui.NewScrollPanel(stack)
	d.scrollForm.UIState().SetFlex(1)
	return d.scrollForm
}

func (d *demoApp) applyImageFit(id string) {
	if d.imageWidget == nil {
		return
	}
	switch id {
	case "contain":
		d.imageWidget.SetFit(ui.ImageContain)
	case "cover":
		d.imageWidget.SetFit(ui.ImageCover)
	case "stretch":
		d.imageWidget.SetFit(ui.ImageStretch)
	}
	d.logf("ImageFit -> %s", id)
}
