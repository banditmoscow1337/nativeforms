package widgets

import "github.com/banditmoscow1337/nativeforms/core"

const (
	swipeDefaultSlopDP      float32 = 8
	swipeAxisDominanceRatio float32 = 1.3
	swipeDefaultThresholdDP float32 = 56
)

// SwipeContainer wraps a single Content component and detects horizontal touch
// swipes via [core.TouchInterceptor] without interfering with vertical
// [ScrollPanel] or [VirtualList] scrolling.
type SwipeContainer struct {
	core.State
	Content      core.Component
	Threshold    float32
	Slop         float32
	AllowMouse   bool
	OnSwipeLeft  func()
	OnSwipeRight func()
	OnDragOffset func(dx float32)

	tracking  bool
	swiping   bool
	pointerID int32
	startX    float32
	startY    float32
	dragX     float32
}

var _ core.TouchInterceptor = (*SwipeContainer)(nil)

// NewSwipeContainer creates a [SwipeContainer] wrapping content with left/right swipe callbacks.
func NewSwipeContainer(content core.Component, onSwipeLeft, onSwipeRight func()) *SwipeContainer {
	s := &SwipeContainer{
		Content:      content,
		Threshold:    swipeDefaultThresholdDP,
		Slop:         swipeDefaultSlopDP,
		OnSwipeLeft:  onSwipeLeft,
		OnSwipeRight: onSwipeRight,
	}
	s.Init(s)
	if content != nil {
		s.Add(content)
	}
	return s
}

// SetContent replaces the wrapped [SwipeContainer.Content] component and invalidates layout.
func (s *SwipeContainer) SetContent(content core.Component) {
	if s.Content != nil {
		s.Remove(s.Content)
	}
	s.Content = content
	if content != nil {
		s.Add(content)
	}
	s.InvalidateLayout()
}

// DragOffset returns the active horizontal drag offset in logical pixels (0 when idle).
func (s *SwipeContainer) DragOffset() float32 { return s.dragX }

func (s *SwipeContainer) effectiveSlop() float32 {
	if s.Slop > 0 {
		return s.Slop
	}
	return swipeDefaultSlopDP
}

func (s *SwipeContainer) effectiveThreshold() float32 {
	if s.Threshold > 0 {
		return s.Threshold
	}
	return swipeDefaultThresholdDP
}

func (s *SwipeContainer) canSwipeDirection(dx float32) bool {
	if s.OnDragOffset != nil {
		return true
	}
	if dx < 0 {
		return s.OnSwipeLeft != nil
	}
	if dx > 0 {
		return s.OnSwipeRight != nil
	}
	return false
}

func (s *SwipeContainer) acceptsPointer(kind core.PointerKind) bool {
	return kind == core.PointerTouch || (s.AllowMouse && kind == core.PointerMouse)
}

// Measure computes the container size from its visible content under c; implements [core.Component].
func (s *SwipeContainer) Measure(c core.Constraints) core.Vec2 {
	var sz core.Vec2
	if s.Content != nil && s.Content.UIState().Visible() {
		sz = s.Content.Measure(c)
	}
	return core.MeasureWithState(&s.State, sz, c)
}

// Arrange positions [SwipeContainer.Content] to fill bounds; implements [core.Component].
func (s *SwipeContainer) Arrange(bounds core.Rect) {
	s.SetBounds(bounds)
	if s.Content != nil && s.Content.UIState().Visible() {
		s.Content.Arrange(bounds)
	}
}

// InterceptTouch implements [core.TouchInterceptor], claiming horizontal swipes
// once |dx| > slop && |dx| > |dy|*1.3 while yielding vertical drags to scroll views.
func (s *SwipeContainer) InterceptTouch(event core.Event) bool {
	if !s.Enabled() || event.PointerKind != core.PointerTouch {
		return false
	}
	switch event.Type {
	case core.PointerDown:
		if event.Button != core.MouseLeft || !s.Bounds().Contains(event.X, event.Y) {
			return false
		}
		s.tracking = true
		s.swiping = false
		s.pointerID = event.PointerID
		s.startX = event.X
		s.startY = event.Y
		s.dragX = 0
		return false

	case core.PointerMove:
		if !s.tracking || s.swiping || event.PointerID != s.pointerID {
			return false
		}
		dx := event.X - s.startX
		dy := event.Y - s.startY
		adx := absFloat32(dx)
		ady := absFloat32(dy)
		slop := s.effectiveSlop()
		if ady > slop && ady >= adx {
			// Vertical gesture dominates — yield to ScrollPanel / VirtualList.
			s.tracking = false
			return false
		}
		if adx > slop && adx > ady*swipeAxisDominanceRatio && s.canSwipeDirection(dx) {
			s.swiping = true
			s.dragX = dx
			if mgr := s.Manager(); mgr != nil {
				mgr.CapturePointer(s, core.MouseLeft)
			}
			if s.OnDragOffset != nil {
				s.OnDragOffset(dx)
			}
			s.InvalidatePaint()
			return true
		}
		return false

	case core.PointerUp, core.PointerCancel:
		if s.tracking && !s.swiping && event.PointerID == s.pointerID {
			s.tracking = false
		}
		return false
	}
	return false
}

// Handle tracks horizontal swipe gestures and triggers [SwipeContainer.OnSwipeLeft] or [SwipeContainer.OnSwipeRight]; implements [core.Component].
func (s *SwipeContainer) Handle(event core.Event) bool {
	if !s.Enabled() {
		return false
	}
	if !s.acceptsPointer(event.PointerKind) {
		return s.State.Handle(event)
	}
	switch event.Type {
	case core.PointerDown:
		if event.Button == core.MouseLeft && s.Bounds().Contains(event.X, event.Y) {
			s.tracking = true
			s.swiping = false
			s.pointerID = event.PointerID
			s.startX = event.X
			s.startY = event.Y
			s.dragX = 0
			return true
		}
	case core.PointerMove:
		if event.PointerID != s.pointerID {
			return false
		}
		if !s.swiping && s.tracking {
			dx := event.X - s.startX
			dy := event.Y - s.startY
			adx := absFloat32(dx)
			ady := absFloat32(dy)
			slop := s.effectiveSlop()
			if ady > slop && ady >= adx {
				s.tracking = false
				return false
			}
			if adx > slop && adx > ady*swipeAxisDominanceRatio && s.canSwipeDirection(dx) {
				s.swiping = true
			}
		}
		if s.swiping {
			s.dragX = event.X - s.startX
			if s.OnDragOffset != nil {
				s.OnDragOffset(s.dragX)
			}
			s.InvalidatePaint()
			return true
		}
	case core.PointerUp:
		if event.PointerID != s.pointerID {
			return false
		}
		if s.swiping {
			dx := event.X - s.startX
			thresh := s.effectiveThreshold()
			s.swiping = false
			s.tracking = false
			s.dragX = 0
			if s.OnDragOffset != nil {
				s.OnDragOffset(0)
			}
			if dx <= -thresh && s.OnSwipeLeft != nil {
				s.OnSwipeLeft()
			} else if dx >= thresh && s.OnSwipeRight != nil {
				s.OnSwipeRight()
			}
			s.InvalidatePaint()
			return true
		}
		s.tracking = false
	case core.PointerCancel:
		if s.swiping || s.tracking {
			wasSwiping := s.swiping
			s.swiping = false
			s.tracking = false
			s.dragX = 0
			if s.OnDragOffset != nil {
				s.OnDragOffset(0)
			}
			s.InvalidatePaint()
			return wasSwiping
		}
	}
	return s.State.Handle(event)
}
