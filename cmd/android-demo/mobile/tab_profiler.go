package mobile

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"time"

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
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			runtime.GC()
			debug.FreeOSMemory()
			runtime.ReadMemStats(&after)
			d.logf("GC: %s -> %s", formatBytes(before.HeapAlloc), formatBytes(after.HeapAlloc))
		}),
		newFlexButtonKey("prof.btn_reset", func() {
			d.perfMu.Lock()
			d.frameCount = 0
			d.maxBuild, d.maxLayout, d.maxPaint = 0, 0, 0
			d.sumBuildNS, d.allocBytesSum, d.allocObjSum = 0, 0, 0
			d.perfMu.Unlock()
			d.logf("Profiler stats reset")
		}),
		newFlexButtonKey("prof.btn_selftest", func() {
			d.runSelfTests()
		}),
	)

	d.selfTestResult = ui.NewLabel("Self-Test: not run yet")
	d.selfTestResult.Wrap = true

	cardFrame := d.makeMetricCardKey("prof.card1_title", func() string {
		d.perfMu.Lock()
		s := d.lastSample
		total := d.frameCount
		maxB, maxL, maxP := d.maxBuild, d.maxLayout, d.maxPaint
		sumB := d.sumBuildNS
		d.perfMu.Unlock()
		avgB := time.Duration(0)
		if total > 0 {
			avgB = time.Duration(sumB / total)
		}
		return fmt.Sprintf(
			"Frames: %d | Backend: %s\nViewport: %dx%d | Damage: %d px\nBuild: %v (avg %v, max %v)\nLayout: %v (max %v) | Paint: %v (max %v)\nRaster: %v | Upload: %v | Present: %v\nCmds: %d | Glyphs: %d | Batches: %d | Verts: %d",
			total, nonEmpty(s.Backend, "n/a"),
			s.Width, s.Height, s.DamagePixels,
			s.Build.Round(time.Microsecond), avgB.Round(time.Microsecond), maxB.Round(time.Microsecond),
			s.Layout.Round(time.Microsecond), maxL.Round(time.Microsecond),
			s.Paint.Round(time.Microsecond), maxP.Round(time.Microsecond),
			s.Raster.Round(time.Microsecond), s.Upload.Round(time.Microsecond), s.Present.Round(time.Microsecond),
			s.Commands, s.Glyphs, s.Batches, s.Vertices,
		)
	})

	cardMem := d.makeMetricCardKey("prof.card2_title", func() string {
		d.perfMu.Lock()
		lastB, lastO := d.lastSample.AllocBytes, d.lastSample.AllocObjects
		sumB, sumO := d.allocBytesSum, d.allocObjSum
		d.perfMu.Unlock()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		return fmt.Sprintf(
			"HeapAlloc: %s | HeapSys: %s\nHeapObjects: %d | NumGC: %d\nGoroutines: %d | GOMAXPROCS: %d\nLast Frame Allocs: %d (%s)\nTotal Frame Allocs: %d (%s)",
			formatBytes(ms.HeapAlloc), formatBytes(ms.HeapSys),
			ms.HeapObjects, ms.NumGC,
			runtime.NumGoroutine(), runtime.GOMAXPROCS(0),
			lastO, formatBytes(lastB),
			sumO, formatBytes(sumB),
		)
	})

	cardCache := d.makeMetricCardKey("prof.card3_title", func() string {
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
			formatBytes(uint64(glyphBytes)), glyphEntries,
			formatBytes(uint64(layoutBytes)), layoutEntries,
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

func (d *demoApp) makeMetricCardKey(headingKey string, textFn func() string) core.Component {
	card := ui.NewStack(core.Vertical, 6)
	card.Padding = core.All(12)
	card.Background = d.darkTheme.PanelAlt
	card.Border = d.darkTheme.Border
	card.BorderWidth = 1
	card.CornerRadius = 10

	hdr := ui.NewLabelKey(headingKey)
	hdr.Font = font.Spec{Size: 14, Weight: 700}

	body := ui.NewLabel("")
	body.Font = font.Spec{Family: "monospace", Size: 13}
	body.Wrap = true
	body.TextFunc = textFn

	card.Add(hdr, body)
	return card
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
						d.canvasWidget.phase = float32(step%62) * 0.1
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
	prevClicks := d.clickCount
	d.btnCounter.OnClick()
	check("Button.OnClick", d.clickCount == prevClicks+1)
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

	prevLight := d.isLight
	d.toggleTheme()
	check("Theme toggled", d.isLight != prevLight)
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
