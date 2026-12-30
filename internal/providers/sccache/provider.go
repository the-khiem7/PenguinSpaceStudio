// Package sccache empties sccache's local disk cache. sccache has no clean
// command, so the owner approved on 2026-12-31: stop the server with
// `sccache --stop-server`, then delete the cache folder's contents by exact
// name. Only the known local-disk layout (one-character hex folders and
// "preprocessor") is deleted; CACHEDIR.TAG is kept, and any other entry makes
// the plan refuse.
package sccache

import (
	"context"
	"encoding/json"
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
	"github.com/the-khiem7/PenguinSpaceStudio/internal/processguard"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/common"
)

const (
	ProviderID = "sccache.local-cache"
	itemID     = "sccache-local-cache"
	planID     = "sccache-local-cache-empty-plan"
	actionID   = "sccache-local-cache-empty"
	tagName    = "CACHEDIR.TAG"
)

var (
	versionPattern  = regexp.MustCompile(`^sccache\s+(\d+)\.(\d+)\.(\d+)`)
	locationPattern = regexp.MustCompile(`^Local disk:\s*"(.*)"$`)
	hexEntry        = regexp.MustCompile(`^[0-9a-f]$`)
)

const consequence = "PenguinSpace will stop the sccache server with its own --stop-server command, then delete the cached compiler outputs inside the sccache folder. The folder itself stays. Later Rust builds compile from scratch until the cache fills again."

// Environment supplies the inputs used to find the cache folder.
type Environment struct {
	Getenv       func(string) string
	CargoHome    func() (string, error)
	LocalAppData func() (string, error)
}

func SystemEnvironment() Environment {
	return Environment{
		Getenv: os.Getenv,
		CargoHome: func() (string, error) {
			if value := strings.TrimSpace(os.Getenv("CARGO_HOME")); value != "" {
				return value, nil
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			return filepath.Join(home, ".cargo"), nil
		},
		LocalAppData: func() (string, error) {
			if value := os.Getenv("LOCALAPPDATA"); value != "" {
				return value, nil
			}
			return "", errors.New("LOCALAPPDATA is not set")
		},
	}
}

type Provider struct {
	runner    common.CommandRunner
	processes processguard.Lister
	env       Environment
}

func NewProvider(runner common.CommandRunner, processes processguard.Lister, env Environment) *Provider {
	return &Provider{runner: runner, processes: processes, env: env}
}

func NewSystemProvider() *Provider {
	return NewProvider(common.SystemRunner{}, processguard.SystemLister{}, SystemEnvironment())
}

func (p *Provider) ID() string             { return ProviderID }
func (p *Provider) ExecutionEnabled() bool { return true }

func (p *Provider) Detect(ctx context.Context) (core.ProviderDetection, error) {
	executable, err := p.runner.LookPath("sccache")
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return core.ProviderDetection{ProviderID: ProviderID, Message: "sccache was not found on PATH."}, nil
		}
		return core.ProviderDetection{}, fmt.Errorf("locate sccache executable: %w", err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return core.ProviderDetection{}, err
	}
	output, err := p.runner.Run(ctx, executable, "--version")
	if err != nil {
		return core.ProviderDetection{}, fmt.Errorf("read sccache version: %w", err)
	}
	matches := versionPattern.FindStringSubmatch(strings.TrimSpace(output))
	if matches == nil {
		return core.ProviderDetection{ProviderID: ProviderID, Detected: true, Version: strings.TrimSpace(output), ExecutablePath: executable, Message: "sccache was detected, but its version could not be safely classified."}, nil
	}
	major, _ := strconv.Atoi(matches[1])
	minor, _ := strconv.Atoi(matches[2])
	supported := major == 0 && minor >= 7
	message := "sccache's local disk cache can be measured and emptied after stopping its server."
	if !supported {
		message = "The detected sccache is outside the supported 0.7+ profile; no cleanup plan will be created."
	}
	return core.ProviderDetection{ProviderID: ProviderID, Detected: true, Supported: supported, Version: strings.Join(matches[1:4], "."), ExecutablePath: executable, Message: message}, nil
}

// serverRunning reports whether an sccache server process exists. Asking a
// stopped server for stats would start a new one, possibly with another
// cache folder, so stats are read only when it already runs.
func (p *Provider) serverRunning(ctx context.Context) (bool, error) {
	names, err := p.processes.ProcessNames(ctx)
	if err != nil {
		return false, fmt.Errorf("read running processes: %w", err)
	}
	for _, name := range names {
		if strings.EqualFold(strings.TrimSuffix(strings.ToLower(name), ".exe"), "sccache") {
			return true, nil
		}
	}
	return false, nil
}

