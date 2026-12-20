package demokit

import (
	"image/color"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func TestResourcesAndFormatting(t *testing.T) {
	icon := MakeProceduralIcon(20, color.NRGBA{R: 255, G: 0, B: 0, A: 255}, color.NRGBA{R: 0, G: 0, B: 255, A: 255})
	if icon == nil {
		t.Fatal("MakeProceduralIcon returned nil")
	}
	checker := MakeCheckerboardResource(48, 24, color.NRGBA{R: 10, G: 20, B: 30, A: 255}, color.NRGBA{R: 200, G: 210, B: 220, A: 255})
	if checker == nil {
		t.Fatal("MakeCheckerboardResource returned nil")
	}

	if len(DarkSyntaxPalette()) != 6 || len(LightSyntaxPalette()) != 6 {
		t.Fatalf("unexpected syntax palette sizes: dark=%d light=%d", len(DarkSyntaxPalette()), len(LightSyntaxPalette()))
	}
	if len(SwatchDemoColors()) != 16 {
		t.Fatalf("expected 16 swatch colors, got %d", len(SwatchDemoColors()))
	}

	if got := FormatBytes(512); got != "512 B" {
		t.Fatalf("FormatBytes(512) = %q, want %q", got, "512 B")
	}
	if got := FormatBytes(1536); got != "1.50 KiB" {
		t.Fatalf("FormatBytes(1536) = %q, want %q", got, "1.50 KiB")
	}
	if got := NonEmpty("", "fallback"); got != "fallback" {
		t.Fatalf("NonEmpty empty = %q, want fallback", got)
	}
	if got := NonEmpty("ok", "fallback"); got != "ok" {
		t.Fatalf("NonEmpty ok = %q, want ok", got)
	}

	var buf [16]byte
	if got := string(AppendFourDigitInt(buf[:0], 7)); got != "0007" {
		t.Fatalf("AppendFourDigitInt(7) = %q, want 0007", got)
	}
	if got := string(AppendFourDigitInt(buf[:0], 12345)); got != "12345" {
		t.Fatalf("AppendFourDigitInt(12345) = %q, want 12345", got)
	}
	if got := string(AppendFourDigitInt(buf[:0], -42)); got != "-0042" {
		t.Fatalf("AppendFourDigitInt(-42) = %q, want -0042", got)
	}

	srcDefault := SampleGoSource("")
	if !strings.Contains(srcDefault, `"benchmark"`) {
		t.Fatalf("SampleGoSource default missing benchmark tag")
	}
	srcMobile := SampleGoSource("android-benchmark")
	if !strings.Contains(srcMobile, `"android-benchmark"`) {
		t.Fatalf("SampleGoSource mobile missing android-benchmark tag")
	}
}

func TestVirtualModels(t *testing.T) {
	icons := []*core.ImageResource{
		MakeProceduralIcon(16, color.NRGBA{R: 80, G: 175, B: 255, A: 255}, color.NRGBA{R: 28, G: 76, B: 170, A: 255}),
		MakeProceduralIcon(16, color.NRGBA{R: 90, G: 225, B: 165, A: 255}, color.NRGBA{R: 20, G: 120, B: 80, A: 255}),
	}

	// ListModel
	lmDesktop := NewListModel(100, icons, false)
	if lmDesktop.Len() != 100 || lmDesktop.ID(42) != "42" {
		t.Fatalf("unexpected desktop list len/id")
	}
	if got := lmDesktop.Label(0); got != "Item #0000 — VirtualList Row (Icon=true)" {
		t.Fatalf("desktop list label(0) = %q", got)
	}
	if got := lmDesktop.Label(1); got != "Item #0001 — VirtualList Row (Icon=false)" {
		t.Fatalf("desktop list label(1) = %q", got)
	}
	if lmDesktop.Icon(0) == nil || lmDesktop.Icon(1) != nil {
		t.Fatalf("unexpected list icon parity")
	}
	lmDesktop.Resize(2048)
	if lmDesktop.Len() != 2048 {
		t.Fatalf("list resize failed")
	}

	lmCompact := NewListModel(10, icons, true)
	if got := lmCompact.Label(0); got != "Item #0000 — VirtualList (Icon)" {
		t.Fatalf("compact list label(0) = %q", got)
	}

	// TableModel
	tm := NewTableModel(50, icons, DefaultDesktopTableHeaders(), DefaultDesktopTableNames())
	if tm.Len() != 50 || tm.Columns() != 5 || tm.Header(3) != "Latency (us)" {
		t.Fatalf("unexpected table metadata")
	}
	if tm.ID(7) != "row-7" || tm.Cell(7, 0) != "ROW-0007" || tm.Cell(7, 2) != "WARN" || tm.Cell(8, 2) != "OK" {
		t.Fatalf("unexpected table cells: id=%q c0=%q c2(7)=%q c2(8)=%q", tm.ID(7), tm.Cell(7, 0), tm.Cell(7, 2), tm.Cell(8, 2))
	}
	if tm.CellIcon(0, 0) == nil || tm.CellIcon(0, 1) != nil {
		t.Fatalf("unexpected table cell icon")
	}
	tm.Resize(1000)
	if tm.Len() != 1000 {
		t.Fatalf("table resize failed")
	}

	// TreeModel
	dt := DefaultDesktopTreeModel(icons)
	mt := DefaultMobileTreeModel(icons)
	if dt.Roots() != 4 || mt.Roots() != 4 {
		t.Fatalf("unexpected tree roots: desktop=%d mobile=%d", dt.Roots(), mt.Roots())
	}
	if dt.Children("root-widgets") == 0 || mt.Children("root-mobile") == 0 {
		t.Fatalf("unexpected empty tree children")
	}

	// StackModel
	sm := NewStackModel(10, StackModelOptions{Prefix: "Row", BaseHeight: 48, LabelWidth: 110, LabelHeight: 40, DefaultValue: "Init"})
	if sm.Len() != 10 || sm.Height(0) != 48 || sm.Height(1) != 54 {
		t.Fatalf("unexpected stack model sizing")
	}
	row := sm.Build(0)
	sm.Resize(20, "Row[1k]")
	sm.Update(1, row)
	panel, ok := row.(*ui.Panel)
	if !ok {
		t.Fatalf("expected *ui.Panel row")
	}
	lbl, ok := panel.UIState().ChildAt(0).(*ui.Label)
	if !ok || lbl.Text != "Row[1k] #0001" {
		t.Fatalf("unexpected recycled row label: %q", lbl.Text)
	}
}

func TestWidgetsDragDropAndCanvas(t *testing.T) {
	icon := MakeProceduralIcon(20, color.NRGBA{R: 80, G: 175, B: 255, A: 255}, color.NRGBA{R: 28, G: 76, B: 170, A: 255})
	cw := NewCustomCanvasWidget(icon, false)
	cw.SetPhase(1.25)
	if cw.Phase() != 1.25 {
		t.Fatalf("CustomCanvasWidget.Phase() = %v, want 1.25", cw.Phase())
	}
	if !cw.Cull(core.Rect{X: 100, Y: 100, W: 50, H: 50}) {
		t.Fatalf("expected zero-bounds canvas widget to be culled outside viewport")
	}

	card := NewDragCard("JIRA-42 Fix sync", true)
	var droppedTitle string
	slot := NewDropSlot(true, func(title string) {
		droppedTitle = title
	})

	payload := card.DragPayloadAt(core.Vec2{})
	if payload == nil || !slot.CanDrop(payload, core.Vec2{}) {
		t.Fatalf("DropSlot rejected valid DragCard payload")
	}
	slot.OnDragOver(payload, core.Vec2{})
	if !slot.OnDrop(payload, core.Vec2{}) {
		t.Fatalf("DropSlot.OnDrop returned false")
	}
	if slot.Dropped() != "JIRA-42 Fix sync" || droppedTitle != "JIRA-42 Fix sync" {
		t.Fatalf("unexpected dropped state: slot=%q cb=%q", slot.Dropped(), droppedTitle)
	}
	slot.Reset()
	if slot.Dropped() != "" {
		t.Fatalf("DropSlot.Reset did not clear dropped title")
	}
}

func TestFrameStatsAndThrottledText(t *testing.T) {
	var fs FrameStats
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 25; i++ {
				fs.Record(core.FrameSample{
					Build:        time.Duration(id+1) * time.Millisecond,
					Layout:       500 * time.Microsecond,
					Paint:        2 * time.Millisecond,
					AllocBytes:   128,
					AllocObjects: 2,
				})
			}
		}(g)
	}
	wg.Wait()

	snap := fs.Snapshot()
	if snap.Frames != 100 {
		t.Fatalf("Frames = %d, want 100", snap.Frames)
	}
	if snap.MaxBuild != 4*time.Millisecond || snap.MaxPaint != 2*time.Millisecond || snap.MaxLayout != 500*time.Microsecond {
		t.Fatalf("unexpected peaks: build=%v layout=%v paint=%v", snap.MaxBuild, snap.MaxLayout, snap.MaxPaint)
	}
	if snap.AllocBytesSum != 12800 || snap.AllocObjSum != 200 {
		t.Fatalf("unexpected alloc sums: bytes=%d objs=%d", snap.AllocBytesSum, snap.AllocObjSum)
	}
	fs.Reset()
	if fs.Snapshot().Frames != 0 {
		t.Fatalf("Reset did not zero FrameStats")
	}

	var tt ThrottledText
	calls := 0
	v1 := tt.Format(time.Hour, func() string { calls++; return "v1" })
	v2 := tt.Format(time.Hour, func() string { calls++; return "v2" })
	if v1 != "v1" || v2 != "v1" || calls != 1 {
		t.Fatalf("ThrottledText did not cache: v1=%q v2=%q calls=%d", v1, v2, calls)
	}
	tt.Reset()
	v3 := tt.Format(time.Hour, func() string { calls++; return "v3" })
	if v3 != "v3" || calls != 2 {
		t.Fatalf("ThrottledText.Reset did not invalidate: v3=%q calls=%d", v3, calls)
	}

	mem := ReadRuntimeMemSnapshot()
	if mem.HeapSys == 0 && mem.TotalSys == 0 {
		t.Fatalf("ReadRuntimeMemSnapshot returned all zeros")
	}
}

