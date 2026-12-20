package widgets

import (
	"fmt"
	"math"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// Slider is a focusable horizontal control for a value in [Min, Max].
// Step <= 0 allows continuous pointer input; keyboard and accessibility
// actions then change the value by one twentieth of the range.
type Slider struct {
	core.State
	Text        string
	Min         float32
	Max         float32
	Step        float32
	Value       float32
	FormatValue func(float32) string
	OnChange    func(float32)
}

// NewSlider creates a [Slider] over [minVal, maxVal] initialized to value.
func NewSlider(text string, minimum, maximum, value, step float32, onChange func(float32)) *Slider {
	if maximum < minimum {
		minimum, maximum = maximum, minimum
	}
	slider := &Slider{Text: text, Min: minimum, Max: maximum, Step: step, Value: minimum, OnChange: onChange}
	slider.Init(slider)
	slider.SetFocusable(true)
	slider.SetMinimumSize(core.Vec2{X: 360})
	slider.SetMinHitSize(core.Vec2{X: 44, Y: 44})
	slider.setValue(value, false)
	return slider
}

// SetText updates the slider label and invalidates layout.
func (slider *Slider) SetText(text string) {
	if slider.Text == text {
		return
	}
	slider.Text = text
	slider.InvalidateLayout()
}

// MeasureTextSize returns the intrinsic slider size for its label and value; implements [core.TextSizeMeasurer].
func (slider *Slider) MeasureTextSize() core.Vec2 {
	theme := slider.State.Theme()
	spec := font.Spec{Size: theme.FontSize}
	titleW := slider.TextWidth(slider.Text, spec)
	valW := slider.TextWidth(slider.formattedValue(), spec)
	width := core.MaxFloat32(120, titleW+valW+44)
	height := core.MaxFloat32(58, core.MaxFloat32(theme.ControlHeight+14, theme.FontSize*1.2+30))
	return core.Vec2{X: width, Y: height}
}

// Measure computes the slider size under constraints; implements [core.Component].
func (slider *Slider) Measure(constraints core.Constraints) core.Vec2 {
	if slider.AutoSize() {
		return core.MeasureWithState(&slider.State, slider.MeasureTextSize(), constraints)
	}
	theme := slider.State.Theme()
	height := core.MaxFloat32(58, core.MaxFloat32(theme.ControlHeight+14, theme.FontSize*1.2+30))
	return core.MeasureWithState(&slider.State, core.Vec2{X: 360, Y: height}, constraints)
}

// SetValue clamps the value to the range, snaps it to Step if positive,
// and calls OnChange only when the resulting value changes.
func (slider *Slider) SetValue(value float32) { slider.setValue(value, true) }

func (slider *Slider) bounds() (minimum, maximum float32) {
	minimum, maximum = slider.Min, slider.Max
	if maximum < minimum {
		minimum, maximum = maximum, minimum
	}
	return minimum, maximum
}

func (slider *Slider) stepSize() float32 {
	if slider.Step > 0 && !math.IsInf(float64(slider.Step), 0) {
		return slider.Step
	}
	minimum, maximum := slider.bounds()
	return (maximum - minimum) / 20
}

func (slider *Slider) setValue(value float32, notify bool) {
	if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
		return
	}
	minimum, maximum := slider.bounds()
	value = core.ClampFloat32(value, minimum, maximum)
	if slider.Step > 0 && !math.IsInf(float64(slider.Step), 0) && value != maximum {
		// Steps start at Min. Keep the exact maximum reachable even when
		// (Max-Min) is not divisible by Step.
		steps := math.Round(float64(value-minimum) / float64(slider.Step))
		snapped := float64(minimum) + steps*float64(slider.Step)
		if float64(maximum-value) <= math.Abs(float64(value)-snapped) {
			value = maximum
		} else {
			value = core.ClampFloat32(float32(snapped), minimum, maximum)
		}
	}
	if value == slider.Value {
		return
	}
	slider.Value = value
	if slider.AutoSize() {
		slider.InvalidateLayout()
	} else {
		slider.InvalidatePaint()
	}
	if notify && slider.OnChange != nil {
		slider.OnChange(value)
	}
}

func (slider *Slider) formattedValue() string {
	if slider.FormatValue != nil {
		return slider.FormatValue(slider.Value)
	}
	return fmt.Sprintf("%.2f", slider.Value)
}

