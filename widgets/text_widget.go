package widgets

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

// TextHighlightSpan describes an inline highlight capsule over rune range [Start, End).
type TextHighlightSpan struct {
	Start, End int
	Background core.Color
	TextColor  core.Color
	Radius     float32
}

// UTF16SpanToRunes converts a UTF-16 code-unit range [startUTF16, endUTF16)
// in text into a rune-index range [startRune, endRune).
func UTF16SpanToRunes(text string, startUTF16, endUTF16 int) (int, int) {
	if startUTF16 < 0 {
		startUTF16 = 0
	}
	if endUTF16 < startUTF16 {
		endUTF16 = startUTF16
	}
	startRune, endRune := -1, -1
	utf16Pos, runePos := 0, 0
	for _, r := range text {
		if startRune < 0 && utf16Pos >= startUTF16 {
			startRune = runePos
		}
		if endRune < 0 && utf16Pos >= endUTF16 {
			endRune = runePos
			break
		}
		if r >= 0x10000 {
			utf16Pos += 2
		} else {
			utf16Pos++
		}
		runePos++
	}
	if startRune < 0 {
		startRune = runePos
	}
	if endRune < 0 {
		endRune = runePos
	}
	return startRune, endRune
}

func recycleTextField(f *TextField) {
	if f == nil || f.Parent() != nil || f.Manager() != nil {
		return
	}
	f.OnChange = nil
	f.OnSubmit = nil
	f.Validate = nil
	f.highlights = nil
	f.layoutCache = nil
	f.compositionCache = nil
	f.compositionBase = nil
	f.caretScratch = nil
	f.composing = false
}

// Close clears callbacks and cached layout state for a detached TextField.
func (f *TextField) Close() {
	recycleTextField(f)
}

// ReleaseDetached releases retained caches and callbacks when the field is detached from the tree.
func (f *TextField) ReleaseDetached() {
	recycleTextField(f)
}

// TextField is a single-line or multi-line editable text input widget.
type TextField struct {
	core.State
	Text, Placeholder                string
	Font                             font.Spec
	Cursor                           int
	OnChange                         func(string)
	OnSubmit                         func(string)
	Multiline, ReadOnly, Password    bool
	Validate                         func(string) bool
	editor                           *TextEditor
	scrollX, scrollY                 float32
	lastClick                        time.Time
	lastPoint                        core.Vec2
	clicks                           int
	caretVisible                     bool
	composing                        bool
	layoutCache                      *textFieldLayout
	compositionCache                 *textFieldLayout
	compositionBase                  *textFieldLayout
	compositionText                  string
	compositionStart, compositionEnd int
	editorStorage                    TextEditor
	layoutStorage                    textFieldLayout
	singleLine                       [1]textLine
	singleLineText                   string
	shortRunes                       [32]rune
	caretScratch                     []float32
	snapValid                        bool
	snapVersion                      uint64
	snapCaret, snapAnchor, snapMax   int
	snapState                        core.TextInputState
	highlights                       []TextHighlightSpan
	touchSelection                   bool
	dragHandle                       uint8
	selectionPopup                   core.PopupID
}

// NewTextField creates a single-line [TextField] with initial text and change callback.
func NewTextField(text string, onChange func(string)) *TextField {
	n := utf8.RuneCountInString(text)
	f := &TextField{}
	f.Text = text
	f.Cursor = n
	f.OnChange = onChange
	f.caretVisible = true
	f.editorStorage = TextEditor{Text: text, Caret: n, Anchor: n}
	f.editor = &f.editorStorage
	f.Init(f)
	f.SetFocusable(true)
	f.SetMinimumSize(core.Vec2{X: 180})
	return f
}

// NewTextArea creates a multi-line [TextField] with initial text and change callback.
func NewTextArea(text string, onChange func(string)) *TextField {
	f := NewTextField(text, onChange)
	f.Multiline = true
	f.SetMinimumSize(core.Vec2{X: f.MinimumSize().X, Y: 140})
	return f
}

// Editor returns the backing [TextEditor] after synchronizing external [TextField.Text] and [TextField.Cursor] edits.
func (f *TextField) Editor() *TextEditor { f.syncExternal(); return f.editor }

// CommitEditor synchronizes direct mutations made on [TextField.Editor] back into the field and fires [TextField.OnChange].
func (f *TextField) CommitEditor() {
	if f.editor != nil && f.editor.Text != f.Text {
		if f.layoutCache != nil && f.editor.version == f.layoutCache.version {
			f.layoutCache = nil // external mutation bypassed TextEditor.Replace
		}
		f.changed()
	}
}

