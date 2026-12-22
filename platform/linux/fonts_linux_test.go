//go:build linux

package linux

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFCMatchOutput(t *testing.T) {
	if got := parseFCMatchOutput([]byte("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf\n")); got != "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf" {
		t.Fatalf("got %q", got)
	}
	if got := parseFCMatchOutput([]byte("   \n")); got != "" {
		t.Fatalf("blank output = %q, want empty", got)
	}
	if got := parseFCMatchOutput([]byte("line1\nline2")); got != "" {
		t.Fatalf("multiline output = %q, want empty", got)
	}
}

func TestLoadSystemFontsFromDirSkipsMissingAndInvalid(t *testing.T) {
	dir := t.TempDir()
	invalidPath := filepath.Join(dir, "DejaVuSans.ttf")
	if err := os.WriteFile(invalidPath, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := LoadSystemFontsFromDir(dir)
	if ctx == nil {
		t.Fatalf("LoadSystemFontsFromDir returned nil")
	}
	if ctx.LayoutGeneration() != 0 {
		t.Fatalf("expected invalid font file to be skipped, got generation %d", ctx.LayoutGeneration())
	}
	if empty := LoadSystemFontsFromDir(); empty == nil {
		t.Fatalf("LoadSystemFontsFromDir() returned nil")
	}
}
