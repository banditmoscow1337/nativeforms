package widgets

import (
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
)

// LayerItem describes a single slice/layer row inside a LayerList widget.
type LayerItem struct {
	ID        string
	Name      string
	Meta      string
	Visible   bool
	Locked    bool
	Opacity   float32
	Thumbnail *core.ImageResource
}

// LayerList renders a scrollable stack of sprite/document layers from top to
// bottom (or in custom order) with per-row visibility toggle, 32x32 pixel
// thumbnail over a checkerboard background, two-line name/meta info, and lock toggle.
type LayerList struct {
	core.State
	Items          []LayerItem
	SelectedIndex  int
	RowHeight      float32
	ScrollY        float32
	OnSelect       func(index int)
	OnToggleVis    func(index int)
	OnToggleLock   func(index int)
	hoveredRow     int
	hoveredSubZone uint8 // 0=row, 1=eye, 2=lock
}

// NewLayerList creates a [LayerList] widget for managing stacked layers.
func NewLayerList(onSelect func(index int)) *LayerList {
	ll := &LayerList{
		RowHeight:  48,
		OnSelect:   onSelect,
		hoveredRow: -1,
	}
	ll.Init(ll)
	ll.SetFocusable(true)
	ll.SetClip(true)
	ll.SetMinimumSize(core.Vec2{X: 160, Y: 80})
	return ll
}

func (ll *LayerList) rowH() float32 {
	if ll.RowHeight > 0 {
		return ll.RowHeight
	}
	return 48
}

// SetItems replaces the displayed layers, clamps [LayerList.SelectedIndex], and invalidates paint.
func (ll *LayerList) SetItems(items []LayerItem, selectedIndex int) {
	ll.Items = append(ll.Items[:0], items...)
	if len(ll.Items) > 0 {
		ll.SelectedIndex = min(max(0, selectedIndex), len(ll.Items)-1)
	} else {
		ll.SelectedIndex = 0
	}
	ll.InvalidatePaint()
}

// ScrollIntoView scrolls minimally to bring layer index into the visible viewport.
func (ll *LayerList) ScrollIntoView(index int) {
	if index < 0 || index >= len(ll.Items) || ll.Bounds().Empty() {
		return
	}
	rh := ll.rowH()
	top := float32(index) * rh
	bottom := top + rh
	if top < ll.ScrollY {
		ll.ScrollY = top
		ll.InvalidatePaint()
	} else if bottom > ll.ScrollY+ll.Bounds().H {
		ll.ScrollY = core.MaxFloat32(0, bottom-ll.Bounds().H)
		ll.InvalidatePaint()
	}
}

func (ll *LayerList) maxScrollY() float32 {
	return core.MaxFloat32(0, float32(len(ll.Items))*ll.rowH()-ll.Bounds().H)
}

// Measure computes the layer list size from its item count under constraints; implements [core.Component].
func (ll *LayerList) Measure(constraints core.Constraints) core.Vec2 {
	h := core.MinFloat32(360, core.MaxFloat32(80, float32(len(ll.Items))*ll.rowH()))
	return core.MeasureWithState(&ll.State, core.Vec2{X: 220, Y: h}, constraints)
}

func (ll *LayerList) hitRow(x, y float32) (row int, zone uint8) {
	if !ll.Bounds().Contains(x, y) || len(ll.Items) == 0 {
		return -1, 0
	}
	rh := ll.rowH()
	row = int((y - ll.Bounds().Y + ll.ScrollY) / rh)
	if row < 0 || row >= len(ll.Items) {
		return -1, 0
	}
	relX := x - ll.Bounds().X
	if relX >= 4 && relX <= 30 {
		return row, 1 // visibility toggle
	}
	if relX >= ll.Bounds().W-32 && relX <= ll.Bounds().W-4 {
		return row, 2 // lock toggle
	}
	return row, 0
}

