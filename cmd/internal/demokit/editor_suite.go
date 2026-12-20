package demokit

import (
	"fmt"
	"strings"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/editor"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

// EditorSuite owns the shared CodeEditor, Document, status info label, and
// action buttons used by both desktop and mobile demos. Container layout
// (single toolbar vs two compact rows + SplitPane) stays in each demo shell.
type EditorSuite struct {
	Host *Host

	Doc    *editor.Document
	Editor *ui.CodeEditor
	Info   *ui.Label

	BtnUndo     *ui.Button
	BtnRedo     *ui.Button
	BtnCtx      *ui.Button
	BtnGoToDef  *ui.Button
	BtnCompl    *ui.Button
	BtnBP       *ui.Button
	BtnTokens   *ui.Button
	BtnDiag     *ui.Button
	BtnLargeDoc *ui.Button

	sourceTag string
}

// NewEditorSuite builds and wires a complete CodeEditor suite bound to host.
func NewEditorSuite(h *Host) *EditorSuite {
	tag := "benchmark"
	if h.Compact {
		tag = "android-benchmark"
	}
	doc, _ := editor.NewDocument(SampleGoSource(tag))
	ed := ui.NewCodeEditor(doc)
	ed.UIState().SetFlex(1)
	ed.SetBreakpoint(7, true)
	ed.SetBreakpoint(16, true)
	ed.Palette = DarkSyntaxPalette()

	info := ui.NewLabel("")
	info.Ellipsis = true
	info.UIState().SetFlexShrink(0)
	if !h.Compact {
		info.UIState().SetMinimumSize(core.Vec2{Y: 24})
		info.UIState().SetPreferredSize(core.Vec2{X: 360, Y: 24})
	}

	s := &EditorSuite{
		Host:      h,
		Doc:       doc,
		Editor:    ed,
		Info:      info,
		sourceTag: tag,
	}

	s.ApplySampleDiagnostics()

	ed.OnChange = func(_ editor.Change) {
		if !h.StressRunning() {
			s.UpdateInfo()
		}
	}
	ed.OnBreakpointChange = func(line int, enabled bool) {
		s.UpdateInfo()
		if h.Compact {
			h.Log("Breakpoint L%d: %v", line+1, enabled)
		} else {
			h.Log("Breakpoint at line %d: %v", line+1, enabled)
		}
	}
	ed.OnGoToDefinition = func(symbol string, _ int) {
		if defOffset, ok := ed.FindDefinitionOffset(symbol); ok {
			ed.SetSelection(defOffset, defOffset+len(symbol))
			pos, _ := s.Doc.UTF16Position(defOffset)
			s.UpdateInfo()
			if h.Compact {
				if h.Manager != nil {
					h.Manager.Notifyf("Definition %s -> L%d", symbol, pos.Line+1)
				}
				h.Log("GoToDef %q -> L%d:C%d", symbol, pos.Line+1, pos.Character+1)
			} else {
				h.Log("Go to Definition: %q -> L%d:C%d (offset %d)", symbol, pos.Line+1, pos.Character+1, defOffset)
				if h.Manager != nil {
					h.Manager.Notifyf("Jumped to definition %s (line %d)", symbol, pos.Line+1)
				}
			}
		} else {
			if h.Compact {
				h.Log("Definition for %q not found", symbol)
			} else {
				h.Log("Definition for %q not found in current document", symbol)
			}
		}
	}

	makeBtnKey := func(key string, fn func()) *ui.Button {
		if h.Compact {
			return NewFlexButtonKey(key, true, fn)
		}
		return ui.NewButtonKey(key, fn)
	}
	makeBtn := func(label string, fn func()) *ui.Button {
		if h.Compact {
			return NewFlexButton(label, true, fn)
		}
		return ui.NewButton(label, fn)
	}

	s.BtnUndo = makeBtnKey("ed.btn_undo", s.Undo)
	s.BtnRedo = makeBtnKey("ed.btn_redo", s.Redo)
	s.BtnCtx = makeBtnKey("ed.btn_ctx", s.OpenContextMenu)
	s.BtnGoToDef = makeBtnKey("ed.btn_gotodef", s.GoToDefinition)
	s.BtnCompl = makeBtnKey("ed.btn_compl", func() {
		s.focusEditor()
		s.ShowCompletions()
	})
	s.BtnBP = makeBtnKey("ed.btn_bp", func() {
		s.ToggleBreakpoint(16)
	})
	s.BtnTokens = makeBtnKey("ed.btn_tokens", s.ApplySampleSemanticTokens)
	diagLabel := "Diag / DebugLine"
	if h.Compact {
		diagLabel = "Diag"
	}
	s.BtnDiag = makeBtn(diagLabel, s.ToggleDiagnostics)
	s.BtnLargeDoc = makeBtnKey("ed.btn_5k", s.Load5kLines)

	return s
}

func (s *EditorSuite) focusEditor() {
	if s.Host.Manager == nil || s.Editor == nil {
		return
	}
	if s.Host.Compact {
		s.Host.Manager.Focus(s.Editor)
	} else {
		s.Host.Manager.PerformAccessibilityAction(s.Editor.UIState().AccessibilityID(), core.AccessibilityFocus, "")
	}
}

// Undo triggers Ctrl+Z on the editor and refreshes Info.
func (s *EditorSuite) Undo() {
	s.Editor.Handle(core.Event{Type: core.KeyDown, Key: core.KeyZ, Mods: core.ModControl})
	s.UpdateInfo()
}

// Redo triggers Ctrl+Y on the editor and refreshes Info.
func (s *EditorSuite) Redo() {
	s.Editor.Handle(core.Event{Type: core.KeyDown, Key: core.KeyY, Mods: core.ModControl})
	s.UpdateInfo()
}

// OpenContextMenu focuses the editor and opens its context menu at the caret.
func (s *EditorSuite) OpenContextMenu() {
	s.focusEditor()
	caret := s.Editor.CaretRect()
	s.Editor.OpenContextMenu(caret.X, caret.Y+caret.H)
}

// GoToDefinition jumps to the symbol at caret, falling back to ComputeScore(128).
func (s *EditorSuite) GoToDefinition() {
	if !s.Editor.GoToDefinition() {
		if idx := strings.Index(s.Doc.Text(), "ComputeScore(128"); idx >= 0 {
			s.Editor.SetSelection(idx, idx)
			s.Editor.GoToDefinition()
		}
	}
	s.UpdateInfo()
}

// ToggleBreakpoint flips the breakpoint state on the given 0-based line.
func (s *EditorSuite) ToggleBreakpoint(line int) {
	cur := s.Editor.Breakpoint(line)
	s.Editor.SetBreakpoint(line, !cur)
	s.UpdateInfo()
}

// UpdateInfo refreshes the status label with version, line count, caret, symbol, and breakpoints.
func (s *EditorSuite) UpdateInfo() {
	if s.Editor == nil || s.Info == nil || s.Doc == nil {
		return
	}
	first, last := s.Editor.VisibleLines()
	bps := s.Editor.BreakpointLines()
	pos, _ := s.Doc.UTF16Position(s.Editor.Caret)
	sym, _, _ := s.Editor.SymbolAtCaret()
	if sym == "" {
		sym = "-"
	}
	s.Info.SetText(s.Host.Trf(
		"ed.info_fmt",
		s.Doc.Version(), s.Doc.LineCount(),
		pos.Line+1, pos.Character+1, sym, first, last, bps,
	))
}

// ShowCompletions opens a sample completion popup at the current caret position.
func (s *EditorSuite) ShowCompletions() {
	insertSnippet := func(snippet string) {
		at := s.Editor.Caret
		s.Editor.ReplaceTextRange(at, at, snippet)
		s.UpdateInfo()
	}
	iconAt := func(i int) *core.ImageResource {
		if i < len(s.Host.Icons) {
			return s.Host.Icons[i]
		}
		return nil
	}
	var items []core.MenuItem
	if s.Host.Compact {
		items = []core.MenuItem{
			{ID: "fmt", Label: "fmt.Println(\"android\")", Icon: iconAt(0), Action: func() { insertSnippet("fmt.Println(\"android\")") }},
			{ID: "for", Label: "for i := 0; i < n; i++ { ... }", Icon: iconAt(1), Action: func() { insertSnippet("for i := 0; i < n; i++ {\n\t\n}") }},
			{ID: "err", Label: "if err != nil { return err }", Icon: iconAt(2), Action: func() { insertSnippet("if err != nil {\n\treturn err\n}") }},
			{ID: "disabled", Label: "Disabled item", Icon: iconAt(3), Disabled: true},
		}
	} else {
		items = []core.MenuItem{
			{ID: "fmt", Label: "fmt.Println(\"debug metric\")", Icon: iconAt(0), Action: func() { insertSnippet("fmt.Println(\"debug metric\")") }},
			{ID: "for", Label: "for i := 0; i < count; i++ { ... }", Icon: iconAt(1), Action: func() { insertSnippet("for i := 0; i < count; i++ {\n\t\n}") }},
			{ID: "err", Label: "if err != nil { return err }", Icon: iconAt(2), Action: func() { insertSnippet("if err != nil {\n\treturn err\n}") }},
			{ID: "disabled", LabelKey: "ed.compl_disabled", Icon: iconAt(3), Disabled: true},
		}
	}
	s.Editor.ShowCompletions(items)
}

// ApplySampleDiagnostics sets two sample diagnostics and debug line L17.
func (s *EditorSuite) ApplySampleDiagnostics() {
	s.Editor.SetDiagnostics([]ui.CodeDiagnostic{
		{Line: 18, Column: 1, EndLine: 18, EndColumn: 20, Severity: 2, Message: "sample warning: items <= 0 guard", Source: "demo-vet"},
		{Line: 23, Column: 2, EndLine: 23, EndColumn: 24, Severity: 1, Message: "sample error lens marker", Source: "demo-check"},
	})
	s.Editor.SetDebugLine(16)
	s.Host.Log("Applied CodeEditor diagnostics (2) and debug line L17")
}

// ToggleDiagnostics applies sample diagnostics if none are active, or clears them.
func (s *EditorSuite) ToggleDiagnostics() {
	if len(s.Editor.Diagnostics()) == 0 {
		s.ApplySampleDiagnostics()
	} else {
		s.Editor.SetDiagnostics(nil)
		s.Editor.SetDebugLine(-1)
		s.Host.Log("Cleared CodeEditor diagnostics and debug line")
	}
}

// ApplySampleSemanticTokens applies sample semantic tokens and style ranges to the current document version.
func (s *EditorSuite) ApplySampleSemanticTokens() {
	ver := s.Doc.Version()
	legend := []string{"namespace", "struct", "function", "variable"}
	data := []uint32{0, 8, 8, 0, 0}
	if err := s.Editor.SetSemanticTokens(ver, legend, data); err != nil {
		if s.Host.Compact {
			s.Host.Log("SetSemanticTokens err: %v", err)
		} else {
			s.Host.Log("SetSemanticTokens error: %v", err)
		}
		return
	}
	_ = s.Editor.SetStyleRanges(ver, []ui.StyledRange{
		{Start: 0, End: 7, Style: ui.CodeKeyword},
	})
	if s.Host.Compact {
		s.Host.Log("Applied SemanticTokens + StyleRanges (v%d)", ver)
	} else {
		s.Host.Log("Applied SetSemanticTokens and SetStyleRanges for document v%d", ver)
	}
}

// Load5kLines generates a 5000+ line Go document, binds it to the editor, and scrolls to line 2500.
func (s *EditorSuite) Load5kLines() {
	var b strings.Builder
	b.WriteString(SampleGoSource(s.sourceTag))
	for i := 0; i < 5000; i++ {
		fmt.Fprintf(&b, "func generatedHelper_%04d(x int) int { return x + %d } // line %d\n", i, i*3, i+30)
	}
	doc, err := editor.NewDocument(b.String())
	if err == nil {
		s.Doc = doc
		s.Editor.SetDocument(doc)
		s.Editor.SetBreakpoint(2, true)
		s.Editor.ScrollToLine(2500)
		s.UpdateInfo()
		if s.Host.Compact {
			s.Host.Log("Loaded %d lines (%d bytes)", doc.LineCount(), doc.Len())
		} else {
			s.Host.Log("Loaded document with %d lines (%d bytes)", doc.LineCount(), doc.Len())
		}
	}
}
