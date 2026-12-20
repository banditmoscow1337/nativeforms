package widgets

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/banditmoscow1337/nativeforms/core"
)

// ParseTime parses a 24-hour "HH:MM" (or "H:MM") string.
func ParseTime(s string) (hour, minute int, ok bool) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	m, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

// TimePicker is a compact HH:MM selector supporting 5/15-minute stepping,
// quick preset chips ("09:00", "13:00", "19:00"), and manual HH:MM input.
type TimePicker struct {
	core.State
	Hour        int
	Minute      int
	StepMinutes int
	Presets     []string
	OnChange    func(hour, minute int)

	input       *TextField
	decMinBtn   *Button
	incMinBtn   *Button
	decHourBtn  *Button
	incHourBtn  *Button
	presetWrap  *Wrap
	presetChips []*Chip
	syncing     bool
}

// NewTimePicker creates a [TimePicker] initialized to hour:minute (24-hour).
func NewTimePicker(hour, minute int, onChange func(hour, minute int)) *TimePicker {
	p := &TimePicker{
		Hour:        normalizeHour(hour),
		Minute:      normalizeMinute(minute),
		StepMinutes: 15,
		Presets:     []string{"09:00", "13:00", "19:00"},
		OnChange:    onChange,
	}
	p.Init(p)

	p.input = NewTextField(p.TimeString(), func(val string) {
		if p.syncing {
			return
		}
		if h, m, ok := ParseTime(val); ok {
			p.applyTime(h, m, false)
		}
	})
	p.input.Placeholder = "HH:MM"
	p.input.SetMinimumSize(core.Vec2{X: 72})
	p.input.OnSubmit = func(val string) {
		if h, m, ok := ParseTime(val); ok {
			p.applyTime(h, m, true)
		} else {
			p.syncInput()
		}
	}

	p.decHourBtn = NewButton("−1ч", func() { p.StepHour(-1) })
	p.incHourBtn = NewButton("+1ч", func() { p.StepHour(1) })
	p.decMinBtn = NewButton("−15м", func() { p.StepMinute(-1) })
	p.incMinBtn = NewButton("+15м", func() { p.StepMinute(1) })

	p.presetWrap = NewWrap(6, 6)
	p.Add(p.input, p.decHourBtn, p.incHourBtn, p.decMinBtn, p.incMinBtn, p.presetWrap)
	p.rebuildPresets()
	p.syncStepLabels()
	return p
}

func normalizeHour(h int) int {
	h %= 24
	if h < 0 {
		h += 24
	}
	return h
}

func normalizeMinute(m int) int {
	m %= 60
	if m < 0 {
		m += 60
	}
	return m
}

// TimeString returns the formatted "HH:MM" representation.
func (p *TimePicker) TimeString() string {
	return fmt.Sprintf("%02d:%02d", p.Hour, p.Minute)
}

func (p *TimePicker) effectiveStep() int {
	if p.StepMinutes <= 0 {
		return 15
	}
	return p.StepMinutes
}

func (p *TimePicker) syncStepLabels() {
	step := p.effectiveStep()
	if p.decMinBtn != nil {
		p.decMinBtn.SetText(fmt.Sprintf("−%dм", step))
	}
	if p.incMinBtn != nil {
		p.incMinBtn.SetText(fmt.Sprintf("+%dм", step))
	}
}

// SetStepMinutes sets the minute-stepping increment (clamped to >= 1), updates button labels, and invalidates layout.
func (p *TimePicker) SetStepMinutes(step int) {
	if step < 1 {
		step = 1
	}
	if p.StepMinutes == step {
		return
	}
	p.StepMinutes = step
	p.syncStepLabels()
	p.InvalidateLayout()
}

// SetPresets replaces the quick-select preset chips and invalidates layout.
func (p *TimePicker) SetPresets(presets []string) {
	p.Presets = append([]string(nil), presets...)
	p.rebuildPresets()
	p.InvalidateLayout()
}

func (p *TimePicker) rebuildPresets() {
	p.presetWrap.ClearChildren()
	p.presetChips = p.presetChips[:0]
	for _, preset := range p.Presets {
		label := preset
		h, m, ok := ParseTime(label)
		chip := NewChip(label, func() {
			if ok {
				p.applyTime(h, m, true)
			}
		})
		chip.SetSelected(ok && h == p.Hour && m == p.Minute)
		p.presetChips = append(p.presetChips, chip)
		p.presetWrap.Add(chip)
	}
}