func TestHostAndShellState(t *testing.T) {
	mgr := core.New()
	lm := core.NewLanguageManager("en")
	lm.Register("en", map[string]string{
		"tab.dyn_title": "Dynamic %s",
		"tab.dyn_info":  "Info %s",
		"tab.dyn_dirty": "Mark Dirty",
		"tab.dyn_lock":  "Lock Tab",
	})
	lm.Register("ru", map[string]string{
		"tab.dyn_title": "Динамическая %s",
		"tab.dyn_info":  "Инфо %s",
		"tab.dyn_dirty": "Пометить",
		"tab.dyn_lock":  "Заблокировать",
	})
	mgr.SetTheme(core.DefaultTheme())
	mgr.SetLanguageManager(lm)

	var logs []string
	var synced bool
	h := &Host{
		Manager:    mgr,
		Lang:       lm,
		DarkTheme:  core.DefaultTheme(),
		LightTheme: core.LightTheme(),
		Compact:    true,
		Logf: func(format string, args ...any) {
			logs = append(logs, format)
		},
		OnStateSync: func() { synced = true },
	}
	h.Sync()
	if !synced {
		t.Fatal("Host.Sync did not invoke OnStateSync")
	}
	if h.Tr("tab.dyn_lock") != "Lock Tab" {
		t.Fatalf("Host.Tr = %q, want Lock Tab", h.Tr("tab.dyn_lock"))
	}

	s := NewShellState(h)
	s.Header = ui.NewPanel(core.Horizontal)
	s.Footer = ui.NewPanel(core.Horizontal)
	s.LangSelect = ui.NewSegmentedControl([]ui.RadioOption{{ID: "en", Label: "EN"}, {ID: "ru", Label: "RU"}}, "en", nil)
	s.ComboScale = ui.NewComboBox([]ui.RadioOption{{ID: "1.000", Label: "1x"}, {ID: "1.500", Label: "1.5x"}}, "1.000", nil)
	s.ProgressBar = ui.NewProgressBar(0.5)
	s.OverlayBadge = ui.NewLabel("OVERLAY")
	s.Tabs = ui.NewTabs([]ui.Tab{{ID: "main", Title: "Main", Content: ui.NewLabel("x")}}, "main", nil)
	btn := ui.NewButton("Test", nil)
	s.FramelessControls = []core.Component{btn}
	s.RoundedControls = []core.Component{btn}
	s.AutoSizeControls = []core.Component{btn}

	var appliedLocale string
	s.OnLocaleApplied = func(loc string) { appliedLocale = loc }

	// Theme toggle
	s.ToggleTheme()
	if !s.IsLight || !mgr.Theme().IsLight() || s.Header.Background != h.LightTheme.Header {
		t.Fatalf("ToggleTheme -> light failed")
	}
	s.ToggleTheme()
	if s.IsLight || mgr.Theme().IsLight() || s.Header.Background != h.DarkTheme.Header {
		t.Fatalf("ToggleTheme -> dark failed")
	}

	// Language toggle & validation
	s.ToggleLanguage()
	if mgr.Locale() != "ru" || s.LangSelect.SelectedID != "ru" || appliedLocale != "ru" {
		t.Fatalf("ToggleLanguage -> ru failed: locale=%q seg=%q cb=%q", mgr.Locale(), s.LangSelect.SelectedID, appliedLocale)
	}
	s.SetLanguage("invalid")
	if mgr.Locale() != "en" {
		t.Fatalf("SetLanguage(invalid) should fall back to en, got %q", mgr.Locale())
	}

	// Display scale
	s.SetDisplayScale(1.5)
	if mgr.DisplayScale() != 1.5 || s.ComboScale.SelectedID != "1.500" {
		t.Fatalf("SetDisplayScale(1.5) failed: scale=%v combo=%q", mgr.DisplayScale(), s.ComboScale.SelectedID)
	}

	// Frameless, CornerRadius, AutoSize
	s.SetFramelessControls(true)
	if !btn.Frameless() {
		t.Fatal("SetFramelessControls(true) failed")
	}
	s.SetCornerRadius(12)
	if btn.CornerRadius() != 12 || h.DarkTheme.CornerRadius != 12 || h.LightTheme.CornerRadius != 12 {
		t.Fatal("SetCornerRadius(12) failed")
	}
	s.SetAutoSize(true)
	if !btn.AutoSize() {
		t.Fatal("SetAutoSize(true) failed")
	}

	// Accent color + automatic contrast
	bright := core.RGBA(250, 240, 100, 255)
	s.ApplyPickedAccentColor(bright)
	if s.ProgressBar.Fill != bright || s.OverlayBadge.Color != core.RGBA(15, 18, 24, 255) {
		t.Fatalf("ApplyPickedAccentColor(bright) contrast/fill mismatch")
	}
	dark := core.RGBA(20, 30, 60, 255)
	s.ApplyPickedAccentColor(dark)
	if s.OverlayBadge.Color != core.RGBA(255, 255, 255, 255) {
		t.Fatalf("ApplyPickedAccentColor(dark) contrast mismatch")
	}

	// OpenDynamicTab
	beforeTabs := len(s.Tabs.Tabs)
	s.OpenDynamicTab()
	if len(s.Tabs.Tabs) != beforeTabs+1 {
		t.Fatalf("OpenDynamicTab did not add tab: got %d, want %d", len(s.Tabs.Tabs), beforeTabs+1)
	}
	if len(logs) == 0 {
		t.Fatal("expected Host.Log to record shell actions")
	}
}

