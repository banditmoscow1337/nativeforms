package core

import (
	"sync"
	"testing"
)

type testDragSource struct {
	State
	payloadFn     func(pos Vec2) *DragPayload
	payloadCalls  int
	lastOrigin    Vec2
	pointerUps    int
	pointerCancel int
}

func newTestDragSource(fn func(pos Vec2) *DragPayload) *testDragSource {
	s := &testDragSource{payloadFn: fn}
	s.Init(s)
	return s
}

func (s *testDragSource) DragPayloadAt(pos Vec2) *DragPayload {
	s.payloadCalls++
	s.lastOrigin = pos
	if s.payloadFn != nil {
		return s.payloadFn(pos)
	}
	return nil
}

func (s *testDragSource) Handle(event Event) bool {
	switch event.Type {
	case PointerDown:
		return true
	case PointerUp:
		s.pointerUps++
		return true
	case PointerCancel:
		s.pointerCancel++
		return true
	}
	return s.State.Handle(event)
}

type testDropTarget struct {
	State
	acceptKind string
	acceptDrop bool
	dragOvers  []Vec2
	dragLeaves int
	drops      []*DragPayload
	dropPos    Vec2
}

func newTestDropTarget(acceptKind string) *testDropTarget {
	d := &testDropTarget{acceptKind: acceptKind, acceptDrop: true}
	d.Init(d)
	return d
}

func (d *testDropTarget) CanDrop(p *DragPayload, pos Vec2) bool {
	return p != nil && (d.acceptKind == "" || p.Kind == d.acceptKind)
}

func (d *testDropTarget) OnDragOver(p *DragPayload, pos Vec2) {
	d.dragOvers = append(d.dragOvers, pos)
}

func (d *testDropTarget) OnDragLeave() {
	d.dragLeaves++
}

func (d *testDropTarget) OnDrop(p *DragPayload, pos Vec2) bool {
	d.drops = append(d.drops, p)
	d.dropPos = pos
	return d.acceptDrop
}

type testPreviewBox struct {
	State
	paintCalls int
	color      Color
}

func newTestPreviewBox(w, h float32, color Color) *testPreviewBox {
	p := &testPreviewBox{color: color}
	p.Init(p)
	p.SetPreferredSize(Vec2{X: w, Y: h})
	return p
}

func (p *testPreviewBox) Paint(canvas *Canvas) {
	p.paintCalls++
	canvas.Rect(p.Bounds(), p.color)
}

type testPaintedPanel struct {
	State
	color Color
}

func newTestPaintedPanel(color Color) *testPaintedPanel {
	p := &testPaintedPanel{color: color}
	p.Init(p)
	return p
}

func (p *testPaintedPanel) Paint(canvas *Canvas) {
	canvas.Rect(p.Bounds(), p.color)
}

func TestDragSlopAndNormalClick(t *testing.T) {
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)

	root := newTestWidget(false)
	src := newTestDragSource(func(pos Vec2) *DragPayload {
		return &DragPayload{Kind: "jira", Data: "PROJ-1"}
	})
	root.Add(src)
	mgr.SetRoot(root)
	mgr.BeginFrame(400, 300, 0)
	src.SetBounds(Rect{X: 10, Y: 10, W: 100, H: 40})

	// Movement strictly under 5 dp slop must not start a drag and must deliver PointerUp.
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 20, Y: 20})
	mgr.HandleEvent(Event{Type: PointerMove, X: 23, Y: 22}) // dist = sqrt(13) ≈ 3.6 < 5
	if mgr.Dragging() {
		t.Fatal("expected Dragging()=false below drag slop")
	}
	if src.payloadCalls != 0 {
		t.Fatalf("expected DragPayloadAt not called below slop, got %d", src.payloadCalls)
	}
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, X: 23, Y: 22})
	if src.pointerUps != 1 {
		t.Fatalf("expected normal click PointerUp=1, got %d", src.pointerUps)
	}
	if src.pointerCancel != 0 {
		t.Fatalf("expected no PointerCancel on normal click, got %d", src.pointerCancel)
	}
}

