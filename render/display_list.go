package render

import (
	"fmt"
	"image"
	"math"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

// DisplayList owns its command stream and glyph masks. ImageResource already
// owns immutable pixels and versions, so snapshots retain those by reference.
// A list may outlive the Manager's next BeginFrame or an in-flight GPU frame.
type DisplayList struct {
	width, height int
	commands      []ui.DrawCommand
	damage        image.Rectangle
}

// Size returns the logical viewport dimensions of the display list, or
// image.Point{} if list is nil.
func (list *DisplayList) Size() image.Point {
	if list == nil {
		return image.Point{}
	}
	return image.Pt(list.width, list.height)
}

// Damage is a conservative pixel region changed since previous. The first
// snapshot and a resize invalidate the entire viewport.
func (list *DisplayList) Damage() image.Rectangle {
	if list == nil {
		return image.Rectangle{}
	}
	return list.damage
}

// Frame returns a detached copy; callers may edit it without changing a list.
func (list *DisplayList) Frame() ui.Frame {
	if list == nil {
		return ui.Frame{}
	}
	return ui.Frame{Width: list.width, Height: list.height, Commands: cloneCommands(list.commands)}
}

func cloneCommands(commands []ui.DrawCommand) []ui.DrawCommand {
	result := make([]ui.DrawCommand, len(commands))
	for i, command := range commands {
		if command.Image != nil {
			command.Image = command.Image.Snapshot()
		}
		result[i] = command
	}
	return result
}

// Freeze validates and snapshots frame into an immutable [DisplayList],
// computing conservative damage relative to previous.
func Freeze(frame ui.Frame, previous *DisplayList) (*DisplayList, error) {
	if frame.Width <= 0 || frame.Height <= 0 {
		return nil, fmt.Errorf("render: invalid frame dimensions %d x %d", frame.Width, frame.Height)
	}
	for _, command := range frame.Commands {
		if command.Kind > ui.CommandRoundedRect {
			return nil, fmt.Errorf("render: unsupported command %d", command.Kind)
		}
		if command.Kind == ui.CommandImage && command.Filter > ui.FilterBilinear {
			return nil, fmt.Errorf("render: unsupported image filter %d", command.Filter)
		}
	}
	list := &DisplayList{width: frame.Width, height: frame.Height, commands: cloneCommands(frame.Commands)}
	viewport := image.Rect(0, 0, frame.Width, frame.Height)
	if previous == nil || previous.width != frame.Width || previous.height != frame.Height {
		list.damage = viewport
		return list, nil
	}
	prevCmds, currCmds := previous.commands, list.commands
	prefix := 0
	for prefix < len(prevCmds) && prefix < len(currCmds) && sameCommand(prevCmds[prefix], currCmds[prefix]) {
		prefix++
	}
	prevEnd, currEnd := len(prevCmds), len(currCmds)
	for prevEnd > prefix && currEnd > prefix && sameCommand(prevCmds[prevEnd-1], currCmds[currEnd-1]) {
		prevEnd--
		currEnd--
	}
	for i := prefix; i < prevEnd; i++ {
		list.damage = list.damage.Union(commandBounds(prevCmds[i], viewport))
	}
	for i := prefix; i < currEnd; i++ {
		list.damage = list.damage.Union(commandBounds(currCmds[i], viewport))
	}
	return list, nil
}

func sameCommand(a, b ui.DrawCommand) bool {
	if a.Kind != b.Kind || a.Rect != b.Rect || a.UV != b.UV || a.Clip != b.Clip ||
		a.Tint != b.Tint || a.From != b.From || a.To != b.To || a.Width != b.Width ||
		a.Source != b.Source || a.Filter != b.Filter || a.Radius != b.Radius {
		return false
	}
	if a.Image != b.Image {
		if a.Image == nil || b.Image == nil || a.Image.ID() != b.Image.ID() || a.Image.Version() != b.Image.Version() {
			return false
		}
	}
	return a.Mask == b.Mask
}

func commandBounds(c ui.DrawCommand, viewport image.Rectangle) image.Rectangle {
	r := c.Rect
	if c.Kind == ui.CommandLine {
		half := c.Width * .5
		r = ui.Rect{X: min(c.From.X, c.To.X) - half, Y: min(c.From.Y, c.To.Y) - half,
			W: float32(math.Abs(float64(c.From.X-c.To.X))) + c.Width,
			H: float32(math.Abs(float64(c.From.Y-c.To.Y))) + c.Width}
	}
	x0, y0 := max(r.X, c.Clip.X), max(r.Y, c.Clip.Y)
	x1, y1 := min(r.X+r.W, c.Clip.X+c.Clip.W), min(r.Y+r.H, c.Clip.Y+c.Clip.H)
	if x1 <= x0 || y1 <= y0 {
		return image.Rectangle{}
	}
	return image.Rect(int(math.Floor(float64(x0))), int(math.Floor(float64(y0))),
		int(math.Ceil(float64(x1))), int(math.Ceil(float64(y1)))).Intersect(viewport)
}
