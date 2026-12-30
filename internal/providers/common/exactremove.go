package common

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// CheckRegularDirectory confirms path is an existing directory that is not a
// symbolic link, junction, or other reparse point. A missing path returns
// os.ErrNotExist.
func CheckRegularDirectory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return fmt.Errorf("%s is a link or reparse point", path)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	return nil
}

// RemoveExactDirectory deletes exactly one directory tree after re-checking
// that it is a regular directory directly below parent. A missing directory is
// not an error.
func RemoveExactDirectory(parent, path string) error {
	if !SamePath(filepath.Dir(filepath.Clean(path)), parent) {
		return fmt.Errorf("%s is not directly below %s", path, parent)
	}
	if err := CheckRegularDirectory(parent); err != nil {
		return err
	}
	if err := CheckRegularDirectory(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return os.RemoveAll(path)
}
