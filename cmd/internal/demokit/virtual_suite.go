package demokit

import (
	"fmt"
	"strings"

	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

// VirtualOptions configures platform-specific sizing and models for VirtualSuite.
type VirtualOptions struct {
	InitialCount     int
	ListRowHeight    float32
	TableColumnWidth float32
	TableHeaders     [5]string
	TableNames       []string
	TreeModel        *TreeModel
	InitialExpanded  []string
	ExpandKeys       []string
	StackOpts        StackModelOptions
	InitLogKey       string
	LogLinePrefix    string
	BtnLogKey        string
	BtnClearKey      string
}

// VirtualSuite owns the virtualized list, table, tree, stack, output panel,
// their backing models, and action buttons. Layout stays in each demo shell.
type VirtualSuite struct {
	Host *Host

	ListModel   *ListModel
	List        *ui.VirtualList
	TableModel  *TableModel
	Table       *ui.VirtualTable
	TreeModel   *TreeModel
	Tree        *ui.VirtualTree
	StackModel  *StackModel
	Stack       *ui.VirtualStack
	StackScroll *ui.ScrollPanel
	OutputPanel *ui.OutputPanel

	Btn1k       *ui.Button
	Btn10k      *ui.Button
	Btn50k      *ui.Button
	BtnExpand   *ui.Button
	BtnLog100   *ui.Button
	BtnClearOut *ui.Button

	expandKeys []string
	logPrefix  string
}

// NewVirtualSuite builds all virtualized models, views, context menus, and OutputPanel.
func NewVirtualSuite(h *Host, opts VirtualOptions) *VirtualSuite {
	count := opts.InitialCount
	if count <= 0 {
		count = 1000
	}
	treeModel := opts.TreeModel
	if treeModel == nil {
		if h.Compact {
			treeModel = DefaultMobileTreeModel(h.Icons)
		} else {
			treeModel = DefaultDesktopTreeModel(h.Icons)
		}
	}
	logPrefix := opts.LogLinePrefix
	if logPrefix == "" {
		if h.Compact {
			logPrefix = "LOG"
		} else {
			logPrefix = "BUILD"
		}
	}

	s := &VirtualSuite{
		Host:       h,
		expandKeys: opts.ExpandKeys,
		logPrefix:  logPrefix,
	}

	// VirtualTree
	s.TreeModel = treeModel
	s.Tree = ui.NewVirtualTree(s.TreeModel)
	s.Tree.UIState().SetFlex(1)
	for _, id := range opts.InitialExpanded {
		s.Tree.SetExpanded(id, true)
	}
	s.Tree.OnSelect = func(id string) {
		if h.Compact {
			h.Log("VirtualTree: %s", s.TreeModel.Label(id))
		} else {
			h.Log("VirtualTree node selected: %s (%s)", id, s.TreeModel.Label(id))
		}
	}
	s.Tree.UIState().SetContextMenuBuilder(func(_, _ float32) []core.MenuItem {
		sel := s.Tree.SelectedID
		hasChildren := sel != "" && s.TreeModel.Children(sel) > 0
		return []core.MenuItem{
			{ID: "copy-node", Label: "Copy Node Label", Disabled: sel == "", Action: func() {
				if sel != "" {
					h.Copy(s.TreeModel.Label(sel))
				}
				h.Log("Copied tree node: %s", s.TreeModel.Label(sel))
			}},
			{ID: "toggle-node", Label: "Expand / Collapse Node", Disabled: !hasChildren, Action: func() {
				s.Tree.SetExpanded(sel, !s.Tree.Expanded[sel])
			}},
			{Separator: true},
			{ID: "expand-all", Label: "Expand All Groups", Action: func() {
				for _, k := range s.expandKeys {
					s.Tree.SetExpanded(k, true)
				}
			}},
			{ID: "collapse-all", Label: "Collapse All Groups", Action: func() {
				for _, k := range s.expandKeys {
					s.Tree.SetExpanded(k, false)
				}
			}},
		}
	})

	// VirtualList
	s.ListModel = NewListModel(count, h.Icons, h.Compact)
	s.List = ui.NewVirtualList(s.ListModel)
	if opts.ListRowHeight > 0 {
		s.List.RowHeight = opts.ListRowHeight
	}
	s.List.UIState().SetFlex(1)
	s.List.OnSelect = func(id string) {
		if h.Compact {
			h.Log("VirtualList selected ID=%s", id)
		} else {
			h.Log("VirtualList row selected ID=%s", id)
		}
	}
	s.List.UIState().SetContextMenuBuilder(func(_, _ float32) []core.MenuItem {
		sel := s.List.SelectedID
		if h.Compact {
			return []core.MenuItem{
				{ID: "top", Label: "Scroll to Top", Action: func() { s.List.ScrollTo(0) }},
				{ID: "bottom", Label: "Scroll to Bottom", Action: func() { s.List.ScrollTo(max(0, s.ListModel.Len()-1)) }},
				{ID: "copy", Label: "Copy ID (" + NonEmpty(sel, "none") + ")", Disabled: sel == "", Action: func() {
					h.Copy(sel)
				}},
			}
		}
		return []core.MenuItem{
			{ID: "copy-id", Label: "Copy Selected ID (" + NonEmpty(sel, "none") + ")", Disabled: sel == "", Action: func() {
				if sel != "" {
					h.Copy(sel)
				}
				h.Log("VirtualList copied ID=%s", sel)
			}},
			{ID: "top", Label: "Scroll to Top", Action: func() { s.List.ScrollTo(0) }},
			{ID: "bottom", Label: "Scroll to Bottom", Action: func() { s.List.ScrollTo(max(0, s.ListModel.Len()-1)) }},
		}
	})

	// VirtualTable
	s.TableModel = NewTableModel(count, h.Icons, opts.TableHeaders, opts.TableNames)
	s.Table = ui.NewVirtualTable(s.TableModel)
	if opts.TableColumnWidth > 0 {
		s.Table.ColumnWidth = opts.TableColumnWidth
	}
	s.Table.UIState().SetFlex(1)
	s.Table.OnSelect = func(id string) {
		if h.Compact {
			h.Log("VirtualTable selected %s", id)
		} else {
			h.Log("VirtualTable row selected: %s", id)
		}
	}
	s.Table.UIState().SetContextMenuBuilder(func(_, _ float32) []core.MenuItem {
		sel := s.Table.SelectedID
		return []core.MenuItem{
			{ID: "copy-row", Label: "Copy Row ID (" + NonEmpty(sel, "none") + ")", Disabled: sel == "", Action: func() {
				if sel != "" {
					h.Copy(sel)
				}
				h.Log("VirtualTable copied row: %s", sel)
			}},
			{ID: "reset-scroll", Label: "Reset Scroll Position", Action: func() {
				s.Table.Offset, s.Table.OffsetX = 0, 0
				s.Table.ModelChanged()
			}},
		}
	})

	// VirtualStack
	s.StackModel = NewStackModel(count, opts.StackOpts)
	s.Stack = ui.NewVirtualStack(s.StackModel)
	s.StackScroll = ui.NewScrollPanel(s.Stack)
	s.StackScroll.UIState().SetFlex(1)

	// OutputPanel
	s.OutputPanel = ui.NewOutputPanel()
	s.OutputPanel.SetMaxLines(500)
	s.OutputPanel.UIState().SetFlex(1)
	if opts.InitLogKey != "" {
		s.OutputPanel.AppendText(h.Tr(opts.InitLogKey))
	}
	s.OutputPanel.List.UIState().SetContextMenuBuilder(func(_, _ float32) []core.MenuItem {
		lines := s.OutputPanel.Lines()
		return []core.MenuItem{
			{ID: "copy-all", Label: "Copy All Log Lines", Disabled: len(lines) == 0, Action: func() {
				h.Copy(strings.Join(lines, "\n"))
				if h.Manager != nil {
					h.Manager.Notify("Log copied to clipboard")
				}
			}},
			{ID: "scroll-end", Label: "Scroll to End", Disabled: len(lines) == 0, Action: func() {
				s.OutputPanel.ScrollToEnd()
			}},
			{Separator: true},
			{ID: "clear-log", Label: "Clear Output", Disabled: len(lines) == 0, Action: func() {
				s.OutputPanel.Clear()
			}},
		}
	})

	// Action buttons
	s.Btn1k = NewFlexButtonKey("virt.btn_1k", h.Compact, func() { s.Resize(1000) })
	s.Btn10k = NewFlexButtonKey("virt.btn_10k", h.Compact, func() { s.Resize(10000) })
	s.Btn50k = NewFlexButtonKey("virt.btn_50k", h.Compact, func() { s.Resize(50000) })
	s.BtnExpand = NewFlexButtonKey("virt.btn_expand", h.Compact, s.ToggleExpandAll)

	btnLogKey := NonEmpty(opts.BtnLogKey, "virt.btn_log")
	btnClearKey := NonEmpty(opts.BtnClearKey, "virt.btn_clear")
	if h.Compact {
		s.BtnLog100 = ui.NewCompactButton("", func() { s.Append100Logs("") })
		s.BtnLog100.SetTextKey(btnLogKey)
		s.BtnClearOut = ui.NewCompactButton("", func() { s.OutputPanel.Clear() })
		s.BtnClearOut.SetTextKey(btnClearKey)
	} else {
		s.BtnLog100 = NewFlexButtonKey(btnLogKey, false, func() { s.Append100Logs("") })
		s.BtnClearOut = ui.NewButtonKey(btnClearKey, func() { s.OutputPanel.Clear() })
	}

	return s
}

// Resize updates ListModel, TableModel, and StackModel counts and notifies views.
func (s *VirtualSuite) Resize(count int) {
	s.ListModel.Resize(count)
	s.List.ModelChanged()

	s.TableModel.Resize(count)
	s.Table.ModelChanged()

	s.StackModel.Resize(count, fmt.Sprintf("Row[%dk]", count/1000))
	s.Stack.ModelChanged()

	s.Host.Log("Virtual models resized to %d items", count)
}

// ToggleExpandAll expands or collapses all configured tree groups.
func (s *VirtualSuite) ToggleExpandAll() {
	exp := !s.Tree.Expanded["w-controls"]
	for _, k := range s.expandKeys {
		s.Tree.SetExpanded(k, exp)
	}
}

// Append100Logs appends 100 formatted log lines to OutputPanel.
func (s *VirtualSuite) Append100Logs(prefix string) {
	if prefix == "" {
		prefix = s.logPrefix
	}
	var chunk strings.Builder
	for i := 0; i < 100; i++ {
		if s.Host.Compact {
			fmt.Fprintf(&chunk, "[%s %04d] Frame batch OK (%.2fms)\n", prefix, i, 0.4+float64(i%9)*0.15)
		} else {
			fmt.Fprintf(&chunk, "[%s %04d] Compiling widget module... OK (%.2fms)\n", prefix, i, 0.4+float64(i%9)*0.15)
		}
	}
	s.OutputPanel.AppendText(chunk.String())
}
