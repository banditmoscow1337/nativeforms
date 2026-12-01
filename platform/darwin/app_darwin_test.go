//go:build darwin && (amd64 || arm64)

package darwin

import "testing"

func TestNilAppPostAndQuit(t *testing.T) {
	var a *App
	a.Post(func() {})
	a.Quit()
}
