package core

import (
	"math"
	"strings"
	"testing"

	"github.com/banditmoscow1337/nativeforms/font"
)

func TestCanvasTextStyledStrikethrough(t *testing.T) {
	tint := RGBA(220, 220, 220, 255)
	bounds := Rect{X: 10, Y: 20, W: 240, H: 60}

	t.Run("TrueType", func(t *testing.T) {
		ctx := font.NewSystemContext()
		spec := font.Spec{Size: 28, Strikethrough: false}
		var cmds []DrawCommand
		c := NewCanvas(&cmds, Rect{W: 400, H: 200}, nil, ctx)
		c.TextStyled("Completed task", bounds, spec, TextLeft, tint)
		for _, cmd := range cmds {
			if cmd.Kind == CommandLine {
				t.Fatalf("unexpected CommandLine when Strikethrough is false: %+v", cmd)
			}
		}

		_, _, _, missesBefore := ctx.LayoutCacheStats()
		cmds = cmds[:0]
		spec.Strikethrough = true
		c.TextStyled("Completed task", bounds, spec, TextLeft, tint)
		_, _, _, missesAfter := ctx.LayoutCacheStats()
		if missesAfter != missesBefore {
			t.Fatalf("Strikethrough should share layout cache entry (misses %d -> %d)", missesBefore, missesAfter)
		}

		var lines []DrawCommand
		for _, cmd := range cmds {
			if cmd.Kind == CommandLine {
				lines = append(lines, cmd)
			}
		}
		if len(lines) != 1 {
			t.Fatalf("expected 1 strikethrough CommandLine, got %d", len(lines))
		}
		line := ctx.LayoutShared("Completed task", spec)
		y := bounds.Y + (bounds.H-line.Height())*0.5
		if line.Height() > bounds.H {
			y = bounds.Y
		}
		y = float32(math.Round(float64(y)))
		wantY := y + line.Ascent - line.Ascent*0.35
		wantWidth := MaxFloat32(1, spec.Size/14)
		got := lines[0]
		if math.Abs(float64(got.From.Y-wantY)) > 0.01 || math.Abs(float64(got.To.Y-wantY)) > 0.01 {
			t.Fatalf("strike Y = (%v, %v), want %v", got.From.Y, got.To.Y, wantY)
		}
		if math.Abs(float64(got.Width-wantWidth)) > 0.01 {
			t.Fatalf("strike thickness = %v, want %v", got.Width, wantWidth)
		}
		if got.To.X <= got.From.X {
			t.Fatalf("strike line has non-positive width: from %v to %v", got.From.X, got.To.X)
		}
		if got.Tint != tint {
			t.Fatalf("strike tint = %+v, want %+v", got.Tint, tint)
		}

		// Multiline should draw one strikethrough per non-empty line.
		cmds = cmds[:0]
		c.TextStyled("Line one\nLine two", Rect{X: 10, Y: 20, W: 240, H: 120}, spec, TextLeft, tint)
		lineCount := 0
		for _, cmd := range cmds {
			if cmd.Kind == CommandLine {
				lineCount++
			}
		}
		if lineCount != 2 {
			t.Fatalf("expected 2 strikethrough lines for 2-line text, got %d", lineCount)
		}
	})

	t.Run("AtlasFallback", func(t *testing.T) {
		var cmds []DrawCommand
		c := NewCanvas(&cmds, Rect{W: 400, H: 200}, nil, nil)
		spec := font.Spec{Size: 14, Strikethrough: true}
		c.TextStyled("Done item", bounds, spec, TextLeft, tint)
		var lines []DrawCommand
		for _, cmd := range cmds {
			if cmd.Kind == CommandLine {
				lines = append(lines, cmd)
			}
		}
		if len(lines) != 1 {
			t.Fatalf("expected 1 strikethrough line in atlas fallback, got %d", len(lines))
		}
		if lines[0].Width != 1 {
			t.Fatalf("expected thickness 1 for size 14, got %v", lines[0].Width)
		}
	})
}

