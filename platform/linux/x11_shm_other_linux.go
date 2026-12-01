//go:build linux && !(amd64 || arm64)

package linux

import "image"

func (w *X11Window) queryMITSHM()                      {}
func (w *X11Window) ensureSHMBuffer(int) bool          { return false }
func (w *X11Window) destroySHM()                       {}
func (w *X11Window) putSHMImage(image.Rectangle) error { return nil }
