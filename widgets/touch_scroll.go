package widgets

import (
	"math"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
)

const (
	touchScrollSlopDP          float32 = 8
	touchScrollVelocitySamples         = 6
	touchScrollVelocityWindow          = 80 * time.Millisecond
	touchScrollMinFlingSpeed   float32 = 60
	touchScrollStopFlingSpeed  float32 = 12
	touchScrollMaxFlingSpeed   float32 = 6000
	touchScrollFlingFriction   float64 = 4.2
	touchScrollbarHideDelaySec float64 = 0.600
	touchScrollbarFadeSec      float64 = 0.220
	touchScrollbarThickness    float32 = 3.5
	touchScrollbarMargin       float32 = 2
	touchScrollbarMaxAlpha     float32 = 0.55
)

type touchScrollState uint8

const (
	touchScrollIdle touchScrollState = iota
	touchScrollPending
	touchScrollDragging
	touchScrollFlinging
)

type touchScrollSample struct {
	x, y float32
	at   time.Time
}

// touchScrollController implements unified mobile touch scrolling across all
// scrollable widgets:
//
//   - State machine: idle -> pending (touch slop 8 dp) -> dragging -> flinging
//   - Gesture interception via Manager.CancelPointerCapture() + CapturePointer()
//   - Ring buffer of the last 6 pointer positions (~80 ms window) for fling velocity
//   - Exponential deceleration in StepSmoothScroll(dt)
//   - Thin (3.5 dp) translucent overlay scrollbar with ~600 ms auto-hide
type touchScrollController struct {
	state        touchScrollState
	pointerID    int32
	startX       float32
	startY       float32
	lastX        float32
	lastY        float32
	velX         float32
	velY         float32
	samples      [touchScrollVelocitySamples]touchScrollSample
	sampleHead   int
	sampleCount  int
	touchMode    bool
	barAlpha     float32
	barHideTimer float64
}

func touchScrollNow(mgr *core.Manager) time.Time {
	if mgr != nil {
		return mgr.Now()
	}
	return time.Now()
}

func (c *touchScrollController) TouchMode() bool {
	return c.touchMode
}

func (c *touchScrollController) ScrollbarAlpha() float32 {
	return c.barAlpha
}

func (c *touchScrollController) IsDragging() bool {
	return c.state == touchScrollDragging
}

func (c *touchScrollController) IsFlinging() bool {
	return c.state == touchScrollFlinging
}

func (c *touchScrollController) setMouseMode() {
	if c.touchMode {
		c.touchMode = false
		c.barAlpha = 0
		c.barHideTimer = 0
	}
}

func (c *touchScrollController) resetSamples(x, y float32, at time.Time) {
	c.samples[0] = touchScrollSample{x: x, y: y, at: at}
	c.sampleHead = 1
	c.sampleCount = 1
}

func (c *touchScrollController) pushSample(x, y float32, at time.Time) {
	c.samples[c.sampleHead] = touchScrollSample{x: x, y: y, at: at}
	c.sampleHead = (c.sampleHead + 1) % touchScrollVelocitySamples
	if c.sampleCount < touchScrollVelocitySamples {
		c.sampleCount++
	}
}

func (c *touchScrollController) computeVelocity(now time.Time) (vx, vy float32) {
	if c.sampleCount < 2 {
		return 0, 0
	}
	newestIdx := (c.sampleHead - 1 + touchScrollVelocitySamples) % touchScrollVelocitySamples
	newest := c.samples[newestIdx]
	if !now.IsZero() && now.Sub(newest.at) > touchScrollVelocityWindow {
		return 0, 0
	}

	oldest := newest
	for i := 1; i < c.sampleCount; i++ {
		idx := (newestIdx - i + touchScrollVelocitySamples) % touchScrollVelocitySamples
		s := c.samples[idx]
		if newest.at.Sub(s.at) > touchScrollVelocityWindow {
			break
		}
		oldest = s
	}

	dt := newest.at.Sub(oldest.at).Seconds()
	if dt < 0.001 {
		return 0, 0
	}
	// Dragging finger upward (negative pointer dy) scrolls content downward (positive offset).
	vx = clampFlingVelocity(float32(-(newest.x - oldest.x) / float32(dt)))
	vy = clampFlingVelocity(float32(-(newest.y - oldest.y) / float32(dt)))
	return vx, vy
}

