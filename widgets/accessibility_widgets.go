package widgets

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// DescribeAccessibility implements [core.AccessibleDescriber] for [Label].
func (w *Label) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Name = core.RoleText, w.currentText()
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [Badge].
func (w *Badge) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Name, n.Value = core.RoleStatus, w.Text, w.Text
	n.State |= core.AccessibleReadOnly
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [Separator].
func (w *Separator) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Name = core.RoleSeparator, w.Text
	n.State |= core.AccessibleReadOnly
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [Hyperlink].
func (w *Hyperlink) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Name, n.Value = core.RoleLink, w.Text, w.URL
	n.Actions |= core.AccessibilityActivate
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], activating the hyperlink.
func (w *Hyperlink) PerformAccessibilityAction(action core.AccessibilityAction, _ string) bool {
	if action == core.AccessibilityActivate {
		w.Activate()
		return true
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [Button].
func (w *Button) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Name = core.RoleButton, w.Text
	if w.Active {
		n.State |= core.AccessibleChecked
	}
	n.Actions |= core.AccessibilityActivate
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], invoking [Button.OnClick].
func (w *Button) PerformAccessibilityAction(action core.AccessibilityAction, _ string) bool {
	if action == core.AccessibilityActivate {
		if w.OnClick != nil {
			w.OnClick()
		}
		return true
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [Checkbox].
func (w *Checkbox) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Name = core.RoleCheckbox, w.Text
	if w.Checked {
		n.State |= core.AccessibleChecked
	}
	if w.Indeterminate {
		n.Value = "mixed"
	}
	n.Actions |= core.AccessibilityActivate
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], toggling the checkbox.
func (w *Checkbox) PerformAccessibilityAction(action core.AccessibilityAction, _ string) bool {
	if action == core.AccessibilityActivate {
		if w.Indeterminate {
			w.SetChecked(true)
		} else {
			w.SetChecked(!w.Checked)
		}
		return true
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [Toggle].
func (w *Toggle) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Name = core.RoleSwitch, w.Text
	if w.Value {
		n.State |= core.AccessibleChecked
	}
	n.Actions |= core.AccessibilityActivate
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], toggling the switch.
func (w *Toggle) PerformAccessibilityAction(action core.AccessibilityAction, _ string) bool {
	if action == core.AccessibilityActivate {
		w.SetValue(!w.Value)
		return true
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [Slider].
func (w *Slider) DescribeAccessibility(n *core.AccessibilityNode) {
	minimum, maximum := w.bounds()
	n.Role, n.Name, n.Value = core.RoleSlider, w.Text, w.formattedValue()
	n.Range = &core.AccessibleRange{Min: minimum, Max: maximum, Value: w.Value, Step: w.Step}
	n.Actions |= core.AccessibilityIncrement | core.AccessibilityDecrement | core.AccessibilitySetValue
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], stepping or setting the slider value.
func (w *Slider) PerformAccessibilityAction(action core.AccessibilityAction, value string) bool {
	next := w.Value
	switch action {
	case core.AccessibilitySetValue:
		v, err := strconv.ParseFloat(value, 32)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
		next = float32(v)
	case core.AccessibilityIncrement, core.AccessibilityDecrement:
		step := w.stepSize()
		if action == core.AccessibilityDecrement {
			step = -step
		}
		next += step
	default:
		return false
	}
	w.SetValue(next)
	return true
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [SpinBox].
func (w *SpinBox) DescribeAccessibility(n *core.AccessibilityNode) {
	minimum, maximum := w.bounds()
	n.Role, n.Name, n.Value = core.RoleSpinBox, w.Text, w.FormattedValue()
	n.Range = &core.AccessibleRange{Min: minimum, Max: maximum, Value: w.Value, Step: w.Step}
	n.Actions |= core.AccessibilityIncrement | core.AccessibilityDecrement | core.AccessibilitySetValue
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], stepping or setting the spin box value.
func (w *SpinBox) PerformAccessibilityAction(action core.AccessibilityAction, value string) bool {
	next := w.Value
	switch action {
	case core.AccessibilitySetValue:
		v, err := strconv.ParseFloat(value, 32)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
		next = float32(v)
	case core.AccessibilityIncrement:
		next += w.stepSize()
	case core.AccessibilityDecrement:
		next -= w.stepSize()
	default:
		return false
	}
	w.SetValue(next)
	return true
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [SegmentedControl].
func (w *SegmentedControl) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Value = core.RoleTabList, w.SelectedID
	n.Actions |= core.AccessibilityActivate | core.AccessibilityIncrement | core.AccessibilityDecrement | core.AccessibilitySetValue
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], cycling or selecting a segment.
func (w *SegmentedControl) PerformAccessibilityAction(action core.AccessibilityAction, value string) bool {
	if len(w.Options) == 0 {
		return false
	}
	switch action {
	case core.AccessibilitySetValue:
		w.SetSelected(value)
		return w.SelectedID == value
	case core.AccessibilityActivate, core.AccessibilityIncrement:
		cur := max(0, w.SelectedIndex())
		w.SetSelected(w.Options[(cur+1)%len(w.Options)].ID)
		return true
	case core.AccessibilityDecrement:
		cur := max(0, w.SelectedIndex())
		w.SetSelected(w.Options[(cur-1+len(w.Options))%len(w.Options)].ID)
		return true
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [Collapsible].
func (w *Collapsible) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Name = core.RoleCollapsible, w.Title
	if w.Expanded {
		n.State |= core.AccessibleChecked
	}
	n.Actions |= core.AccessibilityActivate
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], toggling the collapsible section.
func (w *Collapsible) PerformAccessibilityAction(action core.AccessibilityAction, _ string) bool {
	if action == core.AccessibilityActivate {
		w.Toggle()
		return true
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [Toolbar].
func (w *Toolbar) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role = core.RoleToolbar
	n.Actions |= core.AccessibilityActivate
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [ColorPicker].
func (w *ColorPicker) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Name, n.Value = core.RoleColorPicker, w.Text, w.Hex()
	n.Actions |= core.AccessibilityActivate | core.AccessibilityIncrement | core.AccessibilityDecrement | core.AccessibilitySetValue
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], adjusting hue, setting hex, or opening the picker.
func (w *ColorPicker) PerformAccessibilityAction(action core.AccessibilityAction, value string) bool {
	switch action {
	case core.AccessibilitySetValue:
		return w.SetHex(value)
	case core.AccessibilityIncrement:
		h, s, v, a := w.HSVA()
		w.SetHSVA(h+15, s, v, a)
		return true
	case core.AccessibilityDecrement:
		h, s, v, a := w.HSVA()
		w.SetHSVA(h-15, s, v, a)
		return true
	case core.AccessibilityActivate:
		if w.Compact {
			return w.openPopup()
		}
		if len(w.Presets) > 0 {
			w.SetValue(w.Presets[0])
			return true
		}
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [InteractiveCanvas].
func (w *InteractiveCanvas) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role = core.RoleCanvas
	n.Value = w.OverlayBadge
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [SwatchGrid].
func (w *SwatchGrid) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role, n.Value = core.RoleColorPicker, w.Selected.Hex()
	n.Actions |= core.AccessibilityActivate | core.AccessibilityIncrement | core.AccessibilityDecrement | core.AccessibilitySetValue
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], cycling or setting the selected swatch.
func (w *SwatchGrid) PerformAccessibilityAction(action core.AccessibilityAction, value string) bool {
	if len(w.Colors) == 0 {
		return false
	}
	switch action {
	case core.AccessibilitySetValue:
		col, ok := core.ParseHexColor(value)
		if !ok {
			return false
		}
		w.SetSelected(col)
		return true
	case core.AccessibilityActivate, core.AccessibilityIncrement:
		cur := max(0, w.SelectedIndex())
		return w.selectIndex((cur + 1) % len(w.Colors))
	case core.AccessibilityDecrement:
		cur := max(0, w.SelectedIndex())
		return w.selectIndex((cur - 1 + len(w.Colors)) % len(w.Colors))
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [LayerList].
func (w *LayerList) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role = core.RoleList
	if w.SelectedIndex >= 0 && w.SelectedIndex < len(w.Items) {
		n.Value = w.Items[w.SelectedIndex].Name
	}
	n.Actions |= core.AccessibilityIncrement | core.AccessibilityDecrement
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], moving layer selection up or down.
func (w *LayerList) PerformAccessibilityAction(action core.AccessibilityAction, _ string) bool {
	if len(w.Items) == 0 {
		return false
	}
	switch action {
	case core.AccessibilityIncrement:
		if w.SelectedIndex+1 < len(w.Items) {
			w.SelectedIndex++
			if w.OnSelect != nil {
				w.OnSelect(w.SelectedIndex)
			}
			return true
		}
	case core.AccessibilityDecrement:
		if w.SelectedIndex > 0 {
			w.SelectedIndex--
			if w.OnSelect != nil {
				w.OnSelect(w.SelectedIndex)
			}
			return true
		}
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [FrameStrip].
func (w *FrameStrip) DescribeAccessibility(n *core.AccessibilityNode) {
	n.Role = core.RoleTabList
	if w.SelectedIndex >= 0 && w.SelectedIndex < len(w.Items) {
		n.Value = w.Items[w.SelectedIndex].Title
	}
	n.Actions |= core.AccessibilityIncrement | core.AccessibilityDecrement
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], stepping frame selection forward or backward.
func (w *FrameStrip) PerformAccessibilityAction(action core.AccessibilityAction, _ string) bool {
	if len(w.Items) == 0 {
		return false
	}
	switch action {
	case core.AccessibilityIncrement:
		if w.SelectedIndex+1 < len(w.Items) {
			w.SelectedIndex++
			if w.OnSelect != nil {
				w.OnSelect(w.SelectedIndex)
			}
			return true
		}
	case core.AccessibilityDecrement:
		if w.SelectedIndex > 0 {
			w.SelectedIndex--
			if w.OnSelect != nil {
				w.OnSelect(w.SelectedIndex)
			}
			return true
		}
	}
	return false
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [ProgressBar].
func (w *ProgressBar) DescribeAccessibility(n *core.AccessibilityNode) {
	value := core.ClampFloat32(w.Value, 0, 1)
	n.Role, n.Value = core.RoleProgressBar, w.percentString()
	if !w.Indeterminate {
		n.Range = &core.AccessibleRange{Min: 0, Max: 1, Value: value}
	}
	n.State |= core.AccessibleReadOnly
}

// DescribeAccessibility implements [core.AccessibleDescriber] for [TextField].
func (w *TextField) DescribeAccessibility(n *core.AccessibilityNode) {
	e := w.Editor()
	n.Role, n.Name = core.RoleTextField, w.Placeholder
	if w.ReadOnly {
		n.State |= core.AccessibleReadOnly
	} else {
		n.Actions |= core.AccessibilitySetValue
	}
	if w.Multiline {
		n.State |= core.AccessibleMultiline
	}
	if w.Password {
		n.State |= core.AccessibleProtected
	} else {
		n.Value = e.Text
		n.Selection = &core.AccessibleSelection{
			Anchor: core.TextByteOffset(e.Text, e.Anchor),
			Cursor: core.TextByteOffset(e.Text, e.Caret),
		}
	}
}

// PerformAccessibilityAction implements [core.AccessibleActionHandler], replacing the text field value.
func (w *TextField) PerformAccessibilityAction(action core.AccessibilityAction, value string) bool {
	if action == core.AccessibilitySetValue && !w.ReadOnly && utf8.ValidString(value) {
		if !w.Multiline {
			value = strings.ReplaceAll(font.NormalizeTextBreaks(value), "\n", "")
		}
		e := w.Editor()
		if w.Validate != nil && !w.Validate(value) {
			return false
		}
		if e.Text == value {
			return true
		}
		e.Anchor, e.Caret, e.Preedit = 0, utf8.RuneCountInString(e.Text), ""
		if e.Replace(value) {
			w.changed()
			return true
		}
	}
	return false
}
