// Package mobile is the gomobile-bindable entry point for cmd/android-demo.
//
// All exported types and methods use only gomobile-supported primitives
// (bool, int32, int64, float32, string, []byte, error) so gomobile bind
// -target=android can generate a clean AAR without exposing internal core or
// platform structs.
package mobile

import (
	"fmt"
	"image/color"
	"sync"
	"sync/atomic"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/editor"
	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/banditmoscow1337/nativeforms/platform/android"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

// HostCallbacks mirrors android.HostCallbacks using gomobile-bindable types.
type HostCallbacks interface {
	RequestFrame()
	SetKeyboardVisible(visible bool, inputType int32)
	UpdateCursorRect(x, y, w, h float32)
	ClipboardRead() string
	ClipboardWrite(text string)
	Haptic(kind int32)
	OpenFileDialog(requestID int32, mode int32, defaultName string)
	ShapeText(text string, size, scale float32) []byte
}

// Session owns the full-featured Android demo app and exposes the flat
// Kotlin -> Go bridge.
type Session struct {
	demo   *demoApp
	app    *android.App
	bridge *android.Bridge
}

type demoApp struct {
	manager *core.Manager
	app     *android.App
	langMgr *core.LanguageManager

	darkTheme  core.Theme
	lightTheme core.Theme
	isLight    bool

	icons       []*core.ImageResource
	bannerImg   *core.ImageResource
	altBanner   *core.ImageResource
	usingAltImg bool

	// Shell
	root        *ui.Panel
	drawer      *ui.Drawer
	header      *ui.Panel
	footer      *ui.Panel
	tabs        *ui.Tabs
	langSelect  *ui.SegmentedControl
	statusLabel *ui.Label
	perfBanner  *ui.Label

	// Controls tab
	scrollForm        *ui.ScrollPanel
	menuBar           *ui.MenuBar
	topToolbar        *ui.Toolbar
	btnCounter        *ui.Button
	compactBtn        *ui.Button
	statusBadge       *ui.Badge
	spinBox           *ui.SpinBox
	segmentedCtrl     *ui.SegmentedControl
	labeledSep        *ui.Separator
	radiusSlider      *ui.Slider
	autoSizeToggle    *ui.Toggle
	autoSizeBtn       *ui.Button
	autoSizeLabel     *ui.Label
	framelessCtrlTgl  *ui.Toggle
	toggleSwitch      *ui.Toggle
	checkBox          *ui.Checkbox
	indeterminateTgl  *ui.Toggle
	radioGroup        *ui.RadioGroup
	comboBox          *ui.ComboBox
	sliderStep        *ui.Slider
	sliderCont        *ui.Slider
	progressBar       *ui.ProgressBar
	colorPicker       *ui.ColorPicker
	compactPicker     *ui.ColorPicker
	autoSizeField     *ui.TextField
	validField        *ui.TextField
	passwordField     *ui.TextField
	readOnlyField     *ui.TextField
	notesArea         *ui.TextField
	accordion         *ui.Accordion
	docHyperlink      *ui.Hyperlink
	dynamicGrid       *ui.Grid
	imageWidget       *ui.Image
	overlayBadge      *ui.Label
	canvasWidget      *customCanvasWidget
	interactiveCanvas *ui.InteractiveCanvas
	swatchGrid        *ui.SwatchGrid
	layerList         *ui.LayerList
	frameStrip        *ui.FrameStrip
	overflowLabel     *ui.Label
	overflowBtn       *ui.Button
	framelessControls []core.Component
	roundedControls   []core.Component
	autoSizeControls  []core.Component
	clickCount        int
	autoTextStep      int

	// Editor & Output tab
	editorSplit *ui.SplitPane
	codeDoc     *editor.Document
	codeEditor  *ui.CodeEditor
	editorInfo  *ui.Label
	outputPanel *ui.OutputPanel

	// Virtual tab
	virtualMode  *ui.SegmentedControl
	vListModel   *demoListModel
	vList        *ui.VirtualList
	vTableModel  *demoTableModel
	vTable       *ui.VirtualTable
	vTreeModel   *demoTreeModel
	vTree        *ui.VirtualTree
	vStackModel  *demoStackModel
	vStack       *ui.VirtualStack
	vStackScroll *ui.ScrollPanel

	// Nav, Popups & Platform tab
	navStack             *ui.NavStack
	backStatusLabel      *ui.Label
	backReturnTabToggle  *ui.Toggle
	backReturnToControls bool
	backHandledCount     atomic.Int64
	unfocusedPopupID     core.PopupID
	suspendedNotif       *core.NotificationState
	clipField            *ui.TextField
	a11ySummary          *ui.Label
	insetsLabel          *ui.Label
	capSummary           *ui.Label

	// Profiler tab & telemetry
	trackAllocsToggle *ui.Toggle
	stressToggle      *ui.Toggle
	selfTestResult    *ui.Label
	stressRunning     atomic.Bool
	stressStep        atomic.Int64

	perfMu        sync.Mutex
	frameCount    uint64
	lastSample    core.FrameSample
	maxBuild      time.Duration
	maxLayout     time.Duration
	maxPaint      time.Duration
	sumBuildNS    uint64
	allocBytesSum uint64
	allocObjSum   uint64
	lastSummary   string
}

// NewSession initializes the full-featured Android demo UI and attaches it to host callbacks.
func NewSession(host HostCallbacks) (*Session, error) {
	mgr := core.New()
	d := &demoApp{
		manager:    mgr,
		langMgr:    newDemoLanguageManager(),
		darkTheme:  core.MobileTheme(),
		lightTheme: core.MobileLightTheme(),
		icons: []*core.ImageResource{
			makeProceduralIcon(28, color.NRGBA{80, 175, 255, 255}, color.NRGBA{28, 76, 170, 255}),
			makeProceduralIcon(28, color.NRGBA{90, 225, 165, 255}, color.NRGBA{20, 120, 80, 255}),
			makeProceduralIcon(28, color.NRGBA{250, 185, 70, 255}, color.NRGBA{185, 85, 20, 255}),
			makeProceduralIcon(28, color.NRGBA{240, 100, 140, 255}, color.NRGBA{150, 35, 75, 255}),
		},
		bannerImg: makeCheckerboardResource(180, 110, color.NRGBA{52, 92, 165, 255}, color.NRGBA{28, 44, 78, 255}),
		altBanner: makeCheckerboardResource(180, 110, color.NRGBA{45, 145, 110, 255}, color.NRGBA{20, 70, 58, 255}),
	}
	mgr.SetTheme(d.darkTheme)
	mgr.SetLanguageManager(d.langMgr)
	d.buildUI()
	d.setupFrameObserver(true)

	app, err := android.NewApp(mgr, host, android.Options{
		OnInsetsChanged: func(in android.Insets) {
			if d.insetsLabel != nil {
				d.insetsLabel.SetText(fmt.Sprintf(
					"Insets: top=%.0f right=%.0f bottom=%.0f left=%.0f ime=%.0f",
					in.Top, in.Right, in.Bottom, in.Left, in.IMEBottom,
				))
			}
			d.root.SetPadding(core.Insets{
				Top:    in.Top,
				Right:  in.Right,
				Bottom: max(in.Bottom, in.IMEBottom),
				Left:   in.Left,
			})
		},
		OnThemeChanged: func(dark bool) {
			d.applyTheme(!dark)
		},
		OnBackPressed: func() bool {
			if d.backReturnToControls && d.tabs != nil && d.tabs.SelectedID != "controls" {
				d.tabs.Select("controls")
				d.manager.Notify("Back -> Controls tab")
				d.updateBackStatus()
				return true
			}
			return false
		},
	})
	if err != nil {
		return nil, err
	}
	d.app = app

	return &Session{
		demo:   d,
		app:    app,
		bridge: android.NewBridge(app),
	}, nil
}

func (d *demoApp) buildUI() {
	// Top header bar with Drawer hamburger, title, EN/RU switch, Theme toggle
	header := ui.NewStack(core.Horizontal, 6)
	header.Padding = core.Symmetric(8, 6)
	header.Background = d.darkTheme.Header
	header.Border = d.darkTheme.Border
	header.BorderWidth = 1
	header.Align = core.AlignCenter
	header.UIState().SetFlexShrink(0)
	d.header = header

	btnMenu := ui.NewCompactButton("Menu", func() {
		d.drawer.Toggle()
		d.updateBackStatus()
	})

	title := ui.NewLabelKey("shell.title")
	title.Font = font.Spec{Size: 15, Weight: 700}
	title.Ellipsis = true
	title.UIState().SetFlex(1)

	d.langSelect = ui.NewSegmentedControl([]ui.RadioOption{
		{ID: "en", Label: "EN"},
		{ID: "ru", Label: "RU"},
	}, "en", func(id string) {
		d.setLanguage(id)
	})

	btnTheme := ui.NewCompactButton("Theme", func() {
		d.toggleTheme()
	})
	header.Add(btnMenu, title, d.langSelect, btnTheme)

	// Bottom-anchored Tabs spanning all 5 demo suites
	d.tabs = ui.NewTabs([]ui.Tab{
		{ID: "controls", TitleKey: "tab.controls", Icon: d.icons[0], NonClosable: true, Content: d.buildControlsTab()},
		{ID: "editor", TitleKey: "tab.editor", Icon: d.icons[1], NonClosable: true, Content: d.buildEditorTab()},
		{ID: "virtual", TitleKey: "tab.virtual", Icon: d.icons[2], NonClosable: true, Content: d.buildVirtualTab()},
		{ID: "nav", TitleKey: "tab.nav", Icon: d.icons[3], NonClosable: true, Content: d.buildNavAndPlatformTab()},
		{ID: "profiler", TitleKey: "tab.profiler", Icon: d.icons[1], NonClosable: true, Content: d.buildProfilerTab()},
	}, "controls", func(selected string) {
		d.logf("Tab -> %s", selected)
		d.updateBackStatus()
	})
	d.tabs.SetTabBarBottom(true)
	d.tabs.UIState().SetFlex(1)

	// Compact status footer
	footer := ui.NewStack(core.Horizontal, 8)
	footer.Padding = core.Symmetric(8, 4)
	footer.Background = d.darkTheme.Header
	footer.Border = d.darkTheme.Border
	footer.BorderWidth = 1
	footer.UIState().SetFlexShrink(0)
	d.footer = footer

	d.statusLabel = ui.NewLabelKey("shell.status_ready")
	d.statusLabel.Font = font.Spec{Size: 12}
	d.statusLabel.Ellipsis = true
	d.statusLabel.UIState().SetFlex(1)

	d.perfBanner = ui.NewLabel("")
	d.perfBanner.Font = font.Spec{Size: 11, Family: "monospace"}
	d.perfBanner.Align = core.TextRight
	d.perfBanner.TextFunc = d.shortPerfSummary
	footer.Add(d.statusLabel, d.perfBanner)

	mainShell := ui.NewStack(core.Vertical, 0)
	mainShell.UIState().SetFlex(1)
	mainShell.Add(header, d.tabs, footer)

	// Slide-over Navigation Drawer
	sidebar := d.buildDrawerSidebar()
	d.drawer = ui.NewDrawer(mainShell, sidebar)
	d.drawer.DrawerWidth = 280
	d.drawer.UIState().SetFlex(1)
	d.drawer.OnToggle = func(open bool) {
		d.updateBackStatus()
		d.logf("Drawer open=%v", open)
	}

	d.root = ui.NewPanel(core.Vertical)
	d.root.SetBackgroundRole(core.ThemeRolePanel)
	d.root.CornerRadius = 0.01
	d.root.Add(d.drawer)
	d.manager.SetRoot(d.root)
	d.updateEditorInfo()
	d.updateBackStatus()
}

func (d *demoApp) buildDrawerSidebar() core.Component {
	side := ui.NewStack(core.Vertical, 8)
	side.Padding = core.All(14)

	hdr := ui.NewLabelKey("drawer.title")
	hdr.Font = font.Spec{Size: 17, Weight: 700}
	sub := ui.NewLabelKey("drawer.subtitle")
	sub.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)

	jumpBtn := func(tabID, titleKey string, iconIdx int) *ui.Button {
		b := ui.NewButtonKey(titleKey, func() {
			d.tabs.Select(tabID)
			d.drawer.Close()
		})
		b.SetIcon(d.icons[iconIdx%len(d.icons)])
		return b
	}

	side.Add(
		hdr, sub, ui.NewSeparator(),
		jumpBtn("controls", "tab.controls", 0),
		jumpBtn("editor", "tab.editor", 1),
		jumpBtn("virtual", "tab.virtual", 2),
		jumpBtn("nav", "tab.nav", 3),
		jumpBtn("profiler", "tab.profiler", 1),
		ui.NewSeparator(),
		ui.NewButtonKey("drawer.push_nav", func() {
			d.tabs.Select("nav")
			d.pushDemoNavScreen()
			d.drawer.Close()
		}),
		ui.NewButtonKey("drawer.theme", func() {
			d.toggleTheme()
			d.drawer.Close()
		}),
		ui.NewButtonKey("drawer.lang", func() {
			d.toggleLanguage()
			d.drawer.Close()
		}),
		ui.NewButtonKey("drawer.selftest", func() {
			d.drawer.Close()
			d.runSelfTests()
		}),
		ui.NewButtonKey("drawer.close", func() {
			d.drawer.Close()
		}),
	)
	scroll := ui.NewScrollPanel(side)
	scroll.UIState().SetFlex(1)
	return scroll
}

