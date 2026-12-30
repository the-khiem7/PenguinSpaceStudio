package sccache

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/processguard"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/providertest"
)

type env struct{ cargoHome, local, sccacheDir string }

func (e env) build() Environment {
	return Environment{
		Getenv: func(name string) string {
			if name == "SCCACHE_DIR" {
				return e.sccacheDir
			}
			return ""
		},
		CargoHome:    func() (string, error) { return e.cargoHome, nil },
		LocalAppData: func() (string, error) { return e.local, nil },
	}
}

func layout(t *testing.T, root string) {
	t.Helper()
	write(t, filepath.Join(root, "0", "a", "obj"), 3000)
	write(t, filepath.Join(root, "f", "b", "obj"), 2000)
	write(t, filepath.Join(root, "preprocessor", "p"), 500)
	write(t, filepath.Join(root, "CACHEDIR.TAG"), 43)
}

func TestSccacheStopsServerAndEmptiesKnownLayout(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "sccache")
	layout(t, root)
	cargoHome := filepath.Join(base, ".cargo")
	write(t, filepath.Join(cargoHome, "config.toml"), 0)
	escaped := strings.ReplaceAll(root, `\`, `\\`)
	if err := os.WriteFile(filepath.Join(cargoHome, "config.toml"), []byte("[build]\nrustc-wrapper = \"sccache\"\n\n[env]\nSCCACHE_CACHE_SIZE = \"5G\"\nSCCACHE_DIR = \""+escaped+"\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stopped := false
	runner := &providertest.FakeRunner{Executable: filepath.Join(base, "sccache.exe"), Responses: map[string]func() (string, error){
		"--version": func() (string, error) { return "sccache 0.21.0", nil },
		"--show-stats --stats-format json": func() (string, error) {
			return `{"cache_location":"Local disk: \"` + strings.ReplaceAll(escaped, `\`, `\\`) + `\"","cache_size":5543}`, nil
		},
		"--stop-server": func() (string, error) { stopped = true; return "Stopping sccache server...", nil },
	}}
	provider := NewProvider(runner, processguard.StaticLister{"sccache.exe", "explorer.exe"}, env{cargoHome: cargoHome, local: base}.build())
	inspection, err := core.InspectProvider(context.Background(), provider)
	if err != nil {
		t.Fatal(err)
	}
	action := inspection.Plan.Actions[0]
	if !samePath(action.Location, root) || action.Observed.Bytes != 5543 || action.Risk != core.RiskReview {
		t.Fatalf("unexpected action %+v", action)
	}
	if _, err := provider.Execute(context.Background(), inspection.Plan, true); err != nil {
		t.Fatal(err)
	}
	if !stopped {
		t.Fatal("the running server must be stopped with --stop-server")
	}
	verification, err := provider.Verify(context.Background(), inspection.Plan)
	if err != nil || verification.ReclaimedActual.Bytes != 5500 {
		t.Fatalf("unexpected verification %+v %v", verification, err)
	}
	if _, err := os.Stat(filepath.Join(root, "CACHEDIR.TAG")); err != nil {
		t.Fatal("CACHEDIR.TAG must stay")
	}
	if _, err := os.Stat(root); err != nil {
		t.Fatal("the cache folder itself must stay")
	}
}

func TestSccacheRefusesUnknownEntriesAndMismatchedServer(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "cache")
	layout(t, root)
	write(t, filepath.Join(root, "my-notes.txt"), 10)
	runner := &providertest.FakeRunner{Executable: filepath.Join(base, "sccache.exe"), Responses: map[string]func() (string, error){
		"--version": func() (string, error) { return "sccache 0.21.0", nil },
		"--show-stats --stats-format json": func() (string, error) {
			return `{"cache_location":"Local disk: \"D:\\\\elsewhere\""}`, nil
		},
	}}
	stoppedServer := NewProvider(runner, processguard.StaticLister{}, env{sccacheDir: root, local: base}.build())
	if _, err := core.InspectProvider(context.Background(), stoppedServer); err == nil || !strings.Contains(err.Error(), "my-notes.txt") {
		t.Fatalf("unknown entry must be refused, got %v", err)
	}
	if err := os.Remove(filepath.Join(root, "my-notes.txt")); err != nil {
		t.Fatal(err)
	}
	runningServer := NewProvider(runner, processguard.StaticLister{"sccache.exe"}, env{sccacheDir: root, local: base}.build())
	if _, err := core.InspectProvider(context.Background(), runningServer); err == nil || !strings.Contains(err.Error(), "running sccache server uses") {
		t.Fatalf("a server on another folder must be refused, got %v", err)
	}
	for _, call := range runner.Calls {
		if call == "--stop-server" {
			t.Fatal("nothing may be stopped during inspection")
		}
	}
}

func TestSccacheDefaultFolderWhenNothingConfigured(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Mozilla", "sccache", "cache")
	layout(t, root)
	runner := &providertest.FakeRunner{Executable: filepath.Join(base, "sccache.exe"), Responses: map[string]func() (string, error){
		"--version": func() (string, error) { return "sccache 0.21.0", nil },
	}}
	provider := NewProvider(runner, processguard.StaticLister{}, env{cargoHome: filepath.Join(base, "none"), local: base}.build())
	inspection, err := core.InspectProvider(context.Background(), provider)
	if err != nil {
		t.Fatal(err)
	}
	if !samePath(inspection.Plan.Actions[0].Location, root) {
		t.Fatalf("expected default folder, got %s", inspection.Plan.Actions[0].Location)
	}
}

func samePath(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }

func write(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}
