package mobile

import (
	"fmt"
	"strings"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/editor"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildEditorTab() core.Component {
	topPane := ui.NewStack(core.Vertical, 6)
	topPane.Padding = core.All(6)

	// Two compact action rows so all buttons are comfortably >=44dp on phone screens.
	row1 := ui.NewStack(core.Horizontal, 6)
	row1.UIState().SetFlexShrink(0)
	row1.Add(
		newFlexButtonKey("ed.btn_undo", func() {
			d.codeEditor.Handle(core.Event{Type: core.KeyDown, Key: core.KeyZ, Mods: core.ModControl})
			d.updateEditorInfo()
		}),
		newFlexButtonKey("ed.btn_redo", func() {
			d.codeEditor.Handle(core.Event{Type: core.KeyDown, Key: core.KeyY, Mods: core.ModControl})
			d.updateEditorInfo()
		}),
		newFlexButtonKey("ed.btn_ctx", func() {
			d.manager.Focus(d.codeEditor)
			caret := d.codeEditor.CaretRect()
			d.codeEditor.OpenContextMenu(caret.X, caret.Y+caret.H)
		}),
		newFlexButtonKey("ed.btn_gotodef", func() {
			if !d.codeEditor.GoToDefinition() {
				if idx := strings.Index(d.codeDoc.Text(), "ComputeScore(128"); idx >= 0 {
					d.codeEditor.SetSelection(idx, idx)
					d.codeEditor.GoToDefinition()
				}
			}
			d.updateEditorInfo()
		}),
	)

	row2 := ui.NewStack(core.Horizontal, 6)
	row2.UIState().SetFlexShrink(0)
	row2.Add(
		newFlexButtonKey("ed.btn_compl", func() {
			d.manager.Focus(d.codeEditor)
			d.showEditorCompletions()
		}),
		newFlexButtonKey("ed.btn_bp", func() {
			cur := d.codeEditor.Breakpoint(16)
			d.codeEditor.SetBreakpoint(16, !cur)
			d.updateEditorInfo()
		}),
		newFlexButtonKey("ed.btn_tokens", func() {
			d.applySampleSemanticTokens()
		}),
		newFlexButtonKey("ed.btn_5k", func() {
			var b strings.Builder
			b.WriteString(sampleGoSource)
			for i := 0; i < 5000; i++ {
				fmt.Fprintf(&b, "func generatedHelper_%04d(x int) int { return x + %d } // line %d\n", i, i*3, i+30)
			}
			doc, err := editor.NewDocument(b.String())
			if err == nil {
				d.codeDoc = doc
				d.codeEditor.SetDocument(doc)
				d.codeEditor.SetBreakpoint(2, true)
				d.codeEditor.ScrollToLine(2500)
				d.updateEditorInfo()
				d.logf("Loaded %d lines (%d bytes)", doc.LineCount(), doc.Len())
			}
		}),
	)

	doc, _ := editor.NewDocument(sampleGoSource)
	d.codeDoc = doc
	d.codeEditor = ui.NewCodeEditor(doc)
	d.codeEditor.UIState().SetFlex(1)
	d.codeEditor.SetBreakpoint(7, true)
	d.codeEditor.SetBreakpoint(16, true)
	d.codeEditor.Palette = darkSyntaxPalette()
	d.codeEditor.OnChange = func(_ editor.Change) {
		if !d.stressRunning.Load() {
			d.updateEditorInfo()
		}
	}
	d.codeEditor.OnBreakpointChange = func(line int, enabled bool) {
		d.updateEditorInfo()
		d.logf("Breakpoint L%d: %v", line+1, enabled)
	}
	d.codeEditor.OnGoToDefinition = func(symbol string, _ int) {
		if defOffset, ok := d.codeEditor.FindDefinitionOffset(symbol); ok {
			d.codeEditor.SetSelection(defOffset, defOffset+len(symbol))
			pos, _ := d.codeDoc.UTF16Position(defOffset)
			d.updateEditorInfo()
			d.manager.Notifyf("Definition %s -> L%d", symbol, pos.Line+1)
			d.logf("GoToDef %q -> L%d:C%d", symbol, pos.Line+1, pos.Character+1)
		} else {
			d.logf("Definition for %q not found", symbol)
		}
	}

	d.editorInfo = ui.NewLabel("")
	d.editorInfo.Ellipsis = true
	d.editorInfo.UIState().SetFlexShrink(0)

	topPane.Add(row1, row2, d.codeEditor, d.editorInfo)

	// Bottom pane: OutputPanel inside SplitPane so SplitPane is also directly testable!
	outPane := ui.NewStack(core.Vertical, 6)
	outPane.Padding = core.All(6)

	outHeader := ui.NewStack(core.Horizontal, 6)
	outHeader.Align = core.AlignCenter
	outHeader.UIState().SetFlexShrink(0)
	lblOut := ui.NewLabelKey("ed.lbl_output")
	lblOut.Ellipsis = true
	lblOut.UIState().SetFlex(1)
	btnLog100 := ui.NewCompactButton("", func() {
		var chunk strings.Builder
		for i := 0; i < 100; i++ {
			fmt.Fprintf(&chunk, "[LOG %04d] Frame batch OK (%.2fms)\n", i, 0.4+float64(i%9)*0.15)
		}
		d.outputPanel.AppendText(chunk.String())
	})
	btnLog100.SetTextKey("ed.btn_log")
	btnClearOut := ui.NewCompactButton("", func() {
		d.outputPanel.Clear()
	})
	btnClearOut.SetTextKey("ed.btn_clear")
	outHeader.Add(lblOut, btnLog100, btnClearOut)

	d.outputPanel = ui.NewOutputPanel()
	d.outputPanel.SetMaxLines(500)
	d.outputPanel.UIState().SetFlex(1)
	d.outputPanel.AppendText(d.tr("ed.init_log"))
	outPane.Add(outHeader, d.outputPanel)

	d.editorSplit = ui.NewSplitPane(core.Vertical, topPane, outPane)
	d.editorSplit.Ratio = 0.65
	d.editorSplit.UIState().SetFlex(1)
	return d.editorSplit
}

