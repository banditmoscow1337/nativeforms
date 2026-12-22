package mobile

import (
	"github.com/banditmoscow1337/nativeforms/core"
)

func (d *demoApp) haptic(kind int32) {
	if d.app != nil {
		d.app.Haptic(kind)
	}
}

func (d *demoApp) copyToClipboard(text string) {
	if d.app == nil {
		return
	}
	if err := d.app.SetClipboardText(text); err == nil {
		d.manager.Notify("Copied to clipboard")
		d.logf("ClipboardWrite: %q", text)
	} else {
		d.logf("ClipboardWrite err: %v", err)
	}
}

func (d *demoApp) runFileDialogAsync(mode string) {
	if d.app == nil {
		return
	}
	go func() {
		var path string
		var err error
		switch mode {
		case "open":
			path, err = d.app.OpenFile()
		case "folder":
			path, err = d.app.OpenFolder()
		case "save":
			path, err = d.app.SaveFile("nativeforms-demo.txt")
		}
		d.app.Post(func() {
			if err != nil {
				d.logf("SAF %s: %v", mode, err)
				d.manager.Notifyf("SAF %s: %v", mode, err)
			} else {
				d.logf("SAF %s: %s", mode, path)
				d.manager.Notifyf("SAF %s OK", mode)
			}
		})
	}()
}

func (d *demoApp) setLanguage(locale string)           { d.shell.SetLanguage(locale) }
func (d *demoApp) toggleLanguage()                     { d.shell.ToggleLanguage() }
func (d *demoApp) applyTheme(light bool)               { d.shell.ApplyTheme(light) }
func (d *demoApp) toggleTheme()                        { d.shell.ToggleTheme() }
func (d *demoApp) setDisplayScale(scale float32)       { d.shell.SetDisplayScale(scale) }
func (d *demoApp) setFramelessControls(frameless bool) { d.shell.SetFramelessControls(frameless) }
func (d *demoApp) setControlsCornerRadius(r float32)   { d.shell.SetCornerRadius(r) }
func (d *demoApp) setControlsAutoSize(enabled bool)    { d.shell.SetAutoSize(enabled) }
func (d *demoApp) applyPickedAccentColor(c core.Color) { d.shell.ApplyPickedAccentColor(c) }
func (d *demoApp) openDynamicTab()                     { d.shell.OpenDynamicTab() }

// --- Exported gomobile-compatible Session API ---

// SelectTab switches the active demo tab ("controls", "editor", "virtual", "list10k", "nav", or "profiler").
func (s *Session) SelectTab(id string) {
	if s == nil || s.demo == nil || s.demo.tabs == nil {
		return
	}
	if id == "list10k" {
		s.demo.tabs.Select("virtual")
		s.demo.selectVirtualSubView("list")
		return
	}
	s.demo.tabs.Select(id)
}

// LastFrameSummary returns the most recent FrameObserver telemetry summary.
func (s *Session) LastFrameSummary() string {
	if s == nil || s.demo == nil {
		return ""
	}
	s.demo.perfMu.Lock()
	defer s.demo.perfMu.Unlock()
	return s.demo.lastSummary
}

// OnSurfaceCreated forwards the ANativeWindow pointer, physical dimensions, and density to [android.Bridge.OnSurfaceCreated].
func (s *Session) OnSurfaceCreated(windowPtr int64, width, height int32, density float32) {
	s.bridge.OnSurfaceCreated(windowPtr, width, height, density)
}

// OnSurfaceChanged forwards updated surface dimensions and density to [android.Bridge.OnSurfaceChanged].
func (s *Session) OnSurfaceChanged(width, height int32, density float32) {
	s.bridge.OnSurfaceChanged(width, height, density)
}

// OnSurfaceDestroyed detaches the native surface while keeping the demo UI state alive.
func (s *Session) OnSurfaceDestroyed() {
	s.bridge.OnSurfaceDestroyed()
}

// OnConfigurationChanged forwards Android dark-mode and font-scale changes to [android.Bridge.OnConfigurationChanged].
func (s *Session) OnConfigurationChanged(darkMode bool, fontScale float32) {
	s.bridge.OnConfigurationChanged(darkMode, fontScale)
}

