package widgets

import (
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
)

const (
	defaultDrawerWidth   float32 = 280
	drawerDismissSwipeDP float32 = 64
	drawerSwipeSlopDP    float32 = 8
)

type drawerScrim struct {
	core.State
	onDismiss func()
}

func newDrawerScrim(onDismiss func()) *drawerScrim {
	s := &drawerScrim{onDismiss: onDismiss}
	s.Init(s)
	s.SetVisible(false)
	return s
}

func (s *drawerScrim) Paint(c *core.Canvas) {
	if s.Bounds().Empty() {
		return
	}
	c.Rect(s.Bounds(), c.Theme().Scrim)
}

func (s *drawerScrim) Handle(e core.Event) bool {
	switch e.Type {
	case core.PointerDown:
		return e.Button == core.MouseLeft
	case core.PointerUp:
		if e.Button == core.MouseLeft && s.Bounds().Contains(e.X, e.Y) {
			if s.onDismiss != nil {
				s.onDismiss()
			}
			return true
		}
	}
	return s.State.Handle(e)
}

type drawerSidebarShell struct {
	core.State
	drawer     *Drawer
	dragging   bool
	dragStartX float32
	pointerID  int32
}

var (
	_ core.TouchInterceptor = (*drawerSidebarShell)(nil)
	_ core.BackHandler      = (*drawerSidebarShell)(nil)
)

func (s *drawerSidebarShell) HandleBack() bool {
	if s.drawer != nil && s.drawer.open {
		s.drawer.Close()
		return true
	}
	return false
}

func newDrawerSidebarShell(d *Drawer) *drawerSidebarShell {
	s := &drawerSidebarShell{drawer: d}
	s.Init(s)
	s.SetVisible(false)
	s.SetClip(true)
	return s
}

func (s *drawerSidebarShell) Measure(c core.Constraints) core.Vec2 {
	if s.drawer.Sidebar != nil {
		return s.drawer.Sidebar.Measure(c)
	}
	return c.Constrain(core.Vec2{X: s.drawer.effectiveWidth(c.Max.X), Y: c.Max.Y})
}

func (s *drawerSidebarShell) Arrange(r core.Rect) {
	s.SetBounds(r)
	if s.drawer.Sidebar != nil {
		s.drawer.Sidebar.Arrange(r)
	}
}

func (s *drawerSidebarShell) Paint(c *core.Canvas) {
	if s.Bounds().Empty() {
		return
	}
	bg := c.Theme().PanelAlt
	bg.A = 1
	c.Rect(s.Bounds(), bg)
	c.Line(
		core.Vec2{X: s.Bounds().X + s.Bounds().W - 0.5, Y: s.Bounds().Y},
		core.Vec2{X: s.Bounds().X + s.Bounds().W - 0.5, Y: s.Bounds().Y + s.Bounds().H},
		1,
		c.Theme().Border,
	)
}

func (s *drawerSidebarShell) InterceptTouch(event core.Event) bool {
	if event.PointerKind != core.PointerTouch || !s.drawer.open {
		return false
	}
	switch event.Type {
	case core.PointerDown:
		if event.Button == core.MouseLeft && s.Bounds().Contains(event.X, event.Y) {
			s.dragStartX = event.X
			s.pointerID = event.PointerID
		}
	case core.PointerMove:
		if event.PointerID == s.pointerID && !s.dragging {
			dx := event.X - s.dragStartX
			if dx <= -drawerSwipeSlopDP {
				s.dragging = true
				s.drawer.dragOffsetX = core.MinFloat32(0, dx)
				if s.Manager() != nil {
					s.Manager().CapturePointer(s, core.MouseLeft)
				}
				s.drawer.InvalidateLayout()
				return true
			}
		}
	}
	return false
}

func (s *drawerSidebarShell) Handle(event core.Event) bool {
	switch event.Type {
	case core.PointerDown:
		if event.Button == core.MouseLeft && s.Bounds().Contains(event.X, event.Y) {
			s.dragStartX = event.X
			s.pointerID = event.PointerID
			s.dragging = true
			s.drawer.dragOffsetX = 0
			return true
		}
	case core.PointerMove:
		if s.dragging {
			s.drawer.dragOffsetX = core.MinFloat32(0, event.X-s.dragStartX)
			s.drawer.InvalidateLayout()
			return true
		}
	case core.PointerUp, core.PointerCancel:
		if s.dragging {
			dismiss := event.Type == core.PointerUp && -s.drawer.dragOffsetX >= drawerDismissSwipeDP
			s.dragging = false
			s.drawer.dragOffsetX = 0
			if dismiss {
				s.drawer.Close()
			} else {
				s.drawer.InvalidateLayout()
			}
			return true
		}
	}
	return s.State.Handle(event)
}