func TestDragAndDropRoutingAndNestedSource(t *testing.T) {
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)

	var endCalled int
	var endDropped bool

	root := newTestWidget(false)
	src := newTestDragSource(func(pos Vec2) *DragPayload {
		return &DragPayload{
			Kind: "jira",
			Data: "TG-42",
			OnEnd: func(dropped bool) {
				endCalled++
				endDropped = dropped
			},
		}
	})
	// Child inside DragSource (like a label inside a Jira card).
	childLabel := newTestWidget(false)
	src.Add(childLabel)

	targetA := newTestDropTarget("jira")
	targetB := newTestDropTarget("jira")
	rejectTarget := newTestDropTarget("other-kind")
	root.Add(src, targetA, targetB, rejectTarget)
	mgr.SetRoot(root)
	mgr.BeginFrame(600, 400, 0)

	src.SetBounds(Rect{X: 10, Y: 10, W: 120, H: 50})
	childLabel.SetBounds(Rect{X: 15, Y: 15, W: 100, H: 30})
	targetA.SetBounds(Rect{X: 160, Y: 10, W: 120, H: 100})
	targetB.SetBounds(Rect{X: 300, Y: 10, W: 120, H: 100})
	rejectTarget.SetBounds(Rect{X: 440, Y: 10, W: 120, H: 100})

	// Press on child inside DragSource and drag >= 5 dp.
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 30, Y: 25})
	mgr.HandleEvent(Event{Type: PointerMove, X: 36, Y: 25}) // dx=6 >= 5

	if !mgr.Dragging() {
		t.Fatal("expected Dragging()=true after exceeding drag slop")
	}
	if src.lastOrigin != (Vec2{X: 30, Y: 25}) {
		t.Fatalf("expected DragPayloadAt origin (30,25), got %+v", src.lastOrigin)
	}
	if mgr.DragPayload() == nil || mgr.DragPayload().Data != "TG-42" {
		t.Fatalf("unexpected active payload: %+v", mgr.DragPayload())
	}
	if childLabel.UIState().Pressed() || mgr.Captured() != nil {
		t.Fatal("expected captured/pressed to be cleared when drag starts")
	}

	// Move over rejectTarget -> CanDrop=false, no OnDragOver.
	mgr.HandleEvent(Event{Type: PointerMove, X: 460, Y: 40})
	if len(rejectTarget.dragOvers) != 0 {
		t.Fatalf("rejectTarget should not receive OnDragOver, got %d", len(rejectTarget.dragOvers))
	}

	// Move over targetA -> OnDragOver called.
	mgr.HandleEvent(Event{Type: PointerMove, X: 200, Y: 50})
	if len(targetA.dragOvers) != 1 || targetA.dragLeaves != 0 {
		t.Fatalf("expected targetA dragOvers=1 leaves=0, got %d/%d", len(targetA.dragOvers), targetA.dragLeaves)
	}

	// Move over targetB -> targetA.OnDragLeave + targetB.OnDragOver.
	mgr.HandleEvent(Event{Type: PointerMove, X: 340, Y: 60})
	if targetA.dragLeaves != 1 {
		t.Fatalf("expected targetA.OnDragLeave once, got %d", targetA.dragLeaves)
	}
	if len(targetB.dragOvers) != 1 {
		t.Fatalf("expected targetB.OnDragOver once, got %d", len(targetB.dragOvers))
	}

	// Drop on targetB.
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, X: 350, Y: 65})
	if mgr.Dragging() {
		t.Fatal("expected Dragging()=false after drop")
	}
	if len(targetB.drops) != 1 || targetB.drops[0].Data != "TG-42" {
		t.Fatalf("expected targetB to receive drop TG-42, got %+v", targetB.drops)
	}
	if targetB.dropPos != (Vec2{X: 350, Y: 65}) {
		t.Fatalf("expected dropPos (350,65), got %+v", targetB.dropPos)
	}
	if targetB.dragLeaves != 0 {
		t.Fatalf("expected no OnDragLeave on successful drop, got %d", targetB.dragLeaves)
	}
	if endCalled != 1 || !endDropped {
		t.Fatalf("expected OnEnd(true) once, got called=%d dropped=%v", endCalled, endDropped)
	}
}

