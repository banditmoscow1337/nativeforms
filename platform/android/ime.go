package android

import (
	"unicode/utf8"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func (a *App) syncInputMethod() {
	if a.host == nil {
		return
	}
	state, ok := a.manager.TextInputState()
	inputType := InputTypeText
	if ok {
		if state.Password {
			inputType = InputTypePassword
		} else if state.Multiline {
			inputType = InputTypeMultiline
		}
	}

	a.mu.Lock()
	kbChanged := a.keyboardVisible != ok || (ok && a.lastInputType != inputType)
	a.keyboardVisible = ok
	a.lastInputType = inputType
	if !ok {
		a.composing = false
		a.composingText = ""
	}
	caretChanged := ok && state.Caret != a.lastCaret
	if ok {
		a.lastCaret = state.Caret
	}
	scale := a.renderScaleLocked()
	a.mu.Unlock()

	if kbChanged {
		a.host.SetKeyboardVisible(ok, inputType)
	}
	if caretChanged {
		a.host.UpdateCursorRect(
			state.Caret.X*scale,
			state.Caret.Y*scale,
			state.Caret.W*scale,
			state.Caret.H*scale,
		)
	}
}

// OnCommitText commits text from Android InputConnection.commitText.
func (b *Bridge) OnCommitText(text string) {
	if b == nil || b.app == nil || b.app.closed.Load() || !utf8.ValidString(text) {
		return
	}
	a := b.app
	a.mu.Lock()
	wasComposing := a.composing
	a.composing = false
	a.composingText = ""
	a.mu.Unlock()

	if wasComposing {
		a.manager.HandleEvent(ui.Event{Type: ui.CompositionEnd})
	}
	if !a.manager.CommitTextInput(0, 0, text) {
		for _, r := range text {
			a.manager.HandleEvent(ui.Event{Type: ui.TextInput, Rune: r, Text: string(r)})
		}
	}
	a.syncInputMethod()
	a.requestFrame()
}

// OnSetComposing updates the active IME composition from InputConnection.setComposingText.
// Following Android's InputConnection.setComposingText(text, newCursorPosition) contract,
// newCursorPosition > 0 places the caret at the end of the composing text and <= 0 at the start.
func (b *Bridge) OnSetComposing(text string, newCursorPosition int32) {
	if b == nil || b.app == nil || b.app.closed.Load() || !utf8.ValidString(text) {
		return
	}
	a := b.app
	runeCount := utf8.RuneCountInString(text)
	cursor := 0
	if newCursorPosition > 0 {
		cursor = runeCount
	}

	a.mu.Lock()
	a.composing = text != ""
	a.composingText = text
	a.mu.Unlock()

	a.manager.HandleEvent(ui.Event{
		Type:                 ui.CompositionUpdate,
		Text:                 text,
		CompositionCursor:    cursor,
		CompositionAnchor:    cursor,
		CompositionSelection: true,
	})
	a.syncInputMethod()
	a.requestFrame()
}

// OnFinishComposing finalizes and commits the active IME composition from
// InputConnection.finishComposingText.
func (b *Bridge) OnFinishComposing() {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return
	}
	a := b.app
	a.mu.Lock()
	committed := ""
	if a.composing {
		committed = a.composingText
		a.composing = false
		a.composingText = ""
	}
	a.mu.Unlock()

	a.manager.HandleEvent(ui.Event{Type: ui.CompositionEnd, Text: committed})
	a.syncInputMethod()
	a.requestFrame()
}

// OnDeleteSurrounding deletes UTF-16 code units before/after the caret from
// InputConnection.deleteSurroundingText.
func (b *Bridge) OnDeleteSurrounding(beforeLength, afterLength int32) {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return
	}
	if beforeLength < 0 {
		beforeLength = 0
	}
	if afterLength < 0 {
		afterLength = 0
	}
	a := b.app
	a.mu.Lock()
	wasComposing := a.composing
	a.composing = false
	a.composingText = ""
	a.mu.Unlock()
	if wasComposing {
		a.manager.HandleEvent(ui.Event{Type: ui.CompositionEnd})
	}

	state, ok := a.manager.TextInputState()
	if !ok {
		return
	}
	selStart := min(state.Cursor, state.Anchor)
	selEnd := max(state.Cursor, state.Anchor)
	beforeBytes := trailingUTF16Bytes(state.Text[:selStart], int(beforeLength))
	afterBytes := leadingUTF16Bytes(state.Text[selEnd:], int(afterLength))
	if beforeBytes > 0 || afterBytes > 0 || selStart != selEnd {
		a.manager.DeleteSurroundingText(beforeBytes, afterBytes)
		a.syncInputMethod()
		a.requestFrame()
	}
}

