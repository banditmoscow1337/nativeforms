package demokit

import (
	"runtime/metrics"
	"sync"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

// FrameStatsSnapshot is a point-in-time copy of aggregated frame telemetry.
type FrameStatsSnapshot struct {
	Frames        uint64
	Last          core.FrameSample
	MaxBuild      time.Duration
	MaxLayout     time.Duration
	MaxPaint      time.Duration
	SumBuildNS    uint64
	AvgBuild      time.Duration
	AllocBytesSum uint64
	AllocObjSum   uint64
}

// FrameStats is a thread-safe aggregator for core.FrameSample telemetry.
type FrameStats struct {
	mu            sync.Mutex
	frames        uint64
	last          core.FrameSample
	maxBuild      time.Duration
	maxLayout     time.Duration
	maxPaint      time.Duration
	sumBuildNS    uint64
	allocBytesSum uint64
	allocObjSum   uint64
}

// Record ingests one frame sample and returns the updated total frame count.
func (fs *FrameStats) Record(sample core.FrameSample) uint64 {
	fs.mu.Lock()
	fs.frames++
	n := fs.frames
	fs.last = sample
	fs.sumBuildNS += uint64(sample.Build.Nanoseconds())
	if sample.Build > fs.maxBuild {
		fs.maxBuild = sample.Build
	}
	if sample.Layout > fs.maxLayout {
		fs.maxLayout = sample.Layout
	}
	if sample.Paint > fs.maxPaint {
		fs.maxPaint = sample.Paint
	}
	fs.allocBytesSum += sample.AllocBytes
	fs.allocObjSum += sample.AllocObjects
	fs.mu.Unlock()
	return n
}

// Reset clears all aggregated counters and peak durations.
func (fs *FrameStats) Reset() {
	fs.mu.Lock()
	fs.frames = 0
	fs.last = core.FrameSample{}
	fs.maxBuild = 0
	fs.maxLayout = 0
	fs.maxPaint = 0
	fs.sumBuildNS = 0
	fs.allocBytesSum = 0
	fs.allocObjSum = 0
	fs.mu.Unlock()
}

// Snapshot returns a consistent copy of the aggregated frame metrics.
func (fs *FrameStats) Snapshot() FrameStatsSnapshot {
	fs.mu.Lock()
	snap := FrameStatsSnapshot{
		Frames:        fs.frames,
		Last:          fs.last,
		MaxBuild:      fs.maxBuild,
		MaxLayout:     fs.maxLayout,
		MaxPaint:      fs.maxPaint,
		SumBuildNS:    fs.sumBuildNS,
		AllocBytesSum: fs.allocBytesSum,
		AllocObjSum:   fs.allocObjSum,
	}
	fs.mu.Unlock()
	if snap.Frames > 0 {
		snap.AvgBuild = time.Duration(snap.SumBuildNS / snap.Frames)
	}
	return snap
}

// ThrottledText caches a computed string for a TTL to keep text shaping caches warm.
type ThrottledText struct {
	mu      sync.Mutex
	updated time.Time
	value   string
}

// Format returns the cached string if it is younger than ttl, otherwise calls compute.
func (t *ThrottledText) Format(ttl time.Duration, compute func() string) string {
	now := time.Now()
	t.mu.Lock()
	if t.value != "" && now.Sub(t.updated) < ttl {
		txt := t.value
		t.mu.Unlock()
		return txt
	}
	t.mu.Unlock()

	txt := compute()

	t.mu.Lock()
	t.value = txt
	t.updated = now
	t.mu.Unlock()
	return txt
}

// Reset invalidates the cached string so the next Format call recomputes immediately.
func (t *ThrottledText) Reset() {
	t.mu.Lock()
	t.value = ""
	t.updated = time.Time{}
	t.mu.Unlock()
}

// RuntimeMemSnapshot holds Go runtime memory statistics read without STW pauses.
type RuntimeMemSnapshot struct {
	HeapAlloc   uint64
	HeapInuse   uint64
	HeapIdle    uint64
	HeapSys     uint64
	TotalSys    uint64
	HeapObjects uint64
	TotalAlloc  uint64
	Mallocs     uint64
	Frees       uint64
	NumGC       uint64
}

// ReadRuntimeMemSnapshot samples Go memory counters via runtime/metrics (0 STW).
func ReadRuntimeMemSnapshot() RuntimeMemSnapshot {
	samples := [...]metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/memory/classes/heap/unused:bytes"},
		{Name: "/memory/classes/heap/free:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
		{Name: "/memory/classes/total:bytes"},
		{Name: "/gc/heap/objects:objects"},
		{Name: "/gc/heap/allocs:bytes"},
		{Name: "/gc/heap/allocs:objects"},
		{Name: "/gc/heap/frees:objects"},
		{Name: "/gc/cycles/total:gc-cycles"},
	}
	metrics.Read(samples[:])
	val := func(i int) uint64 {
		if samples[i].Value.Kind() == metrics.KindUint64 {
			return samples[i].Value.Uint64()
		}
		return 0
	}
	heapObj := val(0)
	heapUnused := val(1)
	heapFree := val(2)
	heapReleased := val(3)
	return RuntimeMemSnapshot{
		HeapAlloc:   heapObj,
		HeapInuse:   heapObj + heapUnused,
		HeapIdle:    heapFree + heapReleased,
		HeapSys:     heapObj + heapUnused + heapFree + heapReleased,
		TotalSys:    val(4),
		HeapObjects: val(5),
		TotalAlloc:  val(6),
		Mallocs:     val(7),
		Frees:       val(8),
		NumGC:       val(9),
	}
}

// MakeMetricCardKey creates a styled telemetry card with a localized heading and monospace body.
func MakeMetricCardKey(theme core.Theme, headingKey string, compact bool, textFn func() string) *ui.Panel {
	card := ui.NewStack(core.Vertical, 6)
	card.Background = theme.PanelAlt
	card.Border = theme.Border
	card.BorderWidth = 1
	if compact {
		card.Padding = core.All(12)
		card.CornerRadius = 10
	} else {
		card.Padding = core.All(10)
	}

	hdr := ui.NewLabelKey(headingKey)
	hdr.Font = font.Spec{Size: 14, Weight: 700}

	body := ui.NewLabel("")
	if compact {
		body.Font = font.Spec{Family: "monospace", Size: 13}
		body.Wrap = true
	} else {
		body.Font = font.Spec{Family: "monospace", Size: 15}
	}
	body.TextFunc = textFn

	card.Add(hdr, body)
	return card
}
