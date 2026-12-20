package widgets

import (
	"strings"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

func resolveFontSpec(spec font.Spec, fontSize, themeSize float32) font.Spec {
	if fontSize > 0 {
		spec.Size = fontSize
	}
	if spec.Size <= 0 {
		spec.Size = themeSize
	}
	return spec
}

func controlColors(state *core.State, theme *core.Theme) (background, border core.Color) {
	if state.Frameless() {
		if !state.Enabled() {
			return core.Transparent, core.Transparent
		}
		if state.Pressed() {
			return theme.ControlPressed, core.Transparent
		}
		if state.Hovered() || state.Focused() {
			return theme.ControlHover, core.Transparent
		}
		return core.Transparent, core.Transparent
	}
	background = theme.Control
	border = theme.Border
	if !state.Enabled() {
		background = theme.Disabled
	} else if state.Pressed() {
		background = theme.ControlPressed
	} else if state.Hovered() || state.Focused() {
		background = theme.ControlHover
		border = theme.Accent
	}
	return background, border
}

func paintControlSurface(canvas *core.Canvas, state *core.State) {
	background, border := controlColors(state, canvas.Theme())
	radius := state.EffectiveCornerRadius(canvas.Theme())
	if background.A > 0 {
		canvas.RoundedRect(state.Bounds(), radius, background)
	}
	if border.A > 0 {
		canvas.RoundedBorder(state.Bounds(), radius, 1, border)
	}
}

func enabledOpacity(enabled bool) float32 {
	if enabled {
		return 1
	}
	return 0.5
}

func handleControlActivation(state *core.State, event core.Event, onActivate func()) bool {
	if !state.Enabled() {
		return false
	}
	switch event.Type {
	case core.PointerDown:
		if event.Button == core.MouseLeft {
			return true
		}
	case core.PointerUp:
		if event.Button == core.MouseLeft && state.Pressed() && state.HitContains(event.X, event.Y) {
			if onActivate != nil {
				onActivate()
			}
			return true
		}
	case core.KeyDown:
		if !event.Repeat && (event.Key == core.KeyEnter || event.Key == core.KeySpace) {
			if onActivate != nil {
				onActivate()
			}
			return true
		}
	}
	return state.Handle(event)
}

// Label displays non-editable text with optional wrapping and alignment.
type Label struct {
	core.State
	Text           string
	TextFunc       func() string
	Color          core.Color
	ColorRole      core.ThemeColorRole
	Background     core.Color
	BackgroundRole core.ThemeColorRole
	Border         core.Color
	BorderRole     core.ThemeColorRole
	Padding        core.Insets
	FontSize       float32
	Font           font.Spec
	Align          core.TextAlign
	Wrap           bool
	Ellipsis       bool
	MaxLines       int

	cachedIn       string
	cachedOut      string
	cachedSize     core.Vec2
	cachedAvailW   float32
	cachedSpec     font.Spec
	cachedGen      uint64
	cachedMaxLines int
	cachedEllipsis bool
	cachedMode     uint8
}

// NewLabel creates a [Label] displaying text.
func NewLabel(text string) *Label {
	label := &Label{Text: text}
	label.Init(label)
	return label
}

// EstimateCommandCount estimates the paint command count for the label.
func (label *Label) EstimateCommandCount() (int, bool) { return 2 + len(label.Text), true }

// SetText updates the displayed text and invalidates paint or layout as needed.
func (label *Label) SetText(text string) {
	if label.Text == text {
		return
	}
	oldText := label.Text
	label.Text = text
	if !label.AutoSize() && !label.Wrap && label.MaxLines <= 0 && !label.Bounds().Empty() &&
		!strings.Contains(oldText, "\n") && !strings.Contains(text, "\n") {
		if label.Flex() > 0 || (label.PreferredSize().X > 0 && label.PreferredSize().Y > 0) {
			label.InvalidatePaint()
			return
		}
		if panel, ok := label.Parent().(*Panel); ok && panel.Direction == core.Vertical && panel.Align == core.AlignStretch {
			label.InvalidatePaint()
			return
		}
	}
	label.InvalidateLayout()
}

// SetWrap enables or disables line wrapping and invalidates layout.
func (label *Label) SetWrap(wrap bool) {
	if label.Wrap == wrap {
		return
	}
	label.Wrap = wrap
	label.cachedMode = 0
	label.InvalidateLayout()
}

// SetEllipsis enables or disables trailing ellipsis truncation and invalidates layout.
func (label *Label) SetEllipsis(ellipsis bool) {
	if label.Ellipsis == ellipsis {
		return
	}
	label.Ellipsis = ellipsis
	label.cachedMode = 0
	label.InvalidateLayout()
}

// SetMaxLines sets the maximum line count (clamped to 0 for unlimited) and invalidates layout.
func (label *Label) SetMaxLines(maxLines int) {
	if maxLines < 0 {
		maxLines = 0
	}
	if label.MaxLines == maxLines {
		return
	}
	label.MaxLines = maxLines
	label.cachedMode = 0
	label.InvalidateLayout()
}

// SetAlign sets the horizontal text alignment and invalidates paint.
func (label *Label) SetAlign(align core.TextAlign) {
	if label.Align == align {
		return
	}
	label.Align = align
	label.InvalidatePaint()
}

// SetFont updates the [font.Spec] and invalidates layout.
func (label *Label) SetFont(spec font.Spec) {
	if label.Font == spec {
		return
	}
	label.Font = spec
	label.cachedMode = 0
	label.InvalidateLayout()
}

// SetFontSize sets the explicit font size in logical pixels and invalidates layout.
func (label *Label) SetFontSize(size float32) {
	if label.FontSize == size {
		return
	}
	label.FontSize = size
	label.cachedMode = 0
	label.InvalidateLayout()
}

// SetColor sets an explicit text color, clearing [Label.ColorRole], and invalidates paint.
func (label *Label) SetColor(color core.Color) {
	if label.Color == color && label.ColorRole == core.ThemeRoleNone {
		return
	}
	label.Color = color
	label.ColorRole = core.ThemeRoleNone
	label.InvalidatePaint()
}

// SetColorRole binds the text color to a [core.ThemeColorRole] and invalidates paint.
func (label *Label) SetColorRole(role core.ThemeColorRole) {
	label.ColorRole = role
	if c, ok := label.Theme().ColorForRole(role); ok {
		label.Color = c
	}
	label.InvalidatePaint()
}

// SetBackground sets an explicit background color, clearing [Label.BackgroundRole], and invalidates paint.
func (label *Label) SetBackground(color core.Color) {
	if label.Background == color && label.BackgroundRole == core.ThemeRoleNone {
		return
	}
	label.Background = color
	label.BackgroundRole = core.ThemeRoleNone
	label.InvalidatePaint()
}

// SetBackgroundRole binds the background color to a [core.ThemeColorRole] and invalidates paint.
func (label *Label) SetBackgroundRole(role core.ThemeColorRole) {
	label.BackgroundRole = role
	if c, ok := label.Theme().ColorForRole(role); ok {
		label.Background = c
	}
	label.InvalidatePaint()
}

// SetBorder sets an explicit border color, clearing [Label.BorderRole], and invalidates paint.
func (label *Label) SetBorder(color core.Color) {
	if label.Border == color && label.BorderRole == core.ThemeRoleNone {
		return
	}
	label.Border = color
	label.BorderRole = core.ThemeRoleNone
	label.InvalidatePaint()
}

// SetBorderRole binds the border color to a [core.ThemeColorRole] and invalidates paint.
func (label *Label) SetBorderRole(role core.ThemeColorRole) {
	label.BorderRole = role
	if c, ok := label.Theme().ColorForRole(role); ok {
		label.Border = c
	}
	label.InvalidatePaint()
}

// SetPadding sets the inner padding insets and invalidates layout.
func (label *Label) SetPadding(padding core.Insets) {
	if label.Padding == padding {
		return
	}
	label.Padding = padding
	label.InvalidateLayout()
}

func (label *Label) currentText() string {
	if label.TextFunc != nil {
		return label.TextFunc()
	}
	return label.Text
}

func (label *Label) shapeTextCached(text string, availW float32, spec font.Spec, mode uint8, needSize bool) (string, core.Vec2) {
	eff := label.EffectiveFontSpec(spec)
	gen := label.FontContext().LayoutGeneration()
	if label.cachedMode == mode && label.cachedIn == text && label.cachedAvailW == availW &&
		label.cachedSpec == eff && label.cachedGen == gen &&
		label.cachedMaxLines == label.MaxLines && label.cachedEllipsis == label.Ellipsis {
		if needSize && label.cachedSize == (core.Vec2{}) && label.cachedOut != "" {
			label.cachedSize = label.MeasureText(label.cachedOut, spec)
		}
		return label.cachedOut, label.cachedSize
	}
	out := text
	switch mode {
	case 2: // wrap
		out = label.WrapText(text, availW, spec)
	case 3: // ellipsis
		out = label.EllipsizeText(text, availW, spec)
	case 4: // maxLines (with optional wrap + ellipsis)
		out = label.TruncateLines(text, availW, label.MaxLines, label.Ellipsis, spec)
	}
	var sz core.Vec2
	if needSize {
		sz = label.MeasureText(out, spec)
	}
	label.cachedMode = mode
	label.cachedIn = text
	label.cachedOut = out
	label.cachedAvailW = availW
	label.cachedSpec = eff
	label.cachedGen = gen
	label.cachedMaxLines = label.MaxLines
	label.cachedEllipsis = label.Ellipsis
	label.cachedSize = sz
	return out, sz
}

// MeasureTextSize returns the intrinsic text size including padding; implements [core.TextSizeMeasurer].
func (label *Label) MeasureTextSize() core.Vec2 {
	spec := label.fontSpec()
	text := label.currentText()
	mode := uint8(1)
	availW := float32(0)
	if label.MaximumSize().X > 0 && (label.Wrap || label.MaxLines > 0) {
		availW = core.MaxFloat32(0, label.MaximumSize().X-label.Padding.Left-label.Padding.Right)
	}
	if label.MaxLines > 0 {
		mode = 4
	} else if label.Wrap && availW > 0 {
		mode = 2
	}
	_, size := label.shapeTextCached(text, availW, spec, mode, true)
	size.X += label.Padding.Left + label.Padding.Right
	size.Y += label.Padding.Top + label.Padding.Bottom
	return size
}

// Measure computes the label size under constraints; implements [core.Component].
func (label *Label) Measure(constraints core.Constraints) core.Vec2 {
	spec := label.fontSpec()
	text := label.currentText()
	availW := core.MaxFloat32(0, constraints.Max.X-label.Padding.Left-label.Padding.Right)
	mode := uint8(1)
	if label.MaxLines > 0 {
		mode = 4
		if !constraints.HasMaxX() {
			availW = 0
		}
	} else if label.Wrap && constraints.HasMaxX() {
		mode = 2
	} else if label.Ellipsis && !label.Wrap && constraints.HasMaxX() && !label.AutoSize() {
		mode = 3
	} else {
		availW = 0
	}
	_, size := label.shapeTextCached(text, availW, spec, mode, true)
	size.X += label.Padding.Left + label.Padding.Right
	size.Y += label.Padding.Top + label.Padding.Bottom
	return core.MeasureWithState(&label.State, size, constraints)
}

func (label *Label) fontSpec() font.Spec {
	return resolveFontSpec(label.Font, label.FontSize, label.Theme().FontSize)
}

// Baseline returns the distance from the top edge to the first text baseline.
func (label *Label) Baseline() float32 {
	if fonts := label.FontContext(); fonts != nil {
		return fonts.LayoutShared("", label.EffectiveFontSpec(label.fontSpec())).Ascent + label.Padding.Top
	}
	return label.fontSpec().Size*0.85 + label.Padding.Top
}

// Paint draws the label background, border, and shaped text; implements [core.Component].
func (label *Label) Paint(canvas *core.Canvas) {
	if label.Bounds().Empty() {
		return
	}
	if !label.Frameless() {
		radius := label.EffectiveCornerRadius(canvas.Theme())
		bg := label.Background
		if bg.A <= 0 && label.BackgroundRole != core.ThemeRoleNone && canvas.Theme() != nil {
			if c, ok := canvas.Theme().ColorForRole(label.BackgroundRole); ok {
				bg = c
			}
		}
		if bg.A > 0 {
			canvas.RoundedRect(label.Bounds(), radius, bg)
		}
		bd := label.Border
		if bd.A <= 0 && label.BorderRole != core.ThemeRoleNone && canvas.Theme() != nil {
			if c, ok := canvas.Theme().ColorForRole(label.BorderRole); ok {
				bd = c
			}
		}
		if bd.A > 0 {
			canvas.RoundedBorder(label.Bounds(), radius, 1, bd)
		}
	}
	inner := label.Bounds().Inset(label.Padding)
	if inner.Empty() {
		return
	}
	spec := label.fontSpec()
	color := label.Color
	if color.A <= 0 && label.ColorRole != core.ThemeRoleNone && canvas.Theme() != nil {
		if c, ok := canvas.Theme().ColorForRole(label.ColorRole); ok {
			color = c
		}
	}
	if color.A <= 0 {
		color = canvas.Theme().Text
	}
	if !label.Enabled() {
		color = canvas.Theme().Disabled
	}
	text := label.currentText()
	if label.MaxLines > 0 {
		text, _ = label.shapeTextCached(text, inner.W, spec, 4, false)
	} else if label.Wrap {
		text, _ = label.shapeTextCached(text, inner.W, spec, 2, false)
	} else if label.Ellipsis {
		text, _ = label.shapeTextCached(text, inner.W, spec, 3, false)
	}
	canvas.TextStyled(text, inner, spec, label.Align, color)
}

// ApplyTheme updates role-bound colors from next; implements [core.ThemeApplier].
func (l *Label) ApplyTheme(_, next core.Theme) {
	if c, ok := next.ColorForRole(l.ColorRole); ok {
		l.Color = c
	}
	if c, ok := next.ColorForRole(l.BackgroundRole); ok {
		l.Background = c
	}
	if c, ok := next.ColorForRole(l.BorderRole); ok {
		l.Border = c
	}
}