func TestCanvasTextSingleLineRunesStrikethrough(t *testing.T) {
	tint := RGBA(200, 210, 220, 255)
	bounds := Rect{X: 12, Y: 10, W: 200, H: 32}

	var cmds []DrawCommand
	c := NewCanvas(&cmds, Rect{W: 300, H: 100}, nil, nil)
	c.TextSingleLineRunes([]rune("Plain"), bounds, 16, tint)
	for _, cmd := range cmds {
		if cmd.Kind == CommandLine {
			t.Fatalf("unexpected CommandLine in plain TextSingleLineRunes")
		}
	}

	cmds = cmds[:0]
	spec := font.Spec{Size: 28, Strikethrough: true}
	c.TextSingleLineRunesStyled([]rune("Struck"), bounds, spec, tint)
	var lines []DrawCommand
	for _, cmd := range cmds {
		if cmd.Kind == CommandLine {
			lines = append(lines, cmd)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("expected 1 strikethrough CommandLine, got %d", len(lines))
	}
	if math.Abs(float64(lines[0].Width-2)) > 0.01 {
		t.Fatalf("expected thickness 2 for size 28, got %v", lines[0].Width)
	}
	if lines[0].To.X <= lines[0].From.X {
		t.Fatalf("expected positive strike length, got %v -> %v", lines[0].From.X, lines[0].To.X)
	}
}

func TestTruncateLines(t *testing.T) {
	spec := font.Spec{Size: 14}
	ctx := font.NewSystemContext()

	t.Run("NoTruncationNeeded", func(t *testing.T) {
		got := TruncateLines("Short title", 300, 2, true, spec, nil)
		if got != "Short title" {
			t.Fatalf("got %q, want %q", got, "Short title")
		}
	})

	t.Run("SingleLineEllipsis", func(t *testing.T) {
		text := "Очень длинное название задачи для карточки календаря"
		got := TruncateLines(text, 90, 1, true, spec, nil)
		if strings.Contains(got, "\n") {
			t.Fatalf("expected single line, got %q", got)
		}
		if !strings.HasSuffix(got, "…") {
			t.Fatalf("expected ellipsis suffix, got %q", got)
		}
		if w := font.MeasureTextLine(got, spec.Size); w > 90.01 {
			t.Fatalf("truncated line width %v exceeds maxWidth 90: %q", w, got)
		}
	})

	t.Run("MultiLineEllipsisAtlasAndTrueType", func(t *testing.T) {
		text := "Подготовить презентацию для созвона с командой разработки и отправить ссылку"
		for _, fc := range []*font.Context{nil, ctx} {
			got := TruncateLines(text, 120, 2, true, spec, fc)
			parts := strings.Split(got, "\n")
			if len(parts) != 2 {
				t.Fatalf("expected 2 lines, got %d: %q", len(parts), got)
			}
			last := parts[1]
			if !strings.HasSuffix(last, "…") && !strings.HasSuffix(last, "...") {
				t.Fatalf("expected ellipsis on final line, got %q", got)
			}
			var lastW float32
			if fc != nil {
				lastW = fc.Advance(last, spec)
			} else {
				lastW = font.MeasureTextLine(last, spec.Size)
			}
			if lastW > 120.5 {
				t.Fatalf("final line width %v exceeds maxWidth 120: %q", lastW, last)
			}
		}
	})

	t.Run("HardNewlinesTruncatedWithEllipsis", func(t *testing.T) {
		got := TruncateLines("First\nSecond\nThird", 300, 2, true, spec, nil)
		if got != "First\nSecond…" {
			t.Fatalf("got %q, want %q", got, "First\nSecond…")
		}
		gotNoEllipsis := TruncateLines("First\nSecond\nThird", 300, 2, false, spec, nil)
		if gotNoEllipsis != "First\nSecond" {
			t.Fatalf("got %q, want %q", gotNoEllipsis, "First\nSecond")
		}
	})

	t.Run("HardNewlineFitExactBoundary", func(t *testing.T) {
		// Force Second to fit maxWidth, but Second + "…" to exceed maxWidth.
		wSecond := font.MeasureTextLine("Second", spec.Size)
		got := TruncateLines("First\nSecond\nThird", wSecond+0.1, 2, true, spec, nil)
		parts := strings.Split(got, "\n")
		if len(parts) != 2 {
			t.Fatalf("expected 2 lines, got %q", got)
		}
		if !strings.HasSuffix(parts[1], "…") {
			t.Fatalf("expected ellipsis even at exact fit boundary, got %q", parts[1])
		}
		if w := font.MeasureTextLine(parts[1], spec.Size); w > wSecond+0.2 {
			t.Fatalf("ellipsized line %q width %v exceeds limit %v", parts[1], w, wSecond+0.1)
		}
	})
}
