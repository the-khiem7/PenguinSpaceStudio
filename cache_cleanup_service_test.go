package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/history"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/processguard"
	uvprovider "github.com/the-khiem7/PenguinSpaceStudio/internal/providers/uv"
)

type mutableLister struct{ names []string }

func (m *mutableLister) ProcessNames(context.Context) ([]string, error) { return m.names, nil }

type fakeCacheProvider struct {
	id        string
	risk      core.RiskLevel
	estimated core.MeasurementKind
	before    uint64
	after     uint64
	executed  int
	failWith  error
	location  string
}

func (p *fakeCacheProvider) ID() string             { return p.id }
func (p *fakeCacheProvider) ExecutionEnabled() bool { return true }
func (p *fakeCacheProvider) Detect(context.Context) (core.ProviderDetection, error) {
	return core.ProviderDetection{ProviderID: p.id, Detected: true, Supported: true, Version: "1.0.0"}, nil
}
func (p *fakeCacheProvider) Scan(context.Context, core.ProviderDetection) (core.ScanResult, error) {
	return core.ScanResult{ProviderID: p.id, Items: []core.StorageItem{{ID: p.id + "-item", Risk: p.risk, Measured: core.Measurement{Bytes: p.before, Kind: core.MeasurementMeasuredLogical}, Location: p.location}}}, nil
}
func (p *fakeCacheProvider) Plan(scan core.ScanResult) (core.CleanupPlan, error) {
	estimated := core.Measurement{Kind: p.estimated}
	if p.estimated == core.MeasurementEstimatedLogical {
		estimated.Bytes = p.before
	}
	return core.CleanupPlan{ID: p.id + "-plan", ProviderID: p.id, Actions: []core.CleanupAction{{ID: p.id + "-action", Location: p.location, Risk: p.risk, RecoveryCost: core.RecoveryDownload, Observed: scan.Items[0].Measured, Estimated: estimated}}}, nil
}
func (p *fakeCacheProvider) Execute(context.Context, core.CleanupPlan, bool) (core.ExecutionResult, error) {
	p.executed++
	if p.failWith != nil {
		return core.ExecutionResult{}, p.failWith
	}
	return core.ExecutionResult{Executed: true, Message: "done"}, nil
}
func (p *fakeCacheProvider) Verify(context.Context, core.CleanupPlan) (core.VerificationResult, error) {
	return core.VerificationResult{MeasuredAfter: core.Measurement{Bytes: p.after, Kind: core.MeasurementMeasuredLogical}, ReclaimedActual: core.Measurement{Bytes: p.before - p.after, Kind: core.MeasurementMeasuredLogical}}, nil
}

func newCacheTestService(t *testing.T, processes processguard.Lister, providers ...*fakeCacheProvider) *AppService {
	t.Helper()
	store, err := history.Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	service := &AppService{history: store, providers: map[string]core.Provider{}, processes: processes, providerPlans: map[string]issuedProviderPlan{}}
	for _, provider := range providers {
		service.providers[provider.id] = provider
		service.cacheOrder = append(service.cacheOrder, provider.id)
	}
	return service
}

