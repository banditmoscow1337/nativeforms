//go:build windows && (amd64 || arm64)

package windows

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSystemFontsFromDirSkipsMissingAndInvalid(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "segoeui.ttf"), []byte("not a font"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := LoadSystemFontsFromDir(dir)
	if ctx == nil {
		t.Fatalf("LoadSystemFontsFromDir returned nil")
	}
	if ctx.LayoutGeneration() != 0 {
		t.Fatalf("expected invalid font file to be skipped, got generation %d", ctx.LayoutGeneration())
	}
	if empty := LoadSystemFontsFromDir(""); empty == nil {
		t.Fatalf("LoadSystemFontsFromDir(\"\") returned nil")
	}
}
