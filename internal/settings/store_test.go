package settings

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
)

func TestStoreDefaultsAndRoundTrip(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "nested", "settings.json"))
	defaults, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if defaults.Theme != core.ThemeSystem || defaults.ProjectExclusions == nil {
		t.Fatalf("unexpected defaults: %#v", defaults)
	}

	want := core.AppSettings{
		Theme:             core.ThemeLight,
		WorkspaceRoot:     `C:\work`,
		ProjectExclusions: []string{" node_modules ", "NODE_MODULES", "dist"},
		ReducedMotion:     true,
	}
	saved, err := store.Save(want)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved.ProjectExclusions, []string{"node_modules", "dist"}) {
		t.Fatalf("unexpected normalized exclusions: %#v", saved.ProjectExclusions)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, saved) {
		t.Fatalf("round trip mismatch:\n got %#v\nwant %#v", got, saved)
	}
}

func TestStoreRejectsUnknownThemeWithoutReplacingCurrentSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := NewStore(path)
	want, err := store.Save(core.AppSettings{Theme: core.ThemeDark})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save(core.AppSettings{Theme: "neon"}); err == nil {
		t.Fatal("expected unsupported theme to fail")
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("failed save replaced current settings: got %#v want %#v", got, want)
	}
}
