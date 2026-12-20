//go:build !android

package main

import (
	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildEditorTab() core.Component {
	d.editorSuite = demokit.NewEditorSuite(d.host)
	d.codeEditor = d.editorSuite.Editor
	d.editorInfo = d.editorSuite.Info

	panel := ui.NewStack(core.Vertical, 8)
	panel.Padding = core.All(6)

	toolbar := ui.NewStack(core.Horizontal, 6)
	toolbar.UIState().SetFlexShrink(0)
	toolbar.UIState().SetMinimumSize(core.Vec2{Y: 38})
	toolbar.Add(
		d.editorSuite.BtnUndo,
		d.editorSuite.BtnRedo,
		d.editorSuite.BtnCtx,
		d.editorSuite.BtnGoToDef,
		d.editorSuite.BtnCompl,
		d.editorSuite.BtnBP,
		d.editorSuite.BtnTokens,
		d.editorSuite.BtnDiag,
		d.editorSuite.BtnLargeDoc,
	)

	panel.Add(toolbar, d.editorSuite.Editor, d.editorSuite.Info)
	return panel
}

func (d *demoApp) updateEditorInfo() {
	if d.editorSuite != nil {
		d.editorSuite.UpdateInfo()
	}
}

func (d *demoApp) buildVirtualTab() core.Component {
	d.virtualSuite = demokit.NewVirtualSuite(d.host, demokit.VirtualOptions{
		InitialCount:     d.flags.count,
		TableColumnWidth: 140,
		TableHeaders:     demokit.DefaultDesktopTableHeaders(),
		TableNames:       demokit.DefaultDesktopTableNames(),
		TreeModel:        demokit.DefaultDesktopTreeModel(d.icons),
		InitialExpanded:  []string{"root-widgets", "w-controls", "root-virtual", "root-editors", "root-platform"},
		ExpandKeys:       []string{"root-widgets", "w-controls", "w-layouts", "w-popups", "root-virtual", "root-editors", "root-platform"},
		StackOpts: demokit.StackModelOptions{
			Prefix:       "VirtualRow",
			BaseHeight:   44,
			LabelWidth:   160,
			LabelHeight:  36,
			DefaultValue: "Editable value 0123456789",
		},
		InitLogKey:    "virt.init_log",
		LogLinePrefix: "BUILD",
		BtnLogKey:     "virt.btn_log",
		BtnClearKey:   "virt.btn_clear",
	})
	d.vListModel = d.virtualSuite.ListModel
	d.vList = d.virtualSuite.List
	d.vTableModel = d.virtualSuite.TableModel
	d.vTable = d.virtualSuite.Table
	d.vTreeModel = d.virtualSuite.TreeModel
	d.vTree = d.virtualSuite.Tree
	d.vStackModel = d.virtualSuite.StackModel
	d.vStack = d.virtualSuite.Stack
	d.vStackScroll = d.virtualSuite.StackScroll
	d.outputPanel = d.virtualSuite.OutputPanel

	root := ui.NewStack(core.Vertical, 8)
	root.Padding = core.All(6)

	bar := ui.NewStack(core.Horizontal, 8)
	bar.UIState().SetFlexShrink(0)
	bar.UIState().SetMinimumSize(core.Vec2{Y: 38})
	bar.Add(
		d.virtualSuite.Btn1k,
		d.virtualSuite.Btn10k,
		d.virtualSuite.Btn50k,
		d.virtualSuite.BtnExpand,
		d.virtualSuite.BtnLog100,
	)

	upper := ui.NewStack(core.Horizontal, 8)
	upper.UIState().SetFlex(1)

	treeBox := ui.NewStack(core.Vertical, 4)
	treeBox.UIState().SetFlex(1)
	treeBox.Add(ui.NewLabelKey("virt.lbl_tree"), d.virtualSuite.Tree)

	listBox := ui.NewStack(core.Vertical, 4)
	listBox.UIState().SetFlex(1)
	listBox.Add(ui.NewLabelKey("virt.lbl_list"), d.virtualSuite.List)

	stackBox := ui.NewStack(core.Vertical, 4)
	stackBox.UIState().SetFlex(1)
	stackBox.Add(ui.NewLabelKey("virt.lbl_stack"), d.virtualSuite.StackScroll)

	upper.Add(treeBox, listBox, stackBox)

	lower := ui.NewStack(core.Horizontal, 8)
	lower.UIState().SetFlex(1)

	tableBox := ui.NewStack(core.Vertical, 4)
	tableBox.UIState().SetFlex(1)
	tableBox.Add(ui.NewLabelKey("virt.lbl_table"), d.virtualSuite.Table)

	outBox := ui.NewStack(core.Vertical, 4)
	outBox.UIState().SetFlex(1)
	outHeader := ui.NewStack(core.Horizontal, 6)
	outHeader.UIState().SetFlexShrink(0)
	outHeader.UIState().SetMinimumSize(core.Vec2{Y: 38})
	lblOut := ui.NewLabelKey("virt.lbl_output")
	lblOut.UIState().SetFlex(1)
	outHeader.Add(lblOut, d.virtualSuite.BtnClearOut)
	outBox.Add(outHeader, d.virtualSuite.OutputPanel)

	lower.Add(tableBox, outBox)

	d.virtualSplit = ui.NewSplitPane(core.Vertical, upper, lower)
	d.virtualSplit.Ratio = 0.52
	d.virtualSplit.UIState().SetFlex(1)

	root.Add(bar, d.virtualSplit)
	return root
}

func (d *demoApp) resizeVirtualModels(count int) {
	if d.virtualSuite != nil {
		d.virtualSuite.Resize(count)
	}
}
