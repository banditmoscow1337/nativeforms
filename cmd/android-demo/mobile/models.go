package mobile

import (
	"math"
	"strconv"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

const sampleGoSource = `package showcase

import (
	"fmt"
	"time"
)

// WidgetMetrics stores per-frame CPU and memory diagnostics.
type WidgetMetrics struct {
	FrameID     uint64
	Duration    time.Duration
	AllocBytes  uint64
	Description string
}

// ComputeScore evaluates synthetic layout throughput.
func ComputeScore(items int, scale float64) (float64, error) {
	var metrics WidgetMetrics
	metrics.Description = "android-benchmark"
	if items <= 0 {
		return 0, fmt.Errorf("items must be positive: %d", items)
	}
	total := 0.0
	for i := 0; i < items; i++ {
		total += float64(i) * scale
	}
	return total / float64(items), nil
}

func RunBenchmark() {
	score, err := ComputeScore(128, 1.5)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(score)
}
`

func appendFourDigitInt(dst []byte, n int) []byte {
	if n < 0 {
		dst = append(dst, '-')
		n = -n
	}
	if n < 10000 {
		return append(dst,
			byte('0'+(n/1000)%10),
			byte('0'+(n/100)%10),
			byte('0'+(n/10)%10),
			byte('0'+n%10),
		)
	}
	return strconv.AppendInt(dst, int64(n), 10)
}

// customCanvasWidget demonstrates raw Canvas primitives + Tessellate + ViewportCuller.
type customCanvasWidget struct {
	core.State
	icon        *core.ImageResource
	phase       float32
	vertices    int
	cullCount   int
	sampleCmds  [2]core.DrawCommand
	sampleVerts []core.Vertex
	cachedPhase float32
	cachedCull  int
	cachedText  string
}

func newCustomCanvasWidget(icon *core.ImageResource) *customCanvasWidget {
	w := &customCanvasWidget{
		icon:        icon,
		sampleVerts: make([]core.Vertex, 0, 64),
		cachedPhase: -1,
	}
	w.Init(w)
	w.SetPreferredSize(core.Vec2{X: 320, Y: 120})
	w.SetMinimumSize(core.Vec2{X: 200, Y: 110})
	return w
}

func (w *customCanvasWidget) Cull(viewport core.Rect) bool {
	b := w.Bounds()
	outside := b.X+b.W <= viewport.X || b.X >= viewport.X+viewport.W ||
		b.Y+b.H <= viewport.Y || b.Y >= viewport.Y+viewport.H
	if outside {
		w.cullCount++
	}
	return outside
}

func (w *customCanvasWidget) Paint(canvas *core.Canvas) {
	r := w.Bounds()
	if r.Empty() {
		return
	}
	theme := canvas.Theme()
	radius := w.CornerRadius()
	if radius <= 0 {
		radius = theme.CornerRadius
	}
	if !w.Frameless() {
		canvas.RoundedRect(r, radius, theme.PanelAlt)
		canvas.RoundedBorder(r, radius, 1, theme.Border)
	}

	inner := r.Inset(core.All(10))
	canvas.PushClip(inner)
	defer canvas.PopClip()

	badgeRect := core.Rect{X: inner.X, Y: inner.Y, W: min(142, inner.W), H: 32}
	canvas.RoundedRect(badgeRect, 8, theme.Accent.WithAlpha(0.25))
	canvas.RoundedBorder(badgeRect, 8, 1.5, theme.Accent)
	canvas.TextStyled("Canvas Primitives", badgeRect, font.Spec{Size: 13, Weight: 600}, core.TextCenter, theme.Text)

	waveLeft := inner.X + 150
	waveWidth := max(40, inner.W-154)
	midY := inner.Y + 20
	prev := core.Vec2{X: waveLeft, Y: midY}
	segments := 24
	for i := 1; i <= segments; i++ {
		t := float32(i) / float32(segments)
		x := waveLeft + t*waveWidth
		y := midY + float32(math.Sin(float64(t*6.28318+w.phase)))*12
		next := core.Vec2{X: x, Y: y}
		canvas.Line(prev, next, 2.0, theme.AccentHover)
		prev = next
	}

	if w.icon != nil {
		imgDest := core.Rect{X: inner.X, Y: inner.Y + 42, W: 44, H: 44}
		canvas.Image(w.icon, imgDest, core.Rect{}, core.RGBA(255, 255, 255, 255), core.FilterBilinear)
	}

	w.sampleCmds[0] = core.DrawCommand{Kind: core.CommandRoundedRect, Rect: core.Rect{W: 32, H: 16}, Clip: core.Rect{W: 32, H: 16}, Radius: 4, Width: 1, Tint: theme.Accent}
	w.sampleCmds[1] = core.DrawCommand{Kind: core.CommandLine, From: core.Vec2{X: 0, Y: 0}, To: core.Vec2{X: 32, Y: 16}, Width: 2, Clip: core.Rect{W: 32, H: 16}, Tint: theme.Text}
	w.sampleVerts = core.Tessellate(w.sampleCmds[:], w.sampleVerts[:0])
	w.vertices = len(w.sampleVerts)

	if w.cachedText == "" || w.cachedPhase != w.phase || w.cachedCull != w.cullCount {
		w.cachedPhase = w.phase
		w.cachedCull = w.cullCount
		var buf [96]byte
		b := append(buf[:0], "Phase: "...)
		b = strconv.AppendFloat(b, float64(w.phase), 'f', 2, 32)
		b = append(b, " | Tess: "...)
		b = strconv.AppendInt(b, int64(w.vertices), 10)
		b = append(b, "v | Cull: "...)
		b = strconv.AppendInt(b, int64(w.cullCount), 10)
		w.cachedText = string(b)
	}
	infoRect := core.Rect{X: inner.X + 54, Y: inner.Y + 44, W: max(0, inner.W-56), H: 42}
	canvas.Text(w.cachedText, infoRect, 13, core.TextLeft, theme.MutedText)
}

// --- Virtual Models (bounded zero-bloat caches for 10k–50k+ rows) ---

const virtualStringCacheCap = 1024

type cachedRowText struct {
	idx int
	val string
}

type demoListModel struct {
	count  int
	icons  []*core.ImageResource
	labels [virtualStringCacheCap]cachedRowText
}

func newDemoListModel(count int, icons []*core.ImageResource) *demoListModel {
	m := &demoListModel{count: count, icons: icons}
	for i := range m.labels {
		m.labels[i].idx = -1
	}
	return m
}

func (m *demoListModel) resize(count int) { m.count = count }
func (m *demoListModel) Len() int         { return m.count }
func (m *demoListModel) ID(i int) string  { return strconv.Itoa(i) }
func (m *demoListModel) Label(i int) string {
	slot := uint(i) & (virtualStringCacheCap - 1)
	if m.labels[slot].idx == i && m.labels[slot].val != "" {
		return m.labels[slot].val
	}
	var buf [64]byte
	b := append(buf[:0], "Item #"...)
	b = appendFourDigitInt(b, i)
	if i%2 == 0 {
		b = append(b, " — VirtualList (Icon)"...)
	} else {
		b = append(b, " — VirtualList Row"...)
	}
	s := string(b)
	m.labels[slot] = cachedRowText{idx: i, val: s}
	return s
}
func (m *demoListModel) Icon(i int) *core.ImageResource {
	if len(m.icons) == 0 || i%2 != 0 {
		return nil
	}
	return m.icons[i%len(m.icons)]
}

type demoTableModel struct {
	rows    int
	icons   []*core.ImageResource
	rowIDs  [virtualStringCacheCap]cachedRowText
	col0    [virtualStringCacheCap]cachedRowText
	latStrs [250]string
	memStrs [512]string
}

func newDemoTableModel(rows int, icons []*core.ImageResource) *demoTableModel {
	m := &demoTableModel{rows: rows, icons: icons}
	for i := range m.rowIDs {
		m.rowIDs[i].idx = -1
		m.col0[i].idx = -1
	}
	for i := range m.latStrs {
		m.latStrs[i] = strconv.Itoa(45+i) + " us"
	}
	for i := range m.memStrs {
		m.memStrs[i] = strconv.Itoa(12+i) + " KB"
	}
	return m
}

func (m *demoTableModel) resize(rows int) { m.rows = rows }
func (m *demoTableModel) Len() int        { return m.rows }
func (m *demoTableModel) ID(r int) string {
	slot := uint(r) & (virtualStringCacheCap - 1)
	if m.rowIDs[slot].idx == r && m.rowIDs[slot].val != "" {
		return m.rowIDs[slot].val
	}
	var buf [24]byte
	b := append(buf[:0], "row-"...)
	b = strconv.AppendInt(b, int64(r), 10)
	s := string(b)
	m.rowIDs[slot] = cachedRowText{idx: r, val: s}
	return s
}
func (m *demoTableModel) Columns() int { return 5 }
func (m *demoTableModel) Header(col int) string {
	headers := [...]string{"ID", "Component", "Status", "Latency", "Mem"}
	if col >= 0 && col < len(headers) {
		return headers[col]
	}
	return ""
}
func (m *demoTableModel) Cell(row, col int) string {
	names := [...]string{"ColorPicker", "SpinBox", "Segmented", "Accordion", "Toolbar", "CodeEditor", "NavStack", "Drawer"}
	switch col {
	case 0:
		slot := uint(row) & (virtualStringCacheCap - 1)
		if m.col0[slot].idx == row && m.col0[slot].val != "" {
			return m.col0[slot].val
		}
		var buf [24]byte
		b := append(buf[:0], "ROW-"...)
		b = appendFourDigitInt(b, row)
		s := string(b)
		m.col0[slot] = cachedRowText{idx: row, val: s}
		return s
	case 1:
		return names[row%len(names)]
	case 2:
		if row%7 == 0 {
			return "WARN"
		}
		return "OK"
	case 3:
		return m.latStrs[(row*17)%250]
	case 4:
		return m.memStrs[(row*31)%512]
	}
	return ""
}
func (m *demoTableModel) CellIcon(row, col int) *core.ImageResource {
	if col == 0 && len(m.icons) > 0 {
		return m.icons[row%len(m.icons)]
	}
	return nil
}

type demoTreeModel struct {
	roots    []string
	children map[string][]string
	labels   map[string]string
	icons    []*core.ImageResource
}

func newDemoTreeModel(icons []*core.ImageResource) *demoTreeModel {
	return &demoTreeModel{
		roots: []string{"root-widgets", "root-virtual", "root-editors", "root-mobile"},
		children: map[string][]string{
			"root-widgets": {"w-controls", "w-layouts", "w-creative"},
			"w-controls":   {"w-btn", "w-toggle", "w-check", "w-radio", "w-combo", "w-slider", "w-spin", "w-seg", "w-progress", "w-color", "w-toolbar", "w-menubar", "w-badge", "w-link"},
			"w-layouts":    {"w-panel", "w-grid", "w-form", "w-scroll", "w-split", "w-tabs", "w-accordion"},
			"w-creative":   {"w-canvas", "w-swatch", "w-layers", "w-frames", "w-image"},
			"root-virtual": {"v-list", "v-table", "v-tree", "v-stack", "v-output"},
			"root-editors": {"e-field", "e-area", "e-texted", "e-code"},
			"root-mobile":  {"m-drawer", "m-navstack", "m-sheet", "m-back", "m-haptic", "m-saf", "m-ime"},
		},
		labels: map[string]string{
			"root-widgets": "Core Widgets & Containers",
			"w-controls":   "Interactive Controls",
			"w-btn":        "Button & CompactButton",
			"w-toggle":     "Toggle Switch",
			"w-check":      "Checkbox (Checked / Indeterminate)",
			"w-radio":      "RadioGroup",
			"w-combo":      "ComboBox (BottomSheet on Mobile)",
			"w-slider":     "Slider (Stepped & Continuous)",
			"w-spin":       "SpinBox (Mobile -/+ Stepper)",
			"w-seg":        "SegmentedControl",
			"w-progress":   "ProgressBar (Determinate / Marquee)",
			"w-color":      "ColorPicker & CompactColorPicker",
			"w-toolbar":    "Toolbar",
			"w-menubar":    "MenuBar",
			"w-badge":      "Badge",
			"w-link":       "Hyperlink",
			"w-layouts":    "Layout Containers",
			"w-panel":      "Panel / Stack / Overlay / Spacer",
			"w-grid":       "Grid",
			"w-form":       "Form / LocalizedForm",
			"w-scroll":     "ScrollPanel (Touch Fling)",
			"w-split":      "SplitPane",
			"w-tabs":       "Tabs (Bottom Bar & Dynamic)",
			"w-accordion":  "Accordion & Collapsible",
			"w-creative":   "Canvas & Creative Widgets",
			"w-canvas":     "InteractiveCanvas & Custom Canvas",
			"w-swatch":     "SwatchGrid",
			"w-layers":     "LayerList",
			"w-frames":     "FrameStrip",
			"w-image":      "Image (Contain/Cover/Stretch)",
			"root-virtual": "Virtualized Views",
			"v-list":       "VirtualList (1k/10k/50k)",
			"v-table":      "VirtualTable (2D Scroll + Sticky Header)",
			"v-tree":       "VirtualTree",
			"v-stack":      "VirtualStack (Recycled Rows)",
			"v-output":     "OutputPanel",
			"root-editors": "Text & Code Editors",
			"e-field":      "TextField (Validate, Password, ReadOnly)",
			"e-area":       "TextArea",
			"e-texted":     "TextEditor",
			"e-code":       "CodeEditor (Go Lexer, Breakpoints, LSP)",
			"root-mobile":  "Mobile & Android Platform",
			"m-drawer":     "Drawer (Swipe & Back)",
			"m-navstack":   "NavStack (Push / Pop / Back)",
			"m-sheet":      "BottomSheet & Dialog",
			"m-back":       "Universal KeyBack Chain",
			"m-haptic":     "Haptic Feedback",
			"m-saf":        "SAF File Dialogs",
			"m-ime":        "Android IME & Selection Handles",
		},
		icons: icons,
	}
}

func (m *demoTreeModel) Roots() int        { return len(m.roots) }
func (m *demoTreeModel) Root(i int) string { return m.roots[i] }
func (m *demoTreeModel) Label(id string) string {
	if lbl, ok := m.labels[id]; ok {
		return lbl
	}
	return id
}
func (m *demoTreeModel) Children(id string) int        { return len(m.children[id]) }
func (m *demoTreeModel) Child(id string, i int) string { return m.children[id][i] }
func (m *demoTreeModel) Icon(id string) *core.ImageResource {
	if len(m.icons) == 0 {
		return nil
	}
	if len(m.children[id]) > 0 {
		return m.icons[0]
	}
	return m.icons[1%len(m.icons)]
}

type demoStackModel struct {
	count  int
	values map[int]string
	prefix string
	titles [virtualStringCacheCap]cachedRowText
}

func newDemoStackModel(count int) *demoStackModel {
	m := &demoStackModel{
		count:  count,
		values: make(map[int]string),
		prefix: "Row",
	}
	for i := range m.titles {
		m.titles[i].idx = -1
	}
	return m
}

func (m *demoStackModel) resize(count int, prefix string) {
	m.count = count
	if m.prefix != prefix {
		m.prefix = prefix
		for i := range m.titles {
			m.titles[i] = cachedRowText{idx: -1}
		}
	}
}

func (m *demoStackModel) title(i int) string {
	slot := uint(i) & (virtualStringCacheCap - 1)
	if m.titles[slot].idx == i && m.titles[slot].val != "" {
		return m.titles[slot].val
	}
	var buf [48]byte
	b := append(buf[:0], m.prefix...)
	b = append(b, " #"...)
	b = appendFourDigitInt(b, i)
	s := string(b)
	m.titles[slot] = cachedRowText{idx: i, val: s}
	return s
}

func (m *demoStackModel) Len() int             { return m.count }
func (m *demoStackModel) Key(i int) string     { return strconv.Itoa(i) }
func (m *demoStackModel) Height(i int) float32 { return float32(48 + (i%3)*6) }
func (m *demoStackModel) Build(i int) core.Component {
	row := ui.NewStack(core.Horizontal, 8)
	row.Padding = core.Symmetric(6, 2)
	lbl := ui.NewLabel(m.title(i))
	lbl.UIState().SetPreferredSize(core.Vec2{X: 110, Y: 40})
	val, ok := m.values[i]
	if !ok {
		val = "Editable 0123456789"
	}
	idx := i
	field := ui.NewTextField(val, func(s string) {
		m.values[idx] = s
	})
	field.UIState().SetFlex(1)
	row.Add(lbl, field)
	return row
}
func (m *demoStackModel) Update(i int, comp core.Component) {
	panel, ok := comp.(*ui.Panel)
	if !ok {
		return
	}
	st := panel.UIState()
	if lbl, ok := st.ChildAt(0).(*ui.Label); ok {
		lbl.SetText(m.title(i))
	}
	if field, ok := st.ChildAt(1).(*ui.TextField); ok {
		val, ok := m.values[i]
		if !ok {
			val = "Editable 0123456789"
		}
		idx := i
		field.OnChange = nil
		field.SetText(val)
		field.OnChange = func(s string) {
			m.values[idx] = s
		}
	}
}
