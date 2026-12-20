package widgets

import (
	"math"
	"strconv"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// SpinBox is a numeric input control with decrement (-)
// and increment (+) buttons, keyboard arrow/page/home/end navigation, and
// mouse-wheel support.
type SpinBox struct {
	core.State
	Text         string
	Min          float32
	Max          float32
	Step         float32
	Value        float32
	Precision    int
	Prefix       string
	Suffix       string
	MobileLayout bool
	FormatValue  func(float32) string
	OnChange     func(float32)

	hoverZone    uint8
	pressZone    uint8
	cacheValid   bool
	cachedValue  float32
	cachedPrec   int
	cachedPrefix string
	cachedSuffix string
	cachedStr    string
}

// NewSpinBox creates a [SpinBox] bounded by [minimum, maximum] with step size.
func NewSpinBox(text string, minimum, maximum, value, step float32, onChange func(float32)) *SpinBox {
	if maximum < minimum {
		minimum, maximum = maximum, minimum
	}
	prec := 0
	if step > 0 && math.Abs(float64(step)-math.Round(float64(step))) > 1e-5 {
		prec = 2
	}
	sb := &SpinBox{
		Text:      text,
		Min:       minimum,
		Max:       maximum,
		Step:      step,
		Value:     minimum,
		Precision: prec,
		OnChange:  onChange,
	}
	sb.Init(sb)
	sb.SetFocusable(true)
	sb.SetMinimumSize(core.Vec2{X: 220})
	sb.setValue(value, false)
	return sb
}

// SetText updates the spin box label and invalidates layout.
func (sb *SpinBox) SetText(text string) {
	if sb.Text == text {
		return
	}
	sb.Text = text
	sb.InvalidateLayout()
}

// SetRange updates the minimum and maximum bounds, reclamps [SpinBox.Value], and invalidates paint.
func (sb *SpinBox) SetRange(minimum, maximum float32) {
	if maximum < minimum {
		minimum, maximum = maximum, minimum
	}
	sb.Min, sb.Max = minimum, maximum
	sb.setValue(sb.Value, true)
	sb.InvalidatePaint()
}

// SetStep updates the increment step and snaps [SpinBox.Value] to the new grid.
func (sb *SpinBox) SetStep(step float32) {
	sb.Step = step
	sb.setValue(sb.Value, true)
}

// SetPrecision sets the number of decimal digits (clamped to [0, 6]) and invalidates paint.
func (sb *SpinBox) SetPrecision(digits int) {
	digits = min(max(0, digits), 6)
	if sb.Precision == digits {
		return
	}
	sb.Precision = digits
	sb.cacheValid = false
	sb.InvalidatePaint()
}

func (sb *SpinBox) bounds() (minimum, maximum float32) {
	minimum, maximum = sb.Min, sb.Max
	if maximum < minimum {
		minimum, maximum = maximum, minimum
	}
	return minimum, maximum
}

func (sb *SpinBox) stepSize() float32 {
	if sb.Step > 0 && !math.IsInf(float64(sb.Step), 0) {
		return sb.Step
	}
	minimum, maximum := sb.bounds()
	if maximum > minimum {
		return (maximum - minimum) / 20
	}
	return 1
}

// SetValue clamps and snaps value to the configured range and step, invalidating layout or paint and invoking [SpinBox.OnChange].
func (sb *SpinBox) SetValue(value float32) { sb.setValue(value, true) }

// Increment increases [SpinBox.Value] by one step.
func (sb *SpinBox) Increment() { sb.SetValue(sb.Value + sb.stepSize()) }

// Decrement decreases [SpinBox.Value] by one step.
func (sb *SpinBox) Decrement() { sb.SetValue(sb.Value - sb.stepSize()) }

func (sb *SpinBox) setValue(value float32, notify bool) {
	if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
		return
	}
	minimum, maximum := sb.bounds()
	value = core.ClampFloat32(value, minimum, maximum)
	if sb.Step > 0 && !math.IsInf(float64(sb.Step), 0) && value != maximum {
		steps := math.Round(float64(value-minimum) / float64(sb.Step))
		snapped := float64(minimum) + steps*float64(sb.Step)
		if float64(maximum-value) <= math.Abs(float64(value)-snapped) {
			value = maximum
		} else {
			value = core.ClampFloat32(float32(snapped), minimum, maximum)
		}
	}
	if value == sb.Value && sb.cacheValid {
		return
	}
	changed := value != sb.Value
	sb.Value = value
	sb.cacheValid = false
	if sb.AutoSize() {
		sb.InvalidateLayout()
	} else {
		sb.InvalidatePaint()
	}
	if notify && changed && sb.OnChange != nil {
		sb.OnChange(value)
	}
}