func (d *demoApp) setupFrameObserver(trackAllocs bool) {
	d.manager.SetFrameObserver(func(sample core.FrameSample) {
		total := sample.Build + sample.Layout + sample.Paint + sample.Upload + sample.Present
		d.perfMu.Lock()
		d.frameCount++
		n := d.frameCount
		d.lastSample = sample
		if sample.Build > d.maxBuild {
			d.maxBuild = sample.Build
		}
		if sample.Layout > d.maxLayout {
			d.maxLayout = sample.Layout
		}
		if sample.Paint > d.maxPaint {
			d.maxPaint = sample.Paint
		}
		d.sumBuildNS += uint64(sample.Build)
		d.allocBytesSum += sample.AllocBytes
		d.allocObjSum += sample.AllocObjects
		d.lastSummary = fmt.Sprintf(
			"frame=%d backend=%s total=%.2fms (build=%.2f paint=%.2f present=%.2f) allocs=%d (%dB) cmds=%d",
			n,
			sample.Backend,
			float64(total.Microseconds())/1000.0,
			float64(sample.Build.Microseconds())/1000.0,
			float64(sample.Paint.Microseconds())/1000.0,
			float64(sample.Present.Microseconds())/1000.0,
			sample.AllocObjects,
			sample.AllocBytes,
			sample.Commands,
		)
		d.perfMu.Unlock()
	}, core.FrameObserverOptions{TrackAllocations: trackAllocs})
}

