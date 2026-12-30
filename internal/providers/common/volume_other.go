//go:build !windows

package common

import "errors"

// VolumeOf returns "" outside Windows; free space is reported unavailable.
func VolumeOf(string) string { return "" }

// VolumeFreeBytes is Windows-only.
func VolumeFreeBytes(string) (uint64, error) {
	return 0, errors.New("volume free space is implemented only on Windows")
}
