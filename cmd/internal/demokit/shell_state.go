package demokit

import (
	"fmt"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

// ShellState manages shared shell mutations across desktop and mobile demos:
// theme switching, locale switching, display scale, frameless/rounded/autosize
// control groups, accent color propagation, and dynamic tabs.
type ShellState struct {
	Host    *Host
	IsLight bool

	Header       *ui.Panel
	Footer       *ui.Panel
	Tabs         *ui.Tabs
	LangSelect   *ui.SegmentedControl
	ComboScale   *ui.ComboBox
	CodeEditor   *ui.CodeEditor
	ProgressBar  *ui.ProgressBar
	OverlayBadge *ui.Label
	SwatchGrid   *ui.SwatchGrid

	FramelessControls []core.Component
	RoundedControls   []core.Component
	AutoSizeControls  []core.Component

	// OnLocaleApplied is called after a locale switch succeeds.
	OnLocaleApplied func(locale string)
}

// NewShellState initializes a ShellState bound to host.
func NewShellState(host *Host) *ShellState {
	return &ShellState{Host: host}
}

// ActiveTheme returns LightTheme when IsLight is true, otherwise DarkTheme.
func (s *ShellState) ActiveTheme() core.Theme {
	if s.IsLight {
		return s.Host.LightTheme
	}
	return s.Host.DarkTheme
}

// ApplyTheme switches between light and dark themes, updating CodeEditor
// syntax colors, Manager theme, and header/footer styling.
func (s *ShellState) ApplyTheme(light bool) {
	s.IsLight = light
	if light {
		if s.CodeEditor != nil {
			s.CodeEditor.Palette = LightSyntaxPalette()
		}
		if s.Host.Manager != nil {
			s.Host.Manager.SetTheme(s.Host.LightTheme)
		}
		if s.Header != nil {
			s.Header.Background = s.Host.LightTheme.Header
			s.Header.Border = s.Host.LightTheme.Border
		}
		if s.Footer != nil {
			s.Footer.Background = s.Host.LightTheme.Header
			s.Footer.Border = s.Host.LightTheme.Border
		}
		if s.Host.Compact {
			s.Host.Log("Theme -> Mobile Light")
		} else {
			s.Host.Log("Theme switched to Light Theme")
		}
	} else {
		if s.CodeEditor != nil {
			s.CodeEditor.Palette = DarkSyntaxPalette()
		}
		if s.Host.Manager != nil {
			s.Host.Manager.SetTheme(s.Host.DarkTheme)
		}
		if s.Header != nil {
			s.Header.Background = s.Host.DarkTheme.Header
			s.Header.Border = s.Host.DarkTheme.Border
		}
		if s.Footer != nil {
			s.Footer.Background = s.Host.DarkTheme.Header
			s.Footer.Border = s.Host.DarkTheme.Border
		}
		if s.Host.Compact {
			s.Host.Log("Theme -> Mobile Dark")
		} else {
			s.Host.Log("Theme switched to Dark Theme")
		}
	}
}

// ToggleTheme flips between light and dark themes.
func (s *ShellState) ToggleTheme() {
	s.ApplyTheme(!s.IsLight)
}

// SetLanguage validates locale ("en" or "ru"), updates Manager and LangSelect,
// and invokes OnLocaleApplied if registered.
func (s *ShellState) SetLanguage(locale string) {
	if locale != "en" && locale != "ru" {
		locale = "en"
	}
	if s.Host.Manager != nil && s.Host.Manager.Locale() == locale {
		return
	}
	if s.Host.Manager != nil {
		s.Host.Manager.SetLocale(locale)
	}
	if s.LangSelect != nil && s.LangSelect.SelectedID != locale {
		s.LangSelect.SetSelected(locale)
	}
	if s.OnLocaleApplied != nil {
		s.OnLocaleApplied(locale)
	}
	if s.Host.Compact {
		s.Host.Log("Locale -> %s", locale)
	} else {
		s.Host.Log("Locale switched to %q (LanguageManager)", locale)
	}
}

// ToggleLanguage switches between "en" and "ru".
func (s *ShellState) ToggleLanguage() {
	if s.Host.Manager != nil && s.Host.Manager.Locale() == "ru" {
		s.SetLanguage("en")
	} else {
		s.SetLanguage("ru")
	}
}

// SetDisplayScale updates Manager display scale and synchronizes ComboScale.
func (s *ShellState) SetDisplayScale(scale float32) {
	if !(scale > 0 && scale <= 8) {
		scale = 1
	}
	if s.Host.Manager != nil {
		s.Host.Manager.SetDisplayScale(scale)
	}
	if s.ComboScale != nil {
		id := fmt.Sprintf("%.3f", scale)
		if s.ComboScale.SelectedID != id {
			s.ComboScale.SetSelected(id)
		}
	}
	if s.Host.Compact {
		s.Host.Log("DisplayScale -> %.3fx", scale)
	} else {
		s.Host.Log("DisplayScale: %.3fx", scale)
	}
}

// SetFramelessControls toggles Frameless state on all registered controls.
func (s *ShellState) SetFramelessControls(frameless bool) {
	for _, comp := range s.FramelessControls {
		if comp != nil {
			comp.UIState().SetFrameless(frameless)
		}
	}
	if s.Host.Compact {
		s.Host.Log("Frameless = %v", frameless)
	} else {
		s.Host.Log("State.SetFrameless: %v", frameless)
	}
}

// SetCornerRadius updates CornerRadius on both themes and all registered controls.
func (s *ShellState) SetCornerRadius(radius float32) {
	s.Host.DarkTheme.CornerRadius = radius
	s.Host.LightTheme.CornerRadius = radius
	for _, comp := range s.RoundedControls {
		if comp != nil {
			comp.UIState().SetCornerRadius(radius)
		}
	}
	if s.Host.Manager != nil {
		s.Host.Manager.SetTheme(s.ActiveTheme())
	}
	if s.Host.Compact {
		s.Host.Log("CornerRadius -> %.0f px", radius)
	} else {
		s.Host.Log("SetCornerRadius: %.0f px", radius)
	}
}

// SetAutoSize toggles AutoSize on all registered controls and fits them when enabled.
func (s *ShellState) SetAutoSize(enabled bool) {
	for _, comp := range s.AutoSizeControls {
		if comp != nil {
			comp.UIState().SetAutoSize(enabled)
			if enabled {
				comp.UIState().SizeToText()
			}
		}
	}
	if s.Host.Compact {
		s.Host.Log("AutoSize = %v", enabled)
	} else {
		s.Host.Log("SetAutoSize / SizeToText: %v", enabled)
	}
}

// ApplyPickedAccentColor propagates a new accent color across both themes,
// ProgressBar, OverlayBadge (with automatic contrast text), and SwatchGrid.
func (s *ShellState) ApplyPickedAccentColor(c core.Color) {
	hover := core.Color{
		R: min(1, c.R+0.12),
		G: min(1, c.G+0.12),
		B: min(1, c.B+0.12),
		A: c.A,
	}
	s.Host.DarkTheme.Accent = c
	s.Host.DarkTheme.AccentHover = hover
	s.Host.LightTheme.Accent = c
	s.Host.LightTheme.AccentHover = hover
	if s.ProgressBar != nil {
		s.ProgressBar.Fill = c
	}
	if s.OverlayBadge != nil {
		s.OverlayBadge.Background = c.WithAlpha(0.85)
		if 0.2126*c.R+0.7152*c.G+0.0722*c.B > 0.45 {
			s.OverlayBadge.Color = core.RGBA(15, 18, 24, 255)
		} else {
			s.OverlayBadge.Color = core.RGBA(255, 255, 255, 255)
		}
	}
	if s.SwatchGrid != nil {
		s.SwatchGrid.SetSelected(c)
	}
	if s.Host.Manager != nil {
		s.Host.Manager.SetTheme(s.ActiveTheme())
	}
	if !s.Host.StressRunning() {
		if s.Host.Compact {
			s.Host.Log("Accent -> %s", c.HexAlpha())
		} else {
			s.Host.Log("ColorPicker accent color: %s", c.HexAlpha())
		}
	}
}

// OpenDynamicTab opens a new closable tab demonstrating SetDirty and SetNonClosable.
func (s *ShellState) OpenDynamicTab() {
	if s.Tabs == nil {
		return
	}
	mod := int64(100000)
	gap := float32(8)
	if s.Host.Compact {
		mod = 10000
		gap = 10
	}
	id := fmt.Sprintf("dyn-%d", time.Now().UnixNano()%mod)
	content := ui.NewStack(core.Vertical, gap)
	content.Padding = core.All(16)
	var locked bool
	infoLbl := ui.NewLabel("")
	infoLbl.SetLocaleSizePolicy(core.LocaleSizeWrapHeight)
	infoLbl.SetOnLocaleChange(func(lm *core.LanguageManager) {
		infoLbl.SetText(lm.Trf("tab.dyn_info", id))
	})
	btnDirty := ui.NewButtonKey("tab.dyn_dirty", func() {
		s.Tabs.SetDirty(id, true)
	})
	btnLock := ui.NewButtonKey("tab.dyn_lock", func() {
		locked = !locked
		s.Tabs.SetNonClosable(id, locked)
		if s.Host.Compact {
			s.Host.Log("Tab %s locked=%v", id, locked)
		} else {
			s.Host.Log("Tabs.SetNonClosable(%s, %v)", id, locked)
		}
	})
	content.Add(infoLbl, btnDirty, btnLock)
	var icon *core.ImageResource
	if len(s.Host.Icons) > 2 {
		icon = s.Host.Icons[2]
	}
	s.Tabs.Open(ui.Tab{
		ID:      id,
		Title:   s.Host.Trf("tab.dyn_title", id),
		Icon:    icon,
		Content: content,
		Dirty:   true,
	})
}
