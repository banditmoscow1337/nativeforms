//go:build linux

package linux

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/banditmoscow1337/nativeforms/font"
)

type fontSlot struct {
	family string
	weight int
	italic bool
}

type fcMatchSpec struct {
	pattern string
	family  string
	weight  int
	italic  bool
}

type linuxFontCandidate struct {
	relPaths []string
	family   string
	weight   int
	italic   bool
}

var linuxFCMatchSpecs = []fcMatchSpec{
	{pattern: "sans-serif", family: "", weight: 400, italic: false},
	{pattern: "sans-serif:bold", family: "", weight: 700, italic: false},
	{pattern: "sans-serif:italic", family: "", weight: 400, italic: true},
	{pattern: "sans-serif:bold:italic", family: "", weight: 700, italic: true},
	{pattern: "monospace", family: "monospace", weight: 400, italic: false},
	{pattern: "monospace:bold", family: "monospace", weight: 700, italic: false},
}

var linuxSystemFontCandidates = []linuxFontCandidate{
	{
		relPaths: []string{
			"truetype/dejavu/DejaVuSans.ttf",
			"truetype/liberation2/LiberationSans-Regular.ttf",
			"truetype/liberation/LiberationSans-Regular.ttf",
			"truetype/noto/NotoSans-Regular.ttf",
			"TTF/DejaVuSans.ttf",
			"DejaVuSans.ttf",
		},
		family: "", weight: 400, italic: false,
	},
	{
		relPaths: []string{
			"truetype/dejavu/DejaVuSans-Bold.ttf",
			"truetype/liberation2/LiberationSans-Bold.ttf",
			"truetype/liberation/LiberationSans-Bold.ttf",
			"truetype/noto/NotoSans-Bold.ttf",
			"TTF/DejaVuSans-Bold.ttf",
			"DejaVuSans-Bold.ttf",
		},
		family: "", weight: 700, italic: false,
	},
	{
		relPaths: []string{
			"truetype/dejavu/DejaVuSans-Oblique.ttf",
			"truetype/liberation2/LiberationSans-Italic.ttf",
			"truetype/liberation/LiberationSans-Italic.ttf",
			"truetype/noto/NotoSans-Italic.ttf",
			"TTF/DejaVuSans-Oblique.ttf",
			"DejaVuSans-Oblique.ttf",
		},
		family: "", weight: 400, italic: true,
	},
	{
		relPaths: []string{
			"truetype/dejavu/DejaVuSans-BoldOblique.ttf",
			"truetype/liberation2/LiberationSans-BoldItalic.ttf",
			"truetype/liberation/LiberationSans-BoldItalic.ttf",
			"truetype/noto/NotoSans-BoldItalic.ttf",
			"TTF/DejaVuSans-BoldOblique.ttf",
			"DejaVuSans-BoldOblique.ttf",
		},
		family: "", weight: 700, italic: true,
	},
	{
		relPaths: []string{
			"truetype/dejavu/DejaVuSansMono.ttf",
			"truetype/liberation2/LiberationMono-Regular.ttf",
			"truetype/liberation/LiberationMono-Regular.ttf",
			"truetype/noto/NotoSansMono-Regular.ttf",
			"TTF/DejaVuSansMono.ttf",
			"DejaVuSansMono.ttf",
		},
		family: "monospace", weight: 400, italic: false,
	},
	{
		relPaths: []string{
			"truetype/dejavu/DejaVuSansMono-Bold.ttf",
			"truetype/liberation2/LiberationMono-Bold.ttf",
			"truetype/liberation/LiberationMono-Bold.ttf",
			"truetype/noto/NotoSansMono-Bold.ttf",
			"TTF/DejaVuSansMono-Bold.ttf",
			"DejaVuSansMono-Bold.ttf",
		},
		family: "monospace", weight: 700, italic: false,
	},
}

func defaultLinuxFontDirs() []string {
	dirs := []string{
		"/usr/share/fonts",
		"/usr/local/share/fonts",
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "fonts"))
	}
	return dirs
}

func parseFCMatchOutput(out []byte) string {
	path := strings.TrimSpace(string(out))
	if path == "" || strings.ContainsAny(path, "\r\n") {
		return ""
	}
	return path
}

func loadFontsViaFCMatch(ctx *font.Context, loaded map[fontSlot]bool) {
	bin, err := exec.LookPath("fc-match")
	if err != nil || bin == "" {
		return
	}
	for _, spec := range linuxFCMatchSpecs {
		slot := fontSlot{family: spec.family, weight: spec.weight, italic: spec.italic}
		if loaded[slot] {
			continue
		}
		c, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		out, err := exec.CommandContext(c, bin, "-f", "%{file}", spec.pattern).Output()
		cancel()
		if err != nil {
			continue
		}
		path := parseFCMatchOutput(out)
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if err := ctx.AddFont(spec.family, spec.weight, spec.italic, data); err == nil {
			loaded[slot] = true
		}
	}
}

// LoadSystemFonts populates a [font.Context] using fc-match (when available)
// and standard Linux font directories (/usr/share/fonts, /usr/local/share/fonts,
// and ~/.local/share/fonts). Missing or unreadable files are skipped.
func LoadSystemFonts() *font.Context {
	ctx := font.NewContext()
	loaded := make(map[fontSlot]bool, len(linuxSystemFontCandidates))
	loadFontsViaFCMatch(ctx, loaded)
	loadSystemFontsFromDirs(ctx, defaultLinuxFontDirs(), loaded)
	return ctx
}

// LoadSystemFontsFromDir populates a [font.Context] by scanning dirs for
// standard Linux sans-serif and monospace TrueType font filenames.
func LoadSystemFontsFromDir(dirs ...string) *font.Context {
	ctx := font.NewContext()
	loaded := make(map[fontSlot]bool, len(linuxSystemFontCandidates))
	loadSystemFontsFromDirs(ctx, dirs, loaded)
	return ctx
}

func loadSystemFontsFromDirs(ctx *font.Context, dirs []string, loaded map[fontSlot]bool) {
	if ctx == nil || len(dirs) == 0 {
		return
	}
	for _, cand := range linuxSystemFontCandidates {
		slot := fontSlot{family: cand.family, weight: cand.weight, italic: cand.italic}
		if loaded[slot] {
			continue
		}
		for _, dir := range dirs {
			if dir == "" {
				continue
			}
			for _, rel := range cand.relPaths {
				data, err := os.ReadFile(filepath.Join(dir, rel))
				if err != nil {
					continue
				}
				if err := ctx.AddFont(cand.family, cand.weight, cand.italic, data); err == nil {
					loaded[slot] = true
					break
				}
			}
			if loaded[slot] {
				break
			}
		}
	}
}
