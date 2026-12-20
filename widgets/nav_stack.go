package widgets

import (
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
)

// NavRoute describes a single screen pushed onto a [NavStack].
type NavRoute struct {
	ID      string
	Title   string
	Content core.Component
}

// NavStack is a mobile navigation stack that displays the top [NavRoute] with
// an optional header bar (back button + title) and built-in [core.KeyBack]
// handling to pop routes down to the root screen.
type NavStack struct {
	core.State
	ShowHeader   bool
	HeaderHeight float32
	OnChange     func(NavRoute)

	stack    []NavRoute
	backDown bool
}

// NewNavStack creates a [NavStack] initialized with root as its base route.
func NewNavStack(root NavRoute) *NavStack {
	n := &NavStack{ShowHeader: true}
	n.Init(n)
	n.SetClip(true)
	if root.Content != nil || root.ID != "" || root.Title != "" {
		n.stack = append(n.stack, root)
		if root.Content != nil {
			n.Add(root.Content)
		}
	}
	return n
}

var _ core.BackHandler = (*NavStack)(nil)

// HandleBack implements [core.BackHandler], popping the top route when possible.
func (n *NavStack) HandleBack() bool {
	if n.CanPop() {
		return n.Pop()
	}
	return false
}

// Depth returns the number of routes currently on the stack.
func (n *NavStack) Depth() int { return len(n.stack) }

// CanPop reports whether there is at least one route above the root screen.
func (n *NavStack) CanPop() bool { return len(n.stack) > 1 }

// Current returns the active top route on the stack, or false if the stack is empty.
func (n *NavStack) Current() (NavRoute, bool) {
	if len(n.stack) == 0 {
		return NavRoute{}, false
	}
	return n.stack[len(n.stack)-1], true
}

// Push adds route onto the top of the navigation stack and displays its content.
func (n *NavStack) Push(route NavRoute) {
	if len(n.stack) > 0 {
		if prev := n.stack[len(n.stack)-1].Content; prev != nil {
			prev.UIState().SetVisible(false)
		}
	}
	n.stack = append(n.stack, route)
	if route.Content != nil {
		route.Content.UIState().SetVisible(true)
		n.Add(route.Content)
	}
	n.InvalidateLayout()
	if n.OnChange != nil {
		n.OnChange(route)
	}
}

// Pop removes the top route and reveals the previous route. Returns false when
// already at the root route (depth <= 1).
func (n *NavStack) Pop() bool {
	if len(n.stack) <= 1 {
		return false
	}
	top := n.stack[len(n.stack)-1]
	n.stack = n.stack[:len(n.stack)-1]
	if top.Content != nil {
		n.Remove(top.Content)
	}
	next := n.stack[len(n.stack)-1]
	if next.Content != nil {
		next.Content.UIState().SetVisible(true)
	}
	n.InvalidateLayout()
	if n.OnChange != nil {
		n.OnChange(next)
	}
	return true
}

// PopToRoot pops all routes above the root screen. Returns true if any route was popped.
func (n *NavStack) PopToRoot() bool {
	if len(n.stack) <= 1 {
		return false
	}
	for i := len(n.stack) - 1; i >= 1; i-- {
		if c := n.stack[i].Content; c != nil {
			n.Remove(c)
		}
	}
	n.stack = n.stack[:1]
	if next := n.stack[0]; next.Content != nil {
		next.Content.UIState().SetVisible(true)
	}
	n.InvalidateLayout()
	if n.OnChange != nil {
		n.OnChange(n.stack[0])
	}
	return true
}

// Replace swaps the current top route with route.
func (n *NavStack) Replace(route NavRoute) {
	if len(n.stack) == 0 {
		n.Push(route)
		return
	}
	old := n.stack[len(n.stack)-1]
	if old.Content != nil {
		n.Remove(old.Content)
	}
	n.stack[len(n.stack)-1] = route
	if route.Content != nil {
		route.Content.UIState().SetVisible(true)
		n.Add(route.Content)
	}
	n.InvalidateLayout()
	if n.OnChange != nil {
		n.OnChange(route)
	}
}

func (n *NavStack) headerHeight() float32 {
	if !n.ShowHeader {
		return 0
	}
	if n.HeaderHeight > 0 {
		return n.HeaderHeight
	}
	return core.MaxFloat32(44, n.Theme().ControlHeight)
}

