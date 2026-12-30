package pip

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/providertest"
)

func TestPipPurgeLifecycleKeepsOutsideSentinel(t *testing.T) {
	base := t.TempDir()
	cache := filepath.Join(base, "pip-cache")
	sentinel := filepath.Join(base, "sentinel.txt")
	mustWrite(t, filepath.Join(cache, "wheels", "a.whl"), 4096)
	mustWrite(t, filepath.Join(cache, "http-v2", "b"), 1024)
	mustWrite(t, sentinel, 2048)
	runner := &providertest.FakeRunner{Executable: filepath.Join(base, "pip.exe"), Responses: map[string]func() (string, error){
		"--version": func() (string, error) {
			return "pip 26.0.1 from C:\\Python\\Lib\\site-packages\\pip (python 3.13)", nil
		},
		"cache dir --disable-pip-version-check --no-input": func() (string, error) { return cache + "\n", nil },
		"cache purge --disable-pip-version-check --no-input": func() (string, error) {
			_ = os.RemoveAll(filepath.Join(cache, "wheels"))
			_ = os.RemoveAll(filepath.Join(cache, "http-v2"))
			return "Files removed: 2", nil
		},
	}}
	provider := NewProvider(runner)
	inspection, err := core.InspectProvider(context.Background(), provider)
	if err != nil {
		t.Fatal(err)
	}
	if !inspection.Detection.Supported || inspection.Detection.Version != "26.0.1" {
		t.Fatalf("unexpected detection %+v", inspection.Detection)
	}
	action := inspection.Plan.Actions[0]
	if action.Observed.Bytes != 5120 || action.Estimated.Kind != core.MeasurementUnavailable || action.Risk != core.RiskSafe {
		t.Fatalf("unexpected action %+v", action)
	}
	if _, err := provider.Execute(context.Background(), inspection.Plan, false); err == nil {
		t.Fatal("unconfirmed purge must fail")
	}
	if _, err := provider.Execute(context.Background(), inspection.Plan, true); err != nil {
		t.Fatal(err)
	}
	verification, err := provider.Verify(context.Background(), inspection.Plan)
	if err != nil {
		t.Fatal(err)
	}
	if verification.ReclaimedActual.Bytes != 5120 {
		t.Fatalf("expected 5120 freed, got %+v", verification)
	}
	if info, err := os.Stat(sentinel); err != nil || info.Size() != 2048 {
		t.Fatal("sentinel outside the cache must survive")
	}
}

func TestPipOldVersionUnsupported(t *testing.T) {
	runner := &providertest.FakeRunner{Executable: "pip.exe", Responses: map[string]func() (string, error){
		"--version": func() (string, error) { return "pip 22.3 from x (python 3.10)", nil },
	}}
	inspection, err := core.InspectProvider(context.Background(), NewProvider(runner))
	if err != nil {
		t.Fatal(err)
	}
	if inspection.Detection.Supported || inspection.Plan.ID != "" {
		t.Fatalf("pip 22 must be unsupported: %+v", inspection)
	}
}

func mustWrite(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}
