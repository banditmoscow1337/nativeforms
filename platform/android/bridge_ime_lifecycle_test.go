package android

import (
	"errors"
	"strings"
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/widgets"
)

func TestIMEClipboardAndFileDialog(t *testing.T) {
	mgr := ui.New()
	field := widgets.NewTextField("", nil)
	passField := widgets.NewTextField("", nil)
	passField.Password = true
	multiField := widgets.NewTextField("", nil)
	multiField.Multiline = true

	root := widgets.NewPanel(ui.Vertical)
	root.Add(field, passField, multiField)
	mgr.SetRoot(root)

	host := &fakeHost{}
	app, err := NewApp(mgr, host, Options{})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()
	app.presenter = &fakePresenter{}
	bridge := NewBridge(app)

	bridge.OnSurfaceCreated(1, 400, 400, 1.0)
	bridge.OnFrame(16_000_000)

	mgr.Focus(field)
	bridge.OnFrame(32_000_000)
	if !host.keyboardVisible || host.keyboardType != InputTypeText {
		t.Fatalf("keyboard = (%v, %d), want (true, InputTypeText)", host.keyboardVisible, host.keyboardType)
	}
	if host.cursorUpdates == 0 {
		t.Fatalf("expected CaretRect update to reach UpdateCursorRect")
	}

	// Composition + FinishComposing must commit the active preedit text.
	bridge.OnSetComposing("привет", 1)
	if !field.TextInputComposing() {
		t.Fatalf("expected TextField to be composing after OnSetComposing")
	}
	bridge.OnFinishComposing()
	if field.TextInputComposing() {
		t.Fatalf("expected composing to end after OnFinishComposing")
	}
	if field.Text != "привет" {
		t.Fatalf("field.Text = %q, want %q", field.Text, "привет")
	}

	// CommitText during active composition replaces preedit cleanly.
	bridge.OnSetComposing("мир", 1)
	bridge.OnCommitText(" 🙂!")
	if field.TextInputComposing() {
		t.Fatalf("expected composing to clear after OnCommitText")
	}
	if field.Text != "привет 🙂!" {
		t.Fatalf("field.Text = %q, want %q", field.Text, "привет 🙂!")
	}

	// UTF-16 selection offsets: "привет " = 7 UTF-16 units, "🙂" = 2 UTF-16 units, "!" = 1 unit -> total 10.
	if s, e := bridge.GetSelectionStart(), bridge.GetSelectionEnd(); s != 10 || e != 10 {
		t.Fatalf("selection = (%d, %d), want (10, 10)", s, e)
	}
	// Select the emoji "🙂" (UTF-16 range [7, 9]) using reversed endpoints to test normalization.
	bridge.OnSetSelection(9, 7)
	if got := bridge.GetSelectedText(); got != "🙂" {
		t.Fatalf("GetSelectedText = %q, want %q", got, "🙂")
	}
	if before, after := bridge.GetTextBeforeCursor(20), bridge.GetTextAfterCursor(20); before != "привет " || after != "!" {
		t.Fatalf("surrounding = (%q, %q), want (%q, %q)", before, after, "привет ", "!")
	}

	// Delete surrounding: removes selected emoji + 1 UTF-16 unit before (" ") + 1 after ("!").
	bridge.OnDeleteSurrounding(1, 1)
	if field.Text != "привет" {
		t.Fatalf("after delete = %q, want %q", field.Text, "привет")
	}

	// Password and Multiline input types.
	mgr.Focus(passField)
	bridge.OnFrame(48_000_000)
	if !host.keyboardVisible || host.keyboardType != InputTypePassword {
		t.Fatalf("password field keyboard = (%v, %d), want (true, InputTypePassword)", host.keyboardVisible, host.keyboardType)
	}
	bridge.OnCommitText("secret")
	if got := bridge.GetTextBeforeCursor(10); got != "" {
		t.Fatalf("password field must not expose text before cursor, got %q", got)
	}

	mgr.Focus(multiField)
	bridge.OnFrame(64_000_000)
	if !host.keyboardVisible || host.keyboardType != InputTypeMultiline {
		t.Fatalf("multiline field keyboard = (%v, %d), want (true, InputTypeMultiline)", host.keyboardVisible, host.keyboardType)
	}

	// Clipboard round-trip.
	if err := app.SetClipboardText("nativeForms"); err != nil {
		t.Fatalf("SetClipboardText: %v", err)
	}
	clip, err := app.ClipboardText()
	if err != nil || clip != "nativeForms" {
		t.Fatalf("ClipboardText = (%q, %v), want (%q, nil)", clip, err, "nativeForms")
	}

	// FileDialog round-trips (OpenFile, OpenFolder, SaveFile).
	var modes []int32
	host.onOpenFileDialog = func(reqID, mode int32, defaultName string) {
		modes = append(modes, mode)
		go bridge.OnFileDialogResult(reqID, "content://docs/"+defaultName, "")
	}
	if p, err := app.OpenFile(); err != nil || p != "content://docs/" {
		t.Fatalf("OpenFile = (%q, %v)", p, err)
	}
	if p, err := app.OpenFolder(); err != nil || p != "content://docs/" {
		t.Fatalf("OpenFolder = (%q, %v)", p, err)
	}
	if p, err := app.SaveFile("report.txt"); err != nil || p != "content://docs/report.txt" {
		t.Fatalf("SaveFile = (%q, %v)", p, err)
	}
	if len(modes) != 3 || modes[0] != FileDialogOpenFile || modes[1] != FileDialogOpenFolder || modes[2] != FileDialogSaveFile {
		t.Fatalf("unexpected dialog modes: %v", modes)
	}
}

