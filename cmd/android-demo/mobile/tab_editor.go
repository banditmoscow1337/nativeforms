package mobile

import (
	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildEditorTab() core.Component {
	d.ensureVirtualSuite()

	d.editorSuite = demokit.NewEditorSuite(d.host)
	d.codeEditor = d.editorSuite.Editor
	d.editorInfo = d.editorSuite.Info

	topPane := ui.NewStack(core.Vertical, 6)
	topPane.Padding = core.All(6)

	// Two compact action rows so all buttons are comfortably >=44dp on phone screens.
	row1 := ui.NewStack(core.Horizontal, 6)
	row1.UIState().SetFlexShrink(0)
	row1.Add(
		d.editorSuite.BtnUndo,
		d.editorSuite.BtnRedo,
		d.editorSuite.BtnCtx,
		d.editorSuite.BtnGoToDef,
	)

	row2 := ui.NewStack(core.Horizontal, 6)
	row2.UIState().SetFlexShrink(0)
	row2.Add(
		d.editorSuite.BtnCompl,
		d.editorSuite.BtnBP,
		d.editorSuite.BtnDiag,
		d.editorSuite.BtnTokens,
		d.editorSuite.BtnLargeDoc,
	)

	topPane.Add(row1, row2, d.editorSuite.Editor, d.editorSuite.Info)

	// Bottom pane: OutputPanel inside SplitPane so SplitPane is also directly testable!
	outPane := ui.NewStack(core.Vertical, 6)
	outPane.Padding = core.All(6)

	outHeader := ui.NewStack(core.Horizontal, 6)
	outHeader.Align = core.AlignCenter
	outHeader.UIState().SetFlexShrink(0)
	lblOut := ui.NewLabelKey("ed.lbl_output")
	lblOut.Ellipsis = true
	lblOut.UIState().SetFlex(1)
	outHeader.Add(lblOut, d.virtualSuite.BtnLog100, d.virtualSuite.BtnClearOut)

	outPane.Add(outHeader, d.virtualSuite.OutputPanel)

	d.editorSplit = ui.NewSplitPane(core.Vertical, topPane, outPane)
	d.editorSplit.Ratio = 0.65
	d.editorSplit.UIState().SetFlex(1)
	return d.editorSplit
}

func (d *demoApp) updateEditorInfo() {
	if d.editorSuite != nil {
		d.editorSuite.UpdateInfo()
	}
}