// FormattedValue returns the display string for [SpinBox.Value] using [SpinBox.FormatValue] or the configured precision, prefix, and suffix.
func (sb *SpinBox) FormattedValue() string {
	if sb.FormatValue != nil {
		return sb.FormatValue(sb.Value)
	}
	prec := min(max(0, sb.Precision), 6)
	if sb.cacheValid && sb.cachedValue == sb.Value && sb.cachedPrec == prec &&
		sb.cachedPrefix == sb.Prefix && sb.cachedSuffix == sb.Suffix {
		return sb.cachedStr
	}
	var buf [64]byte
	b := append(buf[:0], sb.Prefix...)
	b = strconv.AppendFloat(b, float64(sb.Value), 'f', prec, 32)
	b = append(b, sb.Suffix...)
	sb.cachedValue = sb.Value
	sb.cachedPrec = prec
	sb.cachedPrefix = sb.Prefix
	sb.cachedSuffix = sb.Suffix
	sb.cachedStr = string(b)
	sb.cacheValid = true
	return sb.cachedStr
}

func (sb *SpinBox) isMobileLayout() bool {
	return sb.MobileLayout || sb.Theme().IsMobile()
}

func (sb *SpinBox) buttonRects() (minusRect, plusRect core.Rect) {
	if sb.isMobileLayout() {
		btnW := core.MaxFloat32(44, core.MinFloat32(sb.Bounds().H, sb.Bounds().W*0.3))
		btnW = core.MinFloat32(btnW, sb.Bounds().W*0.45)
		minusRect = core.Rect{X: sb.Bounds().X, Y: sb.Bounds().Y, W: btnW, H: sb.Bounds().H}
		plusRect = core.Rect{X: sb.Bounds().X + sb.Bounds().W - btnW, Y: sb.Bounds().Y, W: btnW, H: sb.Bounds().H}
		return minusRect, plusRect
	}
	btnW := core.MinFloat32(32, core.MaxFloat32(22, sb.Bounds().H*0.8))
	plusRect = core.Rect{X: sb.Bounds().X + sb.Bounds().W - btnW, Y: sb.Bounds().Y, W: btnW, H: sb.Bounds().H}
	minusRect = core.Rect{X: plusRect.X - btnW, Y: sb.Bounds().Y, W: btnW, H: sb.Bounds().H}
	return minusRect, plusRect
}

// MeasureTextSize returns the intrinsic spin box size including stepper buttons; implements [core.TextSizeMeasurer].
func (sb *SpinBox) MeasureTextSize() core.Vec2 {
	theme := sb.State.Theme()
	spec := font.Spec{Size: theme.FontSize}
	titleW := float32(0)
	if sb.Text != "" {
		titleW = sb.TextWidth(sb.Text, spec) + 16
	}
	valW := sb.TextWidth(sb.FormattedValue(), spec)
	height := core.MaxFloat32(theme.ControlHeight, theme.FontSize*1.2+14)
	btnW := core.MinFloat32(32, core.MaxFloat32(22, height*0.8))
	if sb.isMobileLayout() {
		btnW = core.MaxFloat32(44, height)
	}
	return core.Vec2{X: core.MaxFloat32(120, titleW+valW+btnW*2+28), Y: height}
}

