package component

import (
	woxui "wox/ui/runtime"
	woxwidget "wox/ui/widget"
)

// PageHeaderHeight is the fixed height shared by settings page headers.
const PageHeaderHeight = float32(72)

// PageHeaderProps describes the standard title and description block for a Wox page.
type PageHeaderProps struct {
	Title       string
	Description string
	Width       float32
	Theme       ControlTheme
}

// WoxPageHeader builds the shared title and description block used by settings pages.
//
// The height and the row gap follow Theme.Scaled alongside the two font sizes.
// Leaving them authored while the text grew made the description overlap the
// next section header at Interface size and HiDPI scales.
func WoxPageHeader(props PageHeaderProps) woxwidget.Widget {
	theme := props.Theme
	return woxwidget.Container{Width: props.Width, Height: theme.Scaled(PageHeaderHeight), Child: woxwidget.Flex{Axis: woxwidget.Vertical, Gap: theme.Scaled(6), Children: []woxwidget.Widget{
		woxwidget.Text{Value: props.Title, Style: woxui.TextStyle{Size: theme.Scaled(SettingsPageTitleFontSize), Weight: woxui.FontWeightSemibold}, Color: theme.InputText},
		woxwidget.Text{Value: props.Description, Style: woxui.TextStyle{Size: theme.Scaled(SettingsPageDescriptionFontSize)}, Color: theme.TextSecondary},
	}}}
}
