package widgets

import (
	"fmt"
	"strconv"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
)

// CalendarDate identifies a civil calendar day independent of time-of-day.
type CalendarDate struct {
	Year  int
	Month time.Month
	Day   int
}

// DateFromTime extracts a [CalendarDate] from t.
func DateFromTime(t time.Time) CalendarDate {
	y, m, d := t.Date()
	return CalendarDate{Year: y, Month: m, Day: d}
}

// IsZero reports whether d is unset.
func (d CalendarDate) IsZero() bool {
	return d.Year == 0 && d.Month == 0 && d.Day == 0
}

// Time converts d to midnight in loc (or time.Local if loc is nil).
func (d CalendarDate) Time(loc *time.Location) time.Time {
	if loc == nil {
		loc = time.Local
	}
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, loc)
}

var defaultRussianMonths = [12]string{
	"Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
	"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
}

var defaultRussianWeekdays = [7]string{"Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"}

// MiniCalendar is a compact monthly calendar picker with "< >" month navigation,
// a Monday-first (Пн–Вс) grid, and optional per-day indicator dots.
type MiniCalendar struct {
	core.State
	Month      time.Time
	Selected   CalendarDate
	Today      CalendarDate
	DayDots    map[CalendarDate][]core.Color
	Weekdays   [7]string
	MonthNames [12]string
	OnSelect   func(CalendarDate)
	OnMonth    func(year int, month time.Month)

	hoveredCell int
	pressedCell int
}

const (
	calHitNone = -1
	calHitPrev = -2
	calHitNext = -3
)

// NewMiniCalendar creates a [MiniCalendar] showing initial's month and selection.
func NewMiniCalendar(initial time.Time, onSelect func(CalendarDate)) *MiniCalendar {
	now := time.Now()
	if initial.IsZero() {
		initial = now
	}
	first := time.Date(initial.Year(), initial.Month(), 1, 0, 0, 0, 0, initial.Location())
	mc := &MiniCalendar{
		Month:       first,
		Selected:    DateFromTime(initial),
		Today:       DateFromTime(now),
		Weekdays:    defaultRussianWeekdays,
		MonthNames:  defaultRussianMonths,
		OnSelect:    onSelect,
		hoveredCell: calHitNone,
		pressedCell: calHitNone,
	}
	mc.Init(mc)
	mc.SetFocusable(true)
	return mc
}

func (mc *MiniCalendar) displayMonth() time.Time {
	if mc.Month.IsZero() {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}
	return time.Date(mc.Month.Year(), mc.Month.Month(), 1, 0, 0, 0, 0, mc.Month.Location())
}

// SetMonth switches the displayed month, invalidates paint, and invokes [MiniCalendar.OnMonth].
func (mc *MiniCalendar) SetMonth(year int, month time.Month) {
	loc := mc.Month.Location()
	if loc == nil {
		loc = time.Local
	}
	next := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	if !mc.Month.IsZero() && mc.Month.Year() == next.Year() && mc.Month.Month() == next.Month() {
		return
	}
	mc.Month = next
	mc.InvalidatePaint()
	if mc.OnMonth != nil {
		mc.OnMonth(next.Year(), next.Month())
	}
}

// PrevMonth navigates to the previous calendar month.
func (mc *MiniCalendar) PrevMonth() {
	m := mc.displayMonth().AddDate(0, -1, 0)
	mc.SetMonth(m.Year(), m.Month())
}

// NextMonth navigates to the next calendar month.
func (mc *MiniCalendar) NextMonth() {
	m := mc.displayMonth().AddDate(0, 1, 0)
	mc.SetMonth(m.Year(), m.Month())
}

// SetSelected updates [MiniCalendar.Selected], navigates to its month if non-zero, and invalidates paint.
func (mc *MiniCalendar) SetSelected(d CalendarDate) {
	if mc.Selected == d {
		return
	}
	mc.Selected = d
	if !d.IsZero() {
		mc.SetMonth(d.Year, d.Month)
	}
	mc.InvalidatePaint()
}

// SetDayDots replaces the per-day indicator dot map and invalidates paint.
func (mc *MiniCalendar) SetDayDots(dots map[CalendarDate][]core.Color) {
	mc.DayDots = dots
	mc.InvalidatePaint()
}

// SetDayDot sets or clears the indicator dot colors for date d and invalidates paint.
func (mc *MiniCalendar) SetDayDot(d CalendarDate, colors ...core.Color) {
	if mc.DayDots == nil {
		mc.DayDots = make(map[CalendarDate][]core.Color)
	}
	if len(colors) == 0 {
		delete(mc.DayDots, d)
	} else {
		mc.DayDots[d] = append([]core.Color(nil), colors...)
	}
	mc.InvalidatePaint()
}

func (mc *MiniCalendar) gridStartDate() time.Time {
	first := mc.displayMonth()
	// Monday = 0, Tuesday = 1, ..., Sunday = 6
	offset := (int(first.Weekday()) + 6) % 7
	return first.AddDate(0, 0, -offset)
}

