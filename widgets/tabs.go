package widgets

import "github.com/banditmoscow1337/nativeforms/core"

// Tab describes a single tab header and its associated content component.
type Tab struct {
	ID, Title string
	TitleKey  string
	Icon      *core.ImageResource
	Content   core.Component
	Dirty     bool
	HasError  bool
	// NonClosable hides the close button and prevents Close from removing this tab.
	// Tabs are closable by default for compatibility with existing applications.
	NonClosable bool
}

// Tabs displays a strip of selectable [Tab] headers and the active tab's content.
type Tabs struct {
	core.State
	Tabs             []Tab
	SelectedID       string
	TabBarBottom     bool
	OnChange         func(string)
	OnCloseRequest   func(string) bool
	OnReorder        func(id string, index int)
	OnTabContextMenu func(id string, x, y float32) []core.MenuItem
	OnFocus          func()
	Offset           float32

	headerHeight float32
	downID       string
	downX        float32
	downClose    bool
	dragged      bool
	touch        touchScrollController
}

// SetTabBarBottom places the tab strip at the bottom edge of the Tabs container
// (common on mobile phones) when bottom is true, or at the top edge when false.
func (t *Tabs) SetTabBarBottom(bottom bool) {
	if t.TabBarBottom == bottom {
		return
	}
	t.TabBarBottom = bottom
	t.InvalidateLayout()
}

// NewTabs creates a [Tabs] container with initial tabs, active ID, and change callback.
func NewTabs(tabs []Tab, selected string, onChange func(string)) *Tabs {
	t := &Tabs{Tabs: append([]Tab(nil), tabs...), SelectedID: selected, OnChange: onChange, headerHeight: 38}
	t.Init(t)
	t.SetFocusable(true)
	t.SetMinimumSize(core.Vec2{X: 120, Y: 38})
	for _, tab := range t.Tabs {
		if tab.Content != nil {
			t.Add(tab.Content)
		}
	}
	t.selectTab(selected, false)
	return t
}

func (t *Tabs) selectedContent() core.Component {
	for _, tab := range t.Tabs {
		if tab.ID == t.SelectedID {
			return tab.Content
		}
	}
	return nil
}

func (t *Tabs) ownsFocus(content core.Component) bool {
	return t.Manager() != nil && t.Manager().Focused() != nil &&
		core.ComponentContainsState(content, t.Manager().Focused().UIState())
}

func (t *Tabs) focusSelected() {
	if t.Manager() == nil {
		return
	}
	var focusables []core.Component
	core.CollectFocusable(t.selectedContent(), &focusables)
	if len(focusables) > 0 {
		t.Manager().SetFocus(focusables[0])
	}
}

func (t *Tabs) selectTab(id string, notify bool) {
	found := false
	for _, tab := range t.Tabs {
		if tab.ID == id {
			found = true
			break
		}
	}
	if !found {
		id = ""
		if len(t.Tabs) > 0 {
			id = t.Tabs[0].ID
		}
	}
	if id == t.SelectedID && notify {
		return
	}
	focusContent := t.Manager() != nil && (core.SameComponent(t.Manager().Focused(), t) ||
		t.ownsFocus(t.selectedContent()))
	changed := id != t.SelectedID
	t.SelectedID = id
	for _, tab := range t.Tabs {
		if tab.Content != nil {
			tab.Content.UIState().SetVisible(tab.ID == id)
		}
	}
	t.ScrollTo(id)
	t.InvalidateLayout()
	if focusContent {
		t.focusSelected()
	}
	if notify && changed && t.OnChange != nil {
		t.OnChange(id)
	}
}

// Select activates the tab matching id, updates visibility and focus, and invokes [Tabs.OnChange].
func (t *Tabs) Select(id string) { t.selectTab(id, true) }

