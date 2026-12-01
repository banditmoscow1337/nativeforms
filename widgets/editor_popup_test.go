package widgets

import (
	"fmt"
	"strings"
	"testing"

	"github.com/banditmoscow1337/nativeforms/core"
)

func TestCodeEditorCompletionPopupKeepsFocus(t *testing.T) {
	editor := NewCodeEditor(codeTestDocument(t, "abc\ndef"))
	manager := core.New()
	manager.SetInteractive(true)
	manager.SetRoot(editor)
	manager.BeginFrame(420, 600, 0)
	manager.SetFocus(editor)
	if !editor.SetSelection(2, 2) {
		t.Fatal("could not position the caret")
	}
	chosen := -1
	items := make([]core.MenuItem, 12)
	for i := range items {
		index := i
		items[i] = core.MenuItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("candidate %d", i), Action: func() { chosen = index }}
	}
	id := editor.ShowCompletions(items)
	if id == 0 || manager.Focused() != editor || !manager.TextInputFocused() {
		t.Fatal("completion popup stole text input focus")
	}
	manager.BeginFrame(420, 600, 0)
	menu, ok := manager.PopupContent(0).(*core.Menu)
	if !ok || menu.Bounds().X != editor.CaretRect().X {
		t.Fatal("completion menu did not open at the caret")
	}
	for i := 0; i < 9; i++ {
		if !manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyDownArrow}) {
			t.Fatal("completion navigation was not handled")
		}
	}
	if menu.ActiveIndex() != 9 || menu.FirstVisible() != 2 || editor.Caret != 2 {
		t.Fatalf("navigation moved the editor or hid the active item: active=%d first=%d caret=%d", menu.ActiveIndex(), menu.FirstVisible(), editor.Caret)
	}
	manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyEnter})
	if chosen != 9 || manager.PopupCount() != 0 || manager.Focused() != editor {
		t.Fatalf("Enter did not accept the completion: chosen=%d popups=%d", chosen, manager.PopupCount())
	}
	editor.ShowCompletions(items)
	manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyEscape})
	if manager.PopupCount() != 0 || manager.Focused() != editor || chosen != 9 {
		t.Fatal("Escape did not dismiss the popup without changing focus")
	}
	editor.ShowCompletions(items)
	manager.HandleEvent(core.Event{Type: core.CompositionStart})
	if manager.PopupCount() != 0 || !editor.TextInputComposing() || manager.Focused() != editor {
		t.Fatal("IME composition did not dismiss completions")
	}
}

func TestEditorPopupAnchorPointerAndFocusLifetime(t *testing.T) {
	editor := NewCodeEditor(codeTestDocument(t, "hello"))
	manager := core.New()
	manager.SetInteractive(true)
	manager.SetRoot(editor)
	manager.BeginFrame(400, 300, 0)
	manager.SetFocus(editor)
	anchor := core.Rect{X: 390, Y: 275, W: 1, H: 16}
	label := NewLabel("signature")
	id := manager.OpenUnfocusedPopup(label, core.PopupOptions{
		Owner: editor, Anchor: func() core.Rect { return anchor }, Passive: true,
	})
	if id == 0 || manager.Focused() != editor {
		t.Fatal("passive popup could not keep editor focus")
	}
	manager.BeginFrame(400, 300, 0)
	r := label.UIState().Bounds()
	if r.Y >= anchor.Y || r.X+r.W > 400 {
		t.Fatalf("popup did not fit above caret and inside viewport: %+v", r)
	}
	anchor = core.Rect{X: 30, Y: 20, W: 1, H: 16}
	manager.BeginFrame(400, 300, 0)
	r = label.UIState().Bounds()
	if r.X != 30 || r.Y != 36 {
		t.Fatalf("popup did not follow its anchor: %+v", r)
	}
	manager.HandleEvent(core.Event{Type: core.PointerDown, X: r.X + 2, Y: r.Y + 2, Button: core.MouseLeft})
	manager.HandleEvent(core.Event{Type: core.PointerUp, X: r.X + 2, Y: r.Y + 2, Button: core.MouseLeft})
	if manager.Focused() != editor || manager.PopupCount() != 1 {
		t.Fatal("passive popup blocked editor pointer input")
	}
	manager.SetFocus(nil)
	if manager.PopupCount() != 0 || manager.ClosePopup(id) {
		t.Fatal("popup survived its owner's loss of focus")
	}
}

