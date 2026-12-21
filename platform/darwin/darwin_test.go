//go:build darwin && (amd64 || arm64)

package darwin

import (
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func TestAppKitCoordinateConversions(t *testing.T) {
	const screenH = 900.0

	// Top-left (120, 24) on a 900pt display -> AppKit top-left point (120, 876).
	pt := topLeftToAppKitPoint(120, 24, screenH)
	if pt.X != 120 || pt.Y != 876 {
		t.Fatalf("topLeftToAppKitPoint(120, 24, 900) = %+v, want {120 876}", pt)
	}

	// Menu-bar status item at AppKit Y=876..900 (height 24, width 88, X=1100)
	// should map to top-left rect (1100, 0, 88, 24).
	r := appKitRectToTopLeft(rect{
		Origin: point{X: 1100, Y: 876},
		Size:   size{W: 88, H: 24},
	}, screenH)
	want := ui.Rect{X: 1100, Y: 0, W: 88, H: 24}
	if r != want {
		t.Fatalf("appKitRectToTopLeft = %+v, want %+v", r, want)
	}

	// Round-trip top-left corner of converted rect back to AppKit point.
	back := topLeftToAppKitPoint(int(r.X), int(r.Y), screenH)
	if back.X != 1100 || back.Y != 900 {
		t.Fatalf("round-trip topLeftToAppKitPoint = %+v, want {1100 900}", back)
	}
}

func TestWindowGeometryOptionsPreOpen(t *testing.T) {
	var nilWin *Window
	nilWin.SetPosition(10, 20)
	nilWin.SetMinSize(1024, 680)

	mgr := ui.New()
	w := New(mgr, Options{
		Title:         "TimeGrid",
		Width:         1200,
		Height:        800,
		MinWidth:      1024,
		MinHeight:     680,
		Floating:      true,
		PopoverWindow: true,
	})
	w.SetPosition(320, 40)
	if !w.options.HasPosition || w.options.X != 320 || w.options.Y != 40 {
		t.Fatalf("SetPosition did not store position: %+v", w.options)
	}
	w.SetMinSize(-50, 680)
	if w.options.MinWidth != 0 || w.options.MinHeight != 680 {
		t.Fatalf("SetMinSize clamping failed: min=(%d,%d)", w.options.MinWidth, w.options.MinHeight)
	}
}

func TestTrayClickClassificationAndPreRunState(t *testing.T) {
	if isTrayContextClick(2, 0) {
		t.Fatal("left mouse up without Control should not be treated as context click")
	}
	if !isTrayContextClick(nsEventTypeRightMouseUp, 0) {
		t.Fatal("right mouse up should be treated as context click")
	}
	if !isTrayContextClick(2, nsEventModifierFlagControl) {
		t.Fatal("Control+left click should be treated as context click")
	}

	var nilApp *App
	if _, ok := nilApp.TrayAnchor(); ok {
		t.Fatal("nil App.TrayAnchor should return false")
	}
	nilApp.SetTrayTitle("15:30 Созвон")

	app := NewApp()
	if _, ok := app.TrayAnchor(); ok {
		t.Fatal("non-running App.TrayAnchor should return false")
	}
	clicked := false
	if err := app.SetTray(TrayOptions{
		Title:   "14:00 Планирование",
		OnClick: func() { clicked = true },
		Menu: []ui.MenuItem{
			{Label: "Открыть TimeGrid"},
		},
	}); err != nil {
		t.Fatalf("SetTray failed: %v", err)
	}
	app.SetTrayTitle("15:30 Созвон")

	app.trayMu.Lock()
	defer app.trayMu.Unlock()
	if app.pendingTray == nil {
		t.Fatal("pendingTray should remain set after SetTrayTitle")
	}
	if app.pendingTray.Title != "15:30 Созвон" {
		t.Fatalf("pendingTray.Title = %q, want %q", app.pendingTray.Title, "15:30 Созвон")
	}
	if len(app.pendingTray.Menu) != 1 || app.pendingTray.OnClick == nil {
		t.Fatal("SetTrayTitle must preserve menu and OnClick handler")
	}
	app.pendingTray.OnClick()
	if !clicked {
		t.Fatal("preserved OnClick handler did not run")
	}
}

func TestIsExternalURLAndValidation(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"https" + "://jira.local/browse/TG-42", true},
		{"http" + "://localhost:8080/tasks", true},
		{"mailto:team@example.invalid", true},
		{"file:///tmp/report.pdf", true},
		{"/tmp/timegrid/cas/doc.pdf", false},
		{"./relative/file.txt", false},
		{"C:\\Users\\bm\\file.txt", false},
	}
	for _, tc := range cases {
		if got := isExternalURL(tc.in); got != tc.want {
			t.Errorf("isExternalURL(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	if err := OpenExternal("   "); err == nil {
		t.Fatal("OpenExternal with whitespace should fail")
	}
}

func TestAppOnDeepLinkQueueAndDispatch(t *testing.T) {
	var nilApp *App
	nilApp.OnDeepLink(func(string) {})
	nilApp.dispatchDeepLink("timegrid://day/2026-10-18")

	app := NewApp()
	// URIs arriving before handler registration are queued; blank URIs are ignored.
	app.dispatchDeepLink("   ")
	app.dispatchDeepLink("  timegrid://day/2026-10-18  ")
	app.dispatchDeepLink("timegrid://item/42")

	var got []string
	app.OnDeepLink(func(uri string) { got = append(got, uri) })
	if len(got) != 2 || got[0] != "timegrid://day/2026-10-18" || got[1] != "timegrid://item/42" {
		t.Fatalf("flushed deep links = %v, want [timegrid://day/2026-10-18 timegrid://item/42]", got)
	}

	// Subsequent URIs dispatch directly to the registered handler.
	app.dispatchDeepLink("timegrid://quickadd")
	if len(got) != 3 || got[2] != "timegrid://quickadd" {
		t.Fatalf("dispatched deep links = %v, want trailing timegrid://quickadd", got)
	}

	// Clearing the handler stops delivery and resumes queuing.
	app.OnDeepLink(nil)
	app.dispatchDeepLink("timegrid://day/2026-10-19")
	if len(got) != 3 {
		t.Fatalf("cleared handler unexpectedly received %v", got)
	}
}
