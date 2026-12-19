//go:build android && cgo

package android

import (
	"os"
	"sync"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/ebitengine/purego"
)

var (
	fontMatcherOnce   sync.Once
	fontMatcherOK     bool
	aFontMatcherNew   func() uintptr
	aFontMatcherFree  func(matcher uintptr)
	aFontMatcherStyle func(matcher uintptr, weight uint16, italic bool)
	aFontMatcherMatch func(matcher uintptr, family *byte, text *uint16, textLen uint32, runLen *uint32) uintptr
	aFontGetFilePath  func(f uintptr) uintptr
	aFontClose        func(f uintptr)
)

func loadFontMatcher() bool {
	fontMatcherOnce.Do(func() {
		lib, err := purego.Dlopen("libandroid.so", purego.RTLD_LAZY)
		if err != nil {
			return
		}
		syms := []struct {
			name string
			fn   any
		}{
			{"AFontMatcher_create", &aFontMatcherNew},
			{"AFontMatcher_destroy", &aFontMatcherFree},
			{"AFontMatcher_setStyle", &aFontMatcherStyle},
			{"AFontMatcher_match", &aFontMatcherMatch},
			{"AFont_getFontFilePath", &aFontGetFilePath},
			{"AFont_close", &aFontClose},
		}
		for _, s := range syms {
			addr, err := purego.Dlsym(lib, s.name)
			if err != nil || addr == 0 {
				return
			}
			purego.RegisterFunc(s.fn, addr)
		}
		fontMatcherOK = true
	})
	return fontMatcherOK
}

type fontMatcherQuery struct {
	androidFamily string
	targetFamily  string
	weight        uint16
	italic        bool
}

var aFontMatcherQueries = []fontMatcherQuery{
	{androidFamily: "sans-serif", targetFamily: "", weight: 400, italic: false},
	{androidFamily: "sans-serif", targetFamily: "", weight: 700, italic: false},
	{androidFamily: "sans-serif", targetFamily: "", weight: 400, italic: true},
	{androidFamily: "sans-serif", targetFamily: "", weight: 700, italic: true},
	{androidFamily: "serif", targetFamily: "serif", weight: 400, italic: false},
	{androidFamily: "serif", targetFamily: "serif", weight: 700, italic: false},
	{androidFamily: "monospace", targetFamily: "monospace", weight: 400, italic: false},
	{androidFamily: "monospace", targetFamily: "monospace", weight: 700, italic: false},
}

func matchSystemFonts(ctx *font.Context, loaded map[fontSlot]bool) {
	if ctx == nil || !loadFontMatcher() {
		return
	}
	matcher := aFontMatcherNew()
	if matcher == 0 {
		return
	}
	defer aFontMatcherFree(matcher)

	sample := []uint16{'A', 'g'}
	for _, q := range aFontMatcherQueries {
		slot := fontSlot{family: q.targetFamily, weight: int(q.weight), italic: q.italic}
		if loaded[slot] {
			continue
		}
		aFontMatcherStyle(matcher, q.weight, q.italic)
		famBytes := append([]byte(q.androidFamily), 0)
		var runLen uint32
		f := aFontMatcherMatch(matcher, &famBytes[0], &sample[0], uint32(len(sample)), &runLen)
		if f == 0 {
			continue
		}
		pathPtr := aFontGetFilePath(f)
		path := cStringFromPtr(pathPtr)
		aFontClose(f)
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if err := ctx.AddFont(q.targetFamily, int(q.weight), q.italic, data); err == nil {
			loaded[slot] = true
		}
	}
}

func cStringFromPtr(ptr uintptr) string {
	if ptr == 0 {
		return ""
	}
	const maxPathLen = 4096
	raw := unsafe.Slice((*byte)(unsafe.Add(nil, ptr)), maxPathLen)
	for i, b := range raw {
		if b == 0 {
			return string(raw[:i])
		}
	}
	return ""
}
