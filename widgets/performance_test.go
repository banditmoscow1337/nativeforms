package widgets

import (
	"testing"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
)

func TestFrameTraceOptInAndSingleDelivery(t *testing.T) {
	manager := core.New()
	if manager.FrameTrace() != nil {
		t.Fatal("tracing should be disabled by default")
	}
	var samples []core.FrameSample
	manager.SetRoot(NewLabel("hello"))
	manager.SetFrameObserver(func(sample core.FrameSample) { samples = append(samples, sample) })
	manager.BeginFrame(320, 160, 0)
	trace := manager.FrameTrace()
	if trace == nil {
		t.Fatal("missing opt-in trace")
	}
	start := trace.Start()
	trace.Record(core.PhaseRaster, start)
	trace.Finish("test/software", "")
	trace.Finish("test/software", "duplicate")
	if len(samples) != 1 {
		t.Fatalf("got %d samples, want one", len(samples))
	}
	sample := samples[0]
	if sample.Width != 320 || sample.Height != 160 || sample.Backend != "test/software" || sample.FallbackReason != "" {
		t.Fatalf("unexpected sample: %+v", sample)
	}
	if sample.Build < 0 || sample.Layout < 0 || sample.Paint < 0 || sample.TextLayout < 0 || sample.Raster < 0 {
		t.Fatalf("negative duration: %+v", sample)
	}
	if sample.TextRunes < 5 || sample.Commands == 0 {
		t.Fatalf("missing text or command counts: %+v", sample)
	}
	manager.SetFrameObserver(nil)
	manager.BeginFrame(320, 160, time.Second.Seconds())
	if manager.FrameTrace() != nil {
		t.Fatal("observer removal did not disable tracing")
	}
	var disabled *core.FrameTrace
	disabled.Record(core.PhasePaint, disabled.Start())
	disabled.Finish("ignored", "")
}
