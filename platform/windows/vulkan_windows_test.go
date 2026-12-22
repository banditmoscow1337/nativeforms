//go:build windows && (amd64 || arm64)

package windows

import (
	"errors"
	"testing"

	"github.com/banditmoscow1337/nativeforms/render"
	"github.com/banditmoscow1337/nativeforms/software"
)

func TestWin32VulkanFallbackContract(t *testing.T) {
	if _, err := newWin32VulkanBackend(0, 0, 800, 600); !errors.Is(err, render.ErrUnavailable) {
		t.Fatalf("newWin32VulkanBackend(0, 0) = %v, want ErrUnavailable", err)
	}
	sel, err := software.Open(render.Auto, func() (render.Backend, error) {
		return newWin32VulkanBackend(0, 0, 800, 600)
	})
	if err != nil {
		t.Fatalf("software.Open(Auto) unexpected error: %v", err)
	}
	defer sel.Backend.Close()
	if sel.Backend.Kind() != render.Software {
		t.Fatalf("expected Software fallback, got %v", sel.Backend.Kind())
	}
	if sel.FallbackReason() == "" {
		t.Fatalf("expected non-empty FallbackReason")
	}
}
