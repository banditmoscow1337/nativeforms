package widgets

import (
	"math"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
)

// FrameStripItem describes one animation frame card in a horizontal FrameStrip.
type FrameStripItem struct {
	ID        string
	Header    string
	Title     string
	Thumbnail *core.ImageResource
}

// FrameStrip renders a horizontal scrollable timeline of animation frame cards
// with thumbnails, active frame highlight, and playback indicator.
type FrameStrip struct {
	core.State
	Items         []FrameStripItem
	SelectedIndex int
	PlayingIndex  int
	CardWidth     float32
	CardHeight    float32
	Gap           float32
	ScrollX       float32
	OnSelect      func(index int)
	hoveredIdx    int
}

// NewFrameStrip creates a [FrameStrip] timeline widget.
func NewFrameStrip(onSelect func(index int)) *FrameStrip {
	fs := &FrameStrip{
		PlayingIndex: -1,
		CardWidth:    88,
		CardHeight:   76,
		Gap:          7,
		OnSelect:     onSelect,
		hoveredIdx:   -1,
	}
	fs.Init(fs)
	fs.SetFocusable(true)
	fs.SetClip(true)
	fs.SetMinimumSize(core.Vec2{X: 180, Y: 84})
	return fs
}

// SetItems replaces the timeline frames, clamps [FrameStrip.SelectedIndex], updates [FrameStrip.PlayingIndex], and invalidates paint.
func (fs *FrameStrip) SetItems(items []FrameStripItem, selectedIndex, playingIndex int) {
	fs.Items = append(fs.Items[:0], items...)
	if len(fs.Items) > 0 {
		fs.SelectedIndex = min(max(0, selectedIndex), len(fs.Items)-1)
	} else {
		fs.SelectedIndex = 0
	}
	fs.PlayingIndex = playingIndex
	fs.InvalidatePaint()
}

func (fs *FrameStrip) cardW() float32 {
	if fs.CardWidth > 0 {
		return fs.CardWidth
	}
	return 88
}

func (fs *FrameStrip) cardH() float32 {
	if fs.CardHeight > 0 {
		return fs.CardHeight
	}
	return 76
}

func (fs *FrameStrip) maxScrollX() float32 {
	n := len(fs.Items)
	if n == 0 {
		return 0
	}
	totalW := float32(n)*fs.cardW() + float32(max(0, n-1))*fs.Gap + 16
	return core.MaxFloat32(0, totalW-fs.Bounds().W)
}

// ScrollIntoView scrolls horizontally to bring frame card index into view.
func (fs *FrameStrip) ScrollIntoView(index int) {
	if index < 0 || index >= len(fs.Items) || fs.Bounds().Empty() {
		return
	}
	stride := fs.cardW() + fs.Gap
	left := 8 + float32(index)*stride
	right := left + fs.cardW() + 8
	if left < fs.ScrollX {
		fs.ScrollX = core.MaxFloat32(0, left-8)
		fs.InvalidatePaint()
	} else if right > fs.ScrollX+fs.Bounds().W {
		fs.ScrollX = core.MinFloat32(fs.maxScrollX(), right-fs.Bounds().W)
		fs.InvalidatePaint()
	}
}

// Measure returns the frame strip size under constraints; implements [core.Component].
func (fs *FrameStrip) Measure(constraints core.Constraints) core.Vec2 {
	return core.MeasureWithState(&fs.State, core.Vec2{X: 320, Y: fs.cardH() + 10}, constraints)
}

func (fs *FrameStrip) indexAt(x, y float32) int {
	if !fs.Bounds().Contains(x, y) || len(fs.Items) == 0 {
		return -1
	}
	cw := fs.cardW()
	stride := cw + fs.Gap
	relX := x - (fs.Bounds().X + 8) + fs.ScrollX
	if relX < 0 {
		return -1
	}
	idx := int(math.Floor(float64(relX / stride)))
	if idx < 0 || idx >= len(fs.Items) || relX-float32(idx)*stride > cw {
		return -1
	}
	return idx
}

