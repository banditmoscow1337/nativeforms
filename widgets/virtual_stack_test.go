package widgets

import (
	"strconv"
	"testing"

	"github.com/banditmoscow1337/nativeforms/core"
)

type stackFixture struct{ count, builds, paints int }

func (m *stackFixture) Len() int             { return m.count }
func (m *stackFixture) Key(i int) string     { return strconv.Itoa(i) }
func (m *stackFixture) Height(i int) float32 { return float32(24 + i%5*8) }
func (m *stackFixture) Build(i int) core.Component {
	m.builds++
	p := &stackProbe{model: m}
	p.Init(p)
	return p
}

type stackProbe struct {
	core.State
	model *stackFixture
}

func (p *stackProbe) Paint(*core.Canvas) { p.model.paints++ }

func TestVirtualStackVisibleRowsAndVariableHeights(t *testing.T) {
	m := &stackFixture{count: 10000}
	stack := NewVirtualStack(m)
	scroll := NewScrollPanel(stack)
	manager := core.New()
	manager.SetRoot(scroll)
	manager.BeginFrame(400, 240, 0)
	if m.builds > 20 || m.paints > 20 {
		t.Fatalf("initial viewport built %d and painted %d rows", m.builds, m.paints)
	}
	if got := stack.prefix[10000]; got != 400000 { // five rows sum to 200
		t.Fatalf("variable row height sum = %v", got)
	}
	m.paints = 0
	scroll.Scroll(200000)
	manager.BeginFrame(400, 240, 0)
	if m.builds > 40 || m.paints > 20 {
		t.Fatalf("distant viewport built %d and painted %d rows", m.builds, m.paints)
	}
	old := m.builds
	scroll.Scroll(8)
	manager.BeginFrame(400, 240, 0)
	if m.builds > old+2 {
		t.Fatalf("stable visible keys rebuilt %d rows", m.builds-old)
	}
}

func TestClipTraversalSkipsOffscreenPaint(t *testing.T) {
	visits, visible := 0, 0
	rows := NewPanel(core.Vertical)
	for i := 0; i < 1000; i++ {
		probe := &paintVisitProbe{visits: &visits, visible: &visible}
		probe.Init(probe)
		probe.SetMinimumSize(core.Vec2{X: 100, Y: 40})
		rows.Add(probe)
	}
	manager := core.New()
	manager.SetRoot(NewScrollPanel(rows))
	manager.BeginFrame(1024, 768, 0)
	if visits > 25 || visits != visible {
		t.Fatalf("Paint called %d times, visible %d", visits, visible)
	}
}

type recyclingStackModel struct {
	count   int
	builds  int
	updates int
	built   map[*TextField]bool
}

func (m *recyclingStackModel) Len() int             { return m.count }
func (m *recyclingStackModel) Key(i int) string     { return strconv.Itoa(i) }
func (m *recyclingStackModel) Height(i int) float32 { return 32 }
func (m *recyclingStackModel) Build(i int) core.Component {
	m.builds++
	tf := NewTextField("row-"+strconv.Itoa(i), nil)
	if m.built == nil {
		m.built = make(map[*TextField]bool)
	}
	m.built[tf] = true
	return tf
}
func (m *recyclingStackModel) Update(i int, row core.Component) {
	m.updates++
	if tf, ok := row.(*TextField); ok {
		tf.SetText("row-" + strconv.Itoa(i))
	}
}

func TestVirtualStackLocalRecyclingWithUpdater(t *testing.T) {
	m := &recyclingStackModel{count: 10000}
	stack := NewVirtualStack(m)
	scroll := NewScrollPanel(stack)
	manager := core.New()
	defer manager.Close()
	manager.SetRoot(scroll)

	manager.BeginFrame(400, 240, 0)
	if m.builds == 0 || m.builds > 16 {
		t.Fatalf("unexpected initial builds: %d", m.builds)
	}

	// Scroll to middle so top/bottom overscan rows are symmetric, then jump far away.
	scroll.Scroll(320)
	manager.BeginFrame(400, 240, 0)
	buildsMid := m.builds

	scroll.Scroll(200000)
	manager.BeginFrame(400, 240, 0)
	if m.builds != buildsMid {
		t.Fatalf("expected steady-state scroll to recycle rows without new Build calls: got %d builds, want %d", m.builds, buildsMid)
	}
	if m.updates == 0 {
		t.Fatal("expected StackModelUpdater.Update to be called for recycled rows")
	}

	visible := stack.Children()
	if len(visible) == 0 {
		t.Fatal("expected visible rows after scrolling")
	}
	for offset, child := range visible {
		tf, ok := child.(*TextField)
		if !ok {
			t.Fatalf("visible row %d has unexpected type %T", offset, child)
		}
		if !m.built[tf] {
			t.Fatalf("visible row %d was not recycled from model-built rows", offset)
		}
		want := "row-" + strconv.Itoa(stack.activeStart+offset)
		if tf.Text != want {
			t.Fatalf("visible row %d text = %q, want %q", offset, tf.Text, want)
		}
	}

	// Ensure evicted scratch backing array does not retain stale Component pointers.
	for i, c := range stack.evicted[:cap(stack.evicted)] {
		if c != nil {
			t.Fatalf("evicted backing slot %d still retains %T", i, c)
		}
	}
}
