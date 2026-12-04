package launcher

import (
	"runtime"

	woxcomponent "wox/ui/launcher/component"
	woxui "wox/ui/runtime"
)

// settingsPalette owns the fixed dark colors used by Settings and onboarding
// whenever no launcher palette is available (startup, first run, theme load
// failure). It stays independent of launcher themes so those surfaces render
// even before the theme store is ready.
//
// Callers that render after startup should prefer settingsPaletteFor, which
// follows the applied launcher palette.
func settingsPalette() woxcomponent.ControlTheme {
	return settingsPaletteDark()
}

// settingsPaletteFor picks the Settings palette variant that matches the
// launcher palette currently applied.
//
// Upstream pinned Settings to the dark palette unconditionally, so choosing
// Wox Light still produced a black Settings window. That reads as a bug rather
// than a deliberate choice, because the theme preview beside it renders light.
// The resolved palette already composites the theme's fills, so reusing
// isDark() keeps Settings and the launcher agreeing on one answer.
func settingsPaletteFor(palette uiPalette) woxcomponent.ControlTheme {
	if palette.isDark() {
		return settingsPaletteDark()
	}
	return settingsPaletteLight()
}

// settingsPaletteDark is the historical Settings appearance.
func settingsPaletteDark() woxcomponent.ControlTheme {
	text := woxui.Color{R: 245, G: 245, B: 247, A: 255}
	white := woxui.Color{R: 255, G: 255, B: 255, A: 255}
	background := woxui.Color{R: 22, G: 22, B: 26, A: 191}
	if runtime.GOOS == "linux" {
		// Linux compositors can advertise blur without rendering it reliably.
		// Keep Settings and onboarding opaque even when the protocol is available.
		background.A = 255
	}
	return woxcomponent.ControlTheme{
		Dark: true, Hover: woxui.Color{R: 255, G: 255, B: 255, A: 20}, Disabled: woxui.Color{R: 168, G: 168, B: 179, A: 255}, Link: text, Overlay: background,
		Background:  background,
		Surface:     woxui.Color{R: 22, G: 22, B: 26, A: 88},
		ControlText: text, BodyText: text, ChromeText: woxui.Color{R: 168, G: 168, B: 179, A: 255},
		Text: text, TextSecondary: woxui.Color{R: 168, G: 168, B: 179, A: 255},
		InputBackground: woxui.Color{R: 255, G: 255, B: 255, A: 10}, InputText: text,
		Focus: text, TextSelectionBackground: woxui.Color{R: 255, G: 255, B: 255, A: 61}, TextSelectionText: white,
		SelectionBackground: woxui.Color{R: 255, G: 255, B: 255, A: 32}, SelectionText: white,
		// Active controls need an opaque fill distinct from the translucent row selection.
		Accent: text, AccentText: woxui.Color{R: 22, G: 22, B: 26, A: 255},
		Info:    woxui.Color{R: 64, G: 196, B: 255, A: 255},
		Success: woxui.Color{R: 74, G: 222, B: 128, A: 255},
		Warning: woxui.Color{R: 253, G: 186, B: 116, A: 255},
		Border:  woxui.Color{R: 255, G: 255, B: 255, A: 40}, Error: woxui.Color{R: 232, G: 95, B: 95, A: 255},
	}
}

// settingsPaletteLight keeps the same control roles as the dark palette so every
// widget that reads a role keeps working, with fills inverted for a light window.
func settingsPaletteLight() woxcomponent.ControlTheme {
	text := woxui.Color{R: 32, G: 33, B: 36, A: 255}
	white := woxui.Color{R: 255, G: 255, B: 255, A: 255}
	// Opaque on purpose: Linux compositors cannot be trusted to render blur, and
	// Wayland/COSMIC may ignore the request entirely.
	background := woxui.Color{R: 246, G: 247, B: 249, A: 255}
	return woxcomponent.ControlTheme{
		Dark: false, Hover: woxui.Color{R: 0, G: 0, B: 0, A: 18}, Disabled: woxui.Color{R: 128, G: 130, B: 136, A: 255}, Link: woxui.Color{R: 26, G: 87, B: 168, A: 255}, Overlay: background,
		Background:  background,
		Surface:     woxui.Color{R: 0, G: 0, B: 0, A: 10},
		ControlText: text, BodyText: text, ChromeText: woxui.Color{R: 106, G: 108, B: 114, A: 255},
		Text: text, TextSecondary: woxui.Color{R: 106, G: 108, B: 114, A: 255},
		// Inputs read as recessed wells: slightly darker than the window fill.
		InputBackground: woxui.Color{R: 0, G: 0, B: 0, A: 14}, InputText: text,
		Focus: text, TextSelectionBackground: woxui.Color{R: 26, G: 87, B: 168, A: 61}, TextSelectionText: text,
		SelectionBackground: woxui.Color{R: 0, G: 0, B: 0, A: 26}, SelectionText: text,
		// Accent is an opaque fill carrying AccentText, so both stay saturated.
		Accent: woxui.Color{R: 32, G: 33, B: 36, A: 255}, AccentText: white,
		Info:    woxui.Color{R: 21, G: 109, B: 194, A: 255},
		Success: woxui.Color{R: 24, G: 128, B: 56, A: 255},
		Warning: woxui.Color{R: 166, G: 91, B: 0, A: 255},
		Border:  woxui.Color{R: 0, G: 0, B: 0, A: 34}, Error: woxui.Color{R: 190, G: 40, B: 40, A: 255},
	}
}
