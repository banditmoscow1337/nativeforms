//go:build !android

// Command demo launches the nativeForms desktop showcase and profiling
// application, supporting interactive windows, headless software rendering,
// automated stress runs, and pprof/trace capture.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"image/color"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/platform/desktop"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

type demoFlags struct {
	backend            string
	graphics           string
	lang               string
	width              int
	height             int
	scale              float64
	frameless          bool
	hideWindowControls bool
	headless           bool
	stress             bool
	duration           time.Duration
	warmup             time.Duration
	interval           time.Duration
	count              int
	trackAllocs        bool
	cpuProfile         string
	memProfile         string
	blockProf          string
	mutexProf          string
	traceFile          string
	jsonlFile          string
	pprofAddr          string
	screenshot         string
}

type demoApp struct {
	flags      demoFlags
	manager    *core.Manager
	langMgr    *core.LanguageManager
	app        *desktop.App
	window     desktop.Window
	secondWin  desktop.Window
	subMgr     *core.Manager
	fonts      *font.Context
	host       *demokit.Host
	shell      *demokit.ShellState
	darkTheme  core.Theme
	lightTheme core.Theme
	icons      []*core.ImageResource
	bannerImg  *core.ImageResource
	altBanner  *core.ImageResource

	// Main navigation, MenuBar, language selector & status
	menuBar     *ui.MenuBar
	header      *ui.Panel
	langSelect  *ui.SegmentedControl
	footer      *ui.Panel
	tabs        *ui.Tabs
	statusLabel *ui.Label
	perfBanner  *ui.Label

	// Tab 1: Controls, ColorPicker, SpinBox, SegmentedControl, Toolbar, Accordion, CornerRadius, AutoSize, SplitPane & Forms
	controlsSuite     *demokit.ControlsSuite
	controlsSplit     *ui.SplitPane
	topToolbar        *ui.Toolbar
	statusBadge       *ui.Badge
	btnCounter        *ui.Button
	toggleSwitch      *ui.Toggle
	framelessCtrlTgl  *ui.Toggle
	radiusSlider      *ui.Slider
	spinBox           *ui.SpinBox
	segmentedCtrl     *ui.SegmentedControl
	labeledSep        *ui.Separator
	accordion         *ui.Accordion
	docHyperlink      *ui.Hyperlink
	indeterminateTgl  *ui.Toggle
	autoSizeToggle    *ui.Toggle
	autoSizeBtn       *ui.Button
	autoSizeLabel     *ui.Label
	autoSizeField     *ui.TextField
	colorPicker       *ui.ColorPicker
	compactPicker     *ui.ColorPicker
	checkBox          *ui.Checkbox
	radioGroup        *ui.RadioGroup
	comboBox          *ui.ComboBox
	sliderStep        *ui.Slider
	sliderCont        *ui.Slider
	progressBar       *ui.ProgressBar
	overflowLabel     *ui.Label
	overflowBtn       *ui.Button
	strikeLabel       *ui.Label
	clampedLabel      *ui.Label
	swipeCard         *ui.SwipeContainer
	swipeStatus       *ui.Label
	doubleTapCount    int
	imageWidget       *ui.Image
	canvasWidget      *demokit.CustomCanvasWidget
	validField        *ui.TextField
	passwordField     *ui.TextField
	readOnlyField     *ui.TextField
	notesArea         *ui.TextField
	scrollForm        *ui.ScrollPanel
	dynamicGrid       *ui.Grid
	overlayBadge      *ui.Label
	framelessControls []core.Component
	roundedControls   []core.Component
	autoSizeControls  []core.Component

	// Tab 2: CodeEditor & Text
	editorSuite *demokit.EditorSuite
	codeEditor  *ui.CodeEditor
	editorInfo  *ui.Label

	// Tab 3: Virtualized Views & Output
	virtualSuite *demokit.VirtualSuite
	virtualSplit *ui.SplitPane
	vListModel   *demokit.ListModel
	vList        *ui.VirtualList
	vTableModel  *demokit.TableModel
	vTable       *ui.VirtualTable
	vTreeModel   *demokit.TreeModel
	vTree        *ui.VirtualTree
	vStackModel  *demokit.StackModel
	vStack       *ui.VirtualStack
	vStackScroll *ui.ScrollPanel
	outputPanel  *ui.OutputPanel

	// Tab 4: Popups, System Tray, Window Frame, A11y & Platform
	popupsSuite        *demokit.PopupsSuite
	trayToggle         *ui.Toggle
	trayActive         bool
	trayClicks         int
	trayPopoverWin     desktop.Window
	trayPopoverMgr     *core.Manager
	dragCard           *demokit.DragCard
	dropSlot           *demokit.DropSlot
	winFramelessToggle *ui.Toggle
	winControlsToggle  *ui.Toggle
	closePolicyRadio   *ui.RadioGroup
	closePolicy        platform.CloseAction
	scopedShortcutID   core.ShortcutID
	a11ySummary        *ui.Label
	capSummary         *ui.Label
	clipField          *ui.TextField

	// Tab 5: CPU & Memory Profiling
	trackAllocsToggle *ui.Toggle
	stressToggle      *ui.Toggle

	// Profiling & telemetry state (throttled text formatting to keep FontContext cache warm)
	mu                 sync.Mutex
	frameStats         demokit.FrameStats
	bannerCache        demokit.ThrottledText
	card1Cache         demokit.ThrottledText
	card2Cache         demokit.ThrottledText
	card3Cache         demokit.ThrottledText
	stressRunning      atomic.Bool
	stressWarmupDone   atomic.Bool
	stressQueued       atomic.Bool
	lastStressUnixNano atomic.Int64
	uiStressStep       func()
	stressStep         atomic.Int64
	cpuProfFile        *os.File
	traceOutFile       *os.File
	jsonlWriter        *bufio.Writer
	jsonlFile          *os.File
	jsonlBuf           []byte
}

