package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	dockerinventory "github.com/the-khiem7/PenguinSpaceStudio/internal/dockerinventory"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/elevation"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/history"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/processguard"
	projectinventory "github.com/the-khiem7/PenguinSpaceStudio/internal/projectinventory"
	bunprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/bun"
	cargoprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/cargo"
	cargoregistry "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/cargoregistry"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/common"
	cypressprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/cypress"
	goprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/golang"
	gradleprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/gradle"
	mavenprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/maven"
	npmprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/npm"
	nugetprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/nuget"
	pipprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/pip"
	playwrightprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/playwright"
	pnpmprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/pnpm"
	sccacheprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/sccache"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/sizeonly"
	uvprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/uv"
	yarnprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/yarn"
	appsettings "github.com/the-khiem7/PenguinSpaceStudio/internal/settings"
	wslinventory "github.com/the-khiem7/PenguinSpaceStudio/internal/wslinventory"
)

type issuedProviderPlan struct {
	plan          core.CleanupPlan
	workspaceRoot string
}

type AppService struct {
	orchestrator    *core.Orchestrator
	history         *history.Store
	settings        *appsettings.Store
	settingsMu      sync.RWMutex
	currentSettings core.AppSettings
	elevation       *elevation.Controller
	dockerInspector *dockerinventory.Inspector
	dockerMu        sync.Mutex
	dockerRemoval   *dockerinventory.NetworkRemovalController
	wslInspector    *wslinventory.Inspector
	projectInspect  *projectinventory.Inspector
	projectRemoval  *projectinventory.RemovalController
	projectMu       sync.Mutex
	projectCancelMu sync.Mutex
	projectCancel   *projectinventory.CancelSignal
	providerMu      sync.Mutex
	providers       map[string]core.Provider
	providerOrder   []string
	providerPlans   map[string]issuedProviderPlan
	workspaceRoot   string
	processes       processguard.Lister
	cacheMu         sync.Mutex
	cleanupMu       sync.Mutex
	cacheOrder      []string
	cacheReview     *issuedCacheReview
	sizeOnlyCaches  []sizeonly.Observer
	windowMu        sync.RWMutex
	diagnostics     bool
	backdrop        string
	applyTheme      func(core.ThemePreference)
}

// configureWindow records how main created the window: whether the
// diagnostics UI may be shown, which backdrop is active, and how a saved theme
// change reaches the Windows-drawn title bar.
func (s *AppService) configureWindow(diagnostics bool, backdrop string, applyTheme func(core.ThemePreference)) {
	s.windowMu.Lock()
	defer s.windowMu.Unlock()
	s.diagnostics = diagnostics
	s.backdrop = backdrop
	s.applyTheme = applyTheme
}

