// Package sizeonly measures developer caches that PenguinSpace shows but never
// cleans, because the tool has no official whole-cache clean command.
package sizeonly

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/common"
)

// Observer resolves and measures one cache directory.
type Observer struct {
	ID, Name, Message string
	ResolveRoot       func() (string, error)
}

// Observation is what one Observe call found.
type Observation struct {
	Present  bool
	Root     string
	Measured core.Measurement
}

func (o Observer) Observe(ctx context.Context) (Observation, error) {
	root, err := o.ResolveRoot()
	if err != nil {
		return Observation{}, err
	}
	root, err = common.ValidateStorageRoot(root, o.Name)
	if err != nil {
		return Observation{}, err
	}
	info, err := os.Lstat(root)
	if errors.Is(err, os.ErrNotExist) {
		return Observation{Root: root, Measured: core.Measurement{Kind: core.MeasurementUnavailable}}, nil
	}
	if err != nil {
		return Observation{}, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return Observation{}, fmt.Errorf("%s is not a regular directory", o.Name)
	}
	bytes, err := common.MeasureDirectory(ctx, root)
	if err != nil {
		return Observation{}, fmt.Errorf("measure %s: %w", o.Name, err)
	}
	return Observation{Present: true, Root: root, Measured: core.Measurement{Bytes: bytes, Kind: core.MeasurementMeasuredLogical}}, nil
}

// HomeRoot resolves an environment override or a path below the user home.
func HomeRoot(envName string, envSuffix []string, homeParts ...string) func() (string, error) {
	return func() (string, error) {
		if value := os.Getenv(envName); envName != "" && value != "" {
			return filepath.Join(append([]string{value}, envSuffix...)...), nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(append([]string{home}, homeParts...)...), nil
	}
}

// Gradle reports ~/.gradle/caches (or GRADLE_USER_HOME/caches).
func Gradle() Observer {
	return Observer{ID: "gradle.user-caches", Name: "Gradle user caches",
		Message:     "Size only. Gradle has no official command that clears its user caches; it removes unused entries on its own.",
		ResolveRoot: HomeRoot("GRADLE_USER_HOME", []string{"caches"}, ".gradle", "caches")}
}

// Maven reports ~/.m2/repository. A custom localRepository in settings.xml is not read.
func Maven() Observer {
	return Observer{ID: "maven.local-repository", Name: "Maven local repository",
		Message:     "Size only. Maven has no official command that clears the whole local repository; purge-local-repository works per project. A custom localRepository in settings.xml is not read.",
		ResolveRoot: HomeRoot("", nil, ".m2", "repository")}
}
