package demokit

import (
	"fmt"
	"strconv"

	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (c *ControlsSuite) initBasicControls() {
	h := c.Host

	c.CounterRow = ui.NewStack(core.Horizontal, 8)
	c.CounterRow.Align = core.AlignCenter
	c.BtnCounter = ui.NewButton("", func() {
		c.ClickCount++
		c.UpdateCounterLabels()
		if c.ProgressBar != nil {
			if !c.ProgressBar.Indeterminate {
				c.ProgressBar.SetValue(float32(c.ClickCount%20) / 20.0)
			} else {
				c.ProgressBar.StepPhase(0.1)
			}
		}
		if c.Shell != nil && c.Shell.Tabs != nil {
			c.Shell.Tabs.SetDirty("controls", c.ClickCount%2 == 1)
		}
		h.Haptic(HapticLight)
		h.Log("Button click #%d", c.ClickCount)
	})
	c.BtnCounter.SetIcon(c.iconAt(0))
	if h.Compact {
		c.BtnCounter.SetMinimumSize(core.Vec2{})
	} else {
		c.BtnCounter.SetTooltipKey("ctrl.tip_counter")
	}
	c.BtnCounter.UIState().SetFlex(1)
	c.BtnCounter.SetOnLocaleChange(func(_ *core.LanguageManager) { c.UpdateCounterLabels() })

	c.StatusBadge = ui.NewBadge("")
	if !h.Compact {
		c.StatusBadge.SetTooltipKey("ctrl.tip_badge")
	}
	c.StatusBadge.SetOnLocaleChange(func(_ *core.LanguageManager) { c.UpdateCounterLabels() })

	if h.Compact {
		c.CompactBtn = ui.NewCompactButton("Compact", func() {
			c.ClickCount += 5
			c.UpdateCounterLabels()
			h.Haptic(HapticSelection)
			h.Log("CompactButton +5 -> %d", c.ClickCount)
		})
		c.CompactBtn.SetTextKey("ctrl.compact_btn")
		c.CounterRow.Add(c.BtnCounter, c.CompactBtn, c.StatusBadge)
	} else {
		c.CounterRow.Add(c.BtnCounter, c.StatusBadge)
	}

	c.SpinBox = ui.NewSpinBox("", 0, 100, 35, 5, func(val float32) {
		if c.SliderStep != nil && c.SliderStep.Value != val {
			c.SliderStep.SetValue(val)
		}
		if c.ProgressBar != nil {
			c.ProgressBar.SetValue(val / 100.0)
		}
		h.Haptic(HapticSelection)
		if h.Compact {
			h.Log("SpinBox: %.0f%%", val)
		} else {
			h.Log("SpinBox value: %.0f%%", val)
		}
	})
	c.SpinBox.Suffix = "%"
	c.SpinBox.SetTextKey("ctrl.spinbox")
	if !h.Compact {
		c.SpinBox.SetTooltipKey("ctrl.tip_spinbox")
	}

	c.SegmentedCtrl = ui.NewSegmentedControl([]ui.RadioOption{
		{ID: "contain", Label: "Contain", Icon: c.iconAt(0)},
		{ID: "cover", Label: "Cover", Icon: c.iconAt(1)},
		{ID: "stretch", Label: "Stretch", Icon: c.iconAt(2)},
	}, "contain", func(id string) {
		if c.RadioGroup != nil && c.RadioGroup.SelectedID != id {
			c.RadioGroup.SetSelected(id)
		}
		c.ApplyImageFit(id)
	})
	if !h.Compact {
		c.SegmentedCtrl.SetTooltipKey("ctrl.tip_segmented")
	}

	c.LabeledSep = ui.NewLabeledSeparator("")
	c.LabeledSep.SetTextKey("ctrl.sep_geometry")

	var pxLabels [21]string
	for i := range pxLabels {
		pxLabels[i] = fmt.Sprintf("%d px", i)
	}
	initRadius := float32(6)
	if h.Compact {
		initRadius = 10
	}
	c.RadiusSlider = ui.NewSlider("", 0, 20, initRadius, 1, func(val float32) {
		if c.Shell != nil {
			c.Shell.SetCornerRadius(val)
		}
	})
	if h.Compact {
		c.RadiusSlider.SetMinimumSize(core.Vec2{})
	}
	c.RadiusSlider.SetTextKey("ctrl.slider_radius")
	c.RadiusSlider.FormatValue = func(v float32) string {
		idx := min(len(pxLabels)-1, max(0, int(v+0.5)))
		return pxLabels[idx]
	}

	c.AutoSizeToggle = ui.NewToggleKey("ctrl.tgl_autosize", true, func(v bool) {
		if c.Shell != nil {
			c.Shell.SetAutoSize(v)
		}
	})
	c.AutoSizeToggle.SetIcon(c.iconAt(2))

	sampleKeys := [...]string{
		"ctrl.autosize_0",
		"ctrl.autosize_1",
		"ctrl.autosize_2",
	}
	c.AutoSizeBtn = ui.NewButton("", func() {
		c.AutoTextStep = (c.AutoTextStep + 1) % len(sampleKeys)
		c.AutoSizeBtn.SetTextKey(sampleKeys[c.AutoTextStep])
		sz := c.AutoSizeBtn.SizeToText()
		c.AutoSizeLabel.SetText(h.Trf("ctrl.autosize_fmt", c.AutoTextStep+1, sz.X, sz.Y))
		c.AutoSizeLabel.SizeToText()
		if h.Compact {
			h.Log("SizeToText: %.0fx%.0f dp", sz.X, sz.Y)
		} else {
			h.Log("SizeToText(): button=%.0fx%.0f, text=%q", sz.X, sz.Y, c.AutoSizeBtn.Text)
		}
	})
	c.AutoSizeBtn.SetTextKey(sampleKeys[c.AutoTextStep])
	c.AutoSizeBtn.SetLocaleSizePolicy(core.LocaleSizeCurrent)
	if h.Compact {
		c.AutoSizeBtn.SetCornerRadius(10)
	} else {
		c.AutoSizeBtn.SetCornerRadius(8)
		c.AutoSizeBtn.SetTooltipKey("ctrl.tip_autosize_btn")
	}

	c.AutoSizeLabel = ui.NewLabelKey("ctrl.autosize_init")
	c.AutoSizeLabel.Background = h.DarkTheme.Control
	c.AutoSizeLabel.Border = h.DarkTheme.Accent
	c.AutoSizeLabel.Padding = core.Symmetric(10, 4)
	c.AutoSizeLabel.SetCornerRadius(8)
	c.AutoSizeLabel.SetLocaleSizePolicy(core.LocaleSizeCurrent)

	c.FramelessCtrlTgl = ui.NewToggleKey("ctrl.tgl_frameless", false, func(v bool) {
		if c.Shell != nil {
			c.Shell.SetFramelessControls(v)
		}
	})
	c.FramelessCtrlTgl.SetIcon(c.iconAt(3))

	c.GameNavTgl = ui.NewToggleKey("ctrl.tgl_gamenav", false, func(v bool) {
		if h.Manager != nil {
			h.Manager.SetGameNavigation(v)
		}
		if h.Compact {
			h.Log("GameNavigation = %v", v)
		} else {
			h.Log("SetGameNavigation = %v", v)
		}
	})
	c.GameNavTgl.SetIcon(c.iconAt(1))

	c.CheckBox = ui.NewCheckboxKey("ctrl.chk_enable", true, func(checked bool) {
		for _, comp := range []core.Component{
			c.ValidField, c.SliderStep, c.SpinBox, c.SegmentedCtrl,
			c.ComboBox, c.ColorPicker, c.CompactPicker,
		} {
			if comp != nil {
				comp.UIState().SetEnabled(checked)
			}
		}
		if h.Compact {
			h.Log("Controls enabled = %v", checked)
		} else {
			h.Log("Form controls enabled: %v", checked)
		}
	})
	c.CheckBox.SetIcon(c.iconAt(2))

	c.IndeterminateTgl = ui.NewToggleKey("ctrl.tgl_indeterminate", false, func(v bool) {
		c.CheckBox.SetIndeterminate(v)
		if c.ProgressBar != nil {
			c.ProgressBar.SetIndeterminate(v)
		}
		if c.OnIndeterminateChanged != nil {
			c.OnIndeterminateChanged(v)
		}
		if !h.Compact {
			h.Log("Indeterminate mode: %v", v)
		}
	})

	radioOpts := []ui.RadioOption{
		{ID: "contain", Label: "ImageFit: ImageContain", Icon: c.iconAt(0)},
		{ID: "cover", Label: "ImageFit: ImageCover", Icon: c.iconAt(1)},
		{ID: "stretch", Label: "ImageFit: ImageStretch", Icon: c.iconAt(2)},
	}
	if h.Compact {
		radioOpts = []ui.RadioOption{
			{ID: "contain", Label: "ImageFit: Contain", Icon: c.iconAt(0)},
			{ID: "cover", Label: "ImageFit: Cover", Icon: c.iconAt(1)},
			{ID: "stretch", Label: "ImageFit: Stretch", Icon: c.iconAt(2)},
		}
	}
	c.RadioGroup = ui.NewRadioGroup(radioOpts, "contain", func(id string) {
		if c.SegmentedCtrl != nil && c.SegmentedCtrl.SelectedID != id {
			c.SegmentedCtrl.SetSelected(id)
		}
		c.ApplyImageFit(id)
	})

	optCount := 16
	baseScale := 1.0
	if h.Compact {
		optCount = 12
		baseScale = 0.875
	}
	comboOpts := make([]ui.RadioOption, optCount)
	for i := range comboOpts {
		scale := baseScale + float64(i)*0.125
		label := fmt.Sprintf("Option #%02d — DisplayScale %.3fx", i+1, scale)
		if h.Compact {
			label = fmt.Sprintf("Opt #%02d — Scale %.3fx", i+1, scale)
		}
		comboOpts[i] = ui.RadioOption{
			ID:    fmt.Sprintf("%.3f", scale),
			Label: label,
			Icon:  c.iconAt(i % max(1, len(h.Icons))),
		}
	}
	initScale := float32(1)
	if h.Manager != nil {
		initScale = h.Manager.DisplayScale()
	}
	c.ComboBox = ui.NewComboBox(comboOpts, fmt.Sprintf("%.3f", initScale), func(id string) {
		if val, err := strconv.ParseFloat(id, 32); err == nil && c.Shell != nil {
			c.Shell.SetDisplayScale(float32(val))
		}
	})
	if !h.Compact {
		c.ComboBox.SetTooltipKey("ctrl.tip_combo")
	}
	c.ComboBox.SetOnLocaleChange(func(lm *core.LanguageManager) {
		for i := range c.ComboBox.Options {
			scale := baseScale + float64(i)*0.125
			c.ComboBox.Options[i].Label = lm.Trf("ctrl.combo_opt_fmt", i+1, scale)
		}
	})

	var pctLabels [21]string
	for i := 0; i <= 20; i++ {
		pctLabels[i] = fmt.Sprintf("%d%%", i*5)
	}
	c.SliderStep = ui.NewSlider("", 0, 100, 35, 5, func(val float32) {
		if c.SpinBox != nil && c.SpinBox.Value != val {
			c.SpinBox.SetValue(val)
		}
		if c.ProgressBar != nil {
			c.ProgressBar.SetValue(val / 100.0)
		}
	})
	if h.Compact {
		c.SliderStep.SetMinimumSize(core.Vec2{})
	}
	c.SliderStep.SetTextKey("ctrl.slider_step")
	c.SliderStep.FormatValue = func(v float32) string {
		return pctLabels[min(20, max(0, int(v/5+0.5)))]
	}

	var radLabels [64]string
	for i := range radLabels {
		radLabels[i] = fmt.Sprintf("%.2f rad", float64(i)*0.1)
	}
	c.SliderCont = ui.NewSlider("", 0, 6.28318, 0.8, 0.1, func(val float32) {
		if c.CanvasWidget != nil {
			c.CanvasWidget.SetPhase(val)
			if h.Manager != nil {
				h.Manager.InvalidatePaint()
			}
		}
	})
	if h.Compact {
		c.SliderCont.SetMinimumSize(core.Vec2{})
	}
	c.SliderCont.SetTextKey("ctrl.slider_wave")
	c.SliderCont.FormatValue = func(v float32) string {
		return radLabels[min(len(radLabels)-1, max(0, int(v*10+0.5)))]
	}

	c.ProgressBar = ui.NewProgressBar(0.35)
	c.ProgressBar.ShowValue = true
}

// BuildBasicControls returns the core interactive controls block.
func (c *ControlsSuite) BuildBasicControls() []core.Component {
	return []core.Component{
		c.CounterRow,
		c.SpinBox,
		c.SegmentedCtrl,
		c.LabeledSep,
		c.RadiusSlider,
		c.AutoSizeToggle,
		c.AutoSizeBtn,
		c.AutoSizeLabel,
		c.FramelessCtrlTgl,
		c.GameNavTgl,
		c.CheckBox,
		c.IndeterminateTgl,
		c.RadioGroup,
		c.ComboBox,
		c.SliderStep,
		c.SliderCont,
		c.ProgressBar,
	}
}
