package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/processguard"
	bunprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/bun"
	cargoregistry "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/cargoregistry"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/common"
	cypressprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/cypress"
	goprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/golang"
	npmprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/npm"
	nugetprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/nuget"
	pipprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/pip"
	pnpmprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/pnpm"
	sccacheprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/sccache"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/sizeonly"
	uvprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/uv"
	yarnprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/yarn"
)

// cacheDisplayNames names candidates that could not be inspected.
var cacheDisplayNames = map[string]string{
	bunprovider.ProviderID:                 "Bun global cache",
	npmprovider.ProviderID:                 "npm cache",
	pnpmprovider.ProviderID:                "pnpm store",
	uvprovider.ProviderID:                  "uv cache",
	yarnprovider.ProviderID:                "Yarn Classic cache",
	nugetprovider.ProviderID:               "NuGet HTTP cache",
	nugetprovider.GlobalPackagesProviderID: "NuGet global packages",
	nugetprovider.TempProviderID:           "NuGet temporary folder",
	nugetprovider.PluginsCacheProviderID:   "NuGet plugins cache",
	cypressprovider.ProviderID:             "Cypress binary cache",
	pipprovider.ProviderID:                 "pip cache",
	goprovider.BuildCacheProviderID:        "Go build cache",
	goprovider.ModuleCacheProviderID:       "Go module cache",
	cargoregistry.ProviderID:               "Cargo registry downloads and sources",
	sccacheprovider.ProviderID:             "sccache local cache",
}

const (
	buildRunningReason = "A running Rust build uses this cache; wait for cargo and rustc to finish."
)

// cacheInUseRules says which running processes block or warn per provider.
// The guard only reads process names; PenguinSpace never stops a process,
// except sccache's own --stop-server inside the sccache provider.
var cacheInUseRules = map[string][]processguard.Rule{
	uvprovider.ProviderID: {{Images: []string{"uv", "uvx"}, Block: true,
		Reason: "The uv cache holds the environments of running uv and uvx processes (for example uvx servers); pruning now can break them."}},
	sccacheprovider.ProviderID: {
		{Images: []string{"cargo", "rustc"}, Block: true, Reason: buildRunningReason},
		{Images: []string{"cl", "clang", "clang-cl", "gcc", "nvcc"}, Reason: "A C or C++ compiler is running; if it builds through sccache, stopping the server interrupts that build."},
	},
	cargoregistry.ProviderID: {
		{Images: []string{"cargo", "rustc"}, Block: true, Reason: buildRunningReason},
		{Images: []string{"rust-analyzer"}, Reason: "rust-analyzer reads crate sources and will index them again."},
	},
	goprovider.BuildCacheProviderID: {
		{Images: []string{"go"}, Block: true, Reason: "A running go command uses the build cache."},
		{Images: []string{"gopls"}, Reason: "gopls (an editor language server) uses the build cache and will rebuild its data."},
	},
	goprovider.ModuleCacheProviderID: {
		{Images: []string{"go"}, Block: true, Reason: "A running go command reads the module cache."},
		{Images: []string{"gopls"}, Reason: "gopls (an editor language server) reads the module cache and will report missing modules until they are downloaded again."},
	},
	nugetprovider.GlobalPackagesProviderID: {{Images: []string{"dotnet", "msbuild", "vbcscompiler"}, Block: true,
		Reason: "A running dotnet, MSBuild, or compiler server process can hold package files. Close builds, or run 'dotnet build-server shutdown' yourself, then inspect again."}},
	nugetprovider.ProviderID:             {{Images: []string{"dotnet", "msbuild"}, Reason: "A running dotnet or MSBuild process may be restoring packages."}},
	nugetprovider.TempProviderID:         {{Images: []string{"dotnet", "msbuild"}, Reason: "A running dotnet or MSBuild process may be using NuGet's temporary folder."}},
	nugetprovider.PluginsCacheProviderID: {{Images: []string{"dotnet", "msbuild"}, Reason: "A running dotnet or MSBuild process may be using a NuGet plugin."}},
	pipprovider.ProviderID: {
		{Images: []string{"pip", "pip3"}, Block: true, Reason: "A running pip command uses the pip cache."},
		{Images: []string{"python", "python3", "py"}, Reason: "A running Python process may be running pip as 'python -m pip'."},
	},
	npmprovider.ProviderID:     {{Images: []string{"node", "npm"}, Reason: "A running Node.js process may be npm installing packages from this cache."}},
	bunprovider.ProviderID:     {{Images: []string{"bun"}, Reason: "A running bun process may be installing packages from this cache."}},
	pnpmprovider.ProviderID:    {{Images: []string{"pnpm"}, Block: true, Reason: "A running pnpm command uses the store."}},
	yarnprovider.ProviderID:    {{Images: []string{"yarn"}, Block: true, Reason: "A running yarn command uses the cache."}},
	cypressprovider.ProviderID: {{Images: []string{"cypress"}, Block: true, Reason: "A running Cypress app uses its binary cache."}},
}

