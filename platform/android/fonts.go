package android

import (
	"os"
	"path/filepath"

	"github.com/banditmoscow1337/nativeforms/font"
)

type systemFontSpec struct {
	file   string
	family string
	weight int
	italic bool
}

type fontSlot struct {
	family string
	weight int
	italic bool
}

var androidSystemFonts = []systemFontSpec{
	{file: "Roboto-Regular.ttf", family: "", weight: 400, italic: false},
	{file: "Roboto-Bold.ttf", family: "", weight: 700, italic: false},
	{file: "Roboto-Italic.ttf", family: "", weight: 400, italic: true},
	{file: "Roboto-BoldItalic.ttf", family: "", weight: 700, italic: true},
	{file: "NotoSans-Regular.ttf", family: "", weight: 400, italic: false},
	{file: "NotoSans-Bold.ttf", family: "", weight: 700, italic: false},
	{file: "NotoSans-Italic.ttf", family: "", weight: 400, italic: true},
	{file: "NotoSans-BoldItalic.ttf", family: "", weight: 700, italic: true},
	{file: "NotoSerif-Regular.ttf", family: "serif", weight: 400, italic: false},
	{file: "NotoSerif-Bold.ttf", family: "serif", weight: 700, italic: false},
	{file: "NotoSerif-Italic.ttf", family: "serif", weight: 400, italic: true},
	{file: "NotoSerif-BoldItalic.ttf", family: "serif", weight: 700, italic: true},
	{file: "RobotoMono-Regular.ttf", family: "monospace", weight: 400, italic: false},
	{file: "RobotoMono-Bold.ttf", family: "monospace", weight: 700, italic: false},
	{file: "DroidSansMono.ttf", family: "monospace", weight: 400, italic: false},
	{file: "CutiveMono.ttf", family: "monospace", weight: 400, italic: false},
}

// LoadSystemFonts populates a [font.Context] with Android system TrueType
// fonts. On Android API 29+, it queries AFontMatcher from libandroid.so first,
// then fills any remaining slots from /system/fonts. Missing files are skipped
// so the context still works with the built-in fallback rasterizer.
func LoadSystemFonts() *font.Context {
	ctx := font.NewContext()
	loaded := make(map[fontSlot]bool, len(androidSystemFonts))
	matchSystemFonts(ctx, loaded)
	loadSystemFontsFromDir(ctx, "/system/fonts", loaded)
	return ctx
}

// LoadSystemFontsFromDir populates a [font.Context] by scanning dir for
// standard Android system font filenames.
func LoadSystemFontsFromDir(dir string) *font.Context {
	ctx := font.NewContext()
	loaded := make(map[fontSlot]bool, len(androidSystemFonts))
	loadSystemFontsFromDir(ctx, dir, loaded)
	return ctx
}

func loadSystemFontsFromDir(ctx *font.Context, dir string, loaded map[fontSlot]bool) {
	if ctx == nil || dir == "" {
		return
	}
	for _, spec := range androidSystemFonts {
		slot := fontSlot{family: spec.family, weight: spec.weight, italic: spec.italic}
		if loaded[slot] {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, spec.file))
		if err != nil {
			continue
		}
		if err := ctx.AddFont(spec.family, spec.weight, spec.italic, data); err == nil {
			loaded[slot] = true
		}
	}
}
