// Package pip cleans the pip cache with `pip cache purge`.
package pip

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

const ProviderID = "pip.cache"

var versionPattern = regexp.MustCompile(`^pip\s+(\d+)\.(\d+)(?:\.(\d+))?\b`)

func NewProvider(runner common.CommandRunner) core.Provider {
	return managedcache.NewProvider(config(), runner)
}

func NewSystemProvider() core.Provider { return NewProvider(common.SystemRunner{}) }

func config() managedcache.Config {
	return managedcache.Config{
		ProviderID: ProviderID, Executable: "pip", ItemID: "pip-cache", ItemName: "pip cache", PlanID: "pip-cache-purge-plan", ActionID: "pip-cache-purge",
		VersionArguments: []string{"--version"}, ParseVersion: parseVersion,
		SupportedMessage:   "pip 23 or later supports cache inspection and reviewed purge.",
		UnsupportedMessage: "The detected pip predates the supported cache command profile; no cleanup plan will be created.",
		Risk:               core.RiskSafe, RecoveryCost: core.RecoveryDownload,
		// pip decides which cached files purge matches, so the folder size is
		// not a reclaim estimate (a fixture run kept a non-matching wheel).
		EstimatedKind: core.MeasurementUnavailable,
		Consequence:   "pip will purge its cached wheels and HTTP responses. Packages are downloaded again, and wheels may be rebuilt from source, the next time they are installed. The folder size is not an estimate; the freed bytes are known after cleanup.",
		ResolveRoot: func(ctx context.Context, runner common.CommandRunner, executable string) (string, error) {
			output, err := runner.Run(ctx, executable, "cache", "dir", "--disable-pip-version-check", "--no-input")
			if err != nil {
				return "", fmt.Errorf("resolve pip cache: %w", err)
			}
			return common.ValidateStorageRoot(output, "pip cache")
		},
		Clean: func(ctx context.Context, runner common.CommandRunner, executable string) error {
			if _, err := runner.Run(ctx, executable, "cache", "purge", "--disable-pip-version-check", "--no-input"); err != nil {
				return fmt.Errorf("purge pip cache: %w", err)
			}
			return nil
		},
	}
}

func parseVersion(output string) (string, bool, error) {
	matches := versionPattern.FindStringSubmatch(output)
	if matches == nil {
		return "", false, errors.New("unsupported pip version format")
	}
	major, err := strconv.Atoi(matches[1])
	if err != nil {
		return "", false, err
	}
	version := matches[1] + "." + matches[2]
	if matches[3] != "" {
		version += "." + matches[3]
	}
	return version, major >= 23, nil
}
