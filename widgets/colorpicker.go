package widgets

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/banditmoscow1337/nativeforms/core"
)

type colorDragZone uint8

const (
	colorDragNone colorDragZone = iota
	colorDragSV
	colorDragHue
	colorDragAlpha
)

var (
	sharedHueOnce  sync.Once
	sharedHueStrip *core.ImageResource
	sharedChkOnce  sync.Once
	sharedChkStrip *core.ImageResource
)

func getHueStripResource() *core.ImageResource {
	sharedHueOnce.Do(func() {
		const w, h = 96, 2
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for x := 0; x < w; x++ {
			hue := float32(x) * 360.0 / float32(w-1)
			c := core.HSV(hue, 1, 1)
			r, g, b, _ := c.RGBA8()
			px := color.NRGBA{R: r, G: g, B: b, A: 255}
			img.SetNRGBA(x, 0, px)
			img.SetNRGBA(x, 1, px)
		}
		sharedHueStrip, _ = core.NewImageResource(img)
	})
	return sharedHueStrip
}

func getCheckerStripResource() *core.ImageResource {
	sharedChkOnce.Do(func() {
		const w, h = 64, 8
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		c1 := color.NRGBA{R: 195, G: 200, B: 208, A: 255}
		c2 := color.NRGBA{R: 120, G: 126, B: 136, A: 255}
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if ((x/4)+(y/4))%2 == 0 {
					img.SetNRGBA(x, y, c1)
				} else {
					img.SetNRGBA(x, y, c2)
				}
			}
		}
		sharedChkStrip, _ = core.NewImageResource(img)
	})
	return sharedChkStrip
}

func defaultColorPresets() []core.Color {
	return []core.Color{
		core.RGBA(230, 72, 72, 255),
		core.RGBA(235, 145, 52, 255),
		core.RGBA(226, 174, 58, 255),
		core.RGBA(72, 196, 118, 255),
		core.RGBA(54, 178, 205, 255),
		core.RGBA(52, 120, 226, 255),
		core.RGBA(148, 88, 224, 255),
		core.RGBA(220, 82, 168, 255),
		core.RGBA(240, 242, 245, 255),
		core.RGBA(40, 47, 59, 255),
	}
}

const svCacheSlots = 32

type svCacheEntry struct {
	qHue int
	res  *core.ImageResource
}

// ColorPicker is a focusable widget for selecting RGBA/HSVA colors.
// When Compact is false, it renders an interactive 2D Saturation-Value square,
// Hue bar, optional Alpha bar, preset color swatches, and hex indicator.
// When Compact is true, it renders a single-line color swatch button that opens
// a popup ColorPicker when activated.
type ColorPicker struct {
	core.State
	Text      string
	Value     core.Color
	Presets   []core.Color
	ShowAlpha bool
	ShowHex   bool
	Compact   bool
	OnChange  func(core.Color)

	hue, sat, val float32
	dragZone      colorDragZone
	svImg         *image.RGBA
	svRes         *core.ImageResource
	svRenderedHue int
	svCache       [svCacheSlots]svCacheEntry
	svCacheCount  int
	svCacheHand   int
	cachedRGBA    [4]uint8
	cachedWithA   bool
	cachedHex     string
	popupID       core.PopupID
}

// NewColorPicker creates a full interactive [ColorPicker] with initial color and change callback.
func NewColorPicker(text string, initial core.Color, onChange func(core.Color)) *ColorPicker {
	if initial.A <= 0 && initial.R == 0 && initial.G == 0 && initial.B == 0 {
		initial = core.RGBA(226, 174, 58, 255)
	}
	h, s, v := core.ColorToHSV(initial)
	cp := &ColorPicker{
		Text:          text,
		Value:         initial,
		Presets:       defaultColorPresets(),
		ShowAlpha:     true,
		ShowHex:       true,
		OnChange:      onChange,
		hue:           h,
		sat:           s,
		val:           v,
		svRenderedHue: -1,
	}
	cp.Init(cp)
	cp.SetFocusable(true)
	cp.SetMinimumSize(core.Vec2{X: 240})
	return cp
}

// NewCompactColorPicker creates a compact swatch-based [ColorPicker].
func NewCompactColorPicker(text string, initial core.Color, onChange func(core.Color)) *ColorPicker {
	cp := NewColorPicker(text, initial, onChange)
	cp.Compact = true
	cp.SetMinimumSize(core.Vec2{X: 180})
	return cp
}

// SetText updates the color picker label and invalidates layout.
func (cp *ColorPicker) SetText(text string) {
	if cp.Text == text {
		return
	}
	cp.Text = text
	cp.InvalidateLayout()
}

// SetCompact toggles compact swatch-button mode and invalidates layout.
func (cp *ColorPicker) SetCompact(compact bool) {
	if cp.Compact == compact {
		return
	}
	cp.Compact = compact
	cp.InvalidateLayout()
}

// SetShowAlpha shows or hides the alpha channel bar and invalidates layout.
func (cp *ColorPicker) SetShowAlpha(show bool) {
	if cp.ShowAlpha == show {
		return
	}
	cp.ShowAlpha = show
	cp.cachedHex = ""
	cp.InvalidateLayout()
}

// SetValue updates the selected color and synchronizes HSV components.
func (cp *ColorPicker) SetValue(c core.Color) {
	cp.setValueInternal(c, true, true)
}

// SetColor is an alias for SetValue.
func (cp *ColorPicker) SetColor(c core.Color) {
	cp.SetValue(c)
}

