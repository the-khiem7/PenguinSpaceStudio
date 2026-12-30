//go:build windows

package common

import (
	"path/filepath"

	"golang.org/x/sys/windows"
)

// VolumeOf returns the volume root of an absolute path, such as `C:\`.
func VolumeOf(path string) string {
	volume := filepath.VolumeName(filepath.Clean(path))
	if volume == "" {
		return ""
	}
	return volume + `\`
}

// VolumeFreeBytes returns the bytes free to the caller on the volume.
func VolumeFreeBytes(volume string) (uint64, error) {
	pointer, err := windows.UTF16PtrFromString(volume)
	if err != nil {
		return 0, err
	}
	var freeToCaller, total, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(pointer, &freeToCaller, &total, &totalFree); err != nil {
		return 0, err
	}
	return freeToCaller, nil
}