func TestIMEUTF16BaseWindowOffset(t *testing.T) {
	mgr := ui.New()
	field := widgets.NewTextField("", nil)
	// Build a document larger than core.TextInputWindowBytes (16000) so UTF16Base > 0.
	prefix := strings.Repeat("a", 20000)
	field.SetText(prefix + "hello🙂world")
	root := widgets.NewPanel(ui.Vertical)
	root.Add(field)
	mgr.SetRoot(root)

	host := &fakeHost{}
	app, err := NewApp(mgr, host, Options{})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()
	app.presenter = &fakePresenter{}
	bridge := NewBridge(app)

	bridge.OnSurfaceCreated(1, 400, 200, 1.0)
	bridge.OnFrame(16_000_000)
	mgr.Focus(field)

	// Move selection to the end of the document via SelectTextRange, then verify UTF-16 offsets.
	endByte := len(field.Text)
	if !mgr.SelectTextRange(endByte, endByte) {
		t.Fatalf("SelectTextRange to end failed")
	}
	state, ok := mgr.TextInputState()
	if !ok || state.UTF16Base == 0 {
		t.Fatalf("expected non-zero UTF16Base for large document, got ok=%v base=%d", ok, state.UTF16Base)
	}

	// Total UTF-16 length: 20000 + 5 ("hello") + 2 ("🙂") + 5 ("world") = 20012.
	if s, e := bridge.GetSelectionStart(), bridge.GetSelectionEnd(); s != 20012 || e != 20012 {
		t.Fatalf("selection = (%d, %d), want (20012, 20012)", s, e)
	}
	// Select "🙂" at absolute UTF-16 range [20005, 20007].
	bridge.OnSetSelection(20005, 20007)
	if got := bridge.GetSelectedText(); got != "🙂" {
		t.Fatalf("GetSelectedText = %q, want %q", got, "🙂")
	}
	if before, after := bridge.GetTextBeforeCursor(5), bridge.GetTextAfterCursor(5); before != "hello" || after != "world" {
		t.Fatalf("surrounding = (%q, %q), want (%q, %q)", before, after, "hello", "world")
	}
}