type issuedCacheReview struct {
	review core.CacheReview
	plans  map[string]core.CleanupPlan
}

func (s *AppService) cacheInUse(ctx context.Context, providerID string) core.InUseState {
	state := processguard.Evaluate(ctx, s.processes, cacheInUseRules[providerID])
	result := core.InUseState{Checked: state.Checked, Blocked: state.Blocked, Warning: state.Warning, Matches: []core.InUseMatch{}, Messages: state.Messages}
	for _, match := range state.Matches {
		result.Matches = append(result.Matches, core.InUseMatch{Image: match.Image, Count: match.Count})
	}
	return result
}

// ReviewCacheCleanup inspects every host developer cache and issues one
// multi-select review. Nothing is preselected or removed.
func (s *AppService) ReviewCacheCleanup() (core.CacheReview, error) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	review := core.CacheReview{ID: fmt.Sprintf("cache-review-%d", time.Now().UnixNano()), CreatedAt: time.Now().UTC(), Candidates: []core.CacheCandidate{}}
	plans := map[string]core.CleanupPlan{}
	var known uint64

	for _, providerID := range s.cacheOrder {
		provider := s.providers[providerID]
		candidate := core.CacheCandidate{ProviderID: providerID, Name: cacheDisplayNames[providerID], Locations: []string{},
			Observed: core.Measurement{Kind: core.MeasurementUnavailable}, Estimated: core.Measurement{Kind: core.MeasurementUnavailable},
			InUse: core.InUseState{Matches: []core.InUseMatch{}, Messages: []string{}}}
		itemCtx, itemCancel := context.WithTimeout(ctx, 90*time.Second)
		inspection, err := core.InspectProvider(itemCtx, provider)
		itemCancel()
		switch {
		case err != nil:
			candidate.Status = core.ProviderUnavailable
			candidate.Message = fmt.Sprintf("Could not inspect: %v", err)
		case inspection.Detection.NeedsConfiguration:
			candidate.Status = core.ProviderNeedsConfiguration
			candidate.Message = inspection.Detection.Message
		case !inspection.Detection.Detected || !inspection.Detection.Supported || inspection.Plan.ID == "":
			candidate.Status = core.ProviderUnavailable
			candidate.Message = inspection.Detection.Message
		default:
			candidate.Status = core.ProviderAvailable
			candidate.Message = inspection.Detection.Message
			candidate.Version = inspection.Detection.Version
			candidate.PlanID = inspection.Plan.ID
			fillCandidateFromPlan(&candidate, inspection.Plan)
			candidate.InUse = s.cacheInUse(ctx, providerID)
			candidate.Selectable = inspection.ExecutionEnabled
			plans[providerID] = inspection.Plan
			if candidate.Estimated.Kind == core.MeasurementEstimatedLogical {
				known += candidate.Estimated.Bytes
			} else {
				review.UnknownEstimateCount++
			}
		}
		review.Candidates = append(review.Candidates, candidate)
	}

	for _, observer := range s.sizeOnlyCaches {
		candidate := core.CacheCandidate{ProviderID: observer.ID, Name: observer.Name, SizeOnly: true, Message: observer.Message, Locations: []string{},
			Observed: core.Measurement{Kind: core.MeasurementUnavailable}, Estimated: core.Measurement{Kind: core.MeasurementUnavailable},
			InUse: core.InUseState{Checked: true, Matches: []core.InUseMatch{}, Messages: []string{}}}
		observation, err := observer.Observe(ctx)
		switch {
		case err != nil:
			candidate.Status = core.ProviderUnavailable
			candidate.Message = fmt.Sprintf("Could not measure: %v", err)
		case !observation.Present:
			candidate.Status = core.ProviderUnavailable
			candidate.Message = observer.Name + " was not found."
			candidate.Locations = []string{observation.Root}
		default:
			candidate.Status = core.ProviderAvailable
			candidate.Locations = []string{observation.Root}
			candidate.Observed = observation.Measured
		}
		review.Candidates = append(review.Candidates, candidate)
	}

	review.KnownEstimate = core.Measurement{Bytes: known, Kind: core.MeasurementEstimatedLogical}
	s.cacheReview = &issuedCacheReview{review: review, plans: plans}
	return review, nil
}