// Open adds a tab and selects it. IDs must be unique and nonempty.
func (t *Tabs) Open(tab Tab) bool {
	if tab.ID == "" {
		return false
	}
	for _, existing := range t.Tabs {
		if existing.ID == tab.ID {
			return false
		}
	}
	if tab.TitleKey != "" && t.Manager() != nil && t.Manager().LanguageManager() != nil {
		tab.Title = t.Manager().LanguageManager().Tr(tab.TitleKey)
	}
	t.Tabs = append(t.Tabs, tab)
	if tab.Content != nil {
		t.Add(tab.Content)
	}
	t.selectTab(tab.ID, true)
	return true
}

// Close removes a tab after OnCloseRequest, if set, allows it.
func (t *Tabs) Close(id string) bool {
	for index, tab := range t.Tabs {
		if tab.ID != id {
			continue
		}
		if tab.NonClosable {
			return false
		}
		if t.OnCloseRequest != nil && !t.OnCloseRequest(id) {
			return false
		}
		selected := id == t.SelectedID
		focused := selected && t.Manager() != nil && t.ownsFocus(tab.Content)
		if tab.Content != nil {
			t.Remove(tab.Content)
			core.ReleaseComponent(tab.Content)
		}
		t.Tabs = append(t.Tabs[:index], t.Tabs[index+1:]...)
		if selected {
			t.SelectedID = ""
			next := ""
			if len(t.Tabs) > 0 {
				next = t.Tabs[min(index, len(t.Tabs)-1)].ID
			}
			if next == "" {
				t.Offset = 0
				t.InvalidateLayout()
				if t.OnChange != nil {
					t.OnChange("")
				}
			} else {
				t.selectTab(next, true)
			}
			if focused {
				t.focusSelected()
			}
		} else {
			t.Offset = core.ClampFloat32(t.Offset, 0, t.maxOffset())
			t.InvalidateLayout()
		}
		return true
	}
	return false
}

// Move places an existing tab at index; it is also used by header dragging.
func (t *Tabs) Move(id string, index int) bool {
	if index < 0 || index >= len(t.Tabs) {
		return false
	}
	from := -1
	for i := range t.Tabs {
		if t.Tabs[i].ID == id {
			from = i
			break
		}
	}
	if from < 0 || from == index {
		return false
	}
	tab := t.Tabs[from]
	if from < index {
		copy(t.Tabs[from:index], t.Tabs[from+1:index+1])
	} else {
		copy(t.Tabs[index+1:from+1], t.Tabs[index:from])
	}
	t.Tabs[index] = tab
	t.ScrollTo(id)
	t.InvalidatePaint()
	if t.OnReorder != nil {
		t.OnReorder(id, index)
	}
	return true
}

// SetDirty marks or clears the unsaved-changes indicator on tab id, returning true if changed.
func (t *Tabs) SetDirty(id string, dirty bool) bool {
	for i := range t.Tabs {
		if t.Tabs[i].ID == id {
			if t.Tabs[i].Dirty == dirty {
				return false
			}
			t.Tabs[i].Dirty = dirty
			t.InvalidatePaint()
			return true
		}
	}
	return false
}

// SetTabError marks or clears the error indicator on tab id, returning true if changed.
func (t *Tabs) SetTabError(id string, hasError bool) bool {
	for i := range t.Tabs {
		if t.Tabs[i].ID == id {
			if t.Tabs[i].HasError == hasError {
				return false
			}
			t.Tabs[i].HasError = hasError
			t.InvalidatePaint()
			return true
		}
	}
	return false
}

// SetNonClosable toggles whether tab id can be closed and invalidates layout if changed.
func (t *Tabs) SetNonClosable(id string, nonClosable bool) bool {
	for i := range t.Tabs {
		if t.Tabs[i].ID == id {
			if t.Tabs[i].NonClosable == nonClosable {
				return false
			}
			t.Tabs[i].NonClosable = nonClosable
			t.InvalidateLayout()
			return true
		}
	}
	return false
}