func TestConfigurationChangedThemeAndFontScale(t *testing.T) {
	mgr := ui.New()
	custom := ui.MobileTheme()
	custom.FontSize = 20
	mgr.SetTheme(custom)
	mgr.SetRoot(widgets.NewPanel(ui.Vertical))

	host := &fakeHost{}
	var gotFontScale float32
	app, err := NewApp(mgr, host, Options{
		OnFontScaleChanged: func(fs float32) { gotFontScale = fs },
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()
	app.presenter = &fakePresenter{}
	bridge := NewBridge(app)

	// Switch to light mode + 1.25x font scale.
	bridge.OnConfigurationChanged(false, 1.25)
	if app.DarkMode() {
		t.Fatalf("DarkMode() = true, want false")
	}
	if !mgr.Theme().IsLight() {
		t.Fatalf("expected LightTheme to be applied when darkMode=false")
	}
	if !mgr.Theme().IsMobile() || mgr.Theme().FontSize != 20 || mgr.Theme().ControlHeight != 48 || mgr.Theme().CornerRadius != 10 || mgr.Theme().Padding != 14 {
		t.Fatalf("mobile theme metrics not preserved: %+v", mgr.Theme())
	}
	if app.FontScale() != 1.25 || gotFontScale != 1.25 || mgr.DisplayScale() != 1.25 {
		t.Fatalf("fontScale mismatch: app=%v cb=%v mgr=%v", app.FontScale(), gotFontScale, mgr.DisplayScale())
	}

	// Switch back to dark mode + clamped font scale.
	bridge.OnConfigurationChanged(true, 10.0)
	if !app.DarkMode() || mgr.Theme().IsLight() || !mgr.Theme().IsMobile() {
		t.Fatalf("expected dark MobileTheme when darkMode=true, got %+v", mgr.Theme())
	}
	if app.FontScale() != 4.0 || mgr.DisplayScale() != 4.0 {
		t.Fatalf("expected fontScale clamped to 4.0, got app=%v mgr=%v", app.FontScale(), mgr.DisplayScale())
	}
}

func TestQuitUnblocksPendingFileDialog(t *testing.T) {
	host := &fakeHost{
		onOpenFileDialog: func(int32, int32, string) {
			// Intentionally never responds to simulate app closing mid-dialog.
		},
	}
	app, err := NewApp(ui.New(), host, Options{})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := app.OpenFile()
		done <- err
	}()

	// Wait until dialog waiter is registered.
	for {
		app.dialogMu.Lock()
		n := len(app.dialogWaiter)
		app.dialogMu.Unlock()
		if n > 0 {
			break
		}
	}
	app.Quit()

	if err := <-done; err == nil {
		t.Fatalf("expected OpenFile to return an error on Quit")
	}
}

func TestDeepLinkLifecycleAndOpenExternal(t *testing.T) {
	host := &fakeHost{}
	var deepLinks []string
	var states []LifecycleState
	app, err := NewApp(ui.New(), host, Options{
		OnDeepLink: func(uri string) {
			deepLinks = append(deepLinks, uri)
		},
		OnLifecycle: func(s LifecycleState) {
			states = append(states, s)
		},
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	bridge := NewBridge(app)

	// Empty deep link is ignored.
	bridge.OnDeepLink("")
	bridge.OnDeepLink("timegrid://day/2026-10-18")
	bridge.OnDeepLink("timegrid://quickadd")
	if len(deepLinks) != 2 || deepLinks[0] != "timegrid://day/2026-10-18" || deepLinks[1] != "timegrid://quickadd" {
		t.Fatalf("deepLinks = %v, want 2 URIs", deepLinks)
	}
	if host.frameRequests.Load() == 0 {
		t.Fatalf("expected OnDeepLink to request a frame")
	}

	// Lifecycle transitions (unknown state ignored).
	bridge.OnLifecycle(int32(LifecycleResumed))
	bridge.OnLifecycle(int32(LifecyclePaused))
	bridge.OnLifecycle(int32(LifecycleTimeZoneChanged))
	bridge.OnLifecycle(99)
	if len(states) != 3 || states[0] != LifecycleResumed || states[1] != LifecyclePaused || states[2] != LifecycleTimeZoneChanged {
		t.Fatalf("lifecycle states = %v", states)
	}

	// OpenExternal forwarding and validation.
	var gotTarget, gotMime string
	host.onOpenExternal = func(uriOrPath, mimeType string) error {
		gotTarget, gotMime = uriOrPath, mimeType
		return nil
	}
	if err := app.OpenExternal("  /data/user/0/app/cache/spec.pdf  ", " application/pdf "); err != nil {
		t.Fatalf("OpenExternal failed: %v", err)
	}
	if gotTarget != "/data/user/0/app/cache/spec.pdf" || gotMime != "application/pdf" {
		t.Fatalf("OpenExternal forwarded (%q, %q)", gotTarget, gotMime)
	}
	if err := app.OpenExternal("   ", ""); err == nil {
		t.Fatalf("expected OpenExternal with blank target to fail")
	}
	hostErr := errors.New("no activity found")
	host.onOpenExternal = func(string, string) error { return hostErr }
	if err := app.OpenExternal("timegrid://item/42", ""); !errors.Is(err, hostErr) {
		t.Fatalf("OpenExternal err = %v, want %v", err, hostErr)
	}

	// After Quit, bridge hooks are no-ops and OpenExternal errors.
	app.Quit()
	bridge.OnDeepLink("timegrid://ignored")
	bridge.OnLifecycle(int32(LifecycleResumed))
	if len(deepLinks) != 2 || len(states) != 3 {
		t.Fatalf("callbacks fired after Quit: deepLinks=%d states=%d", len(deepLinks), len(states))
	}
	if err := app.OpenExternal("timegrid://item/42", ""); err == nil {
		t.Fatalf("expected OpenExternal after Quit to fail")
	}

	// Nil host returns ErrUnsupported.
	noHostApp, err := NewApp(ui.New(), nil, Options{})
	if err != nil {
		t.Fatalf("NewApp(nil host): %v", err)
	}
	defer noHostApp.Quit()
	if err := noHostApp.OpenExternal("/tmp/a.txt", "text/plain"); !errors.Is(err, platform.ErrUnsupported) {
		t.Fatalf("nil-host OpenExternal err = %v, want ErrUnsupported", err)
	}
}