func (cp *ColorPicker) setValueInternal(c core.Color, syncHSV, notify bool) {
	c.R = core.ClampFloat32(c.R, 0, 1)
	c.G = core.ClampFloat32(c.G, 0, 1)
	c.B = core.ClampFloat32(c.B, 0, 1)
	c.A = core.ClampFloat32(c.A, 0, 1)
	if syncHSV {
		h, s, v := core.ColorToHSV(c)
		if s > 1e-4 {
			cp.hue = h
		}
		if v > 1e-4 {
			cp.sat = s
		}
		cp.val = v
	}
	if cp.Value == c {
		return
	}
	cp.Value = c
	cp.cachedHex = ""
	if cp.AutoSize() {
		cp.InvalidateLayout()
	} else {
		cp.InvalidatePaint()
	}
	if notify && cp.OnChange != nil {
		cp.OnChange(c)
	}
}

// SetHSV sets the color from hue [0, 360), saturation [0, 1], and value [0, 1], preserving alpha.
func (cp *ColorPicker) SetHSV(h, s, v float32) {
	cp.SetHSVA(h, s, v, cp.Value.A)
}

// SetHSVA sets the color from HSVA components and invokes [ColorPicker.OnChange] if changed.
func (cp *ColorPicker) SetHSVA(h, s, v, a float32) {
	if math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
		h = 0
	}
	h = float32(math.Mod(float64(h), 360))
	if h < 0 {
		h += 360
	}
	s = core.ClampFloat32(s, 0, 1)
	v = core.ClampFloat32(v, 0, 1)
	a = core.ClampFloat32(a, 0, 1)
	cp.hue, cp.sat, cp.val = h, s, v
	cp.setValueInternal(core.HSVA(h, s, v, a), false, true)
}

// HSV returns the current hue, saturation, and value components.
func (cp *ColorPicker) HSV() (h, s, v float32) {
	return cp.hue, cp.sat, cp.val
}

// HSVA returns the current hue, saturation, value, and alpha components.
func (cp *ColorPicker) HSVA() (h, s, v, a float32) {
	return cp.hue, cp.sat, cp.val, cp.Value.A
}

// Hex returns the formatted hex string for [ColorPicker.Value], including alpha when [ColorPicker.ShowAlpha] is true and alpha < 255.
func (cp *ColorPicker) Hex() string {
	r, g, b, a := cp.Value.RGBA8()
	rgba := [4]uint8{r, g, b, a}
	withA := cp.ShowAlpha && a < 255
	if cp.cachedHex != "" && cp.cachedRGBA == rgba && cp.cachedWithA == withA {
		return cp.cachedHex
	}
	cp.cachedRGBA = rgba
	cp.cachedWithA = withA
	if withA {
		cp.cachedHex = cp.Value.HexAlpha()
	} else {
		cp.cachedHex = cp.Value.Hex()
	}
	return cp.cachedHex
}

// SetHex parses hex and updates [ColorPicker.Value], returning false if parsing fails.
func (cp *ColorPicker) SetHex(hex string) bool {
	parsed, ok := core.ParseHexColor(hex)
	if !ok {
		return false
	}
	if !cp.ShowAlpha {
		parsed.A = 1
	}
	cp.SetValue(parsed)
	return true
}

func fillSVPixels(pix []byte, stride int, size int, hue float32) {
	pure := core.HSV(hue, 1, 1)
	for y := 0; y < size; y++ {
		v := 1 - float32(y)/float32(size-1)
		for x := 0; x < size; x++ {
			s := float32(x) / float32(size-1)
			r := v * ((1 - s) + s*pure.R)
			g := v * ((1 - s) + s*pure.G)
			b := v * ((1 - s) + s*pure.B)
			off := y*stride + x*4
			pix[off+0] = uint8(r*255 + 0.5)
			pix[off+1] = uint8(g*255 + 0.5)
			pix[off+2] = uint8(b*255 + 0.5)
			pix[off+3] = 255
		}
	}
}

func (cp *ColorPicker) ensureSVResource() *core.ImageResource {
	qHue := int(cp.hue*4 + 0.5)
	if cp.svRes != nil && cp.svRenderedHue == qHue {
		return cp.svRes
	}
	for i := 0; i < cp.svCacheCount; i++ {
		if cp.svCache[i].qHue == qHue && cp.svCache[i].res != nil {
			cp.svRes = cp.svCache[i].res
			cp.svRenderedHue = qHue
			return cp.svRes
		}
	}
	const size = 16
	if cp.svCacheCount < svCacheSlots {
		if cp.svImg == nil {
			cp.svImg = image.NewRGBA(image.Rect(0, 0, size, size))
		}
		fillSVPixels(cp.svImg.Pix, cp.svImg.Stride, size, cp.hue)
		res, _ := core.NewImageResource(cp.svImg)
		idx := cp.svCacheCount
		cp.svCacheCount++
		cp.svCache[idx] = svCacheEntry{qHue: qHue, res: res}
		cp.svRes = res
		cp.svRenderedHue = qHue
		return cp.svRes
	}
	// Reuse the oldest slot in-place without allocating a new pixel slice.
	slot := &cp.svCache[cp.svCacheHand]
	cp.svCacheHand = (cp.svCacheHand + 1) % svCacheSlots
	res := slot.res
	fillSVPixels(res.Pixels(), size*4, size, cp.hue)
	res.BumpVersion()
	slot.qHue = qHue
	cp.svRes = res
	cp.svRenderedHue = qHue
	return cp.svRes
}
