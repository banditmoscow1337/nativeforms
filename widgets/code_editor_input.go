package widgets

import (
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/core"
)

func (e *CodeEditor) setScrollFromThumbY(thumbTopY float32, track, thumb core.Rect) {
	travel := core.MaxFloat32(1, (track.H-4)-thumb.H)
	ratio := core.ClampFloat32((thumbTopY-(track.Y+2))/travel, 0, 1)
	nextY := core.ClampFloat32(ratio*e.maxScrollY(), 0, e.maxScrollY())
	e.scrollTargetY = nextY
	e.smoothScrolling = false
	if e.scrollY != nextY {
		e.scrollY = nextY
		e.visibleMaxLineW = 0
		e.scrollX = core.ClampFloat32(e.scrollX, 0, e.maxScrollX())
		e.scrollTargetX = e.scrollX
		e.caretRectValid = false
		e.InvalidatePaint()
	}
}

func (e *CodeEditor) closeSelectionMenu() {
	if e.selectionPopup != 0 && e.Manager() != nil {
		e.Manager().ClosePopup(e.selectionPopup)
	}
	e.selectionPopup = 0
}

func (e *CodeEditor) openSelectionMenu() core.PopupID {
	e.closeSelectionMenu()
	if e.Manager() == nil || !e.Enabled() {
		return 0
	}
	a, b := e.selection()
	hasSel := a < b
	canModify := !e.ReadOnly
	anchorFn := func() core.Rect {
		if st, _, _, _, ok := e.selectionHandlePoints(); ok {
			return core.Rect{X: st.X, Y: core.MaxFloat32(0, st.Y-52), W: 1, H: 1}
		}
		caret := e.CaretRect()
		return core.Rect{X: caret.X, Y: core.MaxFloat32(0, caret.Y-52), W: 1, H: 1}
	}
	e.selectionPopup = openTextSelectionBar(e.Manager(), e, anchorFn, textSelectionActions{
		CanCut:       hasSel && canModify,
		CanCopy:      hasSel,
		CanPaste:     canModify,
		CanSelectAll: e.Document.Len() > 0,
		OnCut: func() {
			handleEditorClipboardShortcut(e.Manager(), core.KeyX, true, !e.ReadOnly, e.selectedText, func(s string) { e.replaceSelection(s) })
			e.touchSelection = false
		},
		OnCopy: func() {
			handleEditorClipboardShortcut(e.Manager(), core.KeyC, true, !e.ReadOnly, e.selectedText, func(s string) { e.replaceSelection(s) })
		},
		OnPaste: func() {
			handleEditorClipboardShortcut(e.Manager(), core.KeyV, true, !e.ReadOnly, e.selectedText, func(s string) { e.replaceSelection(s) })
			e.touchSelection = false
		},
		OnSelectAll: func() {
			e.SetSelection(0, e.Document.Len())
			e.touchSelection = true
			e.openSelectionMenu()
		},
	})
	return e.selectionPopup
}

