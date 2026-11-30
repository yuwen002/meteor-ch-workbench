package fyneapp

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type transparentEntryTheme struct {
	fyne.Theme
}

func (t transparentEntryTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameForeground, theme.ColorNamePlaceHolder,
		theme.ColorNameInputBackground, theme.ColorNameInputBorder:
		return color.NRGBA{}
	}
	return t.Theme.Color(name, variant)
}