// OnSetSelection moves the caret/selection from InputConnection.setSelection (absolute UTF-16 offsets).
func (b *Bridge) OnSetSelection(start, end int32) {
	if b == nil || b.app == nil || b.app.closed.Load() {
		return
	}
	a := b.app
	state, ok := a.manager.TextInputState()
	if !ok {
		return
	}
	startByte := state.Base + utf16ToByteOffset(state.Text, int(start)-state.UTF16Base)
	endByte := state.Base + utf16ToByteOffset(state.Text, int(end)-state.UTF16Base)
	if startByte > endByte {
		startByte, endByte = endByte, startByte
	}
	if a.manager.SelectTextRange(startByte, endByte) {
		a.syncInputMethod()
		a.requestFrame()
	}
}

// GetTextBeforeCursor returns up to maxLen UTF-16 code units preceding the selection.
func (b *Bridge) GetTextBeforeCursor(maxLen int32) string {
	if b == nil || b.app == nil || maxLen <= 0 {
		return ""
	}
	state, ok := b.app.manager.TextInputState()
	if !ok || state.Password {
		return ""
	}
	selStart := min(state.Cursor, state.Anchor)
	prefix := state.Text[:selStart]
	n := trailingUTF16Bytes(prefix, int(maxLen))
	return prefix[len(prefix)-n:]
}

// GetTextAfterCursor returns up to maxLen UTF-16 code units following the selection.
func (b *Bridge) GetTextAfterCursor(maxLen int32) string {
	if b == nil || b.app == nil || maxLen <= 0 {
		return ""
	}
	state, ok := b.app.manager.TextInputState()
	if !ok || state.Password {
		return ""
	}
	selEnd := max(state.Cursor, state.Anchor)
	suffix := state.Text[selEnd:]
	n := leadingUTF16Bytes(suffix, int(maxLen))
	return suffix[:n]
}

// GetSelectedText returns the currently selected text for InputConnection.getSelectedText.
func (b *Bridge) GetSelectedText() string {
	if b == nil || b.app == nil {
		return ""
	}
	state, ok := b.app.manager.TextInputState()
	if !ok || state.Password {
		return ""
	}
	selStart := min(state.Cursor, state.Anchor)
	selEnd := max(state.Cursor, state.Anchor)
	if selStart == selEnd {
		return ""
	}
	return state.Text[selStart:selEnd]
}

// GetSelectionStart returns the absolute UTF-16 start offset of the current selection
// (taking UTF16Base into account), or -1 if no text input client is focused.
func (b *Bridge) GetSelectionStart() int32 {
	if b == nil || b.app == nil {
		return -1
	}
	state, ok := b.app.manager.TextInputState()
	if !ok {
		return -1
	}
	if state.Password {
		return 0
	}
	selStart := min(state.Cursor, state.Anchor)
	return int32(state.UTF16Base + ui.UTF16Units(state.Text[:selStart]))
}

// GetSelectionEnd returns the absolute UTF-16 end offset of the current selection
// (taking UTF16Base into account), or -1 if no text input client is focused.
func (b *Bridge) GetSelectionEnd() int32 {
	if b == nil || b.app == nil {
		return -1
	}
	state, ok := b.app.manager.TextInputState()
	if !ok {
		return -1
	}
	if state.Password {
		return 0
	}
	selEnd := max(state.Cursor, state.Anchor)
	return int32(state.UTF16Base + ui.UTF16Units(state.Text[:selEnd]))
}

func leadingUTF16Bytes(s string, maxUnits int) int {
	if maxUnits <= 0 || len(s) == 0 {
		return 0
	}
	units := 0
	for off, r := range s {
		u := 1
		if r > 0xffff {
			u = 2
		}
		if units+u > maxUnits {
			return off
		}
		units += u
	}
	return len(s)
}

func trailingUTF16Bytes(s string, maxUnits int) int {
	if maxUnits <= 0 || len(s) == 0 {
		return 0
	}
	units := 0
	end := len(s)
	for end > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:end])
		u := 1
		if r > 0xffff {
			u = 2
		}
		if units+u > maxUnits {
			break
		}
		units += u
		end -= size
	}
	return len(s) - end
}

func utf16ToByteOffset(s string, targetUnits int) int {
	if targetUnits <= 0 {
		return 0
	}
	units := 0
	for off, r := range s {
		if units >= targetUnits {
			return off
		}
		units++
		if r > 0xffff {
			units++
		}
	}
	return len(s)
}