func clampFlingVelocity(v float32) float32 {
	if v > touchScrollMaxFlingSpeed {
		return touchScrollMaxFlingSpeed
	}
	if v < -touchScrollMaxFlingSpeed {
		return -touchScrollMaxFlingSpeed
	}
	return v
}

func (c *touchScrollController) activateBar() {
	c.barAlpha = 1
	c.barHideTimer = 0
}

// InterceptTouch observes touch events destined for a descendant of owner.
// Once movement exceeds touchSlopDP along an active scroll axis, it cancels
// the child's pointer capture via Manager.CancelPointerCapture(), claims
// pointer capture for owner, and starts dragging.
func (c *touchScrollController) InterceptTouch(
	owner core.Component,
	mgr *core.Manager,
	event core.Event,
	canX, canY bool,
	apply func(dx, dy float32) (movedX, movedY bool),
) bool {
	if event.PointerKind != core.PointerTouch {
		return false
	}
	if !canX && !canY {
		return false
	}
	now := touchScrollNow(mgr)
	switch event.Type {
	case core.PointerDown:
		if event.Button != core.MouseLeft {
			return false
		}
		c.touchMode = true
		if c.state == touchScrollFlinging {
			// Tapping a flinging container stops momentum and claims the gesture
			// so the child button underneath is not accidentally clicked.
			c.velX, c.velY = 0, 0
			c.state = touchScrollDragging
			c.pointerID = event.PointerID
			c.startX, c.startY = event.X, event.Y
			c.lastX, c.lastY = event.X, event.Y
			c.resetSamples(event.X, event.Y, now)
			c.activateBar()
			if mgr != nil {
				mgr.CapturePointer(owner, event.Button)
			}
			return true
		}
		c.state = touchScrollPending
		c.pointerID = event.PointerID
		c.startX, c.startY = event.X, event.Y
		c.lastX, c.lastY = event.X, event.Y
		c.velX, c.velY = 0, 0
		c.resetSamples(event.X, event.Y, now)
		return false

	case core.PointerMove:
		if c.state != touchScrollPending || event.PointerID != c.pointerID {
			return false
		}
		dxTotal := event.X - c.startX
		dyTotal := event.Y - c.startY
		slopX := canX && absFloat32(dxTotal) >= touchScrollSlopDP
		slopY := canY && absFloat32(dyTotal) >= touchScrollSlopDP
		if !slopX && !slopY {
			return false
		}
		if mgr != nil {
			mgr.CancelPointerCapture()
			mgr.CapturePointer(owner, core.MouseLeft)
		}
		c.state = touchScrollDragging
		c.activateBar()
		c.pushSample(event.X, event.Y, now)
		dx, dy := float32(0), float32(0)
		if canX {
			dx = c.lastX - event.X
		}
		if canY {
			dy = c.lastY - event.Y
		}
		c.lastX, c.lastY = event.X, event.Y
		if apply != nil && (dx != 0 || dy != 0) {
			apply(dx, dy)
		}
		return true

	case core.PointerUp, core.PointerCancel:
		if c.state == touchScrollPending && event.PointerID == c.pointerID {
			c.state = touchScrollIdle
			c.sampleCount = 0
		}
		return false
	}
	return false
}

