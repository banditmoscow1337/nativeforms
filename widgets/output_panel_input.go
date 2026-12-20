package widgets

import (
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/core"
)

func (p *OutputPanel) setScrollFromThumbY(thumbTopY float32, track, thumb core.Rect) {
	travel := core.MaxFloat32(1, (track.H-4)-thumb.H)
	ratio := core.ClampFloat32((thumbTopY-(track.Y+2))/travel, 0, 1)
	nextY := core.ClampFloat32(ratio*p.maxScrollY(), 0, p.maxScrollY())
	p.targetScrollY = nextY
	p.smoothScrolling = false
	if p.scrollY != nextY {
		p.scrollY = nextY
		p.scrollX = core.ClampFloat32(p.scrollX, 0, p.maxScrollX())
		p.syncListOffsetFromScrollY()
		p.InvalidatePaint()
	}
}

func (p *OutputPanel) syncListOffsetFromScrollY() {
	maxY := p.maxScrollY()
	listMax := core.MaxFloat32(0, float32(len(p.lines))*p.List.rowHeight()-p.List.Bounds().H)
	if maxY > 0 {
		p.List.Offset = core.ClampFloat32((p.scrollY/maxY)*listMax, 0, listMax)
	} else {
		p.List.Offset = 0
	}
}

func (p *OutputPanel) insertAtPrompt(s string) {
	if s == "" {
		return
	}
	runes := []rune(p.InputText)
	caret := min(max(0, p.InputCaret), len(runes))
	inRunes := []rune(s)
	updated := make([]rune, 0, len(runes)+len(inRunes))
	updated = append(updated, runes[:caret]...)
	updated = append(updated, inRunes...)
	updated = append(updated, runes[caret:]...)
	p.InputText = string(updated)
	p.InputCaret = caret + len(inRunes)
	p.selAnchor, p.selCaret = OutputTextPos{}, OutputTextPos{}
	p.ScrollToEnd()
}

func (p *OutputPanel) submitPrompt() {
	cmd := p.InputText
	prefix := p.promptPrefixForLastLine()
	if p.partial && len(p.lines) > 0 {
		p.lines[len(p.lines)-1] = prefix + cmd
		p.partial = false
	} else {
		p.lines = append(p.lines, prefix+cmd)
	}
	p.trim()
	if strings.TrimSpace(cmd) != "" {
		if len(p.history) == 0 || p.history[len(p.history)-1] != cmd {
			p.history = append(p.history, cmd)
		}
	}
	p.historyIdx = len(p.history)
	p.InputText = ""
	p.InputCaret = 0
	p.preedit = ""
	p.composing = false
	p.selAnchor, p.selCaret = OutputTextPos{}, OutputTextPos{}
	p.List.ModelChanged()
	p.ScrollToEnd()
	if p.OnCommand != nil {
		p.OnCommand(cmd)
	}
}

func primaryShortcutPrefix() string {
	if runtime.GOOS == "darwin" {
		return "Cmd+"
	}
	return "Ctrl+"
}

func (p *OutputPanel) tr(key, fallback string) string {
	if p.Manager() != nil {
		if lm := p.Manager().LanguageManager(); lm != nil {
			if translated := lm.Tr(key); translated != "" && translated != key {
				return translated
			}
		}
	}
	return fallback
}

func (p *OutputPanel) buildContextMenu(x, y float32) []core.MenuItem {
	mod := primaryShortcutPrefix()
	items := []core.MenuItem{
		{
			ID:       "copy",
			Label:    p.tr("output_panel.copy", "Copy"),
			Shortcut: mod + "C",
			Disabled: !p.HasSelection(),
			Action:   func() { p.Copy() },
		},
		{
			ID:       "copy_all",
			Label:    p.tr("output_panel.copy_all", "Copy All"),
			Disabled: len(p.lines) == 0,
			Action:   func() { p.CopyAll() },
		},
		{
			ID:       "select_all",
			Label:    p.tr("output_panel.select_all", "Select All"),
			Shortcut: mod + "A",
			Disabled: p.displayLineCount() == 0,
			Action:   func() { p.SelectAll() },
		},
	}
	if p.TerminalMode {
		items = append(items, core.MenuItem{
			ID:       "paste",
			Label:    p.tr("output_panel.paste", "Paste"),
			Shortcut: mod + "V",
			Action:   func() { p.Paste() },
		})
	}
	items = append(items,
		core.MenuItem{Separator: true},
		core.MenuItem{
			ID:       "scroll_end",
			Label:    p.tr("output_panel.scroll_end", "Scroll to End"),
			Disabled: len(p.lines) == 0,
			Action:   func() { p.ScrollToEnd() },
		},
		core.MenuItem{
			ID:       "clear",
			Label:    p.tr("output_panel.clear", "Clear"),
			Disabled: len(p.lines) == 0,
			Action:   func() { p.Clear() },
		},
	)
	custom := p.State.BuildContextMenuItems(x, y)
	if len(custom) == 0 && p.List != nil {
		custom = p.List.UIState().BuildContextMenuItems(x, y)
	}
	if len(custom) > 0 {
		items = append(items, core.MenuItem{Separator: true})
		items = append(items, custom...)
	}
	return items
}

