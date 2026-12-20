package mobile

import (
	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) ensureVirtualSuite() {
	if d.virtualSuite != nil {
		return
	}
	d.virtualSuite = demokit.NewVirtualSuite(d.host, demokit.VirtualOptions{
		InitialCount:     10_000,
		ListRowHeight:    48,
		TableColumnWidth: 128,
		TableHeaders:     demokit.DefaultMobileTableHeaders(),
		TableNames:       demokit.DefaultMobileTableNames(),
		TreeModel:        demokit.DefaultMobileTreeModel(d.icons),
		InitialExpanded:  []string{"root-widgets", "w-controls", "root-virtual", "root-editors", "root-mobile"},
		ExpandKeys:       []string{"root-widgets", "w-controls", "w-layouts", "w-creative", "root-virtual", "root-editors", "root-mobile"},
		StackOpts: demokit.StackModelOptions{
			Prefix:       "Row",
			BaseHeight:   48,
			LabelWidth:   110,
			LabelHeight:  40,
			DefaultValue: "Editable 0123456789",
		},
		InitLogKey:    "ed.init_log",
		LogLinePrefix: "LOG",
		BtnLogKey:     "ed.btn_log",
		BtnClearKey:   "ed.btn_clear",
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
}

func (d *demoApp) buildVirtualTab() core.Component {
	d.ensureVirtualSuite()

	root := ui.NewStack(core.Vertical, 8)
	root.Padding = core.All(8)

	// Count controls (1k / 10k / 50k / Expand)
	bar := ui.NewStack(core.Horizontal, 6)
	bar.UIState().SetFlexShrink(0)
	bar.Add(
		d.virtualSuite.Btn1k,
		d.virtualSuite.Btn10k,
		d.virtualSuite.Btn50k,
		d.virtualSuite.BtnExpand,
	)

	// Mobile-friendly sub-view switcher so each virtual view gets full viewport height.
	d.vList.SetVisible(true)
	d.vTable.SetVisible(false)
	d.vTree.SetVisible(false)
	d.vStackScroll.SetVisible(false)

	d.virtualMode = ui.NewSegmentedControl([]ui.RadioOption{
		{ID: "list", LabelKey: "virt.seg_list"},
		{ID: "table", LabelKey: "virt.seg_table"},
		{ID: "tree", LabelKey: "virt.seg_tree"},
		{ID: "stack", LabelKey: "virt.seg_stack"},
	}, "list", func(id string) {
		d.selectVirtualSubView(id)
	})
	d.virtualMode.UIState().SetFlexShrink(0)

	host := ui.NewPanel(core.Overlay)
	host.UIState().SetFlex(1)
	for _, view := range []core.Component{d.vList, d.vTable, d.vTree, d.vStackScroll} {
		view.UIState().SetAnchor(core.AnchorFill)
		host.Add(view)
	}

	root.Add(bar, d.virtualMode, host)
	return root
}

func (d *demoApp) selectVirtualSubView(id string) {
	if d.vList != nil {
		d.vList.SetVisible(id == "list")
	}
	if d.vTable != nil {
		d.vTable.SetVisible(id == "table")
	}
	if d.vTree != nil {
		d.vTree.SetVisible(id == "tree")
	}
	if d.vStackScroll != nil {
		d.vStackScroll.SetVisible(id == "stack")
	}
	if d.virtualMode != nil && d.virtualMode.SelectedID != id {
		d.virtualMode.SetSelected(id)
	}
	d.manager.InvalidateLayout()
}

func (d *demoApp) resizeVirtualModels(count int) {
	if d.virtualSuite != nil {
		d.virtualSuite.Resize(count)
	}
}
