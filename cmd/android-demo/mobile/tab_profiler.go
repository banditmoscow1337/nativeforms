package mobile

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildProfilerTab() core.Component {
	root := ui.NewStack(core.Vertical, 10)
	root.Padding = core.All(12)

	title := ui.NewLabelKey("prof.title")
	title.Font = font.Spec{Size: 16, Weight: 700}

	toggles := ui.NewStack(core.Horizontal, 8)
	d.trackAllocsToggle = ui.NewToggleKey("prof.tgl_allocs", true, func(v bool) {
		d.setupFrameObserver(v)
		d.logf("TrackAllocations = %v", v)
	})
	d.trackAllocsToggle.SetMinimumSize(core.Vec2{})
	d.trackAllocsToggle.UIState().SetFlex(1)

	d.stressToggle = ui.NewToggleKey("prof.tgl_stress", false, func(v bool) {
		d.setStressMode(v)
	})
	d.stressToggle.SetMinimumSize(core.Vec2{})
	d.stressToggle.UIState().SetFlex(1)
	toggles.Add(d.trackAllocsToggle, d.stressToggle)

	actions := ui.NewStack(core.Horizontal, 8)
	actions.Add(
		newFlexButtonKey("prof.btn_gc", func() {
			before := demokit.ReadRuntimeMemSnapshot().HeapAlloc
			runtime.GC()
			debug.FreeOSMemory()
			after := demokit.ReadRuntimeMemSnapshot().HeapAlloc
			d.logf("GC: %s -> %s", demokit.FormatBytes(before), demokit.FormatBytes(after))
		}),
		newFlexButtonKey("prof.btn_reset", func() {
			d.frameStats.Reset()
			d.logf("Profiler stats reset")
		}),
		newFlexButtonKey("prof.btn_selftest", func() {
			d.runSelfTests()
		}),
	)

	d.selfTestResult = ui.NewLabel("Self-Test: not run yet")
	d.selfTestResult.Wrap = true

	cardFrame := demokit.MakeMetricCardKey(d.darkTheme, "prof.card1_title", true, func() string {
		snap := d.frameStats.Snapshot()
		s := snap.Last
		return fmt.Sprintf(
			"Frames: %d | Backend: %s\nViewport: %dx%d | Damage: %d px\nBuild: %v (avg %v, max %v)\nLayout: %v (max %v) | Paint: %v (max %v)\nRaster: %v | Upload: %v | Present: %v\nCmds: %d | Glyphs: %d | Batches: %d | Verts: %d",
			snap.Frames, demokit.NonEmpty(s.Backend, "n/a"),
			s.Width, s.Height, s.DamagePixels,
			s.Build.Round(time.Microsecond), snap.AvgBuild.Round(time.Microsecond), snap.MaxBuild.Round(time.Microsecond),
			s.Layout.Round(time.Microsecond), snap.MaxLayout.Round(time.Microsecond),
			s.Paint.Round(time.Microsecond), snap.MaxPaint.Round(time.Microsecond),
			s.Raster.Round(time.Microsecond), s.Upload.Round(time.Microsecond), s.Present.Round(time.Microsecond),
			s.Commands, s.Glyphs, s.Batches, s.Vertices,
		)
	})

	cardMem := demokit.MakeMetricCardKey(d.darkTheme, "prof.card2_title", true, func() string {
		snap := d.frameStats.Snapshot()
		m := demokit.ReadRuntimeMemSnapshot()
		return fmt.Sprintf(
			"HeapAlloc: %s | HeapSys: %s\nHeapObjects: %d | NumGC: %d\nGoroutines: %d | GOMAXPROCS: %d\nLast Frame Allocs: %d (%s)\nTotal Frame Allocs: %d (%s)",
			demokit.FormatBytes(m.HeapAlloc), demokit.FormatBytes(m.HeapSys),
			m.HeapObjects, m.NumGC,
			runtime.NumGoroutine(), runtime.GOMAXPROCS(0),
			snap.Last.AllocObjects, demokit.FormatBytes(snap.Last.AllocBytes),
			snap.AllocObjSum, demokit.FormatBytes(snap.AllocBytesSum),
		)
	})

	cardCache := demokit.MakeMetricCardKey(d.darkTheme, "prof.card3_title", true, func() string {
		var glyphBytes, glyphEntries, layoutBytes, layoutEntries int
		var hits, misses uint64
		if fc := d.manager.FontContext(); fc != nil {
			glyphBytes, glyphEntries = fc.CacheUsage()
			layoutBytes, layoutEntries, hits, misses = fc.LayoutCacheStats()
		}
		hitRate := 0.0
		if hits+misses > 0 {
			hitRate = float64(hits) * 100.0 / float64(hits+misses)
		}
		dark := false
		fontScale := float32(1)
		if d.app != nil {
			dark = d.app.DarkMode()
			fontScale = d.app.FontScale()
		}
		return fmt.Sprintf(
			"Glyph Cache: %s (%d entries)\nLayout Cache: %s (%d entries)\nCache Hit Rate: %.1f%% (%d / %d)\nDisplayScale: %.2fx | FontScale: %.2fx\nSystem DarkMode: %v | Locale: %s\nStress: %v (step %d)",
			demokit.FormatBytes(uint64(glyphBytes)), glyphEntries,
			demokit.FormatBytes(uint64(layoutBytes)), layoutEntries,
			hitRate, hits, hits+misses,
			d.manager.DisplayScale(), fontScale,
			dark, d.manager.Locale(),
			d.stressRunning.Load(), d.stressStep.Load(),
		)
	})

	root.Add(title, toggles, actions, d.selfTestResult, cardFrame, cardMem, cardCache, ui.NewSpacer(1, 16))
	scroll := ui.NewScrollPanel(root)
	scroll.UIState().SetFlex(1)
	return scroll
}

