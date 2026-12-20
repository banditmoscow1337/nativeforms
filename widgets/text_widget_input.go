package widgets

import (
	"time"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

func (f *TextField) positionAt(x, y float32) int {
	inner, r, lines, h := f.textGeometry()
	row := min(max(int((y-inner.Y+f.scrollY)/h), 0), len(lines)-1)
	line := lines[row]
	local := x - inner.X + f.scrollX
	text := string(r[line.start:line.end])
	positions := f.CaretPositions(text, f.fontSpec())
	best, distance := line.start, float32(1e30)
	for at := line.start; ; at = font.NextGrapheme(r, at) {
		x := positions[at-line.start]
		if d := absFloat32(local - x); d < distance {
			best, distance = at, d
		}
		if at >= line.end {
			break
		}
	}
	return best
}

func updateClickCount(event core.Event, lastClick *time.Time, lastPoint *core.Vec2, clicks *int) int {
	point := core.Vec2{X: event.X, Y: event.Y}
	if event.Clicks > 0 {
		*clicks = event.Clicks
	} else if time.Since(*lastClick) < 500*time.Millisecond &&
		absFloat32(point.X-lastPoint.X) < 5 && absFloat32(point.Y-lastPoint.Y) < 5 {
		*clicks = *clicks%3 + 1
	} else {
		*clicks = 1
	}
	*lastClick, *lastPoint = time.Now(), point
	return *clicks
}

func handleEditorClipboardShortcut(manager *core.Manager, key core.Key, canCopy, canModify bool, selected func() string, replace func(string)) bool {
	var read func() (string, error)
	var write func(string) error
	if manager != nil {
		read, write = manager.ClipboardHandlers()
	}
	switch key {
	case core.KeyC:
		if canCopy && write != nil {
			_ = write(selected())
		}
		return true
	case core.KeyX:
		if canCopy && canModify && write != nil {
			if sel := selected(); sel != "" && write(sel) == nil {
				replace("")
			}
		}
		return true
	case core.KeyV:
		if canModify && read != nil {
			if value, err := read(); err == nil {
				replace(value)
			}
		}
		return true
	}
	return false
}

// BuildContextMenu returns the context menu items for a TextField / TextArea.
func (f *TextField) BuildContextMenu() []core.MenuItem {
	f.syncExternal()
	if custom := f.State.BuildContextMenuItems(0, 0); len(custom) > 0 {
		return custom
	}
	e := f.editor
	a, b := e.selection()
	hasSel := a < b
	canCopy := !f.Password && hasSel
	canModify := !f.ReadOnly

	return []core.MenuItem{
		{
			ID:       "cut",
			Label:    "Cut",
			Shortcut: "Ctrl+X",
			Disabled: !canCopy || !canModify,
			Action: func() {
				handleEditorClipboardShortcut(f.Manager(), core.KeyX, !f.Password, !f.ReadOnly, e.Selection, func(s string) { f.insert(s) })
			},
		},
		{
			ID:       "copy",
			Label:    "Copy",
			Shortcut: "Ctrl+C",
			Disabled: !canCopy,
			Action: func() {
				handleEditorClipboardShortcut(f.Manager(), core.KeyC, !f.Password, !f.ReadOnly, e.Selection, func(s string) { f.insert(s) })
			},
		},
		{
			ID:       "paste",
			Label:    "Paste",
			Shortcut: "Ctrl+V",
			Disabled: !canModify,
			Action: func() {
				handleEditorClipboardShortcut(f.Manager(), core.KeyV, !f.Password, !f.ReadOnly, e.Selection, func(s string) { f.insert(s) })
			},
		},
		{
			ID:       "select_all",
			Label:    "Select All",
			Shortcut: "Ctrl+A",
			Disabled: len(e.Text) == 0,
			Action: func() {
				e.SelectAll()
				f.moved()
			},
		},
		{Separator: true},
		{
			ID:       "undo",
			Label:    "Undo",
			Shortcut: "Ctrl+Z",
			Disabled: !canModify || len(e.undo) == 0,
			Action: func() {
				if !f.ReadOnly && e.Undo() {
					f.changed()
				}
			},
		},
		{
			ID:       "redo",
			Label:    "Redo",
			Shortcut: "Ctrl+Y",
			Disabled: !canModify || len(e.redo) == 0,
			Action: func() {
				if !f.ReadOnly && e.Redo() {
					f.changed()
				}
			},
		},
	}
}

// OpenContextMenu opens the TextField's context menu at (x, y).
func (f *TextField) OpenContextMenu(x, y float32) core.PopupID {
	if f.Manager() == nil || !f.Enabled() {
		return 0
	}
	items := f.BuildContextMenu()
	if len(items) == 0 {
		return 0
	}
	return f.Manager().OpenContextMenu(items, x, y)
}

func (f *TextField) closeSelectionMenu() {
	if f.selectionPopup != 0 && f.Manager() != nil {
		f.Manager().ClosePopup(f.selectionPopup)
	}
	f.selectionPopup = 0
}

func (f *TextField) openSelectionMenu() core.PopupID {
	f.closeSelectionMenu()
	if f.Manager() == nil || !f.Enabled() {
		return 0
	}
	e := f.editor
	a, b := e.selection()
	hasSel := a < b
	canCopy := !f.Password && hasSel
	canModify := !f.ReadOnly
	anchorFn := func() core.Rect {
		if st, _, _, _, ok := f.selectionHandlePoints(); ok {
			return core.Rect{X: st.X, Y: core.MaxFloat32(0, st.Y-52), W: 1, H: 1}
		}
		caret := f.CaretRect()
		return core.Rect{X: caret.X, Y: core.MaxFloat32(0, caret.Y-52), W: 1, H: 1}
	}
	f.selectionPopup = openTextSelectionBar(f.Manager(), f, anchorFn, textSelectionActions{
		CanCut:       canCopy && canModify,
		CanCopy:      canCopy,
		CanPaste:     canModify,
		CanSelectAll: len(e.Text) > 0,
		OnCut: func() {
			handleEditorClipboardShortcut(f.Manager(), core.KeyX, !f.Password, !f.ReadOnly, e.Selection, func(s string) { f.insert(s) })
			f.touchSelection = false
		},
		OnCopy: func() {
			handleEditorClipboardShortcut(f.Manager(), core.KeyC, !f.Password, !f.ReadOnly, e.Selection, func(s string) { f.insert(s) })
		},
		OnPaste: func() {
			handleEditorClipboardShortcut(f.Manager(), core.KeyV, !f.Password, !f.ReadOnly, e.Selection, func(s string) { f.insert(s) })
			f.touchSelection = false
		},
		OnSelectAll: func() {
			e.SelectAll()
			f.touchSelection = true
			f.moved()
			f.openSelectionMenu()
		},
	})
	return f.selectionPopup
}

// Handle processes pointer, touch, scroll, IME composition, clipboard, and keyboard input; implements [core.Component].
func (f *TextField) Handle(event core.Event) bool {
	f.syncExternal()
	e := f.editor
	switch event.Type {
	case core.FocusLost:
		f.closeSelectionMenu()
		f.touchSelection = false
		f.dragHandle = selectionHandleDragNone
		e.Preedit = ""
		f.compositionCache = nil
		f.composing = false
		f.caretVisible = true
		if f.OnSubmit != nil {
			f.OnSubmit(f.Text)
		}
		return true
	case core.LongPress:
		pos := f.positionAt(event.X, event.Y)
		r := []rune(e.Text)
		if len(r) > 0 {
			start, end := selectedWord(r, pos)
			e.moveRunes(r, start, false)
			e.moveRunes(r, end, true)
		} else {
			e.moveRunes(r, pos, false)
		}
		f.touchSelection = true
		f.moved()
		f.openSelectionMenu()
		return true
	case core.PointerDown:
		if event.Button == core.MouseRight {
			if f.State.EventHandler() != nil && f.State.EventHandler()(event) {
				return true
			}
			pos := f.positionAt(event.X, event.Y)
			a, b := e.selection()
			if a == b || pos < a || pos > b {
				e.moveRunes([]rune(e.Text), pos, false)
				f.moved()
			}
			return f.OpenContextMenu(event.X, event.Y) != 0
		}
		if event.Button != core.MouseLeft {
			return false
		}
		if _, startBottom, _, endBottom, ok := f.selectionHandlePoints(); ok {
			startHit, endHit := selectionHandleRects(startBottom, endBottom)
			if startHit.Contains(event.X, event.Y) {
				a, b := e.selection()
				e.Anchor, e.Caret = b, a
				f.dragHandle = selectionHandleDragStart
				f.closeSelectionMenu()
				f.moved()
				return true
			}
			if endHit.Contains(event.X, event.Y) {
				a, b := e.selection()
				e.Anchor, e.Caret = a, b
				f.dragHandle = selectionHandleDragEnd
				f.closeSelectionMenu()
				f.moved()
				return true
			}
		}
		f.closeSelectionMenu()
		f.touchSelection = false
		f.dragHandle = selectionHandleDragNone
		pos := f.positionAt(event.X, event.Y)
		r := []rune(e.Text)
		if event.PointerKind == core.PointerTouch {
			e.moveRunes(r, pos, false)
			f.moved()
			return true
		}
		switch updateClickCount(event, &f.lastClick, &f.lastPoint, &f.clicks) {
		case 2:
			start, end := selectedWord(r, pos)
			e.moveRunes(r, start, false)
			e.moveRunes(r, end, true)
		case 3:
			start, end := lineBoundaries(r, pos)
			e.moveRunes(r, start, false)
			e.moveRunes(r, end, true)
		default:
			e.moveRunes(r, pos, event.Mods&core.ModShift != 0)
		}
		f.moved()
		return true
	case core.PointerMove:
		if f.dragHandle != selectionHandleDragNone && f.Pressed() {
			pos := f.positionAt(event.X, event.Y-selectionHandleRadius)
			f.editor.Move(pos, true)
			f.moved()
			return true
		}
		if event.PointerKind == core.PointerTouch {
			return false
		}
		if f.Pressed() {
			inner, _, lines, h := f.textGeometry()
			if f.Multiline {
				if event.Y < inner.Y {
					f.scrollY = core.MaxFloat32(0, f.scrollY-(inner.Y-event.Y))
				}
				if event.Y > inner.Y+inner.H {
					f.scrollY = core.MinFloat32(core.MaxFloat32(0, float32(len(lines))*h-inner.H), f.scrollY+event.Y-inner.Y-inner.H)
				}
			}
			if event.X < inner.X {
				f.scrollX = core.MaxFloat32(0, f.scrollX-(inner.X-event.X))
			}
			if event.X > inner.X+inner.W {
				f.scrollX += event.X - inner.X - inner.W
			}
			f.editor.Move(f.positionAt(event.X, event.Y), true)
			f.moved()
			return true
		}
	case core.PointerUp, core.PointerCancel:
		if f.dragHandle != selectionHandleDragNone {
			f.dragHandle = selectionHandleDragNone
			if event.Type == core.PointerUp {
				a, b := e.selection()
				if a < b {
					f.openSelectionMenu()
				} else {
					f.touchSelection = false
				}
			}
			f.InvalidatePaint()
			return true
		}
	case core.PointerScroll:
		if f.Multiline && event.Scroll.Y != 0 {
			inner, _, lines, h := f.textGeometry()
			before := f.scrollY
			f.scrollY = core.ClampFloat32(f.scrollY-event.Scroll.Y*40, 0, core.MaxFloat32(0, float32(len(lines))*h-inner.H))
			if before != f.scrollY {
				f.InvalidatePaint()
				return true
			}
		}
	case core.CompositionStart:
		e.Preedit = ""
		f.composing = !f.ReadOnly
		f.InvalidatePaint()
		return true
	case core.CompositionUpdate:
		if f.ReadOnly {
			return true
		}
		f.composing = true
		e.Preedit = event.Text
		e.PreeditCaret = utf8.RuneCountInString(event.Text)
		e.PreeditAnchor = e.PreeditCaret
		if event.CompositionSelection {
			e.PreeditCaret = min(e.PreeditCaret, max(-1, event.CompositionCursor))
			e.PreeditAnchor = min(utf8.RuneCountInString(event.Text), max(-1, event.CompositionAnchor))
		}
		f.InvalidatePaint()
		return true
	case core.CompositionEnd:
		f.composing = false
		e.Preedit = ""
		f.compositionCache = nil
		f.InvalidatePaint()
		if event.Text != "" {
			return f.insert(event.Text)
		}
		return true
	case core.TextInput:
		if event.Rune >= 32 && event.Rune != 127 {
			f.closeSelectionMenu()
			f.touchSelection = false
			return f.insert(string(event.Rune))
		}
	case core.KeyDown:
		if event.Key == core.KeyEscape && f.composing {
			f.composing = false
			e.Preedit = ""
			f.InvalidatePaint()
			return true
		}
		mod := event.Mods&(core.ModControl|core.ModSuper) != 0
		if mod && handleEditorClipboardShortcut(f.Manager(), event.Key, !f.Password, !f.ReadOnly, e.Selection, func(s string) { f.insert(s) }) {
			return true
		}
		switch {
		case mod && event.Key == core.KeyA:
			e.SelectAll()
			f.moved()
			return true
		case mod && event.Key == core.KeyZ:
			if !f.ReadOnly {
				changed := false
				if event.Mods&core.ModShift != 0 {
					changed = e.Redo()
				} else {
					changed = e.Undo()
				}
				if changed {
					f.changed()
				}
			}
			return true
		case mod && event.Key == core.KeyY:
			if !f.ReadOnly && e.Redo() {
				f.changed()
			}
			return true
		case !mod && event.Mods&core.ModShift != 0 && event.Key == core.KeyF10:
			caret := f.CaretRect()
			return f.OpenContextMenu(caret.X, caret.Y+caret.H) != 0
		}
		switch event.Key {
		case core.KeyLeftArrow:
			e.Step(-1, mod, event.Mods&core.ModShift != 0)
			f.moved()
			return true
		case core.KeyRightArrow:
			e.Step(1, mod, event.Mods&core.ModShift != 0)
			f.moved()
			return true
		case core.KeyHome, core.KeyEnd:
			r := []rune(e.Text)
			start, end := lineBoundaries(r, e.Caret)
			if mod {
				start, end = 0, len(r)
			}
			if event.Key == core.KeyHome {
				e.moveRunes(r, start, event.Mods&core.ModShift != 0)
			} else {
				e.moveRunes(r, end, event.Mods&core.ModShift != 0)
			}
			f.moved()
			return true
		case core.KeyUpArrow, core.KeyDownArrow:
			if f.Multiline {
				caret := f.CaretRect()
				delta := f.Theme().FontSize * 1.2
				if event.Key == core.KeyUpArrow {
					delta = -delta
				}
				e.Move(f.positionAt(caret.X, caret.Y+delta), event.Mods&core.ModShift != 0)
				f.moved()
				return true
			}
		case core.KeyBackspace, core.KeyDelete:
			f.delete(event.Key == core.KeyBackspace, mod)
			return true
		case core.KeyEnter:
			if f.Multiline && !mod {
				f.insert("\n")
			} else if f.OnSubmit != nil {
				f.OnSubmit(f.Text)
			}
			return true
		case core.KeyW, core.KeyA, core.KeyS, core.KeyD, core.KeyQ, core.KeyE, core.KeyR, core.KeyF, core.KeyZ, core.KeyY, core.KeyC, core.KeyV, core.KeyX, core.KeySpace:
			if !mod {
				return true
			}
		}
	}
	return f.State.Handle(event)
}