// HandleTouch processes direct touch events delivered to owner.Handle.
// It returns (consumed, suppressTap): when consumed is true, owner should
// return true; when suppressTap is true on PointerUp, owner must not trigger
// tap selection or clicks.
func (c *touchScrollController) HandleTouch(
	owner core.Component,
	mgr *core.Manager,
	event core.Event,
	canX, canY bool,
	apply func(dx, dy float32) (movedX, movedY bool),
) (consumed bool, suppressTap bool) {
	if event.PointerKind != core.PointerTouch {
		if event.IsPointer() {
			c.setMouseMode()
		}
		return false, false
	}
	c.touchMode = true
	now := touchScrollNow(mgr)

	switch event.Type {
	case core.PointerDown:
		if event.Button != core.MouseLeft {
			return false, false
		}
		if !canX && !canY {
			c.state = touchScrollIdle
			return false, false
		}
		if c.state == touchScrollFlinging {
			c.velX, c.velY = 0, 0
			c.state = touchScrollDragging
			c.pointerID = event.PointerID
			c.startX, c.startY = event.X, event.Y
			c.lastX, c.lastY = event.X, event.Y
			c.resetSamples(event.X, event.Y, now)
			c.activateBar()
			return true, true
		}
		c.state = touchScrollPending
		c.pointerID = event.PointerID
		c.startX, c.startY = event.X, event.Y
		c.lastX, c.lastY = event.X, event.Y
		c.velX, c.velY = 0, 0
		c.resetSamples(event.X, event.Y, now)
		return false, false

	case core.PointerMove:
		if event.PointerID != c.pointerID {
			return false, false
		}
		if c.state == touchScrollPending {
			dxTotal := event.X - c.startX
			dyTotal := event.Y - c.startY
			slopX := canX && absFloat32(dxTotal) >= touchScrollSlopDP
			slopY := canY && absFloat32(dyTotal) >= touchScrollSlopDP
			if !slopX && !slopY {
				return false, false
			}
			if mgr != nil {
				mgr.CancelPointerCapture()
				mgr.CapturePointer(owner, core.MouseLeft)
			}
			c.state = touchScrollDragging
			c.activateBar()
		}
		if c.state != touchScrollDragging {
			return false, false
		}
		c.pushSample(event.X, event.Y, now)
		dx, dy := float32(0), float32(0)
		if canX {
			dx = c.lastX - event.X
		}
		if canY {
			dy = c.lastY - event.Y
		}
		c.lastX, c.lastY = event.X, event.Y
		c.activateBar()
		if apply != nil && (dx != 0 || dy != 0) {
			apply(dx, dy)
		}
		return true, true

	case core.PointerUp:
		if event.PointerID != c.pointerID {
			return false, false
		}
		if c.state == touchScrollDragging {
			vx, vy := c.computeVelocity(now)
			if !canX {
				vx = 0
			}
			if !canY {
				vy = 0
			}
			speed := float32(math.Hypot(float64(vx), float64(vy)))
			if speed >= touchScrollMinFlingSpeed {
				c.velX, c.velY = vx, vy
				c.state = touchScrollFlinging
			} else {
				c.velX, c.velY = 0, 0
				c.state = touchScrollIdle
			}
			c.activateBar()
			if mgr != nil {
				mgr.InvalidatePaint()
			}
			return true, true
		}
		c.state = touchScrollIdle
		c.sampleCount = 0
		return false, false

	case core.PointerCancel:
		wasDragging := c.state == touchScrollDragging
		c.state = touchScrollIdle
		c.velX, c.velY = 0, 0
		c.sampleCount = 0
		return wasDragging, wasDragging
	}
	return false, false
}

// Cancel stops any active touch drag or fling immediately.
func (c *touchScrollController) Cancel() {
	c.state = touchScrollIdle
	c.velX, c.velY = 0, 0
	c.sampleCount = 0
}

