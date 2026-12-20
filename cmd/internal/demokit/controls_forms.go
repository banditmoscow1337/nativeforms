package demokit

import (
	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (c *ControlsSuite) initFormsAndPickers() {
	h := c.Host

	c.ColorPicker = ui.NewColorPicker("", h.DarkTheme.Accent, func(col core.Color) {
		if c.Shell != nil {
			c.Shell.ApplyPickedAccentColor(col)
		}
	})
	c.ColorPicker.SetTextKey("ctrl.colorpicker")
	if h.Compact {
		c.ColorPicker.SetCornerRadius(10)
	} else {
		c.ColorPicker.SetCornerRadius(8)
		c.ColorPicker.SetTooltipKey("ctrl.tip_colorpicker")
	}

	c.CompactPicker = ui.NewCompactColorPicker("", core.RGBA(52, 120, 226, 255), func(col core.Color) {
		if c.AutoSizeLabel != nil {
			c.AutoSizeLabel.Background = col.WithAlpha(0.45)
			if h.Manager != nil {
				h.Manager.InvalidatePaint()
			}
		}
		if h.Compact {
			h.Log("CompactColorPicker: %s", col.HexAlpha())
		} else {
			h.Log("Compact ColorPicker selected color: %s", col.HexAlpha())
		}
	})
	c.CompactPicker.SetTextKey("ctrl.compact_picker")
	if h.Compact {
		c.CompactPicker.SetCornerRadius(8)
	} else {
		c.CompactPicker.SetCornerRadius(6)
		c.CompactPicker.SetTooltipKey("form.tip_popup_color")
	}

	c.Form = ui.NewLocalizedForm()

	c.AutoSizeField = ui.NewTextField("", func(s string) {
		if h.Compact {
			h.Log("AutoField (%d): %q", len(s), s)
		} else {
			h.Log("AutoSize TextField (%d chars): %q", len(s), s)
		}
	})
	c.AutoSizeField.SetTextKey("form.val_autofield")
	c.AutoSizeField.SetPlaceholderKey("form.ph_autofield")
	c.AutoSizeField.SetAutoSize(true)
	if !h.Compact {
		c.AutoSizeField.SetCornerRadius(6)
	}

	c.ValidField = ui.NewTextField("12345", func(s string) {
		if h.Compact {
			h.Log("Digits: %q", s)
		} else {
			h.Log("Digits field: %q", s)
		}
	})
	c.ValidField.SetPlaceholderKey("form.ph_digits")
	c.ValidField.Validate = func(next string) bool {
		for _, r := range next {
			if r < '0' || r > '9' {
				return false
			}
		}
		return true
	}
	c.ValidField.OnSubmit = func(s string) {
		if h.Manager != nil {
			if h.Compact {
				h.Manager.Notifyf("Submitted: %s", s)
			} else {
				h.Manager.Notifyf("Submitted value: %s", s)
			}
		}
	}

	c.PasswordField = ui.NewTextField("secret2026", nil)
	c.PasswordField.Password = true
	c.PasswordField.SetPlaceholderKey("form.ph_password")

	c.ReadOnlyField = ui.NewTextField("", nil)
	c.ReadOnlyField.ReadOnly = true
	c.ReadOnlyField.SetTextKey("form.val_readonly")

	if !h.Compact {
		c.Form.AddLocalizedRow("form.lbl_popup_color", c.CompactPicker)
	}
	c.Form.AddLocalizedRow("form.lbl_autofield", c.AutoSizeField)
	lblDigits := c.Form.AddLocalizedRow("form.lbl_digits", c.ValidField)
	c.Form.AddLocalizedRow("form.lbl_password", c.PasswordField)
	c.Form.AddLocalizedRow("form.lbl_readonly", c.ReadOnlyField)

	a11yInfo := core.AccessibilityInfo{
		Role:       core.RoleTextField,
		LabelledBy: lblDigits,
	}
	if !h.Compact {
		a11yInfo.Description = h.Tr("form.a11y_digits")
	}
	c.ValidField.UIState().SetAccessibility(a11yInfo)

	c.NotesArea = ui.NewTextArea("", func(_ string) {
		if c.Shell != nil && c.Shell.Tabs != nil {
			c.Shell.Tabs.SetDirty("controls", true)
		}
	})
	c.NotesArea.SetTextKey("form.val_notes")
	c.NotesArea.Editor().Limit = 64
	if h.Compact {
		c.NotesArea.UIState().SetPreferredSize(core.Vec2{X: 300, Y: 96})
	} else {
		c.NotesArea.Editor().UndoByteLimit = 2 << 20
		c.NotesArea.UIState().SetPreferredSize(core.Vec2{X: 360, Y: 90})
	}
}

// BuildFormsSection returns the color pickers, localized form, and notes area.
func (c *ControlsSuite) BuildFormsSection() []core.Component {
	if c.Host.Compact {
		return []core.Component{
			c.ColorPicker,
			c.CompactPicker,
			ui.NewSeparator(),
			c.Form,
			c.NotesArea,
		}
	}
	return []core.Component{
		c.ColorPicker,
		ui.NewSeparator(),
		c.Form,
		c.NotesArea,
	}
}
