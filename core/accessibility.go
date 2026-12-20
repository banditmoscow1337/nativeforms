package core

import "sync/atomic"

// AccessibleID uniquely identifies a node in an [AccessibilityTree].
type AccessibleID uint64

var nextAccessibleID atomic.Uint64

// AccessibleRole describes the semantic UI role of an [AccessibilityNode].
type AccessibleRole string

// Standard semantic [AccessibleRole] values reported in [AccessibilityNode.Role].
const (
	RoleGroup       AccessibleRole = "group"
	RoleText        AccessibleRole = "text"
	RoleButton      AccessibleRole = "button"
	RoleCheckbox    AccessibleRole = "checkbox"
	RoleSwitch      AccessibleRole = "switch"
	RoleSlider      AccessibleRole = "slider"
	RoleSpinBox     AccessibleRole = "spinbox"
	RoleProgressBar AccessibleRole = "progressbar"
	RoleTextField   AccessibleRole = "textfield"
	RoleDialog      AccessibleRole = "dialog"
	RoleMenu        AccessibleRole = "menu"
	RoleColorPicker AccessibleRole = "colorpicker"
	RoleLink        AccessibleRole = "link"
	RoleTabList     AccessibleRole = "tablist"
	RoleSeparator   AccessibleRole = "separator"
	RoleToolbar     AccessibleRole = "toolbar"
	RoleStatus      AccessibleRole = "status"
	RoleCollapsible AccessibleRole = "collapsible"
	RoleCanvas      AccessibleRole = "canvas"
	RoleList        AccessibleRole = "list"
)

// AccessibilityInfo carries optional accessibility metadata for a component.
type AccessibilityInfo struct {
	Role                        AccessibleRole
	Name, Description, Language string
	LabelledBy                  Component
	Hidden                      bool
}

// SetAccessibility replaces the component's custom [AccessibilityInfo] and
// schedules a repaint.
func (s *State) SetAccessibility(info AccessibilityInfo) {
	s.accessibility = info
	s.InvalidatePaint()
}

// Accessibility returns the component's custom [AccessibilityInfo].
func (s *State) Accessibility() AccessibilityInfo { return s.accessibility }

// AccessibilityID returns the component's stable [AccessibleID], allocating
// one lazily on first access.
func (s *State) AccessibilityID() AccessibleID {
	if s.accessibleID == 0 {
		s.accessibleID = AccessibleID(nextAccessibleID.Add(1))
	}
	return s.accessibleID
}

// AccessibleState reports the interactive state flags of an accessible node.
type AccessibleState uint32

// Bitmask flags for [AccessibleState].
const (
	AccessibleDisabled AccessibleState = 1 << iota
	AccessibleFocusable
	AccessibleFocused
	AccessibleChecked
	AccessibleReadOnly
	AccessibleMultiline
	AccessibleProtected
	AccessibleOffscreen
	AccessibleModal
)

// AccessibilityAction identifies a semantic action supported by a node.
type AccessibilityAction uint16

// Bitmask flags for [AccessibilityAction].
const (
	AccessibilityFocus AccessibilityAction = 1 << iota
	AccessibilityActivate
	AccessibilityIncrement
	AccessibilityDecrement
	AccessibilitySetValue
)

// AccessibleRange describes numeric bounds and value for range controls.
type AccessibleRange struct{ Min, Max, Value, Step float32 }

// AccessibleSelection describes the active text selection offsets in a node.
type AccessibleSelection struct{ Anchor, Cursor int }

// AccessibilityNode is a flattened snapshot entry in an [AccessibilityTree].
type AccessibilityNode struct {
	ID, Parent                         AccessibleID
	Children                           []AccessibleID
	Role                               AccessibleRole
	Name, Description, Language, Value string
	LabelledBy                         AccessibleID
	Bounds, VisibleBounds              Rect
	State                              AccessibleState
	Actions                            AccessibilityAction
	Range                              *AccessibleRange
	Selection                          *AccessibleSelection
}

// AccessibilityTree holds a frame's flattened accessibility hierarchy.
type AccessibilityTree struct {
	Roots   []AccessibleID
	Focused AccessibleID
	Nodes   []AccessibilityNode
}

// Node looks up the [AccessibilityNode] with id in t.
func (t AccessibilityTree) Node(id AccessibleID) (AccessibilityNode, bool) {
	for _, node := range t.Nodes {
		if node.ID == id {
			return node, true
		}
	}
	return AccessibilityNode{}, false
}

// AccessibilitySnapshot captures a flattened [AccessibilityTree] of the
// currently visible UI hierarchy (restricted to the topmost modal when active).
func (m *Manager) AccessibilitySnapshot() AccessibilityTree {
	tree, _ := m.accessibilitySnapshot(false)
	return tree
}