func TestDragCancelByEscapeAndRightClick(t *testing.T) {
	cases := []struct {
		name  string
		event Event
	}{
		{"KeyEscape", Event{Type: KeyDown, Key: KeyEscape}},
		{"MouseRight", Event{Type: PointerDown, Button: MouseRight, X: 200, Y: 50}},
		{"PointerCancel", Event{Type: PointerCancel, X: 200, Y: 50}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mgr := New()
			defer mgr.Close()
			mgr.SetInteractive(true)

			var endCalled int
			var endDropped bool
			preview := newTestPreviewBox(80, 32, Color{R: 1, G: 0, B: 0, A: 1})

			root := newTestWidget(false)
			src := newTestDragSource(func(pos Vec2) *DragPayload {
				return &DragPayload{
					Kind:    "jira",
					Data:    "CANCEL-1",
					Preview: preview,
					OnEnd: func(dropped bool) {
						endCalled++
						endDropped = dropped
					},
				}
			})
			target := newTestDropTarget("jira")
			target.SetContextMenu([]MenuItem{{ID: "ctx", Label: "Should Not Open"}})
			root.Add(src, target)
			mgr.SetRoot(root)
			mgr.BeginFrame(400, 300, 0)
			src.SetBounds(Rect{X: 10, Y: 10, W: 100, H: 40})
			target.SetBounds(Rect{X: 150, Y: 10, W: 120, H: 100})

			mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 20, Y: 20})
			mgr.HandleEvent(Event{Type: PointerMove, X: 200, Y: 50})
			if !mgr.Dragging() {
				t.Fatal("expected active drag")
			}
			if preview.UIState().Manager() != mgr {
				t.Fatal("expected preview to be bound to manager during drag")
			}

			if !mgr.HandleEvent(tc.event) {
				t.Fatalf("expected %s to be handled while dragging", tc.name)
			}
			if mgr.Dragging() {
				t.Fatalf("expected drag to be cancelled by %s", tc.name)
			}
			if target.dragLeaves != 1 {
				t.Fatalf("expected target.OnDragLeave=1, got %d", target.dragLeaves)
			}
			if len(target.drops) != 0 {
				t.Fatalf("expected no OnDrop on cancel, got %d", len(target.drops))
			}
			if endCalled != 1 || endDropped {
				t.Fatalf("expected OnEnd(false) once, got called=%d dropped=%v", endCalled, endDropped)
			}
			if preview.UIState().Manager() != nil {
				t.Fatal("expected preview to be unbound after cancel")
			}
			if mgr.PopupCount() != 0 {
				t.Fatalf("expected no context menu popup opened on right-click cancel, got %d", mgr.PopupCount())
			}
		})
	}
}

func TestDragPreviewRenderedInTopOverlayLayer(t *testing.T) {
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)

	rootColor := Color{R: 0.1, G: 0.2, B: 0.3, A: 1}
	popupColor := Color{R: 0.2, G: 0.4, B: 0.6, A: 1}
	previewColor := Color{R: 0.9, G: 0.3, B: 0.1, A: 1}

	root := newTestPaintedPanel(rootColor)
	preview := newTestPreviewBox(90, 36, previewColor)
	src := newTestDragSource(func(pos Vec2) *DragPayload {
		return &DragPayload{
			Kind:    "jira",
			Preview: preview,
		}
	})
	root.Add(src)
	mgr.SetRoot(root)
	mgr.BeginFrame(500, 400, 0)
	src.SetBounds(Rect{X: 10, Y: 10, W: 100, H: 40})

	// Open a passive popup so we can verify drag preview renders above popups.
	popup := newTestPaintedPanel(popupColor)
	mgr.OpenPopup(popup, Rect{X: 200, Y: 200, W: 100, H: 60}, false)
	// Re-arm drag after OpenPopup.
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 20, Y: 20})
	mgr.HandleEvent(Event{Type: PointerMove, X: 140, Y: 80})
	if !mgr.Dragging() {
		t.Fatal("expected active drag")
	}

	mgr.BeginFrame(500, 400, 0)
	if preview.paintCalls != 1 {
		t.Fatalf("expected preview.Paint called once, got %d", preview.paintCalls)
	}
	wantBounds := Rect{
		X: 140 + defaultDragPreviewOffset.X,
		Y: 80 + defaultDragPreviewOffset.Y,
		W: 90,
		H: 36,
	}
	if preview.Bounds() != wantBounds {
		t.Fatalf("preview bounds = %+v, want %+v", preview.Bounds(), wantBounds)
	}
	cmds := mgr.Frame().Commands
	if len(cmds) == 0 {
		t.Fatal("expected draw commands in frame")
	}
	last := cmds[len(cmds)-1]
	if last.Tint != previewColor {
		t.Fatalf("expected drag preview to be the topmost draw command, got last tint %+v", last.Tint)
	}
}

