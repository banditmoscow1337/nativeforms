package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// MeasureTextSize returns the intrinsic color picker size; implements [core.TextSizeMeasurer].
func (cp *ColorPicker) MeasureTextSize() core.Vec2 {
	theme := cp.State.Theme()
	spec := font.Spec{Size: theme.FontSize}
	titleW := cp.TextWidth(cp.Text, spec)
	hexW := float32(0)
	if cp.ShowHex {
		hexW = cp.TextWidth(cp.Hex(), spec) + 12
	}
	headerW := titleW + hexW + 64
	if cp.Compact {
		return core.Vec2{X: core.MaxFloat32(110, headerW), Y: core.MaxFloat32(theme.ControlHeight, theme.FontSize*1.2+14)}
	}
	height := float32(174)
	if cp.ShowAlpha {
		height += 20
	}
	if len(cp.Presets) > 0 {
		height += 26
	}
	return core.Vec2{X: core.MaxFloat32(210, headerW), Y: height}
}

// Measure computes the color picker size under constraints; implements [core.Component].
func (cp *ColorPicker) Measure(constraints core.Constraints) core.Vec2 {
	desired := cp.MeasureTextSize()
	if !cp.AutoSize() && !cp.Compact && desired.X < 260 {
		desired.X = 260
	}
	return core.MeasureWithState(&cp.State, desired, constraints)
}

func (cp *ColorPicker) layoutRegions() (header, sv, hueBar, alphaBar, swatchRow core.Rect) {
	inner := cp.Bounds().Inset(core.All(10))
	if cp.Compact {
		return inner, core.Rect{}, core.Rect{}, core.Rect{}, core.Rect{}
	}
	headerH := float32(26)
	header = core.Rect{X: inner.X, Y: inner.Y, W: inner.W, H: headerH}
	bottomH := float32(14) // hue bar
	if cp.ShowAlpha {
		bottomH += 20
	}
	if len(cp.Presets) > 0 {
		bottomH += 26
	}
	svH := core.MaxFloat32(48, inner.H-headerH-bottomH-14)
	sv = core.Rect{X: inner.X, Y: header.Y + header.H + 6, W: inner.W, H: svH}
	curY := sv.Y + sv.H + 8
	hueBar = core.Rect{X: inner.X, Y: curY, W: inner.W, H: 12}
	curY += 18
	if cp.ShowAlpha {
		alphaBar = core.Rect{X: inner.X, Y: curY, W: inner.W, H: 12}
		curY += 18
	}
	if len(cp.Presets) > 0 {
		swatchRow = core.Rect{X: inner.X, Y: curY, W: inner.W, H: 20}
	}
	return header, sv, hueBar, alphaBar, swatchRow
}

