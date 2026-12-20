package software

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/render"

	"github.com/banditmoscow1337/nativeforms/font"
)

// Renderer rasterizes [github.com/banditmoscow1337/nativeforms/core.Frame]
// draw commands into an *image.RGBA target on the CPU.
type Renderer struct {
	atlas  *image.NRGBA
	scaled []ui.DrawCommand
}

// New creates a software Renderer. The bitmap font atlas is allocated lazily
// only when a frame contains a bitmap font quad; native text shapers emit
// masks, so most desktop windows never allocate its 16 MiB image.
func New() *Renderer { return &Renderer{} }

// Kind reports [render.Software].
func (renderer *Renderer) Kind() render.Kind { return render.Software }

// Close releases the lazily allocated bitmap font atlas and scratch command buffer.
func (renderer *Renderer) Close() error {
	renderer.atlas, renderer.scaled = nil, nil
	return nil
}

// Open selects a renderer for a desktop surface. Native adapters supply their
// hardware constructor when that surface supports one.
func Open(preference render.Kind, hardware render.Constructor) (render.Selection, error) {
	return (render.Factory{Software: func() (render.Backend, error) { return New(), nil },
		Hardware: hardware}).Open(preference)
}

// RenderScaled rasterizes frame into dst, scaling commands from logical frame
// dimensions to dst.Bounds().
func (renderer *Renderer) RenderScaled(frame ui.Frame, dst *image.RGBA) error {
	if dst == nil || frame.Width <= 0 || frame.Height <= 0 {
		return fmt.Errorf("invalid scaled UI target")
	}
	if dst.Bounds().Dx() == frame.Width && dst.Bounds().Dy() == frame.Height {
		return renderer.Render(frame, dst)
	}
	sx := float32(dst.Bounds().Dx()) / float32(frame.Width)
	sy := float32(dst.Bounds().Dy()) / float32(frame.Height)
	return renderer.renderScaled(frame, dst, sx, sy)
}

// RenderAtScale rasterizes a logical UI frame at the display's pixel scale.
// The target may be one pixel narrower than the scaled logical viewport when
// its physical dimensions are not divisible by the display scale.
func (renderer *Renderer) RenderAtScale(frame ui.Frame, dst *image.RGBA, scale float32) error {
	if dst == nil {
		return fmt.Errorf("invalid scaled UI target")
	}
	return renderer.RenderAtScaleRegion(frame, dst, scale, dst.Bounds())
}

// RenderAtScaleRegion rasterizes only the commands overlapping damage (in
// physical dst pixel coordinates) at the display's pixel scale.
func (renderer *Renderer) RenderAtScaleRegion(frame ui.Frame, dst *image.RGBA, scale float32, damage image.Rectangle) error {
	if dst == nil || frame.Width <= 0 || frame.Height <= 0 || !(scale > 0 && scale <= 8) {
		return fmt.Errorf("invalid scaled UI target")
	}
	if scale == 1 && dst.Bounds().Dx() == frame.Width && dst.Bounds().Dy() == frame.Height {
		return renderer.RenderRegion(frame, dst, damage)
	}
	return renderer.renderScaledRegion(frame, dst, scale, scale, damage)
}

func (renderer *Renderer) renderScaled(frame ui.Frame, dst *image.RGBA, sx, sy float32) error {
	return renderer.renderScaledRegion(frame, dst, sx, sy, dst.Bounds())
}

func (renderer *Renderer) renderScaledRegion(frame ui.Frame, dst *image.RGBA, sx, sy float32, damage image.Rectangle) error {
	if damage.Intersect(dst.Bounds()).Empty() {
		return nil
	}
	scaleRect := func(r ui.Rect) ui.Rect {
		return ui.Rect{X: r.X * sx, Y: r.Y * sy, W: r.W * sx, H: r.H * sy}
	}
	if cap(renderer.scaled) < len(frame.Commands) {
		renderer.scaled = make([]ui.DrawCommand, len(frame.Commands))
	} else {
		renderer.scaled = renderer.scaled[:len(frame.Commands)]
	}
	sMin := min(sx, sy)
	for i, c := range frame.Commands {
		c.Rect, c.Clip = scaleRect(c.Rect), scaleRect(c.Clip)
		c.From = ui.Vec2{X: c.From.X * sx, Y: c.From.Y * sy}
		c.To = ui.Vec2{X: c.To.X * sx, Y: c.To.Y * sy}
		c.Width *= sMin
		c.Radius *= sMin
		renderer.scaled[i] = c
	}
	err := renderer.RenderRegion(ui.Frame{Width: dst.Bounds().Dx(), Height: dst.Bounds().Dy(),
		Commands: renderer.scaled}, dst, damage)
	clear(renderer.scaled)
	return err
}