func (mc *MiniCalendar) cellDate(idx int) CalendarDate {
	return DateFromTime(mc.gridStartDate().AddDate(0, 0, idx))
}

func (mc *MiniCalendar) layoutRects() (header, prevBtn, nextBtn, weekdayBar, grid core.Rect, cellW, cellH float32) {
	inner := mc.Bounds().Inset(core.All(8))
	hdrH := float32(30)
	wkH := float32(22)
	header = core.Rect{X: inner.X, Y: inner.Y, W: inner.W, H: hdrH}
	btnW := float32(30)
	prevBtn = core.Rect{X: header.X, Y: header.Y, W: btnW, H: hdrH}
	nextBtn = core.Rect{X: header.X + header.W - btnW, Y: header.Y, W: btnW, H: hdrH}
	weekdayBar = core.Rect{X: inner.X, Y: header.Y + hdrH + 2, W: inner.W, H: wkH}
	gridY := weekdayBar.Y + wkH + 2
	grid = core.Rect{X: inner.X, Y: gridY, W: inner.W, H: core.MaxFloat32(0, inner.Y+inner.H-gridY)}
	cellW = grid.W / 7
	cellH = grid.H / 6
	return header, prevBtn, nextBtn, weekdayBar, grid, cellW, cellH
}

func (mc *MiniCalendar) hitCell(x, y float32) int {
	_, prevBtn, nextBtn, _, grid, cellW, cellH := mc.layoutRects()
	if prevBtn.Contains(x, y) {
		return calHitPrev
	}
	if nextBtn.Contains(x, y) {
		return calHitNext
	}
	if grid.Contains(x, y) && cellW > 0 && cellH > 0 {
		col := int((x - grid.X) / cellW)
		row := int((y - grid.Y) / cellH)
		if col >= 0 && col < 7 && row >= 0 && row < 6 {
			return row*7 + col
		}
	}
	return calHitNone
}

// Measure returns the calendar size under c; implements [core.Component].
func (mc *MiniCalendar) Measure(c core.Constraints) core.Vec2 {
	return core.MeasureWithState(&mc.State, core.Vec2{X: 254, Y: 258}, c)
}

// Paint draws the month header, weekday labels, day cells, and indicator dots; implements [core.Component].
func (mc *MiniCalendar) Paint(canvas *core.Canvas) {
	if mc.Bounds().Empty() {
		return
	}
	theme := canvas.Theme()
	if !mc.Frameless() {
		radius := mc.EffectiveCornerRadius(theme)
		canvas.RoundedRect(mc.Bounds(), radius, theme.Panel)
		canvas.RoundedBorder(mc.Bounds(), radius, 1, theme.Border)
	}

	header, prevBtn, nextBtn, weekdayBar, grid, cellW, cellH := mc.layoutRects()
	m := mc.displayMonth()
	monthName := mc.MonthNames[m.Month()-1]
	if monthName == "" {
		monthName = m.Month().String()
	}
	title := fmt.Sprintf("%s %d", monthName, m.Year())

	drawNavBtn := func(r core.Rect, glyph string, id int) {
		if mc.pressedCell == id {
			canvas.RoundedRect(r, 6, theme.ControlPressed)
		} else if mc.hoveredCell == id {
			canvas.RoundedRect(r, 6, theme.ControlHover)
		}
		canvas.TextStyled(glyph, r, font.Spec{Size: theme.FontSize, Weight: 600}, core.TextCenter, theme.Text)
	}
	drawNavBtn(prevBtn, "<", calHitPrev)
	drawNavBtn(nextBtn, ">", calHitNext)
	titleRect := core.Rect{X: prevBtn.X + prevBtn.W, Y: header.Y, W: core.MaxFloat32(0, nextBtn.X-(prevBtn.X+prevBtn.W)), H: header.H}
	canvas.TextStyled(title, titleRect, font.Spec{Size: theme.FontSize, Weight: 600}, core.TextCenter, theme.Text)

	wkSpec := font.Spec{Size: core.MaxFloat32(11, theme.FontSize*0.82), Weight: 600}
	for col := 0; col < 7; col++ {
		lbl := mc.Weekdays[col]
		if lbl == "" {
			lbl = defaultRussianWeekdays[col]
		}
		r := core.Rect{X: weekdayBar.X + float32(col)*cellW, Y: weekdayBar.Y, W: cellW, H: weekdayBar.H}
		canvas.TextStyled(lbl, r, wkSpec, core.TextCenter, theme.MutedText)
	}

	start := mc.gridStartDate()
	daySpec := font.Spec{Size: core.MaxFloat32(12, theme.FontSize*0.92)}
	selSpec := font.Spec{Size: daySpec.Size, Weight: 600}

	for idx := 0; idx < 42; idx++ {
		row, col := idx/7, idx%7
		dayTime := start.AddDate(0, 0, idx)
		d := DateFromTime(dayTime)
		inMonth := d.Month == m.Month() && d.Year == m.Year()
		cell := core.Rect{
			X: grid.X + float32(col)*cellW,
			Y: grid.Y + float32(row)*cellH,
			W: cellW,
			H: cellH,
		}
		pill := cell.Inset(core.All(2))
		isSelected := !mc.Selected.IsZero() && d == mc.Selected
		isToday := !mc.Today.IsZero() && d == mc.Today

		if isSelected {
			canvas.RoundedRect(pill, 6, theme.Accent)
		} else if mc.pressedCell == idx {
			canvas.RoundedRect(pill, 6, theme.ControlPressed)
		} else if mc.hoveredCell == idx {
			canvas.RoundedRect(pill, 6, theme.ControlHover)
		}
		if isToday && !isSelected {
			canvas.RoundedBorder(pill, 6, 1.5, theme.Accent)
		}

		fg := theme.Text
		if isSelected {
			fg = core.RGBA(255, 255, 255, 255)
		} else if !inMonth {
			fg = theme.MutedText.WithAlpha(0.55)
		}
		dots := mc.DayDots[d]
		textRect := pill
		if len(dots) > 0 {
			textRect.H = core.MaxFloat32(0, pill.H-6)
		}
		spec := daySpec
		if isSelected || isToday {
			spec = selSpec
		}
		canvas.TextStyled(strconv.Itoa(d.Day), textRect, spec, core.TextCenter, fg)

		if len(dots) > 0 {
			n := min(len(dots), 3)
			dotSize := float32(4)
			dotGap := float32(2.5)
			totalW := float32(n)*dotSize + float32(n-1)*dotGap
			startX := pill.X + (pill.W-totalW)*0.5
			dotY := pill.Y + pill.H - dotSize - 2
			for i := 0; i < n; i++ {
				colDot := dots[i]
				if isSelected {
					colDot = core.RGBA(255, 255, 255, 220)
				}
				canvas.RoundedRect(core.Rect{
					X: startX + float32(i)*(dotSize+dotGap),
					Y: dotY,
					W: dotSize,
					H: dotSize,
				}, dotSize*0.5, colDot)
			}
		}
	}
}

