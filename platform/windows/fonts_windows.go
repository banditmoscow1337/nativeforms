//go:build windows && (amd64 || arm64)

package windows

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

var windowsSystemFonts = []systemFontSpec{
	{file: "segoeui.ttf", family: "", weight: 400, italic: false},
	{file: "segoeuib.ttf", family: "", weight: 700, italic: false},
	{file: "segoeuii.ttf", family: "", weight: 400, italic: true},
	{file: "segoeuiz.ttf", family: "", weight: 700, italic: true},
	{file: "arial.ttf", family: "", weight: 400, italic: false},
	{file: "arialbd.ttf", family: "", weight: 700, italic: false},
	{file: "ariali.ttf", family: "", weight: 400, italic: true},
	{file: "arialbi.ttf", family: "", weight: 700, italic: true},
	{file: "consola.ttf", family: "monospace", weight: 400, italic: false},
	{file: "consolab.ttf", family: "monospace", weight: 700, italic: false},
	{file: "consolai.ttf", family: "monospace", weight: 400, italic: true},
	{file: "consolaz.ttf", family: "monospace", weight: 700, italic: true},
	{file: "cour.ttf", family: "monospace", weight: 400, italic: false},
	{file: "courbd.ttf", family: "monospace", weight: 700, italic: false},
	{file: "seguiemj.ttf", family: "emoji", weight: 400, italic: false},
	{file: "seguisym.ttf", family: "symbol", weight: 400, italic: false},
}

// LoadSystemFonts populates a [font.Context] by scanning %WINDIR%\Fonts
// (defaulting to C:\Windows\Fonts). Missing or unreadable files are skipped so
// the context remains usable with the built-in fallback rasterizer.
func LoadSystemFonts() *font.Context {
	windir := os.Getenv("WINDIR")
	if windir == "" {
		windir = `C:\Windows`
	}
	return LoadSystemFontsFromDir(filepath.Join(windir, "Fonts"))
}

// LoadSystemFontsFromDir populates a [font.Context] by scanning dir for
// standard Windows system TrueType font filenames.
func LoadSystemFontsFromDir(dir string) *font.Context {
	ctx := font.NewContext()
	loaded := make(map[fontSlot]bool, len(windowsSystemFonts))
	loadSystemFontsFromDir(ctx, dir, loaded)
	return ctx
}

func loadSystemFontsFromDir(ctx *font.Context, dir string, loaded map[fontSlot]bool) {
	if ctx == nil || dir == "" {
		return
	}
	for _, spec := range windowsSystemFonts {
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
