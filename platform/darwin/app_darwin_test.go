//go:build darwin && (amd64 || arm64)

package darwin

import (
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func TestNilAppPostAndQuit(t *testing.T) {
	var a *App
	a.Post(func() {})
	a.Quit()
}

func TestShouldPollImmediately(t *testing.T) {
	mgr := ui.New()
	mgr.InvalidateLayout()

	hidden := &Window{
		manager:       mgr,
		width:         560,
		height:        600,
		geomValid:     false,
		cachedBoundsW: 560,
		cachedBoundsH: 600,
		cachedPixelW:  1120,
		cachedPixelH:  1200,
	}
	if shouldPollImmediately(hidden) {
		t.Fatalf("expected hidden window with geomValid=false not to poll immediately")
	}

	visible := &Window{
		manager:       mgr,
		width:         560,
		height:        600,
		geomValid:     true,
		cachedBoundsW: 560,
		cachedBoundsH: 600,
		cachedPixelW:  1120,
		cachedPixelH:  1200,
	}
	if !shouldPollImmediately(visible) {
		t.Fatalf("expected visible renderable dirty window to poll immediately")
	}

	closing := &Window{
		manager:       mgr,
		width:         560,
		height:        600,
		geomValid:     true,
		cachedBoundsW: 560,
		cachedBoundsH: 600,
		cachedPixelW:  1120,
		cachedPixelH:  1200,
	}
	closing.closing.Store(true)
	if shouldPollImmediately(closing) {
		t.Fatalf("expected closing window not to poll immediately")
	}

	mgr.BeginFrame(560, 600, 1.0/60.0)
	if shouldPollImmediately(visible) {
		t.Fatalf("expected clean window after BeginFrame not to poll immediately")
	}
}