// Measure computes the spin box size under constraints; implements [core.Component].
func (sb *SpinBox) Measure(constraints core.Constraints) core.Vec2 {
	desired := sb.MeasureTextSize()
	if !sb.AutoSize() && desired.X < 220 {
		desired.X = 220
	}
	return core.MeasureWithState(&sb.State, desired, constraints)
}

// Paint draws the spin box surface, stepper buttons, label, and formatted value; implements [core.Component].
func (sb *SpinBox) Paint(canvas *core.Canvas) {
	if sb.Bounds().Empty() {
		return
	}
	paintControlSurface(canvas, &sb.State)
	radius := sb.EffectiveCornerRadius(canvas.Theme())
	minusRect, plusRect := sb.buttonRects()
	mobile := sb.isMobileLayout()

	canvas.PushClip(sb.Bounds())
	defer canvas.PopClip()

	if !sb.Frameless() && sb.Enabled() {
		btnR := core.MaxFloat32(0, radius-1)
		if sb.pressZone == 1 {
			canvas.RoundedRect(minusRect.Inset(core.All(2)), btnR, canvas.Theme().ControlPressed)
		} else if sb.hoverZone == 1 && sb.Hovered() {
			canvas.RoundedRect(minusRect.Inset(core.All(2)), btnR, canvas.Theme().Selection)
		}
		if sb.pressZone == 2 {
			canvas.RoundedRect(plusRect.Inset(core.All(2)), btnR, canvas.Theme().ControlPressed)
		} else if sb.hoverZone == 2 && sb.Hovered() {
			canvas.RoundedRect(plusRect.Inset(core.All(2)), btnR, canvas.Theme().Selection)
		}
		if mobile {
			canvas.Line(core.Vec2{X: minusRect.X + minusRect.W, Y: sb.Bounds().Y + 4}, core.Vec2{X: minusRect.X + minusRect.W, Y: sb.Bounds().Y + sb.Bounds().H - 4}, 1, canvas.Theme().Border)
			canvas.Line(core.Vec2{X: plusRect.X, Y: sb.Bounds().Y + 4}, core.Vec2{X: plusRect.X, Y: sb.Bounds().Y + sb.Bounds().H - 4}, 1, canvas.Theme().Border)
		} else {
			canvas.Line(core.Vec2{X: minusRect.X, Y: sb.Bounds().Y + 4}, core.Vec2{X: minusRect.X, Y: sb.Bounds().Y + sb.Bounds().H - 4}, 1, canvas.Theme().Border)
			canvas.Line(core.Vec2{X: plusRect.X, Y: sb.Bounds().Y + 4}, core.Vec2{X: plusRect.X, Y: sb.Bounds().Y + sb.Bounds().H - 4}, 1, canvas.Theme().Border)
		}
	}

	textColor := canvas.Theme().Text
	valColor := readableAccentOn(canvas.Theme().AccentHover, canvas.Theme().Control, textColor)
	if !sb.Enabled() {
		textColor = canvas.Theme().MutedText
		valColor = canvas.Theme().MutedText
	}
	canvas.Text("−", minusRect, canvas.Theme().FontSize, core.TextCenter, textColor)
	canvas.Text("+", plusRect, canvas.Theme().FontSize, core.TextCenter, textColor)

	var contentRect core.Rect
	if mobile {
		left := minusRect.X + minusRect.W + 8
		right := plusRect.X - 8
		contentW := core.MaxFloat32(0, right-left)
		if contentW <= 0 {
			return
		}
		contentRect = core.Rect{X: left, Y: sb.Bounds().Y, W: contentW, H: sb.Bounds().H}
		valStr := sb.FormattedValue()
		if sb.Text == "" {
			canvas.Text(valStr, contentRect, canvas.Theme().FontSize, core.TextCenter, valColor)
			return
		}
		valW := sb.TextWidth(valStr, font.Spec{Size: canvas.Theme().FontSize}) + 8
		titleW := core.MaxFloat32(0, contentRect.W-valW)
		if titleW > 0 {
			canvas.Text(sb.Text, core.Rect{X: contentRect.X, Y: contentRect.Y, W: titleW, H: contentRect.H}, canvas.Theme().FontSize, core.TextLeft, textColor)
		}
		canvas.Text(valStr, core.Rect{X: contentRect.X + titleW, Y: contentRect.Y, W: core.MaxFloat32(0, contentRect.W-titleW), H: contentRect.H}, canvas.Theme().FontSize, core.TextRight, valColor)
		return
	}

	contentW := core.MaxFloat32(0, minusRect.X-sb.Bounds().X-20)
	if contentW <= 0 {
		return
	}
	contentRect = core.Rect{X: sb.Bounds().X + 10, Y: sb.Bounds().Y, W: contentW, H: sb.Bounds().H}
	valStr := sb.FormattedValue()
	if sb.Text == "" {
		canvas.Text(valStr, contentRect, canvas.Theme().FontSize, core.TextRight, valColor)
		return
	}
	valW := sb.TextWidth(valStr, font.Spec{Size: canvas.Theme().FontSize}) + 8
	titleW := core.MaxFloat32(0, contentRect.W-valW)
	if titleW > 0 {
		canvas.Text(sb.Text, core.Rect{X: contentRect.X, Y: contentRect.Y, W: titleW, H: contentRect.H}, canvas.Theme().FontSize, core.TextLeft, textColor)
	}
	canvas.Text(valStr, core.Rect{X: contentRect.X + titleW, Y: contentRect.Y, W: core.MaxFloat32(0, contentRect.W-titleW), H: contentRect.H}, canvas.Theme().FontSize, core.TextRight, valColor)
}