func (d *demoApp) shortPerfSummary() string {
	d.perfMu.Lock()
	n := d.frameCount
	s := d.lastSample
	d.perfMu.Unlock()
	if n == 0 {
		return "0f"
	}
	return fmt.Sprintf("%df | %v | %d cmd", n, s.Build.Round(time.Microsecond), s.Commands)
}

func (d *demoApp) tr(key string) string {
	return d.langMgr.Tr(key)
}

func (d *demoApp) trf(key string, args ...any) string {
	return d.langMgr.Trf(key, args...)
}

func (d *demoApp) logf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if d.statusLabel != nil {
		d.statusLabel.SetText(msg)
	}
	if d.outputPanel != nil {
		d.outputPanel.AppendText("[DEMO] " + msg + "\n")
	}
}

func (d *demoApp) haptic(kind int32) {
	if d.app != nil {
		d.app.Haptic(kind)
	}
}

func (d *demoApp) copyToClipboard(text string) {
	if d.app == nil {
		return
	}
	if err := d.app.SetClipboardText(text); err == nil {
		d.manager.Notify("Copied to clipboard")
		d.logf("ClipboardWrite: %q", text)
	} else {
		d.logf("ClipboardWrite err: %v", err)
	}
}

func (d *demoApp) runFileDialogAsync(mode string) {
	if d.app == nil {
		return
	}
	go func() {
		var path string
		var err error
		switch mode {
		case "open":
			path, err = d.app.OpenFile()
		case "folder":
			path, err = d.app.OpenFolder()
		case "save":
			path, err = d.app.SaveFile("nativeforms-demo.txt")
		}
		d.app.Post(func() {
			if err != nil {
				d.logf("SAF %s: %v", mode, err)
				d.manager.Notifyf("SAF %s: %v", mode, err)
			} else {
				d.logf("SAF %s: %s", mode, path)
				d.manager.Notifyf("SAF %s OK", mode)
			}
		})
	}()
}

