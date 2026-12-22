//go:build linux

package linux

import (
	"encoding/binary"
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func TestX11WireHelpers(t *testing.T) {
	ev := buildX11ClientMessage(0x1234, 0x99, x11IconicState, 1, 2, 3, 4)
	if ev[0] != 33 || ev[1] != 32 {
		t.Fatalf("ClientMessage header = (%d, %d), want (33, 32)", ev[0], ev[1])
	}
	if got := le.Uint32(ev[4:]); got != 0x1234 {
		t.Fatalf("ClientMessage window = %#x, want 0x1234", got)
	}
	if got := le.Uint32(ev[8:]); got != 0x99 {
		t.Fatalf("ClientMessage type = %#x, want 0x99", got)
	}
	if got := le.Uint32(ev[12:]); got != x11IconicState {
		t.Fatalf("ClientMessage d0 = %d, want %d", got, x11IconicState)
	}

	req := buildX11SendEvent(0x55, x11SubstructureRedirectMask|x11SubstructureNotifyMask, ev)
	if len(req) != 44 || req[0] != 25 || le.Uint32(req[4:]) != 0x55 {
		t.Fatalf("SendEvent header invalid: len=%d op=%d dest=%#x", len(req), req[0], le.Uint32(req[4:]))
	}

	hints := buildX11MinSizeHints(0x1234, 640, 480)
	if len(hints) != 24+18*4 || hints[0] != 18 || le.Uint32(hints[8:]) != 40 || le.Uint32(hints[12:]) != 41 {
		t.Fatalf("WM_NORMAL_HINTS header invalid")
	}
	if flags := le.Uint32(hints[24:]); flags != 1<<4 {
		t.Fatalf("WM_NORMAL_HINTS flags = %#x, want PMinSize (0x10)", flags)
	}
	if minW, minH := le.Uint32(hints[24+5*4:]), le.Uint32(hints[24+6*4:]); minW != 640 || minH != 480 {
		t.Fatalf("WM_NORMAL_HINTS min = (%d, %d), want (640, 480)", minW, minH)
	}

	w := NewX11(ui.New(), X11Options{Title: "x11"})
	w.SetPosition(100, 50)
	if !w.options.HasPosition || w.options.X != 100 || w.options.Y != 50 {
		t.Fatalf("SetPosition did not store position: %+v", w.options)
	}
	w.SetMinSize(-5, 300)
	if w.options.MinWidth != 0 || w.options.MinHeight != 300 {
		t.Fatalf("SetMinSize clamping failed: %dx%d", w.options.MinWidth, w.options.MinHeight)
	}
}

func TestParseWaylandToplevelStates(t *testing.T) {
	makePayload := func(states ...uint32) []byte {
		b := make([]byte, 12+len(states)*4)
		binary.LittleEndian.PutUint32(b[0:], 800)
		binary.LittleEndian.PutUint32(b[4:], 600)
		binary.LittleEndian.PutUint32(b[8:], uint32(len(states)*4))
		for i, s := range states {
			binary.LittleEndian.PutUint32(b[12+i*4:], s)
		}
		return b
	}

	if maxd, act := parseWaylandToplevelStates(makePayload()); maxd || act {
		t.Fatalf("empty states = (%v, %v), want (false, false)", maxd, act)
	}
	if maxd, act := parseWaylandToplevelStates(makePayload(1, 4)); !maxd || !act {
		t.Fatalf("states(1, 4) = (%v, %v), want (true, true)", maxd, act)
	}
	if maxd, act := parseWaylandToplevelStates(makePayload(4)); maxd || !act {
		t.Fatalf("states(4) = (%v, %v), want (false, true)", maxd, act)
	}
}
