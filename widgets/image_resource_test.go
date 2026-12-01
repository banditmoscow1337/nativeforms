package widgets

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"sync"
	"testing"

	"github.com/banditmoscow1337/nativeforms/core"
)

func TestDecodeImageResourceAndImageSetters(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	source.SetNRGBA(1, 0, color.NRGBA{G: 255, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	resource, err := core.DecodeImageResource(&encoded)
	if err != nil || resource.Bounds() != image.Rect(0, 0, 2, 1) || resource.RGBAAt(1, 0).G != 255 {
		t.Fatalf("decoded PNG: resource=%v error=%v", resource, err)
	}
	if _, err := core.DecodeImageResource(nil); err == nil {
		t.Fatal("nil reader was accepted")
	}
	widget := NewImage(resource)
	if widget.Filter != core.FilterBilinear {
		t.Fatal("scaled images should use smooth filtering by default")
	}
	manager := core.New()
	manager.SetRoot(widget)
	manager.BeginFrame(20, 20, 0)
	widget.SetFit(ImageCover)
	if !manager.NeedsFrame() {
		t.Fatal("changing fit did not request a new frame")
	}
	manager.BeginFrame(20, 20, 0)
	widget.SetFilter(core.FilterNearest)
	widget.SetTint(core.RGBA(255, 0, 0, 128))
	if !manager.NeedsFrame() || len(manager.Frame().Commands) != 1 {
		t.Fatal("changing image rendering settings did not invalidate the frame")
	}
	manager.BeginFrame(20, 20, 0)
	command := manager.Frame().Commands[0]
	if command.Kind != core.CommandImage || command.Filter != core.FilterNearest || command.Tint != widget.Tint {
		t.Fatalf("image settings were not applied: %+v", command)
	}
}

func TestImageResourceSnapshotsAndVersion(t *testing.T) {
	source := image.NewNRGBA(image.Rect(5, 7, 7, 8))
	source.SetNRGBA(5, 7, color.NRGBA{R: 255, A: 128})
	first, err := core.NewImageResource(source)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID() == 0 || first.Version() != 1 || first.Bounds() != image.Rect(0, 0, 2, 1) ||
		first.RGBAAt(0, 0) != (color.RGBA{R: 128, A: 128}) {
		t.Fatalf("unexpected image snapshot: id=%d version=%d bounds=%v pixel=%v",
			first.ID(), first.Version(), first.Bounds(), first.RGBAAt(0, 0))
	}
	source.SetNRGBA(5, 7, color.NRGBA{G: 255, A: 255})
	second, err := first.Replace(source)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID() != first.ID() || second.Version() != 2 ||
		first.RGBAAt(0, 0) != (color.RGBA{R: 128, A: 128}) ||
		second.RGBAAt(0, 0) != (color.RGBA{G: 255, A: 255}) {
		t.Fatal("replacing an image changed a frame's old resource or lost its ID/version")
	}
	third, err := first.Replace(source)
	if err != nil || third.Version() != 3 || second.Version() != 2 {
		t.Fatal("updates from the same old snapshot reused a version number")
	}
	if _, err := core.NewImageResource(nil); err == nil {
		t.Fatal("nil image was accepted")
	}
	if _, err := core.NewImageResource(image.NewRGBA(image.Rectangle{})); err == nil {
		t.Fatal("empty image was accepted")
	}
	if _, err := first.Replace(nil); err == nil {
		t.Fatal("nil replacement was accepted")
	}
}

func TestImageWidgetFitsAndSourceClipping(t *testing.T) {
	resource, err := core.NewImageResource(image.NewRGBA(image.Rect(0, 0, 4, 2)))
	if err != nil {
		t.Fatal(err)
	}
	widget := NewImage(resource)
	if widget.Measure(core.Constraints{}) != (core.Vec2{X: 4, Y: 2}) {
		t.Fatal("image did not measure its natural dimensions")
	}
	widget.Arrange(core.Rect{W: 8, H: 8})
	commands := make([]core.DrawCommand, 0, 3)
	theme := core.DefaultTheme()
	canvas := core.NewCanvas(&commands, core.Rect{W: 8, H: 8}, &theme, nil)
	widget.Paint(&canvas)
	if len(commands) != 1 || commands[0].Rect != (core.Rect{X: 0, Y: 2, W: 8, H: 4}) {
		t.Fatalf("contain mapping: %v", commands)
	}
	commands = commands[:0]
	widget.Fit = ImageCover
	widget.Paint(&canvas)
	if len(commands) != 1 || commands[0].Source != (core.Rect{X: 1, W: 2, H: 2}) ||
		commands[0].Rect != (core.Rect{W: 8, H: 8}) {
		t.Fatalf("cover mapping: %v", commands)
	}
	commands = commands[:0]
	widget.Fit = ImageStretch
	widget.Paint(&canvas)
	if len(commands) != 1 || commands[0].Source != (core.Rect{W: 4, H: 2}) ||
		commands[0].Rect != (core.Rect{W: 8, H: 8}) {
		t.Fatalf("stretch mapping: %v", commands)
	}
	commands = commands[:0]
	canvas.Image(resource, core.Rect{W: 4, H: 2}, core.Rect{X: -1, W: 4, H: 2}, core.RGBA(255, 255, 255, 255), core.FilterNearest)
	if len(commands) != 1 || commands[0].Source != (core.Rect{W: 3, H: 2}) ||
		commands[0].Rect != (core.Rect{X: 1, W: 3, H: 2}) {
		t.Fatalf("outside source was stretched instead of clipped: %v", commands)
	}
	commands = commands[:0]
	canvas.PushClip(core.Rect{X: 2, Y: 2, W: 2, H: 2})
	canvas.RoundedRect(core.Rect{W: 8, H: 8}, 20, core.RGBA(255, 255, 255, 255))
	if len(commands) != 1 || commands[0].Kind != core.CommandRoundedRect ||
		commands[0].Radius != 4 || commands[0].Clip != (core.Rect{X: 2, Y: 2, W: 2, H: 2}) {
		t.Fatalf("rounded corner radius or nested clip: %v", commands)
	}
	canvas.PopClip()
}

func TestFrameKeepsImageSnapshotAndPopupPaintOrder(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	source.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	resource, err := core.NewImageResource(source)
	if err != nil {
		t.Fatal(err)
	}
	root := NewPanel(core.Overlay)
	root.Background = core.RGBA(0, 0, 0, 255)
	widget := NewImage(resource)
	widget.Fit = ImageStretch
	widget.SetAnchor(core.AnchorFill)
	root.Add(widget)
	manager := core.New()
	manager.SetRoot(root)
	manager.OpenPopup(NewImage(resource), core.Rect{X: 1, Y: 1, W: 1, H: 1}, false)
	manager.BeginFrame(2, 2, 0)
	commands := manager.Frame().Commands
	if len(commands) != 3 || commands[0].Kind != core.CommandQuad ||
		commands[1].Kind != core.CommandImage || commands[2].Kind != core.CommandImage ||
		commands[2].Rect != (core.Rect{X: 1, Y: 1, W: 1, H: 1}) {
		t.Fatalf("root/image/popup paint order: %v", commands)
	}
	old := commands[1].Image
	source.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})
	newResource, err := resource.Replace(source)
	if err != nil {
		t.Fatal(err)
	}
	widget.SetImage(newResource)
	if old != resource || old.RGBAAt(0, 0) != (color.RGBA{R: 255, A: 255}) ||
		!manager.NeedsFrame() {
		t.Fatal("image replacement mutated an existing command or failed to invalidate layout")
	}
	manager.SetRoot(NewPanel())
	manager.BeginFrame(2, 2, 0)
	for _, command := range commands {
		if command.Image != nil {
			t.Fatal("reused frame storage still pins a discarded image resource")
		}
	}
}

