package widgets

import (
	"fmt"
	"strings"
	"testing"

	"github.com/banditmoscow1337/nativeforms/editor"

	"github.com/banditmoscow1337/nativeforms/core"
)

func TestCodeEditorPoolNeverOverwritesLiveEditorsAndRecyclesOnClose(t *testing.T) {
	const count = 48
	editors := make([]*CodeEditor, count)
	seen := make(map[*CodeEditor]bool, count)
	for i := 0; i < count; i++ {
		doc, err := editor.NewDocument(fmt.Sprintf("package tab%d\n", i))
		if err != nil {
			t.Fatal(err)
		}
		ed := NewCodeEditor(doc)
		if seen[ed] {
			t.Fatalf("NewCodeEditor overwrote live editor at index %d", i)
		}
		seen[ed] = true
		editors[i] = ed
	}
	for i, ed := range editors {
		want := fmt.Sprintf("package tab%d\n", i)
		if got := ed.Text(); got != want {
			t.Fatalf("editor %d corrupted: got %q, want %q", i, got, want)
		}
	}
	for _, ed := range editors {
		ed.Close()
	}
	fresh := NewCodeEditor(nil)
	if seen[fresh] {
		t.Fatal("expected NewCodeEditor to allocate an independent instance rather than aliasing a closed pointer")
	}
	fresh.Close()
}

func TestTextFieldSmallAndLargePoolsNeverOverwriteLiveFields(t *testing.T) {
	const count = 80
	largePrefix := strings.Repeat("0123456789abcdef", 300) // 4800 bytes > 4096
	smallFields := make([]*TextField, count)
	largeFields := make([]*TextField, count)
	seenSmall := make(map[*TextField]bool, count)
	seenLarge := make(map[*TextField]bool, count)

	for i := 0; i < count; i++ {
		sf := NewTextField(fmt.Sprintf("small-%d", i), nil)
		if seenSmall[sf] {
			t.Fatalf("duplicate small TextField pointer at %d", i)
		}
		seenSmall[sf] = true
		smallFields[i] = sf

		lf := NewTextArea(fmt.Sprintf("%s-%d", largePrefix, i), nil)
		if seenLarge[lf] {
			t.Fatalf("duplicate large TextArea pointer at %d", i)
		}
		seenLarge[lf] = true
		largeFields[i] = lf
	}

	for i := 0; i < count; i++ {
		if got, want := smallFields[i].Text, fmt.Sprintf("small-%d", i); got != want {
			t.Fatalf("small field %d corrupted: got %q, want %q", i, got, want)
		}
		wantSuffix := fmt.Sprintf("-%d", i)
		if !strings.HasSuffix(largeFields[i].Text, wantSuffix) {
			t.Fatalf("large field %d corrupted: missing suffix %q", i, wantSuffix)
		}
	}

	for i := 0; i < count; i++ {
		smallFields[i].Close()
		largeFields[i].Close()
	}
}

func TestManagerPoolNeverOverwritesActiveManagersAndRecyclesOnClose(t *testing.T) {
	const count = 80
	managers := make([]*core.Manager, count)
	seen := make(map[*core.Manager]bool, count)
	for i := 0; i < count; i++ {
		m := core.New()
		m.SetRoot(NewLabel(fmt.Sprintf("mgr-%d", i)))
		m.BeginFrame(200, 100, 0)
		if seen[m] {
			t.Fatalf("New() overwrote active Manager at index %d", i)
		}
		seen[m] = true
		managers[i] = m
	}
	for i, m := range managers {
		lbl, ok := m.Root().(*Label)
		if !ok || lbl.Text != fmt.Sprintf("mgr-%d", i) {
			t.Fatalf("manager %d root corrupted: %+v", i, m.Root())
		}
	}
	for _, m := range managers {
		m.Close()
	}
	fresh := core.New()
	if seen[fresh] {
		t.Fatal("expected New() to allocate an independent Manager rather than aliasing a closed pointer")
	}
	fresh.Close()
}