// Paint draws visible layer rows, visibility/lock toggles, thumbnails, and scrollbar; implements [core.Component].
func (ll *LayerList) Paint(canvas *core.Canvas) {
	if ll.Bounds().Empty() {
		return
	}
	ll.ScrollY = core.ClampFloat32(ll.ScrollY, 0, ll.maxScrollY())
	rh := ll.rowH()
	canvas.PushClip(ll.Bounds())
	defer canvas.PopClip()

	chk := core.SharedCheckerboardResource()
	nameSpec := font.Spec{Size: core.MaxFloat32(11, canvas.Theme().FontSize*0.78), Weight: 550}
	metaSpec := font.Spec{Size: core.MaxFloat32(9.5, canvas.Theme().FontSize*0.66)}
	iconSpec := font.Spec{Size: core.MaxFloat32(11, canvas.Theme().FontSize*0.76), Weight: 700}

	for i, item := range ll.Items {
		y := ll.Bounds().Y + float32(i)*rh - ll.ScrollY
		if y+rh < ll.Bounds().Y || y > ll.Bounds().Y+ll.Bounds().H {
			continue
		}
		rowRect := core.Rect{X: ll.Bounds().X + 4, Y: y + 2, W: core.MaxFloat32(0, ll.Bounds().W-8), H: rh - 4}
		selected := i == ll.SelectedIndex
		if selected {
			canvas.RoundedRect(rowRect, 7, canvas.Theme().Accent.WithAlpha(0.1))
			canvas.RoundedBorder(rowRect, 7, 1, canvas.Theme().Accent.WithAlpha(0.45))
		} else if i == ll.hoveredRow && ll.Hovered() {
			canvas.RoundedRect(rowRect, 7, canvas.Theme().ControlHover)
		}

		// 1. Visibility eye button
		eyeRect := core.Rect{X: rowRect.X + 4, Y: rowRect.Y + (rowRect.H-24)*0.5, W: 22, H: 24}
		if i == ll.hoveredRow && ll.hoveredSubZone == 1 {
			canvas.RoundedRect(eyeRect, 4, core.RGBA(255, 255, 255, 20))
		}
		eyeSymbol := "◉"
		eyeColor := canvas.Theme().Text
		if !item.Visible {
			eyeSymbol = "○"
			eyeColor = canvas.Theme().MutedText.WithAlpha(0.55)
		}
		canvas.TextStyled(eyeSymbol, eyeRect, iconSpec, core.TextCenter, eyeColor)

		// 2. 32x32 Thumbnail over checkerboard
		thumbRect := core.Rect{X: eyeRect.X + eyeRect.W + 5, Y: rowRect.Y + (rowRect.H-32)*0.5, W: 32, H: 32}
		if chk != nil {
			canvas.Image(chk, thumbRect, core.Rect{}, core.RGBA(255, 255, 255, 255), core.FilterNearest)
		} else {
			canvas.Rect(thumbRect, core.RGBA(16, 21, 29, 255))
		}
		if item.Thumbnail != nil && item.Thumbnail.Width() > 0 && item.Thumbnail.Height() > 0 {
			scale := core.MinFloat32(30.0/float32(item.Thumbnail.Width()), 30.0/float32(item.Thumbnail.Height()))
			tw := float32(item.Thumbnail.Width()) * scale
			th := float32(item.Thumbnail.Height()) * scale
			dst := core.Rect{
				X: thumbRect.X + (thumbRect.W-tw)*0.5,
				Y: thumbRect.Y + (thumbRect.H-th)*0.5,
				W: tw,
				H: th,
			}
			alpha := core.ClampFloat32(item.Opacity, 0, 1)
			if !item.Visible {
				alpha *= 0.35
			}
			canvas.Image(item.Thumbnail, dst, core.Rect{}, core.RGBA(255, 255, 255, 255).WithAlpha(alpha), core.FilterNearest)
		}
		canvas.Border(thumbRect, 1, core.RGBA(255, 255, 255, 22))

		// 3. Lock button on the right
		lockRect := core.Rect{X: rowRect.X + rowRect.W - 26, Y: rowRect.Y + (rowRect.H-24)*0.5, W: 22, H: 24}
		if i == ll.hoveredRow && ll.hoveredSubZone == 2 {
			canvas.RoundedRect(lockRect, 4, core.RGBA(255, 255, 255, 20))
		}
		lockSymbol := "·"
		lockColor := canvas.Theme().MutedText.WithAlpha(0.4)
		if item.Locked {
			lockSymbol = "🔒"
			lockColor = canvas.Theme().AccentHover
		} else if i == ll.hoveredRow {
			lockSymbol = "🔓"
			lockColor = canvas.Theme().MutedText
		}
		canvas.TextStyled(lockSymbol, lockRect, iconSpec, core.TextCenter, lockColor)

		// 4. Info text (Name + Meta)
		infoX := thumbRect.X + thumbRect.W + 7
		infoW := core.MaxFloat32(0, lockRect.X-infoX-4)
		if infoW > 4 {
			nameColor := canvas.Theme().Text
			if !item.Visible {
				nameColor = canvas.Theme().MutedText.WithAlpha(0.45)
			}
			nameBounds := core.Rect{X: infoX, Y: rowRect.Y + 5, W: infoW, H: 18}
			metaBounds := core.Rect{X: infoX, Y: rowRect.Y + 23, W: infoW, H: 15}
			canvas.TextStyled(ll.EllipsizeText(item.Name, infoW, nameSpec), nameBounds, nameSpec, core.TextLeft, nameColor)
			canvas.TextStyled(ll.EllipsizeText(item.Meta, infoW, metaSpec), metaBounds, metaSpec, core.TextLeft, canvas.Theme().MutedText)
		}
	}

	// Scrollbar indicator
	maxY := ll.maxScrollY()
	if maxY > 0 && ll.Bounds().H > 0 {
		totalH := float32(len(ll.Items)) * rh
		barH := core.MaxFloat32(18, ll.Bounds().H*(ll.Bounds().H/totalH))
		barY := ll.Bounds().Y + (ll.Bounds().H-barH)*(ll.ScrollY/maxY)
		canvas.RoundedRect(core.Rect{X: ll.Bounds().X + ll.Bounds().W - 4, Y: barY, W: 3, H: barH}, 1.5, canvas.Theme().Border)
	}
}