func TestCacheBatchRunsSelectedItemsAndSkipsInUse(t *testing.T) {
	location := filepath.Join(t.TempDir(), "cache")
	npm := &fakeCacheProvider{id: "npm.global-cache", risk: core.RiskReview, estimated: core.MeasurementEstimatedLogical, before: 1000, after: 100, location: location}
	uv := &fakeCacheProvider{id: uvprovider.ProviderID, risk: core.RiskSafe, estimated: core.MeasurementUnavailable, before: 5000, after: 0, location: location}
	failing := &fakeCacheProvider{id: "pip.cache", risk: core.RiskSafe, estimated: core.MeasurementEstimatedLogical, before: 300, after: 300, location: location, failWith: errors.New("boom")}
	processes := &mutableLister{}
	service := newCacheTestService(t, processes, npm, uv, failing)

	review, err := service.ReviewCacheCleanup()
	if err != nil {
		t.Fatal(err)
	}
	if review.KnownEstimate.Bytes != 1300 || review.UnknownEstimateCount != 1 {
		t.Fatalf("total must sum known estimates only: %+v", review)
	}
	var uvCandidate core.CacheCandidate
	for _, candidate := range review.Candidates {
		if candidate.ProviderID == uv.id {
			uvCandidate = candidate
		}
	}
	if uvCandidate.InUse.Blocked {
		t.Fatalf("uv is not in use at review: %+v", uvCandidate.InUse)
	}
	// uvx starts between review and run: the item must be skipped, not forced.
	processes.names = []string{"uvx.exe"}

	if _, err := service.ExecuteCacheCleanup(review.ID, []string{npm.id}, false, false); err == nil {
		t.Fatal("unconfirmed batch must fail")
	}
	outcome, err := service.ExecuteCacheCleanup(review.ID, []string{npm.id, uv.id, failing.id}, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if outcome.Succeeded != 1 || outcome.Skipped != 1 || outcome.Failed != 1 || outcome.TotalFreed.Bytes != 900 {
		t.Fatalf("unexpected outcome %+v", outcome)
	}
	if uv.executed != 0 {
		t.Fatal("a blocked item must never run")
	}
	if !outcome.Items[0].HistoryRecorded || outcome.Items[0].Freed.Bytes != 900 {
		t.Fatalf("unexpected first item %+v", outcome.Items[0])
	}
	if _, err := service.ExecuteCacheCleanup(review.ID, []string{npm.id}, true, false); err == nil || !strings.Contains(err.Error(), "no longer current") {
		t.Fatalf("a review must be consumed, got %v", err)
	}
	records, err := service.history.List(context.Background(), 10)
	if err != nil || len(records) != 1 {
		t.Fatalf("expected one history row, got %d %v", len(records), err)
	}
}

func TestCacheBatchRejectsUnknownStaleAndUnconfirmedDanger(t *testing.T) {
	location := filepath.Join(t.TempDir(), "cache")
	danger := &fakeCacheProvider{id: "danger.cache", risk: core.RiskDanger, estimated: core.MeasurementEstimatedLogical, before: 10, location: location}
	safe := &fakeCacheProvider{id: "safe.cache", risk: core.RiskSafe, estimated: core.MeasurementEstimatedLogical, before: 10, location: location}
	service := newCacheTestService(t, processguard.StaticLister{}, danger, safe)
	review, err := service.ReviewCacheCleanup()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ExecuteCacheCleanup("other-review", []string{safe.id}, true, false); err == nil {
		t.Fatal("a stale review ID must fail")
	}
	if _, err := service.ExecuteCacheCleanup(review.ID, []string{"made.up"}, true, false); err == nil {
		t.Fatal("an ID outside the review must fail")
	}
	if _, err := service.ExecuteCacheCleanup(review.ID, []string{danger.id}, true, false); err == nil {
		t.Fatal("Danger without its own confirmation must fail")
	}
	if danger.executed != 0 || safe.executed != 0 {
		t.Fatal("nothing may run after a rejected selection")
	}
	time.Sleep(time.Millisecond)
	outcome, err := service.ExecuteCacheCleanup(review.ID, []string{danger.id, safe.id}, true, true)
	if err != nil || outcome.Succeeded != 2 {
		t.Fatalf("confirmed Danger must run: %+v %v", outcome, err)
	}
}

func TestCacheBatchRejectsItemBlockedAtReview(t *testing.T) {
	uv := &fakeCacheProvider{id: uvprovider.ProviderID, risk: core.RiskSafe, estimated: core.MeasurementUnavailable, before: 10, location: filepath.Join(t.TempDir(), "uv")}
	service := newCacheTestService(t, processguard.StaticLister{"uvx.exe"}, uv)
	review, err := service.ReviewCacheCleanup()
	if err != nil {
		t.Fatal(err)
	}
	if !review.Candidates[0].InUse.Blocked {
		t.Fatal("uv must be blocked while uvx runs")
	}
	if _, err := service.ExecuteCacheCleanup(review.ID, []string{uv.id}, true, false); err == nil {
		t.Fatal("an item blocked at review must not be selectable")
	}
	if uv.executed != 0 {
		t.Fatal("nothing may run")
	}
}

func TestCacheBatchCountsBytesFreedBeforeAFailure(t *testing.T) {
	partial := &fakeCacheProvider{id: "cargo.registry", risk: core.RiskReview, estimated: core.MeasurementEstimatedLogical, before: 1000, after: 400, location: filepath.Join(t.TempDir(), "c"), failWith: errors.New("src refused")}
	service := newCacheTestService(t, processguard.StaticLister{}, partial)
	review, err := service.ReviewCacheCleanup()
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := service.ExecuteCacheCleanup(review.ID, []string{partial.id}, true, false)
	if err != nil {
		t.Fatal(err)
	}
	item := outcome.Items[0]
	if item.Status != core.CacheItemFailed || item.Freed.Bytes != 600 || !item.HistoryRecorded || outcome.TotalFreed.Bytes != 600 {
		t.Fatalf("bytes freed before a failure must be reported and recorded: %+v %+v", item, outcome)
	}
}

func TestCardCleanupInvalidatesBatchReviewAndBatchInvalidatesCardPlan(t *testing.T) {
	npm := &fakeCacheProvider{id: "npm.global-cache", risk: core.RiskReview, estimated: core.MeasurementEstimatedLogical, before: 1000, after: 0, location: filepath.Join(t.TempDir(), "n")}
	service := newCacheTestService(t, processguard.StaticLister{}, npm)
	if _, err := service.InspectDeveloperProvider(npm.id); err != nil {
		t.Fatal(err)
	}
	review, err := service.ReviewCacheCleanup()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ExecuteCacheCleanup(review.ID, []string{npm.id}, true, false); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ExecuteDeveloperProvider(npm.id, true); err == nil {
		t.Fatal("the card plan must be invalidated by the batch run")
	}

	if _, err := service.InspectDeveloperProvider(npm.id); err != nil {
		t.Fatal(err)
	}
	review, err = service.ReviewCacheCleanup()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ExecuteDeveloperProvider(npm.id, true); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ExecuteCacheCleanup(review.ID, []string{npm.id}, true, false); err == nil {
		t.Fatal("the batch review must be invalidated by the card run")
	}
}