func (d *demoApp) setLanguage(locale string) {
	if locale != "en" && locale != "ru" {
		locale = "en"
	}
	if d.manager.Locale() == locale {
		return
	}
	d.manager.SetLocale(locale)
	if d.langSelect != nil && d.langSelect.SelectedID != locale {
		d.langSelect.SetSelected(locale)
	}
	d.updateEditorInfo()
	d.logf("Locale -> %s", locale)
}

func (d *demoApp) toggleLanguage() {
	if d.manager.Locale() == "ru" {
		d.setLanguage("en")
	} else {
		d.setLanguage("ru")
	}
}

func (d *demoApp) applyTheme(light bool) {
	d.isLight = light
	if light {
		if d.codeEditor != nil {
			d.codeEditor.Palette = lightSyntaxPalette()
		}
		d.manager.SetTheme(d.lightTheme)
		if d.header != nil {
			d.header.Background = d.lightTheme.Header
			d.header.Border = d.lightTheme.Border
		}
		if d.footer != nil {
			d.footer.Background = d.lightTheme.Header
			d.footer.Border = d.lightTheme.Border
		}
		d.logf("Theme -> Mobile Light")
	} else {
		if d.codeEditor != nil {
			d.codeEditor.Palette = darkSyntaxPalette()
		}
		d.manager.SetTheme(d.darkTheme)
		if d.header != nil {
			d.header.Background = d.darkTheme.Header
			d.header.Border = d.darkTheme.Border
		}
		if d.footer != nil {
			d.footer.Background = d.darkTheme.Header
			d.footer.Border = d.darkTheme.Border
		}
		d.logf("Theme -> Mobile Dark")
	}
}