func (n *NavStack) headerRect() core.Rect {
	hh := n.headerHeight()
	if hh <= 0 {
		return core.Rect{}
	}
	return core.Rect{X: n.Bounds().X, Y: n.Bounds().Y, W: n.Bounds().W, H: hh}
}

func (n *NavStack) backButtonRect() core.Rect {
	hdr := n.headerRect()
	if hdr.Empty() || !n.CanPop() {
		return core.Rect{}
	}
	w := core.MaxFloat32(48, hdr.H)
	return core.Rect{X: hdr.X, Y: hdr.Y, W: w, H: hdr.H}
}

// Measure implements [core.Component].
func (n *NavStack) Measure(c core.Constraints) core.Vec2 {
	hh := n.headerHeight()
	childC := c
	if childC.HasMaxY() {
		childC.Max.Y = core.MaxFloat32(0, childC.Max.Y-hh)
		childC.Min.Y = core.MinFloat32(childC.Min.Y, childC.Max.Y)
	}
	size := core.Vec2{Y: hh}
	if cur, ok := n.Current(); ok && cur.Content != nil {
		cs := cur.Content.Measure(childC)
		size.X = cs.X
		size.Y += cs.Y
	}
	return core.MeasureWithState(&n.State, size, c)
}

// Arrange implements [core.Component].
func (n *NavStack) Arrange(r core.Rect) {
	n.SetBounds(r)
	hh := n.headerHeight()
	contentRect := core.Rect{X: r.X, Y: r.Y + hh, W: r.W, H: core.MaxFloat32(0, r.H-hh)}
	if cur, ok := n.Current(); ok && cur.Content != nil {
		cur.Content.Arrange(contentRect)
	}
}

// Paint implements [core.Component].
func (n *NavStack) Paint(c *core.Canvas) {
	if n.Bounds().Empty() {
		return
	}
	hdr := n.headerRect()
	if hdr.Empty() {
		return
	}
	c.Rect(hdr, c.Theme().Header)
	c.Line(
		core.Vec2{X: hdr.X, Y: hdr.Y + hdr.H - 0.5},
		core.Vec2{X: hdr.X + hdr.W, Y: hdr.Y + hdr.H - 0.5},
		1,
		c.Theme().Border,
	)
	titleLeft := hdr.X + 14
	if backRect := n.backButtonRect(); !backRect.Empty() {
		if n.backDown {
			c.RoundedRect(backRect.Inset(core.All(4)), core.MinFloat32(8, c.Theme().CornerRadius), c.Theme().ControlPressed)
		}
		c.TextStyled("←", backRect, font.Spec{Size: c.Theme().FontSize * 1.1, Weight: 600}, core.TextCenter, c.Theme().Text)
		titleLeft = backRect.X + backRect.W + 4
	}
	if cur, ok := n.Current(); ok && cur.Title != "" {
		titleRect := core.Rect{
			X: titleLeft,
			Y: hdr.Y,
			W: core.MaxFloat32(0, hdr.X+hdr.W-titleLeft-12),
			H: hdr.H,
		}
		c.TextStyled(cur.Title, titleRect, font.Spec{Size: c.Theme().FontSize, Weight: 600}, core.TextLeft, c.Theme().Text)
	}
}

// Handle implements [core.Component].
func (n *NavStack) Handle(e core.Event) bool {
	switch e.Type {
	case core.KeyDown:
		if e.Key == core.KeyBack && n.CanPop() {
			return n.Pop()
		}
	case core.PointerDown:
		if e.Button == core.MouseLeft {
			if backRect := n.backButtonRect(); !backRect.Empty() && backRect.Contains(e.X, e.Y) {
				n.backDown = true
				n.InvalidatePaint()
				return true
			}
		}
	case core.PointerUp:
		if n.backDown && e.Button == core.MouseLeft {
			n.backDown = false
			n.InvalidatePaint()
			if backRect := n.backButtonRect(); !backRect.Empty() && backRect.Contains(e.X, e.Y) {
				n.Pop()
			}
			return true
		}
	case core.PointerCancel:
		if n.backDown {
			n.backDown = false
			n.InvalidatePaint()
			return true
		}
	}
	return n.State.Handle(e)
}
