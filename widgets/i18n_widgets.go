package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// EnableLocaleWrap enables word wrapping on [Label] for [core.LocaleSizeWrapHeight].
func (w *Label) EnableLocaleWrap() {
	w.Wrap = true
	w.cachedMode = 0
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [Label].
func (w *Label) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	if w.TextKey() == "" {
		return w.MeasureTextSize()
	}
	sz := lm.MeasureKeyMax(&w.State, w.TextKey(), w.fontSpec())
	return core.Vec2{
		X: sz.X + w.Padding.Left + w.Padding.Right,
		Y: sz.Y + w.Padding.Top + w.Padding.Bottom,
	}
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [Button].
func (w *Button) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	if w.TextKey() == "" {
		return w.MeasureTextSize()
	}
	theme := w.Theme()
	sz := lm.MeasureKeyMax(&w.State, w.TextKey(), w.fontSpec())
	desired := core.Vec2{
		X: sz.X + 36 + core.IconWidth(w.Icon),
		Y: core.MaxFloat32(sz.Y+16, theme.ControlHeight),
	}
	if w.Icon != nil {
		desired.Y = core.MaxFloat32(desired.Y, core.IconSize+12)
	}
	return desired
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [Toggle].
func (w *Toggle) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	if w.TextKey() == "" {
		return w.MeasureTextSize()
	}
	theme := w.Theme()
	sz := lm.MeasureKeyMax(&w.State, w.TextKey(), font.Spec{Size: theme.FontSize})
	return core.Vec2{
		X: sz.X + 86 + core.IconWidth(w.Icon),
		Y: core.MaxFloat32(sz.Y+16, theme.ControlHeight),
	}
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [Checkbox].
func (w *Checkbox) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	if w.TextKey() == "" {
		return w.MeasureTextSize()
	}
	theme := w.Theme()
	sz := lm.MeasureKeyMax(&w.State, w.TextKey(), font.Spec{Size: theme.FontSize})
	return core.Vec2{
		X: sz.X + 34 + core.IconWidth(w.Icon),
		Y: core.MaxFloat32(sz.Y+12, theme.ControlHeight),
	}
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [Badge].
func (w *Badge) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	if w.TextKey() == "" {
		return w.MeasureTextSize()
	}
	sz := lm.MeasureKeyMax(&w.State, w.TextKey(), w.fontSpec())
	h := core.MaxFloat32(22, sz.Y+8)
	return core.Vec2{X: core.MaxFloat32(h, sz.X+16), Y: h}
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [Hyperlink].
func (w *Hyperlink) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	if w.TextKey() == "" {
		return w.MeasureTextSize()
	}
	theme := w.Theme()
	sz := lm.MeasureKeyMax(&w.State, w.TextKey(), font.Spec{Size: theme.FontSize})
	return core.Vec2{X: sz.X + 8, Y: core.MaxFloat32(sz.Y+8, theme.FontSize*1.4)}
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [SpinBox].
func (w *SpinBox) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	if w.TextKey() == "" {
		return w.MeasureTextSize()
	}
	theme := w.Theme()
	spec := font.Spec{Size: theme.FontSize}
	sz := lm.MeasureKeyMax(&w.State, w.TextKey(), spec)
	valW := w.TextWidth(w.FormattedValue(), spec)
	height := core.MaxFloat32(theme.ControlHeight, theme.FontSize*1.2+14)
	btnW := core.MinFloat32(32, core.MaxFloat32(22, height*0.8))
	return core.Vec2{X: core.MaxFloat32(120, sz.X+16+valW+btnW*2+28), Y: height}
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [Slider].
func (w *Slider) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	if w.TextKey() == "" {
		return w.MeasureTextSize()
	}
	theme := w.Theme()
	spec := font.Spec{Size: theme.FontSize}
	sz := lm.MeasureKeyMax(&w.State, w.TextKey(), spec)
	valW := w.TextWidth(w.formattedValue(), spec)
	return core.Vec2{
		X: core.MaxFloat32(120, sz.X+valW+44),
		Y: core.MaxFloat32(58, core.MaxFloat32(theme.ControlHeight+14, theme.FontSize*1.2+30)),
	}
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [ColorPicker].
func (w *ColorPicker) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	if w.TextKey() == "" {
		return w.MeasureTextSize()
	}
	spec := font.Spec{Size: w.Theme().FontSize}
	sz := lm.MeasureKeyMax(&w.State, w.TextKey(), spec)
	base := w.MeasureTextSize()
	curTitleW := w.TextWidth(w.Text, spec)
	deltaX := core.MaxFloat32(0, sz.X-curTitleW)
	return core.Vec2{X: base.X + deltaX, Y: base.Y}
}