// Paint draws visible frame cards, thumbnails, playback badges, and scrollbar; implements [core.Component].
func (fs *FrameStrip) Paint(canvas *core.Canvas) {
	if fs.Bounds().Empty() {
		return
	}
	fs.ScrollX = core.ClampFloat32(fs.ScrollX, 0, fs.maxScrollX())
	cw := fs.cardW()
	ch := core.MinFloat32(fs.cardH(), core.MaxFloat32(56, fs.Bounds().H-8))
	stride := cw + fs.Gap
	hdrSpec := font.Spec{Size: core.MaxFloat32(9, canvas.Theme().FontSize*0.64)}
	titleSpec := font.Spec{Size: core.MaxFloat32(9.5, canvas.Theme().FontSize*0.68), Weight: 550}
	cyan := core.RGBA(129, 203, 210, 255)

	canvas.PushClip(fs.Bounds())
	defer canvas.PopClip()

	for i, item := range fs.Items {
		x := fs.Bounds().X + 8 + float32(i)*stride - fs.ScrollX
		if x+cw < fs.Bounds().X || x > fs.Bounds().X+fs.Bounds().W {
			continue
		}
		card := core.Rect{X: x, Y: fs.Bounds().Y + 4, W: cw, H: ch}
		selected := i == fs.SelectedIndex
		playing := i == fs.PlayingIndex
		bg := core.RGBA(17, 24, 33, 255)
		border := canvas.Theme().Border
		if selected {
			bg = canvas.Theme().Accent.WithAlpha(0.1)
			border = canvas.Theme().Accent
		} else if i == fs.hoveredIdx && fs.Hovered() {
			bg = canvas.Theme().ControlHover
		}
		canvas.RoundedRect(card, 6, bg)
		canvas.RoundedBorder(card, 6, 1, border)
		if playing {
			canvas.RoundedBorder(card.Inset(core.All(2)), 4, 1, cyan)
			canvas.TextStyled("▶", core.Rect{X: card.X + card.W - 16, Y: card.Y + 2, W: 12, H: 12}, hdrSpec, core.TextRight, cyan)
		}

		// Header (01 · Z 23)
		hdrRect := core.Rect{X: card.X + 5, Y: card.Y + 3, W: card.W - 18, H: 13}
		canvas.TextStyled(item.Header, hdrRect, hdrSpec, core.TextLeft, canvas.Theme().MutedText)

		// 64x38 Thumbnail
		thumbH := core.MaxFloat32(28, ch-34)
		thumbRect := core.Rect{X: card.X + (card.W-64)*0.5, Y: card.Y + 16, W: 64, H: thumbH}
		if item.Thumbnail != nil && item.Thumbnail.Width() > 0 && item.Thumbnail.Height() > 0 {
			scale := core.MinFloat32(thumbRect.W/float32(item.Thumbnail.Width()), thumbRect.H/float32(item.Thumbnail.Height()))
			tw := float32(item.Thumbnail.Width()) * scale
			th := float32(item.Thumbnail.Height()) * scale
			dst := core.Rect{
				X: thumbRect.X + (thumbRect.W-tw)*0.5,
				Y: thumbRect.Y + (thumbRect.H-th)*0.5,
				W: tw,
				H: th,
			}
			canvas.Image(item.Thumbnail, dst, core.Rect{}, core.RGBA(255, 255, 255, 255), core.FilterNearest)
		}

		// Bottom title
		titleRect := core.Rect{X: card.X + 5, Y: card.Y + card.H - 16, W: card.W - 10, H: 14}
		titleColor := canvas.Theme().Text
		if selected {
			titleColor = canvas.Theme().Accent
		}
		canvas.TextStyled(fs.EllipsizeText(item.Title, titleRect.W, titleSpec), titleRect, titleSpec, core.TextCenter, titleColor)
	}

	// Horizontal scrollbar indicator
	maxX := fs.maxScrollX()
	if maxX > 0 && fs.Bounds().W > 0 {
		totalW := float32(len(fs.Items))*stride + 16
		barW := core.MaxFloat32(24, fs.Bounds().W*(fs.Bounds().W/totalW))
		barX := fs.Bounds().X + (fs.Bounds().W-barW)*(fs.ScrollX/maxX)
		canvas.RoundedRect(core.Rect{X: barX, Y: fs.Bounds().Y + fs.Bounds().H - 3, W: barW, H: 2.5}, 1.2, canvas.Theme().Border)
	}
}

// Handle processes frame clicks, horizontal wheel scrolling, and Left/Right navigation; implements [core.Component].
func (fs *FrameStrip) Handle(event core.Event) bool {
	if !fs.Enabled() || len(fs.Items) == 0 {
		return false
	}
	switch event.Type {
	case core.PointerMove:
		idx := fs.indexAt(event.X, event.Y)
		if idx != fs.hoveredIdx {
			fs.hoveredIdx = idx
			fs.InvalidatePaint()
		}
		return idx >= 0
	case core.PointerDown:
		if event.Button == core.MouseLeft && fs.Bounds().Contains(event.X, event.Y) {
			if idx := fs.indexAt(event.X, event.Y); idx >= 0 {
				fs.SelectedIndex = idx
				fs.InvalidatePaint()
				if fs.OnSelect != nil {
					fs.OnSelect(idx)
				}
				return true
			}
		}
	case core.PointerScroll:
		maxX := fs.maxScrollX()
		if maxX <= 0 {
			return false
		}
		delta := event.Scroll.X
		if delta == 0 {
			delta = event.Scroll.Y
		}
		next := core.ClampFloat32(fs.ScrollX-delta*36, 0, maxX)
		if next != fs.ScrollX {
			fs.ScrollX = next
			fs.InvalidatePaint()
			return true
		}
	case core.KeyDown:
		switch event.Key {
		case core.KeyLeftArrow:
			if fs.SelectedIndex > 0 {
				fs.SelectedIndex--
				fs.ScrollIntoView(fs.SelectedIndex)
				if fs.OnSelect != nil {
					fs.OnSelect(fs.SelectedIndex)
				}
				return true
			}
		case core.KeyRightArrow:
			if fs.SelectedIndex+1 < len(fs.Items) {
				fs.SelectedIndex++
				fs.ScrollIntoView(fs.SelectedIndex)
				if fs.OnSelect != nil {
					fs.OnSelect(fs.SelectedIndex)
				}
				return true
			}
		}
	}
	return fs.State.Handle(event)
}
