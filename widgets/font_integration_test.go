package widgets

import (
	"encoding/binary"
	"math"
	"sort"
	"testing"

	"github.com/banditmoscow1337/nativeforms/font"

	"github.com/banditmoscow1337/nativeforms/core"
)

func buildTestSFNT(characters map[rune]uint16) []byte {
	put16 := binary.BigEndian.PutUint16
	put32 := binary.BigEndian.PutUint32
	head := make([]byte, 54)
	put16(head[18:], 1000)
	put16(head[50:], 1)
	hhea := make([]byte, 36)
	put16(hhea[4:], 800)
	put16(hhea[6:], 0xff38)
	put16(hhea[8:], 100)
	put16(hhea[34:], 6)
	maxp := make([]byte, 6)
	put16(maxp[4:], 6)
	hmtx := make([]byte, 24)
	for id := 0; id < 6; id++ {
		advance := uint16(600)
		if id == 5 {
			advance = 0
		}
		put16(hmtx[id*4:], advance)
	}
	glyph := func(width, height int16) []byte {
		b := make([]byte, 34)
		put16(b[0:], 1)
		put16(b[6:], uint16(width))
		put16(b[8:], uint16(height))
		put16(b[10:], 3)
		for i := 0; i < 4; i++ {
			b[14+i] = 1
		}
		put16(b[20:], uint16(width))
		put16(b[24:], uint16(-width))
		put16(b[30:], uint16(height))
		return b
	}
	var glyf []byte
	loca := make([]byte, 28)
	for id := 1; id < 6; id++ {
		put32(loca[(id+1)*4:], uint32(len(glyf)+34))
		if id == 5 {
			glyf = append(glyf, glyph(200, 100)...)
		} else {
			glyf = append(glyf, glyph(500, 700)...)
		}
	}
	keys := make([]rune, 0, len(characters))
	for character := range characters {
		keys = append(keys, character)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	cmapSub := make([]byte, 16+len(keys)*12)
	put16(cmapSub[0:], 12)
	put32(cmapSub[4:], uint32(len(cmapSub)))
	put32(cmapSub[12:], uint32(len(keys)))
	for i, character := range keys {
		p := 16 + i*12
		put32(cmapSub[p:], uint32(character))
		put32(cmapSub[p+4:], uint32(character))
		put32(cmapSub[p+8:], uint32(characters[character]))
	}
	cmap := make([]byte, 12+len(cmapSub))
	put16(cmap[2:], 1)
	put16(cmap[4:], 3)
	put16(cmap[6:], 10)
	put32(cmap[8:], 12)
	copy(cmap[12:], cmapSub)
	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"hmtx", hmtx}, {"loca", loca}, {"glyf", glyf}, {"cmap", cmap},
	}
	data := make([]byte, 12+len(tables)*16)
	put32(data[0:], 0x00010000)
	put16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		p := 12 + i*16
		copy(data[p:], table.tag)
		put32(data[p+8:], uint32(len(data)))
		put32(data[p+12:], uint32(len(table.data)))
		data = append(data, table.data...)
	}
	return data
}

func stageFiveTestContext(t *testing.T) *font.Context {
	t.Helper()
	ctx := font.NewContext()
	if err := ctx.AddFont("primary", 400, false, buildTestSFNT(map[rune]uint16{'A': 1, 'Е': 2, 'А': 4})); err != nil {
		t.Fatalf("AddFont primary: %v", err)
	}
	if err := ctx.AddFont("fallback", 400, false, buildTestSFNT(map[rune]uint16{'V': 1, 'Ё': 3, '\u0301': 5})); err != nil {
		t.Fatalf("AddFont fallback: %v", err)
	}
	return ctx
}

func nearStageFive(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }

func TestFontContextCanvasAndTextFieldUseSameLayout(t *testing.T) {
	ctx := stageFiveTestContext(t)
	spec := font.Spec{Family: "primary", Size: 16, Scale: 2}
	var commands []core.DrawCommand
	theme := core.DefaultTheme()
	canvas := core.NewCanvas(&commands, core.Rect{W: 200, H: 60}, &theme, ctx)
	canvas.TextStyled("AV", core.Rect{X: 10, Y: 0, W: 100, H: 40}, spec, core.TextLeft, theme.Text)
	line := ctx.Layout("AV", spec)
	if len(commands) != 2 || commands[0].Kind != core.CommandMask || commands[1].Kind != core.CommandMask ||
		!nearStageFive(commands[1].Rect.X-commands[0].Rect.X, line.Glyphs[1].X-line.Glyphs[0].X) {
		t.Fatalf("paint positions differ from the layout: %+v", commands)
	}
	field := NewTextField("AV", nil)
	field.Font = spec
	manager := core.New()
	manager.SetFontContext(ctx)
	manager.SetRoot(field)
	manager.BeginFrame(240, 48, 0)
	inner, r, lines, h := field.textGeometry()
	field.editor.Move(1, false)
	point := field.caretPoint(inner, r, lines, h)
	if !nearStageFive(point.X-inner.X, ctx.CaretX("AV", spec, 1)) || field.positionAt(point.X, point.Y) != 1 {
		t.Fatalf("caret/hit-test drift: point %v, caret %v", point, ctx.CaretX("AV", spec, 1))
	}
	mw, _ := ctx.Measure("AV", spec)
	if len(manager.Frame().Commands) == 0 || mw != line.Advance {
		t.Fatal("manager font context was ignored")
	}
}

func TestTextEditorUndoByteLimit(t *testing.T) {
	e := NewTextEditor("initial document")
	e.UndoByteLimit = 4
	e.SelectAll()
	e.Replace("ab")
	e.SelectAll()
	e.Replace("cd")
	e.SelectAll()
	e.Replace("ef")
	if !e.Undo() || e.Text != "cd" || !e.Undo() || e.Text != "ab" || e.Undo() {
		t.Fatalf("undo exceeded byte limit: text %q, snapshots %d", e.Text, len(e.undo))
	}
	used := 0
	for _, snapshot := range e.undo {
		used += len(snapshot.text)
	}
	for _, snapshot := range e.redo {
		used += len(snapshot.text)
	}
	if used > e.UndoByteLimit {
		t.Fatalf("combined undo/redo memory exceeded budget: %d", used)
	}
	if !e.Redo() || e.Text != "cd" || !e.Redo() || e.Text != "ef" {
		t.Fatal("redo history lost within the budget")
	}
}

func TestPasswordClusterOffsetsWithFontContext(t *testing.T) {
	ctx := stageFiveTestContext(t)
	field := NewTextField("Е\u0308A", nil)
	field.Password = true
	manager := core.New()
	manager.SetFontContext(ctx)
	manager.SetRoot(field)
	masked := field.displayRunes()
	if string(masked) != "*\u034f*" || font.NextGrapheme(masked, 0) != 2 {
		t.Fatalf("password split a grapheme cluster: %q", string(masked))
	}
	line := ctx.Layout(string(masked), font.Spec{Size: field.Theme().FontSize})
	if len(line.Carets) != 4 || line.Carets[0] != line.Carets[1] || line.Carets[2] <= line.Carets[1] {
		t.Fatalf("password caret positions: %v", line.Carets)
	}
}