func isFullOpaqueFill(c ui.DrawCommand, region image.Rectangle) bool {
	if c.Tint.A < 1 {
		return false
	}
	vis := intersection(c.Rect, c.Clip)
	if vis.X > float32(region.Min.X) || vis.Y > float32(region.Min.Y) ||
		vis.X+vis.W < float32(region.Max.X) || vis.Y+vis.H < float32(region.Max.Y) {
		return false
	}
	if c.Kind == ui.CommandQuad && c.UV == (ui.Rect{X: font.WhiteAtlasUV, Y: font.WhiteAtlasUV}) {
		return true
	}
	if c.Kind == ui.CommandRoundedRect && c.Width <= 0 && c.Radius <= 0 {
		return true
	}
	return false
}

// Render rasterizes frame into dst, which must have origin (0, 0) and
// dimensions matching frame.
func (renderer *Renderer) Render(frame ui.Frame, dst *image.RGBA) error {
	if dst == nil {
		return fmt.Errorf("software target dimensions do not match the UI frame")
	}
	return renderer.RenderRegion(frame, dst, dst.Bounds())
}

// RenderRegion rasterizes only the commands overlapping damage into dst,
// preserving pixels outside damage.
func (renderer *Renderer) RenderRegion(frame ui.Frame, dst *image.RGBA, damage image.Rectangle) error {
	if dst == nil || dst.Bounds().Min != (image.Point{}) || frame.Width <= 0 || frame.Height <= 0 ||
		dst.Bounds().Dx() != frame.Width || dst.Bounds().Dy() != frame.Height {
		return fmt.Errorf("software target dimensions do not match the UI frame")
	}
	region := damage.Intersect(dst.Bounds())
	if region.Empty() {
		return nil
	}
	fullFrame := region == dst.Bounds()
	clipRect := ui.Rect{
		X: float32(region.Min.X),
		Y: float32(region.Min.Y),
		W: float32(region.Dx()),
		H: float32(region.Dy()),
	}
	if len(frame.Commands) == 0 || !isFullOpaqueFill(frame.Commands[0], region) {
		if fullFrame && dst.Stride == 4*frame.Width {
			clear(dst.Pix[:frame.Height*dst.Stride])
		} else {
			rowBytes := region.Dx() * 4
			for y := region.Min.Y; y < region.Max.Y; y++ {
				offset := dst.PixOffset(region.Min.X, y)
				clear(dst.Pix[offset : offset+rowBytes])
			}
		}
	}
	for _, command := range frame.Commands {
		if !fullFrame {
			command.Clip = intersection(command.Clip, clipRect)
			if command.Clip.W <= 0 || command.Clip.H <= 0 {
				continue
			}
		}
		switch command.Kind {
		case ui.CommandMask:
			renderer.mask(dst, command)
		case ui.CommandQuad:
			renderer.quad(dst, command)
		case ui.CommandLine:
			renderer.line(dst, command)
		case ui.CommandImage:
			if command.Filter > ui.FilterBilinear {
				return fmt.Errorf("unsupported image filter: %d", command.Filter)
			}
			renderer.image(dst, command)
		case ui.CommandRoundedRect:
			renderer.roundedRect(dst, command)
		default:
			return fmt.Errorf("unsupported paint command: %d", command.Kind)
		}
	}
	return nil
}