func newDemoApp(flags demoFlags) *demoApp {
	dark := core.DefaultTheme()
	dark.FontSize = 16
	dark.ControlHeight = 38
	dark.CornerRadius = 6

	mgr := core.New()
	mgr.SetTheme(dark)
	mgr.SetInteractive(true)
	mgr.SetDisplayScale(float32(flags.scale))

	fonts := font.NewSystemContext()
	fonts.SetCacheLimit(512 << 10)
	fonts.SetLayoutCacheLimit(256 << 10)
	mgr.SetFontContext(fonts)

	langMgr := buildDemoLanguageManager(flags.lang)
	mgr.SetLanguageManager(langMgr)

	icons := []*core.ImageResource{
		demokit.MakeProceduralIcon(20, color.NRGBA{R: 235, G: 180, B: 60, A: 255}, color.NRGBA{R: 180, G: 90, B: 20, A: 255}),
		demokit.MakeProceduralIcon(20, color.NRGBA{R: 70, G: 175, B: 240, A: 255}, color.NRGBA{R: 25, G: 95, B: 170, A: 255}),
		demokit.MakeProceduralIcon(20, color.NRGBA{R: 90, G: 210, B: 130, A: 255}, color.NRGBA{R: 30, G: 130, B: 65, A: 255}),
		demokit.MakeProceduralIcon(20, color.NRGBA{R: 230, G: 95, B: 95, A: 255}, color.NRGBA{R: 150, G: 35, B: 35, A: 255}),
	}
	banner := demokit.MakeCheckerboardResource(144, 72,
		color.NRGBA{R: 50, G: 110, B: 190, A: 255},
		color.NRGBA{R: 225, G: 175, B: 60, A: 255},
	)
	altBanner := demokit.MakeCheckerboardResource(144, 72,
		color.NRGBA{R: 60, G: 175, B: 115, A: 255},
		color.NRGBA{R: 35, G: 45, B: 65, A: 255},
	)

	light := buildLightTheme()
	d := &demoApp{
		flags:       flags,
		manager:     mgr,
		langMgr:     langMgr,
		fonts:       fonts,
		darkTheme:   dark,
		lightTheme:  light,
		icons:       icons,
		bannerImg:   banner,
		altBanner:   altBanner,
		closePolicy: platform.QuitApp,
		jsonlBuf:    make([]byte, 0, 512),
	}
	d.host = &demokit.Host{
		Manager:    mgr,
		Lang:       langMgr,
		DarkTheme:  dark,
		LightTheme: light,
		Icons:      icons,
		BannerImg:  banner,
		AltBanner:  altBanner,
		Compact:    false,
		Logf:       d.logf,
		CopyText: func(text string) {
			if d.window != nil && text != "" {
				_ = d.window.SetClipboardText(text)
			}
		},
		IsStressRunning: d.stressRunning.Load,
	}
	d.shell = demokit.NewShellState(d.host)
	d.shell.OnLocaleApplied = func(_ string) {
		if d.subMgr != nil {
			d.subMgr.RefreshLocale()
		}
		d.card1Cache.Reset()
		d.card2Cache.Reset()
		d.card3Cache.Reset()
		d.updateEditorInfo()
		if d.trayActive && d.app != nil {
			d.setTrayEnabled(true)
		}
	}

	var fallbackClip string
	mgr.SetClipboardHandlers(
		func() (string, error) {
			if d.window != nil && d.window.Capabilities().Supports(platform.FeatureClipboard) {
				return d.window.ClipboardText()
			}
			return fallbackClip, nil
		},
		func(s string) error {
			fallbackClip = s
			if d.window != nil && d.window.Capabilities().Supports(platform.FeatureClipboard) {
				return d.window.SetClipboardText(s)
			}
			return nil
		},
	)

	d.setupObserver(flags.trackAllocs)
	d.buildUI()
	d.registerShortcuts()
	// Reclaim transient font-parsing buffers immediately after startup.
	runtime.GC()
	debug.FreeOSMemory()
	return d
}