func (d *demoApp) toggleTheme() {
	d.applyTheme(!d.isLight)
}

func (d *demoApp) setDisplayScale(scale float32) {
	if !(scale > 0 && scale <= 8) {
		scale = 1
	}
	d.manager.SetDisplayScale(scale)
	if d.comboBox != nil {
		id := fmt.Sprintf("%.3f", scale)
		if d.comboBox.SelectedID != id {
			d.comboBox.SetSelected(id)
		}
	}
	d.logf("DisplayScale -> %.3fx", scale)
}

func (d *demoApp) setFramelessControls(frameless bool) {
	for _, comp := range d.framelessControls {
		if comp != nil {
			comp.UIState().SetFrameless(frameless)
		}
	}
	d.logf("Frameless = %v", frameless)
}

func (d *demoApp) setControlsCornerRadius(radius float32) {
	d.darkTheme.CornerRadius = radius
	d.lightTheme.CornerRadius = radius
	for _, comp := range d.roundedControls {
		if comp != nil {
			comp.UIState().SetCornerRadius(radius)
		}
	}
	if d.isLight {
		d.manager.SetTheme(d.lightTheme)
	} else {
		d.manager.SetTheme(d.darkTheme)
	}
	d.logf("CornerRadius -> %.0f px", radius)
}

