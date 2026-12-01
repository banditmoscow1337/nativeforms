//go:build !darwin && !linux && !windows

package font

import "os"

func readSystemFontFile(path string) (data []byte, mapped bool, err error) {
	data, err = os.ReadFile(path)
	return data, false, err
}

func releaseSystemFontFile(data []byte, mapped bool) {}