func (sb *SpinBox) zoneAt(x, y float32) uint8 {
	if !sb.Bounds().Contains(x, y) {
		return 0
	}
	minusRect, plusRect := sb.buttonRects()
	if minusRect.Contains(x, y) {
		return 1
	}
	if plusRect.Contains(x, y) {
		return 2
	}
	return 0
}

// Handle processes stepper clicks, scroll wheel, and keyboard value adjustments; implements [core.Component].
func (sb *SpinBox) Handle(event core.Event) bool {
	if !sb.Enabled() {
		return false
	}
	switch event.Type {
	case core.PointerMove:
		z := sb.zoneAt(event.X, event.Y)
		if z != sb.hoverZone {
			sb.hoverZone = z
			sb.InvalidatePaint()
		}
		return true
	case core.PointerDown:
		if event.Button == core.MouseLeft && sb.Bounds().Contains(event.X, event.Y) {
			sb.pressZone = sb.zoneAt(event.X, event.Y)
			sb.InvalidatePaint()
			return true
		}
	case core.PointerUp:
		if event.Button == core.MouseLeft && sb.Pressed() {
			z := sb.zoneAt(event.X, event.Y)
			pressed := sb.pressZone
			sb.pressZone = 0
			sb.InvalidatePaint()
			if z != 0 && z == pressed {
				switch z {
				case 1:
					sb.Decrement()
				case 2:
					sb.Increment()
				}
				return true
			}
			return true
		}
	case core.PointerScroll:
		delta := event.Scroll.Y
		if delta == 0 {
			delta = event.Scroll.X
		}
		if delta > 0 {
			sb.Increment()
			return true
		} else if delta < 0 {
			sb.Decrement()
			return true
		}
	case core.KeyDown:
		minimum, maximum := sb.bounds()
		switch event.Key {
		case core.KeyUpArrow, core.KeyRightArrow, core.KeyEqual:
			sb.Increment()
			return true
		case core.KeyDownArrow, core.KeyLeftArrow, core.KeyMinus:
			sb.Decrement()
			return true
		case core.KeyPageUp:
			sb.SetValue(sb.Value + sb.stepSize()*10)
			return true
		case core.KeyPageDown:
			sb.SetValue(sb.Value - sb.stepSize()*10)
			return true
		case core.KeyHome:
			sb.SetValue(minimum)
			return true
		case core.KeyEnd:
			sb.SetValue(maximum)
			return true
		}
	}
	return sb.State.Handle(event)
}
