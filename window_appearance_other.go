//go:build !windows

package main

import (
	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func platformWindowAppearance(theme core.ThemePreference) windowAppearance {
	return newWindowAppearance(theme, nil, false)
}

func nativeThemeApplier(window *application.WebviewWindow, _ windowAppearance) func(core.ThemePreference) {
	return func(theme core.ThemePreference) {
		window.SetBackgroundColour(solidWindowColour(resolveDarkTheme(theme, nil)))
	}
}