// Step advances fling inertia and touch scrollbar auto-hide fade.
// Returns (animating, dirtyPaint).
func (c *touchScrollController) Step(
	dt float64,
	canX, canY bool,
	apply func(dx, dy float32) (movedX, movedY bool),
) (animating bool, dirtyPaint bool) {
	if dt <= 0 || dt > 0.1 {
		dt = 1.0 / 120.0
	}
	if c.state == touchScrollFlinging {
		dx, dy := float32(0), float32(0)
		if canX {
			dx = c.velX * float32(dt)
		}
		if canY {
			dy = c.velY * float32(dt)
		}
		movedX, movedY := false, false
		if apply != nil && (dx != 0 || dy != 0) {
			movedX, movedY = apply(dx, dy)
		}
		if !movedX {
			c.velX = 0
		}
		if !movedY {
			c.velY = 0
		}
		decay := float32(math.Exp(-touchScrollFlingFriction * dt))
		c.velX *= decay
		c.velY *= decay
		c.activateBar()

		if absFloat32(c.velX) < touchScrollStopFlingSpeed {
			c.velX = 0
		}
		if absFloat32(c.velY) < touchScrollStopFlingSpeed {
			c.velY = 0
		}
		if c.velX == 0 && c.velY == 0 {
			c.state = touchScrollIdle
		}
		// Keep animating even right after transitioning to idle so the
		// 600 ms scrollbar auto-hide timer runs to completion.
		return true, movedX || movedY || c.state == touchScrollIdle
	}

	if c.state == touchScrollDragging {
		c.activateBar()
		return false, false
	}

	if c.touchMode && c.barAlpha > 0 {
		c.barHideTimer += dt
		if c.barHideTimer < touchScrollbarHideDelaySec {
			return true, false
		}
		fadeElapsed := c.barHideTimer - touchScrollbarHideDelaySec
		nextAlpha := float32(1.0 - fadeElapsed/touchScrollbarFadeSec)
		if nextAlpha <= 0 {
			c.barAlpha = 0
			return false, true
		}
		c.barAlpha = nextAlpha
		return true, true
	}

	return false, false
}

// PaintScrollbars renders thin (3.5 dp) translucent auto-hiding touch scroll
// indicators along the right and/or bottom edges of bounds.
func (c *touchScrollController) PaintScrollbars(
	canvas *core.Canvas,
	bounds core.Rect,
	offsetX, contentW float32,
	offsetY, contentH float32,
) {
	if !c.touchMode || c.barAlpha <= 0.01 || bounds.Empty() {
		return
	}
	alpha := touchScrollbarMaxAlpha * core.ClampFloat32(c.barAlpha, 0, 1)
	color := canvas.Theme().MutedText.WithAlpha(alpha)
	radius := touchScrollbarThickness * 0.5

	if contentH > bounds.H+0.5 && bounds.H > 0 {
		avail := core.MaxFloat32(1, bounds.H-touchScrollbarMargin*2)
		h := core.MinFloat32(avail, core.MaxFloat32(20, avail*(bounds.H/contentH)))
		maxY := core.MaxFloat32(1, contentH-bounds.H)
		ratio := core.ClampFloat32(offsetY/maxY, 0, 1)
		y := bounds.Y + touchScrollbarMargin + (avail-h)*ratio
		canvas.RoundedRect(core.Rect{
			X: bounds.X + bounds.W - touchScrollbarThickness - touchScrollbarMargin,
			Y: y,
			W: touchScrollbarThickness,
			H: h,
		}, radius, color)
	}
	if contentW > bounds.W+0.5 && bounds.W > 0 {
		avail := core.MaxFloat32(1, bounds.W-touchScrollbarMargin*2)
		w := core.MinFloat32(avail, core.MaxFloat32(20, avail*(bounds.W/contentW)))
		maxX := core.MaxFloat32(1, contentW-bounds.W)
		ratio := core.ClampFloat32(offsetX/maxX, 0, 1)
		x := bounds.X + touchScrollbarMargin + (avail-w)*ratio
		canvas.RoundedRect(core.Rect{
			X: x,
			Y: bounds.Y + bounds.H - touchScrollbarThickness - touchScrollbarMargin,
			W: w,
			H: touchScrollbarThickness,
		}, radius, color)
	}
}
