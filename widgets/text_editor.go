package widgets

import (
	"unicode"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/font"
)

// TextEditor stores editable text state, caret/selection offsets, and undo/redo history.
type TextEditor struct {
	Text                        string
	Caret, Anchor               int
	Preedit                     string
	PreeditCaret, PreeditAnchor int
	undo, redo                  []editSnapshot
	Limit                       int
	UndoByteLimit               int
	version                     uint64
	lastEdit                    textEdit
}

type textEdit struct {
	base, version uint64
	start, end    int // rune offsets in the previous text
	insert        string
}

type editSnapshot struct {
	text          string
	caret, anchor int
}

// NewTextEditor creates a [TextEditor] initialized with text.
func NewTextEditor(text string) *TextEditor {
	n := utf8.RuneCountInString(text)
	return &TextEditor{Text: text, Caret: n, Anchor: n}
}

// SetText replaces the buffer text, moves the caret to the end, and clears undo/redo history.
func (e *TextEditor) SetText(text string) {
	e.version++
	e.lastEdit = textEdit{}
	e.Text = text
	e.Caret = utf8.RuneCountInString(text)
	e.Anchor = e.Caret
	e.Preedit = ""
	e.undo = nil
	e.redo = nil
}

func (e *TextEditor) selection() (int, int) {
	return min(e.Anchor, e.Caret), max(e.Anchor, e.Caret)
}

// Selection returns the currently selected text substring.
func (e *TextEditor) Selection() string {
	a, b := e.selection()
	r := []rune(e.Text)
	a = min(max(a, 0), len(r))
	b = min(max(b, a), len(r))
	return string(r[a:b])
}

// SelectAll selects the entire text buffer.
func (e *TextEditor) SelectAll() { e.Anchor = 0; e.Caret = utf8.RuneCountInString(e.Text) }

func (e *TextEditor) moveRunes(r []rune, to int, extend bool) {
	to = font.NearestGrapheme(r, min(max(to, 0), len(r)))
	e.Caret = to
	if !extend {
		e.Anchor = to
	}
}

// Move moves [TextEditor.Caret] to rune offset to (snapped to the nearest grapheme), optionally extending the selection.
func (e *TextEditor) Move(to int, extend bool) {
	e.moveRunes([]rune(e.Text), to, extend)
}

// Step moves the caret left (direction < 0) or right by one grapheme or word, optionally extending the selection.
func (e *TextEditor) Step(direction int, word, extend bool) {
	r := []rune(e.Text)
	if !extend && e.Caret != e.Anchor && !word {
		a, b := e.selection()
		if direction < 0 {
			e.moveRunes(r, a, false)
		} else {
			e.moveRunes(r, b, false)
		}
		return
	}
	if word {
		e.moveRunes(r, wordBoundary(r, e.Caret, direction), extend)
		return
	}
	if direction < 0 {
		e.moveRunes(r, font.PreviousGrapheme(r, e.Caret), extend)
	} else {
		e.moveRunes(r, font.NextGrapheme(r, e.Caret), extend)
	}
}

func (e *TextEditor) replaceRunes(r []rune, value string) bool {
	a, b := e.selection()
	a = min(max(a, 0), len(r))
	b = min(max(b, a), len(r))
	if a == b && value == "" {
		return false
	}
	updated := string(r[:a]) + value + string(r[b:])
	if updated == e.Text {
		return false
	}
	e.record()
	base := e.version
	e.version++
	e.lastEdit = textEdit{base: base, version: e.version, start: a, end: b, insert: value}
	e.Text = updated
	e.Caret = a + utf8.RuneCountInString(value)
	updatedRunes := []rune(updated)
	if !font.GraphemeBreak(updatedRunes, e.Caret) {
		e.Caret = font.NextGrapheme(updatedRunes, e.Caret)
	}
	e.Anchor = e.Caret
	e.Preedit = ""
	return true
}

