package widgets

import (
	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

func hasRadioOptionIcons(options []RadioOption) bool {
	for _, option := range options {
		if option.Icon != nil {
			return true
		}
	}
	return false
}

// selectRadioOption updates a shared option selection only for a known, new ID.
func selectRadioOption(options []RadioOption, selected *string, id string) bool {
	for _, option := range options {
		if option.ID == id {
			if *selected == id {
				return false
			}
			*selected = id
			return true
		}
	}
	return false
}

func measureRadioOptionsWidth(state *core.State, options []RadioOption, minWidth, padding float32) float32 {
	w := minWidth
	if state.AutoSize() {
		w = 0
	}
	iconSpace := float32(0)
	if hasRadioOptionIcons(options) {
		iconSpace = core.IconSize + core.IconGap
	}
	spec := font.Spec{Size: state.Theme().FontSize}
	for _, option := range options {
		w = core.MaxFloat32(w, state.MeasureText(option.Label, spec).X+padding+iconSpace)
	}
	return w
}

// Checkbox is a boolean checkable control with a text label.
type Checkbox struct {
	core.State
	Text          string
	Icon          *core.ImageResource
	Checked       bool
	Indeterminate bool
	OnChange      func(bool)
}

// NewCheckbox creates a [Checkbox] with label, initial checked state, and change callback.
func NewCheckbox(text string, checked bool, onChange func(bool)) *Checkbox {
	c := &Checkbox{Text: text, Checked: checked, OnChange: onChange}
	c.Init(c)
	c.SetFocusable(true)
	c.SetMinHitSize(core.Vec2{X: 44, Y: 44})
	return c
}

// SetText updates the checkbox label and invalidates layout.
func (c *Checkbox) SetText(text string) {
	if c.Text == text {
		return
	}
	c.Text = text
	c.InvalidateLayout()
}

// SetChecked sets the checked state, clears [Checkbox.Indeterminate], invalidates paint, and invokes [Checkbox.OnChange].
func (c *Checkbox) SetChecked(value bool) {
	if c.Checked == value && !c.Indeterminate {
		return
	}
	c.Checked = value
	c.Indeterminate = false
	c.InvalidatePaint()
	if c.OnChange != nil {
		c.OnChange(value)
	}
}

// SetIndeterminate sets the mixed/indeterminate visual state and invalidates paint.
func (c *Checkbox) SetIndeterminate(indeterminate bool) {
	if c.Indeterminate == indeterminate {
		return
	}
	c.Indeterminate = indeterminate
	c.InvalidatePaint()
}

// SetIcon updates the optional checkbox icon and invalidates layout.
func (c *Checkbox) SetIcon(icon *core.ImageResource) {
	if c.Icon != icon {
		c.Icon = icon
		c.InvalidateLayout()
	}
}

// MeasureTextSize returns the intrinsic checkbox size for its label and icon; implements [core.TextSizeMeasurer].
func (c *Checkbox) MeasureTextSize() core.Vec2 {
	size := c.MeasureText(c.Text, font.Spec{Size: c.Theme().FontSize})
	return core.Vec2{X: size.X + 34 + core.IconWidth(c.Icon), Y: core.MaxFloat32(size.Y+12, c.Theme().ControlHeight)}
}

// Measure computes the checkbox size under limits; implements [core.Component].
func (c *Checkbox) Measure(limits core.Constraints) core.Vec2 {
	return core.MeasureWithState(&c.State, c.MeasureTextSize(), limits)
}

// Paint draws the checkbox indicator, focus ring, icon, and label; implements [core.Component].
func (c *Checkbox) Paint(canvas *core.Canvas) {
	if c.Bounds().Empty() {
		return
	}
	r := core.Rect{X: c.Bounds().X + 6, Y: c.Bounds().Y + (c.Bounds().H-18)/2, W: 18, H: 18}
	radius := c.EffectiveCornerRadius(canvas.Theme())
	boxRadius := core.MinFloat32(radius, 6)
	if !c.Frameless() {
		canvas.RoundedRect(r, boxRadius, canvas.Theme().Control)
		canvas.RoundedBorder(r, boxRadius, 1, canvas.Theme().Border)
	}
	if c.Indeterminate {
		dash := core.Rect{X: r.X + 3, Y: r.Y + (r.H-4)*0.5, W: r.W - 6, H: 4}
		canvas.RoundedRect(dash, 2, canvas.Theme().Accent)
	} else if c.Checked {
		canvas.RoundedRect(r.Inset(core.All(4)), core.MaxFloat32(0, boxRadius-2), canvas.Theme().Accent)
	}
	if c.Focused() && !c.Frameless() {
		canvas.RoundedBorder(c.Bounds(), radius, 1, canvas.Theme().Accent)
	}
	core.PaintIconLabel(canvas, c.Icon, c.Text, core.Rect{X: r.X + 26, Y: c.Bounds().Y, W: core.MaxFloat32(0, c.Bounds().W-34), H: c.Bounds().H}, c.Icon != nil, canvas.Theme().Text, enabledOpacity(c.Enabled()))
}

// Handle toggles the checkbox on pointer or keyboard activation; implements [core.Component].
func (c *Checkbox) Handle(e core.Event) bool {
	return handleControlActivation(&c.State, e, func() {
		if c.Indeterminate {
			c.SetChecked(true)
		} else {
			c.SetChecked(!c.Checked)
		}
	})
}

// RadioOption describes one selectable choice inside a [RadioGroup].
type RadioOption struct {
	ID, Label string
	LabelKey  string
	Icon      *core.ImageResource
}

// RadioGroup presents mutually exclusive [RadioOption] choices.
type RadioGroup struct {
	core.State
	Options    []RadioOption
	SelectedID string
	OnChange   func(string)
}

// NewRadioGroup creates a [RadioGroup] with options, initial selection, and change callback.
func NewRadioGroup(options []RadioOption, selected string, onChange func(string)) *RadioGroup {
	r := &RadioGroup{Options: append([]RadioOption(nil), options...), SelectedID: selected, OnChange: onChange}
	r.Init(r)
	r.SetFocusable(true)
	r.SetClip(true)
	r.SetMinHitSize(core.Vec2{X: 44, Y: 44})
	return r
}

// SetOptions replaces the available radio options and invalidates layout.
func (r *RadioGroup) SetOptions(options []RadioOption) {
	r.Options = append(r.Options[:0], options...)
	r.InvalidateLayout()
}

// SetSelected selects the matching option ID, invalidates paint, and invokes [RadioGroup.OnChange].
func (r *RadioGroup) SetSelected(id string) {
	if selectRadioOption(r.Options, &r.SelectedID, id) {
		r.InvalidatePaint()
		if r.OnChange != nil {
			r.OnChange(id)
		}
	}
}

// MeasureTextSize returns the intrinsic size required for all radio options; implements [core.TextSizeMeasurer].
func (r *RadioGroup) MeasureTextSize() core.Vec2 {
	w := measureRadioOptionsWidth(&r.State, r.Options, 0, 38)
	return core.Vec2{X: w, Y: float32(len(r.Options)) * r.Theme().ControlHeight}
}

// Measure computes the radio group size under c; implements [core.Component].
func (r *RadioGroup) Measure(c core.Constraints) core.Vec2 {
	w := measureRadioOptionsWidth(&r.State, r.Options, 90, 38)
	return core.MeasureWithState(&r.State, core.Vec2{X: w, Y: float32(len(r.Options)) * r.Theme().ControlHeight}, c)
}

// Paint draws each radio button, selection dot, icon, and label; implements [core.Component].
func (r *RadioGroup) Paint(c *core.Canvas) {
	if r.Bounds().Empty() {
		return
	}
	h := r.Theme().ControlHeight
	icons := hasRadioOptionIcons(r.Options)
	radius := r.EffectiveCornerRadius(c.Theme())
	boxRadius := core.MinFloat32(radius, 9)
	for i, option := range r.Options {
		y := r.Bounds().Y + float32(i)*h
		if y >= r.Bounds().Y+r.Bounds().H {
			break
		}
		box := core.Rect{X: r.Bounds().X + 8, Y: y + (h-18)/2, W: 18, H: 18}
		if !r.Frameless() {
			c.RoundedBorder(box, boxRadius, 1, c.Theme().Border)
		}
		if option.ID == r.SelectedID {
			c.RoundedRect(box.Inset(core.All(5)), core.MaxFloat32(0, boxRadius-3), c.Theme().Accent)
		}
		core.PaintIconLabel(c, option.Icon, option.Label, core.Rect{X: box.X + 27, Y: y, W: core.MaxFloat32(0, r.Bounds().W-37), H: h}, icons, c.Theme().Text, 1)
	}
	if r.Focused() && !r.Frameless() {
		c.RoundedBorder(r.Bounds(), radius, 1, c.Theme().Accent)
	}
}

// Handle processes pointer clicks and Up/Down arrow selection changes; implements [core.Component].
func (r *RadioGroup) Handle(e core.Event) bool {
	if !r.Enabled() || len(r.Options) == 0 {
		return false
	}
	if e.Type == core.PointerDown && e.Button == core.MouseLeft {
		return true
	}
	if e.Type == core.PointerUp && e.Button == core.MouseLeft && r.Pressed() && r.HitContains(e.X, e.Y) {
		i := int((e.Y - r.Bounds().Y) / core.MaxFloat32(1, r.Theme().ControlHeight))
		if i < 0 {
			i = 0
		} else if i >= len(r.Options) {
			i = len(r.Options) - 1
		}
		r.SetSelected(r.Options[i].ID)
		return true
	}
	if e.Type == core.KeyDown && (e.Key == core.KeyDownArrow || e.Key == core.KeyUpArrow) {
		i := 0
		for j, o := range r.Options {
			if o.ID == r.SelectedID {
				i = j
				break
			}
		}
		if e.Key == core.KeyDownArrow {
			i = (i + 1) % len(r.Options)
		} else {
			i = (i - 1 + len(r.Options)) % len(r.Options)
		}
		r.SetSelected(r.Options[i].ID)
		return true
	}
	return r.State.Handle(e)
}

// ComboBox is a dropdown selection control.
type ComboBox struct {
	core.State
	Options    []RadioOption
	SelectedID string
	OnChange   func(string)
}

// NewComboBox creates a [ComboBox] with options, selected option ID, and change callback.
func NewComboBox(options []RadioOption, selected string, onChange func(string)) *ComboBox {
	c := &ComboBox{Options: append([]RadioOption(nil), options...), SelectedID: selected, OnChange: onChange}
	c.Init(c)
	c.SetFocusable(true)
	c.SetClip(true)
	return c
}

// SetOptions replaces the dropdown options, falls back to the first option if the current selection is absent, and invalidates layout.
func (c *ComboBox) SetOptions(options []RadioOption) {
	c.Options = append(c.Options[:0], options...)
	if len(c.Options) > 0 {
		found := false
		for _, opt := range c.Options {
			if opt.ID == c.SelectedID {
				found = true
				break
			}
		}
		if !found {
			c.SelectedID = c.Options[0].ID
		}
	}
	c.InvalidateLayout()
}

// SetSelected selects the matching option ID, invalidates layout or paint, and invokes [ComboBox.OnChange].
func (c *ComboBox) SetSelected(id string) {
	if selectRadioOption(c.Options, &c.SelectedID, id) {
		if c.AutoSize() {
			c.InvalidateLayout()
		} else {
			c.InvalidatePaint()
		}
		if c.OnChange != nil {
			c.OnChange(id)
		}
	}
}

// MeasureTextSize returns the intrinsic size for the currently selected option; implements [core.TextSizeMeasurer].
func (c *ComboBox) MeasureTextSize() core.Vec2 {
	spec := font.Spec{Size: c.Theme().FontSize}
	iconSpace := float32(0)
	if hasRadioOptionIcons(c.Options) {
		iconSpace = core.IconSize + core.IconGap
	}
	for _, option := range c.Options {
		if option.ID == c.SelectedID {
			size := c.MeasureText(option.Label, spec)
			return core.Vec2{X: size.X + 42 + iconSpace, Y: core.MaxFloat32(size.Y+14, c.Theme().ControlHeight)}
		}
	}
	w := measureRadioOptionsWidth(&c.State, c.Options, 64, 42)
	return core.Vec2{X: w, Y: c.Theme().ControlHeight}
}

// Measure computes the combo box size under limits; implements [core.Component].
func (c *ComboBox) Measure(limits core.Constraints) core.Vec2 {
	if c.AutoSize() {
		return core.MeasureWithState(&c.State, c.MeasureTextSize(), limits)
	}
	w := measureRadioOptionsWidth(&c.State, c.Options, 140, 40)
	return core.MeasureWithState(&c.State, core.Vec2{X: w, Y: c.Theme().ControlHeight}, limits)
}

// Paint draws the combo box surface, selected option label, and dropdown chevron; implements [core.Component].
func (c *ComboBox) Paint(canvas *core.Canvas) {
	if c.Bounds().Empty() {
		return
	}
	paintControlSurface(canvas, &c.State)
	label := ""
	var icon *core.ImageResource
	icons := false
	for _, option := range c.Options {
		icons = icons || option.Icon != nil
		if option.ID == c.SelectedID {
			label = option.Label
			icon = option.Icon
		}
	}
	core.PaintIconLabel(canvas, icon, label, core.Rect{X: c.Bounds().X + 10, Y: c.Bounds().Y, W: core.MaxFloat32(0, c.Bounds().W-38), H: c.Bounds().H}, icons, canvas.Theme().Text, 1)
	core.PaintChevron(canvas, core.Rect{X: c.Bounds().X + c.Bounds().W - 26, Y: c.Bounds().Y, W: 18, H: c.Bounds().H}, true, canvas.Theme().Text)
}

func (c *ComboBox) open() bool {
	if c.Manager() == nil || len(c.Options) == 0 {
		return false
	}
	items := make([]core.MenuItem, 0, len(c.Options))
	for _, option := range c.Options {
		items = append(items, core.MenuItem{ID: option.ID, Label: option.Label, LabelKey: option.LabelKey, Icon: option.Icon})
	}
	m := core.NewMenu(items, c.SetSelected)
	m.MaxVisibleItems = 8
	m.SetCornerRadius(c.CornerRadius())
	for i, option := range c.Options {
		if option.ID == c.SelectedID {
			m.SetActiveIndex(i)
			break
		}
	}
	if c.Manager().IsCompactViewport() {
		c.Manager().OpenBottomSheet(m, 0)
		return true
	}
	c.Manager().OpenPopup(m, core.Rect{X: c.Bounds().X, Y: c.Bounds().Y + c.Bounds().H, W: c.Bounds().W}, false)
	return true
}

// Handle opens the option popup or bottom sheet on pointer or keyboard activation; implements [core.Component].
func (c *ComboBox) Handle(e core.Event) bool {
	if !c.Enabled() {
		return false
	}
	if e.Type == core.PointerDown && e.Button == core.MouseLeft {
		return true
	}
	if (e.Type == core.PointerUp && e.Button == core.MouseLeft && c.Pressed() && c.Bounds().Contains(e.X, e.Y)) ||
		(e.Type == core.KeyDown && !e.Repeat && (e.Key == core.KeySpace || e.Key == core.KeyEnter || e.Key == core.KeyDownArrow)) {
		return c.open()
	}
	return c.State.Handle(e)
}

// NewDialog creates a modal dialog [Panel] with title, content, and action buttons.
func NewDialog(title string, body core.Component, actions ...*Button) *Panel {
	p := NewStack(core.Vertical, 12)
	p.SetAccessibility(core.AccessibilityInfo{Role: core.RoleDialog, Name: title})
	theme := core.DefaultTheme()
	p.Background = theme.PanelAlt
	p.Border, p.BorderWidth = theme.Border, 1
	p.CornerRadius = theme.CornerRadius
	p.Padding = core.All(16)
	titleLbl := NewLabel(title)
	titleLbl.Font = font.Spec{Weight: 700}
	titleLbl.Wrap = true
	p.Add(titleLbl)
	if body != nil {
		body.UIState().SetFlex(1)
		p.Add(body)
	}
	footer := NewStack(core.Horizontal, 8)
	for _, action := range actions {
		if action != nil {
			footer.Add(action)
		}
	}
	p.Add(footer)
	return p
}