// Paint draws the compact swatch button or full HSVA picker surface; implements [core.Component].
func (cp *ColorPicker) Paint(canvas *core.Canvas) {
	if cp.Bounds().Empty() {
		return
	}
	radius := cp.EffectiveCornerRadius(canvas.Theme())
	if cp.Compact {
		paintControlSurface(canvas, &cp.State)
		inner := cp.Bounds().Inset(core.Symmetric(10, 4))
		if inner.Empty() {
			return
		}
		swatchSize := core.MinFloat32(22, core.MaxFloat32(12, inner.H-6))
		swatchRect := core.Rect{X: inner.X, Y: inner.Y + (inner.H-swatchSize)*0.5, W: swatchSize, H: swatchSize}
		swatchR := core.MinFloat32(radius, 5)
		if chk := getCheckerStripResource(); chk != nil && cp.Value.A < 1 {
			canvas.PushClip(swatchRect)
			canvas.Image(chk, swatchRect, core.Rect{W: swatchSize, H: swatchSize}, core.RGBA(255, 255, 255, 255), core.FilterNearest)
			canvas.PopClip()
		}
		canvas.RoundedRect(swatchRect, swatchR, cp.Value)
		canvas.RoundedBorder(swatchRect, swatchR, 1, canvas.Theme().Border)

		textColor := canvas.Theme().Text
		if !cp.Enabled() {
			textColor = canvas.Theme().MutedText
		}
		hexW := float32(0)
		if cp.ShowHex {
			hexStr := cp.Hex()
			hexW = cp.TextWidth(hexStr, font.Spec{Size: canvas.Theme().FontSize * 0.9}) + 24
			hexBounds := core.Rect{X: inner.X + inner.W - hexW, Y: inner.Y, W: hexW - 18, H: inner.H}
			canvas.Text(hexStr, hexBounds, canvas.Theme().FontSize*0.9, core.TextRight, canvas.Theme().AccentHover)
		}
		titleBounds := core.Rect{
			X: swatchRect.X + swatchRect.W + 8,
			Y: inner.Y,
			W: core.MaxFloat32(0, inner.W-swatchRect.W-8-hexW),
			H: inner.H,
		}
		canvas.Text(cp.Text, titleBounds, canvas.Theme().FontSize, core.TextLeft, textColor)
		core.PaintChevron(canvas, core.Rect{X: inner.X + inner.W - 16, Y: inner.Y, W: 16, H: inner.H}, true, textColor)
		return
	}

	background := canvas.Theme().PanelAlt
	border := canvas.Theme().Border
	if !cp.Enabled() {
		background = canvas.Theme().Disabled
	} else if cp.Focused() {
		border = canvas.Theme().Accent
	}
	if !cp.Frameless() {
		canvas.RoundedRect(cp.Bounds(), radius, background)
		canvas.RoundedBorder(cp.Bounds(), radius, 1, border)
	}
	canvas.PushClip(cp.Bounds())
	defer canvas.PopClip()

	header, sv, hueBar, alphaBar, swatchRow := cp.layoutRegions()
	textColor := canvas.Theme().Text
	if !cp.Enabled() {
		textColor = canvas.Theme().MutedText
	}

	// 1. Header: swatch + label + hex code
	swatchRect := core.Rect{X: header.X, Y: header.Y + (header.H-20)*0.5, W: 28, H: 20}
	swatchR := core.MinFloat32(radius, 5)
	if chk := getCheckerStripResource(); chk != nil && cp.Value.A < 1 {
		canvas.PushClip(swatchRect)
		canvas.Image(chk, swatchRect, core.Rect{W: 28, H: 20}, core.RGBA(255, 255, 255, 255), core.FilterNearest)
		canvas.PopClip()
	}
	canvas.RoundedRect(swatchRect, swatchR, cp.Value)
	canvas.RoundedBorder(swatchRect, swatchR, 1, canvas.Theme().Border)

	hexW := float32(0)
	if cp.ShowHex {
		hexStr := cp.Hex()
		hexW = cp.TextWidth(hexStr, font.Spec{Size: canvas.Theme().FontSize * 0.9}) + 10
		hexBounds := core.Rect{X: header.X + header.W - hexW, Y: header.Y, W: hexW, H: header.H}
		canvas.Text(hexStr, hexBounds, canvas.Theme().FontSize*0.9, core.TextRight, canvas.Theme().AccentHover)
	}
	titleBounds := core.Rect{
		X: swatchRect.X + swatchRect.W + 8,
		Y: header.Y,
		W: core.MaxFloat32(0, header.W-swatchRect.W-8-hexW),
		H: header.H,
	}
	canvas.Text(cp.Text, titleBounds, canvas.Theme().FontSize, core.TextLeft, textColor)

	// 2. 2D Saturation-Value square
	if !sv.Empty() {
		if svRes := cp.ensureSVResource(); svRes != nil {
			canvas.Image(svRes, sv, core.Rect{}, core.RGBA(255, 255, 255, 255), core.FilterBilinear)
		}
		canvas.Border(sv, 1, canvas.Theme().Border)
		cx := sv.X + core.ClampFloat32(cp.sat, 0, 1)*sv.W
		cy := sv.Y + (1-core.ClampFloat32(cp.val, 0, 1))*sv.H
		knobOuter := core.Rect{X: cx - 6, Y: cy - 6, W: 12, H: 12}
		knobInner := core.Rect{X: cx - 4, Y: cy - 4, W: 8, H: 8}
		canvas.RoundedBorder(knobOuter, 6, 2, core.RGBA(15, 18, 24, 230))
		canvas.RoundedBorder(knobInner, 4, 1.5, core.RGBA(255, 255, 255, 255))
	}

	// 3. Hue rainbow bar
	if !hueBar.Empty() {
		if hueRes := getHueStripResource(); hueRes != nil {
			canvas.Image(hueRes, hueBar, core.Rect{}, core.RGBA(255, 255, 255, 255), core.FilterBilinear)
		}
		canvas.Border(hueBar, 1, canvas.Theme().Border)
		hx := hueBar.X + core.ClampFloat32(cp.hue/360.0, 0, 1)*hueBar.W
		thumb := core.Rect{X: hx - 3, Y: hueBar.Y - 2, W: 6, H: hueBar.H + 4}
		canvas.RoundedRect(thumb, 2, core.RGBA(255, 255, 255, 255))
		canvas.RoundedBorder(thumb, 2, 1, core.RGBA(20, 24, 32, 255))
	}

	// 4. Optional Alpha bar
	if cp.ShowAlpha && !alphaBar.Empty() {
		if chk := getCheckerStripResource(); chk != nil {
			canvas.Image(chk, alphaBar, core.Rect{}, core.RGBA(255, 255, 255, 255), core.FilterNearest)
		}
		canvas.Rect(core.Rect{X: alphaBar.X, Y: alphaBar.Y, W: alphaBar.W * core.ClampFloat32(cp.Value.A, 0, 1), H: alphaBar.H}, cp.Value.WithAlpha(1))
		canvas.Border(alphaBar, 1, canvas.Theme().Border)
		ax := alphaBar.X + core.ClampFloat32(cp.Value.A, 0, 1)*alphaBar.W
		thumb := core.Rect{X: ax - 3, Y: alphaBar.Y - 2, W: 6, H: alphaBar.H + 4}
		canvas.RoundedRect(thumb, 2, core.RGBA(255, 255, 255, 255))
		canvas.RoundedBorder(thumb, 2, 1, core.RGBA(20, 24, 32, 255))
	}

	// 5. Preset swatches row
	if len(cp.Presets) > 0 && !swatchRow.Empty() {
		n := len(cp.Presets)
		gap := float32(4)
		cellW := core.MaxFloat32(12, (swatchRow.W-gap*float32(n-1))/float32(n))
		swR := core.MinFloat32(radius, 4)
		for i, preset := range cp.Presets {
			x := swatchRow.X + float32(i)*(cellW+gap)
			if x+cellW > swatchRow.X+swatchRow.W+1 {
				break
			}
			cell := core.Rect{X: x, Y: swatchRow.Y, W: cellW, H: swatchRow.H}
			canvas.RoundedRect(cell, swR, preset)
			if core.SameRGB(preset, cp.Value) {
				canvas.RoundedBorder(cell, swR, 2, canvas.Theme().Text)
			} else {
				canvas.RoundedBorder(cell, swR, 1, canvas.Theme().Border)
			}
		}
	}
}

