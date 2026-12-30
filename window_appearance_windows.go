//go:build windows

package main

import (
	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// Mica needs Windows 11 22H2 (build 22621), the first build with
// DWMWA_SYSTEMBACKDROP_TYPE, which Wails checks the same way. High contrast
// keeps the solid window so Windows' own colours are not drawn over Mica.
func platformWindowAppearance(theme core.ThemePreference) windowAppearance {
	mica := w32.SupportsBackdropTypes() && !w32.IsCurrentlyHighContrastMode()
	return newWindowAppearance(theme, w32.IsCurrentlyDarkMode, mica)
}

// nativeThemeApplier returns the hook SaveSettings calls after a theme change,
// so the Windows-drawn title bar and the solid window colour follow it at once.
func nativeThemeApplier(window *application.WebviewWindow, appearance windowAppearance) func(core.ThemePreference) {
	return func(theme core.ThemePreference) {
		dark := resolveDarkTheme(theme, w32.IsCurrentlyDarkMode)
		if appearance.backgroundType == application.BackgroundTypeSolid {
			window.SetBackgroundColour(solidWindowColour(dark))
		}
		application.InvokeAsync(func() {
			hwnd := uintptr(window.NativeWindow())
			if hwnd != 0 && !w32.IsCurrentlyHighContrastMode() {
				w32.SetTheme(hwnd, dark)
			}
		})
	}
}