func (d *demoApp) setControlsAutoSize(enabled bool) {
	for _, comp := range d.autoSizeControls {
		if comp != nil {
			comp.UIState().SetAutoSize(enabled)
			if enabled {
				comp.UIState().SizeToText()
			}
		}
	}
	d.logf("AutoSize = %v", enabled)
}

func (d *demoApp) applyPickedAccentColor(c core.Color) {
	hover := core.Color{
		R: min(1, c.R+0.12),
		G: min(1, c.G+0.12),
		B: min(1, c.B+0.12),
		A: c.A,
	}
	d.darkTheme.Accent = c
	d.darkTheme.AccentHover = hover
	d.lightTheme.Accent = c
	d.lightTheme.AccentHover = hover
	if d.progressBar != nil {
		d.progressBar.Fill = c
	}
	if d.overlayBadge != nil {
		d.overlayBadge.Background = c.WithAlpha(0.85)
		if 0.2126*c.R+0.7152*c.G+0.0722*c.B > 0.45 {
			d.overlayBadge.Color = core.RGBA(15, 18, 24, 255)
		} else {
			d.overlayBadge.Color = core.RGBA(255, 255, 255, 255)
		}
	}
	if d.swatchGrid != nil {
		d.swatchGrid.SetSelected(c)
	}
	if d.isLight {
		d.manager.SetTheme(d.lightTheme)
	} else {
		d.manager.SetTheme(d.darkTheme)
	}
	d.logf("Accent -> %s", c.HexAlpha())
}

func (d *demoApp) openDynamicTab() {
	id := fmt.Sprintf("dyn-%d", time.Now().UnixNano()%10000)
	content := ui.NewStack(core.Vertical, 10)
	content.Padding = core.All(16)
	var locked bool
	infoLbl := ui.NewLabel("")
	infoLbl.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
	infoLbl.SetOnLocaleChange(func(lm *core.LanguageManager) {
		infoLbl.SetText(lm.Trf("tab.dyn_info", id))
	})
	btnDirty := ui.NewButtonKey("tab.dyn_dirty", func() {
		d.tabs.SetDirty(id, true)
	})
	btnLock := ui.NewButtonKey("tab.dyn_lock", func() {
		locked = !locked
		d.tabs.SetNonClosable(id, locked)
		d.logf("Tab %s locked=%v", id, locked)
	})
	content.Add(infoLbl, btnDirty, btnLock)
	d.tabs.Open(ui.Tab{
		ID:      id,
		Title:   d.trf("tab.dyn_title", id),
		Icon:    d.icons[2],
		Content: content,
		Dirty:   true,
	})
}

// --- Exported gomobile-compatible Session API ---

// SelectTab switches the active demo tab ("controls", "editor", "virtual", "list10k", "nav", or "profiler").
func (s *Session) SelectTab(id string) {
	if s == nil || s.demo == nil || s.demo.tabs == nil {
		return
	}
	if id == "list10k" {
		s.demo.tabs.Select("virtual")
		s.demo.selectVirtualSubView("list")
		return
	}
	s.demo.tabs.Select(id)
}

// LastFrameSummary returns the most recent FrameObserver telemetry summary.
func (s *Session) LastFrameSummary() string {
	if s == nil || s.demo == nil {
		return ""
	}
	s.demo.perfMu.Lock()
	defer s.demo.perfMu.Unlock()
	return s.demo.lastSummary
}

// OnSurfaceCreated forwards the ANativeWindow pointer, physical dimensions, and density to [android.Bridge.OnSurfaceCreated].
func (s *Session) OnSurfaceCreated(windowPtr int64, width, height int32, density float32) {
	s.bridge.OnSurfaceCreated(windowPtr, width, height, density)
}

// OnSurfaceChanged forwards updated surface dimensions and density to [android.Bridge.OnSurfaceChanged].
func (s *Session) OnSurfaceChanged(width, height int32, density float32) {
	s.bridge.OnSurfaceChanged(width, height, density)
}