// Handle processes touch, pointer, scrollbar, context-menu, IME, clipboard,
// and keyboard events, including terminal prompt editing and command history
// when [OutputPanel.TerminalMode] is enabled. Handle implements [core.Component].
func (p *OutputPanel) Handle(event core.Event) bool {
	if consumed, suppressTap := p.touch.HandleTouch(p, p.Manager(), event, p.maxScrollX() > 0.5, p.maxScrollY() > 0.5, p.applyTouchScroll); consumed || suppressTap {
		p.selecting = false
		return true
	}
	switch event.Type {
	case core.FocusLost:
		p.selecting = false
		p.scrollDrag = false
		p.touch.Cancel()
		p.composing = false
		p.preedit = ""
		p.InvalidatePaint()
		return true
	case core.PointerDown:
		if event.Button == core.MouseRight {
			if p.Manager() != nil {
				items := p.buildContextMenu(event.X, event.Y)
				if len(items) > 0 {
					p.Manager().OpenContextMenu(items, event.X, event.Y)
					return true
				}
			}
			return true
		}
		if event.Button != core.MouseLeft {
			break
		}
		if event.PointerKind != core.PointerTouch {
			track, thumb := p.scrollbarThumbRect()
			if !track.Empty() && track.Contains(event.X, event.Y) {
				p.scrollDrag = true
				if thumb.Contains(event.X, event.Y) {
					p.scrollDragOff = event.Y - thumb.Y
				} else {
					p.scrollDragOff = thumb.H * 0.5
					p.setScrollFromThumbY(event.Y-p.scrollDragOff, track, thumb)
				}
				p.InvalidatePaint()
				return true
			}
		}
		pos := p.posAt(event.X, event.Y)
		switch updateClickCount(event, &p.lastClick, &p.lastPoint, &p.clicks) {
		case 2:
			lineRunes := []rune(p.displayLine(pos.Line))
			ws, we := selectedWord(lineRunes, min(pos.Col, len(lineRunes)))
			p.selAnchor = OutputTextPos{Line: pos.Line, Col: ws}
			p.selCaret = OutputTextPos{Line: pos.Line, Col: we}
			p.selecting = false
		case 3:
			lineLen := utf8.RuneCountInString(p.displayLine(pos.Line))
			p.selAnchor = OutputTextPos{Line: pos.Line, Col: 0}
			p.selCaret = OutputTextPos{Line: pos.Line, Col: lineLen}
			p.selecting = false
		default:
			if event.Mods&core.ModShift != 0 {
				p.selCaret = pos
			} else {
				p.selAnchor = pos
				p.selCaret = pos
			}
			p.selecting = event.PointerKind != core.PointerTouch
		}
		p.InvalidatePaint()
		return true
	case core.PointerMove:
		if event.PointerKind == core.PointerTouch {
			return false
		}
		track, thumb := p.scrollbarThumbRect()
		hover := !track.Empty() && track.Contains(event.X, event.Y)
		if hover != p.scrollHover {
			p.scrollHover = hover
			p.InvalidatePaint()
		}
		if p.scrollDrag {
			if !track.Empty() {
				p.setScrollFromThumbY(event.Y-p.scrollDragOff, track, thumb)
			}
			return true
		}
		if p.selecting && p.Pressed() {
			view := p.contentRect()
			if event.Y < view.Y {
				p.scrollY = core.ClampFloat32(p.scrollY-(view.Y-event.Y)*0.5, 0, p.maxScrollY())
				p.targetScrollY = p.scrollY
			} else if event.Y > view.Y+view.H {
				p.scrollY = core.ClampFloat32(p.scrollY+(event.Y-view.Y-view.H)*0.5, 0, p.maxScrollY())
				p.targetScrollY = p.scrollY
			}
			p.selCaret = p.posAt(event.X, event.Y)
			p.InvalidatePaint()
			return true
		}
	case core.PointerUp:
		if event.Button == core.MouseLeft {
			wasDrag := p.scrollDrag || p.selecting
			p.scrollDrag = false
			p.selecting = false
			if wasDrag {
				p.InvalidatePaint()
				return true
			}
		}
	case core.PointerScroll:
		p.touch.Cancel()
		beforeX, beforeY := p.scrollX, p.scrollY
		maxY := p.maxScrollY()
		maxX := p.maxScrollX()
		if !p.smoothScrolling {
			p.targetScrollY = p.scrollY
		}
		p.targetScrollY = core.ClampFloat32(p.targetScrollY-event.Scroll.Y*48, 0, maxY)
		p.scrollX = core.ClampFloat32(p.scrollX-event.Scroll.X*40, 0, maxX)
		if p.Manager() == nil {
			p.scrollY = p.targetScrollY
			p.smoothScrolling = false
		} else {
			p.scrollY = core.ClampFloat32(p.scrollY+(p.targetScrollY-p.scrollY)*0.42, 0, maxY)
			p.smoothScrolling = absFloat32(p.targetScrollY-p.scrollY) > 0.35
		}
		p.syncListOffsetFromScrollY()
		if beforeX != p.scrollX || beforeY != p.scrollY || p.smoothScrolling {
			p.InvalidatePaint()
			return true
		}
	case core.CompositionStart:
		if p.TerminalMode {
			p.composing = true
			p.preedit = ""
			p.InvalidatePaint()
			return true
		}
	case core.CompositionUpdate:
		if p.TerminalMode {
			p.composing = true
			p.preedit = event.Text
			p.InvalidatePaint()
			return true
		}
	case core.CompositionEnd:
		if p.TerminalMode {
			p.composing = false
			p.preedit = ""
			if event.Text != "" {
				p.insertAtPrompt(event.Text)
			}
			p.InvalidatePaint()
			return true
		}
	case core.TextInput:
		if p.TerminalMode && event.Rune >= 32 && event.Rune != 127 {
			p.insertAtPrompt(string(event.Rune))
			return true
		}
	case core.KeyDown:
		mod := event.Mods&(core.ModControl|core.ModSuper) != 0
		if mod {
			switch event.Key {
			case core.KeyC:
				if p.HasSelection() {
					p.Copy()
					return true
				}
				if p.TerminalMode && event.Mods&core.ModControl != 0 && p.OnInterrupt != nil {
					p.OnInterrupt()
					return true
				}
				p.CopyAll()
				return true
			case core.KeyA:
				p.SelectAll()
				return true
			case core.KeyV:
				if p.TerminalMode {
					p.Paste()
					return true
				}
			case core.KeyL:
				if p.TerminalMode {
					p.Clear()
					return true
				}
			}
		}
		if p.TerminalMode && !mod {
			runes := []rune(p.InputText)
			caret := min(max(0, p.InputCaret), len(runes))
			switch event.Key {
			case core.KeyEnter:
				p.submitPrompt()
				return true
			case core.KeyBackspace:
				if caret > 0 {
					p.InputText = string(append(runes[:caret-1], runes[caret:]...))
					p.InputCaret = caret - 1
					p.ScrollToEnd()
				}
				return true
			case core.KeyDelete:
				if caret < len(runes) {
					p.InputText = string(append(runes[:caret], runes[caret+1:]...))
					p.InputCaret = caret
					p.ScrollToEnd()
				}
				return true
			case core.KeyLeftArrow:
				if caret > 0 {
					p.InputCaret = caret - 1
					p.InvalidatePaint()
				}
				return true
			case core.KeyRightArrow:
				if caret < len(runes) {
					p.InputCaret = caret + 1
					p.InvalidatePaint()
				}
				return true
			case core.KeyHome:
				p.InputCaret = 0
				p.InvalidatePaint()
				return true
			case core.KeyEnd:
				p.InputCaret = len(runes)
				p.InvalidatePaint()
				return true
			case core.KeyUpArrow:
				if len(p.history) > 0 {
					if p.historyIdx > 0 {
						p.historyIdx--
					}
					p.InputText = p.history[p.historyIdx]
					p.InputCaret = utf8.RuneCountInString(p.InputText)
					p.ScrollToEnd()
				}
				return true
			case core.KeyDownArrow:
				if len(p.history) > 0 {
					if p.historyIdx < len(p.history)-1 {
						p.historyIdx++
						p.InputText = p.history[p.historyIdx]
					} else {
						p.historyIdx = len(p.history)
						p.InputText = ""
					}
					p.InputCaret = utf8.RuneCountInString(p.InputText)
					p.ScrollToEnd()
				}
				return true
			}
			// Swallow printable keystrokes so global shortcuts without modifiers do not steal terminal typing
			if event.Key == core.KeySpace || (event.Key >= core.KeyA && event.Key <= core.KeySlash) {
				return true
			}
		}
		switch event.Key {
		case core.KeyPageUp:
			p.smoothScrolling = false
			p.scrollY = core.ClampFloat32(p.scrollY-core.MaxFloat32(40, p.contentRect().H-p.visualLineHeight()), 0, p.maxScrollY())
			p.targetScrollY = p.scrollY
			p.syncListOffsetFromScrollY()
			p.InvalidatePaint()
			return true
		case core.KeyPageDown:
			p.smoothScrolling = false
			p.scrollY = core.ClampFloat32(p.scrollY+core.MaxFloat32(40, p.contentRect().H-p.visualLineHeight()), 0, p.maxScrollY())
			p.targetScrollY = p.scrollY
			p.syncListOffsetFromScrollY()
			p.InvalidatePaint()
			return true
		}
	}
	return p.State.Handle(event)
}

