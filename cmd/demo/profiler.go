//go:build !android

package main

import (
	"strconv"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
)

func appendJSONIntField(dst []byte, key string, val int64, comma bool) []byte {
	dst = append(dst, '"')
	dst = append(dst, key...)
	dst = append(dst, '"', ':')
	dst = strconv.AppendInt(dst, val, 10)
	if comma {
		dst = append(dst, ',')
	}
	return dst
}

func appendJSONUintField(dst []byte, key string, val uint64, comma bool) []byte {
	dst = append(dst, '"')
	dst = append(dst, key...)
	dst = append(dst, '"', ':')
	dst = strconv.AppendUint(dst, val, 10)
	if comma {
		dst = append(dst, ',')
	}
	return dst
}

func appendJSONStringField(dst []byte, key, val string, comma bool) []byte {
	dst = append(dst, '"')
	dst = append(dst, key...)
	dst = append(dst, '"', ':')
	dst = strconv.AppendQuote(dst, val)
	if comma {
		dst = append(dst, ',')
	}
	return dst
}

// appendFrameRecordJSON serializes one jsonlFrameRecord directly into dst with
// zero reflection and zero heap allocations (avoiding encoding/json/v2 init).
func appendFrameRecordJSON(dst []byte, at time.Time, s core.FrameSample) []byte {
	dst = append(dst, `{"Kind":"frame","Scenario":"full-showcase","At":"`...)
	dst = at.AppendFormat(dst, time.RFC3339Nano)
	dst = append(dst, `","Sample":{`...)
	dst = appendJSONIntField(dst, "Width", int64(s.Width), true)
	dst = appendJSONIntField(dst, "Height", int64(s.Height), true)
	dst = appendJSONIntField(dst, "Build", int64(s.Build), true)
	dst = appendJSONIntField(dst, "Layout", int64(s.Layout), true)
	dst = appendJSONIntField(dst, "Paint", int64(s.Paint), true)
	dst = appendJSONIntField(dst, "TextLayout", int64(s.TextLayout), true)
	dst = appendJSONIntField(dst, "Raster", int64(s.Raster), true)
	dst = appendJSONIntField(dst, "Upload", int64(s.Upload), true)
	dst = appendJSONIntField(dst, "Present", int64(s.Present), true)
	dst = appendJSONIntField(dst, "GPUWait", int64(s.GPUWait), true)
	dst = appendJSONIntField(dst, "CompletedGPU", int64(s.CompletedGPU), true)
	dst = appendJSONIntField(dst, "Commands", int64(s.Commands), true)
	dst = appendJSONIntField(dst, "Masks", int64(s.Masks), true)
	dst = appendJSONIntField(dst, "Images", int64(s.Images), true)
	dst = appendJSONIntField(dst, "TextRunes", int64(s.TextRunes), true)
	dst = appendJSONIntField(dst, "Batches", int64(s.Batches), true)
	dst = appendJSONIntField(dst, "Vertices", int64(s.Vertices), true)
	dst = appendJSONIntField(dst, "TextureUploads", int64(s.TextureUploads), true)
	dst = appendJSONIntField(dst, "MaskAtlasFallbacks", int64(s.MaskAtlasFallbacks), true)
	dst = appendJSONIntField(dst, "UploadBytes", s.UploadBytes, true)
	dst = appendJSONIntField(dst, "Glyphs", int64(s.Glyphs), true)
	dst = appendJSONIntField(dst, "DamagePixels", int64(s.DamagePixels), true)
	dst = appendJSONUintField(dst, "TextCacheHits", s.TextCacheHits, true)
	dst = appendJSONUintField(dst, "TextCacheMisses", s.TextCacheMisses, true)
	dst = appendJSONUintField(dst, "AllocBytes", s.AllocBytes, true)
	dst = appendJSONUintField(dst, "AllocObjects", s.AllocObjects, true)
	dst = appendJSONStringField(dst, "Backend", s.Backend, true)
	dst = appendJSONStringField(dst, "FallbackReason", s.FallbackReason, false)
	dst = append(dst, "}}\n"...)
	return dst
}

func (d *demoApp) setupObserver(trackAllocs bool) {
	if d.uiStressStep == nil {
		d.uiStressStep = func() {
			d.stressQueued.Store(false)
			if !d.stressRunning.Load() {
				return
			}
			cur := int(d.stressStep.Add(1))
			d.stepStressWorkload(cur)
		}
	}
	d.manager.SetFrameObserver(func(sample core.FrameSample) {
		now := time.Now()
		d.frameStats.Record(sample)
		if d.jsonlWriter != nil {
			d.mu.Lock()
			if d.jsonlWriter != nil {
				d.jsonlBuf = appendFrameRecordJSON(d.jsonlBuf[:0], now.UTC(), sample)
				_, _ = d.jsonlWriter.Write(d.jsonlBuf)
			}
			d.mu.Unlock()
		}

		// Drive fast-interval stress steps directly on the UI frame loop to avoid
		// cross-thread ticker condvar wakeups and Objective-C postEvent calls.
		if !d.flags.headless && d.stressRunning.Load() && d.stressWarmupDone.Load() &&
			d.flags.interval <= 20*time.Millisecond {
			d.lastStressUnixNano.Store(now.UnixNano())
			if d.stressQueued.CompareAndSwap(false, true) {
				d.manager.Post(d.uiStressStep)
			}
		}
	}, core.FrameObserverOptions{TrackAllocations: trackAllocs})
}
