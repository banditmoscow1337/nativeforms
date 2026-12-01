package widgets

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/banditmoscow1337/nativeforms/editor"

	"github.com/banditmoscow1337/nativeforms/core"
)

type mutablePanelTree struct {
	roots    []string
	children map[string][]string
}

func (m *mutablePanelTree) Roots() int                    { return len(m.roots) }
func (m *mutablePanelTree) Root(i int) string             { return m.roots[i] }
func (m *mutablePanelTree) Label(id string) string        { return id }
func (m *mutablePanelTree) Children(id string) int        { return len(m.children[id]) }
func (m *mutablePanelTree) Child(id string, i int) string { return m.children[id][i] }

func TestVirtualTreeModelChanged(t *testing.T) {
	model := &mutablePanelTree{roots: []string{"project"},
		children: map[string][]string{"project": {"a.go", "b.go"}}}
	tree := NewVirtualTree(model)
	tree.SetExpanded("project", true)
	tree.SetSelected("project")
	tree.Arrange(core.Rect{W: 200, H: 32})
	if len(tree.rows) != 3 {
		t.Fatalf("initial nodes: %v", tree.rows)
	}
	tree.Offset = 64
	model.children["project"] = []string{"c.go"}
	tree.ModelChanged()
	if len(tree.rows) != 2 || tree.rows[1].id != "c.go" || tree.Offset != 32 {
		t.Fatalf("changed nodes or offset: rows=%v, offset=%v", tree.rows, tree.Offset)
	}
	if !tree.Expanded["project"] || tree.SelectedID != "project" {
		t.Fatal("model update lost expansion or selection")
	}
	model.roots = nil
	tree.ModelChanged()
	if len(tree.rows) != 0 || tree.Offset != 0 {
		t.Fatalf("removed roots remained visible: rows=%v, offset=%v", tree.rows, tree.Offset)
	}
}

func TestOutputPanelStreamingAndScroll(t *testing.T) {
	panel := NewOutputPanel()
	panel.Arrange(core.Rect{W: 180, H: 64})
	panel.SetMaxLines(3)
	panel.AppendText("a\r")
	panel.AppendText("\nb\nc")
	if got := panel.Lines(); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("chunked lines: %q", got)
	}
	panel.AppendText("\nd\n")
	if got := panel.Lines(); !reflect.DeepEqual(got, []string{"b", "c", "d"}) {
		t.Fatalf("bounded lines: %q", got)
	}
	if panel.List.Offset != 32 || panel.List.Model.ID(0) != "1" {
		t.Fatalf("tail follow and stable IDs: offset=%v, first=%s", panel.List.Offset, panel.List.Model.ID(0))
	}
	panel.List.Offset = 0 // Reader scrolled back.
	panel.AppendText("e\n")
	if panel.List.Offset != 0 {
		t.Fatalf("append disturbed reader's scroll: %v", panel.List.Offset)
	}
	if got := panel.Lines(); !reflect.DeepEqual(got, []string{"c", "d", "e"}) {
		t.Fatalf("trimmed lines: %q", got)
	}
	panel.ScrollToEnd()
	if panel.List.Offset != 32 {
		t.Fatalf("explicit tail follow: %v", panel.List.Offset)
	}
	panel.Clear()
	if len(panel.Lines()) != 0 || panel.List.Offset != 0 {
		t.Fatal("clear retained rows or scroll")
	}
}

func TestTabsWorkspaceOperations(t *testing.T) {
	var changes []string
	tabs := NewTabs([]Tab{{ID: "a", Title: "a", Content: NewPanel()},
		{ID: "b", Title: "b", Content: NewPanel()}}, "a",
		func(id string) { changes = append(changes, id) })
	tabs.Arrange(core.Rect{W: 140, H: 100})
	if !tabs.SetDirty("a", true) || !tabs.Tabs[0].Dirty || tabs.SetDirty("a", true) {
		t.Fatal("dirty indicator did not update")
	}
	if !tabs.Open(Tab{ID: "c", Title: "c", Content: NewPanel()}) ||
		tabs.Open(Tab{ID: "c", Title: "duplicate"}) || tabs.SelectedID != "c" || tabs.Offset <= 0 {
		t.Fatal("opening a tab did not select and scroll to it")
	}
	if !tabs.Move("a", 2) || tabs.Tabs[2].ID != "a" || !tabs.Tabs[2].Dirty {
		t.Fatal("reorder lost tab identity or dirty state")
	}
	tabs.OnCloseRequest = func(id string) bool { return id != "c" }
	if tabs.Close("c") || tabs.SelectedID != "c" {
		t.Fatal("close guard was ignored")
	}
	tabs.OnCloseRequest = nil
	if !tabs.Close("c") || tabs.SelectedID != "a" {
		t.Fatalf("closing selected tab chose %q", tabs.SelectedID)
	}
	tabs.Close("a")
	tabs.Close("b")
	if tabs.SelectedID != "" || !reflect.DeepEqual(changes, []string{"c", "a", "b", ""}) {
		t.Fatalf("selection notifications after close: %q", changes)
	}
}

