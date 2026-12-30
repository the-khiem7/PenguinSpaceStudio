package nuget

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/common"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/managedcache"
)

const (
	ProviderID               = "nuget.http-cache"
	GlobalPackagesProviderID = "nuget.global-packages"
	TempProviderID           = "nuget.temp"
	PluginsCacheProviderID   = "nuget.plugins-cache"
)

var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)

// local describes one `dotnet nuget locals` cache kind.
type local struct {
	providerID, kind, itemID, name, consequence string
	risk                                        core.RiskLevel
	recovery                                    core.RecoveryCost
}

var locals = map[string]local{
	ProviderID: {ProviderID, "http-cache", "nuget-http-cache", "NuGet HTTP cache",
		"NuGet will clear only its HTTP-request cache. Package metadata may be downloaded again; global packages, temporary data, and plugin caches are outside this action.",
		core.RiskSafe, core.RecoveryDownload},
	GlobalPackagesProviderID: {GlobalPackagesProviderID, "global-packages", "nuget-global-packages", "NuGet global packages",
		"NuGet will clear the global packages folder. Every .NET project restores its packages again on the next build, which downloads them. Builds fail while a running dotnet or MSBuild process holds package files.",
		core.RiskReview, core.RecoveryDownload},
	TempProviderID: {TempProviderID, "temp", "nuget-temp", "NuGet temporary folder",
		"NuGet will clear its temporary scratch folder. Nothing needs to be downloaded again.",
		core.RiskSafe, core.RecoveryInstant},
	PluginsCacheProviderID: {PluginsCacheProviderID, "plugins-cache", "nuget-plugins-cache", "NuGet plugins cache",
		"NuGet will clear its credential-plugin cache. Plugins are discovered again on the next restore.",
		core.RiskSafe, core.RecoveryInstant},
}

// NewProvider returns the NuGet HTTP-cache provider.
func NewProvider(runner common.CommandRunner) core.Provider {
	return NewLocalsProvider(ProviderID, runner)
}

// NewLocalsProvider returns the provider for one NuGet locals kind by provider ID.
func NewLocalsProvider(providerID string, runner common.CommandRunner) core.Provider {
	return managedcache.NewProvider(config(locals[providerID]), runner)
}

func NewSystemProvider() core.Provider { return NewProvider(common.SystemRunner{}) }

// NewSystemLocalsProvider returns a system-runner provider for one locals kind.
func NewSystemLocalsProvider(providerID string) core.Provider {
	return NewLocalsProvider(providerID, common.SystemRunner{})
}

func config(l local) managedcache.Config {
	return managedcache.Config{
		ProviderID: l.providerID, Executable: "dotnet", ItemID: l.itemID, ItemName: l.name, PlanID: l.itemID + "-clear-plan", ActionID: l.itemID + "-clear",
		VersionArguments: []string{"--version"}, ParseVersion: parseVersion,
		SupportedMessage:   fmt.Sprintf("The .NET SDK supports %s inspection and reviewed cleanup.", l.name),
		UnsupportedMessage: "The detected .NET SDK predates the supported NuGet locals command; no cleanup plan will be created.",
		Risk:               l.risk, RecoveryCost: l.recovery, EstimatedKind: core.MeasurementEstimatedLogical,
		Consequence: l.consequence,
		ResolveRoot: func(ctx context.Context, runner common.CommandRunner, executable string) (string, error) {
			output, err := runner.Run(ctx, executable, "nuget", "locals", l.kind, "--list", "--force-english-output")
			if err != nil {
				return "", fmt.Errorf("resolve %s: %w", l.name, err)
			}
			return parseListedRoot(output, l.name)
		},
		Clean: func(ctx context.Context, runner common.CommandRunner, executable string) error {
			if _, err := runner.Run(ctx, executable, "nuget", "locals", l.kind, "--clear", "--force-english-output"); err != nil {
				return fmt.Errorf("clear %s: %w", l.name, err)
			}
			return nil
		},
	}
}

func parseVersion(output string) (string, bool, error) {
	matches := versionPattern.FindStringSubmatch(output)
	if len(matches) != 4 {
		return "", false, errors.New("unsupported .NET SDK version format")
	}
	major, err := strconv.Atoi(matches[1])
	if err != nil {
		return "", false, err
	}
	return matches[1] + "." + matches[2] + "." + matches[3], major >= 6, nil
}

func parseListedRoot(output, name string) (string, error) {
	line := strings.TrimSpace(output)
	if index := strings.Index(line, ":"); index >= 0 {
		line = strings.TrimSpace(line[index+1:])
	}
	return common.ValidateStorageRoot(line, name)
}
