//go:build !android

package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"time"

	"github.com/banditmoscow1337/nativeforms/cmd/internal/demokit"
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/font"
	ui "github.com/banditmoscow1337/nativeforms/widgets"
)

func (d *demoApp) buildProfilerTab() core.Component {
	root := ui.NewStack(core.Vertical, 10)
	root.Padding = core.All(8)

	title := ui.NewLabelKey("prof.title")
	title.Font = font.Spec{Size: 16, Weight: 700}

	toggles := ui.NewStack(core.Horizontal, 10)
	d.trackAllocsToggle = ui.NewToggleKey("prof.tgl_allocs", d.flags.trackAllocs, func(v bool) {
		d.flags.trackAllocs = v
		d.setupObserver(v)
		d.logf("TrackAllocations = %v", v)
	})
	d.trackAllocsToggle.UIState().SetFlex(1)

	d.stressToggle = ui.NewToggleKey("prof.tgl_stress", d.flags.stress, func(v bool) {
		d.setStressMode(v)
	})
	d.stressToggle.UIState().SetFlex(1)
	toggles.Add(d.trackAllocsToggle, d.stressToggle)

	actions := ui.NewStack(core.Horizontal, 8)
	btnGC := newFlexButtonKey("prof.btn_gc", func() {
		before := readHeapAlloc()
		runtime.GC()
		debug.FreeOSMemory()
		after := readHeapAlloc()
		d.logf("GC complete: HeapAlloc %s -> %s", demokit.FormatBytes(before), demokit.FormatBytes(after))
	})

	btnHeap := newFlexButtonKey("prof.btn_heap", func() {
		path := demokit.NonEmpty(d.flags.memProfile, "heap.pprof")
		if err := writeHeapProfile(path); err != nil {
			d.logf("Error saving heap profile: %v", err)
		} else {
			d.manager.Notifyf("Heap profile saved to %s", path)
			d.logf("Heap profile saved to %s (go tool pprof -http=:8080 %s)", path, path)
		}
	})

	btnAllocs := newFlexButtonKey("prof.btn_allocs", func() {
		if err := writeNamedProfile("allocs", "allocs.pprof"); err != nil {
			d.logf("Error saving allocs.pprof: %v", err)
			return
		}
		_ = writeNamedProfile("goroutine", "goroutine.pprof")
		d.manager.Notify("Saved allocs.pprof and goroutine.pprof")
		d.logf("Saved profiles allocs.pprof and goroutine.pprof")
	})

	btnResetStats := newFlexButtonKey("prof.btn_reset", func() {
		d.frameStats.Reset()
		d.card1Cache.Reset()
		d.card2Cache.Reset()
		d.card3Cache.Reset()
		d.logf("Peak frame metrics reset")
	})
	actions.Add(btnGC, btnHeap, btnAllocs, btnResetStats)

	cards := ui.NewGrid(
		ui.Track{Mode: ui.TrackStar, Value: 1},
		ui.Track{Mode: ui.TrackStar, Value: 1},
		ui.Track{Mode: ui.TrackStar, Value: 1},
	)
	cards.ColumnGap = 10
	cards.RowGap = 10

	cardFrame := demokit.MakeMetricCardKey(d.darkTheme, "prof.card1_title", false, func() string {
		return d.card1Cache.Format(250*time.Millisecond, func() string {
			snap := d.frameStats.Snapshot()
			s := snap.Last
			return d.trf(
				"prof.card1_fmt",
				snap.Frames, demokit.NonEmpty(s.Backend, "n/a"),
				s.Width, s.Height, s.DamagePixels,
				s.Build.Round(time.Microsecond), snap.AvgBuild.Round(time.Microsecond), snap.MaxBuild.Round(time.Microsecond),
				s.Layout.Round(time.Microsecond), snap.MaxLayout.Round(time.Microsecond),
				s.Paint.Round(time.Microsecond), snap.MaxPaint.Round(time.Microsecond),
				s.TextLayout.Round(time.Microsecond), s.Raster.Round(time.Microsecond),
				s.Upload.Round(time.Microsecond), s.Present.Round(time.Microsecond),
				s.Commands, s.Masks, s.Images,
				s.Glyphs, s.TextRunes,
				s.Batches, s.Vertices, s.TextureUploads, demokit.FormatBytes(uint64(max(int64(0), s.UploadBytes))),
			)
		})
	})

	cardMem := demokit.MakeMetricCardKey(d.darkTheme, "prof.card2_title", false, func() string {
		return d.card2Cache.Format(250*time.Millisecond, func() string {
			snap := d.frameStats.Snapshot()
			m := demokit.ReadRuntimeMemSnapshot()
			return d.trf(
				"prof.card2_fmt",
				demokit.FormatBytes(m.HeapAlloc),
				demokit.FormatBytes(m.HeapInuse), demokit.FormatBytes(m.HeapIdle),
				demokit.FormatBytes(m.HeapSys), demokit.FormatBytes(m.TotalSys),
				m.HeapObjects,
				demokit.FormatBytes(m.TotalAlloc),
				m.Mallocs, m.Frees,
				m.NumGC,
				runtime.NumGoroutine(), runtime.GOMAXPROCS(0),
				demokit.FormatBytes(snap.Last.AllocBytes), snap.Last.AllocObjects,
				demokit.FormatBytes(snap.AllocBytesSum), snap.AllocObjSum,
			)
		})
	})

	cardCache := demokit.MakeMetricCardKey(d.darkTheme, "prof.card3_title", false, func() string {
		return d.card3Cache.Format(250*time.Millisecond, func() string {
			snap := d.frameStats.Snapshot()
			glyphBytes, glyphEntries := d.fonts.CacheUsage()
			layoutBytes, layoutEntries, hits, misses := d.fonts.LayoutCacheStats()
			hitRate := 0.0
			if hits+misses > 0 {
				hitRate = float64(hits) * 100.0 / float64(hits+misses)
			}
			return d.trf(
				"prof.card3_fmt",
				demokit.FormatBytes(uint64(glyphBytes)), glyphEntries,
				demokit.FormatBytes(uint64(layoutBytes)), layoutEntries,
				hits, misses, hitRate,
				snap.Last.TextCacheHits, snap.Last.TextCacheMisses,
				d.stressRunning.Load(),
				d.stressStep.Load(),
				d.manager.DisplayScale(),
				d.manager.Locale(),
			)
		})
	})

	cards.AddAt(cardFrame, 0, 0, 1, 1)
	cards.AddAt(cardMem, 0, 1, 1, 1)
	cards.AddAt(cardCache, 0, 2, 1, 1)

	root.Add(title, toggles, actions, cards)
	return root
}

func (d *demoApp) shortPerfSummary() string {
	return d.bannerCache.Format(250*time.Millisecond, func() string {
		snap := d.frameStats.Snapshot()
		s := snap.Last
		m := demokit.ReadRuntimeMemSnapshot()
		return fmt.Sprintf(
			"Frames: %d | Build: %v | Cmds: %d | Glyphs: %d | Allocs: %d (%s) | Heap: %s | GC: %d",
			snap.Frames, s.Build.Round(time.Microsecond), s.Commands, s.Glyphs,
			s.AllocObjects, demokit.FormatBytes(s.AllocBytes), demokit.FormatBytes(m.HeapAlloc), m.NumGC,
		)
	})
}

func writeHeapProfile(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	runtime.GC()
	return pprof.WriteHeapProfile(f)
}

func writeNamedProfile(name, path string) error {
	prof := pprof.Lookup(name)
	if prof == nil {
		return fmt.Errorf("profile %q not found", name)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return prof.WriteTo(f, 0)
}

func readHeapAlloc() uint64 {
	return demokit.ReadRuntimeMemSnapshot().HeapAlloc
}