// resolveDir follows SCCACHE_DIR, then Cargo's [env] SCCACHE_DIR, then the
// sccache default. When the server runs, its reported location must agree.
func (p *Provider) resolveDir(ctx context.Context, executable string) (string, error) {
	dir := strings.TrimSpace(p.env.Getenv("SCCACHE_DIR"))
	if dir == "" {
		home, err := p.env.CargoHome()
		if err == nil {
			value, found, parseErr := cargoEnvValue(filepath.Join(home, "config.toml"), "SCCACHE_DIR")
			if parseErr != nil {
				return "", parseErr
			}
			if found {
				dir = value
			}
		}
	}
	if dir == "" {
		local, err := p.env.LocalAppData()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(local, "Mozilla", "sccache", "cache")
	}
	root, err := common.ValidateStorageRoot(dir, "sccache")
	if err != nil {
		return "", err
	}
	running, err := p.serverRunning(ctx)
	if err != nil {
		return "", err
	}
	if running {
		reported, err := p.reportedDir(ctx, executable)
		if err != nil {
			return "", err
		}
		if !common.SamePath(reported, root) {
			return "", fmt.Errorf("the running sccache server uses %s, not %s; stop the build that started it and inspect again", reported, root)
		}
	}
	return root, nil
}

func (p *Provider) reportedDir(ctx context.Context, executable string) (string, error) {
	output, err := p.runner.Run(ctx, executable, "--show-stats", "--stats-format", "json")
	if err != nil {
		return "", fmt.Errorf("read sccache stats: %w", err)
	}
	var stats struct {
		CacheLocation string `json:"cache_location"`
	}
	start := strings.Index(output, "{")
	if start < 0 {
		return "", errors.New("sccache stats did not contain JSON")
	}
	if err := json.Unmarshal([]byte(output[start:]), &stats); err != nil {
		return "", fmt.Errorf("parse sccache stats: %w", err)
	}
	return parseLocation(stats.CacheLocation)
}

