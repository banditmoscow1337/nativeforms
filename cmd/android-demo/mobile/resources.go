package mobile

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func makeProceduralIcon(size int, primary, secondary color.NRGBA) *core.ImageResource {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	center := float64(size) / 2
	radius := center - 2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) + 0.5 - center
			dy := float64(y) + 0.5 - center
			dist := math.Hypot(dx, dy)
			if dist <= radius {
				t := dist / radius
				r := uint8(float64(primary.R)*(1-t) + float64(secondary.R)*t)
				g := uint8(float64(primary.G)*(1-t) + float64(secondary.G)*t)
				b := uint8(float64(primary.B)*(1-t) + float64(secondary.B)*t)
				img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
			}
		}
	}
	res, err := core.NewImageResource(img)
	if err != nil {
		panic(err)
	}
	return res
}

func makeCheckerboardResource(w, h int, c1, c2 color.NRGBA) *core.ImageResource {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	r1 := color.RGBA{R: c1.R, G: c1.G, B: c1.B, A: c1.A}
	r2 := color.RGBA{R: c2.R, G: c2.G, B: c2.B, A: c2.A}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cell := ((x / 12) + (y / 12)) % 2
			if cell == 0 {
				img.SetRGBA(x, y, r1)
			} else {
				img.SetRGBA(x, y, r2)
			}
		}
	}
	res, err := core.NewImageResource(img)
	if err != nil {
		panic(err)
	}
	return res
}

func darkSyntaxPalette() map[ui.CodeStyle]core.Color {
	return map[ui.CodeStyle]core.Color{
		ui.CodeKeyword:  core.RGBA(240, 180, 70, 255),
		ui.CodeFunction: core.RGBA(110, 210, 245, 255),
		ui.CodeType:     core.RGBA(135, 225, 165, 255),
		ui.CodeString:   core.RGBA(180, 230, 140, 255),
		ui.CodeComment:  core.RGBA(140, 155, 175, 255),
		ui.CodeNumber:   core.RGBA(215, 165, 240, 255),
	}
}

func lightSyntaxPalette() map[ui.CodeStyle]core.Color {
	return map[ui.CodeStyle]core.Color{
		ui.CodeKeyword:  core.RGBA(175, 75, 0, 255),
		ui.CodeFunction: core.RGBA(0, 95, 175, 255),
		ui.CodeType:     core.RGBA(15, 120, 65, 255),
		ui.CodeString:   core.RGBA(35, 115, 30, 255),
		ui.CodeComment:  core.RGBA(105, 115, 130, 255),
		ui.CodeNumber:   core.RGBA(135, 40, 170, 255),
	}
}

func formatBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return strconv.FormatUint(b, 10) + " B"
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return strconv.FormatFloat(float64(b)/float64(div), 'f', 2, 64) + " " + string("KMGTPE"[exp]) + "iB"
}

func nonEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

func swatchDemoColors() []core.Color {
	return []core.Color{
		core.RGBA(239, 68, 68, 255),
		core.RGBA(249, 115, 22, 255),
		core.RGBA(245, 158, 11, 255),
		core.RGBA(234, 179, 8, 255),
		core.RGBA(132, 204, 22, 255),
		core.RGBA(34, 197, 94, 255),
		core.RGBA(16, 185, 129, 255),
		core.RGBA(20, 184, 166, 255),
		core.RGBA(6, 182, 212, 255),
		core.RGBA(14, 165, 233, 255),
		core.RGBA(59, 130, 246, 255),
		core.RGBA(99, 102, 241, 255),
		core.RGBA(139, 92, 246, 255),
		core.RGBA(168, 85, 247, 255),
		core.RGBA(217, 70, 239, 255),
		core.RGBA(236, 72, 153, 255),
	}
}