// ApplyLocale implements [core.Localizable] for [Collapsible].
func (w *Collapsible) ApplyLocale(lm *core.LanguageManager) {
	if w.TextKey() != "" {
		w.SetTitle(lm.Tr(w.TextKey()))
	}
}

// ApplyLocale implements [core.Localizable] for [TextField].
func (w *TextField) ApplyLocale(lm *core.LanguageManager) {
	if w.TextKey() != "" {
		w.SetText(lm.Tr(w.TextKey()))
	}
	if w.PlaceholderKey() != "" {
		w.Placeholder = lm.Tr(w.PlaceholderKey())
	}
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [TextField].
func (w *TextField) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	var maxW float32
	spec := w.fontSpec()
	if w.TextKey() != "" {
		maxW = core.MaxFloat32(maxW, lm.MeasureKeyMax(&w.State, w.TextKey(), spec).X)
	}
	if w.PlaceholderKey() != "" {
		maxW = core.MaxFloat32(maxW, lm.MeasureKeyMax(&w.State, w.PlaceholderKey(), spec).X)
	}
	if maxW <= 0 {
		return w.MeasureTextSize()
	}
	return core.Vec2{
		X: core.MaxFloat32(48, maxW+24),
		Y: core.MaxFloat32(w.Theme().ControlHeight, w.lineHeight(spec)+12),
	}
}

// ApplyLocale implements [core.Localizable] for [RadioGroup].
func (w *RadioGroup) ApplyLocale(lm *core.LanguageManager) {
	translateRadioOptions(w.Options, lm)
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [RadioGroup].
func (w *RadioGroup) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	theme := w.Theme()
	spec := font.Spec{Size: theme.FontSize}
	maxOptW := float32(0)
	iconSpace := float32(0)
	if hasRadioOptionIcons(w.Options) {
		iconSpace = core.IconSize + core.IconGap
	}
	for _, opt := range w.Options {
		optW := measureRadioOptionMax(&w.State, opt, spec, lm) + 38 + iconSpace
		maxOptW = core.MaxFloat32(maxOptW, optW)
	}
	return core.Vec2{X: maxOptW, Y: float32(len(w.Options)) * theme.ControlHeight}
}

// ApplyLocale implements [core.Localizable] for [SegmentedControl].
func (w *SegmentedControl) ApplyLocale(lm *core.LanguageManager) {
	translateRadioOptions(w.Options, lm)
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [SegmentedControl].
func (w *SegmentedControl) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	theme := w.Theme()
	spec := font.Spec{Size: theme.FontSize}
	maxSegW := float32(48)
	for _, opt := range w.Options {
		optW := measureRadioOptionMax(&w.State, opt, spec, lm) + 24 + core.IconWidth(opt.Icon)
		maxSegW = core.MaxFloat32(maxSegW, optW)
	}
	totalW := float32(8) + maxSegW*float32(len(w.Options))
	return core.Vec2{X: totalW, Y: core.MaxFloat32(34, theme.ControlHeight)}
}

// ApplyLocale implements [core.Localizable] for [ComboBox].
func (w *ComboBox) ApplyLocale(lm *core.LanguageManager) {
	translateRadioOptions(w.Options, lm)
}

// MeasureLocaleEnvelope implements [core.MeasureEnvelopeProvider] for [ComboBox].
func (w *ComboBox) MeasureLocaleEnvelope(lm *core.LanguageManager) core.Vec2 {
	theme := w.Theme()
	spec := font.Spec{Size: theme.FontSize}
	maxOptW := float32(0)
	iconSpace := float32(0)
	if hasRadioOptionIcons(w.Options) {
		iconSpace = core.IconSize + core.IconGap
	}
	for _, opt := range w.Options {
		optW := measureRadioOptionMax(&w.State, opt, spec, lm) + 54 + iconSpace
		maxOptW = core.MaxFloat32(maxOptW, optW)
	}
	return core.Vec2{X: maxOptW, Y: theme.ControlHeight}
}