func (d *demoApp) tr(key string) string {
	return d.manager.Tr(key)
}

func (d *demoApp) trf(key string, args ...any) string {
	return d.manager.Trf(key, args...)
}

func (d *demoApp) logf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if d.statusLabel != nil {
		d.statusLabel.SetText("Status: " + msg)
	}
	if d.outputPanel != nil {
		ts := time.Now().Format("15:04:05.000")
		d.outputPanel.AppendText("[" + ts + "] " + msg + "\n")
	}
}

func parseFlags() demoFlags {
	var f demoFlags
	flag.StringVar(&f.backend, "backend", "", "Linux window backend: '', 'x11', or 'wayland'")
	flag.StringVar(&f.graphics, "graphics", "auto", "Renderer backend: 'auto', 'hardware', or 'software'")
	flag.StringVar(&f.lang, "lang", "en", "Initial UI language: 'en' or 'ru'")
	flag.IntVar(&f.width, "width", 1280, "Logical window width")
	flag.IntVar(&f.height, "height", 820, "Logical window height")
	flag.Float64Var(&f.scale, "scale", 1.0, "Initial display scale factor (1.0 - 4.0)")
	flag.BoolVar(&f.frameless, "frameless", false, "Start window without standard OS titlebar/frame")
	flag.BoolVar(&f.hideWindowControls, "hide-window-controls", false, "Hide standard OS window control buttons")
	flag.BoolVar(&f.headless, "headless", false, "Run offscreen using software renderer without an OS window")
	flag.BoolVar(&f.stress, "stress", false, "Automatically run stress interactions across all tabs")
	flag.DurationVar(&f.duration, "duration", 15*time.Second, "Duration for headless or automated stress run")
	flag.DurationVar(&f.warmup, "warmup", 1*time.Second, "Warmup delay before automated desktop stress loop")
	flag.DurationVar(&f.interval, "interval", 16*time.Millisecond, "Stress interaction period")
	flag.IntVar(&f.count, "count", 500, "Initial row count for VirtualList, VirtualTable, and VirtualStack")
	flag.BoolVar(&f.trackAllocs, "track-allocs", false, "Sample per-frame runtime allocations via FrameObserverOptions")
	flag.StringVar(&f.cpuProfile, "cpuprofile", "", "Write pprof CPU profile to file")
	flag.StringVar(&f.memProfile, "memprofile", "", "Write pprof heap memory profile to file on exit")
	flag.StringVar(&f.blockProf, "blockprofile", "", "Write goroutine blocking profile to file on exit")
	flag.StringVar(&f.mutexProf, "mutexprofile", "", "Write mutex contention profile to file on exit")
	flag.StringVar(&f.traceFile, "trace", "", "Write runtime/trace execution trace to file")
	flag.StringVar(&f.pprofAddr, "pprof-addr", "", "Start net/http/pprof server at address (e.g. localhost:6060)")
	flag.StringVar(&f.screenshot, "screenshot", "", "Save a rendered PNG screenshot in headless mode")
	flag.Parse()
	return f
}

func main() {
	debug.SetMemoryLimit(256 << 20)
	flags := parseFlags()
	demo := newDemoApp(flags)

	if err := demo.startProfilers(); err != nil {
		fmt.Fprintf(os.Stderr, "demo profiler init: %v\n", err)
		os.Exit(1)
	}

	var runErr error
	if flags.headless {
		runErr = demo.runHeadless()
	} else {
		runErr = demo.runDesktop()
	}

	if err := demo.stopProfilers(); err != nil && runErr == nil {
		runErr = err
	}
	if runErr != nil {
		fmt.Fprintf(os.Stderr, "demo: %v\n", runErr)
		os.Exit(1)
	}
}