func (renderer *Renderer) quad(dst *image.RGBA, c ui.DrawCommand) {
	visible := intersection(c.Rect, c.Clip)
	if visible.W <= 0 || visible.H <= 0 || c.Tint.A <= 0 {
		return
	}
	// Canvas.Fill samples the white center of the atlas's first texel. It is
	// exactly opaque, so software rendering can fill directly without an atlas.
	if c.UV == (ui.Rect{X: font.WhiteAtlasUV, Y: font.WhiteAtlasUV}) {
		renderer.solid(dst, visible, c.Tint, 1)
		return
	}
	if renderer.atlas == nil {
		src := font.Atlas()
		if nrgba, ok := src.(*image.NRGBA); ok {
			renderer.atlas = nrgba
		} else if src != nil {
			b := src.Bounds()
			converted := image.NewNRGBA(b)
			draw.Draw(converted, b, src, b.Min, draw.Src)
			renderer.atlas = converted
		} else {
			return
		}
	}
	left, top, right, bottom := pixels(dst, visible)
	atlasBounds := renderer.atlas.Bounds()
	atlasW, atlasH := float32(atlasBounds.Dx()), float32(atlasBounds.Dy())
	if c.UV.W == 0 && c.UV.H == 0 {
		tx := atlasBounds.Min.X + int(math.Floor(float64(c.UV.X*atlasW)))
		ty := atlasBounds.Min.Y + int(math.Floor(float64(c.UV.Y*atlasH)))
		if tx >= atlasBounds.Min.X && tx < atlasBounds.Max.X && ty >= atlasBounds.Min.Y && ty < atlasBounds.Max.Y {
			renderer.solid(dst, visible, c.Tint, float32(renderer.atlas.Pix[renderer.atlas.PixOffset(tx, ty)+3])/255)
		}
		return
	}
	readAtlasAlpha := func(tx, ty int) float32 {
		if tx < atlasBounds.Min.X || tx >= atlasBounds.Max.X || ty < atlasBounds.Min.Y || ty >= atlasBounds.Max.Y {
			return 0
		}
		return float32(renderer.atlas.Pix[renderer.atlas.PixOffset(tx, ty)+3])
	}
	for y := top; y < bottom; y++ {
		covY := overlap(float32(y), float32(y+1), visible.Y, visible.Y+visible.H)
		if covY <= 0 {
			continue
		}
		py := float32(y) + 0.5
		cy := clamp(py, c.Rect.Y, c.Rect.Y+c.Rect.H)
		v := c.UV.Y
		if c.UV.H != 0 {
			v += (cy - c.Rect.Y) * c.UV.H / c.Rect.H
		}
		sy := float32(atlasBounds.Min.Y) + v*atlasH - 0.5
		for x := left; x < right; x++ {
			coverage := overlap(float32(x), float32(x+1), visible.X, visible.X+visible.W) * covY
			if coverage <= 0 {
				continue
			}
			px := float32(x) + 0.5
			cx := clamp(px, c.Rect.X, c.Rect.X+c.Rect.W)
			u := c.UV.X
			if c.UV.W != 0 {
				u += (cx - c.Rect.X) * c.UV.W / c.Rect.W
			}
			sx := float32(atlasBounds.Min.X) + u*atlasW - 0.5
			alpha := sampleBilinearScalar(sx, sy, readAtlasAlpha)
			if alpha > 0.5 {
				blend(dst, x, y, c.Tint, coverage*alpha/255)
			}
		}
	}
}

func fillOpaqueSpan(pix []byte, startOffset, count int, r, g, b uint8) {
	endOffset := startOffset + count*4
	row := pix[startOffset:endOffset]
	for i := 0; i < len(row); i += 4 {
		row[i], row[i+1], row[i+2], row[i+3] = r, g, b, 255
	}
}

func (renderer *Renderer) solid(dst *image.RGBA, visible ui.Rect, tint ui.Color, mask float32) {
	left, top, right, bottom := pixels(dst, visible)
	if left >= right || top >= bottom {
		return
	}
	if tint.A >= 1 && mask >= 1 && float32(left) >= visible.X && float32(top) >= visible.Y &&
		float32(right) <= visible.X+visible.W && float32(bottom) <= visible.Y+visible.H {
		r, g, b := byte255(clamp(tint.R, 0, 1)*255), byte255(clamp(tint.G, 0, 1)*255), byte255(clamp(tint.B, 0, 1)*255)
		span := right - left
		firstStart := dst.PixOffset(left, top)
		fillOpaqueSpan(dst.Pix, firstStart, span, r, g, b)
		firstRow := dst.Pix[firstStart : firstStart+span*4]
		for y := top + 1; y < bottom; y++ {
			rowStart := dst.PixOffset(left, y)
			copy(dst.Pix[rowStart:rowStart+span*4], firstRow)
		}
		return
	}
	for y := top; y < bottom; y++ {
		covY := mask * overlap(float32(y), float32(y+1), visible.Y, visible.Y+visible.H)
		if covY <= 0 {
			continue
		}
		for x := left; x < right; x++ {
			coverage := overlap(float32(x), float32(x+1), visible.X, visible.X+visible.W) * covY
			blend(dst, x, y, tint, coverage)
		}
	}
}

