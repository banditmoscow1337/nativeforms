//go:build !android

package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/pprof"
	"os"
	"runtime"
	rpprof "runtime/pprof"
	"runtime/trace"
	"strconv"
	"time"

	"github.com/banditmoscow1337/nativeforms/core"
)

func buildLightTheme() core.Theme {
	t := core.LightTheme()
	t.FontSize = 16
	t.ControlHeight = 38
	t.CornerRadius = 6
	return t
}

func (d *demoApp) startProfilers() error {
	if d.flags.pprofAddr != "" {
		mux := http.NewServeMux()
		mux.HandleFunc("/debug/pprof/", pprof.Index)
		mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
		go func() {
			d.logf("Started HTTP pprof server at http://%s/debug/pprof/", d.flags.pprofAddr)
			if err := http.ListenAndServe(d.flags.pprofAddr, mux); err != nil {
				fmt.Fprintf(os.Stderr, "pprof http error: %v\n", err)
			}
		}()
	}
	if d.flags.blockProf != "" {
		runtime.SetBlockProfileRate(1)
	}
	if d.flags.mutexProf != "" {
		runtime.SetMutexProfileFraction(1)
	}
	if d.flags.cpuProfile != "" {
		f, err := os.Create(d.flags.cpuProfile)
		if err != nil {
			return fmt.Errorf("create cpuprofile: %w", err)
		}
		if err := rpprof.StartCPUProfile(f); err != nil {
			f.Close()
			return fmt.Errorf("start cpuprofile: %w", err)
		}
		d.cpuProfFile = f
		d.logf("Recording CPU profile to %s", d.flags.cpuProfile)
	}
	if d.flags.traceFile != "" {
		f, err := os.Create(d.flags.traceFile)
		if err != nil {
			return fmt.Errorf("create trace: %w", err)
		}
		if err := trace.Start(f); err != nil {
			f.Close()
			return fmt.Errorf("start trace: %w", err)
		}
		d.traceOutFile = f
		d.logf("Recording runtime/trace to %s", d.flags.traceFile)
	}
	if d.flags.jsonlFile != "" {
		f, err := os.Create(d.flags.jsonlFile)
		if err != nil {
			return fmt.Errorf("create jsonl: %w", err)
		}
		d.jsonlFile = f
		d.jsonlWriter = bufio.NewWriterSize(f, 32*1024)
		buf := d.jsonlBuf[:0]
		buf = append(buf, '{')
		buf = appendJSONStringField(buf, "Kind", "manifest", true)
		buf = appendJSONStringField(buf, "Scenario", "full-showcase", true)
		buf = appendJSONStringField(buf, "Pattern", "warm", true)
		buf = appendJSONStringField(buf, "Graphics", d.flags.graphics, true)
		buf = appendJSONStringField(buf, "GoVersion", runtime.Version(), true)
		buf = appendJSONStringField(buf, "OS", runtime.GOOS, true)
		buf = appendJSONStringField(buf, "Arch", runtime.GOARCH, true)
		buf = appendJSONIntField(buf, "Width", int64(d.flags.width), true)
		buf = appendJSONIntField(buf, "Height", int64(d.flags.height), true)
		buf = appendJSONIntField(buf, "Count", int64(d.flags.count), true)
		buf = append(buf, `"Started":"`...)
		buf = time.Now().UTC().AppendFormat(buf, time.RFC3339Nano)
		buf = append(buf, "\"}\n"...)
		d.jsonlBuf = buf
		_, _ = d.jsonlWriter.Write(buf)
		_ = d.jsonlWriter.Flush()
	}
	return nil
}

func (d *demoApp) stopProfilers() error {
	if d.cpuProfFile != nil {
		rpprof.StopCPUProfile()
		_ = d.cpuProfFile.Close()
		d.cpuProfFile = nil
	}
	if d.traceOutFile != nil {
		trace.Stop()
		_ = d.traceOutFile.Close()
		d.traceOutFile = nil
	}
	if d.flags.memProfile != "" {
		if err := writeHeapProfile(d.flags.memProfile); err != nil {
			return fmt.Errorf("write memprofile: %w", err)
		}
	}
	if d.flags.blockProf != "" {
		if err := writeNamedProfile("block", d.flags.blockProf); err != nil {
			return fmt.Errorf("write blockprofile: %w", err)
		}
	}
	if d.flags.mutexProf != "" {
		if err := writeNamedProfile("mutex", d.flags.mutexProf); err != nil {
			return fmt.Errorf("write mutexprofile: %w", err)
		}
	}
	if d.jsonlWriter != nil {
		frames := d.frameStats.Snapshot().Frames
		buf := d.jsonlBuf[:0]
		buf = append(buf, `{"kind":"summary","dropped_frames":0,"frames":`...)
		buf = strconv.AppendUint(buf, frames, 10)
		buf = append(buf, `,"ended":"`...)
		buf = time.Now().UTC().AppendFormat(buf, time.RFC3339Nano)
		buf = append(buf, "\"}\n"...)
		d.jsonlBuf = buf
		_, _ = d.jsonlWriter.Write(buf)
		_ = d.jsonlWriter.Flush()
		_ = d.jsonlFile.Close()
	}
	return nil
}