func (mc *MiniCalendar) selectDate(d CalendarDate) {
	mc.Selected = d
	if d.Year != mc.displayMonth().Year() || d.Month != mc.displayMonth().Month() {
		mc.SetMonth(d.Year, d.Month)
	} else {
		mc.InvalidatePaint()
	}
	if mc.OnSelect != nil {
		mc.OnSelect(d)
	}
}

// Handle processes pointer clicks and keyboard date navigation; implements [core.Component].
func (mc *MiniCalendar) Handle(event core.Event) bool {
	if !mc.Enabled() {
		return false
	}
	switch event.Type {
	case core.PointerMove:
		hit := mc.hitCell(event.X, event.Y)
		if hit != mc.hoveredCell {
			mc.hoveredCell = hit
			mc.InvalidatePaint()
		}
		return false
	case core.PointerDown:
		if event.Button == core.MouseLeft {
			hit := mc.hitCell(event.X, event.Y)
			if hit != calHitNone {
				mc.pressedCell = hit
				mc.InvalidatePaint()
				return true
			}
		}
	case core.PointerUp:
		if event.Button == core.MouseLeft && mc.pressedCell != calHitNone {
			pressed := mc.pressedCell
			mc.pressedCell = calHitNone
			mc.InvalidatePaint()
			if mc.hitCell(event.X, event.Y) == pressed {
				switch pressed {
				case calHitPrev:
					mc.PrevMonth()
				case calHitNext:
					mc.NextMonth()
				default:
					if pressed >= 0 && pressed < 42 {
						mc.selectDate(mc.cellDate(pressed))
					}
				}
			}
			return true
		}
	case core.PointerCancel:
		if mc.pressedCell != calHitNone {
			mc.pressedCell = calHitNone
			mc.InvalidatePaint()
		}
		return false
	case core.KeyDown:
		cur := mc.Selected
		if cur.IsZero() {
			cur = DateFromTime(mc.displayMonth())
		}
		switch event.Key {
		case core.KeyLeftArrow:
			mc.selectDate(DateFromTime(cur.Time(time.Local).AddDate(0, 0, -1)))
			return true
		case core.KeyRightArrow:
			mc.selectDate(DateFromTime(cur.Time(time.Local).AddDate(0, 0, 1)))
			return true
		case core.KeyUpArrow:
			mc.selectDate(DateFromTime(cur.Time(time.Local).AddDate(0, 0, -7)))
			return true
		case core.KeyDownArrow:
			mc.selectDate(DateFromTime(cur.Time(time.Local).AddDate(0, 0, 7)))
			return true
		case core.KeyEnter, core.KeySpace:
			if mc.OnSelect != nil && !mc.Selected.IsZero() {
				mc.OnSelect(mc.Selected)
			}
			return true
		}
	}
	return mc.State.Handle(event)
}
