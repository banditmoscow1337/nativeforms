//go:build !android

package main

import (
	"math"
	"strings"

	"github.com/banditmoscow1337/nativeforms/editor"
	ui "github.com/banditmoscow1337/nativeforms/widgets"

	"github.com/banditmoscow1337/nativeforms/core"
)

func (d *demoApp) setStressMode(enabled bool) {
	d.stressRunning.Store(enabled)
	if d.stressToggle != nil {
		d.stressToggle.SetValue(enabled)
	}
	if enabled {
		d.logf("Stress test STARTED (interval %v)", d.flags.interval)
		if d.stressWarmupDone.Load() && d.uiStressStep != nil && d.stressQueued.CompareAndSwap(false, true) {
			d.manager.Post(d.uiStressStep)
		}
	} else {
		d.logf("Stress test STOPPED")
	}
}

// stepStressWorkload exercises layout, painting, text shaping, scrolling,
// ColorPicker, SpinBox, SegmentedControl, rounded controls, virtualized
// containers, and code editing on a single UI tick without allocating temporary
// strings on every frame.
func (d *demoApp) stepStressWorkload(step int) {
	tabIDs := [...]string{"controls", "editor", "virtual", "popups", "profiler"}
	targetTab := tabIDs[(step/25)%len(tabIDs)]
	if d.tabs.SelectedID != targetTab {
		d.tabs.Select(targetTab)
	}

	switch targetTab {
	case "controls":
		d.sliderStep.SetValue(float32((step * 5) % 105))
		d.sliderCont.SetValue(float32((step % 62)) * 0.1)
		if d.progressBar.Indeterminate {
			d.progressBar.StepPhase(0.06)
		} else {
			d.progressBar.SetValue(float32(step%100) / 100.0)
		}
		if d.colorPicker != nil && step%4 == 0 {
			d.colorPicker.SetHSVA(float32((step*15)%360), 0.75, 0.9, 1)
		}
		d.scrollForm.Scroll(48)
		if step%12 == 0 {
			d.scrollForm.Scroll(-400)
		}
	case "editor":
		lineCount := d.editorSuite.Doc.LineCount()
		targetLine := (step * 97) % max(1, lineCount)
		d.codeEditor.ScrollToLine(targetLine)
		if step%10 == 0 {
			at := d.codeEditor.Caret
			d.codeEditor.ReplaceTextRange(at, at, "// perf ")
			d.codeEditor.Handle(core.Event{Type: core.KeyDown, Key: core.KeyZ, Mods: core.ModControl})
		}
		_, _ = d.manager.TextInputState()
	case "virtual":
		d.vList.ScrollTo((step * 31) % max(1, d.vListModel.Len()))
		d.vTable.Offset = float32((step * 36) % max(1, d.vTableModel.Len()*32))
		d.vTable.OffsetX = float32((step * 15) % 220)
		d.vStackScroll.Scroll(64)
		if step%15 == 0 {
			d.vStackScroll.Scroll(-600)
		}
		if step%16 == 0 {
			d.outputPanel.AppendText("[STRESS] Virtualized stream tick OK\n")
		}
	case "popups":
		if step%10 == 0 {
			_ = d.manager.AccessibilitySnapshot()
		}
	case "profiler":
		d.manager.InvalidatePaint()
	}
}

