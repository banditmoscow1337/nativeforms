package widgets

import (
	"strings"
	"testing"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
)

func TestUTF16SpanToRunes(t *testing.T) {
	cases := []struct {
		name               string
		text               string
		start16, end16     int
		wantStart, wantEnd int
		wantSlice          string
	}{
		{"ASCII", "Meet tomorrow 16:00", 5, 13, 5, 13, "tomorrow"},
		{"Cyrillic", "Созвон завтра в 16:00", 7, 13, 7, 13, "завтра"},
		{"EmojiPrefix", "📅 18 окт 🔔 16:00", 3, 9, 2, 8, "18 окт"},
		{"EmojiSpan", "📅 18 окт", 0, 2, 0, 1, "📅"},
		{"SecondEmojiTime", "📅 18 окт 🔔 16:00", 13, 18, 11, 16, "16:00"},
		{"MultiSurrogate", "🚀🔥 тест", 5, 9, 3, 7, "тест"},
		{"ClampNegativeAndOverflow", "abc", -5, 99, 0, 3, "abc"},
		{"InvertedRange", "abc", 3, 1, 3, 3, ""},
		{"EmptyText", "", 0, 5, 0, 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, e := UTF16SpanToRunes(tc.text, tc.start16, tc.end16)
			if s != tc.wantStart || e != tc.wantEnd {
				t.Fatalf("UTF16SpanToRunes(%q, %d, %d) = (%d, %d), want (%d, %d)",
					tc.text, tc.start16, tc.end16, s, e, tc.wantStart, tc.wantEnd)
			}
			got := string([]rune(tc.text)[s:e])
			if got != tc.wantSlice {
				t.Fatalf("rune slice = %q, want %q", got, tc.wantSlice)
			}
		})
	}
}

func TestTextFieldHighlightsSingleAndMultiline(t *testing.T) {
	hlBg := core.RGBA(56, 132, 244, 72)
	hlFg := core.RGBA(120, 180, 255, 255)

	for _, withFonts := range []bool{false, true} {
		modeName := "AtlasOnly"
		if withFonts {
			modeName = "TrueType"
		}
		t.Run("SingleLine_"+modeName, func(t *testing.T) {
			text := "📅 Созвон завтра в 16:00"
			s, e := UTF16SpanToRunes(text, 10, 16) // "завтра"
			if string([]rune(text)[s:e]) != "завтра" {
				t.Fatalf("unexpected slice: %q", string([]rune(text)[s:e]))
			}
			field := NewTextField(text, nil)
			field.SetHighlights([]TextHighlightSpan{
				{Start: s, End: e, Background: hlBg, TextColor: hlFg, Radius: 6},
			})
			// Select overlapping range to verify capsule renders before selection and text.
			field.Editor().Anchor = s
			field.Editor().Caret = e

			mgr := core.New()
			if withFonts {
				mgr.SetFontContext(font.NewSystemContext())
			}
			mgr.SetRoot(field)
			mgr.BeginFrame(400, 60, 0)

			cmds := mgr.Frame().Commands
			hlIdx := -1
			selIdx := -1
			textFgFound := false
			for i, cmd := range cmds {
				if cmd.Kind == core.CommandRoundedRect && cmd.Tint == hlBg {
					if hlIdx < 0 {
						hlIdx = i
					}
					if cmd.Rect.W <= 0 || cmd.Rect.H <= 0 {
						t.Fatalf("highlight capsule has empty rect: %+v", cmd.Rect)
					}
				}
				if cmd.Kind == core.CommandQuad && cmd.Tint == mgr.Theme().Accent.WithAlpha(0.5) {
					if selIdx < 0 {
						selIdx = i
					}
				}
				if (cmd.Kind == core.CommandQuad || cmd.Kind == core.CommandMask) && cmd.Tint == hlFg {
					textFgFound = true
				}
			}
			if hlIdx < 0 {
				t.Fatalf("expected highlight RoundedRect command with tint %+v", hlBg)
			}
			if selIdx >= 0 && hlIdx > selIdx {
				t.Fatalf("highlight capsule (idx %d) should render before selection (idx %d)", hlIdx, selIdx)
			}
			if !textFgFound {
				t.Fatalf("expected highlighted text command with TextColor %+v", hlFg)
			}
		})

		t.Run("MultilineWrappedSpan_"+modeName, func(t *testing.T) {
			text := "Позвонить клиенту каждый понедельник в десять утра"
			startRune := len([]rune("Позвонить "))
			endRune := len([]rune("Позвонить клиенту каждый понедельник"))
			field := NewTextArea(text, nil)
			field.SetHighlights([]TextHighlightSpan{
				{Start: startRune, End: endRune, Background: hlBg, Radius: 5},
			})

			mgr := core.New()
			if withFonts {
				mgr.SetFontContext(font.NewSystemContext())
			}
			mgr.SetRoot(field)
			// Narrow width forces wrapping across multiple lines.
			mgr.BeginFrame(140, 200, 0)

			capsules := 0
			for _, cmd := range mgr.Frame().Commands {
				if cmd.Kind == core.CommandRoundedRect && cmd.Tint == hlBg {
					capsules++
				}
			}
			if capsules < 2 {
				t.Fatalf("expected wrapped highlight to emit >= 2 capsules across lines, got %d", capsules)
			}
		})
	}
}

