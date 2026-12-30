//go:build !windows

package processguard

import (
	"context"
	"errors"
)

// SystemLister is Windows-only; elsewhere the in-use state is reported unknown.
type SystemLister struct{}

func (SystemLister) ProcessNames(context.Context) ([]string, error) {
	return nil, errors.New("process listing is implemented only on Windows")
}
