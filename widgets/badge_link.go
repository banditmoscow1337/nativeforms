package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// Hyperlink is a focusable clickable link widget that renders accent-colored
// text with hover/focus underline and a default "Copy Link" context menu.
type Hyperlink struct {
	core.State
	Text      string
	URL       string
	Color     core.Color
	Underline bool
	OnClick   func(url string)
}

// NewHyperlink creates a clickable [Hyperlink] with label text and activation callback.
func NewHyperlink(text, url string, onClick func(url string)) *Hyperlink {
	link := &Hyperlink{
		Text:      text,
		URL:       url,
		Underline: true,
		OnClick:   onClick,
	}
	link.Init(link)
	link.SetFocusable(true)
	link.SetContextMenuBuilder(func(_, _ float32) []core.MenuItem {
		target := link.URL
		if target == "" {
			target = link.Text
		}
		return []core.MenuItem{
			{
				ID:    "open_link",
				Label: "Open Link",
				Action: func() {
					link.Activate()
				},
			},
			{
				ID:       "copy_link",
				Label:    "Copy Link Address (" + target + ")",
				Disabled: target == "",
				Action: func() {
					if link.Manager() != nil {
						if _, write := link.Manager().ClipboardHandlers(); write != nil {
							_ = write(target)
						}
					}
				},
			},
		}
	})
	return link
}

// SetText updates the displayed link text and invalidates layout.
func (link *Hyperlink) SetText(text string) {
	if link.Text == text {
		return
	}
	link.Text = text
	link.InvalidateLayout()
}

// SetURL updates the target URL passed to [Hyperlink.OnClick].
func (link *Hyperlink) SetURL(url string) {
	link.URL = url
}

// Activate invokes [Hyperlink.OnClick] with [Hyperlink.URL] when enabled.
func (link *Hyperlink) Activate() {
	if !link.Enabled() {
		return
	}
	if link.OnClick != nil {
		link.OnClick(link.URL)
	}
}

// MeasureTextSize implements [core.TextSizeMeasurer].
func (link *Hyperlink) MeasureTextSize() core.Vec2 {
	theme := link.State.Theme()
	sz := link.MeasureText(link.Text, font.Spec{Size: theme.FontSize})
	return core.Vec2{X: sz.X + 8, Y: core.MaxFloat32(sz.Y+8, theme.FontSize*1.4)}
}

// Measure implements [core.Component].
func (link *Hyperlink) Measure(constraints core.Constraints) core.Vec2 {
	return core.MeasureWithState(&link.State, link.MeasureTextSize(), constraints)
}

// Paint implements [core.Component], rendering the link text and underline.
func (link *Hyperlink) Paint(canvas *core.Canvas) {
	if link.Bounds().Empty() {
		return
	}
	color := link.Color
	if color.A <= 0 {
		color = canvas.Theme().Accent
		if link.Hovered() || link.Focused() {
			color = canvas.Theme().AccentHover
		}
	}
	if !link.Enabled() {
		color = canvas.Theme().MutedText
	}
	inner := link.Bounds().Inset(core.Symmetric(4, 2))
	canvas.Text(link.Text, inner, canvas.Theme().FontSize, core.TextLeft, color)
	if (link.Underline || link.Hovered() || link.Focused()) && link.Text != "" {
		tw := core.MinFloat32(inner.W, link.TextWidth(link.Text, font.Spec{Size: canvas.Theme().FontSize}))
		lineY := link.Bounds().Y + link.Bounds().H - 3
		canvas.Line(core.Vec2{X: inner.X, Y: lineY}, core.Vec2{X: inner.X + tw, Y: lineY}, 1, color)
	}
	if link.Focused() && !link.Frameless() {
		canvas.RoundedBorder(link.Bounds(), link.EffectiveCornerRadius(canvas.Theme()), 1, canvas.Theme().Accent)
	}
}

// Handle implements [core.Component], activating the link on click, Enter, or Space.
func (link *Hyperlink) Handle(event core.Event) bool {
	return handleControlActivation(&link.State, event, link.Activate)
}

// Badge renders a compact pill-shaped status or count indicator fitted to its text.
type Badge struct {
	core.State
	Text       string
	Color      core.Color
	Background core.Color
	Border     core.Color
	FontSize   float32
}

// NewBadge creates a compact pill [Badge] displaying text.
func NewBadge(text string, background ...core.Color) *Badge {
	b := &Badge{Text: text}
	if len(background) > 0 {
		b.Background = background[0]
	}
	b.Init(b)
	b.SetAutoSize(true)
	return b
}

// SetText updates the badge text and invalidates layout.
func (b *Badge) SetText(text string) {
	if b.Text == text {
		return
	}
	b.Text = text
	b.InvalidateLayout()
}

// SetBackground sets the badge pill fill color and invalidates paint.
func (b *Badge) SetBackground(color core.Color) {
	if b.Background == color {
		return
	}
	b.Background = color
	b.InvalidatePaint()
}

func (b *Badge) fontSpec() font.Spec {
	size := b.FontSize
	if size <= 0 {
		size = b.Theme().FontSize * 0.8
	}
	return font.Spec{Size: size, Weight: 700}
}

// MeasureTextSize implements [core.TextSizeMeasurer].
func (b *Badge) MeasureTextSize() core.Vec2 {
	spec := b.fontSpec()
	sz := b.MeasureText(b.Text, spec)
	h := core.MaxFloat32(22, sz.Y+8)
	return core.Vec2{X: core.MaxFloat32(h, sz.X+16), Y: h}
}

// Measure implements [core.Component].
func (b *Badge) Measure(constraints core.Constraints) core.Vec2 {
	return core.MeasureWithState(&b.State, b.MeasureTextSize(), constraints)
}

// Paint implements [core.Component], rendering the pill background, border, and centered text.
func (b *Badge) Paint(canvas *core.Canvas) {
	if b.Bounds().Empty() {
		return
	}
	bg := b.Background
	if bg.A <= 0 {
		bg = canvas.Theme().Accent.WithAlpha(0.25)
	}
	border := b.Border
	if border.A <= 0 {
		border = canvas.Theme().Accent
	}
	fg := b.Color
	if fg.A <= 0 {
		fg = canvas.Theme().Text
	}
	radius := b.Bounds().H * 0.5
	if b.CornerRadius() > 0 {
		radius = b.CornerRadius()
	}
	if !b.Frameless() {
		canvas.RoundedRect(b.Bounds(), radius, bg)
		canvas.RoundedBorder(b.Bounds(), radius, 1, border)
	}
	canvas.TextStyled(b.Text, b.Bounds().Inset(core.Symmetric(6, 2)), b.fontSpec(), core.TextCenter, fg)
}
