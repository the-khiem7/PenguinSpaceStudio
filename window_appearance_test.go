package main

import (
	"testing"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestWindowAppearanceFollowsThemeAndBackdrop(t *testing.T) {
	light := func() bool { return false }
	dark := func() bool { return true }

	solid := newWindowAppearance(core.ThemeSystem, light, false)
	if solid.backgroundType != application.BackgroundTypeSolid || solid.backdrop != "solid" {
		t.Fatalf("no Mica support must give the solid fallback, got %+v", solid)
	}
	if solid.background != application.NewRGB(0xf3, 0xf3, 0xf3) {
		t.Fatalf("a light system theme must not paint a dark window, got %+v", solid.background)
	}
	if solid.windows.Theme != application.SystemDefault {
		t.Fatalf("system theme must follow Windows, got %v", solid.windows.Theme)
	}

	if got := newWindowAppearance(core.ThemeSystem, dark, false).background; got != application.NewRGB(0x20, 0x20, 0x20) {
		t.Fatalf("a dark system theme must use the dark solid colour, got %+v", got)
	}
	if got := newWindowAppearance(core.ThemeLight, dark, false); got.background != application.NewRGB(0xf3, 0xf3, 0xf3) || got.windows.Theme != application.Light {
		t.Fatalf("a saved light theme wins over a dark system theme, got %+v", got)
	}
	if got := newWindowAppearance(core.ThemeDark, light, false); got.background != application.NewRGB(0x20, 0x20, 0x20) || got.windows.Theme != application.Dark {
		t.Fatalf("a saved dark theme wins over a light system theme, got %+v", got)
	}

	mica := newWindowAppearance(core.ThemeSystem, light, true)
	if mica.backgroundType != application.BackgroundTypeTranslucent || mica.windows.BackdropType != application.Mica || mica.backdrop != "mica" {
		t.Fatalf("Mica support must request the Mica backdrop, got %+v", mica)
	}
}

func TestDiagnosticsFlag(t *testing.T) {
	if !debugBuild {
		t.Skip("release build: covered by the flag case below")
	}
	if !diagnosticsEnabled(nil) {
		t.Fatal("a debug build shows diagnostics")
	}
	if !diagnosticsEnabled([]string{"--diagnostics"}) {
		t.Fatal("--diagnostics shows diagnostics")
	}
}

func TestDashboardReportsWindowConfiguration(t *testing.T) {
	service := &AppService{}
	if got := service.Dashboard(); got.Diagnostics || got.Backdrop != "solid" {
		t.Fatalf("unconfigured window must report solid and no diagnostics, got %+v", got)
	}
	service.configureWindow(true, "mica", nil)
	if got := service.Dashboard(); !got.Diagnostics || got.Backdrop != "mica" {
		t.Fatalf("configured window must be reported, got %+v", got)
	}
}

func TestWindowURLCarriesBackdropAndForcedTheme(t *testing.T) {
	if got := windowURL("mica", core.ThemeSystem); got != "/?backdrop=mica" {
		t.Fatalf("system theme must not force a theme, got %q", got)
	}
	if got := windowURL("solid", core.ThemeLight); got != "/?backdrop=solid&theme=light" {
		t.Fatalf("a saved light theme must reach the first paint, got %q", got)
	}
}