// ApplyLocale implements [core.Localizable] for [MenuBar].
func (w *MenuBar) ApplyLocale(lm *core.LanguageManager) {
	for i := range w.Menus {
		if w.Menus[i].LabelKey != "" {
			w.Menus[i].Label = lm.Tr(w.Menus[i].LabelKey)
		}
		core.TranslateMenuItems(w.Menus[i].Items, lm)
	}
}

// ApplyLocale implements [core.Localizable] for [Toolbar].
func (w *Toolbar) ApplyLocale(lm *core.LanguageManager) {
	for i := range w.Items {
		if w.Items[i].LabelKey != "" {
			w.Items[i].Label = lm.Tr(w.Items[i].LabelKey)
		}
		if w.Items[i].TooltipKey != "" {
			w.Items[i].Tooltip = lm.Tr(w.Items[i].TooltipKey)
		}
	}
}

// ApplyLocale implements [core.Localizable] for [Tabs].
func (w *Tabs) ApplyLocale(lm *core.LanguageManager) {
	for i := range w.Tabs {
		if w.Tabs[i].TitleKey != "" {
			w.Tabs[i].Title = lm.Tr(w.Tabs[i].TitleKey)
		}
	}
}

func translateRadioOptions(options []RadioOption, lm *core.LanguageManager) {
	for i := range options {
		if options[i].LabelKey != "" {
			options[i].Label = lm.Tr(options[i].LabelKey)
		}
	}
}

func measureRadioOptionMax(state *core.State, opt RadioOption, spec font.Spec, lm *core.LanguageManager) float32 {
	if opt.LabelKey != "" && lm != nil {
		return lm.MeasureKeyMax(state, opt.LabelKey, spec).X
	}
	return state.MeasureText(opt.Label, spec).X
}

// ---------------------------------------------------------------------------
// Localized Widget Constructors & Form Helpers
// ---------------------------------------------------------------------------

// NewLabelKey creates a Label bound to a localization key.
func NewLabelKey(key string) *Label {
	lbl := NewLabel(key)
	lbl.SetTextKey(key)
	return lbl
}

// NewButtonKey creates a compact Button bound to a localization key with
// LocaleSizeMaxEnvelope enabled by default so its width fits all locales.
func NewButtonKey(key string, onClick func()) *Button {
	btn := NewCompactButton(key, onClick)
	btn.SetTextKey(key)
	btn.SetLocaleSizePolicy(core.LocaleSizeMaxEnvelope)
	return btn
}

// NewToggleKey creates a Toggle bound to a localization key.
func NewToggleKey(key string, value bool, onChange func(bool)) *Toggle {
	t := NewToggle(key, value, onChange)
	t.SetTextKey(key)
	return t
}

// NewCheckboxKey creates a Checkbox bound to a localization key.
func NewCheckboxKey(key string, checked bool, onChange func(bool)) *Checkbox {
	c := NewCheckbox(key, checked, onChange)
	c.SetTextKey(key)
	return c
}

// NewLocalizedForm creates a 2-column form Grid whose label column uses
// TrackAuto and automatically sizes each row's label using LocaleSizeMaxEnvelope
// so form controls stay aligned across language switches.
func NewLocalizedForm() *Grid {
	form := NewForm(0) // Column 0 = TrackAuto, Column 1 = TrackStar(1)
	form.ColumnGap = 8
	form.RowGap = 6
	return form
}

// AddLocalizedRow adds a localized label (by key) and control to a Grid/Form,
// configuring the label with LocaleSizeMaxEnvelope so column 0 reserves space
// for the widest registered translation.
func (g *Grid) AddLocalizedRow(labelKey string, control core.Component) *Label {
	lbl := NewLabelKey(labelKey)
	lbl.SetLocaleSizePolicy(core.LocaleSizeMaxEnvelope)
	g.AddRow(lbl, control)
	return lbl
}