// SetText replaces the field text, resets composition state, invalidates layout or paint, and invokes [TextField.OnChange].
func (f *TextField) SetText(text string) {
	if text == f.Text {
		return
	}
	if f.editor == nil {
		f.editor = NewTextEditor(f.Text)
	}
	f.Text = text
	f.editor.SetText(text)
	f.layoutCache = nil
	f.compositionCache = nil
	f.composing = false
	f.Cursor = f.editor.Caret
	if f.Multiline || f.AutoSize() {
		f.InvalidateLayout()
	} else {
		f.InvalidatePaint()
	}
	if f.OnChange != nil {
		f.OnChange(text)
	}
}

// SetPlaceholder updates the placeholder text shown when empty and invalidates layout or paint.
func (f *TextField) SetPlaceholder(placeholder string) {
	if f.Placeholder == placeholder {
		return
	}
	f.Placeholder = placeholder
	if f.AutoSize() {
		f.InvalidateLayout()
	} else {
		f.InvalidatePaint()
	}
}

// SetReadOnly toggles read-only mode and invalidates paint.
func (f *TextField) SetReadOnly(readOnly bool) {
	if f.ReadOnly == readOnly {
		return
	}
	f.ReadOnly = readOnly
	f.InvalidatePaint()
}

// SetPassword toggles password masking, clears cached text layout, and invalidates paint.
func (f *TextField) SetPassword(password bool) {
	if f.Password == password {
		return
	}
	f.Password = password
	f.layoutCache = nil
	f.compositionCache = nil
	f.InvalidatePaint()
}

// SetMultiline switches between single-line and multi-line editing and invalidates layout.
func (f *TextField) SetMultiline(multiline bool) {
	if f.Multiline == multiline {
		return
	}
	f.Multiline = multiline
	f.layoutCache = nil
	f.compositionCache = nil
	f.InvalidateLayout()
}

// SetValidate sets the optional validation predicate called before accepting edits.
func (f *TextField) SetValidate(validate func(string) bool) {
	f.Validate = validate
}

// SetFont updates the [font.Spec], clears cached layout, and invalidates layout.
func (f *TextField) SetFont(spec font.Spec) {
	if f.Font == spec {
		return
	}
	f.Font = spec
	f.layoutCache = nil
	f.compositionCache = nil
	f.InvalidateLayout()
}

// SetHighlights sets inline highlight capsules (in rune indices) rendered behind
// selection and text.
func (f *TextField) SetHighlights(spans []TextHighlightSpan) {
	if len(spans) == 0 {
		if len(f.highlights) == 0 {
			return
		}
		f.highlights = nil
		f.InvalidatePaint()
		return
	}
	next := make([]TextHighlightSpan, 0, len(spans))
	for _, s := range spans {
		if s.Start < 0 {
			s.Start = 0
		}
		if s.End <= s.Start {
			continue
		}
		if s.Background.A == 0 && s.TextColor.A == 0 {
			continue
		}
		next = append(next, s)
	}
	if slices.Equal(f.highlights, next) {
		return
	}
	f.highlights = next
	f.InvalidatePaint()
}

// Highlights returns a copy of the active inline highlight spans.
func (f *TextField) Highlights() []TextHighlightSpan {
	return append([]TextHighlightSpan(nil), f.highlights...)
}

func (f *TextField) syncExternal() {
	if f.editor == nil {
		f.editor = NewTextEditor(f.Text)
	}
	if f.editor.Text != f.Text {
		f.editor.SetText(f.Text)
		f.layoutCache = nil
		f.compositionCache = nil
		f.composing = false
	}
	if f.Cursor != f.editor.Caret {
		f.editor.Move(f.Cursor, false)
	}
}

type textLine struct {
	start, end int
	width      float32
}

func (f *TextField) displayRunes() []rune {
	r := []rune(f.editor.Text)
	if f.Password {
		maskPasswordRunes(r, f.FontContext() != nil)
	}
	return r
}

func maskPasswordRunes(r []rune, preserveClusters bool) {
	if !preserveClusters {
		for i := range r {
			if font.HardTextBreak(r, i) == 0 {
				r[i] = '*'
			}
		}
		return
	}
	for i := 0; i < len(r); {
		if count := font.HardTextBreak(r, i); count != 0 {
			i += count
			continue
		}
		end := font.NextGrapheme(r, i)
		r[i] = '*'
		for j := i + 1; j < end; j++ {
			r[j] = '\u034f'
		}
		i = end
	}
}

func (f *TextField) fontSpec() font.Spec {
	spec := f.Font
	if spec.Size <= 0 {
		spec.Size = f.Theme().FontSize
	}
	return spec
}

func (f *TextField) lineHeight(spec font.Spec) float32 {
	if fonts := f.FontContext(); fonts != nil {
		return fonts.LayoutShared("", f.EffectiveFontSpec(spec)).Height()
	}
	return spec.Size * 1.2
}

