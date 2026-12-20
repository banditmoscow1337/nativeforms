package widgets

import "github.com/banditmoscow1337/nativeforms/core"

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
