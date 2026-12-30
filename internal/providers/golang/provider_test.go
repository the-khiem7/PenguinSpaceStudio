package golang

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/providertest"
)

func TestGoCachesUseGoCleanAndExactRoots(t *testing.T) {
	base := t.TempDir()
	build := filepath.Join(base, "go-build")
	mod := filepath.Join(base, "mod")
	write(t, filepath.Join(build, "aa", "x-d"), 3000)
	write(t, filepath.Join(mod, "cache", "download", "m.zip"), 7000)
	write(t, filepath.Join(base, "sentinel"), 10)
	runner := &providertest.FakeRunner{Executable: filepath.Join(base, "go.exe"), Responses: map[string]func() (string, error){
		"version":        func() (string, error) { return "go version go1.26.1 windows/amd64", nil },
		"env GOCACHE":    func() (string, error) { return build + "\n", nil },
		"env GOMODCACHE": func() (string, error) { return mod + "\n", nil },
		"clean -cache":   func() (string, error) { return "", os.RemoveAll(filepath.Join(build, "aa")) },
		"clean -modcache": func() (string, error) {
			return "", os.RemoveAll(mod)
		},
	}}
	for _, tc := range []struct {
		provider core.Provider
		bytes    uint64
		risk     core.RiskLevel
		clean    string
	}{
		{NewBuildCacheProvider(runner), 3000, core.RiskSafe, "clean -cache"},
		{NewModuleCacheProvider(runner), 7000, core.RiskReview, "clean -modcache"},
	} {
		inspection, err := core.InspectProvider(context.Background(), tc.provider)
		if err != nil {
			t.Fatal(err)
		}
		action := inspection.Plan.Actions[0]
		if action.Observed.Bytes != tc.bytes || action.Risk != tc.risk {
			t.Fatalf("unexpected action %+v", action)
		}
		if _, err := tc.provider.Execute(context.Background(), inspection.Plan, true); err != nil {
			t.Fatal(err)
		}
		verification, err := tc.provider.Verify(context.Background(), inspection.Plan)
		if err != nil {
			t.Fatal(err)
		}
		if verification.ReclaimedActual.Bytes != tc.bytes {
			t.Fatalf("expected %d freed, got %+v", tc.bytes, verification)
		}
		if !contains(runner.Calls, tc.clean) {
			t.Fatalf("expected %q in %v", tc.clean, runner.Calls)
		}
	}
	if _, err := os.Stat(filepath.Join(base, "sentinel")); err != nil {
		t.Fatal("sentinel must survive")
	}
}

func TestGoOffCacheIsRejected(t *testing.T) {
	runner := &providertest.FakeRunner{Executable: "go.exe", Responses: map[string]func() (string, error){
		"version":     func() (string, error) { return "go version go1.26.1 windows/amd64", nil },
		"env GOCACHE": func() (string, error) { return "off\n", nil },
	}}
	if _, err := core.InspectProvider(context.Background(), NewBuildCacheProvider(runner)); err == nil {
		t.Fatal("GOCACHE=off must not produce a plan")
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func write(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}