// TextInputSnapshot returns the current prompt text and caret state for IME
// integration when TerminalMode is enabled.
func (p *OutputPanel) TextInputSnapshot(maxBytes int) (core.TextInputState, bool) {
	if !p.TerminalMode {
		return core.TextInputState{}, false
	}
	byteCaret := core.TextByteOffset(p.InputText, p.InputCaret)
	return core.TextInputState{
		Text:      p.InputText,
		Cursor:    byteCaret,
		Anchor:    byteCaret,
		Base:      0,
		UTF16Base: 0,
		Multiline: false,
	}, true
}

// ReplaceTextRange replaces the UTF-8 byte range [start, end) in
// [OutputPanel.InputText] with value and scrolls to the end when
// [OutputPanel.TerminalMode] is enabled. It returns false when terminal mode
// is disabled or value is not valid UTF-8, and implements [core.TextInputClient].
func (p *OutputPanel) ReplaceTextRange(start, end int, value string) bool {
	if !p.TerminalMode || !utf8.ValidString(value) {
		return false
	}
	start = min(max(0, start), len(p.InputText))
	end = min(max(start, end), len(p.InputText))
	p.InputText = p.InputText[:start] + value + p.InputText[end:]
	p.InputCaret = utf8.RuneCountInString(p.InputText[:start+len(value)])
	p.ScrollToEnd()
	return true
}