// Drawer is a mobile slide-over navigation container pairing main Content with
// a dismissible left-edge Sidebar. Pressing Back/Escape, tapping the dimmed
// scrim, or swiping the drawer left closes it.
type Drawer struct {
	core.State
	Content     core.Component
	Sidebar     core.Component
	DrawerWidth float32
	OnToggle    func(open bool)

	open        bool
	dragOffsetX float32
	scrim       *drawerScrim
	shell       *drawerSidebarShell
}

// NewDrawer creates a [Drawer] with main content and a slide-over sidebar.
func NewDrawer(content, sidebar core.Component) *Drawer {
	d := &Drawer{
		Content:     content,
		Sidebar:     sidebar,
		DrawerWidth: defaultDrawerWidth,
	}
	d.Init(d)
	d.SetClip(true)
	d.scrim = newDrawerScrim(func() { d.Close() })
	d.shell = newDrawerSidebarShell(d)
	if sidebar != nil {
		d.shell.Add(sidebar)
	}
	if content != nil {
		d.Add(content)
	}
	d.Add(d.scrim, d.shell)
	return d
}

// IsOpen reports whether the drawer sidebar is currently open.
func (d *Drawer) IsOpen() bool { return d.open }

// Open reveals the drawer sidebar and dimmed scrim, clearing active keyboard focus.
func (d *Drawer) Open() {
	if d.open {
		return
	}
	d.open = true
	d.dragOffsetX = 0
	d.scrim.SetVisible(true)
	d.shell.SetVisible(true)
	if m := d.Manager(); m != nil {
		m.SetFocus(nil)
	}
	d.InvalidateLayout()
	if d.OnToggle != nil {
		d.OnToggle(true)
	}
}

// Close hides the drawer sidebar and dimmed scrim.
func (d *Drawer) Close() {
	if !d.open {
		return
	}
	d.open = false
	d.dragOffsetX = 0
	d.scrim.SetVisible(false)
	d.shell.SetVisible(false)
	d.InvalidateLayout()
	if d.OnToggle != nil {
		d.OnToggle(false)
	}
}

// Toggle opens the drawer if closed or closes it if open.
func (d *Drawer) Toggle() {
	if d.open {
		d.Close()
	} else {
		d.Open()
	}
}

// SetContent replaces the main content component beneath the drawer overlay.
func (d *Drawer) SetContent(content core.Component) {
	if d.Content != nil {
		d.Remove(d.Content)
	}
	d.Content = content
	d.rebuildChildren()
}

// SetSidebar replaces the slide-over sidebar component.
func (d *Drawer) SetSidebar(sidebar core.Component) {
	if d.Sidebar != nil {
		d.shell.Remove(d.Sidebar)
	}
	d.Sidebar = sidebar
	if sidebar != nil {
		d.shell.Add(sidebar)
	}
	d.InvalidateLayout()
}

func (d *Drawer) rebuildChildren() {
	d.Remove(d.scrim)
	d.Remove(d.shell)
	if d.Content != nil {
		d.Add(d.Content)
	}
	d.Add(d.scrim, d.shell)
	d.InvalidateLayout()
}

func (d *Drawer) effectiveWidth(viewportW float32) float32 {
	w := d.DrawerWidth
	if w <= 0 {
		w = defaultDrawerWidth
	}
	if viewportW > 0 {
		w = core.MinFloat32(w, viewportW*0.85)
	}
	return core.MaxFloat32(0, w)
}

// Measure implements [core.Component].
func (d *Drawer) Measure(c core.Constraints) core.Vec2 {
	var size core.Vec2
	if d.Content != nil {
		size = d.Content.Measure(c)
	}
	return core.MeasureWithState(&d.State, size, c)
}

// Arrange implements [core.Component].
func (d *Drawer) Arrange(r core.Rect) {
	d.SetBounds(r)
	if d.Content != nil {
		d.Content.Arrange(r)
	}
	d.scrim.Arrange(r)
	w := d.effectiveWidth(r.W)
	d.shell.Arrange(core.Rect{
		X: r.X + d.dragOffsetX,
		Y: r.Y,
		W: w,
		H: r.H,
	})
}

// Handle implements [core.Component].
func (d *Drawer) Handle(e core.Event) bool {
	if e.Type == core.KeyDown && (e.Key == core.KeyBack || e.Key == core.KeyEscape) && d.open {
		d.Close()
		return true
	}
	return d.State.Handle(e)
}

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