func (m *Manager) accessibilitySnapshot(needMap bool) (AccessibilityTree, map[AccessibleID]Component) {
	var tree AccessibilityTree
	if !m.Visible() {
		return tree, nil
	}
	var components map[AccessibleID]Component
	if needMap {
		components = make(map[AccessibleID]Component, 64)
	}
	tree.Nodes = make([]AccessibilityNode, 0, 64)
	var nodeCompsBuf [128]Component
	nodeComps := nodeCompsBuf[:0]
	hasLabelledBy := false
	interactive := m.Interactive()
	viewport := Rect{W: float32(m.layoutWidth), H: float32(m.layoutHeight)}
	var walk func(Component, AccessibleID, Rect, bool, string) AccessibleID
	walk = func(c Component, parent AccessibleID, clip Rect, disabled bool, language string) AccessibleID {
		if c == nil {
			return 0
		}
		s := c.UIState()
		if !s.Visible() || s.accessibility.Hidden || s.manager != m {
			return 0
		}
		id := s.AccessibilityID()
		if components != nil {
			if _, duplicate := components[id]; duplicate {
				return 0
			}
			components[id] = c
		}
		if s.accessibility.LabelledBy != nil {
			hasLabelledBy = true
		}
		if s.accessibility.Language != "" {
			language = s.accessibility.Language
		}
		node := describeAccessible(c)
		node.ID, node.Parent, node.Language = id, parent, language
		node.Bounds = s.rect
		node.VisibleBounds = IntersectRect(s.rect, clip)
		if node.VisibleBounds.Empty() {
			node.State |= AccessibleOffscreen
		}
		disabled = disabled || !s.Enabled()
		if disabled {
			node.State |= AccessibleDisabled
			node.Actions = 0
		}
		if !interactive {
			node.Actions = 0
		}
		if s.Focused() && SameComponent(m.focused, c) {
			node.State |= AccessibleFocused
			tree.Focused = id
		}
		index := len(tree.Nodes)
		tree.Nodes = append(tree.Nodes, node)
		nodeComps = append(nodeComps, c)
		if s.clip || s.rect.Empty() {
			clip = IntersectRect(clip, s.rect)
		}
		if len(s.children) > 0 {
			for _, child := range s.children {
				if childID := walk(child, id, clip, disabled, language); childID != 0 {
					if tree.Nodes[index].Children == nil {
						tree.Nodes[index].Children = make([]AccessibleID, 0, len(s.children))
					}
					tree.Nodes[index].Children = append(tree.Nodes[index].Children, childID)
				}
			}
		}
		return id
	}
	language := "en"
	if m.root != nil && m.root.UIState().accessibility.Language != "" {
		language = m.root.UIState().accessibility.Language
	}
	if modal := m.topModal(); modal != nil {
		if id := walk(modal.content, 0, viewport, false, language); id != 0 {
			tree.Roots = append(tree.Roots, id)
			tree.Nodes[0].State |= AccessibleModal
		}
	} else {
		if id := walk(m.root, 0, viewport, false, language); id != 0 {
			tree.Roots = append(tree.Roots, id)
		}
		for _, popup := range m.popups {
			if !popup.passive {
				if id := walk(popup.content, 0, viewport, false, language); id != 0 {
					tree.Roots = append(tree.Roots, id)
				}
			}
		}
	}

	if hasLabelledBy {
		for i := range tree.Nodes {
			node := &tree.Nodes[i]
			info := nodeComps[i].UIState().accessibility
			if info.LabelledBy != nil {
				labelID := info.LabelledBy.UIState().accessibleID
				if labelID != 0 && labelID != node.ID {
					for j := range tree.Nodes {
						if tree.Nodes[j].ID == labelID {
							node.LabelledBy = labelID
							if info.Name == "" && tree.Nodes[j].Name != "" {
								node.Name = tree.Nodes[j].Name
							}
							break
						}
					}
				}
			}
		}
	}
	return tree, components
}

// AccessibleDescriber lets a widget populate its semantic accessibility node.
type AccessibleDescriber interface {
	DescribeAccessibility(node *AccessibilityNode)
}

// AccessibleActionHandler lets a widget handle semantic accessibility actions.
type AccessibleActionHandler interface {
	PerformAccessibilityAction(action AccessibilityAction, value string) bool
}

func describeAccessible(c Component) AccessibilityNode {
	s := c.UIState()
	n := AccessibilityNode{Role: RoleGroup, Description: s.tooltip}
	if s.Focusable() {
		n.State |= AccessibleFocusable
		n.Actions |= AccessibilityFocus
	}
	if d, ok := c.(AccessibleDescriber); ok {
		d.DescribeAccessibility(&n)
	}
	info := s.accessibility
	if info.Role != "" {
		n.Role = info.Role
	}
	if info.Name != "" {
		n.Name = info.Name
	}
	if info.Description != "" {
		n.Description = info.Description
	}
	return n
}

// PerformAccessibilityAction dispatches a single semantic [AccessibilityAction]
// to the node identified by id, returning true if the action was handled.
func (m *Manager) PerformAccessibilityAction(id AccessibleID, action AccessibilityAction, value string) bool {
	if action == 0 || action&(action-1) != 0 || !m.Visible() || !m.Interactive() {
		return false
	}
	tree, components := m.accessibilitySnapshot(true)
	node, ok := tree.Node(id)
	if !ok || node.Actions&action == 0 {
		return false
	}
	c := components[id]
	if action == AccessibilityFocus {
		m.SetFocus(c)
		current := m.AccessibilitySnapshot()
		now, exists := current.Node(id)
		if !exists || now.Actions&AccessibilityFocus == 0 {
			if SameComponent(m.focused, c) {
				m.SetFocus(nil)
			}
			return false
		}
		return SameComponent(m.focused, c)
	}
	if h, ok := c.(AccessibleActionHandler); ok {
		if h.PerformAccessibilityAction(action, value) {
			m.InvalidatePaint()
			return true
		}
	}
	return false
}
