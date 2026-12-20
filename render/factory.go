package render

import (
	"errors"
	"fmt"
	"image"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

// Kind selects a renderer implementation category.
type Kind string

// Renderer backend preferences accepted by [Factory.Open].
const (
	Auto     Kind = "auto"     // Prefer hardware and fall back to software on error.
	Software Kind = "software" // Force CPU software rasterization.
	Hardware Kind = "hardware" // Require GPU hardware rendering without fallback.
)

// ErrUnavailable indicates that the requested renderer backend is not available.
var ErrUnavailable = errors.New("render: backend unavailable")

// ErrDeviceLost indicates that the underlying GPU device or swapchain was lost.
var ErrDeviceLost = errors.New("render: device lost")

// Backend owns its rendering state. RenderAtScale consumes a synchronous
// Frame; asynchronous backends should Freeze it before returning to the UI.
type Backend interface {
	Kind() Kind
	RenderAtScale(ui.Frame, *image.RGBA, float32) error
	Close() error
}

// Constructor creates a new [Backend] instance for a surface.
type Constructor func() (Backend, error)

// Selection holds the opened [Backend] and any non-fatal Fallback error
// encountered when downgrading from hardware to software.
type Selection struct {
	Backend  Backend
	Fallback error
}

// FallbackReason returns the error message from Fallback, or an empty string
// when no fallback occurred.
func (selection Selection) FallbackReason() string {
	if selection.Fallback == nil {
		return ""
	}
	return selection.Fallback.Error()
}

// Factory negotiates a desktop renderer after a surface exists.
type Factory struct{ Software, Hardware Constructor }

// Failover switches a failed hardware backend to software. The caller renders
// the same frame again on the returned backend, then keeps it for future frames.
func Failover(current Backend, failure error, software Constructor) (Backend, error) {
	if failure == nil || current == nil || current.Kind() != Hardware {
		return nil, failure
	}
	_ = current.Close()
	if software == nil {
		return nil, errors.Join(failure, ErrUnavailable)
	}
	fallback, err := software()
	if err != nil {
		return nil, errors.Join(failure, err)
	}
	if fallback == nil || fallback.Kind() != Software {
		if fallback != nil {
			_ = fallback.Close()
		}
		return nil, errors.Join(failure, ErrUnavailable)
	}
	return fallback, nil
}

// Open constructs a [Backend] according to preference, falling back from
// [Hardware] to [Software] when preference is [Auto] or empty.
func (factory Factory) Open(preference Kind) (Selection, error) {
	try := func(create Constructor) (Backend, error) {
		if create == nil {
			return nil, ErrUnavailable
		}
		backend, err := create()
		if err != nil {
			return nil, err
		}
		if backend == nil {
			return nil, ErrUnavailable
		}
		return backend, nil
	}
	switch preference {
	case Software:
		backend, err := try(factory.Software)
		return Selection{Backend: backend}, err
	case Hardware, Auto, "":
		backend, err := try(factory.Hardware)
		if err == nil {
			return Selection{Backend: backend}, nil
		}
		if preference == Hardware {
			return Selection{}, err
		}
		fallback, fallbackErr := try(factory.Software)
		if fallbackErr != nil {
			return Selection{}, errors.Join(err, fallbackErr)
		}
		return Selection{Backend: fallback, Fallback: err}, nil
	default:
		return Selection{}, fmt.Errorf("render: unknown backend %q", preference)
	}
}
