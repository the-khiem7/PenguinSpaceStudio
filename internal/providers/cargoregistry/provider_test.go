package cargoregistry

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/providertest"
)

func fixture(t *testing.T) (string, *Provider) {
	t.Helper()
	home := filepath.Join(t.TempDir(), ".cargo")
	write(t, filepath.Join(home, "registry", "cache", "index.crates.io-1", "serde.crate"), 4000)
	write(t, filepath.Join(home, "registry", "src", "index.crates.io-1", "serde", "lib.rs"), 6000)
	write(t, filepath.Join(home, "registry", "index", "index.crates.io-1", "config.json"), 300)
	write(t, filepath.Join(home, "git", "db", "x"), 200)
	write(t, filepath.Join(home, "bin", "cargo-x.exe"), 100)
	write(t, filepath.Join(home, "config.toml"), 50)
	runner := &providertest.FakeRunner{Executable: filepath.Join(home, "bin", "cargo.exe"), Responses: map[string]func() (string, error){
		"--version": func() (string, error) { return "cargo 1.100.1 (3acc79c0c 2026-11-05)", nil },
	}}
	return home, NewProvider(runner, func() (string, error) { return home, nil })
}

func TestCargoRegistryRemovesOnlyCacheAndSrc(t *testing.T) {
	home, provider := fixture(t)
	inspection, err := core.InspectProvider(context.Background(), provider)
	if err != nil {
		t.Fatal(err)
	}
	if len(inspection.Plan.Actions) != 2 || inspection.Plan.Actions[0].Observed.Bytes != 4000 || inspection.Plan.Actions[1].Observed.Bytes != 6000 {
		t.Fatalf("unexpected plan %+v", inspection.Plan)
	}
	if _, err := provider.Execute(context.Background(), inspection.Plan, false); err == nil {
		t.Fatal("unconfirmed removal must fail")
	}
	if _, err := provider.Execute(context.Background(), inspection.Plan, true); err != nil {
		t.Fatal(err)
	}
	verification, err := provider.Verify(context.Background(), inspection.Plan)
	if err != nil || verification.ReclaimedActual.Bytes != 10000 {
		t.Fatalf("unexpected verification %+v %v", verification, err)
	}
	for _, gone := range []string{"registry/cache", "registry/src"} {
		if _, err := os.Stat(filepath.Join(home, gone)); !os.IsNotExist(err) {
			t.Fatalf("%s must be removed", gone)
		}
	}
	for _, kept := range []string{"registry/index/index.crates.io-1/config.json", "git/db/x", "bin/cargo-x.exe", "config.toml"} {
		if _, err := os.Stat(filepath.Join(home, kept)); err != nil {
			t.Fatalf("%s must survive", kept)
		}
	}
}

func TestCargoRegistryRefusesChangedHomeAndLinkedTarget(t *testing.T) {
	home, provider := fixture(t)
	inspection, err := core.InspectProvider(context.Background(), provider)
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), ".cargo")
	write(t, filepath.Join(other, "registry", "cache", "x"), 10)
	provider.home = func() (string, error) { return other, nil }
	if _, err := provider.Execute(context.Background(), inspection.Plan, true); err == nil {
		t.Fatal("a changed Cargo home must be refused")
	}
	provider.home = func() (string, error) { return home, nil }

	outside := filepath.Join(t.TempDir(), "outside")
	write(t, filepath.Join(outside, "precious"), 10)
	src := filepath.Join(home, "registry", "src")
	if err := os.RemoveAll(src); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, src); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := provider.Execute(context.Background(), inspection.Plan, true); err == nil {
		t.Fatal("a linked registry/src must be refused")
	}
	if _, err := os.Stat(filepath.Join(outside, "precious")); err != nil {
		t.Fatal("the link target must survive")
	}
	if _, err := os.Stat(filepath.Join(home, "registry", "cache", "index.crates.io-1", "serde.crate")); err != nil {
		t.Fatal("registry/cache must survive when registry/src is refused")
	}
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