func TestEditorSuiteAndVirtualSuite(t *testing.T) {
	mgr := core.New()
	lm := core.NewLanguageManager("en")
	lm.Register("en", map[string]string{
		"ed.info_fmt":    "v%d lines=%d L%d:C%d sym=%s vis=%d..%d bps=%v",
		"virt.init_log":  "init log\n",
		"virt.btn_1k":    "1k",
		"virt.btn_10k":   "10k",
		"virt.btn_50k":   "50k",
		"virt.btn_expand": "Expand",
		"virt.btn_log":   "+100",
		"virt.btn_clear": "Clear",
	})
	mgr.SetTheme(core.DefaultTheme())
	mgr.SetLanguageManager(lm)

	icons := []*core.ImageResource{
		MakeProceduralIcon(16, color.NRGBA{R: 80, G: 175, B: 255, A: 255}, color.NRGBA{R: 28, G: 76, B: 170, A: 255}),
		MakeProceduralIcon(16, color.NRGBA{R: 90, G: 225, B: 165, A: 255}, color.NRGBA{R: 20, G: 120, B: 80, A: 255}),
		MakeProceduralIcon(16, color.NRGBA{R: 250, G: 185, B: 70, A: 255}, color.NRGBA{R: 185, G: 85, B: 20, A: 255}),
		MakeProceduralIcon(16, color.NRGBA{R: 240, G: 100, B: 140, A: 255}, color.NRGBA{R: 150, G: 35, B: 75, A: 255}),
	}
	var copied string
	h := &Host{
		Manager:    mgr,
		Lang:       lm,
		DarkTheme:  core.DefaultTheme(),
		LightTheme: core.LightTheme(),
		Icons:      icons,
		Compact:    true,
		CopyText:   func(s string) { copied = s },
	}

	// EditorSuite
	es := NewEditorSuite(h)
	if len(es.Editor.Diagnostics()) != 2 || es.Editor.DebugLine() != 16 {
		t.Fatalf("expected 2 diagnostics and debug line 16")
	}
	es.ToggleDiagnostics()
	if len(es.Editor.Diagnostics()) != 0 || es.Editor.DebugLine() != -1 {
		t.Fatalf("ToggleDiagnostics should clear diagnostics and debug line")
	}
	es.ToggleDiagnostics()
	if len(es.Editor.Diagnostics()) != 2 || es.Editor.DebugLine() != 16 {
		t.Fatalf("second ToggleDiagnostics should restore diagnostics")
	}
	es.ToggleBreakpoint(16)
	if es.Editor.Breakpoint(16) {
		t.Fatalf("ToggleBreakpoint(16) should disable breakpoint")
	}
	es.ApplySampleSemanticTokens()
	es.GoToDefinition()
	es.UpdateInfo()
	if !strings.Contains(es.Info.Text, "lines=") {
		t.Fatalf("unexpected EditorSuite.Info.Text: %q", es.Info.Text)
	}
	es.Load5kLines()
	if es.Doc.LineCount() < 5000 {
		t.Fatalf("Load5kLines expected >=5000 lines, got %d", es.Doc.LineCount())
	}

	// VirtualSuite
	vs := NewVirtualSuite(h, VirtualOptions{
		InitialCount:     500,
		ListRowHeight:    48,
		TableColumnWidth: 128,
		TableHeaders:     DefaultMobileTableHeaders(),
		TableNames:       DefaultMobileTableNames(),
		TreeModel:        DefaultMobileTreeModel(icons),
		InitialExpanded:  []string{"root-widgets", "w-controls"},
		ExpandKeys:       []string{"root-widgets", "w-controls", "w-layouts"},
		StackOpts: StackModelOptions{
			Prefix:       "Row",
			BaseHeight:   48,
			LabelWidth:   110,
			LabelHeight:  40,
			DefaultValue: "Val",
		},
		InitLogKey:    "virt.init_log",
		LogLinePrefix: "LOG",
	})
	if vs.ListModel.Len() != 500 || vs.TableModel.Len() != 500 || vs.StackModel.Len() != 500 {
		t.Fatalf("unexpected initial virtual model lengths")
	}
	vs.Resize(2000)
	if vs.ListModel.Len() != 2000 || vs.TableModel.Len() != 2000 || vs.StackModel.Len() != 2000 {
		t.Fatalf("VirtualSuite.Resize(2000) failed")
	}
	wasExp := vs.Tree.Expanded["w-controls"]
	vs.ToggleExpandAll()
	if vs.Tree.Expanded["w-controls"] == wasExp {
		t.Fatalf("ToggleExpandAll did not flip w-controls")
	}
	beforeLog := len(vs.OutputPanel.Lines())
	vs.Append100Logs("")
	if len(vs.OutputPanel.Lines()) != beforeLog+100 {
		t.Fatalf("Append100Logs added %d lines, want 100", len(vs.OutputPanel.Lines())-beforeLog)
	}
	_ = copied
}