func NewAppService() (*AppService, error) {
	dataDir, err := applicationDataDir()
	if err != nil {
		return nil, err
	}

	store, err := history.Open(filepath.Join(dataDir, "PenguinSpace", "penguinspace.db"))
	if err != nil {
		return nil, err
	}
	settingsStore := appsettings.NewStore(filepath.Join(dataDir, "PenguinSpace", "settings.json"))
	preferences, err := settingsStore.Load()
	if err != nil {
		_ = store.Close()
		return nil, err
	}
	activeWorkspaceRoot := ""
	if preferences.WorkspaceRoot != "" {
		if root, validateErr := common.ValidateWorkspaceRoot(preferences.WorkspaceRoot); validateErr == nil {
			activeWorkspaceRoot = root
			preferences.WorkspaceRoot = root
		}
	}

	elevationStore := elevation.NewStore(filepath.Join(dataDir, "PenguinSpace", "elevation"))
	return &AppService{
		orchestrator:    core.NewOrchestrator(core.NewFixtureProvider(), store),
		history:         store,
		settings:        settingsStore,
		currentSettings: preferences,
		elevation:       elevation.NewController(elevationStore, newElevationLauncher(), 30*time.Second),
		dockerInspector: dockerinventory.NewSystemInspector(),
		wslInspector:    wslinventory.NewSystemInspector(),
		projectInspect:  projectinventory.NewSystemInspector(),
		providers: map[string]core.Provider{
			bunprovider.ProviderID:                 bunprovider.NewSystemProvider(),
			cargoprovider.ProviderID:               cargoprovider.NewSystemProvider(),
			cypressprovider.ProviderID:             cypressprovider.NewSystemProvider(),
			gradleprovider.ProviderID:              gradleprovider.NewSystemProvider(),
			mavenprovider.ProviderID:               mavenprovider.NewSystemProvider(),
			nugetprovider.ProviderID:               nugetprovider.NewSystemProvider(),
			npmprovider.ProviderID:                 npmprovider.NewSystemProvider(),
			playwrightprovider.ProviderID:          playwrightprovider.NewSystemProvider(),
			pnpmprovider.ProviderID:                pnpmprovider.NewSystemProvider(),
			uvprovider.ProviderID:                  uvprovider.NewSystemProvider(),
			yarnprovider.ProviderID:                yarnprovider.NewSystemProvider(),
			pipprovider.ProviderID:                 pipprovider.NewSystemProvider(),
			goprovider.BuildCacheProviderID:        goprovider.NewSystemBuildCacheProvider(),
			goprovider.ModuleCacheProviderID:       goprovider.NewSystemModuleCacheProvider(),
			nugetprovider.GlobalPackagesProviderID: nugetprovider.NewSystemLocalsProvider(nugetprovider.GlobalPackagesProviderID),
			nugetprovider.TempProviderID:           nugetprovider.NewSystemLocalsProvider(nugetprovider.TempProviderID),
			nugetprovider.PluginsCacheProviderID:   nugetprovider.NewSystemLocalsProvider(nugetprovider.PluginsCacheProviderID),
			cargoregistry.ProviderID:               cargoregistry.NewSystemProvider(),
			sccacheprovider.ProviderID:             sccacheprovider.NewSystemProvider(),
		},
		providerOrder: []string{
			bunprovider.ProviderID,
			npmprovider.ProviderID,
			pnpmprovider.ProviderID,
			uvprovider.ProviderID,
			yarnprovider.ProviderID,
			nugetprovider.ProviderID,
			nugetprovider.GlobalPackagesProviderID,
			nugetprovider.TempProviderID,
			nugetprovider.PluginsCacheProviderID,
			pipprovider.ProviderID,
			goprovider.BuildCacheProviderID,
			goprovider.ModuleCacheProviderID,
			cargoregistry.ProviderID,
			sccacheprovider.ProviderID,
			cypressprovider.ProviderID,
			cargoprovider.ProviderID,
			gradleprovider.ProviderID,
			mavenprovider.ProviderID,
			playwrightprovider.ProviderID,
		},
		providerPlans: make(map[string]issuedProviderPlan),
		workspaceRoot: activeWorkspaceRoot,
		processes:     processguard.SystemLister{},
		cacheOrder: []string{
			npmprovider.ProviderID, bunprovider.ProviderID, pnpmprovider.ProviderID, yarnprovider.ProviderID,
			cargoregistry.ProviderID, sccacheprovider.ProviderID, uvprovider.ProviderID, pipprovider.ProviderID,
			goprovider.BuildCacheProviderID, goprovider.ModuleCacheProviderID,
			nugetprovider.ProviderID, nugetprovider.GlobalPackagesProviderID, nugetprovider.TempProviderID, nugetprovider.PluginsCacheProviderID,
			cypressprovider.ProviderID,
		},
		sizeOnlyCaches: cacheSizeOnly(),
	}, nil
}

func (s *AppService) Close() error {
	return s.history.Close()
}

func (s *AppService) Dashboard() core.Dashboard {
	s.windowMu.RLock()
	defer s.windowMu.RUnlock()
	backdrop := s.backdrop
	if backdrop == "" {
		backdrop = "solid"
	}
	return core.Dashboard{
		ApplicationName: "PenguinSpace",
		Stage:           "Ready",
		SafetyMessage:   "Every cleanup asks you first. Danger items are never preselected.",
		Diagnostics:     s.diagnostics,
		Backdrop:        backdrop,
	}
}

func (s *AppService) RunFixtureScenario() (core.Scenario, error) {
	return s.orchestrator.RunFixtureScenario(context.Background())
}

func (s *AppService) RecentHistory() ([]core.HistoryRecord, error) {
	return s.history.List(context.Background(), 20)
}