func (cp *ColorPicker) openPopup() bool {
	if cp.Manager() == nil {
		return false
	}
	if cp.popupID != 0 && cp.Manager().ClosePopup(cp.popupID) {
		cp.popupID = 0
		return true
	}
	popupPicker := NewColorPicker(cp.Text, cp.Value, func(c core.Color) {
		cp.SetValue(c)
	})
	popupPicker.ShowAlpha = cp.ShowAlpha
	popupPicker.ShowHex = cp.ShowHex
	popupPicker.Presets = cp.Presets
	popupPicker.SetCornerRadius(cp.CornerRadius())
	if cp.Manager().IsCompactViewport() {
		cp.popupID = cp.Manager().OpenBottomSheet(popupPicker, 0)
		return true
	}
	w := core.MaxFloat32(260, cp.Bounds().W)
	h := popupPicker.MeasureTextSize().Y
	cp.popupID = cp.Manager().OpenPopup(popupPicker, core.Rect{X: cp.Bounds().X, Y: cp.Bounds().Y + cp.Bounds().H + 2, W: w, H: h}, false)
	return true
}

func (cp *ColorPicker) updateFromDrag(x, y float32) {
	_, sv, hueBar, alphaBar, _ := cp.layoutRegions()
	switch cp.dragZone {
	case colorDragSV:
		if !sv.Empty() {
			s := core.ClampFloat32((x-sv.X)/core.MaxFloat32(1, sv.W), 0, 1)
			v := 1 - core.ClampFloat32((y-sv.Y)/core.MaxFloat32(1, sv.H), 0, 1)
			cp.SetHSVA(cp.hue, s, v, cp.Value.A)
		}
	case colorDragHue:
		if !hueBar.Empty() {
			h := core.ClampFloat32((x-hueBar.X)/core.MaxFloat32(1, hueBar.W), 0, 1) * 359.9
			cp.SetHSVA(h, cp.sat, cp.val, cp.Value.A)
		}
	case colorDragAlpha:
		if !alphaBar.Empty() {
			a := core.ClampFloat32((x-alphaBar.X)/core.MaxFloat32(1, alphaBar.W), 0, 1)
			cp.SetHSVA(cp.hue, cp.sat, cp.val, a)
		}
	}
}

