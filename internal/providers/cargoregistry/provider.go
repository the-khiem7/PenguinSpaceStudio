// Package cargoregistry removes Cargo's downloaded crate archives and extracted
// sources. Stable Cargo has no manual command for this (`cargo clean gc` needs
// nightly -Zgc), so the owner approved an exact-path fallback on 2026-12-31:
// only CARGO_HOME/registry/cache and CARGO_HOME/registry/src, never the index,
// git checkouts, bin, or anything else in Cargo home.
package cargoregistry

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/common"
)

const (
	ProviderID = "cargo.registry"
	planID     = "cargo-registry-remove-plan"
	cacheItem  = "cargo-registry-cache"
	srcItem    = "cargo-registry-src"
)

var versionPattern = regexp.MustCompile(`^cargo\s+(\d+)\.(\d+)\.(\d+)`)

const consequence = "PenguinSpace will delete Cargo's downloaded crate archives (registry/cache) and extracted crate sources (registry/src) by exact path, because stable Cargo has no clean command for them. The registry index, git checkouts, and installed binaries stay. The next build extracts or downloads the crates it needs again."

type Provider struct {
	runner common.CommandRunner
	home   func() (string, error)
}

func NewProvider(runner common.CommandRunner, home func() (string, error)) *Provider {
	return &Provider{runner: runner, home: home}
}

func NewSystemProvider() *Provider { return NewProvider(common.SystemRunner{}, CargoHome) }

// CargoHome resolves CARGO_HOME or the default %USERPROFILE%\.cargo.
func CargoHome() (string, error) {
	if value := strings.TrimSpace(os.Getenv("CARGO_HOME")); value != "" {
		return value, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cargo"), nil
}

func (p *Provider) ID() string             { return ProviderID }
func (p *Provider) ExecutionEnabled() bool { return true }

func (p *Provider) Detect(ctx context.Context) (core.ProviderDetection, error) {
	executable, err := p.runner.LookPath("cargo")
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return core.ProviderDetection{ProviderID: ProviderID, Message: "cargo was not found on PATH."}, nil
		}
		return core.ProviderDetection{}, fmt.Errorf("locate cargo executable: %w", err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return core.ProviderDetection{}, err
	}
	output, err := p.runner.Run(ctx, executable, "--version")
	if err != nil {
		return core.ProviderDetection{}, fmt.Errorf("read cargo version: %w", err)
	}
	matches := versionPattern.FindStringSubmatch(strings.TrimSpace(output))
	if matches == nil {
		return core.ProviderDetection{ProviderID: ProviderID, Detected: true, Version: strings.TrimSpace(output), ExecutablePath: executable, Message: "cargo was detected, but its version could not be safely classified."}, nil
	}
	major, _ := strconv.Atoi(matches[1])
	minor, _ := strconv.Atoi(matches[2])
	supported := major == 1 && minor >= 70
	message := "Cargo registry downloads and extracted sources can be measured and removed by exact path."
	if !supported {
		message = "The detected Cargo predates the supported profile; no cleanup plan will be created."
	}
	return core.ProviderDetection{ProviderID: ProviderID, Detected: true, Supported: supported, Version: strings.Join(matches[1:4], "."), ExecutablePath: executable, Message: message}, nil
}

type target struct{ itemID, name, path string }

func (p *Provider) targets() (string, []target, error) {
	raw, err := p.home()
	if err != nil {
		return "", nil, err
	}
	home, err := common.ValidateStorageRoot(raw, "Cargo home")
	if err != nil {
		return "", nil, err
	}
	registry := filepath.Join(home, "registry")
	return registry, []target{
		{cacheItem, "Cargo registry downloads", filepath.Join(registry, "cache")},
		{srcItem, "Cargo registry sources", filepath.Join(registry, "src")},
	}, nil
}

func (p *Provider) Scan(ctx context.Context, detection core.ProviderDetection) (core.ScanResult, error) {
	if detection.ProviderID != ProviderID || !detection.Detected || !detection.Supported {
		return core.ScanResult{}, errors.New("cargo registry provider is not available for scanning")
	}
	_, targets, err := p.targets()
	if err != nil {
		return core.ScanResult{}, err
	}
	items := make([]core.StorageItem, 0, len(targets))
	for _, t := range targets {
		bytes, err := common.MeasureDirectory(ctx, t.path)
		if err != nil {
			return core.ScanResult{}, fmt.Errorf("measure %s: %w", t.name, err)
		}
		items = append(items, core.StorageItem{ID: t.itemID, Name: t.name, StorageClass: core.StorageDisposable,
			Risk: core.RiskReview, RecoveryCost: core.RecoveryDownload,
			Measured: core.Measurement{Bytes: bytes, Kind: core.MeasurementMeasuredLogical}, Location: t.path})
	}
	return core.ScanResult{ProviderID: ProviderID, ScannedAt: time.Now().UTC(), Items: items}, nil
}