func TestCodeEditorCompletionPointerSelection(t *testing.T) {
	editor := NewCodeEditor(codeTestDocument(t, "text"))
	manager := core.New()
	manager.SetInteractive(true)
	manager.SetRoot(editor)
	manager.BeginFrame(400, 300, 0)
	manager.SetFocus(editor)
	selected := ""
	editor.ShowCompletions([]core.MenuItem{
		{ID: "first", Label: "First", Action: func() { selected = "first" }},
		{ID: "second", Label: "Second", Action: func() { selected = "second" }},
	})
	manager.BeginFrame(400, 300, 0)
	menu := manager.PopupContent(0).(*core.Menu)
	x := menu.Bounds().X + 10
	y := menu.Bounds().Y + 4 + manager.Theme().ControlHeight + 5
	manager.HandleEvent(core.Event{Type: core.PointerMove, X: x, Y: y})
	manager.HandleEvent(core.Event{Type: core.PointerDown, X: x, Y: y, Button: core.MouseLeft})
	if manager.Focused() != editor {
		t.Fatal("clicking a completion stole editor focus")
	}
	manager.HandleEvent(core.Event{Type: core.PointerUp, X: x, Y: y, Button: core.MouseLeft})
	if selected != "second" || manager.PopupCount() != 0 || manager.Focused() != editor {
		t.Fatalf("pointer did not accept completion: selected=%q", selected)
	}
}

func TestScopedShortcutPriority(t *testing.T) {
	manager := core.New()
	manager.SetInteractive(true)
	panel := NewPanel(core.Overlay)
	editor := NewCodeEditor(codeTestDocument(t, "a"))
	panel.Add(editor)
	manager.SetRoot(panel)
	manager.BeginFrame(400, 300, 0)
	manager.SetFocus(editor)
	calls := []string{}
	app := manager.AddShortcut(core.Shortcut{Key: core.KeyF5, Action: func() { calls = append(calls, "app") }})
	parent := manager.AddShortcut(core.Shortcut{Key: core.KeyF5, Scope: panel, Action: func() { calls = append(calls, "panel") }})
	child := manager.AddShortcut(core.Shortcut{Key: core.KeyF5, Scope: editor, Action: func() { calls = append(calls, "editor") }})
	manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyF5})
	manager.RemoveShortcut(child)
	manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyF5})
	manager.RemoveShortcut(parent)
	manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyF5})
	if got := fmt.Sprint(calls); got != "[editor panel app]" {
		t.Fatalf("unexpected shortcut order: %s", got)
	}
	manager.RemoveShortcut(app)
	manager.AddShortcut(core.Shortcut{Key: core.KeySpace, Mods: core.ModControl, Scope: editor,
		Action: func() { calls = append(calls, "completion") }})
	manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeySpace, Mods: core.ModControl})
	if calls[len(calls)-1] != "completion" {
		t.Fatal("editor command did not receive its scoped shortcut")
	}
}

