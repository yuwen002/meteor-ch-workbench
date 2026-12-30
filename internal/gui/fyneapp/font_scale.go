package fyneapp

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// appFontScale 是界面字号的全局缩放系数（相对 Fyne 默认正文 14）。
// 取 0.82 得约 11.5，SQL 与表格密集界面能一屏显示更多行与列。
const appFontScale float32 = 0.82

// appPaddingScale 是控件内边距的全局缩放系数，让工具栏与表格更紧凑。
const appPaddingScale float32 = 0.85

// dialogBackdropAlpha 是模态对话框遮罩的透明度。
// Fyne 2.8 默认用纯黑 Shadow 色做遮罩，叠在 light 主题的白底表单上会把整屏压成灰泥色，
// 这里固定为低透明度中性黑，保持背景可辨认。
const dialogBackdropAlpha uint8 = 0x33

// scaledTheme 保留原主题的颜色与图标，只收敛正文/辅助文字尺寸与遮罩色。
// 以全局主题形式安装，独立弹出的模态窗口、下拉菜单也会一并生效。
type scaledTheme struct {
	fyne.Theme
}

func (t scaledTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText, theme.SizeNameCaptionText,
		theme.SizeNameHeadingText, theme.SizeNameSubHeadingText:
		return t.Theme.Size(name) * appFontScale
	case theme.SizeNameInnerPadding, theme.SizeNamePadding:
		return t.Theme.Size(name) * appPaddingScale
	}
	return t.Theme.Size(name)
}

func (t scaledTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameShadow {
		return color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: dialogBackdropAlpha}
	}
	return t.Theme.Color(name, variant)
}

// ApplyFontScale 把字号缩放装到全局主题上（已是缩放主题时直接跳过）。
func ApplyFontScale(a fyne.App) {
	if a == nil {
		return
	}
	if _, ok := a.Settings().Theme().(scaledTheme); ok {
		return
	}
	a.Settings().SetTheme(scaledTheme{Theme: a.Settings().Theme()})
}
