package widgets

import (
	"math"
	"strconv"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// Button is a clickable push button with optional icon and primary styling.
type Button struct {
	core.State
	Text       string
	Icon       *core.ImageResource
	FontSize   float32
	Font       font.Spec
	Active     bool
	Primary    bool
	Danger     bool
	Background core.Color
	Border     core.Color
	TextColor  core.Color
	OnClick    func()
}

// NewButton creates a [Button] with label text and click callback.
func NewButton(text string, onClick func()) *Button {
	button := &Button{Text: text, OnClick: onClick}
	button.Init(button)
	button.SetFocusable(true)
	button.SetMinimumSize(core.Vec2{X: 240})
	return button
}

// NewCompactButton constructs a Button whose minimum width adapts to its text
// and icon without requiring manual SetMinimumSize/SetPreferredSize calls.
func NewCompactButton(text string, onClick func()) *Button {
	button := &Button{Text: text, OnClick: onClick}
	button.Init(button)
	button.SetFocusable(true)
	return button
}

// SetText updates the button label and invalidates layout.
func (button *Button) SetText(text string) {
	if button.Text == text {
		return
	}
	button.Text = text
	button.InvalidateLayout()
}

// SetIcon updates the optional leading icon and invalidates layout.
func (button *Button) SetIcon(icon *core.ImageResource) {
	if button.Icon == icon {
		return
	}
	button.Icon = icon
	button.InvalidateLayout()
}

// SetFont sets the button's [font.Spec] override and invalidates layout.
func (button *Button) SetFont(spec font.Spec) {
	if button.Font == spec {
		return
	}
	button.Font = spec
	button.InvalidateLayout()
}

// SetFontSize sets the explicit font size override and invalidates layout.
func (button *Button) SetFontSize(size float32) {
	if button.FontSize == size {
		return
	}
	button.FontSize = size
	button.InvalidateLayout()
}

// SetActive toggles the button's active/selected visual state and invalidates paint.
func (button *Button) SetActive(active bool) {
	if button.Active == active {
		return
	}
	button.Active = active
	button.InvalidatePaint()
}

// SetPrimary toggles primary accent styling and invalidates paint.
func (button *Button) SetPrimary(primary bool) {
	if button.Primary == primary {
		return
	}
	button.Primary = primary
	button.InvalidatePaint()
}

// SetDanger toggles destructive/danger text styling and invalidates paint.
func (button *Button) SetDanger(danger bool) {
	if button.Danger == danger {
		return
	}
	button.Danger = danger
	button.InvalidatePaint()
}

// SetBackground overrides the button fill color and invalidates paint.
func (button *Button) SetBackground(color core.Color) {
	if button.Background == color {
		return
	}
	button.Background = color
	button.InvalidatePaint()
}

// SetBorder overrides the button border color and invalidates paint.
func (button *Button) SetBorder(color core.Color) {
	if button.Border == color {
		return
	}
	button.Border = color
	button.InvalidatePaint()
}

// SetTextColor overrides the button label color and invalidates paint.
func (button *Button) SetTextColor(color core.Color) {
	if button.TextColor == color {
		return
	}
	button.TextColor = color
	button.InvalidatePaint()
}

// SetOnClick sets the callback invoked when the button is activated.
func (button *Button) SetOnClick(onClick func()) {
	button.OnClick = onClick
}

// MeasureTextSize implements [core.TextSizeMeasurer], returning the natural size for label and icon.
func (button *Button) MeasureTextSize() core.Vec2 {
	theme := button.State.Theme()
	spec := button.fontSpec()
	text := button.MeasureText(button.Text, spec)
	iconSpace := core.IconWidth(button.Icon)
	if button.Text == "" && button.Icon != nil {
		iconSpace -= core.IconGap
	}
	desired := core.Vec2{X: text.X + 36 + iconSpace, Y: core.MaxFloat32(text.Y+16, theme.ControlHeight)}
	if button.Icon != nil {
		desired.Y = core.MaxFloat32(desired.Y, core.IconSize+12)
	}
	return desired
}

// Measure implements [core.Component].
func (button *Button) Measure(constraints core.Constraints) core.Vec2 {
	return core.MeasureWithState(&button.State, button.MeasureTextSize(), constraints)
}

func (button *Button) fontSpec() font.Spec {
	spec := resolveFontSpec(button.Font, button.FontSize, button.Theme().FontSize)
	if button.Primary && spec.Weight == 0 {
		spec.Weight = 650
	}
	return spec
}

// Paint implements [core.Component], rendering the button surface, icon, and label.
func (button *Button) Paint(canvas *core.Canvas) {
	if button.Bounds().Empty() {
		return
	}
	radius := button.EffectiveCornerRadius(canvas.Theme())
	bg, bd := controlColors(&button.State, canvas.Theme())
	if button.Background.A > 0 {
		bg = button.Background
	}
	if button.Border.A > 0 {
		bd = button.Border
	}
	if button.Primary && button.Enabled() {
		bg = canvas.Theme().Accent
		bd = canvas.Theme().Accent
		if button.Hovered() || button.Focused() {
			bg = canvas.Theme().AccentHover
			bd = canvas.Theme().AccentHover
		}
	} else if button.Active && button.Enabled() {
		bg = canvas.Theme().Accent.WithAlpha(0.14)
		bd = canvas.Theme().Accent
	}
	if bg.A > 0 {
		canvas.RoundedRect(button.Bounds(), radius, bg)
	}
	if bd.A > 0 {
		canvas.RoundedBorder(button.Bounds(), radius, 1, bd)
	}

	spec := button.fontSpec()
	color := canvas.Theme().Text
	if button.TextColor.A > 0 {
		color = button.TextColor
	} else if button.Primary && button.Enabled() {
		color = contrastTextOnColor(bg)
	} else if button.Active && button.Enabled() {
		color = canvas.Theme().Accent
	} else if button.Danger && button.Enabled() {
		color = canvas.Theme().Danger
	}
	if !button.Enabled() {
		color = canvas.Theme().MutedText
	}
	inner := button.Bounds().Inset(core.Symmetric(8, 4))
	if inner.Empty() {
		return
	}
	if button.Icon == nil {
		canvas.TextStyled(button.Text, inner, spec, core.TextCenter, color)
		return
	}
	canvas.PushClip(inner)
	textWidth := button.TextWidth(button.Text, spec)
	gap := float32(0)
	if button.Text != "" {
		gap = core.IconGap
	}
	groupWidth := core.IconSize + gap + textWidth
	start := inner.X + core.MaxFloat32(0, (inner.W-groupWidth)*0.5)
	core.PaintIcon(canvas, button.Icon, core.Rect{X: start, Y: inner.Y + (inner.H-core.IconSize)*0.5, W: core.IconSize, H: core.IconSize}, enabledOpacity(button.Enabled()))
	if button.Text != "" {
		bounds := core.Rect{X: start + core.IconSize + gap, Y: inner.Y, W: core.MaxFloat32(0, inner.X+inner.W-start-core.IconSize-gap), H: inner.H}
		canvas.TextStyled(button.Text, bounds, spec, core.TextLeft, color)
	}
	canvas.PopClip()
}

// Handle implements [core.Component], activating the button on click, Enter, or Space.
func (button *Button) Handle(event core.Event) bool {
	return handleControlActivation(&button.State, event, button.OnClick)
}

// Toggle is a two-state on/off switch control.
type Toggle struct {
	core.State
	Text     string
	Icon     *core.ImageResource
	Value    bool
	OnChange func(bool)
}

// NewToggle creates a [Toggle] switch with label, initial state, and change callback.
func NewToggle(text string, value bool, onChange func(bool)) *Toggle {
	toggle := &Toggle{Text: text, Value: value, OnChange: onChange}
	toggle.Init(toggle)
	toggle.SetFocusable(true)
	toggle.SetMinimumSize(core.Vec2{X: 300})
	toggle.SetMinHitSize(core.Vec2{X: 44, Y: 44})
	return toggle
}

// SetText updates the toggle label and invalidates layout.
func (toggle *Toggle) SetText(text string) {
	if toggle.Text == text {
		return
	}
	toggle.Text = text
	toggle.InvalidateLayout()
}

// SetValue updates the switch state, invalidates paint, and invokes [Toggle.OnChange].
func (toggle *Toggle) SetValue(value bool) {
	if toggle.Value == value {
		return
	}
	toggle.Value = value
	toggle.InvalidatePaint()
	if toggle.OnChange != nil {
		toggle.OnChange(value)
	}
}

// SetIcon updates the optional leading icon and invalidates layout.
func (toggle *Toggle) SetIcon(icon *core.ImageResource) {
	if toggle.Icon != icon {
		toggle.Icon = icon
		toggle.InvalidateLayout()
	}
}

// MeasureTextSize implements [core.TextSizeMeasurer].
func (toggle *Toggle) MeasureTextSize() core.Vec2 {
	theme := toggle.State.Theme()
	text := toggle.MeasureText(toggle.Text, font.Spec{Size: theme.FontSize})
	height := core.MaxFloat32(text.Y+16, theme.ControlHeight)
	return core.Vec2{X: text.X + 86 + core.IconWidth(toggle.Icon), Y: height}
}

// Measure implements [core.Component].
func (toggle *Toggle) Measure(constraints core.Constraints) core.Vec2 {
	theme := toggle.State.Theme()
	text := toggle.MeasureText(toggle.Text, font.Spec{Size: theme.FontSize})
	height := core.MaxFloat32(text.Y+16, theme.ControlHeight)
	pad := float32(110)
	if toggle.AutoSize() {
		pad = 86
	}
	return core.MeasureWithState(&toggle.State, core.Vec2{X: text.X + pad + core.IconWidth(toggle.Icon), Y: height}, constraints)
}

// Paint implements [core.Component], rendering the switch surface, label, and ON/OFF indicator.
func (toggle *Toggle) Paint(canvas *core.Canvas) {
	paintControlSurface(canvas, &toggle.State)
	inner := toggle.Bounds().Inset(core.Symmetric(14, 4))
	if inner.Empty() {
		return
	}
	label := inner
	label.W = core.MaxFloat32(0, label.W-55)
	core.PaintIconLabel(canvas, toggle.Icon, toggle.Text, label, toggle.Icon != nil, canvas.Theme().Text, enabledOpacity(toggle.Enabled()))
	value := "OFF"
	valueColor := canvas.Theme().MutedText
	if toggle.Value {
		value = "ON"
		valueColor = readableAccentOn(canvas.Theme().AccentHover, canvas.Theme().Control, canvas.Theme().Text)
	}
	valRect := core.Rect{X: inner.X + label.W, Y: inner.Y, W: core.MaxFloat32(0, inner.W-label.W), H: inner.H}
	canvas.Text(value, valRect, canvas.Theme().FontSize, core.TextRight, valueColor)
}

func relativeLuminance(c core.Color) float32 {
	return 0.2126*c.R + 0.7152*c.G + 0.0722*c.B
}

// contrastTextOnColor picks dark or light text with strong contrast against bg.
func contrastTextOnColor(bg core.Color) core.Color {
	if relativeLuminance(bg) > 0.45 {
		return core.RGBA(15, 18, 24, 255)
	}
	return core.RGBA(255, 255, 255, 255)
}

// readableAccentOn returns accent when it contrasts clearly against bg, otherwise fallback.
func readableAccentOn(accent, bg, fallback core.Color) core.Color {
	la := relativeLuminance(accent)
	lb := relativeLuminance(bg)
	hi, lo := la, lb
	if lo > hi {
		hi, lo = lo, hi
	}
	if (hi+0.05)/(lo+0.05) >= 3.0 {
		return accent
	}
	return fallback
}

// Handle implements [core.Component], toggling the value on click, Enter, or Space.
func (toggle *Toggle) Handle(event core.Event) bool {
	return handleControlActivation(&toggle.State, event, func() {
		toggle.SetValue(!toggle.Value)
	})
}

// ProgressBar displays determinate or indeterminate task progress.
type ProgressBar struct {
	core.State
	Value         float32
	Fill          core.Color
	Back          core.Color
	ShowValue     bool
	Indeterminate bool
	Phase         float32
	Text          string
	FormatValue   func(float32) string

	cachedPct   int
	cachedLabel string
}

// NewProgressBar creates a [ProgressBar] initialized with value in [0, 1].
func NewProgressBar(value float32) *ProgressBar {
	bar := &ProgressBar{Value: value, cachedPct: -1}
	bar.Init(bar)
	bar.SetPreferredSize(core.Vec2{X: 240, Y: 24})
	return bar
}

// SetValue switches to determinate mode with progress value and invalidates paint.
func (bar *ProgressBar) SetValue(value float32) {
	if bar.Value == value && !bar.Indeterminate {
		return
	}
	bar.Value = value
	bar.Indeterminate = false
	bar.InvalidatePaint()
}

// SetIndeterminate toggles the animated indeterminate progress mode and invalidates paint.
func (bar *ProgressBar) SetIndeterminate(indeterminate bool) {
	if bar.Indeterminate == indeterminate {
		return
	}
	bar.Indeterminate = indeterminate
	bar.InvalidatePaint()
}

// StepPhase advances the indeterminate animation phase by delta modulo 1 and invalidates paint.
func (bar *ProgressBar) StepPhase(delta float32) {
	if math.IsNaN(float64(delta)) || math.IsInf(float64(delta), 0) {
		return
	}
	next := float32(math.Mod(float64(bar.Phase+delta), 1.0))
	if next < 0 {
		next += 1
	}
	if bar.Phase != next {
		bar.Phase = next
		if bar.Indeterminate {
			bar.InvalidatePaint()
		}
	}
}

// SetText sets custom overlay text on the bar and invalidates layout or paint.
func (bar *ProgressBar) SetText(text string) {
	if bar.Text == text {
		return
	}
	bar.Text = text
	if bar.AutoSize() {
		bar.InvalidateLayout()
	} else {
		bar.InvalidatePaint()
	}
}

func (bar *ProgressBar) percentString() string {
	if bar.Text != "" {
		return bar.Text
	}
	clamped := core.ClampFloat32(bar.Value, 0, 1)
	if bar.FormatValue != nil {
		return bar.FormatValue(clamped)
	}
	if bar.Indeterminate {
		return "..."
	}
	pct := int(clamped*100 + 0.5)
	if bar.cachedPct == pct && bar.cachedLabel != "" {
		return bar.cachedLabel
	}
	bar.cachedPct = pct
	bar.cachedLabel = strconv.Itoa(pct) + "%"
	return bar.cachedLabel
}

// MeasureTextSize implements [core.TextSizeMeasurer].
func (bar *ProgressBar) MeasureTextSize() core.Vec2 {
	theme := bar.State.Theme()
	label := bar.percentString()
	text := bar.MeasureText(label, font.Spec{Size: theme.FontSize * 0.8})
	return core.Vec2{X: core.MaxFloat32(80, text.X+32), Y: core.MaxFloat32(24, text.Y+8)}
}

// Paint implements [core.Component], rendering the progress track, fill, and optional label.
func (bar *ProgressBar) Paint(canvas *core.Canvas) {
	if bar.Bounds().Empty() {
		return
	}
	background := bar.Back
	if background.A <= 0 {
		background = canvas.Theme().Panel
	}
	fill := bar.Fill
	if fill.A <= 0 {
		fill = canvas.Theme().Accent
	}
	radius := bar.EffectiveCornerRadius(canvas.Theme())
	if !bar.Frameless() {
		canvas.RoundedRect(bar.Bounds(), radius, background)
	}
	var fillRect core.Rect
	if bar.Indeterminate {
		segW := core.MaxFloat32(16, bar.Bounds().W*0.32)
		travel := core.MaxFloat32(0, bar.Bounds().W-segW)
		pos := float32(0.5 - 0.5*math.Cos(float64(bar.Phase)*2*math.Pi))
		fillRect = core.Rect{X: bar.Bounds().X + travel*pos, Y: bar.Bounds().Y, W: segW, H: bar.Bounds().H}
	} else {
		clamped := core.ClampFloat32(bar.Value, 0, 1)
		fillRect = core.Rect{X: bar.Bounds().X, Y: bar.Bounds().Y, W: bar.Bounds().W * clamped, H: bar.Bounds().H}
	}
	if radius > 0 {
		canvas.PushClip(bar.Bounds())
		canvas.RoundedRect(fillRect, radius, fill)
		canvas.PopClip()
	} else {
		canvas.Rect(fillRect, fill)
	}
	if !bar.Frameless() {
		canvas.RoundedBorder(bar.Bounds(), radius, 1, canvas.Theme().Border)
	}
	if bar.ShowValue || bar.Text != "" {
		canvas.Text(bar.percentString(), bar.Bounds(), canvas.Theme().FontSize*0.8, core.TextCenter, canvas.Theme().Text)
	}
}