func TestDragPaintPreviewCallbackAndCustomOffset(t *testing.T) {
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)

	var paintedPos Vec2
	var painted int
	ghostColor := Color{R: 0.3, G: 0.8, B: 0.4, A: 1}

	root := newTestWidget(false)
	src := newTestDragSource(func(pos Vec2) *DragPayload {
		return &DragPayload{
			Kind:          "card",
			PreviewOffset: Vec2{X: -10, Y: -8},
			PaintPreview: func(canvas *Canvas, p Vec2) {
				painted++
				paintedPos = p
				canvas.Rect(Rect{X: p.X, Y: p.Y, W: 60, H: 24}, ghostColor)
			},
		}
	})
	root.Add(src)
	mgr.SetRoot(root)
	mgr.BeginFrame(400, 300, 0)
	src.SetBounds(Rect{X: 10, Y: 10, W: 100, H: 40})

	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 20, Y: 20})
	mgr.HandleEvent(Event{Type: PointerMove, X: 100, Y: 90})
	mgr.BeginFrame(400, 300, 0)

	if painted != 1 || paintedPos != (Vec2{X: 90, Y: 82}) {
		t.Fatalf("expected PaintPreview once at (90,82), got count=%d pos=%+v", painted, paintedPos)
	}
}

func TestDragSubtreeRemovalAndConcurrentReads(t *testing.T) {
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)

	root := newTestWidget(false)
	src := newTestDragSource(func(pos Vec2) *DragPayload {
		return &DragPayload{Kind: "jira", Data: "RACE-1"}
	})
	target := newTestDropTarget("jira")
	root.Add(src, target)
	mgr.SetRoot(root)
	mgr.BeginFrame(400, 300, 0)
	src.SetBounds(Rect{X: 10, Y: 10, W: 100, H: 40})
	target.SetBounds(Rect{X: 150, Y: 10, W: 120, H: 100})

	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 20, Y: 20})
	mgr.HandleEvent(Event{Type: PointerMove, X: 180, Y: 50})
	if !mgr.Dragging() {
		t.Fatal("expected active drag")
	}

	// Removing source mid-drag (e.g. virtualized list recycling) must keep drag alive.
	root.Remove(src)
	if !mgr.Dragging() {
		t.Fatal("expected drag to remain active after source removal")
	}

	// Removing active target must notify OnDragLeave cleanly.
	root.Remove(target)
	if target.dragLeaves != 1 {
		t.Fatalf("expected removed active target to receive OnDragLeave, got %d", target.dragLeaves)
	}

	// Concurrent reads of drag inspection accessors under -race.
	var wg sync.WaitGroup
	wg.Add(4)
	for i := 0; i < 4; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = mgr.Dragging()
				_ = mgr.DragPayload()
				_ = mgr.DragPosition()
			}
		}()
	}
	for j := 0; j < 50; j++ {
		mgr.HandleEvent(Event{Type: PointerMove, X: float32(100 + j), Y: 60})
	}
	mgr.CancelDrag()
	wg.Wait()
}