// Handle processes layer selection, visibility/lock clicks, wheel scrolling, and Up/Down navigation; implements [core.Component].
func (ll *LayerList) Handle(event core.Event) bool {
	if !ll.Enabled() || len(ll.Items) == 0 {
		return false
	}
	switch event.Type {
	case core.PointerMove:
		row, zone := ll.hitRow(event.X, event.Y)
		if row != ll.hoveredRow || zone != ll.hoveredSubZone {
			ll.hoveredRow = row
			ll.hoveredSubZone = zone
			ll.InvalidatePaint()
		}
		return row >= 0
	case core.PointerDown:
		if event.Button == core.MouseLeft && ll.Bounds().Contains(event.X, event.Y) {
			row, zone := ll.hitRow(event.X, event.Y)
			if row >= 0 {
				switch zone {
				case 1:
					if ll.OnToggleVis != nil {
						ll.OnToggleVis(row)
					}
				case 2:
					if ll.OnToggleLock != nil {
						ll.OnToggleLock(row)
					}
				default:
					ll.SelectedIndex = row
					ll.InvalidatePaint()
					if ll.OnSelect != nil {
						ll.OnSelect(row)
					}
				}
				return true
			}
		}
	case core.PointerScroll:
		maxY := ll.maxScrollY()
		if maxY <= 0 {
			return false
		}
		next := core.ClampFloat32(ll.ScrollY-event.Scroll.Y*36, 0, maxY)
		if next != ll.ScrollY {
			ll.ScrollY = next
			ll.InvalidatePaint()
			return true
		}
	case core.KeyDown:
		switch event.Key {
		case core.KeyUpArrow:
			if ll.SelectedIndex > 0 {
				ll.SelectedIndex--
				ll.ScrollIntoView(ll.SelectedIndex)
				if ll.OnSelect != nil {
					ll.OnSelect(ll.SelectedIndex)
				}
				return true
			}
		case core.KeyDownArrow:
			if ll.SelectedIndex+1 < len(ll.Items) {
				ll.SelectedIndex++
				ll.ScrollIntoView(ll.SelectedIndex)
				if ll.OnSelect != nil {
					ll.OnSelect(ll.SelectedIndex)
				}
				return true
			}
		}
	}
	return ll.State.Handle(event)
}