func (s *AppService) Settings() core.AppSettings {
	s.settingsMu.RLock()
	result := s.currentSettings
	result.ProjectExclusions = append([]string{}, result.ProjectExclusions...)
	s.settingsMu.RUnlock()
	if app := application.Get(); app != nil {
		if status, err := app.Autostart.Status(); err == nil {
			result.StartAtLogin = status.Enabled
		}
	}
	return result
}

func (s *AppService) SaveSettings(value core.AppSettings) (core.AppSettings, error) {
	if value.WorkspaceRoot != "" {
		root, err := common.ValidateWorkspaceRoot(value.WorkspaceRoot)
		if err != nil {
			return core.AppSettings{}, err
		}
		value.WorkspaceRoot = root
	}
	normalized, err := appsettings.Normalize(value)
	if err != nil {
		return core.AppSettings{}, err
	}
	s.settingsMu.RLock()
	previous := s.currentSettings
	s.settingsMu.RUnlock()
	if err := applyAutostart(normalized); err != nil {
		return core.AppSettings{}, err
	}
	normalized, err = s.settings.Save(normalized)
	if err != nil {
		_ = applyAutostart(previous)
		return core.AppSettings{}, err
	}

	s.settingsMu.Lock()
	s.currentSettings = normalized
	s.currentSettings.ProjectExclusions = append([]string{}, normalized.ProjectExclusions...)
	s.settingsMu.Unlock()
	s.providerMu.Lock()
	s.workspaceRoot = normalized.WorkspaceRoot
	clear(s.providerPlans)
	s.providerMu.Unlock()
	if normalized.Theme != previous.Theme {
		s.windowMu.RLock()
		applyTheme := s.applyTheme
		s.windowMu.RUnlock()
		if applyTheme != nil {
			applyTheme(normalized.Theme)
		}
	}
	return normalized, nil
}

func (s *AppService) backgroundModeEnabled() bool {
	s.settingsMu.RLock()
	defer s.settingsMu.RUnlock()
	return s.currentSettings.KeepRunningInBackground
}

func applyAutostart(value core.AppSettings) error {
	app := application.Get()
	if app == nil {
		if value.StartAtLogin {
			return errors.New("application lifecycle is not ready to configure start at login")
		}
		return nil
	}
	if !value.StartAtLogin {
		if err := app.Autostart.Disable(); err != nil {
			return fmt.Errorf("disable start at login: %w", err)
		}
		return nil
	}
	arguments := []string(nil)
	if value.KeepRunningInBackground {
		arguments = []string{"--background"}
	}
	if err := app.Autostart.EnableWithOptions(application.AutostartOptions{Identifier: "PenguinSpace", Arguments: arguments}); err != nil {
		return fmt.Errorf("enable start at login: %w", err)
	}
	return nil
}

func (s *AppService) InspectDockerAwareness() core.DockerAwareness {
	s.dockerMu.Lock()
	defer s.dockerMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return s.dockerInspector.Inspect(ctx)
}

func (s *AppService) SetWorkspaceRoot(path string) (core.WorkspaceRoot, error) {
	root, err := common.ValidateWorkspaceRoot(path)
	if err != nil {
		return core.WorkspaceRoot{}, err
	}
	s.settingsMu.RLock()
	updated := s.currentSettings
	updated.WorkspaceRoot = root
	updated.ProjectExclusions = append([]string(nil), updated.ProjectExclusions...)
	s.settingsMu.RUnlock()
	normalized, err := s.settings.Save(updated)
	if err != nil {
		return core.WorkspaceRoot{}, err
	}
	s.settingsMu.Lock()
	s.currentSettings = normalized
	s.settingsMu.Unlock()
	s.providerMu.Lock()
	s.workspaceRoot = root
	clear(s.providerPlans)
	s.providerMu.Unlock()
	return core.WorkspaceRoot{Path: root}, nil
}

// DiscoverProjectStorage performs one bounded, read-only M4.1 discovery pass below the
// approved workspace root. It measures no bytes, issues no plan, and removes nothing.
func (s *AppService) DiscoverProjectStorage() (core.ProjectDiscovery, error) {
	s.providerMu.Lock()
	root := s.workspaceRoot
	s.providerMu.Unlock()
	if root == "" {
		return core.ProjectDiscovery{}, errors.New("approve a workspace root before discovering project storage")
	}

	s.projectMu.Lock()
	defer s.projectMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return s.projectInspect.Discover(ctx, root), nil
}