// Handle processes pointer, touch, scroll, IME composition, clipboard, and
// keyboard events for the code editor, including selection-handle dragging,
// scrollbar dragging, gutter breakpoint toggling, and context menus.
// Handle implements [core.Component].
func (e *CodeEditor) Handle(event core.Event) bool {
	e.syncDocument()
	// Handle selection handle dragging before touch scroll so dragging a handle
	// adjusts selection instead of scrolling the editor.
	if event.Type == core.PointerDown && event.Button == core.MouseLeft {
		if _, startBottom, _, endBottom, ok := e.selectionHandlePoints(); ok {
			startHit, endHit := selectionHandleRects(startBottom, endBottom)
			if startHit.Contains(event.X, event.Y) {
				a, b := e.selection()
				e.Anchor, e.Caret = b, a
				e.dragHandle = selectionHandleDragStart
				e.closeSelectionMenu()
				e.touch.Cancel()
				e.moved(false)
				return true
			}
			if endHit.Contains(event.X, event.Y) {
				a, b := e.selection()
				e.Anchor, e.Caret = a, b
				e.dragHandle = selectionHandleDragEnd
				e.closeSelectionMenu()
				e.touch.Cancel()
				e.moved(false)
				return true
			}
		}
	}
	if e.dragHandle != selectionHandleDragNone {
		switch event.Type {
		case core.PointerMove:
			if e.Pressed() {
				e.move(e.offsetAt(event.X, event.Y-selectionHandleRadius), true, false)
				return true
			}
		case core.PointerUp, core.PointerCancel:
			e.dragHandle = selectionHandleDragNone
			if event.Type == core.PointerUp {
				a, b := e.selection()
				if a < b {
					e.openSelectionMenu()
				} else {
					e.touchSelection = false
				}
			}
			e.InvalidatePaint()
			return true
		}
	}
	if consumed, suppressTap := e.touch.HandleTouch(e, e.Manager(), event, e.maxScrollX() > 0.5, e.maxScrollY() > 0.5, e.applyTouchScroll); consumed || suppressTap {
		e.closeSelectionMenu()
		return true
	}
	switch event.Type {
	case core.FocusLost:
		e.HideCompletions()
		e.closeSelectionMenu()
		e.touchSelection = false
		e.dragHandle = selectionHandleDragNone
		e.composing, e.preedit = false, ""
		e.caretVisible = true
		e.scrollDrag = false
		e.touch.Cancel()
		e.InvalidatePaint()
		return true
	case core.LongPress:
		e.touch.Cancel()
		view := e.contentRect()
		if event.X >= view.X {
			at := e.offsetAt(event.X, event.Y)
			line, _ := e.Document.LineAtOffset(at)
			start, end, _ := e.Document.LineRange(line)
			text, _ := e.Document.Slice(start, end)
			if len(text) > 0 {
				wordStart, wordEnd := selectedWord([]rune(text), utf8.RuneCountInString(text[:at-start]))
				e.Anchor, e.Caret = start+core.TextByteOffset(text, wordStart), start+core.TextByteOffset(text, wordEnd)
			} else {
				e.Anchor, e.Caret = at, at
			}
			e.touchSelection = true
			e.moved(false)
			e.openSelectionMenu()
			return true
		}
	case core.PointerDown:
		if event.Button == core.MouseRight {
			if e.State.EventHandler() != nil && e.State.EventHandler()(event) {
				return true
			}
			view := e.contentRect()
			if event.X >= view.X && event.X < view.X+view.W {
				at := e.offsetAt(event.X, event.Y)
				a, b := e.selection()
				if a == b || at < a || at > b {
					e.move(at, false, false)
				}
			} else if event.X < view.X {
				line := min(e.Document.LineCount()-1, max(0, int((event.Y-view.Y+e.scrollY)/e.rowHeight())))
				start, _, _ := e.Document.LineRange(line)
				e.move(start, false, false)
			}
			return e.OpenContextMenu(event.X, event.Y) != 0
		}
		if event.Button != core.MouseLeft {
			break
		}
		e.closeSelectionMenu()
		e.touchSelection = false
		if event.PointerKind != core.PointerTouch {
			track, thumb := e.scrollbarThumbRect()
			if !track.Empty() && track.Contains(event.X, event.Y) {
				e.scrollDrag = true
				if thumb.Contains(event.X, event.Y) {
					e.scrollDragOffset = event.Y - thumb.Y
				} else {
					e.scrollDragOffset = thumb.H * 0.5
					e.setScrollFromThumbY(event.Y-e.scrollDragOffset, track, thumb)
				}
				e.InvalidatePaint()
				return true
			}
		}
		view := e.contentRect()
		if event.X < view.X {
			line := min(e.Document.LineCount()-1, max(0, int((event.Y-view.Y+e.scrollY)/e.rowHeight())))
			e.SetBreakpoint(line, !e.breakpoints[line])
			return true
		}
		at := e.offsetAt(event.X, event.Y)
		if event.PointerKind == core.PointerTouch {
			e.move(at, false, false)
			return true
		}
		switch updateClickCount(event, &e.lastClick, &e.lastPoint, &e.clicks) {
		case 2, 3:
			line, _ := e.Document.LineAtOffset(at)
			start, end, _ := e.Document.LineRange(line)
			if e.clicks == 3 {
				e.Anchor, e.Caret = start, end
			} else {
				text, _ := e.Document.Slice(start, end)
				wordStart, wordEnd := selectedWord([]rune(text), utf8.RuneCountInString(text[:at-start]))
				e.Anchor, e.Caret = start+core.TextByteOffset(text, wordStart), start+core.TextByteOffset(text, wordEnd)
			}
			e.moved(false)
		default:
			e.move(at, event.Mods&core.ModShift != 0, false)
		}
		return true
	case core.PointerMove:
		if event.PointerKind == core.PointerTouch {
			return false
		}
		track, thumb := e.scrollbarThumbRect()
		hover := !track.Empty() && track.Contains(event.X, event.Y)
		if hover != e.scrollHover {
			e.scrollHover = hover
			e.InvalidatePaint()
		}
		if e.scrollDrag {
			if !track.Empty() {
				e.setScrollFromThumbY(event.Y-e.scrollDragOffset, track, thumb)
			}
			return true
		}
		if e.Pressed() {
			e.move(e.offsetAt(event.X, event.Y), true, false)
			return true
		}
	case core.PointerUp:
		if e.scrollDrag && event.Button == core.MouseLeft {
			e.scrollDrag = false
			e.InvalidatePaint()
			return true
		}
	case core.PointerScroll:
		e.touch.Cancel()
		beforeX, beforeY := e.scrollX, e.scrollY
		maxY := e.maxScrollY()
		maxX := e.maxScrollX()
		if !e.smoothScrolling {
			e.scrollTargetX = e.scrollX
			e.scrollTargetY = e.scrollY
		}
		e.scrollTargetX = core.ClampFloat32(e.scrollTargetX-event.Scroll.X*48, 0, maxX)
		e.scrollTargetY = core.ClampFloat32(e.scrollTargetY-event.Scroll.Y*48, 0, maxY)
		if e.Manager() == nil {
			e.scrollX = e.scrollTargetX
			e.scrollY = e.scrollTargetY
			e.smoothScrolling = false
		} else {
			e.scrollX = core.ClampFloat32(e.scrollX+(e.scrollTargetX-e.scrollX)*0.42, 0, maxX)
			e.scrollY = core.ClampFloat32(e.scrollY+(e.scrollTargetY-e.scrollY)*0.42, 0, maxY)
			e.smoothScrolling = absFloat32(e.scrollTargetX-e.scrollX) > 0.35 || absFloat32(e.scrollTargetY-e.scrollY) > 0.35
		}
		if beforeY != e.scrollY {
			e.visibleMaxLineW = 0
		}
		if beforeX != e.scrollX || beforeY != e.scrollY || e.smoothScrolling {
			e.caretRectValid = false
			e.InvalidatePaint()
			return true
		}
	case core.CompositionStart:
		e.HideCompletions()
		e.composing = !e.ReadOnly
		e.preedit = ""
		e.InvalidatePaint()
		return true
	case core.CompositionUpdate:
		e.HideCompletions()
		if !e.ReadOnly {
			e.composing = true
			e.preedit = event.Text
			e.preeditCaret = utf8.RuneCountInString(event.Text)
			if event.CompositionSelection {
				e.preeditCaret = min(max(0, event.CompositionCursor), e.preeditCaret)
			}
			e.InvalidatePaint()
		}
		return true
	case core.CompositionEnd:
		e.composing, e.preedit = false, ""
		e.InvalidatePaint()
		if event.Text != "" {
			e.replaceSelection(event.Text)
		}
		return true
	case core.TextInput:
		if event.Rune >= 32 && event.Rune != 127 {
			e.closeSelectionMenu()
			e.touchSelection = false
			e.replaceSelection(string(event.Rune))
			return true
		}
	case core.KeyDown:
		if event.Key == core.KeyEscape && e.composing {
			e.composing, e.preedit = false, ""
			e.InvalidatePaint()
			return true
		}
		mod := event.Mods&(core.ModControl|core.ModSuper) != 0
		extend := event.Mods&core.ModShift != 0
		if mod && handleEditorClipboardShortcut(e.Manager(), event.Key, true, !e.ReadOnly, e.selectedText, func(s string) { e.replaceSelection(s) }) {
			return true
		}
		switch {
		case mod && event.Key == core.KeyA:
			e.SetSelection(0, e.Document.Len())
			return true
		case mod && event.Key == core.KeyZ:
			e.history(extend)
			return true
		case mod && event.Key == core.KeyY:
			e.history(true)
			return true
		case !mod && extend && event.Key == core.KeyF10:
			caret := e.CaretRect()
			return e.OpenContextMenu(caret.X, caret.Y+caret.H) != 0
		}
		switch event.Key {
		case core.KeyLeftArrow:
			e.moveHorizontal(-1, mod, extend)
			return true
		case core.KeyRightArrow:
			e.moveHorizontal(1, mod, extend)
			return true
		case core.KeyUpArrow, core.KeyDownArrow, core.KeyPageUp, core.KeyPageDown:
			rows := 1
			if event.Key == core.KeyPageUp || event.Key == core.KeyPageDown {
				rows = max(1, int(e.contentRect().H/e.rowHeight())-1)
			}
			if event.Key == core.KeyUpArrow || event.Key == core.KeyPageUp {
				rows = -rows
			}
			e.moveVertical(rows, extend)
			return true
		case core.KeyHome, core.KeyEnd:
			_, start, end := e.lineAtCaret()
			if mod {
				start, end = 0, e.Document.Len()
			}
			if event.Key == core.KeyHome {
				e.move(start, extend, false)
			} else {
				e.move(end, extend, false)
			}
			return true
		case core.KeyBackspace, core.KeyDelete:
			e.delete(event.Key == core.KeyBackspace, mod)
			return true
		case core.KeyEnter:
			if !e.ReadOnly {
				e.replaceSelection("\n")
			}
			return true
		case core.KeyTab:
			e.indent(extend)
			return true
		case core.KeyF9:
			line, _, _ := e.lineAtCaret()
			e.SetBreakpoint(line, !e.Breakpoint(line))
			return true
		case core.KeyF12:
			if e.GoToDefinition() {
				return true
			}
		}
		if !mod {
			switch event.Key {
			case core.KeySpace, core.KeyW, core.KeyA, core.KeyS, core.KeyD, core.KeyQ, core.KeyE, core.KeyR, core.KeyF,
				core.KeyZ, core.KeyY, core.KeyC, core.KeyV, core.KeyX:
				return true
			}
			if event.Key >= core.KeyB && event.Key <= core.KeySlash {
				return true
			}
		}
	}
	return e.State.Handle(event)
}
