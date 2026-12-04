package launcher

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"runtime"
	"testing"
	woxcomponent "wox/ui/launcher/component"
	woxui "wox/ui/runtime"
	woxwidget "wox/ui/widget"
)

// TestSettingsPaletteFollowsLauncherTheme keeps the Settings window in the same
// light or dark family as the launcher theme the user picked.
//
// This replaces an earlier contract that pinned Settings to dark regardless of
// the selected theme. That made choosing Wox Light leave a black Settings
// window, which read as a rendering bug next to the light theme preview.
func TestSettingsPaletteFollowsLauncherTheme(t *testing.T) {
	app := newApp(false, nil, woxui.NewWindowManager(), newAppInstanceRegistry(), nil, true, "", launcherWindowID)
	defer app.cancel()
	previousAppearance := woxui.DefaultAppearanceIsDark()
	t.Cleanup(func() { woxui.SetDefaultAppearance(previousAppearance) })

	darkWant := settingsPalette()
	wantAlpha := uint8(191)
	if runtime.GOOS == "linux" {
		wantAlpha = 255
	}
	if darkWant.Background.A != wantAlpha || (darkWant.Surface.A == 0 || darkWant.Surface.A == 255) || !themeColorIsDark(darkWant.Background) {
		t.Fatal("the fallback Settings theme must stay dark, opaque on Linux, with translucent popup tints")
	}

	for _, spec := range []struct {
		background string
		wantDark   bool
	}{
		{"#FFFFFFFF", false},
		{"#FAFAFAFF", false},
		{"#16161AFF", true},
		{"#000000FF", true},
	} {
		app.applyTheme(themeData{AppBackgroundColor: spec.background, ResultItemTitleColor: spec.background, PreviewSplitLineColor: spec.background})
		got := app.settingsSnapshot().palette
		if got.Dark != spec.wantDark {
			t.Fatalf("theme %s produced Settings Dark=%v, want %v", spec.background, got.Dark, spec.wantDark)
		}
		// The variant must line up with the launcher's own verdict, otherwise the
		// window chrome and the panes inside would disagree.
		if app.appearance.palette.isDark() != got.Dark {
			t.Fatalf("theme %s: Settings Dark=%v disagrees with launcher", spec.background, got.Dark)
		}
		draftTheme, err := themeEditorDraftTheme(map[string]any{"SchemaVersion": 2, "ThemeId": "settings-palette-test", "ThemeName": "Preview", "AppBackgroundColor": spec.background, "BaseBackgroundColor": spec.background, "BaseTextColor": "#F7F7F8FF", "BaseAccentColor": "#F7F7F8FF"}, map[string]string{})
		if err != nil {
			t.Fatal(err)
		}
		draft := paletteForTheme(draftTheme)
		if draft.background != app.appearance.palette.background {
			t.Fatalf("preview color %v does not match theme %v", draft.background, app.appearance.palette.background)
		}
	}
}

// TestSettingsPaletteVariantsStayReadable guards the light palette added above.
// A light Settings window is only acceptable if text and active controls keep
// their contrast, so this checks the pairs the widgets actually paint with.
func TestSettingsPaletteVariantsStayReadable(t *testing.T) {
	luminance := func(c woxui.Color) float64 {
		values := []uint8{c.R, c.G, c.B}
		weights := []float64{.2126, .7152, .0722}
		value := float64(0)
		for i, v := range values {
			channel := float64(v) / 255
			if channel <= .04045 {
				channel /= 12.92
			} else {
				channel = math.Pow((channel+.055)/1.055, 2.4)
			}
			value += channel * weights[i]
		}
		return value
	}
	contrast := func(a, b woxui.Color) float64 {
		x, y := luminance(a), luminance(b)
		return (max(x, y) + .05) / (min(x, y) + .05)
	}
	for _, spec := range []struct {
		name  string
		theme woxcomponent.ControlTheme
	}{
		{"dark", settingsPaletteDark()},
		{"light", settingsPaletteLight()},
	} {
		if spec.theme.Dark != (spec.name == "dark") {
			t.Fatalf("%s palette carries the wrong Dark flag", spec.name)
		}
		if contrast(spec.theme.Text, spec.theme.Background) < 4.5 {
			t.Fatalf("%s palette body text is unreadable on its window fill", spec.name)
		}
		if contrast(spec.theme.TextSecondary, spec.theme.Background) < 3 {
			t.Fatalf("%s palette secondary text is too faint", spec.name)
		}
		// Accent is an opaque fill that carries AccentText, so both must stay legible.
		if contrast(spec.theme.Accent, spec.theme.AccentText) < 4.5 {
			t.Fatalf("%s palette accent label is unreadable", spec.name)
		}
		// The window fill has to actually look like its name: light must be the
		// brighter surface and dark the dimmer one, or the variant does nothing.
		if spec.name == "light" && luminance(spec.theme.Background) <= .5 {
			t.Fatal("light palette window fill is not light")
		}
		if spec.name == "dark" && luminance(spec.theme.Background) >= .5 {
			t.Fatal("dark palette window fill is not dark")
		}
	}
}