func (renderer *Renderer) roundedRect(dst *image.RGBA, c ui.DrawCommand) {
	visible := intersection(c.Rect, c.Clip)
	if visible.W <= 0 || visible.H <= 0 || c.Tint.A <= 0 {
		return
	}
	halfMin := min(c.Rect.W, c.Rect.H) * 0.5
	radius := min(max(c.Radius, float32(0)), halfMin)
	if c.Width > 0 {
		renderer.roundedBorder(dst, c, visible, radius, min(c.Width, halfMin))
		return
	}
	if radius <= 0 {
		renderer.solid(dst, visible, c.Tint, 1)
		return
	}
	left, top, right, bottom := pixels(dst, visible)
	if left >= right || top >= bottom {
		return
	}
	r2 := radius * radius
	innerLeft, innerRight := c.Rect.X+radius, c.Rect.X+c.Rect.W-radius
	innerTop, innerBottom := c.Rect.Y+radius, c.Rect.Y+c.Rect.H-radius
	visRight, visBottom := visible.X+visible.W, visible.Y+visible.H
	opaque := c.Tint.A >= 1
	tr, tg, tb := byte255(clamp(c.Tint.R, 0, 1)*255), byte255(clamp(c.Tint.G, 0, 1)*255), byte255(clamp(c.Tint.B, 0, 1)*255)

	visSpanL := max(left, int(math.Ceil(float64(visible.X))))
	visSpanR := min(right, int(math.Floor(float64(visRight))))
	midSpanL := max(visSpanL, int(math.Ceil(float64(innerLeft))))
	midSpanR := min(visSpanR, int(math.Floor(float64(innerRight))))

	for y := top; y < bottom; y++ {
		fy0, fy1 := float32(y), float32(y+1)
		inVertBand := fy0 >= innerTop && fy1 <= innerBottom
		inVisY := fy0 >= visible.Y && fy1 <= visBottom

		spanL, spanR := 0, -1
		if inVisY {
			if inVertBand {
				spanL, spanR = visSpanL, visSpanR
			} else {
				spanL, spanR = midSpanL, midSpanR
			}
			if spanL < spanR && opaque {
				fillOpaqueSpan(dst.Pix, dst.PixOffset(spanL, y), spanR-spanL, tr, tg, tb)
			}
		}

		for x := left; x < right; x++ {
			if x >= spanL && x < spanR {
				if opaque {
					x = spanR - 1
					continue
				}
				blend(dst, x, y, c.Tint, 1)
				continue
			}
			fx0, fx1 := float32(x), float32(x+1)
			if inVisY && fx0 >= visible.X && fx1 <= visRight &&
				(inVertBand || (fx0 >= innerLeft && fx1 <= innerRight)) {
				if opaque {
					i := dst.PixOffset(x, y)
					dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = tr, tg, tb, 255
				} else {
					blend(dst, x, y, c.Tint, 1)
				}
				continue
			}
			coverage := float32(0)
			for subY := 0; subY < 4; subY++ {
				py := fy0 + (float32(subY)+0.5)*0.25
				if py < visible.Y || py >= visBottom {
					continue
				}
				cy := clamp(py, innerTop, innerBottom)
				dy2 := (py - cy) * (py - cy)
				for subX := 0; subX < 4; subX++ {
					px := fx0 + (float32(subX)+0.5)*0.25
					if px < visible.X || px >= visRight {
						continue
					}
					cx := clamp(px, innerLeft, innerRight)
					dx := px - cx
					if dx*dx+dy2 <= r2 {
						coverage += 1.0 / 16
					}
				}
			}
			if coverage > 0 {
				blend(dst, x, y, c.Tint, coverage)
			}
		}
	}
}