// Replace replaces the active selection with value, recording an undo snapshot, and returns true if the text changed.
func (e *TextEditor) Replace(value string) bool {
	return e.replaceRunes([]rune(e.Text), value)
}

// Delete removes the active selection or the adjacent grapheme/word and returns true if the text changed.
func (e *TextEditor) Delete(backward, word bool) bool {
	r := []rune(e.Text)
	if e.Caret == e.Anchor {
		pos := e.Caret
		if word {
			dir := 1
			if backward {
				dir = -1
			}
			pos = wordBoundary(r, pos, dir)
		} else if backward {
			pos = font.PreviousGrapheme(r, pos)
		} else {
			pos = font.NextGrapheme(r, pos)
		}
		e.Anchor = pos
	}
	return e.replaceRunes(r, "")
}

func (e *TextEditor) record() {
	limit := e.Limit
	if limit <= 0 {
		limit = 128
	}
	e.undo = append(e.undo, editSnapshot{e.Text, e.Caret, e.Anchor})
	e.trimHistory(&e.undo, limit)
	e.redo = nil
	e.trimByteBudget()
}

func (e *TextEditor) trimHistory(history *[]editSnapshot, limit int) {
	for len(*history) > limit {
		dropOldestSnapshot(history)
	}
}

func dropOldestSnapshot(history *[]editSnapshot) {
	copy((*history)[0:], (*history)[1:])
	(*history)[len(*history)-1] = editSnapshot{}
	*history = (*history)[:len(*history)-1]
}

func (e *TextEditor) trimByteBudget() {
	byteLimit := e.UndoByteLimit
	if byteLimit <= 0 {
		byteLimit = 8 << 20
	}
	used := 0
	for _, snapshot := range e.undo {
		used += len(snapshot.text)
	}
	for _, snapshot := range e.redo {
		used += len(snapshot.text)
	}
	for used > byteLimit {
		if len(e.redo) > 0 {
			used -= len(e.redo[0].text)
			dropOldestSnapshot(&e.redo)
		} else if len(e.undo) > 0 {
			used -= len(e.undo[0].text)
			dropOldestSnapshot(&e.undo)
		} else {
			break
		}
	}
}

// Undo restores the previous edit snapshot, returning false if the undo stack is empty.
func (e *TextEditor) Undo() bool { return e.restore(&e.undo, &e.redo) }

// Redo reapplies the most recently undone edit snapshot, returning false if the redo stack is empty.
func (e *TextEditor) Redo() bool { return e.restore(&e.redo, &e.undo) }
func (e *TextEditor) restore(from, to *[]editSnapshot) bool {
	if len(*from) == 0 {
		return false
	}
	*to = append(*to, editSnapshot{e.Text, e.Caret, e.Anchor})
	limit := e.Limit
	if limit <= 0 {
		limit = 128
	}
	last := len(*from) - 1
	s := (*from)[last]
	(*from)[last] = editSnapshot{}
	*from = (*from)[:last]
	e.trimHistory(to, limit)
	e.trimByteBudget()
	e.Text, e.Caret, e.Anchor = s.text, s.caret, s.anchor
	e.version++
	e.lastEdit = textEdit{}
	e.Preedit = ""
	return true
}

// CommitComposition clears [TextEditor.Preedit] and inserts value at the active selection.
func (e *TextEditor) CommitComposition(value string) bool {
	e.Preedit = ""
	return e.Replace(value)
}

func wordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_'
}
func wordBoundary(r []rune, at, direction int) int {
	at = min(max(at, 0), len(r))
	if direction < 0 {
		for at > 0 && !wordRune(r[at-1]) {
			at--
		}
		for at > 0 && wordRune(r[at-1]) {
			at--
		}
		return font.NearestGrapheme(r, at)
	}
	for at < len(r) && !wordRune(r[at]) {
		at++
	}
	for at < len(r) && wordRune(r[at]) {
		at++
	}
	return font.NearestGrapheme(r, at)
}