func (d *demoApp) setStressMode(enabled bool) {
	if enabled == d.stressRunning.Load() {
		return
	}
	d.stressRunning.Store(enabled)
	if d.stressToggle != nil && d.stressToggle.Value != enabled {
		d.stressToggle.SetValue(enabled)
	}
	if enabled {
		d.logf("Stress animation started")
		go func() {
			ticker := time.NewTicker(33 * time.Millisecond)
			defer ticker.Stop()
			for d.stressRunning.Load() {
				<-ticker.C
				if !d.stressRunning.Load() || d.app == nil {
					return
				}
				step := d.stressStep.Add(1)
				d.app.Post(func() {
					if d.progressBar != nil {
						d.progressBar.SetValue(float32(step%100) / 100.0)
					}
					if d.canvasWidget != nil {
						d.canvasWidget.SetPhase(float32(step%62) * 0.1)
					}
					d.manager.InvalidatePaint()
				})
			}
		}()
	} else {
		d.logf("Stress animation stopped")
	}
}

// runSelfTests verifies all major widget families, theming, i18n, and the
// universal Back chain (Popup -> Drawer -> NavStack -> Root).
func (d *demoApp) runSelfTests() bool {
	passed := 0
	failed := 0
	check := func(name string, ok bool) {
		if ok {
			passed++
		} else {
			failed++
			d.logf("[FAIL] %s", name)
		}
	}

	// 1. Controls & forms
	prevClicks := d.controlsSuite.ClickCount
	d.btnCounter.OnClick()
	check("Button.OnClick", d.controlsSuite.ClickCount == prevClicks+1)
	d.spinBox.SetValue(60)
	check("SpinBox.SetValue", d.spinBox.Value == 60)
	d.validField.SetText("9876")
	check("TextField.Validate", d.validField.Text == "9876")

	// 2. Virtual views
	d.resizeVirtualModels(1000)
	check("VirtualModels.Resize(1000)", d.vListModel.Len() == 1000 && d.vTableModel.Len() == 1000 && d.vStackModel.Len() == 1000)
	d.resizeVirtualModels(10000)
	check("VirtualModels.Resize(10000)", d.vListModel.Len() == 10000)

	// 3. Universal Back chain: BottomSheet -> Drawer -> NavStack -> Root
	prevTab := d.tabs.SelectedID
	d.tabs.Select("nav")
	d.navStack.PopToRoot()
	d.pushDemoNavScreen()
	d.drawer.Open()
	d.manager.OpenBottomSheet(ui.NewLabel("SelfTest Sheet"), 160)

	b1 := d.manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBack})
	check("Back#1 closes BottomSheet", b1 && d.manager.PopupCount() == 0 && d.drawer.IsOpen() && d.navStack.Depth() == 2)

	b2 := d.manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBack})
	check("Back#2 closes Drawer", b2 && !d.drawer.IsOpen() && d.navStack.Depth() == 2)

	b3 := d.manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBack})
	check("Back#3 pops NavStack", b3 && d.navStack.Depth() == 1)

	b4 := d.manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyBack})
	check("Back#4 unhandled at Root", !b4)
	d.tabs.Select(prevTab)

	// 4. Locale & Theme round-trip
	prevLoc := d.manager.Locale()
	d.toggleLanguage()
	check("Locale toggled", d.manager.Locale() != prevLoc)
	d.setLanguage(prevLoc)

	prevLight := d.shell.IsLight
	d.toggleTheme()
	check("Theme toggled", d.shell.IsLight != prevLight)
	d.toggleTheme()

	// 5. Accessibility tree
	tree := d.manager.AccessibilitySnapshot()
	check("AccessibilitySnapshot non-empty", len(tree.Nodes) > 20)

	summary := fmt.Sprintf("Self-Test: %d passed, %d failed", passed, failed)
	if d.selfTestResult != nil {
		d.selfTestResult.SetText(summary)
	}
	d.manager.Notify(summary)
	d.logf("%s", summary)
	return failed == 0
}