func (f *TextField) runeSliceWidth(r []rune, start, end int, spec font.Spec, atlasOnly bool) float32 {
	if atlasOnly {
		return font.WalkAtlasRunes(r[start:end], spec.Size, nil, nil)
	}
	if !f.Multiline && !f.Password && start == 0 && end == len(r) && len(r) == utf8.RuneCountInString(f.editor.Text) {
		return f.TextWidth(f.editor.Text, spec)
	}
	return f.TextWidth(string(r[start:end]), spec)
}

func (f *TextField) lines(r []rune, width float32, spec font.Spec) []textLine {
	atlasOnly := f.FontContext() == nil && !font.HasTextShaper()
	if !f.Multiline {
		f.singleLine[0] = textLine{0, len(r), f.runeSliceWidth(r, 0, len(r), spec, atlasOnly)}
		return f.singleLine[:1]
	}
	var result []textLine
	if len(r) > 64 {
		est := 8
		if len(r) == len(f.editor.Text) {
			est = strings.Count(f.editor.Text, "\n") + 2
		} else {
			est = max(8, len(r)/16)
		}
		result = make([]textLine, 0, est)
	}
	var measure func(string, float32) float32
	if !atlasOnly {
		measure = func(s string, _ float32) float32 { return f.TextWidth(s, spec) }
	}
	prevStart, prevEnd := -1, -1
	var prevWidth float32
	for start := 0; ; {
		end := start
		for end < len(r) && font.HardTextBreak(r, end) == 0 {
			end++
		}
		at := start
		for at < end {
			var fullWidth float32
			if prevStart >= 0 && end-at == prevEnd-prevStart && slices.Equal(r[at:end], r[prevStart:prevEnd]) {
				fullWidth = prevWidth
			} else {
				fullWidth = f.runeSliceWidth(r, at, end, spec, atlasOnly)
				prevStart, prevEnd, prevWidth = at, end, fullWidth
			}
			if width <= 0 || fullWidth <= width {
				result = append(result, textLine{at, end, fullWidth})
				break
			}
			var limit int
			if atlasOnly {
				limit = font.WrappedLineEndAtlas(r, at, end, width, spec.Size)
			} else {
				limit = font.WrappedLineEndWith(r, at, end, width, spec.Size, measure)
			}
			lineWidth := fullWidth
			if limit < end {
				lineWidth = f.runeSliceWidth(r, at, limit, spec, atlasOnly)
			}
			result = append(result, textLine{at, limit, lineWidth})
			at = limit
		}
		if start == end {
			result = append(result, textLine{start, end, 0})
		}
		if end == len(r) {
			break
		}
		start = end + font.HardTextBreak(r, end)
	}
	return result
}

// MeasureTextSize returns the intrinsic text field size for its content or placeholder; implements [core.TextSizeMeasurer].
func (f *TextField) MeasureTextSize() core.Vec2 {
	f.syncExternal()
	spec := f.fontSpec()
	lh := f.lineHeight(spec)
	maxWrapW := float32(0)
	if f.MaximumSize().X > 20 {
		maxWrapW = f.MaximumSize().X - 20
	}
	lines := f.layoutFor(maxWrapW, spec).lines
	maxW := float32(0)
	for _, line := range lines {
		maxW = core.MaxFloat32(maxW, line.width)
	}
	if len(f.editor.Text) == 0 && f.Placeholder != "" {
		maxW = core.MaxFloat32(maxW, f.TextWidth(f.Placeholder, spec))
	}
	width := core.MaxFloat32(48, maxW+24)
	height := core.MaxFloat32(f.Theme().ControlHeight, lh+12)
	if f.Multiline {
		height = core.MaxFloat32(height, float32(max(1, len(lines)))*lh+12)
	}
	return core.Vec2{X: width, Y: height}
}

// Measure computes the text field size under c; implements [core.Component].
func (f *TextField) Measure(c core.Constraints) core.Vec2 {
	f.syncExternal()
	if f.AutoSize() {
		size := f.MeasureTextSize()
		if f.Multiline && c.HasMaxX() && c.Max.X > 20 && size.X > c.Max.X {
			spec := f.fontSpec()
			lines := f.layoutFor(c.Max.X-20, spec).lines
			maxW := float32(0)
			for _, line := range lines {
				maxW = core.MaxFloat32(maxW, line.width)
			}
			size.X = core.MinFloat32(c.Max.X, core.MaxFloat32(48, maxW+24))
			size.Y = core.MaxFloat32(f.Theme().ControlHeight, float32(max(1, len(lines)))*f.lineHeight(spec)+12)
		}
		return core.MeasureWithState(&f.State, size, c)
	}
	spec := f.fontSpec()
	width := core.MaxFloat32(1, c.Max.X-20)
	if c.Max.X <= 0 {
		width = 240
	}
	lines := f.layoutFor(width, spec).lines
	height := f.Theme().ControlHeight
	if f.Multiline {
		height = core.MaxFloat32(height, float32(len(lines))*f.lineHeight(spec)+12)
	}
	return core.MeasureWithState(&f.State, core.Vec2{X: 240, Y: height}, c)
}
