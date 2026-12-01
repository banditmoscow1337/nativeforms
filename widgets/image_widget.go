package widgets

import "github.com/banditmoscow1337/nativeforms/core"

// ImageFit controls how an [Image] widget scales its source within its bounds.
type ImageFit uint8

const (
	ImageContain ImageFit = iota
	ImageCover
	ImageStretch
)

// Image displays a [core.ImageResource] with configurable fit and filtering.
type Image struct {
	core.State
	Source *core.ImageResource
	Fit    ImageFit
	Filter core.ImageFilter
	Tint   core.Color
}

// NewImage creates an [Image] widget displaying resource.
func NewImage(source *core.ImageResource) *Image {
	widget := &Image{Source: source, Filter: core.FilterBilinear, Tint: core.RGBA(255, 255, 255, 255)}
	widget.Init(widget)
	return widget
}

func (widget *Image) SetFit(fit ImageFit) {
	if widget.Fit != fit {
		widget.Fit = fit
		widget.InvalidatePaint()
	}
}

func (widget *Image) SetFilter(filter core.ImageFilter) {
	if widget.Filter != filter {
		widget.Filter = filter
		widget.InvalidatePaint()
	}
}

func (widget *Image) SetTint(tint core.Color) {
	if widget.Tint != tint {
		widget.Tint = tint
		widget.InvalidatePaint()
	}
}

func (widget *Image) SetImage(source *core.ImageResource) {
	if widget.Source == source {
		return
	}
	widget.Source = source
	widget.InvalidateLayout()
}

func (widget *Image) Measure(constraints core.Constraints) core.Vec2 {
	size := core.Vec2{}
	if widget.Source != nil {
		size = core.Vec2{X: float32(widget.Source.Width()), Y: float32(widget.Source.Height())}
	}
	return core.MeasureWithState(&widget.State, size, constraints)
}

func (widget *Image) Paint(canvas *core.Canvas) {
	if widget.Source == nil || widget.Bounds().Empty() {
		return
	}
	source := core.Rect{W: float32(widget.Source.Width()), H: float32(widget.Source.Height())}
	dest := widget.Bounds()
	switch widget.Fit {
	case ImageContain:
		scale := core.MinFloat32(dest.W/source.W, dest.H/source.H)
		width, height := source.W*scale, source.H*scale
		dest = core.Rect{X: dest.X + (dest.W-width)*0.5, Y: dest.Y + (dest.H-height)*0.5, W: width, H: height}
	case ImageCover:
		scale := core.MaxFloat32(dest.W/source.W, dest.H/source.H)
		width, height := dest.W/scale, dest.H/scale
		source = core.Rect{X: (source.W - width) * 0.5, Y: (source.H - height) * 0.5, W: width, H: height}
	case ImageStretch:
		// The entire source fills the layout rectangle.
	default:
		return
	}
	canvas.PushClip(widget.Bounds())
	canvas.Image(widget.Source, dest, source, widget.Tint, widget.Filter)
	canvas.PopClip()
}
