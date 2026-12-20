package demokit

import (
	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

// Haptic kind constants matching platform/android.Haptic* values without importing platform/android.
const (
	HapticLight     int32 = 0
	HapticMedium    int32 = 1
	HapticSelection int32 = 2
)

// ControlsSuite owns the shared controls, forms, media, typography, swipe, and
// creative widgets used by both desktop and mobile demos. Layout arrangement
// (desktop SplitPane vs mobile single ScrollPanel) stays in each demo shell.
type ControlsSuite struct {
	Host  *Host
	Shell *ShellState

	ClickCount   int
	AutoTextStep int
	UsingAltImg  bool

	// Callbacks for host-specific coordination.
	OnIndeterminateChanged func(bool)
	OnScrollTop            func()

	// Basic & Style controls
	CounterRow       *ui.Panel
	BtnCounter       *ui.Button
	CompactBtn       *ui.Button
	StatusBadge      *ui.Badge
	SpinBox          *ui.SpinBox
	SegmentedCtrl    *ui.SegmentedControl
	LabeledSep       *ui.Separator
	RadiusSlider     *ui.Slider
	AutoSizeToggle   *ui.Toggle
	AutoSizeBtn      *ui.Button
	AutoSizeLabel    *ui.Label
	FramelessCtrlTgl *ui.Toggle
	GameNavTgl       *ui.Toggle
	CheckBox         *ui.Checkbox
	IndeterminateTgl *ui.Toggle
	RadioGroup       *ui.RadioGroup
	ComboBox         *ui.ComboBox
	SliderStep       *ui.Slider
	SliderCont       *ui.Slider
	ProgressBar      *ui.ProgressBar

	// Forms & ColorPickers
	ColorPicker   *ui.ColorPicker
	CompactPicker *ui.ColorPicker
	Form          *ui.Grid
	AutoSizeField *ui.TextField
	ValidField    *ui.TextField
	PasswordField *ui.TextField
	ReadOnlyField *ui.TextField
	NotesArea     *ui.TextField

	// Media, Accordion & Canvas
	Accordion         *ui.Accordion
	DocHyperlink      *ui.Hyperlink
	DynamicGrid       *ui.Grid
	ImageWidget       *ui.Image
	OverlayBadge      *ui.Label
	BtnSwapImg        *ui.Button
	BtnScrollTop      *ui.Button
	CanvasWidget      *CustomCanvasWidget
	InteractiveCanvas *ui.InteractiveCanvas

	// Creative widgets
	SwatchGrid *ui.SwatchGrid
	LayerList  *ui.LayerList
	FrameStrip *ui.FrameStrip

	// Typography, Swipe & Overflow
	StrikeLabel   *ui.Label
	ClampedLabel  *ui.Label
	SwipeCard     *ui.SwipeContainer
	SwipeStatus   *ui.Label
	OverflowLabel *ui.Label
	OverflowBtn   *ui.Button
}

// NewControlsSuite constructs and cross-wires all shared controls bound to host and shell.
func NewControlsSuite(h *Host, shell *ShellState) *ControlsSuite {
	c := &ControlsSuite{
		Host:  h,
		Shell: shell,
	}
	if !h.Compact {
		c.AutoTextStep = 1
	}

	c.initBasicControls()
	c.initFormsAndPickers()
	c.initMediaAndCanvas()
	c.initTypographyAndSwipe()
	c.initCreativeWidgets()
	c.initOverflowControls()
	return c
}

func (c *ControlsSuite) iconAt(i int) *core.ImageResource {
	if i >= 0 && i < len(c.Host.Icons) {
		return c.Host.Icons[i]
	}
	return nil
}

// UpdateCounterLabels refreshes BtnCounter and StatusBadge with the current click count.
func (c *ControlsSuite) UpdateCounterLabels() {
	if c.BtnCounter != nil {
		c.BtnCounter.SetText(c.Host.Trf("ctrl.btn_counter", c.ClickCount))
	}
	if c.StatusBadge != nil {
		c.StatusBadge.SetText(c.Host.Trf("ctrl.badge_clicks", c.ClickCount))
	}
}

// ApplyImageFit updates ImageWidget fit mode and logs the change.
func (c *ControlsSuite) ApplyImageFit(id string) {
	if c.ImageWidget == nil {
		return
	}
	switch id {
	case "contain":
		c.ImageWidget.SetFit(ui.ImageContain)
	case "cover":
		c.ImageWidget.SetFit(ui.ImageCover)
	case "stretch":
		c.ImageWidget.SetFit(ui.ImageStretch)
	}
	if c.Host.Compact {
		c.Host.Log("ImageFit -> %s", id)
	} else {
		c.Host.Log("Image.SetFit(%s)", id)
	}
}

// FramelessTargets returns all controls affected by SetFramelessControls, plus optional host extras (e.g. topToolbar).
func (c *ControlsSuite) FramelessTargets(extra ...core.Component) []core.Component {
	out := make([]core.Component, 0, len(extra)+28)
	out = append(out, extra...)
	out = append(out, c.BtnCounter)
	if c.CompactBtn != nil {
		out = append(out, c.CompactBtn)
	}
	out = append(out,
		c.StatusBadge, c.SpinBox, c.SegmentedCtrl, c.RadiusSlider,
		c.AutoSizeToggle, c.AutoSizeBtn, c.AutoSizeLabel, c.GameNavTgl,
		c.CheckBox, c.IndeterminateTgl, c.RadioGroup, c.ComboBox,
		c.SliderStep, c.SliderCont, c.ProgressBar,
	)
	if !c.Host.Compact {
		out = append(out, c.OverflowBtn)
	}
	out = append(out,
		c.ColorPicker, c.CompactPicker, c.AutoSizeField, c.ValidField,
		c.PasswordField, c.ReadOnlyField, c.NotesArea, c.CanvasWidget,
	)
	return out
}

// RoundedTargets returns all controls affected by SetCornerRadius, plus optional host extras (e.g. topToolbar).
func (c *ControlsSuite) RoundedTargets(extra ...core.Component) []core.Component {
	out := make([]core.Component, 0, len(extra)+32)
	out = append(out, extra...)
	out = append(out, c.BtnSwapImg, c.BtnScrollTop, c.OverflowBtn, c.BtnCounter)
	if c.CompactBtn != nil {
		out = append(out, c.CompactBtn)
	}
	out = append(out,
		c.SpinBox, c.SegmentedCtrl, c.RadiusSlider, c.AutoSizeToggle,
		c.AutoSizeBtn, c.AutoSizeLabel, c.FramelessCtrlTgl, c.GameNavTgl,
		c.CheckBox, c.IndeterminateTgl, c.RadioGroup, c.ComboBox,
		c.SliderStep, c.SliderCont, c.ProgressBar, c.ColorPicker,
		c.CompactPicker, c.AutoSizeField, c.ValidField, c.PasswordField,
		c.ReadOnlyField, c.NotesArea, c.CanvasWidget,
	)
	return out
}

// AutoSizeTargets returns all controls affected by SetAutoSize.
func (c *ControlsSuite) AutoSizeTargets() []core.Component {
	return []core.Component{
		c.AutoSizeBtn,
		c.AutoSizeLabel,
		c.AutoSizeField,
		c.StatusBadge,
	}
}
