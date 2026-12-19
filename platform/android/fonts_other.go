//go:build !android || !cgo

package android

import "github.com/banditmoscow1337/nativeforms/font"

func matchSystemFonts(*font.Context, map[fontSlot]bool) {}