func (p *Provider) Plan(scan core.ScanResult) (core.CleanupPlan, error) {
	if scan.ProviderID != ProviderID || len(scan.Items) != 2 || scan.Items[0].ID != cacheItem || scan.Items[1].ID != srcItem {
		return core.CleanupPlan{}, errors.New("invalid cargo registry scan result")
	}
	actions := make([]core.CleanupAction, 0, 2)
	for _, item := range scan.Items {
		actions = append(actions, core.CleanupAction{ID: item.ID + "-remove", ItemID: item.ID, Location: item.Location,
			Risk: core.RiskReview, RecoveryCost: core.RecoveryDownload, Consequence: consequence,
			Observed: item.Measured, Estimated: core.Measurement{Bytes: item.Measured.Bytes, Kind: core.MeasurementEstimatedLogical}})
	}
	return core.CleanupPlan{ID: planID, ProviderID: ProviderID, CreatedAt: time.Now().UTC(), Actions: actions}, nil
}

func (p *Provider) validatePlan(plan core.CleanupPlan) (string, []target, error) {
	registry, targets, err := p.targets()
	if err != nil {
		return "", nil, err
	}
	if plan.ID != planID || plan.ProviderID != ProviderID || len(plan.Actions) != len(targets) {
		return "", nil, errors.New("unrecognised cargo registry plan")
	}
	for index, action := range plan.Actions {
		if action.ItemID != targets[index].itemID || action.ID != targets[index].itemID+"-remove" || action.Risk != core.RiskReview || action.RecoveryCost != core.RecoveryDownload {
			return "", nil, errors.New("unrecognised cargo registry action")
		}
		if !common.SamePath(action.Location, targets[index].path) {
			return "", nil, errors.New("Cargo home changed after review; inspect again before cleanup")
		}
	}
	return registry, targets, nil
}

func (p *Provider) Execute(ctx context.Context, plan core.CleanupPlan, confirmed bool) (core.ExecutionResult, error) {
	if !confirmed {
		return core.ExecutionResult{}, errors.New("cleanup plan requires confirmation")
	}
	detection, err := p.Detect(ctx)
	if err != nil {
		return core.ExecutionResult{}, err
	}
	if !detection.Detected || !detection.Supported {
		return core.ExecutionResult{}, errors.New("cargo is no longer available")
	}
	registry, targets, err := p.validatePlan(plan)
	if err != nil {
		return core.ExecutionResult{}, err
	}
	// Check every target before deleting any, so a link or wrong type in one
	// does not leave the other half-removed.
	for _, t := range targets {
		if err := common.CheckRegularDirectory(t.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return core.ExecutionResult{}, fmt.Errorf("refusing %s: %w", t.name, err)
		}
	}
	for _, t := range targets {
		if err := ctx.Err(); err != nil {
			return core.ExecutionResult{}, err
		}
		if err := common.RemoveExactDirectory(registry, t.path); err != nil {
			return core.ExecutionResult{}, fmt.Errorf("remove %s: %w", t.name, err)
		}
	}
	return core.ExecutionResult{PlanID: plan.ID, Executed: true, Destructive: true, Message: "Cargo registry downloads and extracted sources were removed; the next build restores what it needs."}, nil
}

func (p *Provider) Verify(ctx context.Context, plan core.CleanupPlan) (core.VerificationResult, error) {
	if _, _, err := p.validatePlan(plan); err != nil {
		return core.VerificationResult{}, err
	}
	detection, err := p.Detect(ctx)
	if err != nil {
		return core.VerificationResult{}, err
	}
	after, err := p.Scan(ctx, detection)
	if err != nil {
		return core.VerificationResult{}, err
	}
	return verifyTotals(plan, after), nil
}

func verifyTotals(plan core.CleanupPlan, after core.ScanResult) core.VerificationResult {
	var before, remaining uint64
	for _, action := range plan.Actions {
		before += action.Observed.Bytes
	}
	for _, item := range after.Items {
		remaining += item.Measured.Bytes
	}
	reclaimed := uint64(0)
	if before > remaining {
		reclaimed = before - remaining
	}
	return core.VerificationResult{PlanID: plan.ID, MeasuredAfter: core.Measurement{Bytes: remaining, Kind: core.MeasurementMeasuredLogical}, ReclaimedActual: core.Measurement{Bytes: reclaimed, Kind: core.MeasurementMeasuredLogical}}
}