// SelectTextRange moves [OutputPanel.InputCaret] to the end of the UTF-8 byte
// range [start, end) and invalidates paint when [OutputPanel.TerminalMode] is
// enabled. It implements [core.TextInputClient].
func (p *OutputPanel) SelectTextRange(start, end int) bool {
	if !p.TerminalMode {
		return false
	}
	end = min(max(0, end), len(p.InputText))
	p.InputCaret = utf8.RuneCountInString(p.InputText[:end])
	p.InvalidatePaint()
	return true
}

// CaretRect returns the terminal prompt caret rectangle in window coordinates.
// It implements [core.TextInputClient].
func (p *OutputPanel) CaretRect() core.Rect {
	view := p.contentRect()
	h := p.visualLineHeight()
	promptIdx := max(0, p.promptLineIndex())
	lineText := p.displayLine(promptIdx)
	prefixRunes := utf8.RuneCountInString(p.promptPrefixForLastLine())
	caretCol := prefixRunes + min(max(0, p.InputCaret), utf8.RuneCountInString(p.InputText))
	cx := view.X - p.scrollX + p.colX(lineText, caretCol, p.fontSpec())
	cy := view.Y + float32(promptIdx)*h - p.scrollY
	return core.Rect{X: cx, Y: cy, W: 2, H: h}
}

// TextInputComposing reports whether an IME composition session is active on
// the terminal prompt. It implements [core.TextInputClient].
func (p *OutputPanel) TextInputComposing() bool { return p.composing }

// ResetCaretBlink makes the terminal prompt caret immediately visible and
// invalidates paint. It implements [core.TextInputClient].
func (p *OutputPanel) ResetCaretBlink() { p.caretVisible = true; p.InvalidatePaint() }

// BlinkCaret toggles the terminal prompt caret visibility and invalidates
// paint. It implements [core.TextInputClient].
func (p *OutputPanel) BlinkCaret() { p.caretVisible = !p.caretVisible; p.InvalidatePaint() }