func TestReleaseComponentRecyclesNestedWidgetsInCompositeRow(t *testing.T) {
	row := NewStack(core.Horizontal, 8)
	lbl := NewLabel("Title")
	tf := NewTextField("Nested value", nil)
	row.Add(lbl, tf)

	if row.ChildCount() != 2 || row.ChildAt(0) != lbl || row.ChildAt(1) != tf || row.ChildAt(2) != nil {
		t.Fatal("ChildCount / ChildAt returned unexpected results")
	}

	// While mounted in row, tf.Close() is a no-op.
	called := false
	tf.OnChange = func(string) { called = true }
	tf.Close()
	if tf.UIState().Parent() != row || tf.OnChange == nil {
		t.Fatal("mounted TextField must not be cleared while parent != nil")
	}
	_ = called

	// ReleaseComponent on the detached root row recursively unbinds and clears tf.
	core.ReleaseComponent(row)
	if row.ChildCount() != 0 || tf.UIState().Parent() != nil || tf.UIState().Manager() != nil || tf.OnChange != nil {
		t.Fatal("ReleaseComponent did not detach and clear nested TextField inside Panel")
	}
}

func TestManagerNewNeverReclaimsLiveManagersPastPoolCapacity(t *testing.T) {
	const count = 160
	managers := make([]*core.Manager, count)
	fields := make([]*TextField, count)
	seen := make(map[*core.Manager]bool, count)

	for i := 0; i < count; i++ {
		m := core.New()
		if seen[m] {
			t.Fatalf("New() reclaimed live Manager pointer at index %d", i)
		}
		seen[m] = true

		tf := NewTextField(fmt.Sprintf("live-%d", i), nil)
		m.SetRoot(tf)
		m.BeginFrame(200, 100, 0)

		managers[i] = m
		fields[i] = tf
	}

	for i, m := range managers {
		root, ok := m.Root().(*TextField)
		if !ok || root != fields[i] {
			t.Fatalf("manager %d root was detached or overwritten: got %T (%p), want %p", i, m.Root(), root, fields[i])
		}
		if got, want := root.Text, fmt.Sprintf("live-%d", i); got != want {
			t.Fatalf("manager %d root text corrupted: got %q, want %q", i, got, want)
		}
		if root.UIState().Manager() != m {
			t.Fatalf("manager %d root owner mismatch", i)
		}
	}

	for _, m := range managers {
		m.Close()
	}
}

func TestManagerSetRootPreservesPreviousRootWidgets(t *testing.T) {
	m := core.New()
	defer m.Close()

	tf := NewTextField("keep-me", nil)
	m.SetRoot(tf)
	m.BeginFrame(200, 100, 0)

	m.SetRoot(NewLabel("other-screen"))
	otherField := NewTextField("unrelated", nil)
	defer otherField.Close()
	if otherField == tf {
		t.Fatal("NewTextField reused detached TextField still owned by caller")
	}
	if tf.Text != "keep-me" {
		t.Fatalf("detached TextField corrupted: got %q, want %q", tf.Text, "keep-me")
	}
	m.SetRoot(tf)
	if m.Root() != tf || tf.UIState().Manager() != m {
		t.Fatal("failed to re-mount preserved TextField")
	}

	doc, err := editor.NewDocument("package keep\n")
	if err != nil {
		t.Fatal(err)
	}
	ed := NewCodeEditor(doc)
	m.SetRoot(ed)
	m.BeginFrame(200, 100, 0)

	m.SetRoot(NewLabel("another-screen"))
	otherEd := NewCodeEditor(nil)
	defer otherEd.Close()
	if otherEd == ed {
		t.Fatal("NewCodeEditor reused detached CodeEditor still owned by caller")
	}
	if got := ed.Text(); got != "package keep\n" {
		t.Fatalf("detached CodeEditor corrupted: got %q, want %q", got, "package keep\n")
	}
	m.SetRoot(ed)
	if m.Root() != ed || ed.UIState().Manager() != m {
		t.Fatal("failed to re-mount preserved CodeEditor")
	}

	m.SetRoot(nil)
	tf.Close()
	ed.Close()
}
