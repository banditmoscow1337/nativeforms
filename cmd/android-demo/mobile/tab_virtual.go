package mobile

import (
	"fmt"

	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildVirtualTab() core.Component {
	root := ui.NewStack(core.Vertical, 8)
	root.Padding = core.All(8)

	// Count controls (1k / 10k / 50k / Expand)
	bar := ui.NewStack(core.Horizontal, 6)
	bar.UIState().SetFlexShrink(0)
	bar.Add(
		newFlexButtonKey("virt.btn_1k", func() { d.resizeVirtualModels(1000) }),
		newFlexButtonKey("virt.btn_10k", func() { d.resizeVirtualModels(10000) }),
		newFlexButtonKey("virt.btn_50k", func() { d.resizeVirtualModels(50000) }),
		newFlexButtonKey("virt.btn_expand", func() {
			exp := !d.vTree.Expanded["w-controls"]
			for _, k := range []string{"root-widgets", "w-controls", "w-layouts", "w-creative", "root-virtual", "root-editors", "root-mobile"} {
				d.vTree.SetExpanded(k, exp)
			}
		}),
	)

	// VirtualList (default 10k)
	d.vListModel = newDemoListModel(10_000, d.icons)
	d.vList = ui.NewVirtualList(d.vListModel)
	d.vList.RowHeight = 48
	d.vList.UIState().SetFlex(1)
	d.vList.OnSelect = func(id string) {
		d.logf("VirtualList selected ID=%s", id)
	}
	d.vList.UIState().SetContextMenuBuilder(func(_, _ float32) []core.MenuItem {
		sel := d.vList.SelectedID
		return []core.MenuItem{
			{ID: "top", Label: "Scroll to Top", Action: func() { d.vList.ScrollTo(0) }},
			{ID: "bottom", Label: "Scroll to Bottom", Action: func() { d.vList.ScrollTo(max(0, d.vListModel.Len()-1)) }},
			{ID: "copy", Label: "Copy ID (" + nonEmpty(sel, "none") + ")", Disabled: sel == "", Action: func() {
				d.copyToClipboard(sel)
			}},
		}
	})

	// VirtualTable (5 columns, 2D touch scroll + sticky header)
	d.vTableModel = newDemoTableModel(10_000, d.icons)
	d.vTable = ui.NewVirtualTable(d.vTableModel)
	d.vTable.ColumnWidth = 128
	d.vTable.UIState().SetFlex(1)
	d.vTable.OnSelect = func(id string) {
		d.logf("VirtualTable selected %s", id)
	}

	// VirtualTree (full widget taxonomy)
	d.vTreeModel = newDemoTreeModel(d.icons)
	d.vTree = ui.NewVirtualTree(d.vTreeModel)
	d.vTree.UIState().SetFlex(1)
	for _, id := range []string{"root-widgets", "w-controls", "root-virtual", "root-editors", "root-mobile"} {
		d.vTree.SetExpanded(id, true)
	}
	d.vTree.OnSelect = func(id string) {
		d.logf("VirtualTree: %s", d.vTreeModel.Label(id))
	}

	// VirtualStack (recycled editable rows inside ScrollPanel)
	d.vStackModel = newDemoStackModel(10_000)
	d.vStack = ui.NewVirtualStack(d.vStackModel)
	d.vStackScroll = ui.NewScrollPanel(d.vStack)
	d.vStackScroll.UIState().SetFlex(1)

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
	d.vListModel.resize(count)
	d.vList.ModelChanged()
	d.vTableModel.resize(count)
	d.vTable.ModelChanged()
	d.vStackModel.resize(count, fmt.Sprintf("Row[%dk]", count/1000))
	d.vStack.ModelChanged()
	d.logf("Virtual models resized to %d items", count)
}