func fillCandidateFromPlan(candidate *core.CacheCandidate, plan core.CleanupPlan) {
	var observed, estimated uint64
	estimatedKind := core.MeasurementEstimatedLogical
	for index, action := range plan.Actions {
		candidate.Locations = append(candidate.Locations, action.Location)
		observed += action.Observed.Bytes
		estimated += action.Estimated.Bytes
		if action.Estimated.Kind != core.MeasurementEstimatedLogical {
			estimatedKind = core.MeasurementUnavailable
		}
		if index == 0 {
			candidate.Risk, candidate.RecoveryCost, candidate.Consequence = action.Risk, action.RecoveryCost, action.Consequence
		} else if riskRank(action.Risk) > riskRank(candidate.Risk) {
			candidate.Risk = action.Risk
		}
	}
	candidate.Observed = core.Measurement{Bytes: observed, Kind: core.MeasurementMeasuredLogical}
	if len(plan.Actions) == 0 {
		candidate.Observed.Kind = core.MeasurementUnavailable
		estimatedKind = core.MeasurementUnavailable
	}
	candidate.Estimated = core.Measurement{Kind: estimatedKind}
	if estimatedKind == core.MeasurementEstimatedLogical {
		candidate.Estimated.Bytes = estimated
	}
}

func riskRank(risk core.RiskLevel) int {
	switch risk {
	case core.RiskDanger:
		return 2
	case core.RiskReview:
		return 1
	default:
		return 0
	}
}

// ExecuteCacheCleanup runs the selected candidates of one issued review, one
// after another. Each item is checked for in-use processes again just before
// it runs; a blocked item is skipped, not forced. A Danger item needs
// dangerConfirmed in addition to confirmed. The review is consumed.
func (s *AppService) ExecuteCacheCleanup(reviewID string, providerIDs []string, confirmed bool, dangerConfirmed bool) (core.CacheBatchOutcome, error) {
	if !confirmed {
		return core.CacheBatchOutcome{}, errors.New("cache cleanup requires explicit confirmation")
	}
	// Lock order everywhere: cleanupMu, then cacheMu, then providerMu.
	s.cleanupMu.Lock()
	defer s.cleanupMu.Unlock()
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	issued := s.cacheReview
	if issued == nil || issued.review.ID != reviewID {
		return core.CacheBatchOutcome{}, errors.New("this review is no longer current; review the caches again")
	}
	selected, err := selectCandidates(issued.review, providerIDs, dangerConfirmed)
	if err != nil {
		return core.CacheBatchOutcome{}, err
	}
	s.cacheReview = nil
	// A card-path plan for the same provider carries a stale before-size once
	// the batch runs, so it is invalidated to keep History from counting twice.
	s.providerMu.Lock()
	for _, candidate := range selected {
		delete(s.providerPlans, candidate.ProviderID)
	}
	s.providerMu.Unlock()

	outcome := core.CacheBatchOutcome{ReviewID: reviewID, StartedAt: time.Now().UTC(), Items: []core.CacheItemOutcome{}, Volumes: []core.VolumeFreeSpace{}}
	volumes := volumesOf(selected)
	before := map[string]core.Measurement{}
	for _, volume := range volumes {
		before[volume] = volumeFree(volume)
	}

	var total uint64
	for _, candidate := range selected {
		item := s.runCacheItem(candidate, issued.plans[candidate.ProviderID])
		switch item.Status {
		case core.CacheItemSucceeded:
			outcome.Succeeded++
		case core.CacheItemSkippedInUse:
			outcome.Skipped++
		default:
			outcome.Failed++
		}
		if item.Freed.Kind == core.MeasurementMeasuredLogical {
			total += item.Freed.Bytes
		} else if item.Attempted {
			outcome.UnmeasuredItems++
		}
		outcome.Items = append(outcome.Items, item)
	}
	outcome.TotalFreed = core.Measurement{Bytes: total, Kind: core.MeasurementMeasuredLogical}
	for _, volume := range volumes {
		outcome.Volumes = append(outcome.Volumes, core.VolumeFreeSpace{Volume: volume, Before: before[volume], After: volumeFree(volume)})
	}
	outcome.FinishedAt = time.Now().UTC()
	return outcome, nil
}