func parseLocation(value string) (string, error) {
	matches := locationPattern.FindStringSubmatch(strings.TrimSpace(value))
	if matches == nil {
		return "", fmt.Errorf("sccache does not use a local disk cache (%q); only local disk caches are supported", value)
	}
	return strings.ReplaceAll(matches[1], `\\`, `\`), nil
}

// cargoEnvValue reads one key from the [env] table of a Cargo config file. It
// accepts a basic or literal TOML string and refuses other forms.
func cargoEnvValue(path, key string) (string, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read %s: %w", path, err)
	}
	inEnv := false
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "[") {
			inEnv = line == "[env]"
			continue
		}
		if !inEnv {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(name) != key {
			continue
		}
		value = strings.TrimSpace(value)
		switch {
		case len(value) >= 2 && value[0] == '"':
			end := strings.LastIndex(value, `"`)
			if end <= 0 {
				return "", false, fmt.Errorf("unsupported %s value in %s", key, path)
			}
			return strings.ReplaceAll(value[1:end], `\\`, `\`), true, nil
		case len(value) >= 2 && value[0] == '\'':
			end := strings.LastIndex(value, "'")
			if end <= 0 {
				return "", false, fmt.Errorf("unsupported %s value in %s", key, path)
			}
			return value[1:end], true, nil
		default:
			return "", false, fmt.Errorf("the %s value in %s is not a plain string; set SCCACHE_DIR instead", key, path)
		}
	}
	return "", false, nil
}

// cacheEntries lists the entries that will be deleted and refuses any entry
// outside the known local-disk layout.
func cacheEntries(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	deletable := []string{}
	for _, entry := range entries {
		name := entry.Name()
		if name == tagName && entry.Type().IsRegular() {
			continue
		}
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !(hexEntry.MatchString(name) || name == "preprocessor") {
			return nil, fmt.Errorf("the sccache folder contains %q, which is not part of the sccache layout; nothing will be deleted", name)
		}
		deletable = append(deletable, filepath.Join(root, name))
	}
	return deletable, nil
}

func (p *Provider) Scan(ctx context.Context, detection core.ProviderDetection) (core.ScanResult, error) {
	if detection.ProviderID != ProviderID || !detection.Detected || !detection.Supported {
		return core.ScanResult{}, errors.New("sccache provider is not available for scanning")
	}
	root, err := p.resolveDir(ctx, detection.ExecutablePath)
	if err != nil {
		return core.ScanResult{}, err
	}
	if _, err := cacheEntries(root); err != nil {
		return core.ScanResult{}, err
	}
	bytes, err := common.MeasureDirectory(ctx, root)
	if err != nil {
		return core.ScanResult{}, fmt.Errorf("measure sccache: %w", err)
	}
	return core.ScanResult{ProviderID: ProviderID, ScannedAt: time.Now().UTC(), Items: []core.StorageItem{{
		ID: itemID, Name: "sccache local cache", StorageClass: core.StorageDisposable,
		Risk: core.RiskReview, RecoveryCost: core.RecoveryRebuild,
		Measured: core.Measurement{Bytes: bytes, Kind: core.MeasurementMeasuredLogical}, Location: root,
	}}}, nil
}

func (p *Provider) Plan(scan core.ScanResult) (core.CleanupPlan, error) {
	if scan.ProviderID != ProviderID || len(scan.Items) != 1 || scan.Items[0].ID != itemID {
		return core.CleanupPlan{}, errors.New("invalid sccache scan result")
	}
	item := scan.Items[0]
	return core.CleanupPlan{ID: planID, ProviderID: ProviderID, CreatedAt: time.Now().UTC(), Actions: []core.CleanupAction{{
		ID: actionID, ItemID: itemID, Location: item.Location, Risk: core.RiskReview, RecoveryCost: core.RecoveryRebuild,
		Consequence: consequence, Observed: item.Measured,
		Estimated: core.Measurement{Bytes: item.Measured.Bytes, Kind: core.MeasurementEstimatedLogical},
	}}}, nil
}

func validatePlan(plan core.CleanupPlan) error {
	if plan.ID != planID || plan.ProviderID != ProviderID || len(plan.Actions) != 1 {
		return errors.New("unrecognised sccache plan")
	}
	action := plan.Actions[0]
	if action.ID != actionID || action.ItemID != itemID || action.Risk != core.RiskReview || action.RecoveryCost != core.RecoveryRebuild {
		return errors.New("unrecognised sccache action")
	}
	_, err := common.ValidateStorageRoot(action.Location, "sccache")
	return err
}

func (p *Provider) Execute(ctx context.Context, plan core.CleanupPlan, confirmed bool) (core.ExecutionResult, error) {
	if !confirmed {
		return core.ExecutionResult{}, errors.New("cleanup plan requires confirmation")
	}
	if err := validatePlan(plan); err != nil {
		return core.ExecutionResult{}, err
	}
	detection, err := p.Detect(ctx)
	if err != nil {
		return core.ExecutionResult{}, err
	}
	if !detection.Detected || !detection.Supported {
		return core.ExecutionResult{}, errors.New("sccache is no longer available")
	}
	root, err := p.resolveDir(ctx, detection.ExecutablePath)
	if err != nil {
		return core.ExecutionResult{}, err
	}
	if !common.SamePath(root, plan.Actions[0].Location) {
		return core.ExecutionResult{}, errors.New("sccache folder changed after review; inspect again before cleanup")
	}
	if err := common.CheckRegularDirectory(root); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return core.ExecutionResult{PlanID: plan.ID, Executed: true, Message: "The sccache folder does not exist; nothing was deleted."}, nil
		}
		return core.ExecutionResult{}, err
	}
	entries, err := cacheEntries(root)
	if err != nil {
		return core.ExecutionResult{}, err
	}
	running, err := p.serverRunning(ctx)
	if err != nil {
		return core.ExecutionResult{}, err
	}
	if running {
		if _, err := p.runner.Run(ctx, detection.ExecutablePath, "--stop-server"); err != nil {
			return core.ExecutionResult{}, fmt.Errorf("stop sccache server: %w", err)
		}
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return core.ExecutionResult{}, err
		}
		if err := common.RemoveExactDirectory(root, entry); err != nil {
			return core.ExecutionResult{}, fmt.Errorf("delete %s: %w", entry, err)
		}
	}
	return core.ExecutionResult{PlanID: plan.ID, Executed: true, Destructive: true, Message: "The sccache server was stopped and its cached compiler outputs were deleted; it starts again on the next build."}, nil
}

func (p *Provider) Verify(ctx context.Context, plan core.CleanupPlan) (core.VerificationResult, error) {
	if err := validatePlan(plan); err != nil {
		return core.VerificationResult{}, err
	}
	root := plan.Actions[0].Location
	after, err := common.MeasureDirectory(ctx, root)
	if err != nil {
		return core.VerificationResult{}, err
	}
	before := plan.Actions[0].Observed.Bytes
	reclaimed := uint64(0)
	if before > after {
		reclaimed = before - after
	}
	return core.VerificationResult{PlanID: plan.ID, MeasuredAfter: core.Measurement{Bytes: after, Kind: core.MeasurementMeasuredLogical}, ReclaimedActual: core.Measurement{Bytes: reclaimed, Kind: core.MeasurementMeasuredLogical}}, nil
}