func (renderer *Renderer) roundedBorder(dst *image.RGBA, c ui.DrawCommand, visible ui.Rect, radius, stroke float32) {
	left, top, right, bottom := pixels(dst, visible)
	if left >= right || top >= bottom {
		return
	}
	r2 := radius * radius
	innerLeft, innerRight := c.Rect.X+radius, c.Rect.X+c.Rect.W-radius
	innerTop, innerBottom := c.Rect.Y+radius, c.Rect.Y+c.Rect.H-radius

	inRectX0, inRectX1 := c.Rect.X+stroke, c.Rect.X+c.Rect.W-stroke
	inRectY0, inRectY1 := c.Rect.Y+stroke, c.Rect.Y+c.Rect.H-stroke
	inRadius := max(float32(0), radius-stroke)
	inR2 := inRadius * inRadius
	inArcLeft, inArcRight := inRectX0+inRadius, inRectX1-inRadius
	inArcTop, inArcBottom := inRectY0+inRadius, inRectY1-inRadius

	hollowRectL := int(math.Ceil(float64(inRectX0)))
	hollowRectR := int(math.Floor(float64(inRectX1)))
	hollowArcL := int(math.Ceil(float64(inArcLeft)))
	hollowArcR := int(math.Floor(float64(inArcRight)))

	rectRight, rectBottom := c.Rect.X+c.Rect.W, c.Rect.Y+c.Rect.H
	visRight, visBottom := visible.X+visible.W, visible.Y+visible.H

	for y := top; y < bottom; y++ {
		fy0, fy1 := float32(y), float32(y+1)
		inHollowBandY := fy0 >= inArcTop && fy1 <= inArcBottom
		inInnerRectY := fy0 >= inRectY0 && fy1 <= inRectY1
		inVertStraight := fy0 >= innerTop && fy1 <= innerBottom
		inTopStroke := fy0 >= c.Rect.Y && fy1 <= inRectY0
		inBotStroke := fy0 >= inRectY1 && fy1 <= rectBottom
		inVisY := fy0 >= visible.Y && fy1 <= visBottom

		for x := left; x < right; x++ {
			if inHollowBandY && x >= hollowRectL && x < hollowRectR {
				x = hollowRectR - 1
				continue
			}
			if inInnerRectY && x >= hollowArcL && x < hollowArcR {
				x = hollowArcR - 1
				continue
			}
			fx0, fx1 := float32(x), float32(x+1)
			// Fast skip for hollow interior of the rounded border.
			if inHollowBandY && fx0 >= inRectX0 && fx1 <= inRectX1 {
				continue
			}
			if inInnerRectY && fx0 >= inArcLeft && fx1 <= inArcRight {
				continue
			}
			if inVisY && fx0 >= visible.X && fx1 <= visRight {
				if (inTopStroke || inBotStroke) && fx0 >= innerLeft && fx1 <= innerRight {
					blend(dst, x, y, c.Tint, 1)
					continue
				}
				if inVertStraight && ((fx0 >= c.Rect.X && fx1 <= inRectX0) || (fx0 >= inRectX1 && fx1 <= rectRight)) {
					blend(dst, x, y, c.Tint, 1)
					continue
				}
			}
			coverage := float32(0)
			for subY := 0; subY < 4; subY++ {
				py := fy0 + (float32(subY)+0.5)*0.25
				if py < visible.Y || py >= visBottom {
					continue
				}
				cy := clamp(py, innerTop, innerBottom)
				dy2 := (py - cy) * (py - cy)
				for subX := 0; subX < 4; subX++ {
					px := fx0 + (float32(subX)+0.5)*0.25
					if px < visible.X || px >= visRight {
						continue
					}
					cx := clamp(px, innerLeft, innerRight)
					dx := px - cx
					if dx*dx+dy2 > r2 {
						continue
					}
					// Check if outside inner rounded rect.
					if px >= inRectX0 && px < inRectX1 && py >= inRectY0 && py < inRectY1 {
						if inRadius <= 0 {
							continue
						}
						icx := clamp(px, inArcLeft, inArcRight)
						icy := clamp(py, inArcTop, inArcBottom)
						idx, idy := px-icx, py-icy
						if idx*idx+idy*idy <= inR2 {
							continue
						}
					}
					coverage += 1.0 / 16
				}
			}
			if coverage > 0 {
				blend(dst, x, y, c.Tint, coverage)
			}
		}
	}
}