func TestControlsSuiteAndPopupsSuite(t *testing.T) {
	mgr := core.New()
	mgr.SetInteractive(true)
	lm := core.NewLanguageManager("en")
	RegisterBaseTranslations(lm)
	mgr.SetTheme(core.DefaultTheme())
	mgr.SetLanguageManager(lm)

	// Verify EN/RU base translations and fallback.
	if got := lm.Tr("form.ph_digits"); got != "Enter number..." {
		t.Fatalf("EN form.ph_digits = %q, want Enter number...", got)
	}
	lm.SetLocale("ru")
	if got := lm.Tr("form.ph_digits"); got != "Введите число..." {
		t.Fatalf("RU form.ph_digits = %q, want Введите число...", got)
	}
	if got := lm.Tr("popup.dlg_confirm"); got != "Подтвердить" {
		t.Fatalf("RU popup.dlg_confirm = %q, want Подтвердить", got)
	}
	lm.SetLocale("en")

	icons := []*core.ImageResource{
		MakeProceduralIcon(16, color.NRGBA{R: 80, G: 175, B: 255, A: 255}, color.NRGBA{R: 28, G: 76, B: 170, A: 255}),
		MakeProceduralIcon(16, color.NRGBA{R: 90, G: 225, B: 165, A: 255}, color.NRGBA{R: 20, G: 120, B: 80, A: 255}),
		MakeProceduralIcon(16, color.NRGBA{R: 250, G: 185, B: 70, A: 255}, color.NRGBA{R: 185, G: 85, B: 20, A: 255}),
		MakeProceduralIcon(16, color.NRGBA{R: 240, G: 100, B: 140, A: 255}, color.NRGBA{R: 150, G: 35, B: 75, A: 255}),
	}
	banner := MakeCheckerboardResource(48, 24, color.NRGBA{R: 50, G: 100, B: 180, A: 255}, color.NRGBA{R: 20, G: 40, B: 80, A: 255})
	altBanner := MakeCheckerboardResource(48, 24, color.NRGBA{R: 40, G: 150, B: 110, A: 255}, color.NRGBA{R: 20, G: 70, B: 50, A: 255})

	h := &Host{
		Manager:    mgr,
		Lang:       lm,
		DarkTheme:  core.DefaultTheme(),
		LightTheme: core.LightTheme(),
		Icons:      icons,
		BannerImg:  banner,
		AltBanner:  altBanner,
		Compact:    true,
	}
	shell := NewShellState(h)

	cs := NewControlsSuite(h, shell)
	cs.BtnCounter.OnClick()
	if cs.ClickCount != 1 {
		t.Fatalf("BtnCounter.OnClick: ClickCount=%d, want 1", cs.ClickCount)
	}
	cs.CompactBtn.OnClick()
	if cs.ClickCount != 6 {
		t.Fatalf("CompactBtn.OnClick: ClickCount=%d, want 6", cs.ClickCount)
	}
	cs.ApplyImageFit("cover")
	if cs.ImageWidget.Fit != ui.ImageCover {
		t.Fatalf("ApplyImageFit(cover) failed")
	}
	if !cs.ValidField.Validate("12345") || cs.ValidField.Validate("12a45") {
		t.Fatalf("ValidField.Validate digit check failed")
	}
	if len(cs.FramelessTargets()) == 0 || len(cs.RoundedTargets()) == 0 || len(cs.AutoSizeTargets()) != 4 {
		t.Fatalf("unexpected target list sizes")
	}

	ps := NewPopupsSuite(h, shell)
	root := ui.NewStack(core.Vertical, 4)
	root.Add(ps.ClipField)
	mgr.SetRoot(root)
	mgr.BeginFrame(400, 600, 0.016)
	dlgID := ps.OpenModalDialog(360, 200)
	if dlgID == 0 || !mgr.ClosePopup(dlgID) {
		t.Fatalf("OpenModalDialog / ClosePopup failed")
	}
	sheetID := ps.OpenBottomSheet(220)
	if sheetID == 0 || !mgr.ClosePopup(sheetID) {
		t.Fatalf("OpenBottomSheet / ClosePopup failed")
	}
	ps.ToggleUnfocusedPopup(core.Rect{X: 10, Y: 10, W: 100, H: 32}, ps.ClipField)
	if ps.UnfocusedPopupID == 0 {
		t.Fatalf("ToggleUnfocusedPopup did not open popup")
	}
	ps.ToggleUnfocusedPopup(core.Rect{X: 10, Y: 10, W: 100, H: 32}, ps.ClipField)
	if ps.UnfocusedPopupID != 0 {
		t.Fatalf("second ToggleUnfocusedPopup did not close popup")
	}
	ps.ToggleSuspendNotifications()
	if ps.SuspendedNotif == nil {
		t.Fatalf("ToggleSuspendNotifications did not suspend")
	}
	ps.ToggleSuspendNotifications()
	if ps.SuspendedNotif != nil {
		t.Fatalf("second ToggleSuspendNotifications did not restore")
	}
	popID := ps.OpenQuickAddPopover(func() core.Rect { return core.Rect{X: 40, Y: 40, W: 100, H: 36} }, true)
	if popID == 0 || !mgr.ClosePopup(popID) {
		t.Fatalf("OpenQuickAddPopover / ClosePopup failed")
	}
}