// Handle processes swatch clicks, SV/hue/alpha dragging, clipboard copy/paste, and keyboard adjustments; implements [core.Component].
func (cp *ColorPicker) Handle(event core.Event) bool {
	if !cp.Enabled() {
		return false
	}
	if cp.Compact {
		switch event.Type {
		case core.PointerDown:
			return event.Button == core.MouseLeft
		case core.PointerUp:
			if event.Button == core.MouseLeft && cp.Pressed() && cp.Bounds().Contains(event.X, event.Y) {
				return cp.openPopup()
			}
		case core.KeyDown:
			if !event.Repeat && (event.Key == core.KeyEnter || event.Key == core.KeySpace || event.Key == core.KeyDownArrow) {
				return cp.openPopup()
			}
		}
		return cp.State.Handle(event)
	}

	switch event.Type {
	case core.PointerDown:
		if event.Button != core.MouseLeft || !cp.Bounds().Contains(event.X, event.Y) {
			return false
		}
		_, sv, hueBar, alphaBar, swatchRow := cp.layoutRegions()
		if sv.Contains(event.X, event.Y) {
			cp.dragZone = colorDragSV
			cp.updateFromDrag(event.X, event.Y)
			return true
		}
		if (core.Rect{X: hueBar.X - 4, Y: hueBar.Y - 4, W: hueBar.W + 8, H: hueBar.H + 8}).Contains(event.X, event.Y) {
			cp.dragZone = colorDragHue
			cp.updateFromDrag(event.X, event.Y)
			return true
		}
		if cp.ShowAlpha && (core.Rect{X: alphaBar.X - 4, Y: alphaBar.Y - 4, W: alphaBar.W + 8, H: alphaBar.H + 8}).Contains(event.X, event.Y) {
			cp.dragZone = colorDragAlpha
			cp.updateFromDrag(event.X, event.Y)
			return true
		}
		if len(cp.Presets) > 0 && swatchRow.Contains(event.X, event.Y) {
			n := len(cp.Presets)
			gap := float32(4)
			cellW := core.MaxFloat32(12, (swatchRow.W-gap*float32(n-1))/float32(n))
			idx := int((event.X - swatchRow.X) / (cellW + gap))
			if idx >= 0 && idx < n {
				preset := cp.Presets[idx]
				if cp.ShowAlpha {
					preset.A = cp.Value.A
				}
				cp.SetValue(preset)
				return true
			}
		}
		return true
	case core.PointerMove:
		if cp.Pressed() && cp.dragZone != colorDragNone {
			cp.updateFromDrag(event.X, event.Y)
			return true
		}
	case core.PointerUp:
		if event.Button == core.MouseLeft && cp.dragZone != colorDragNone {
			cp.dragZone = colorDragNone
			return true
		}
	case core.KeyDown:
		mod := event.Mods&(core.ModControl|core.ModSuper) != 0
		if mod && cp.Manager() != nil && (event.Key == core.KeyC || event.Key == core.KeyV) {
			read, write := cp.Manager().ClipboardHandlers()
			if event.Key == core.KeyC && write != nil {
				_ = write(cp.Hex())
				return true
			}
			if event.Key == core.KeyV && read != nil {
				if txt, err := read(); err == nil {
					cp.SetHex(txt)
				}
				return true
			}
		}
		step := float32(0.05)
		hueStep := float32(10)
		switch event.Key {
		case core.KeyLeftArrow:
			if event.Mods&core.ModShift != 0 {
				cp.SetHSVA(cp.hue-hueStep, cp.sat, cp.val, cp.Value.A)
			} else {
				cp.SetHSVA(cp.hue, cp.sat-step, cp.val, cp.Value.A)
			}
			return true
		case core.KeyRightArrow:
			if event.Mods&core.ModShift != 0 {
				cp.SetHSVA(cp.hue+hueStep, cp.sat, cp.val, cp.Value.A)
			} else {
				cp.SetHSVA(cp.hue, cp.sat+step, cp.val, cp.Value.A)
			}
			return true
		case core.KeyUpArrow:
			cp.SetHSVA(cp.hue, cp.sat, cp.val+step, cp.Value.A)
			return true
		case core.KeyDownArrow:
			cp.SetHSVA(cp.hue, cp.sat, cp.val-step, cp.Value.A)
			return true
		}
	}
	return cp.State.Handle(event)
}
