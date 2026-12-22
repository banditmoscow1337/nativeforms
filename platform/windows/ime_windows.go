//go:build windows && (amd64 || arm64)

package windows

import (
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func utf16OffsetToRuneIndex(text string, utf16Offset int) int {
	if utf16Offset <= 0 {
		return 0
	}
	units := 0
	runes := 0
	for _, r := range text {
		if units >= utf16Offset {
			return runes
		}
		if r > 0xffff {
			units += 2
		} else {
			units++
		}
		runes++
	}
	return runes
}

func (w *Window) composition(hwnd, flags uintptr) {
	context := call(win.immGetContext, hwnd)
	if context == 0 {
		return
	}
	defer call(win.immReleaseContext, hwnd, context)
	read := func(which uintptr) string {
		length := int32(call(win.immGetComposition, context, which, 0, 0))
		if length <= 0 || length > 1024*1024 {
			return ""
		}
		units := make([]uint16, (int(length)+1)/2)
		copiedRaw, _, _ := syscall.SyscallN(win.immGetComposition, context, which, uintptr(unsafe.Pointer(&units[0])), uintptr(len(units)*2))
		copied := int32(copiedRaw)
		runtime.KeepAlive(units)
		if copied <= 0 {
			return ""
		}
		return string(utf16.Decode(units[:min(int(copied)/2, len(units))]))
	}
	if flags == 0 {
		w.manager.HandleEvent(ui.Event{Type: ui.CompositionUpdate, Text: ""})
	}
	if flags&gcsResultStr != 0 {
		w.manager.HandleEvent(ui.Event{Type: ui.CompositionEnd, Text: read(gcsResultStr)})
	}
	if flags&(gcsCompStr|gcsCursorPos) != 0 {
		text := read(gcsCompStr)
		ev := ui.Event{Type: ui.CompositionUpdate, Text: text}
		if flags&gcsCursorPos != 0 || text != "" {
			if pos := int32(call(win.immGetComposition, context, gcsCursorPos, 0, 0)); pos >= 0 {
				cursor := utf16OffsetToRuneIndex(text, int(pos&0xffff))
				ev.CompositionSelection = true
				ev.CompositionCursor = cursor
				ev.CompositionAnchor = cursor
			}
		}
		w.manager.HandleEvent(ev)
	}
	w.placeCandidateWithContext(context)
}

func (w *Window) placeCandidate(hwnd uintptr) {
	context := call(win.immGetContext, hwnd)
	if context == 0 {
		return
	}
	w.placeCandidateWithContext(context)
	call(win.immReleaseContext, hwnd, context)
}

func (w *Window) placeCandidateWithContext(context uintptr) {
	caret, ok := w.manager.FocusedCaretRect()
	if !ok {
		return
	}
	scale := w.scale()
	x, y := int32(caret.X*scale), int32(caret.Y*scale)
	h := max(int32(1), int32(caret.H*scale))
	w.candForm = candidateForm{
		Style:    cfsExclude,
		Position: point{X: x, Y: y + h},
		Area:     rect{Left: x, Top: y, Right: x + 2, Bottom: y + h},
	}
	_, _, _ = syscall.SyscallN(win.immSetCandidate, context, uintptr(unsafe.Pointer(&w.candForm)))
	keep(w)
}