func (p *TimePicker) syncPresetSelection() {
	for i, chip := range p.presetChips {
		if i < len(p.Presets) {
			h, m, ok := ParseTime(p.Presets[i])
			chip.SetSelected(ok && h == p.Hour && m == p.Minute)
		}
	}
}

func (p *TimePicker) syncInput() {
	if p.input == nil {
		return
	}
	p.syncing = true
	p.input.SetText(p.TimeString())
	p.syncing = false
}

func (p *TimePicker) applyTime(hour, minute int, updateText bool) {
	hour = normalizeHour(hour)
	minute = normalizeMinute(minute)
	changed := hour != p.Hour || minute != p.Minute
	p.Hour = hour
	p.Minute = minute
	if updateText {
		p.syncInput()
	}
	p.syncPresetSelection()
	p.InvalidatePaint()
	if changed && p.OnChange != nil {
		p.OnChange(p.Hour, p.Minute)
	}
}

// SetTime sets the selected time to hour:minute without firing OnChange if unchanged.
func (p *TimePicker) SetTime(hour, minute int) {
	p.applyTime(hour, minute, true)
}

// StepHour adjusts the hour by delta (wrapping around 24 hours).
func (p *TimePicker) StepHour(delta int) {
	p.applyTime(p.Hour+delta, p.Minute, true)
}

// StepMinute adjusts the time by delta * StepMinutes (rolling over hours/24h).
func (p *TimePicker) StepMinute(delta int) {
	total := p.Hour*60 + p.Minute + delta*p.effectiveStep()
	total %= 24 * 60
	if total < 0 {
		total += 24 * 60
	}
	p.applyTime(total/60, total%60, true)
}

// Input returns the underlying manual HH:MM [TextField].
func (p *TimePicker) Input() *TextField { return p.input }

// Measure computes the time picker size from its input, steppers, and preset chips under c; implements [core.Component].
func (p *TimePicker) Measure(c core.Constraints) core.Vec2 {
	availW := float32(236)
	if c.HasMaxX() && c.Max.X > 16 {
		availW = core.MinFloat32(availW, c.Max.X-16)
	}
	inputH := core.MaxFloat32(32, p.Theme().ControlHeight)
	stepH := float32(28)
	wrapH := float32(0)
	if len(p.presetChips) > 0 {
		ws := p.presetWrap.Measure(core.Constraints{Max: core.Vec2{X: availW}, BoundedX: true})
		wrapH = ws.Y + 8
	}
	h := 8 + inputH + 6 + stepH + wrapH + 8
	return core.MeasureWithState(&p.State, core.Vec2{X: availW + 16, Y: h}, c)
}

// Arrange positions the text input, stepper buttons, and preset chips within bounds; implements [core.Component].
func (p *TimePicker) Arrange(bounds core.Rect) {
	p.SetBounds(bounds)
	inner := bounds.Inset(core.All(8))
	inputH := core.MaxFloat32(32, p.Theme().ControlHeight)
	stepH := float32(28)

	// Row 1: manual HH:MM input
	p.input.Arrange(core.Rect{X: inner.X, Y: inner.Y, W: inner.W, H: inputH})

	// Row 2: 4 equal stepper buttons (-1ч, +1ч, -step, +step)
	row2Y := inner.Y + inputH + 6
	gap := float32(6)
	btnW := core.MaxFloat32(0, (inner.W-gap*3)/4)
	p.decHourBtn.Arrange(core.Rect{X: inner.X, Y: row2Y, W: btnW, H: stepH})
	p.incHourBtn.Arrange(core.Rect{X: inner.X + (btnW + gap), Y: row2Y, W: btnW, H: stepH})
	p.decMinBtn.Arrange(core.Rect{X: inner.X + (btnW+gap)*2, Y: row2Y, W: btnW, H: stepH})
	p.incMinBtn.Arrange(core.Rect{X: inner.X + (btnW+gap)*3, Y: row2Y, W: btnW, H: stepH})

	// Row 3: quick preset chips
	row3Y := row2Y + stepH + 8
	remH := core.MaxFloat32(0, inner.Y+inner.H-row3Y)
	p.presetWrap.Arrange(core.Rect{X: inner.X, Y: row3Y, W: inner.W, H: remH})
}

// Paint draws the time picker panel background and border; implements [core.Component].
func (p *TimePicker) Paint(canvas *core.Canvas) {
	if p.Bounds().Empty() || p.Frameless() {
		return
	}
	theme := canvas.Theme()
	radius := p.EffectiveCornerRadius(theme)
	canvas.RoundedRect(p.Bounds(), radius, theme.Panel)
	canvas.RoundedBorder(p.Bounds(), radius, 1, theme.Border)
}
