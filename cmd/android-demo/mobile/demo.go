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

	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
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
	OpenExternal(uriOrPath, mimeType string) error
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

	host       *demokit.Host
	shell      *demokit.ShellState
	darkTheme  core.Theme
	lightTheme core.Theme

	icons       []*core.ImageResource
	bannerImg *core.ImageResource
	altBanner *core.ImageResource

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
	controlsSuite     *demokit.ControlsSuite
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
	canvasWidget      *demokit.CustomCanvasWidget
	interactiveCanvas *ui.InteractiveCanvas
	swatchGrid        *ui.SwatchGrid
	layerList         *ui.LayerList
	frameStrip        *ui.FrameStrip
	overflowLabel     *ui.Label
	overflowBtn       *ui.Button
	strikeLabel       *ui.Label
	clampedLabel      *ui.Label
	swipeCard         *ui.SwipeContainer
	swipeStatus       *ui.Label
	framelessControls []core.Component
	roundedControls   []core.Component
	autoSizeControls  []core.Component

	// Editor & Output tab
	editorSuite *demokit.EditorSuite
	editorSplit *ui.SplitPane
	codeEditor  *ui.CodeEditor
	editorInfo  *ui.Label
	outputPanel *ui.OutputPanel

	// Virtual tab
	virtualSuite *demokit.VirtualSuite
	virtualMode  *ui.SegmentedControl
	vListModel   *demokit.ListModel
	vList        *ui.VirtualList
	vTableModel  *demokit.TableModel
	vTable       *ui.VirtualTable
	vTreeModel   *demokit.TreeModel
	vTree        *ui.VirtualTree
	vStackModel  *demokit.StackModel
	vStack       *ui.VirtualStack
	vStackScroll *ui.ScrollPanel

	// Nav, Popups & Platform tab
	popupsSuite          *demokit.PopupsSuite
	navStack             *ui.NavStack
	backStatusLabel      *ui.Label
	backReturnTabToggle  *ui.Toggle
	backReturnToControls bool
	backHandledCount     atomic.Int64
	dragCard             *demokit.DragCard
	dropSlot             *demokit.DropSlot
	clipField            *ui.TextField
	a11ySummary          *ui.Label
	insetsLabel          *ui.Label
	deepLinkLabel        *ui.Label
	lifecycleLabel       *ui.Label
	capSummary           *ui.Label

	// Profiler tab & telemetry
	trackAllocsToggle *ui.Toggle
	stressToggle      *ui.Toggle
	selfTestResult    *ui.Label
	stressRunning     atomic.Bool
	stressStep        atomic.Int64

	frameStats  demokit.FrameStats
	perfMu      sync.Mutex
	lastSummary string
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
			demokit.MakeProceduralIcon(28, color.NRGBA{80, 175, 255, 255}, color.NRGBA{28, 76, 170, 255}),
			demokit.MakeProceduralIcon(28, color.NRGBA{90, 225, 165, 255}, color.NRGBA{20, 120, 80, 255}),
			demokit.MakeProceduralIcon(28, color.NRGBA{250, 185, 70, 255}, color.NRGBA{185, 85, 20, 255}),
			demokit.MakeProceduralIcon(28, color.NRGBA{240, 100, 140, 255}, color.NRGBA{150, 35, 75, 255}),
		},
		bannerImg: demokit.MakeCheckerboardResource(180, 110, color.NRGBA{52, 92, 165, 255}, color.NRGBA{28, 44, 78, 255}),
		altBanner: demokit.MakeCheckerboardResource(180, 110, color.NRGBA{45, 145, 110, 255}, color.NRGBA{20, 70, 58, 255}),
	}
	d.host = &demokit.Host{
		Manager:         mgr,
		Lang:            d.langMgr,
		DarkTheme:       d.darkTheme,
		LightTheme:      d.lightTheme,
		Icons:           d.icons,
		BannerImg:       d.bannerImg,
		AltBanner:       d.altBanner,
		Compact:         true,
		Logf:            d.logf,
		OnHaptic:        d.haptic,
		CopyText:        d.copyToClipboard,
		IsStressRunning: d.stressRunning.Load,
		OnStateSync:     d.updateBackStatus,
	}
	d.shell = demokit.NewShellState(d.host)
	d.shell.OnLocaleApplied = func(_ string) {
		d.updateEditorInfo()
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
		OnDeepLink: func(uri string) {
			if d.deepLinkLabel != nil {
				d.deepLinkLabel.SetText("DeepLink: " + uri)
			}
			d.logf("OnDeepLink: %s", uri)
			d.manager.Notify("DeepLink: " + uri)
		},
		OnLifecycle: func(state android.LifecycleState) {
			if d.lifecycleLabel != nil {
				d.lifecycleLabel.SetText(fmt.Sprintf("Lifecycle: state=%d", state))
			}
			d.logf("OnLifecycle: state=%d", state)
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

	d.shell.Header = d.header
	d.shell.Footer = d.footer
	d.shell.Tabs = d.tabs
	d.shell.LangSelect = d.langSelect
	d.shell.ComboScale = d.comboBox
	d.shell.CodeEditor = d.codeEditor
	d.shell.ProgressBar = d.progressBar
	d.shell.OverlayBadge = d.overlayBadge
	d.shell.SwatchGrid = d.swatchGrid
	d.shell.FramelessControls = d.framelessControls
	d.shell.RoundedControls = d.roundedControls
	d.shell.AutoSizeControls = d.autoSizeControls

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
		n := d.frameStats.Record(sample)
		total := sample.Build + sample.Layout + sample.Paint + sample.Upload + sample.Present
		summary := fmt.Sprintf(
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
		d.perfMu.Lock()
		d.lastSummary = summary
		d.perfMu.Unlock()
	}, core.FrameObserverOptions{TrackAllocations: trackAllocs})
}

func (d *demoApp) shortPerfSummary() string {
	snap := d.frameStats.Snapshot()
	if snap.Frames == 0 {
		return "0f"
	}
	return fmt.Sprintf("%df | %v | %d cmd", snap.Frames, snap.Last.Build.Round(time.Microsecond), snap.Last.Commands)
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