// OnFrame steps one Choreographer vsync frame and returns true if another frame should be scheduled.
func (s *Session) OnFrame(nowNanos int64) bool {
	return s.bridge.OnFrame(nowNanos)
}

// OnTouch delivers a touch pointer event in physical surface pixels.
func (s *Session) OnTouch(action, pointerID int32, x, y float32) {
	s.bridge.OnTouch(action, pointerID, x, y)
}

// OnInsetsChanged forwards system bar, display cutout, and IME insets in physical pixels.
func (s *Session) OnInsetsChanged(top, right, bottom, left, imeBottom float32) {
	s.bridge.OnInsetsChanged(top, right, bottom, left, imeBottom)
}

// OnBackPressed routes Android Back navigation through the active UI and updates demo Back telemetry.
func (s *Session) OnBackPressed() bool {
	handled := s.bridge.OnBackPressed()
	if handled && s.demo != nil {
		s.demo.backHandledCount.Add(1)
		s.demo.updateBackStatus()
	}
	return handled
}

// OnKeyEvent forwards hardware keyboard key press and release events to [android.Bridge.OnKeyEvent].
func (s *Session) OnKeyEvent(action, keyCode, metaState, unicodeChar int32, repeat bool) bool {
	return s.bridge.OnKeyEvent(action, keyCode, metaState, unicodeChar, repeat)
}

// OnCommitText forwards committed IME text from Android InputConnection.commitText.
func (s *Session) OnCommitText(text string) {
	s.bridge.OnCommitText(text)
}

// OnSetComposing forwards active IME composition updates from InputConnection.setComposingText.
func (s *Session) OnSetComposing(text string, cursorPos int32) {
	s.bridge.OnSetComposing(text, cursorPos)
}

// OnFinishComposing finalizes the active IME composition.
func (s *Session) OnFinishComposing() {
	s.bridge.OnFinishComposing()
}

// OnDeleteSurrounding deletes UTF-16 code units around the caret.
func (s *Session) OnDeleteSurrounding(beforeLength, afterLength int32) {
	s.bridge.OnDeleteSurrounding(beforeLength, afterLength)
}

// OnSetSelection moves the active text selection using absolute UTF-16 offsets.
func (s *Session) OnSetSelection(start, end int32) {
	s.bridge.OnSetSelection(start, end)
}

// OnFileDialogResult completes a pending Storage Access Framework file dialog request.
func (s *Session) OnFileDialogResult(requestID int32, path, errMsg string) {
	s.bridge.OnFileDialogResult(requestID, path, errMsg)
}

// OnDeepLink forwards an incoming Android deep-link URI to [android.Bridge.OnDeepLink].
func (s *Session) OnDeepLink(uri string) {
	s.bridge.OnDeepLink(uri)
}

// OnLifecycle forwards Android Activity lifecycle and timezone transitions to [android.Bridge.OnLifecycle].
func (s *Session) OnLifecycle(state int32) {
	s.bridge.OnLifecycle(state)
}

// GetTextBeforeCursor returns up to maxLen UTF-16 code units before the current selection.
func (s *Session) GetTextBeforeCursor(maxLen int32) string {
	return s.bridge.GetTextBeforeCursor(maxLen)
}

// GetTextAfterCursor returns up to maxLen UTF-16 code units after the current selection.
func (s *Session) GetTextAfterCursor(maxLen int32) string {
	return s.bridge.GetTextAfterCursor(maxLen)
}

// GetSelectedText returns the currently selected text for InputConnection.getSelectedText.
func (s *Session) GetSelectedText() string {
	return s.bridge.GetSelectedText()
}

// GetSelectionStart returns the absolute UTF-16 selection start offset, or -1 if unfocused.
func (s *Session) GetSelectionStart() int32 {
	return s.bridge.GetSelectionStart()
}

// GetSelectionEnd returns the absolute UTF-16 selection end offset, or -1 if unfocused.
func (s *Session) GetSelectionEnd() int32 {
	return s.bridge.GetSelectionEnd()
}

// Close stops background demo tasks and shuts down the underlying [android.App].
func (s *Session) Close() {
	if s != nil {
		if s.demo != nil {
			s.demo.stressRunning.Store(false)
		}
		if s.app != nil {
			s.app.Quit()
		}
	}
}