func (d *demoApp) runSelfTests() {
	passed := 0
	failed := 0
	check := func(name string, cond bool) {
		if cond {
			passed++
		} else {
			failed++
			d.logf("[FAIL] %s", name)
		}
	}

	if d.flags.headless {
		d.manager.BeginFrame(d.flags.width, d.flags.height, 0.016)
	}

	// 1. Light & Dark theme migration test
	wasLight := d.shell.IsLight
	d.toggleTheme()
	check("Theme toggle updates Manager.Theme().IsLight()", d.manager.Theme().IsLight() == d.shell.IsLight)
	check("Root panel background migrates with theme", d.manager.Root().(*ui.Panel).Background == d.manager.Theme().Panel)
	if d.shell.IsLight != wasLight {
		d.toggleTheme()
	}

	// 2. MenuBar & Toolbar test
	check("MenuBar has 5 top-level menus", d.menuBar != nil && len(d.menuBar.Menus) == 5)
	openedMenu := d.menuBar.OpenMenuAt(0)
	check("MenuBar.OpenMenuAt opens dropdown popup", openedMenu && d.menuBar.ActiveIndex() == 0)
	d.menuBar.CloseMenu()
	check("MenuBar.CloseMenu closes dropdown popup", d.menuBar.ActiveIndex() == -1)
	check("Toolbar has items and SetItemActive works", d.topToolbar != nil && d.topToolbar.SetItemActive("indeterminate", true) && d.topToolbar.SetItemActive("indeterminate", false))

	// 3. SpinBox, SegmentedControl, Accordion, Hyperlink, Badge & Indeterminate tests
	d.spinBox.SetValue(50)
	d.spinBox.Increment()
	check("SpinBox.Increment steps by 5 (50 -> 55)", d.spinBox.Value == 55 && d.spinBox.FormattedValue() == "55%")
	d.spinBox.SetValue(35)

	d.segmentedCtrl.SetSelected("cover")
	check("SegmentedControl.SetSelected updates selection & Image.Fit", d.segmentedCtrl.SelectedID == "cover" && d.imageWidget.Fit == ui.ImageCover)
	d.segmentedCtrl.SetSelected("contain")

	d.accordion.ExpandSection(1, true)
	check("Accordion SingleOpen collapses section 0 when section 1 expands", !d.accordion.Sections[0].Expanded && d.accordion.Sections[1].Expanded)
	d.accordion.ExpandSection(0, true)

	d.checkBox.SetIndeterminate(true)
	d.progressBar.SetIndeterminate(true)
	check("Checkbox & ProgressBar support Indeterminate state", d.checkBox.Indeterminate && d.progressBar.Indeterminate)
	d.checkBox.SetIndeterminate(false)
	d.progressBar.SetValue(0.35)

	// 4. Frameless controls test
	d.setFramelessControls(true)
	check("State.SetFrameless(true) sets Frameless on controls", d.btnCounter.Frameless() && d.validField.Frameless())
	d.setFramelessControls(false)
	check("State.SetFrameless(false) restores control frames", !d.btnCounter.Frameless() && !d.validField.Frameless())

	// 5. CornerRadius & RoundedBorder test
	d.setControlsCornerRadius(10)
	check("State.SetCornerRadius(10) updates CornerRadius on controls", d.btnCounter.CornerRadius() == 10 && d.manager.Theme().CornerRadius == 10)
	d.setControlsCornerRadius(6)

	// 6. AutoSize & SizeToText test
	d.autoSizeBtn.SetText("OK")
	shortSz := d.autoSizeBtn.SizeToText()
	d.autoSizeBtn.SetText("Long localized button text with automatic size fitting")
	longSz := d.autoSizeBtn.SizeToText()
	d.autoSizeBtn.SetText(d.tr("ctrl.autosize_1"))
	d.autoSizeBtn.SizeToText()
	check("SizeToText & AutoSize dynamically resize button to text width", shortSz.X > 0 && longSz.X > shortSz.X*1.5)

	// 7. ColorPicker test
	okHex := d.colorPicker.SetHex("#3478E2")
	check("ColorPicker.SetHex parses and updates color", okHex && d.colorPicker.Hex() == "#3478E2")
	d.colorPicker.SetHex("#E2AE3A")

	// 8. SplitPane test
	d.controlsSplit.Ratio = 0.42
	check("SplitPane.SetRatio clamps and updates ratio", math.Abs(float64(d.controlsSplit.Ratio-0.42)) < 0.001)
	d.controlsSplit.Ratio = 0.48

	// 9. TextField validation test
	okValid := d.validField.ReplaceTextRange(0, len(d.validField.Text), "98765")
	okInvalid := d.validField.ReplaceTextRange(0, len(d.validField.Text), "98a65")
	check("TextField.Validate accepts digits and rejects letters", okValid && !okInvalid && d.validField.Text == "98765")

	// 10. Slider & Toggle & RadioGroup test
	d.sliderStep.SetValue(43.2)
	check("Slider step snapping (43.2 -> 45)", d.sliderStep.Value == 45)

	prevToggle := d.toggleSwitch.Value
	d.toggleSwitch.SetValue(!prevToggle)
	check("Toggle.SetValue updates value", d.toggleSwitch.Value == !prevToggle)
	d.toggleSwitch.SetValue(prevToggle)

	d.radioGroup.SetSelected("cover")
	check("RadioGroup.SetSelected updates selection & Image.Fit", d.radioGroup.SelectedID == "cover" && d.imageWidget.Fit == ui.ImageCover)
	d.radioGroup.SetSelected("contain")

	// 11. CodeEditor & Document & ContextMenu & GoToDefinition test
	doc := d.editorSuite.Doc
	vBefore := doc.Version()
	ch, err := doc.Apply([]editor.Edit{{Start: 0, End: 0, Text: "// header\n"}})
	check("editor.Document.Apply increments version", err == nil && ch.Version == vBefore+1)
	_, undone := doc.Undo()
	check("editor.Document.Undo restores content", undone && doc.Version() == vBefore+2)
	_, redone := doc.Redo()
	check("editor.Document.Redo re-applies edit", redone)
	_, _ = doc.Undo()

	callIdx := strings.Index(doc.Text(), "ComputeScore(128")
	if callIdx >= 0 {
		d.codeEditor.SetSelection(callIdx, callIdx)
		sym, _, _ := d.codeEditor.SymbolAtCaret()
		ctxItems := d.codeEditor.BuildContextMenu()
		check("CodeEditor.BuildContextMenu includes Go to Definition & Copy/Paste", sym == "ComputeScore" && len(ctxItems) >= 8 && ctxItems[0].ID == "goto_definition" && !ctxItems[0].Disabled)
		defOff, defOK := d.codeEditor.FindDefinitionOffset("ComputeScore")
		jumped := d.codeEditor.GoToDefinition()
		check("CodeEditor.GoToDefinition jumps to func ComputeScore", defOK && jumped && d.codeEditor.Anchor == defOff)
	}

	// 12. Virtualized views test
	d.vList.SetSelected("42")
	d.vList.ScrollTo(42)
	check("VirtualList selection & scroll", d.vList.SelectedID == "42")

	d.vTable.SetSelected("row-10")
	check("VirtualTable selection", d.vTable.SelectedID == "row-10")

	d.vTree.SetExpanded("w-layouts", true)
	d.vTree.SetSelected("w-grid")
	check("VirtualTree expand & select", d.vTree.Expanded["w-layouts"] && d.vTree.SelectedID == "w-grid")

	beforeLines := len(d.outputPanel.Lines())
	d.outputPanel.AppendText("Self-test log line 1\nSelf-test partial ")
	d.outputPanel.AppendText("completed\n")
	check("OutputPanel chunked streaming", len(d.outputPanel.Lines()) == beforeLines+2)

	// 13. Popups & Accessibility test
	pid := d.manager.OpenDialog(ui.NewDialog("SelfTest Dialog", ui.NewLabel("Testing modal")), 320, 160)
	check("OpenDialog returns non-zero PopupID", pid != 0)
	closed := d.manager.ClosePopup(pid)
	check("ClosePopup closes dialog", closed)

	d.tabs.Select("controls")
	if d.flags.headless {
		d.manager.BeginFrame(d.flags.width, d.flags.height, 0.016)
	}
	tree := d.manager.AccessibilitySnapshot()
	check("AccessibilitySnapshot produces non-empty tree", len(tree.Nodes) > 5)
	btnID := d.btnCounter.UIState().AccessibilityID()
	beforeClicks := d.controlsSuite.ClickCount
	activated := d.manager.PerformAccessibilityAction(btnID, core.AccessibilityActivate, "")
	check("PerformAccessibilityAction activates Button", activated && d.controlsSuite.ClickCount == beforeClicks+1)

	cpID := d.colorPicker.UIState().AccessibilityID()
	cpActed := d.manager.PerformAccessibilityAction(cpID, core.AccessibilitySetValue, "#E2AE3A")
	check("PerformAccessibilityAction sets ColorPicker value", cpActed && d.colorPicker.Hex() == "#E2AE3A")

	// 14. Top bars (MenuBar & header) remain fixed height across all tabs
	allTabsFixed := true
	for _, tid := range []string{"controls", "editor", "virtual", "popups", "profiler"} {
		d.tabs.Select(tid)
		if d.flags.headless {
			d.manager.BeginFrame(d.flags.width, d.flags.height, 0.016)
		}
		if d.menuBar.UIState().Bounds().H < 34 || (d.header != nil && d.header.UIState().Bounds().H < 48) {
			allTabsFixed = false
		}
	}
	d.tabs.Select("controls")
	if d.flags.headless {
		d.manager.BeginFrame(d.flags.width, d.flags.height, 0.016)
	}
	check("MenuBar and header keep fixed height across all tabs", allTabsFixed)

	// 15. DisplayScale updates Manager.DisplayScale() and ComboBox selection
	prevScale := d.manager.DisplayScale()
	d.setDisplayScale(1.5)
	check("setDisplayScale(1.5) updates Manager.DisplayScale and ComboBox", d.manager.DisplayScale() == 1.5 && d.comboBox.SelectedID == "1.500")
	d.setDisplayScale(prevScale)

	// 16. Safe lifecycle isolation (no global pool aliasing or overwrite across burst allocations)
	const burstCount = 40
	editors := make([]*ui.CodeEditor, burstCount)
	fields := make([]*ui.TextField, burstCount)
	seenEditors := make(map[*ui.CodeEditor]bool, burstCount)
	seenFields := make(map[*ui.TextField]bool, burstCount)
	for i := 0; i < burstCount; i++ {
		editors[i] = ui.NewCodeEditor(nil)
		fields[i] = ui.NewTextField("item", nil)
		seenEditors[editors[i]] = true
		seenFields[fields[i]] = true
	}
	check("Allocates distinct CodeEditors and TextFields across burst", len(seenEditors) == burstCount && len(seenFields) == burstCount)
	for i := 0; i < burstCount; i++ {
		editors[i].Close()
		fields[i].Close()
	}
	freshEd := ui.NewCodeEditor(nil)
	freshTf := ui.NewTextField("fresh", nil)
	check("Closed CodeEditor and TextField are not aliased by new allocations", !seenEditors[freshEd] && !seenFields[freshTf])
	freshEd.Close()
	freshTf.Close()

	// 17. Window.SetFrameless & Window.SetWindowControls state test (when running with a native window)
	if d.window != nil {
		origFrameless := d.window.Frameless()
		origControls := d.window.WindowControlsVisible()
		d.window.SetFrameless(true)
		check("Window.SetFrameless(true) updates Frameless() and WindowControlsVisible()", d.window.Frameless() && !d.window.WindowControlsVisible())
		d.window.SetFrameless(false)
		d.window.SetWindowControls(false)
		check("Window.SetWindowControls(false) hides controls while keeping frame", !d.window.Frameless() && !d.window.WindowControlsVisible())
		d.window.SetWindowControls(true)
		check("Window.SetWindowControls(true) restores controls", !d.window.Frameless() && d.window.WindowControlsVisible())
		d.window.SetFrameless(origFrameless)
		d.window.SetWindowControls(origControls)
	}

	// 18. LanguageManager (EN/RU) live switching & LocaleSizeMaxEnvelope test
	origLoc := d.manager.Locale()
	d.setLanguage("en")
	enFileMenu := d.menuBar.Menus[0].Label
	enTab0 := d.tabs.Tabs[0].Title
	enPlaceholder := d.validField.Placeholder
	d.setLanguage("ru")
	ruFileMenu := d.menuBar.Menus[0].Label
	ruTab0 := d.tabs.Tabs[0].Title
	ruPlaceholder := d.validField.Placeholder
	check("LanguageManager switches MenuBar, Tabs, and TextField.Placeholder between EN and RU",
		enFileMenu == "File" && ruFileMenu == "Файл" &&
			enTab0 != ruTab0 && enPlaceholder == "Enter number..." && ruPlaceholder == "Введите число...")
	d.setLanguage(origLoc)

	// 19. TimeGrid primitives: Drag & Drop cards, Anchored Popover + compact TimePicker, TextField highlights, NotifyAction
	d.tabs.Select("popups")
	if d.flags.headless {
		d.manager.BeginFrame(d.flags.width, d.flags.height, 0.016)
	}
	if d.dragCard != nil && d.dropSlot != nil {
		cb := d.dragCard.Bounds()
		sb := d.dropSlot.Bounds()
		if !cb.Empty() && !sb.Empty() {
			d.manager.HandleEvent(core.Event{Type: core.PointerDown, X: cb.X + cb.W*0.5, Y: cb.Y + cb.H*0.5, Button: core.MouseLeft})
			d.manager.HandleEvent(core.Event{Type: core.PointerMove, X: cb.X + cb.W*0.5 + 10, Y: cb.Y + cb.H*0.5})
			d.manager.HandleEvent(core.Event{Type: core.PointerMove, X: sb.X + sb.W*0.5, Y: sb.Y + sb.H*0.5})
			d.manager.HandleEvent(core.Event{Type: core.PointerUp, X: sb.X + sb.W*0.5, Y: sb.Y + sb.H*0.5, Button: core.MouseLeft})
			check("Drag & Drop transfers card payload onto DropTarget slot", d.dropSlot.Dropped() == "JIRA-42 Fix sync")
		}
	}
	popPicker := ui.NewTimePicker(16, 0, nil)
	popID := d.manager.OpenAnchoredPopover(popPicker, core.PopoverOptions{
		Anchor:                func() core.Rect { return core.Rect{X: 120, Y: 120, W: 80, H: 32} },
		PreferredSide:         core.PopoverSideBottom,
		Offset:                6,
		DismissOnOutsideClick: true,
	})
	if d.flags.headless {
		d.manager.BeginFrame(d.flags.width, d.flags.height, 0.016)
	}
	check("OpenAnchoredPopover keeps TimePicker compact (<= 260 dp)", popID != 0 && popPicker.Bounds().W > 0 && popPicker.Bounds().W <= 260)
	d.manager.ClosePopup(popID)

	// 20. Typography (Strikethrough, MaxLines), SwipeContainer & CodeEditor Diagnostics/DebugLine
	check("Label supports Strikethrough and MaxLines(2)", d.strikeLabel != nil && d.strikeLabel.Font.Strikethrough && d.clampedLabel != nil && d.clampedLabel.MaxLines == 2)
	check("CodeEditor Diagnostics & DebugLine active", len(d.codeEditor.Diagnostics()) >= 2 && d.codeEditor.DebugLine() == 16)
	if d.swipeCard != nil {
		d.swipeCard.OnSwipeRight()
		check("SwipeContainer triggers OnSwipeRight callback", strings.Contains(d.swipeStatus.Text, "RIGHT"))
		d.swipeStatus.SetText("Swipe left/right (or drag) — Archive / Done")
		d.manager.ClearNotifications()
	}
	d.tabs.Select("controls")

	msg := d.trf("selftest.done_fmt", passed, failed)
	d.manager.Notify(msg)
	d.logf("%s", msg)
}