func selectCandidates(review core.CacheReview, providerIDs []string, dangerConfirmed bool) ([]core.CacheCandidate, error) {
	if len(providerIDs) == 0 {
		return nil, errors.New("select at least one cache")
	}
	wanted := map[string]bool{}
	for _, id := range providerIDs {
		wanted[id] = true
	}
	selected := []core.CacheCandidate{}
	for _, candidate := range review.Candidates {
		if !wanted[candidate.ProviderID] {
			continue
		}
		delete(wanted, candidate.ProviderID)
		if !candidate.Selectable || candidate.SizeOnly || candidate.Status != core.ProviderAvailable {
			return nil, fmt.Errorf("%s cannot be cleaned from this review", candidate.Name)
		}
		if candidate.InUse.Blocked {
			return nil, fmt.Errorf("%s was in use at review; close the programs that use it and review again", candidate.Name)
		}
		if candidate.Risk == core.RiskDanger && !dangerConfirmed {
			return nil, fmt.Errorf("%s is Danger and needs its separate confirmation", candidate.Name)
		}
		selected = append(selected, candidate)
	}
	if len(wanted) > 0 {
		return nil, errors.New("the selection contains a cache that is not in this review")
	}
	return selected, nil
}

func (s *AppService) runCacheItem(candidate core.CacheCandidate, plan core.CleanupPlan) core.CacheItemOutcome {
	item := core.CacheItemOutcome{ProviderID: candidate.ProviderID, Name: candidate.Name, Before: candidate.Observed,
		After: core.Measurement{Kind: core.MeasurementUnavailable}, Freed: core.Measurement{Kind: core.MeasurementUnavailable}}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	item.InUse = s.cacheInUse(ctx, candidate.ProviderID)
	if item.InUse.Blocked {
		item.Status = core.CacheItemSkippedInUse
		item.Message = "Skipped because a process that uses this cache is running."
		return item
	}
	provider := s.providers[candidate.ProviderID]
	item.Attempted = true
	execution, execErr := provider.Execute(ctx, plan, true)
	// Measure afterwards even when the cleanup failed partway, so bytes that
	// were really freed are reported and recorded instead of hidden.
	verification, verifyErr := provider.Verify(ctx, plan)
	if verifyErr == nil {
		item.After, item.Freed = verification.MeasuredAfter, verification.ReclaimedActual
	}
	switch {
	case execErr != nil:
		item.Status, item.Message = core.CacheItemFailed, execErr.Error()
		if verifyErr != nil {
			item.Message += fmt.Sprintf(" The cache could not be measured afterwards: %v", verifyErr)
		}
	case verifyErr != nil:
		item.Status, item.Message = core.CacheItemFailed, fmt.Sprintf("Cleanup ran but could not be measured afterwards: %v", verifyErr)
	default:
		item.Status, item.Message = core.CacheItemSucceeded, execution.Message
	}
	if verifyErr == nil && (execErr == nil || verification.ReclaimedActual.Bytes > 0) {
		if err := s.history.Append(ctx, core.HistoryRecord{
			ID: fmt.Sprintf("provider-%d", time.Now().UnixNano()), ProviderID: plan.ProviderID, PlanID: plan.ID,
			ReclaimedBytes: verification.ReclaimedActual.Bytes, ReclaimedKind: verification.ReclaimedActual.Kind, CreatedAt: time.Now().UTC(),
		}); err != nil {
			item.Message += fmt.Sprintf(" History could not be recorded: %v", err)
		} else {
			item.HistoryRecorded = true
		}
	}
	return item
}
func volumesOf(candidates []core.CacheCandidate) []string {
	seen := map[string]bool{}
	volumes := []string{}
	for _, candidate := range candidates {
		for _, location := range candidate.Locations {
			volume := common.VolumeOf(location)
			if volume != "" && !seen[volume] {
				seen[volume] = true
				volumes = append(volumes, volume)
			}
		}
	}
	sort.Strings(volumes)
	return volumes
}

func volumeFree(volume string) core.Measurement {
	bytes, err := common.VolumeFreeBytes(volume)
	if err != nil {
		return core.Measurement{Kind: core.MeasurementUnavailable}
	}
	return core.Measurement{Bytes: bytes, Kind: core.MeasurementMeasuredPhysical}
}

// cacheSizeOnly lists caches shown with their size and no clean action.
func cacheSizeOnly() []sizeonly.Observer {
	return []sizeonly.Observer{sizeonly.Gradle(), sizeonly.Maven()}
}