// Paint draws the slider background, label, formatted value, track, and thumb; implements [core.Component].
func (slider *Slider) Paint(canvas *core.Canvas) {
	if slider.Bounds().Empty() {
		return
	}
	background := canvas.Theme().Control
	border := canvas.Theme().Border
	textColor := canvas.Theme().Text
	valueColor := readableAccentOn(canvas.Theme().AccentHover, background, textColor)
	fillColor := readableAccentOn(canvas.Theme().Accent, canvas.Theme().Panel, textColor)
	if !slider.Enabled() {
		background = canvas.Theme().Disabled
		textColor = canvas.Theme().MutedText
		valueColor = canvas.Theme().MutedText
		fillColor = canvas.Theme().Disabled
	} else if slider.Hovered() || slider.Focused() {
		background = canvas.Theme().ControlHover
		border = canvas.Theme().Accent
		valueColor = readableAccentOn(canvas.Theme().AccentHover, background, textColor)
	}
	radius := slider.EffectiveCornerRadius(canvas.Theme())
	if !slider.Frameless() {
		canvas.RoundedRect(slider.Bounds(), radius, background)
		canvas.RoundedBorder(slider.Bounds(), radius, 1, border)
	}
	canvas.PushClip(slider.Bounds())
	defer canvas.PopClip()

	labelBounds := core.Rect{
		X: slider.Bounds().X + 12,
		Y: slider.Bounds().Y + 3,
		W: core.MaxFloat32(0, slider.Bounds().W-24),
		H: core.MinFloat32(core.MaxFloat32(0, slider.Bounds().H-18), canvas.Theme().FontSize*1.2+6),
	}
	valText := slider.formattedValue()
	valW := slider.TextWidth(valText, font.Spec{Size: canvas.Theme().FontSize}) + 8
	titleBounds := core.Rect{
		X: labelBounds.X,
		Y: labelBounds.Y,
		W: core.MaxFloat32(0, labelBounds.W-valW),
		H: labelBounds.H,
	}
	valBounds := core.Rect{
		X: labelBounds.X + titleBounds.W,
		Y: labelBounds.Y,
		W: core.MaxFloat32(0, labelBounds.W-titleBounds.W),
		H: labelBounds.H,
	}
	canvas.Text(slider.Text, titleBounds, canvas.Theme().FontSize, core.TextLeft, textColor)
	canvas.Text(valText, valBounds, canvas.Theme().FontSize, core.TextRight, valueColor)
	track := slider.trackRect()
	trackR := core.MinFloat32(radius, 2.5)
	canvas.RoundedRect(track, trackR, canvas.Theme().Panel)
	minimum, maximum := slider.bounds()
	fraction := float32(0)
	if maximum > minimum {
		fraction = core.ClampFloat32((slider.Value-minimum)/(maximum-minimum), 0, 1)
	}
	canvas.RoundedRect(core.Rect{X: track.X, Y: track.Y, W: track.W * fraction, H: track.H}, trackR, fillColor)
	thumbX := track.X + track.W*fraction
	canvas.RoundedRect(core.Rect{X: thumbX - 3, Y: track.Y - 4, W: 6, H: track.H + 8}, core.MinFloat32(radius, 3), valueColor)
}

func (slider *Slider) updateFromPointer(x float32) {
	track := slider.trackRect()
	fraction := core.ClampFloat32((x-track.X)/core.MaxFloat32(track.W, 1), 0, 1)
	minimum, maximum := slider.bounds()
	slider.SetValue(minimum + (maximum-minimum)*fraction)
}

// Handle processes pointer dragging and keyboard value adjustments; implements [core.Component].
func (slider *Slider) Handle(event core.Event) bool {
	if !slider.Enabled() {
		return false
	}
	switch event.Type {
	case core.PointerDown:
		if event.Button == core.MouseLeft && slider.HitContains(event.X, event.Y) {
			slider.updateFromPointer(event.X)
			return true
		}
	case core.PointerMove:
		if slider.Pressed() {
			slider.updateFromPointer(event.X)
			return true
		}
	case core.PointerUp:
		if event.Button == core.MouseLeft && slider.Pressed() {
			return true
		}
	case core.KeyDown:
		minimum, maximum := slider.bounds()
		switch event.Key {
		case core.KeyLeftArrow, core.KeyDownArrow, core.KeyA:
			slider.SetValue(slider.Value - slider.stepSize())
			return true
		case core.KeyRightArrow, core.KeyUpArrow, core.KeyD:
			slider.SetValue(slider.Value + slider.stepSize())
			return true
		case core.KeyHome:
			slider.SetValue(minimum)
			return true
		case core.KeyEnd:
			slider.SetValue(maximum)
			return true
		}
	}
	return slider.State.Handle(event)
}

func (slider *Slider) trackRect() core.Rect {
	return core.Rect{X: slider.Bounds().X + 14, Y: slider.Bounds().Y + slider.Bounds().H - 17, W: core.MaxFloat32(0, slider.Bounds().W-28), H: 5}
}
