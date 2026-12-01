package widgets

import (
	"strings"
	"testing"

	"github.com/banditmoscow1337/nativeforms/editor"

	"github.com/banditmoscow1337/nativeforms/core"
)

func TestCodeEditorDistantJumpKeepsPreparedLexerState(t *testing.T) {
	doc, err := editor.NewDocument(strings.Repeat("var x = 42\n", 100000))
	if err != nil {
		t.Fatal(err)
	}
	e := NewCodeEditor(doc)
	if len(e.lexStates) != doc.LineCount()+1 {
		t.Fatalf("prepared %d states for %d lines", len(e.lexStates), doc.LineCount())
	}
	manager := core.New()
	manager.SetRoot(e)
	manager.BeginFrame(800, 600, 0)
	e.ScrollToLine(90000)
	manager.BeginFrame(800, 600, 0)
	if len(e.lexStates) != doc.LineCount()+1 {
		t.Fatal("distant jump rebuilt lexer state")
	}
	if e.goStateAt(90000) != LexStateNormal {
		t.Fatal("unexpected lexer state")
	}
}

type tripleQuoteTestLexer struct{}

func (tripleQuoteTestLexer) AdvanceState(line string, state LexState) LexState {
	for i := 0; i+2 < len(line); i++ {
		if line[i] == '"' && line[i+1] == '"' && line[i+2] == '"' {
			if state == LexStateNormal {
				state = LexStateBlockComment
			} else {
				state = LexStateNormal
			}
			i += 2
		}
	}
	return state
}

func (tripleQuoteTestLexer) LexLine(line string, state LexState, dst []StyledRange) ([]StyledRange, LexState) {
	next := (tripleQuoteTestLexer{}).AdvanceState(line, state)
	if state != LexStateNormal {
		dst = append(dst, StyledRange{Start: 0, End: len(line), Style: CodeString})
	}
	return dst, next
}

func TestCodeEditorStyleCacheInvalidatesOnSameLengthSemanticUpdateAndCustomLexer(t *testing.T) {
	doc, err := editor.NewDocument("alpha beta\n")
	if err != nil {
		t.Fatal(err)
	}
	ed := NewCodeEditor(doc)
	defer ed.Close()

	ver := doc.Version()
	legend := []string{"variable", "keyword"}
	if err := ed.SetSemanticTokens(ver, legend, []uint32{0, 0, 5, 0, 0}); err != nil {
		t.Fatal(err)
	}
	_, firstStyles := ed.cachedLayoutAndStyles("alpha beta", 0, 0, 10)
	if len(firstStyles) == 0 || firstStyles[0] != CodeVariable {
		t.Fatalf("initial semantic style = %v, want CodeVariable", firstStyles)
	}
	// Same token count (1), different token kind (keyword instead of variable).
	if err := ed.SetSemanticTokens(ver, legend, []uint32{0, 0, 5, 1, 0}); err != nil {
		t.Fatal(err)
	}
	_, updatedStyles := ed.cachedLayoutAndStyles("alpha beta", 0, 0, 10)
	if len(updatedStyles) == 0 || updatedStyles[0] != CodeKeyword {
		t.Fatalf("stale semantic style after same-length update: got %v, want CodeKeyword", updatedStyles[0])
	}

	// Custom lexer with non-Go multiline tokens must not be skipped by usesFastNormalState.
	pyDoc, err := editor.NewDocument("\"\"\"\ninside\n\"\"\"\n")
	if err != nil {
		t.Fatal(err)
	}
	pyEd := NewCodeEditor(pyDoc)
	defer pyEd.Close()
	pyEd.SetLexer(tripleQuoteTestLexer{})
	if pyEd.usesFastNormalState() {
		t.Fatal("custom SyntaxLexer must not use Go-specific fast normal state")
	}
	if got := pyEd.goStateAt(1); got != LexStateBlockComment {
		t.Fatalf("custom multiline lexer state at line 1 = %v, want %v", got, LexStateBlockComment)
	}
}