func TestTextFieldRecycleClearsHighlights(t *testing.T) {
	field := NewTextField("hello", nil)
	field.SetHighlights([]TextHighlightSpan{
		{Start: 0, End: 5, Background: core.RGBA(255, 0, 0, 80)},
	})
	if len(field.Highlights()) != 1 {
		t.Fatalf("expected 1 highlight before Close")
	}
	field.Close()
	if len(field.Highlights()) != 0 {
		t.Fatalf("expected highlights cleared on detached Close, got %d", len(field.Highlights()))
	}
}

func TestLabelMaxLinesAndStrikethrough(t *testing.T) {
	longText := "Очень длинное описание задачи для компактной карточки календаря с несколькими строками текста"

	mgr := core.New()
	mgr.SetFontContext(font.NewSystemContext())

	full := NewLabel(longText)
	full.SetWrap(true)
	capped2 := NewLabel(longText)
	capped2.SetWrap(true)
	capped2.SetMaxLines(2)
	capped2.SetEllipsis(true)
	capped1 := NewLabel(longText)
	capped1.SetMaxLines(1)
	capped1.SetEllipsis(true)
	capped1.SetFont(font.Spec{Size: 14, Strikethrough: true})

	root := NewPanel(core.Vertical)
	root.Add(full, capped2, capped1)
	mgr.SetRoot(root)

	c := core.Constraints{Max: core.Vec2{X: 140, Y: 400}}
	fullSz := full.Measure(c)
	c2Sz := capped2.Measure(c)
	c1Sz := capped1.Measure(c)

	if !(c1Sz.Y < c2Sz.Y && c2Sz.Y < fullSz.Y) {
		t.Fatalf("expected 1-line (%v) < 2-line (%v) < full (%v) height", c1Sz.Y, c2Sz.Y, fullSz.Y)
	}
	if lines := strings.Split(capped2.cachedOut, "\n"); len(lines) != 2 {
		t.Fatalf("expected 2 lines in cachedOut, got %d: %q", len(lines), capped2.cachedOut)
	}
	if !strings.HasSuffix(capped2.cachedOut, "…") && !strings.HasSuffix(capped2.cachedOut, "...") {
		t.Fatalf("expected ellipsis on 2-line label, got %q", capped2.cachedOut)
	}
	if strings.Contains(capped1.cachedOut, "\n") {
		t.Fatalf("expected 1-line label without newline, got %q", capped1.cachedOut)
	}

	mgr.BeginFrame(140, 400, 0)
	strikeLines := 0
	for _, cmd := range mgr.Frame().Commands {
		if cmd.Kind == core.CommandLine {
			strikeLines++
		}
	}
	if strikeLines != 1 {
		t.Fatalf("expected 1 strikethrough line from capped1 label, got %d", strikeLines)
	}
}
