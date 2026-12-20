package demokit

import (
	"strconv"

	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

const virtualStringCacheCap = 1024

type cachedRowText struct {
	idx int
	val string
}

// ListModel is a bounded-cache VirtualList model supporting 50k+ rows without heap bloat.
type ListModel struct {
	count   int
	icons   []*core.ImageResource
	compact bool
	labels  [virtualStringCacheCap]cachedRowText
}

// NewListModel creates a ListModel with the given initial item count and icon set.
func NewListModel(count int, icons []*core.ImageResource, compact bool) *ListModel {
	m := &ListModel{count: count, icons: icons, compact: compact}
	for i := range m.labels {
		m.labels[i].idx = -1
	}
	return m
}

// Resize updates the number of items in the list.
func (m *ListModel) Resize(count int) { m.count = count }

// Len returns the number of items in the list.
func (m *ListModel) Len() int { return m.count }

// ID returns the string identifier for row i.
func (m *ListModel) ID(i int) string { return strconv.Itoa(i) }

// Label returns the cached display label for row i.
func (m *ListModel) Label(i int) string {
	slot := uint(i) & (virtualStringCacheCap - 1)
	if m.labels[slot].idx == i && m.labels[slot].val != "" {
		return m.labels[slot].val
	}
	var buf [64]byte
	b := append(buf[:0], "Item #"...)
	b = AppendFourDigitInt(b, i)
	if m.compact {
		if i%2 == 0 {
			b = append(b, " — VirtualList (Icon)"...)
		} else {
			b = append(b, " — VirtualList Row"...)
		}
	} else {
		if i%2 == 0 {
			b = append(b, " — VirtualList Row (Icon=true)"...)
		} else {
			b = append(b, " — VirtualList Row (Icon=false)"...)
		}
	}
	s := string(b)
	m.labels[slot] = cachedRowText{idx: i, val: s}
	return s
}

// Icon returns the icon for even rows, or nil for odd rows.
func (m *ListModel) Icon(i int) *core.ImageResource {
	if len(m.icons) == 0 || i%2 != 0 {
		return nil
	}
	return m.icons[i%len(m.icons)]
}

// TableModel is a bounded-cache 5-column VirtualTable model.
type TableModel struct {
	rows    int
	icons   []*core.ImageResource
	headers [5]string
	names   []string
	rowIDs  [virtualStringCacheCap]cachedRowText
	col0    [virtualStringCacheCap]cachedRowText
	latStrs [250]string
	memStrs [512]string
}

// DefaultDesktopTableHeaders returns the 5 column headers used in the desktop demo.
func DefaultDesktopTableHeaders() [5]string {
	return [5]string{"ID", "Component", "Status", "Latency (us)", "Memory (KB)"}
}

// DefaultDesktopTableNames returns the rotating component names used in the desktop demo.
func DefaultDesktopTableNames() []string {
	return []string{"ColorPicker", "SpinBox", "SegmentedControl", "Accordion", "Toolbar", "CodeEditor", "VirtualTable", "Slider"}
}

// DefaultMobileTableHeaders returns the compact 5 column headers used in the mobile demo.
func DefaultMobileTableHeaders() [5]string {
	return [5]string{"ID", "Component", "Status", "Latency", "Mem"}
}

// DefaultMobileTableNames returns the rotating component names used in the mobile demo.
func DefaultMobileTableNames() []string {
	return []string{"ColorPicker", "SpinBox", "Segmented", "Accordion", "Toolbar", "CodeEditor", "NavStack", "Drawer"}
}

// NewTableModel creates a TableModel with the specified headers and rotating component names.
func NewTableModel(rows int, icons []*core.ImageResource, headers [5]string, names []string) *TableModel {
	if len(names) == 0 {
		names = DefaultDesktopTableNames()
	}
	m := &TableModel{
		rows:    rows,
		icons:   icons,
		headers: headers,
		names:   names,
	}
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

// Resize updates the number of table rows.
func (m *TableModel) Resize(rows int) { m.rows = rows }

// Len returns the number of table rows.
func (m *TableModel) Len() int { return m.rows }

// ID returns the cached row identifier.
func (m *TableModel) ID(r int) string {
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

// Columns returns the fixed column count (5).
func (m *TableModel) Columns() int { return len(m.headers) }

// Header returns the header text for col.
func (m *TableModel) Header(col int) string {
	if col >= 0 && col < len(m.headers) {
		return m.headers[col]
	}
	return ""
}

// Cell returns the cell text at (row, col).
func (m *TableModel) Cell(row, col int) string {
	switch col {
	case 0:
		slot := uint(row) & (virtualStringCacheCap - 1)
		if m.col0[slot].idx == row && m.col0[slot].val != "" {
			return m.col0[slot].val
		}
		var buf [24]byte
		b := append(buf[:0], "ROW-"...)
		b = AppendFourDigitInt(b, row)
		s := string(b)
		m.col0[slot] = cachedRowText{idx: row, val: s}
		return s
	case 1:
		return m.names[row%len(m.names)]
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

// CellIcon returns the icon for column 0 cells.
func (m *TableModel) CellIcon(row, col int) *core.ImageResource {
	if col == 0 && len(m.icons) > 0 {
		return m.icons[row%len(m.icons)]
	}
	return nil
}

// TreeConfig describes the static hierarchy for a TreeModel.
type TreeConfig struct {
	Roots    []string
	Children map[string][]string
	Labels   map[string]string
}

// TreeModel is a VirtualTree model backed by a static TreeConfig.
type TreeModel struct {
	roots    []string
	children map[string][]string
	labels   map[string]string
	icons    []*core.ImageResource
}

// NewTreeModel creates a TreeModel from the given icon set and TreeConfig.
func NewTreeModel(icons []*core.ImageResource, cfg TreeConfig) *TreeModel {
	return &TreeModel{
		roots:    cfg.Roots,
		children: cfg.Children,
		labels:   cfg.Labels,
		icons:    icons,
	}
}

// DefaultDesktopTreeModel returns the widget taxonomy tree used in the desktop demo.
func DefaultDesktopTreeModel(icons []*core.ImageResource) *TreeModel {
	return NewTreeModel(icons, TreeConfig{
		Roots: []string{"root-widgets", "root-virtual", "root-editors", "root-platform"},
		Children: map[string][]string{
			"root-widgets":  {"w-controls", "w-layouts", "w-popups"},
			"w-controls":    {"w-colorpicker", "w-spinbox", "w-segmented", "w-toolbar", "w-hyperlink", "w-badge", "w-rounded", "w-autosize", "w-button", "w-toggle", "w-checkbox", "w-radio", "w-combobox", "w-slider", "w-progress", "w-image"},
			"w-layouts":     {"w-panel", "w-stack", "w-separator", "w-accordion", "w-grid", "w-form", "w-scroll", "w-split", "w-tabs", "w-menubar"},
			"w-popups":      {"w-dialog", "w-menu", "w-unfocused", "w-tooltip", "w-notify"},
			"root-virtual":  {"v-list", "v-table", "v-tree", "v-stack", "v-output"},
			"root-editors":  {"e-textfield", "e-textarea", "e-codeeditor", "e-document"},
			"root-platform": {"p-tray", "p-frameless", "p-clipboard", "p-dialogs", "p-ime", "p-a11y", "p-perf"},
		},
		Labels: map[string]string{
			"root-widgets":  "Core Widgets & Containers",
			"w-controls":    "Interactive Controls (Rounded, AutoSize & Frameless)",
			"w-colorpicker": "ColorPicker (HSV Square, Hue/Alpha, Presets, Compact Popup)",
			"w-spinbox":     "SpinBox (Numeric Stepper −/+, Wheel & Keyboard)",
			"w-segmented":   "SegmentedControl (Horizontal Pill Button Group)",
			"w-toolbar":     "Toolbar (Compact Action/Toggle Buttons, Separators, Spacers)",
			"w-hyperlink":   "Hyperlink (Accent Link with Hover Underline & Context Menu)",
			"w-badge":       "Badge (Pill Status/Count Indicator)",
			"w-rounded":     "CornerRadius & RoundedBorder (SetCornerRadius / Theme.CornerRadius)",
			"w-autosize":    "AutoSize & SizeToText (Dynamic Text Fitting on Demand)",
			"w-button":      "Button (Icon, FontSpec, CornerRadius, AutoSize, OnClick)",
			"w-toggle":      "Toggle (ON/OFF Switch)",
			"w-checkbox":    "Checkbox (Checked & Indeterminate States)",
			"w-radio":       "RadioGroup (Single Choice)",
			"w-combobox":    "ComboBox (Dropdown Menu)",
			"w-slider":      "Slider (Stepped & Continuous, Clipped Title)",
			"w-progress":    "ProgressBar (Determinate & Indeterminate Marquee)",
			"w-image":       "Image (Contain, Cover, Stretch, Filter)",
			"w-layouts":     "Layout Containers",
			"w-panel":       "Panel (Vertical, Horizontal, Overlay, CornerRadius)",
			"w-stack":       "Stack & Spacer",
			"w-separator":   "Separator & LabeledSeparator (Horizontal/Vertical Divider)",
			"w-accordion":   "Accordion & Collapsible (Expandable Sections)",
			"w-grid":        "Grid (TrackAuto, TrackFixed, TrackStar, Zero-Alloc)",
			"w-form":        "Form (Two-Column Label + Control)",
			"w-scroll":      "ScrollPanel (2D Viewport & ScrollIntoView)",
			"w-split":       "SplitPane (Draggable Resizable Divider)",
			"w-tabs":        "Tabs (Dirty, Closable, Reorderable, Move)",
			"w-menubar":     "MenuBar (Top Application Menu & Shortcuts)",
			"w-popups":      "Overlays & Notifications",
			"w-dialog":      "Modal Dialog (OpenDialog / NewDialog)",
			"w-menu":        "Context & Anchored Menu (OpenContextMenu / OpenMenu)",
			"w-unfocused":   "Unfocused Popup (OpenUnfocusedPopup)",
			"w-tooltip":     "Passive Tooltip (ShowTooltip)",
			"w-notify":      "Toast Notifications (Suspend/Restore)",
			"root-virtual":  "Virtualized Views",
			"v-list":        "VirtualList (ListModel + ListIconModel)",
			"v-table":       "VirtualTable (TableModel + TableIconModel)",
			"v-tree":        "VirtualTree (TreeModel + TreeIconModel)",
			"v-stack":       "VirtualStack (StackModel + StackModelUpdater)",
			"v-output":      "OutputPanel (Streaming Log Buffer)",
			"root-editors":  "Text & Source Editors",
			"e-textfield":   "TextField (Validation, Password, ReadOnly, AutoSize, CornerRadius)",
			"e-textarea":    "TextArea (Multiline + Undo/Redo)",
			"e-codeeditor":  "CodeEditor (Go Lexer, LSP Tokens, Breakpoints)",
			"e-document":    "editor.Document (Piece Tree, UTF-16 Offsets)",
			"root-platform": "Platform, Window & Diagnostics",
			"p-tray":        "System Tray (App.SetTray / RemoveTray / Close-to-Tray)",
			"p-frameless":   "Window Frame & Controls (SetFrameless / SetWindowControls)",
			"p-clipboard":   "TextClipboard (Read/Write)",
			"p-dialogs":     "FileDialogs (OpenFile, OpenFolder, SaveFile)",
			"p-ime":         "TextInputClient (Surrounding Text, Composition)",
			"p-a11y":        "AccessibilityTree & PerformAccessibilityAction",
			"p-perf":        "FrameTrace, pprof CPU/Heap & Runtime Metrics",
		},
	})
}

// DefaultMobileTreeModel returns the widget taxonomy tree used in the mobile demo.
func DefaultMobileTreeModel(icons []*core.ImageResource) *TreeModel {
	return NewTreeModel(icons, TreeConfig{
		Roots: []string{"root-widgets", "root-virtual", "root-editors", "root-mobile"},
		Children: map[string][]string{
			"root-widgets": {"w-controls", "w-layouts", "w-creative"},
			"w-controls":   {"w-btn", "w-toggle", "w-check", "w-radio", "w-combo", "w-slider", "w-spin", "w-seg", "w-progress", "w-color", "w-toolbar", "w-menubar", "w-badge", "w-link"},
			"w-layouts":    {"w-panel", "w-grid", "w-form", "w-scroll", "w-split", "w-tabs", "w-accordion"},
			"w-creative":   {"w-canvas", "w-swatch", "w-layers", "w-frames", "w-image"},
			"root-virtual": {"v-list", "v-table", "v-tree", "v-stack", "v-output"},
			"root-editors": {"e-field", "e-area", "e-texted", "e-code"},
			"root-mobile":  {"m-drawer", "m-navstack", "m-sheet", "m-back", "m-haptic", "m-saf", "m-ime"},
		},
		Labels: map[string]string{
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
	})
}

// Roots returns the number of root nodes.
func (m *TreeModel) Roots() int { return len(m.roots) }

// Root returns the ID of the i-th root node.
func (m *TreeModel) Root(i int) string { return m.roots[i] }

// Label returns the display label for node id.
func (m *TreeModel) Label(id string) string {
	if lbl, ok := m.labels[id]; ok {
		return lbl
	}
	return id
}

// Children returns the number of child nodes under id.
func (m *TreeModel) Children(id string) int { return len(m.children[id]) }

// Child returns the i-th child node ID under id.
func (m *TreeModel) Child(id string, i int) string { return m.children[id][i] }

// Icon returns the icon for node id.
func (m *TreeModel) Icon(id string) *core.ImageResource {
	if len(m.icons) == 0 {
		return nil
	}
	if len(m.children[id]) > 0 {
		return m.icons[0]
	}
	return m.icons[1%len(m.icons)]
}

// StackModelOptions configures row sizing and defaults for StackModel.
type StackModelOptions struct {
	Prefix       string
	BaseHeight   float32
	LabelWidth   float32
	LabelHeight  float32
	DefaultValue string
}

// StackModel is a VirtualStack model with recycled editable TextField rows.
type StackModel struct {
	count  int
	values map[int]string
	opts   StackModelOptions
	titles [virtualStringCacheCap]cachedRowText
}

// NewStackModel creates a StackModel with sensible defaults for unset option fields.
func NewStackModel(count int, opts StackModelOptions) *StackModel {
	if opts.Prefix == "" {
		opts.Prefix = "VirtualRow"
	}
	if opts.BaseHeight <= 0 {
		opts.BaseHeight = 44
	}
	if opts.LabelWidth <= 0 {
		opts.LabelWidth = 160
	}
	if opts.LabelHeight <= 0 {
		opts.LabelHeight = 36
	}
	if opts.DefaultValue == "" {
		opts.DefaultValue = "Editable value 0123456789"
	}
	m := &StackModel{
		count:  count,
		values: make(map[int]string),
		opts:   opts,
	}
	for i := range m.titles {
		m.titles[i].idx = -1
	}
	return m
}

// Resize updates the row count and optionally the row title prefix.
func (m *StackModel) Resize(count int, prefix string) {
	m.count = count
	if prefix != "" && m.opts.Prefix != prefix {
		m.opts.Prefix = prefix
		for i := range m.titles {
			m.titles[i] = cachedRowText{idx: -1}
		}
	}
}

func (m *StackModel) title(i int) string {
	slot := uint(i) & (virtualStringCacheCap - 1)
	if m.titles[slot].idx == i && m.titles[slot].val != "" {
		return m.titles[slot].val
	}
	var buf [48]byte
	b := append(buf[:0], m.opts.Prefix...)
	b = append(b, " #"...)
	b = AppendFourDigitInt(b, i)
	s := string(b)
	m.titles[slot] = cachedRowText{idx: i, val: s}
	return s
}

// Len returns the number of rows in the stack.
func (m *StackModel) Len() int { return m.count }

// Key returns the unique key for row i.
func (m *StackModel) Key(i int) string { return strconv.Itoa(i) }

// Height returns the variable height for row i.
func (m *StackModel) Height(i int) float32 { return m.opts.BaseHeight + float32((i%3)*6) }

// Build constructs a new row component for index i.
func (m *StackModel) Build(i int) core.Component {
	row := ui.NewStack(core.Horizontal, 8)
	row.Padding = core.Symmetric(6, 2)
	lbl := ui.NewLabel(m.title(i))
	lbl.UIState().SetPreferredSize(core.Vec2{X: m.opts.LabelWidth, Y: m.opts.LabelHeight})
	val, ok := m.values[i]
	if !ok {
		val = m.opts.DefaultValue
	}
	idx := i
	field := ui.NewTextField(val, func(s string) {
		m.values[idx] = s
	})
	field.UIState().SetFlex(1)
	row.Add(lbl, field)
	return row
}

// Update recycles an existing row component for index i.
func (m *StackModel) Update(i int, comp core.Component) {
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
			val = m.opts.DefaultValue
		}
		idx := i
		field.OnChange = nil
		field.SetText(val)
		field.OnChange = func(s string) {
			m.values[idx] = s
		}
	}
}