func TestImageResourceUpdatePreservesSnapshotsAndIsRaceFree(t *testing.T) {
	res, err := core.NewBlankImageResource(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := res.UpdateRGBA(2, 1, []byte{255, 0, 0, 255, 0, 255, 0, 255}); err != nil {
		t.Fatal(err)
	}
	snap1 := res.Snapshot()
	if snap1.Version() != 2 || snap1.RGBAAt(0, 0) != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("unexpected snap1: v=%d px=%v", snap1.Version(), snap1.RGBAAt(0, 0))
	}

	if err := res.UpdateNRGBA(2, 1, []byte{0, 0, 255, 128, 255, 255, 255, 255}); err != nil {
		t.Fatal(err)
	}
	snap2 := res.Snapshot()
	if snap1.Version() != 2 || snap1.RGBAAt(0, 0) != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("UpdateNRGBA mutated prior snapshot: v=%d px=%v", snap1.Version(), snap1.RGBAAt(0, 0))
	}
	if snap2.Version() != 3 || snap2.RGBAAt(0, 0) != (color.RGBA{B: 128, A: 128}) {
		t.Fatalf("unexpected snap2: v=%d px=%v", snap2.Version(), snap2.RGBAAt(0, 0))
	}

	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.SetRGBA(0, 0, color.RGBA{G: 200, A: 255})
	if err := res.UpdateImage(img); err != nil {
		t.Fatal(err)
	}
	if snap2.Bounds() != image.Rect(0, 0, 2, 1) || res.Bounds() != image.Rect(0, 0, 1, 1) {
		t.Fatalf("UpdateImage mutated prior snapshot bounds: snap2=%v res=%v", snap2.Bounds(), res.Bounds())
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		buf := []byte{10, 20, 30, 255}
		for i := 0; i < 200; i++ {
			buf[0] = byte(i)
			_ = res.UpdateRGBA(1, 1, buf)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			snap := res.Snapshot()
			_ = snap.Version()
			_ = snap.RGBAAt(0, 0)
			_ = snap.Pixels()
		}
	}()
	wg.Wait()
}