// MeasureProjectStorage measures the claimed generated directories of one discovered
// project as exact logical bytes. The project and its artifacts are re-derived from a
// fresh discovery pass, exclusions are validated against the approved root, and no
// path is created, modified, or removed. Only one measurement runs at a time; a
// caller may call CancelProjectMeasurement while this call is in flight rather than
// waiting for the fixed context timeout.
func (s *AppService) MeasureProjectStorage(projectPath string, exclusions []string) (core.ProjectMeasurement, error) {
	s.providerMu.Lock()
	root := s.workspaceRoot
	s.providerMu.Unlock()
	if root == "" {
		return core.ProjectMeasurement{}, errors.New("approve a workspace root before measuring project storage")
	}

	// projectMu is held for the whole measurement, exactly as for discovery, so only
	// one project-storage pass runs at a time. The cancel signal is tracked under a
	// separate mutex so CancelProjectMeasurement can reach it without waiting for
	// this call to return.
	s.projectMu.Lock()
	defer s.projectMu.Unlock()

	cancel := &projectinventory.CancelSignal{}
	s.projectCancelMu.Lock()
	s.projectCancel = cancel
	s.projectCancelMu.Unlock()
	defer func() {
		s.projectCancelMu.Lock()
		s.projectCancel = nil
		s.projectCancelMu.Unlock()
	}()

	ctx, timeoutCancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer timeoutCancel()
	return s.projectInspect.MeasureProject(ctx, root, projectPath, exclusions, cancel)
}

// CancelProjectMeasurement requests a prompt stop of the currently running project
// measurement, if any. It does not error when no measurement is in progress, since a
// late cancel request racing a just-finished measurement is expected and harmless.
func (s *AppService) CancelProjectMeasurement() bool {
	s.projectCancelMu.Lock()
	defer s.projectCancelMu.Unlock()
	if s.projectCancel == nil {
		return false
	}
	s.projectCancel.Cancel()
	return true
}

func (s *AppService) DiscoverDeveloperProviders() []core.ProviderAvailability {
	s.providerMu.Lock()
	defer s.providerMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	availability := make([]core.ProviderAvailability, 0, len(s.providerOrder))
	for _, providerID := range s.providerOrder {
		provider := s.providers[providerID]
		result := core.ProviderAvailability{ProviderID: providerID}
		if scoped, ok := provider.(core.WorkspaceScopedProvider); ok {
			result.WorkspaceScoped = true
			if s.workspaceRoot == "" {
				result.Status = core.ProviderWorkspaceRequired
				result.Message = "Choose an approved workspace root to discover project providers."
				availability = append(availability, result)
				continue
			}
			if discoverable, ok := provider.(core.WorkspaceDiscoverableProvider); ok {
				if err := discoverable.WorkspaceApplicable(s.workspaceRoot); err != nil {
					result.Status = core.ProviderNotApplicable
					result.Message = err.Error()
					availability = append(availability, result)
					continue
				}
			}
			if err := scoped.SetWorkspaceRoot(s.workspaceRoot); err != nil {
				result.Status = core.ProviderUnavailable
				result.Message = fmt.Sprintf("Could not configure the approved workspace: %v", err)
				availability = append(availability, result)
				continue
			}
		}

		detection, err := provider.Detect(ctx)
		if err != nil {
			result.Status = core.ProviderUnavailable
			result.Message = fmt.Sprintf("Could not check provider availability: %v", err)
			availability = append(availability, result)
			continue
		}
		result.Detection = detection
		result.Message = detection.Message
		switch {
		case detection.NeedsConfiguration:
			result.Status = core.ProviderNeedsConfiguration
		case detection.Detected && detection.Supported:
			result.Status = core.ProviderAvailable
		default:
			result.Status = core.ProviderUnavailable
		}
		availability = append(availability, result)
	}
	return availability
}