func TestCodeEditorContextMenuAndGoToDefinition(t *testing.T) {
	src := "package main\n\nfunc helper(x int) int {\n\treturn x + 1\n}\n\nfunc main() {\n\t_ = helper(42)\n}\n"
	ed := NewCodeEditor(codeTestDocument(t, src))
	mgr := core.New()
	mgr.SetInteractive(true)
	var clip string
	mgr.SetClipboardHandlers(
		func() (string, error) { return clip, nil },
		func(s string) error { clip = s; return nil },
	)
	mgr.SetRoot(ed)
	mgr.BeginFrame(600, 320, 0)

	callPos := strings.Index(src, "helper(42)")
	if !ed.SetSelection(callPos, callPos+len("helper")) {
		t.Fatal("failed to select identifier")
	}
	caret := ed.CaretRect()
	if !mgr.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseRight, X: caret.X, Y: caret.Y + 4}) {
		t.Fatal("right-click did not open CodeEditor context menu")
	}
	mgr.BeginFrame(600, 320, 0)
	if mgr.PopupCount() != 1 {
		t.Fatalf("expected 1 context menu popup, got %d", mgr.PopupCount())
	}
	menu, ok := mgr.PopupContent(0).(*core.Menu)
	if !ok {
		t.Fatal("popup content is not *Menu")
	}
	// Activate "Copy" from context menu
	foundCopy := false
	for i, item := range menu.Items {
		if item.ID == "copy" && !item.Disabled {
			menu.SetActiveIndex(i)
			foundCopy = menu.Activate()
			break
		}
	}
	if !foundCopy || clip != "helper" {
		t.Fatalf("Copy action failed: found=%v clip=%q", foundCopy, clip)
	}

	// Re-open context menu and trigger Go to Definition
	ed.SetSelection(callPos+2, callPos+2)
	if ed.OpenContextMenu(caret.X, caret.Y+4) == 0 {
		t.Fatal("OpenContextMenu failed")
	}
	menu = mgr.PopupContent(0).(*core.Menu)
	if menu.Items[0].ID != "goto_definition" || menu.Items[0].Disabled {
		t.Fatalf("expected enabled goto_definition item, got %+v", menu.Items[0])
	}
	menu.SetActiveIndex(0)
	menu.Activate()
	defPos := strings.Index(src, "helper(x int)")
	if ed.Anchor != defPos || ed.Caret != defPos+len("helper") {
		t.Fatalf("GoToDefinition did not select declaration: anchor=%d caret=%d want=%d..%d",
			ed.Anchor, ed.Caret, defPos, defPos+len("helper"))
	}
}

func TestTextFieldAndComponentContextMenu(t *testing.T) {
	mgr := core.New()
	mgr.SetInteractive(true)
	var clip string
	mgr.SetClipboardHandlers(
		func() (string, error) { return clip, nil },
		func(s string) error { clip = s; return nil },
	)
	field := NewTextField("hello world", nil)
	btn := NewButton("Action", nil)
	customTriggered := false
	btn.SetContextMenu([]core.MenuItem{
		{ID: "custom", Label: "Custom Action", Action: func() { customTriggered = true }},
	})
	stack := NewStack(core.Vertical, 8)
	stack.Add(field, btn)
	mgr.SetRoot(stack)
	mgr.BeginFrame(400, 200, 0)

	field.SelectTextRange(0, 5)
	fb := field.Bounds()
	if !mgr.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseRight, X: fb.X + 8, Y: fb.Y + 8}) || mgr.PopupCount() != 1 {
		t.Fatal("right-click on TextField did not open context menu")
	}
	menu := mgr.PopupContent(0).(*core.Menu)
	for i, item := range menu.Items {
		if item.ID == "copy" {
			menu.SetActiveIndex(i)
			menu.Activate()
			break
		}
	}
	if clip != "hello" {
		t.Fatalf("TextField context menu Copy failed: clip=%q", clip)
	}

	bb := btn.Bounds()
	if !mgr.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseRight, X: bb.X + 10, Y: bb.Y + 10}) || mgr.PopupCount() != 1 {
		t.Fatal("right-click on Button with SetContextMenu did not open menu")
	}
	menu = mgr.PopupContent(0).(*core.Menu)
	menu.SetActiveIndex(0)
	menu.Activate()
	if !customTriggered {
		t.Fatal("custom context menu item did not fire")
	}
}
