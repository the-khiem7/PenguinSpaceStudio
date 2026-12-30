// Package golang cleans the Go build cache and module cache with `go clean`.
package golang

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/common"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/managedcache"
)

const (
	BuildCacheProviderID  = "go.build-cache"
	ModuleCacheProviderID = "go.module-cache"
)

var versionPattern = regexp.MustCompile(`^go version go(\d+)\.(\d+)(?:\.(\d+))?\b`)

func NewBuildCacheProvider(runner common.CommandRunner) core.Provider {
	return managedcache.NewProvider(config(BuildCacheProviderID, "GOCACHE", "-cache", "go-build-cache", "Go build cache",
		"Go will delete its build cache. Later builds and tests compile again from source, so the first build after this is slower. Source code and modules are not touched.",
		core.RiskSafe, core.RecoveryRebuild), runner)
}

func NewModuleCacheProvider(runner common.CommandRunner) core.Provider {
	return managedcache.NewProvider(config(ModuleCacheProviderID, "GOMODCACHE", "-modcache", "go-module-cache", "Go module cache",
		"Go will delete the whole module download cache, including read-only module files. Every Go project downloads its dependencies again on the next build, which needs network access or a module proxy.",
		core.RiskReview, core.RecoveryDownload), runner)
}

func NewSystemBuildCacheProvider() core.Provider { return NewBuildCacheProvider(common.SystemRunner{}) }
func NewSystemModuleCacheProvider() core.Provider {
	return NewModuleCacheProvider(common.SystemRunner{})
}

func config(providerID, envName, cleanFlag, itemID, name, consequence string, risk core.RiskLevel, recovery core.RecoveryCost) managedcache.Config {
	return managedcache.Config{
		ProviderID: providerID, Executable: "go", ItemID: itemID, ItemName: name, PlanID: itemID + "-clean-plan", ActionID: itemID + "-clean",
		VersionArguments: []string{"version"}, ParseVersion: parseVersion,
		SupportedMessage:   fmt.Sprintf("Go 1.21 or later supports %s inspection and reviewed cleanup.", name),
		UnsupportedMessage: "The detected Go toolchain predates the supported profile; no cleanup plan will be created.",
		Risk:               risk, RecoveryCost: recovery, EstimatedKind: core.MeasurementEstimatedLogical,
		Consequence: consequence,
		ResolveRoot: func(ctx context.Context, runner common.CommandRunner, executable string) (string, error) {
			output, err := runner.Run(ctx, executable, "env", envName)
			if err != nil {
				return "", fmt.Errorf("resolve %s: %w", envName, err)
			}
			return common.ValidateStorageRoot(output, name)
		},
		Clean: func(ctx context.Context, runner common.CommandRunner, executable string) error {
			if _, err := runner.Run(ctx, executable, "clean", cleanFlag); err != nil {
				return fmt.Errorf("clean %s: %w", name, err)
			}
			return nil
		},
	}
}

func parseVersion(output string) (string, bool, error) {
	matches := versionPattern.FindStringSubmatch(output)
	if matches == nil {
		return "", false, errors.New("unsupported Go version format")
	}
	major, err := strconv.Atoi(matches[1])
	if err != nil {
		return "", false, err
	}
	minor, err := strconv.Atoi(matches[2])
	if err != nil {
		return "", false, err
	}
	version := matches[1] + "." + matches[2]
	if matches[3] != "" {
		version += "." + matches[3]
	}
	return version, major == 1 && minor >= 21, nil
}