func (s *AppService) InspectDeveloperProvider(providerID string) (core.ProviderInspection, error) {
	provider, err := s.provider(providerID)
	if err != nil {
		return core.ProviderInspection{}, err
	}

	s.providerMu.Lock()
	defer s.providerMu.Unlock()
	workspaceRoot, err := s.configureWorkspaceLocked(provider)
	if err != nil {
		return core.ProviderInspection{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	inspection, err := core.InspectProvider(ctx, provider)
	if err != nil {
		return core.ProviderInspection{}, err
	}
	s.providerPlans[providerID] = issuedProviderPlan{plan: inspection.Plan, workspaceRoot: workspaceRoot}
	return inspection, nil
}

func (s *AppService) ExecuteDeveloperProvider(providerID string, confirmed bool) (core.ProviderCleanupOutcome, error) {
	if !confirmed {
		return core.ProviderCleanupOutcome{}, errors.New("provider cleanup requires explicit confirmation")
	}
	provider, err := s.provider(providerID)
	if err != nil {
		return core.ProviderCleanupOutcome{}, err
	}
	// Card and batch cleanups never run at the same time (lock order:
	// cleanupMu, cacheMu, providerMu).
	s.cleanupMu.Lock()
	defer s.cleanupMu.Unlock()
	s.cacheMu.Lock()
	if s.cacheReview != nil {
		if _, ok := s.cacheReview.plans[providerID]; ok {
			// Its before-size is stale once this card runs; a new review is needed.
			s.cacheReview = nil
		}
	}
	s.cacheMu.Unlock()
	s.providerMu.Lock()
	issued := s.providerPlans[providerID]
	delete(s.providerPlans, providerID)
	if issued.plan.ID == "" {
		s.providerMu.Unlock()
		return core.ProviderCleanupOutcome{}, errors.New("inspect the provider again before cleanup")
	}
	if issued.workspaceRoot != "" && !common.SamePath(issued.workspaceRoot, s.workspaceRoot) {
		s.providerMu.Unlock()
		return core.ProviderCleanupOutcome{}, errors.New("workspace root changed after review; inspect again before cleanup")
	}
	if _, err := s.configureWorkspaceLocked(provider); err != nil {
		s.providerMu.Unlock()
		return core.ProviderCleanupOutcome{}, err
	}
	s.providerMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if inUse := s.cacheInUse(ctx, providerID); inUse.Blocked {
		return core.ProviderCleanupOutcome{}, fmt.Errorf("cleanup blocked: %s", strings.Join(inUse.Messages, " "))
	}
	execution, err := provider.Execute(ctx, issued.plan, true)
	if err != nil {
		return core.ProviderCleanupOutcome{}, err
	}
	verification, err := provider.Verify(ctx, issued.plan)
	if err != nil {
		return core.ProviderCleanupOutcome{}, err
	}
	if err := s.history.Append(ctx, core.HistoryRecord{
		ID:             fmt.Sprintf("provider-%d", time.Now().UnixNano()),
		ProviderID:     issued.plan.ProviderID,
		PlanID:         issued.plan.ID,
		ReclaimedBytes: verification.ReclaimedActual.Bytes,
		ReclaimedKind:  verification.ReclaimedActual.Kind,
		CreatedAt:      time.Now().UTC(),
	}); err != nil {
		return core.ProviderCleanupOutcome{}, err
	}
	return core.ProviderCleanupOutcome{Execution: execution, Verification: verification}, nil
}

func (s *AppService) configureWorkspaceLocked(provider core.Provider) (string, error) {
	scoped, ok := provider.(core.WorkspaceScopedProvider)
	if !ok {
		return "", nil
	}
	if s.workspaceRoot == "" {
		return "", errors.New("select an approved workspace root before inspecting this provider")
	}
	if err := scoped.SetWorkspaceRoot(s.workspaceRoot); err != nil {
		return "", err
	}
	return s.workspaceRoot, nil
}

func (s *AppService) provider(providerID string) (core.Provider, error) {
	provider, ok := s.providers[providerID]
	if !ok {
		return nil, fmt.Errorf("unknown developer provider %q", providerID)
	}
	return provider, nil
}

func (s *AppService) StartElevationProbe(mode elevation.ProbeMode) (elevation.OperationStatus, error) {
	return s.elevation.StartM1Probe(mode)
}

func (s *AppService) CancelElevationProbe() (elevation.OperationStatus, error) {
	return s.elevation.Cancel()
}

func (s *AppService) ElevationStatus() elevation.OperationStatus {
	return s.elevation.Status()
}
