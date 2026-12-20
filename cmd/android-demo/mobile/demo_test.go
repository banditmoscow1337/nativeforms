package mobile

import (
	"strings"
	"sync/atomic"
	"testing"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform/android"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

type stubHost struct {
	frames atomic.Int32
}

func (h *stubHost) RequestFrame()                                       { h.frames.Add(1) }
func (h *stubHost) SetKeyboardVisible(bool, int32)                      {}
func (h *stubHost) UpdateCursorRect(float32, float32, float32, float32) {}
func (h *stubHost) ClipboardRead() string                               { return "stub-clip" }
func (h *stubHost) ClipboardWrite(string)                               {}
func (h *stubHost) Haptic(int32)                                        {}
func (h *stubHost) OpenFileDialog(int32, int32, string)                 {}
func (h *stubHost) OpenExternal(string, string) error                   { return nil }
func (h *stubHost) ShapeText(string, float32, float32) []byte           { return nil }

func TestDemoSessionSmoke(t *testing.T) {
	host := &stubHost{}
	sess, err := NewSession(host)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	defer sess.Close()

	sess.OnSurfaceCreated(0, 1080, 2400, 3.0)
	if host.frames.Load() == 0 {
		t.Fatalf("expected RequestFrame on surface creation")
	}
	sess.OnConfigurationChanged(false, 1.25)
	sess.OnInsetsChanged(96, 0, 72, 0, 0)
	_ = sess.OnFrame(16_000_000)
	if summary := sess.LastFrameSummary(); !strings.Contains(summary, "frame=1") {
		t.Fatalf("expected FrameObserver summary after frame 1, got %q", summary)
	}

	// Switch across all 5 tabs + list10k alias + virtual sub-views and touch-scroll each.
	for i, tabID := range []string{"controls", "editor", "list10k", "virtual", "nav", "profiler"} {
		sess.SelectTab(tabID)
		base := int64(32_000_000 + i*100_000_000)
		_ = sess.OnFrame(base)
		sess.OnTouch(android.ActionDown, 0, 540, 1200)
		sess.OnTouch(android.ActionMove, 0, 540, 900)
		sess.OnTouch(android.ActionUp, 0, 540, 800)
		_ = sess.OnFrame(base + 16_000_000)
	}

	// Exercise all 4 virtual sub-views.
	sess.SelectTab("virtual")
	for i, sub := range []string{"list", "table", "tree", "stack"} {
		sess.demo.selectVirtualSubView(sub)
		_ = sess.OnFrame(int64(700_000_000 + i*16_000_000))
	}

	// Stress-test rotations and background/foreground cycles.
	now := int64(900_000_000)
	for i := 0; i < 20; i++ {
		if i%2 == 0 {
			sess.OnSurfaceChanged(2400, 1080, 3.0)
		} else {
			sess.OnSurfaceChanged(1080, 2400, 3.0)
		}
		now += 16_000_000
		_ = sess.OnFrame(now)
		if i%5 == 0 {
			sess.OnSurfaceDestroyed()
			sess.OnSurfaceCreated(0, 1080, 2400, 3.0)
			now += 16_000_000
			_ = sess.OnFrame(now)
		}
	}
	sess.OnSurfaceDestroyed()
}

func TestDemoUniversalBackChain(t *testing.T) {
	host := &stubHost{}
	sess, err := NewSession(host)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	defer sess.Close()

	sess.OnSurfaceCreated(0, 1080, 2400, 3.0)
	sess.SelectTab("nav")
	_ = sess.OnFrame(16_000_000)

	// Push 2 routes on NavStack, open Drawer, and open a BottomSheet.
	sess.demo.pushDemoNavScreen()
	sess.demo.pushDemoNavScreen()
	sess.demo.drawer.Open()
	sess.demo.manager.OpenBottomSheet(ui.NewLabel("Test Sheet"), 200)
	_ = sess.OnFrame(32_000_000)

	// 1. Closes BottomSheet first.
	if !sess.OnBackPressed() || sess.demo.manager.PopupCount() != 0 || !sess.demo.drawer.IsOpen() || sess.demo.navStack.Depth() != 3 {
		t.Fatalf("step 1 failed: popups=%d drawer=%v depth=%d", sess.demo.manager.PopupCount(), sess.demo.drawer.IsOpen(), sess.demo.navStack.Depth())
	}
	// 2. Closes Drawer second.
	if !sess.OnBackPressed() || sess.demo.drawer.IsOpen() || sess.demo.navStack.Depth() != 3 {
		t.Fatalf("step 2 failed: drawer=%v depth=%d", sess.demo.drawer.IsOpen(), sess.demo.navStack.Depth())
	}
	// 3 & 4. Pops NavStack down to root.
	if !sess.OnBackPressed() || sess.demo.navStack.Depth() != 2 {
		t.Fatalf("step 3 failed: depth=%d", sess.demo.navStack.Depth())
	}
	if !sess.OnBackPressed() || sess.demo.navStack.Depth() != 1 {
		t.Fatalf("step 4 failed: depth=%d", sess.demo.navStack.Depth())
	}
	// 5. With backReturnToControls enabled, Back returns to Controls tab.
	sess.demo.backReturnToControls = true
	if !sess.OnBackPressed() || sess.demo.tabs.SelectedID != "controls" {
		t.Fatalf("step 5 failed: tab=%s", sess.demo.tabs.SelectedID)
	}
	// 6. At root on Controls tab, Back returns false so Android exits/minimizes.
	if sess.OnBackPressed() {
		t.Fatalf("step 6 failed: expected false at root")
	}
}

func TestDemoSelfTest(t *testing.T) {
	host := &stubHost{}
	sess, err := NewSession(host)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	defer sess.Close()

	sess.OnSurfaceCreated(0, 1080, 2400, 3.0)
	_ = sess.OnFrame(16_000_000)
	if !sess.demo.runSelfTests() {
		t.Fatalf("runSelfTests failed: %s", sess.demo.selfTestResult.Text)
	}
}

func TestDemoStartupFramingAndPhoneLayoutBounds(t *testing.T) {
	host := &stubHost{}
	sess, err := NewSession(host)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	defer sess.Close()

	// Exact Android startup order: WindowInsets arrive before surfaceCreated(density=3.0).
	sess.OnInsetsChanged(108, 0, 72, 0, 0)
	sess.OnSurfaceCreated(0, 1080, 2400, 3.0)
	_ = sess.OnFrame(16_000_000)

	if pad := sess.demo.root.Padding; pad.Top != 36 || pad.Bottom != 24 {
		t.Fatalf("root startup padding = %+v, want top=36 bottom=24", pad)
	}

	const viewportW = 360.5

	// Controls tab: counter row, toolbar, sliders must fit inside 360dp viewport.
	for name, b := range map[string]struct{ X, W float32 }{
		"header":       {sess.demo.header.Bounds().X, sess.demo.header.Bounds().W},
		"topToolbar":   {sess.demo.topToolbar.Bounds().X, sess.demo.topToolbar.Bounds().W},
		"btnCounter":   {sess.demo.btnCounter.Bounds().X, sess.demo.btnCounter.Bounds().W},
		"compactBtn":   {sess.demo.compactBtn.Bounds().X, sess.demo.compactBtn.Bounds().W},
		"statusBadge":  {sess.demo.statusBadge.Bounds().X, sess.demo.statusBadge.Bounds().W},
		"radiusSlider": {sess.demo.radiusSlider.Bounds().X, sess.demo.radiusSlider.Bounds().W},
	} {
		if b.W <= 0 || b.X+b.W > viewportW {
			t.Fatalf("controls.%s overflows 360dp viewport: x=%.1f w=%.1f", name, b.X, b.W)
		}
	}

	// Profiler tab: horizontal toggles must split width evenly within 360dp.
	sess.SelectTab("profiler")
	_ = sess.OnFrame(32_000_000)
	for name, b := range map[string]struct{ X, W float32 }{
		"trackAllocsToggle": {sess.demo.trackAllocsToggle.Bounds().X, sess.demo.trackAllocsToggle.Bounds().W},
		"stressToggle":      {sess.demo.stressToggle.Bounds().X, sess.demo.stressToggle.Bounds().W},
	} {
		if b.W <= 0 || b.X+b.W > viewportW {
			t.Fatalf("profiler.%s overflows 360dp viewport: x=%.1f w=%.1f", name, b.X, b.W)
		}
	}
}

func TestDemoQuickAddHighlightsIMEAndBottomSheet(t *testing.T) {
	host := &stubHost{}
	sess, err := NewSession(host)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	defer sess.Close()

	// 1080x2400 at density 3.0 -> 360x800 dp viewport.
	sess.OnSurfaceCreated(0, 1080, 2400, 3.0)
	sess.OnInsetsChanged(96, 0, 72, 0, 0)
	_ = sess.OnFrame(16_000_000)

	sheetContent := ui.NewStack(core.Vertical, 8)
	sheetContent.Padding = core.All(12)

	quickField := ui.NewTextField("", nil)
	quickField.Placeholder = "Новая задача..."
	highlightBg := core.RGBA(70, 140, 255, 70)
	quickField.OnChange = func(txt string) {
		if idx := strings.Index(txt, "завтра"); idx >= 0 {
			prefix := txt[:idx]
			utf16Start := 0
			for _, r := range prefix {
				if r >= 0x10000 {
					utf16Start += 2
				} else {
					utf16Start++
				}
			}
			utf16End := utf16Start + len([]rune("завтра"))
			rs, re := ui.UTF16SpanToRunes(txt, utf16Start, utf16End)
			quickField.SetHighlights([]ui.TextHighlightSpan{{
				Start:      rs,
				End:        re,
				Background: highlightBg,
				Radius:     4,
			}})
		}
	}

	chips := ui.NewWrap(6, 6,
		ui.NewChip("📅 Завтра", nil),
		ui.NewChip("🔔 16:00", nil),
	)
	btnRow := ui.NewStack(core.Horizontal, 8)
	cancelBtn := ui.NewButton("Отмена", nil)
	saveBtn := ui.NewButton("Сохранить", nil)
	cancelBtn.UIState().SetFlex(1)
	saveBtn.UIState().SetFlex(1)
	btnRow.Add(cancelBtn, saveBtn)

	sheetContent.Add(quickField, chips, btnRow)
	sess.demo.manager.OpenBottomSheet(sheetContent, 320)
	sess.demo.manager.SetFocus(quickField)

	// Simulate Android IME appearing (900 px = 300 dp) and committing Cyrillic + emoji text.
	sess.OnInsetsChanged(96, 0, 72, 0, 900)
	sess.OnCommitText("🚀 Созвон завтра 16:00")
	_ = sess.OnFrame(32_000_000)

	const imeTopDP = float32(500)
	if saveBottom := saveBtn.Bounds().Y + saveBtn.Bounds().H; saveBottom > imeTopDP+0.5 {
		t.Fatalf("BottomSheet Save button overlaps IME: bottom=%.1f, imeTop=%.1f", saveBottom, imeTopDP)
	}
	if cancelBottom := cancelBtn.Bounds().Y + cancelBtn.Bounds().H; cancelBottom > imeTopDP+0.5 {
		t.Fatalf("BottomSheet Cancel button overlaps IME: bottom=%.1f, imeTop=%.1f", cancelBottom, imeTopDP)
	}

	foundHighlight := false
	for _, cmd := range sess.demo.manager.Frame().Commands {
		if cmd.Kind == core.CommandRoundedRect && cmd.Tint == highlightBg && cmd.Rect.W > 0 {
			foundHighlight = true
			break
		}
	}
	if !foundHighlight {
		t.Fatalf("expected Quick-Add TextField highlight capsule in rendered frame commands")
	}

	sess.OnDeepLink("timegrid://quickadd")
	if !strings.Contains(sess.demo.deepLinkLabel.Text, "timegrid://quickadd") {
		t.Fatalf("expected deepLinkLabel updated, got %q", sess.demo.deepLinkLabel.Text)
	}
	sess.OnLifecycle(int32(android.LifecycleResumed))
	sess.OnLifecycle(int32(android.LifecycleTimeZoneChanged))
	if !strings.Contains(sess.demo.lifecycleLabel.Text, "Lifecycle:") {
		t.Fatalf("expected lifecycleLabel updated, got %q", sess.demo.lifecycleLabel.Text)
	}
	if sess.demo.strikeLabel == nil || !sess.demo.strikeLabel.Font.Strikethrough {
		t.Fatalf("expected Strikethrough label in android demo")
	}
	if sess.demo.clampedLabel == nil || sess.demo.clampedLabel.MaxLines != 2 {
		t.Fatalf("expected MaxLines(2) label in android demo")
	}
	if len(sess.demo.codeEditor.Diagnostics()) < 2 || sess.demo.codeEditor.DebugLine() != 16 {
		t.Fatalf("expected CodeEditor diagnostics and debug line in android demo")
	}
	if sess.demo.swipeCard == nil {
		t.Fatalf("expected SwipeContainer in android demo")
	}
	sess.demo.swipeCard.OnSwipeLeft()
	if !strings.Contains(sess.demo.swipeStatus.Text, "LEFT") {
		t.Fatalf("expected SwipeContainer OnSwipeLeft update, got %q", sess.demo.swipeStatus.Text)
	}
}

func BenchmarkDemoVirtualList10kFrame(b *testing.B) {
	host := &stubHost{}
	sess, err := NewSession(host)
	if err != nil {
		b.Fatalf("NewSession: %v", err)
	}
	defer sess.Close()

	sess.OnSurfaceCreated(0, 1080, 2400, 3.0)
	sess.SelectTab("list10k")
	_ = sess.OnFrame(16_000_000)

	b.ReportAllocs()
	b.ResetTimer()
	now := int64(32_000_000)
	for i := 0; i < b.N; i++ {
		now += 8_333_333
		sess.OnTouch(android.ActionDown, 0, 540, 1200)
		sess.OnTouch(android.ActionMove, 0, 540, 1140)
		sess.OnTouch(android.ActionUp, 0, 540, 1140)
		_ = sess.OnFrame(now)
	}
}

func BenchmarkDemoCodeEditorFrame(b *testing.B) {
	host := &stubHost{}
	sess, err := NewSession(host)
	if err != nil {
		b.Fatalf("NewSession: %v", err)
	}
	defer sess.Close()

	sess.OnSurfaceCreated(0, 1080, 2400, 3.0)
	sess.SelectTab("editor")
	_ = sess.OnFrame(16_000_000)

	b.ReportAllocs()
	b.ResetTimer()
	now := int64(32_000_000)
	for i := 0; i < b.N; i++ {
		now += 8_333_333
		sess.OnTouch(android.ActionDown, 0, 540, 1200)
		sess.OnTouch(android.ActionMove, 0, 540, 1150)
		sess.OnTouch(android.ActionUp, 0, 540, 1150)
		_ = sess.OnFrame(now)
	}
}