func TestTabsSwitchTransfersEditorFocus(t *testing.T) {
	first, second := NewTextField("one", nil), NewTextField("two", nil)
	tabs := NewTabs([]Tab{{ID: "one", Title: "one", Content: first},
		{ID: "two", Title: "two", Content: second}}, "one", nil)
	manager := core.New()
	manager.SetInteractive(true)
	manager.SetRoot(tabs)
	manager.BeginFrame(300, 200, 0)
	manager.SetFocus(first)
	tabs.Select("two")
	if manager.Focused() != second || first.Visible() || !second.Visible() {
		t.Fatal("selection left focus in a hidden editor")
	}
}

func TestOutputPanelSelectionAndHorizontalClamp(t *testing.T) {
	p := NewOutputPanel()
	p.Arrange(core.Rect{X: 0, Y: 0, W: 600, H: 300})
	p.AppendText("first line")
	p.AppendText("second line")

	p.SelectAll()
	if !p.HasSelection() {
		t.Fatalf("expected OutputPanel selection after SelectAll")
	}
	got := p.SelectedText()
	if got != "first line\nsecond line" {
		t.Fatalf("unexpected SelectedText: %q", got)
	}

	// Short lines fit inside viewport width 600 -> maxScrollX must be 0
	if p.maxScrollX() != 0 {
		t.Fatalf("expected maxScrollX() == 0 when lines fit on screen, got %v", p.maxScrollX())
	}
}

func TestCodeEditorHorizontalScrollClampedWhenFitting(t *testing.T) {
	doc, _ := editor.NewDocument("package main\n\nfunc main() {\n}\n")
	ed := NewCodeEditor(doc)
	ed.Arrange(core.Rect{X: 0, Y: 0, W: 800, H: 400})
	ed.Handle(core.Event{Type: core.PointerScroll, Scroll: core.Vec2{X: -10, Y: 0}})
	if ed.scrollTargetX != 0 || ed.scrollX != 0 {
		t.Fatalf("expected horizontal scroll to clamp to 0 when text fits in viewport, got scrollX=%v targetX=%v", ed.scrollX, ed.scrollTargetX)
	}
}

func TestOutputPanelContextMenuLocaleAndCustomItems(t *testing.T) {
	mgr := core.New()
	p := NewOutputPanel()
	p.TerminalMode = true
	mgr.SetRoot(p)
	p.AppendText("hello world\n")
	p.SelectAll()

	wantMod := "Ctrl+"
	if runtime.GOOS == "darwin" {
		wantMod = "Cmd+"
	}

	items := p.buildContextMenu(0, 0)
	byID := make(map[string]core.MenuItem, len(items))
	for _, item := range items {
		if item.ID != "" {
			byID[item.ID] = item
		}
	}
	if byID["copy"].Label != "Copy" || byID["copy"].Shortcut != wantMod+"C" {
		t.Fatalf("unexpected copy item: %+v", byID["copy"])
	}
	if byID["copy_all"].Label != "Copy All" {
		t.Fatalf("unexpected copy_all item: %+v", byID["copy_all"])
	}
	if byID["select_all"].Label != "Select All" || byID["select_all"].Shortcut != wantMod+"A" {
		t.Fatalf("unexpected select_all item: %+v", byID["select_all"])
	}
	if byID["paste"].Label != "Paste" || byID["paste"].Shortcut != wantMod+"V" {
		t.Fatalf("unexpected paste item: %+v", byID["paste"])
	}
	if byID["scroll_end"].Label != "Scroll to End" || byID["clear"].Label != "Clear" {
		t.Fatalf("unexpected trailing items: scroll_end=%+v clear=%+v", byID["scroll_end"], byID["clear"])
	}

	lm := core.NewLanguageManager("en")
	lm.Register("ru", map[string]string{
		"output_panel.copy":  "Копировать",
		"output_panel.clear": "Очистить",
	})
	lm.SetLocale("ru")
	mgr.SetLanguageManager(lm)

	p.SetContextMenu([]core.MenuItem{{ID: "custom_action", Label: "Custom"}})
	localized := p.buildContextMenu(0, 0)
	locByID := make(map[string]core.MenuItem, len(localized))
	for _, item := range localized {
		if item.ID != "" {
			locByID[item.ID] = item
		}
	}
	if locByID["copy"].Label != "Копировать" || locByID["clear"].Label != "Очистить" {
		t.Fatalf("expected localized labels, got copy=%q clear=%q", locByID["copy"].Label, locByID["clear"].Label)
	}
	if locByID["copy_all"].Label != "Copy All" {
		t.Fatalf("expected English fallback for unregistered key, got %q", locByID["copy_all"].Label)
	}
	if locByID["scroll_end"].ID != "scroll_end" || locByID["clear"].ID != "clear" || locByID["custom_action"].ID != "custom_action" {
		t.Fatalf("expected standard and custom items together, got %+v", localized)
	}
}
