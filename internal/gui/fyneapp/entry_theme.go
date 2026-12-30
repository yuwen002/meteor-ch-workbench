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

// transparentSelectTheme 让连接下拉框自身背景透明，
// 使 colorCard 的连接标识色淡色底能透出来（DBeaver 风格着色选择器）。
type transparentSelectTheme struct {
	fyne.Theme
}

func (t transparentSelectTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameInputBackground, theme.ColorNameInputBorder:
		return color.Transparent
	}
	return t.Theme.Color(name, variant)
}
