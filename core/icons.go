package core

// IconSize is the fixed logical width and height of an icon slot so text
// remains aligned across rows with different source image sizes. The resource
// itself is never resized or copied.
const IconSize float32 = 20

// IconGap is the logical spacing placed between an icon slot and its label.
const IconGap float32 = 8

// IconWidth returns [IconSize]+[IconGap] when icon is non-nil, or 0 otherwise.
func IconWidth(icon *ImageResource) float32 {
	if icon != nil {
		return IconSize + IconGap
	}
	return 0
}

// PaintIcon draws icon aspect-fitted and centered inside slot with opacity.
func PaintIcon(canvas *Canvas, icon *ImageResource, slot Rect, opacity float32) {
	if icon == nil || slot.Empty() || opacity <= 0 {
		return
	}
	scale := MinFloat32(slot.W/float32(icon.Width()), slot.H/float32(icon.Height()))
	w, h := float32(icon.Width())*scale, float32(icon.Height())*scale
	dest := Rect{X: slot.X + (slot.W-w)*0.5, Y: slot.Y + (slot.H-h)*0.5, W: w, H: h}
	canvas.PushClip(slot)
	canvas.Image(icon, dest, Rect{}, RGBA(255, 255, 255, 255).WithAlpha(opacity), FilterBilinear)
	canvas.PopClip()
}

// PaintIconLabel reserves the icon column even when a particular row has no
// icon, keeping labels aligned in mixed lists and menus.
func PaintIconLabel(canvas *Canvas, icon *ImageResource, label string, bounds Rect, reserve bool, tint Color, opacity float32) {
	if reserve {
		size := MinFloat32(IconSize, MinFloat32(bounds.W, bounds.H))
		PaintIcon(canvas, icon, Rect{X: bounds.X, Y: bounds.Y + (bounds.H-size)*0.5, W: size, H: size}, opacity)
		advance := IconSize + IconGap
		bounds.X += advance
		bounds.W = MaxFloat32(0, bounds.W-advance)
	}
	if bounds.Empty() || label == "" {
		return
	}
	canvas.PushClip(bounds)
	canvas.Text(label, bounds, canvas.theme.FontSize, TextLeft, tint)
	canvas.PopClip()
}

// PaintChevron draws a right-pointing or downward-pointing chevron inside bounds.
func PaintChevron(canvas *Canvas, bounds Rect, down bool, tint Color) {
	if bounds.Empty() {
		return
	}
	half := MinFloat32(bounds.W, bounds.H) * 0.25
	center := Vec2{X: bounds.X + bounds.W*0.5, Y: bounds.Y + bounds.H*0.5}
	if down {
		tip := Vec2{X: center.X, Y: center.Y + half*0.5}
		canvas.Line(Vec2{X: center.X - half, Y: center.Y - half*0.5}, tip, 1.5, tint)
		canvas.Line(tip, Vec2{X: center.X + half, Y: center.Y - half*0.5}, 1.5, tint)
		return
	}
	tip := Vec2{X: center.X + half*0.5, Y: center.Y}
	canvas.Line(Vec2{X: center.X - half*0.5, Y: center.Y - half}, tip, 1.5, tint)
	canvas.Line(tip, Vec2{X: center.X - half*0.5, Y: center.Y + half}, 1.5, tint)
}