// OnSurfaceDestroyed detaches the native surface while keeping the demo UI state alive.
func (s *Session) OnSurfaceDestroyed() {
	s.bridge.OnSurfaceDestroyed()
}

// OnConfigurationChanged forwards Android dark-mode and font-scale changes to [android.Bridge.OnConfigurationChanged].
func (s *Session) OnConfigurationChanged(darkMode bool, fontScale float32) {
	s.bridge.OnConfigurationChanged(darkMode, fontScale)
}

// OnFrame steps one Choreographer vsync frame and returns true if another frame should be scheduled.
func (s *Session) OnFrame(nowNanos int64) bool {
	return s.bridge.OnFrame(nowNanos)
}

// OnTouch delivers a touch pointer event in physical surface pixels.
func (s *Session) OnTouch(action, pointerID int32, x, y float32) {
	s.bridge.OnTouch(action, pointerID, x, y)
}

// OnInsetsChanged forwards system bar, display cutout, and IME insets in physical pixels.
func (s *Session) OnInsetsChanged(top, right, bottom, left, imeBottom float32) {
	s.bridge.OnInsetsChanged(top, right, bottom, left, imeBottom)
}

// OnBackPressed routes Android Back navigation through the active UI and updates demo Back telemetry.
func (s *Session) OnBackPressed() bool {
	handled := s.bridge.OnBackPressed()
	if handled && s.demo != nil {
		s.demo.backHandledCount.Add(1)
		s.demo.updateBackStatus()
	}
	return handled
}

// OnCommitText forwards committed IME text from Android InputConnection.commitText.
func (s *Session) OnCommitText(text string) {
	s.bridge.OnCommitText(text)
}

// OnSetComposing forwards active IME composition updates from InputConnection.setComposingText.
func (s *Session) OnSetComposing(text string, cursorPos int32) {
	s.bridge.OnSetComposing(text, cursorPos)
}

// OnFinishComposing finalizes the active IME composition.
func (s *Session) OnFinishComposing() {
	s.bridge.OnFinishComposing()
}

// OnDeleteSurrounding deletes UTF-16 code units around the caret.
func (s *Session) OnDeleteSurrounding(beforeLength, afterLength int32) {
	s.bridge.OnDeleteSurrounding(beforeLength, afterLength)
}

// OnSetSelection moves the active text selection using absolute UTF-16 offsets.
func (s *Session) OnSetSelection(start, end int32) {
	s.bridge.OnSetSelection(start, end)
}

// OnFileDialogResult completes a pending Storage Access Framework file dialog request.
func (s *Session) OnFileDialogResult(requestID int32, path, errMsg string) {
	s.bridge.OnFileDialogResult(requestID, path, errMsg)
}

// GetTextBeforeCursor returns up to maxLen UTF-16 code units before the current selection.
func (s *Session) GetTextBeforeCursor(maxLen int32) string {
	return s.bridge.GetTextBeforeCursor(maxLen)
}

// GetTextAfterCursor returns up to maxLen UTF-16 code units after the current selection.
func (s *Session) GetTextAfterCursor(maxLen int32) string {
	return s.bridge.GetTextAfterCursor(maxLen)
}

// GetSelectedText returns the currently selected text for InputConnection.getSelectedText.
func (s *Session) GetSelectedText() string {
	return s.bridge.GetSelectedText()
}

// GetSelectionStart returns the absolute UTF-16 selection start offset, or -1 if unfocused.
func (s *Session) GetSelectionStart() int32 {
	return s.bridge.GetSelectionStart()
}

// GetSelectionEnd returns the absolute UTF-16 selection end offset, or -1 if unfocused.
func (s *Session) GetSelectionEnd() int32 {
	return s.bridge.GetSelectionEnd()
}

// Close stops background demo tasks and shuts down the underlying [android.App].
func (s *Session) Close() {
	if s != nil {
		if s.demo != nil {
			s.demo.stressRunning.Store(false)
		}
		if s.app != nil {
			s.app.Quit()
		}
	}
}