// TestSettingsImagesKeepTheirOwnAppearance checks both image-cache directions
// at fractional and integer display scales without recoloring brand artwork.
func TestSettingsImagesKeepTheirOwnAppearance(t *testing.T) {
	app := newApp(false, nil, woxui.NewWindowManager(), newAppInstanceRegistry(), nil, true, "", launcherWindowID)
	defer app.cancel()
	app.appearance.palette = paletteForTheme(themeData{AppBackgroundColor: "#FFFFFFFF"})
	source := woxImage{ImageType: "svg", ImageData: `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16"><path fill="var(--wox-theme-icon-color)" d="M0 0h8v16H0z"/><path fill="#FF0000" d="M8 0h8v16H8z"/></svg>`}
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		size := physicalImageSize(16, scale)
		light, dark := &woxui.Image{Width: size}, &woxui.Image{Width: size}
		key := fmt.Sprintf("%s-svg-%d", imageKey(source), size)
		app.imageStore.images[key], app.imageStore.images[key+"-dark"] = light, dark
		if app.imageForSurface(source, size, settingsPalette().Background) != dark {
			t.Fatalf("Settings used light SVG at scale %v", scale)
		}
		if app.imageForSize(source, size) != light {
			t.Fatalf("Settings changed launcher SVG at scale %v", scale)
		}
	}
}

// TestSettingsAccentRemainsReadable exercises the actual resting control colors.
func TestSettingsAccentRemainsReadable(t *testing.T) {
	theme := settingsPalette()
	if theme.Accent.R != theme.Accent.G || max(theme.Accent.R, theme.Accent.B)-min(theme.Accent.R, theme.Accent.B) > 3 {
		t.Fatal("Settings active controls must keep the neutral Glass accent")
	}
	luminance := func(c woxui.Color) float64 {
		values := []uint8{c.R, c.G, c.B}
		weights := []float64{.2126, .7152, .0722}
		value := float64(0)
		for i, v := range values {
			channel := float64(v) / 255
			if channel <= .04045 {
				channel /= 12.92
			} else {
				channel = math.Pow((channel+.055)/1.055, 2.4)
			}
			value += channel * weights[i]
		}
		return value
	}
	contrast := func(a, b woxui.Color) float64 {
		x, y := luminance(a), luminance(b)
		return (max(x, y) + .05) / (min(x, y) + .05)
	}
	if theme.Accent.A != 255 || theme.Accent == theme.SelectionBackground || contrast(theme.Accent, theme.AccentText) < 4.5 || contrast(theme.Accent, theme.Background) < 3 {
		t.Fatal("Settings accent must distinguish active controls and support readable labels")
	}
	checkbox := woxcomponent.WoxCheckbox(woxcomponent.CheckboxProps{Value: true, Theme: theme}).(woxwidget.Container)
	switchVisual := woxcomponent.WoxSwitch(woxcomponent.SwitchProps{Value: true, Theme: theme}).(woxwidget.AnimatedFloat).Builder(1).(woxwidget.Stack)
	track := switchVisual.Children[0].Child.(woxwidget.Container)
	thumb := switchVisual.Children[1].Child.(woxwidget.Container)
	if checkbox.Color != theme.Accent || track.Color != theme.Accent || contrast(track.Color, thumb.Color) < 4.5 {
		t.Fatal("checked controls lost their active contrast")
	}
	button := woxcomponent.WoxButton(woxcomponent.ButtonProps{Label: "Save", Width: 80, Variant: woxcomponent.ButtonPrimary, Theme: theme}).(woxwidget.Semantics).Child.(woxwidget.Focusable).Child.(woxwidget.Stateful)
	body := button.CreateState().Build(woxwidget.StateContext{}, button.Widget).(woxwidget.Gesture).Child.(woxwidget.Container)
	label := body.Child.(woxwidget.Align).Child.(woxwidget.TextBlock)
	if body.Color != theme.Accent || label.Color != theme.AccentText {
		t.Fatal("primary button lost the Settings accent pair")
	}
}

// TestManagementWindowAppearanceContract guards native setup without opening desktop windows.
func TestManagementWindowAppearanceContract(t *testing.T) {
	for _, spec := range []struct {
		file, function string
		expected       int
	}{
		{"windows.go", "ensureSettingsWindow", 2}, {"windows.go", "ensureOnboardingWindow", 2}, {"theme.go", "applyTheme", 2},
	} {
		file, err := parser.ParseFile(token.NewFileSet(), spec.file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != spec.function {
				continue
			}
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				method, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if method.Sel.Name != "SetAppearance" && method.Sel.Name != "SetWindowChrome" {
					return true
				}
				if spec.function == "applyTheme" {
					window, ok := method.X.(*ast.CallExpr)
					if !ok {
						return true
					}
					selector, ok := window.Fun.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					owner, ok := selector.X.(*ast.Ident)
					if !ok || (owner.Name != "settingsView" && owner.Name != "onboardingView") {
						return true
					}
				}
				enabled, ok := call.Args[0].(*ast.Ident)
				want := "true"
				if method.Sel.Name == "SetWindowChrome" {
					want = "false"
				}
				if !ok || enabled.Name != want {
					t.Errorf("%s must use %s(%s) for fixed dark system material", spec.function, method.Sel.Name, want)
				}
				count++
				return true
			})
		}
		if count != spec.expected {
			t.Errorf("%s management appearance calls = %d, want %d", spec.function, count, spec.expected)
		}
	}
}
