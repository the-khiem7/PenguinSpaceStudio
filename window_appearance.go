package main

import (
	"net/url"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// windowAppearance is how the main window is created: a Windows-drawn title
// bar that follows the theme, and Mica behind a transparent web view when
// Windows supports it, otherwise a solid colour matching the theme.
type windowAppearance struct {
	backgroundType application.BackgroundType
	background     application.RGBA
	windows        application.WindowsWindow
	backdrop       string
}

// The solid fallback colours equal --color-window in frontend/src/tokens.css,
// so the window is the right colour before the web view paints.
func solidWindowColour(dark bool) application.RGBA {
	if dark {
		return application.NewRGB(0x20, 0x20, 0x20)
	}
	return application.NewRGB(0xf3, 0xf3, 0xf3)
}

func resolveDarkTheme(theme core.ThemePreference, systemDark func() bool) bool {
	switch theme {
	case core.ThemeDark:
		return true
	case core.ThemeLight:
		return false
	default:
		return systemDark != nil && systemDark()
	}
}

func windowsTheme(theme core.ThemePreference) application.Theme {
	switch theme {
	case core.ThemeDark:
		return application.Dark
	case core.ThemeLight:
		return application.Light
	default:
		return application.SystemDefault
	}
}

func newWindowAppearance(theme core.ThemePreference, systemDark func() bool, micaSupported bool) windowAppearance {
	appearance := windowAppearance{
		backgroundType: application.BackgroundTypeSolid,
		background:     solidWindowColour(resolveDarkTheme(theme, systemDark)),
		windows:        application.WindowsWindow{Theme: windowsTheme(theme)},
		backdrop:       "solid",
	}
	if micaSupported {
		appearance.backgroundType = application.BackgroundTypeTranslucent
		appearance.windows.BackdropType = application.Mica
		appearance.backdrop = "mica"
	}
	return appearance
}

// windowURL tells index.html the backdrop and a saved forced theme before the
// first paint, so neither waits for the Settings call.
func windowURL(backdrop string, theme core.ThemePreference) string {
	query := url.Values{}
	query.Set("backdrop", backdrop)
	if theme == core.ThemeLight || theme == core.ThemeDark {
		query.Set("theme", string(theme))
	}
	return "/?" + query.Encode()
}