func (d *demoApp) updateEditorInfo() {
	if d.codeEditor == nil || d.editorInfo == nil {
		return
	}
	first, last := d.codeEditor.VisibleLines()
	bps := d.codeEditor.BreakpointLines()
	pos, _ := d.codeDoc.UTF16Position(d.codeEditor.Caret)
	sym, _, _ := d.codeEditor.SymbolAtCaret()
	if sym == "" {
		sym = "-"
	}
	d.editorInfo.SetText(d.trf(
		"ed.info_fmt",
		d.codeDoc.Version(), d.codeDoc.LineCount(),
		pos.Line+1, pos.Character+1, sym, first, last, bps,
	))
}

func (d *demoApp) showEditorCompletions() {
	insertSnippet := func(snippet string) {
		at := d.codeEditor.Caret
		d.codeEditor.ReplaceTextRange(at, at, snippet)
		d.updateEditorInfo()
	}
	items := []core.MenuItem{
		{ID: "fmt", Label: "fmt.Println(\"android\")", Icon: d.icons[0], Action: func() { insertSnippet("fmt.Println(\"android\")") }},
		{ID: "for", Label: "for i := 0; i < n; i++ { ... }", Icon: d.icons[1], Action: func() { insertSnippet("for i := 0; i < n; i++ {\n\t\n}") }},
		{ID: "err", Label: "if err != nil { return err }", Icon: d.icons[2], Action: func() { insertSnippet("if err != nil {\n\treturn err\n}") }},
		{ID: "disabled", Label: "Disabled item", Icon: d.icons[3], Disabled: true},
	}
	d.codeEditor.ShowCompletions(items)
}

func (d *demoApp) applySampleSemanticTokens() {
	ver := d.codeDoc.Version()
	legend := []string{"namespace", "struct", "function", "variable"}
	data := []uint32{0, 8, 8, 0, 0}
	if err := d.codeEditor.SetSemanticTokens(ver, legend, data); err != nil {
		d.logf("SetSemanticTokens err: %v", err)
		return
	}
	_ = d.codeEditor.SetStyleRanges(ver, []ui.StyledRange{
		{Start: 0, End: 7, Style: ui.CodeKeyword},
	})
	d.logf("Applied SemanticTokens + StyleRanges (v%d)", ver)
}
