package fyneapp

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// TestScaledThemeSizes 验证全局紧凑主题收敛了正文/标题字号与控件内边距，
// 其余尺寸保持基础主题原值，且缩放后仍满足字号递减关系。
func TestScaledThemeSizes(t *testing.T) {
	base := theme.DefaultTheme()
	th := scaledTheme{Theme: base}

	for _, name := range []fyne.ThemeSizeName{
		theme.SizeNameText, theme.SizeNameCaptionText,
		theme.SizeNameHeadingText, theme.SizeNameSubHeadingText,
	} {
		want := base.Size(name) * appFontScale
		if got := th.Size(name); got != want {
			t.Errorf("%v 尺寸 = %v, want %v", name, got, want)
		}
	}
	for _, name := range []fyne.ThemeSizeName{theme.SizeNamePadding, theme.SizeNameInnerPadding} {
		want := base.Size(name) * appPaddingScale
		if got := th.Size(name); got != want {
			t.Errorf("%v 尺寸 = %v, want %v", name, got, want)
		}
	}
	if got := th.Size(theme.SizeNameScrollBar); got != base.Size(theme.SizeNameScrollBar) {
		t.Errorf("滚动条尺寸不应缩放, 实际 %v, want %v", got, base.Size(theme.SizeNameScrollBar))
	}
	if th.Size(theme.SizeNameHeadingText) <= th.Size(theme.SizeNameText) {
		t.Error("标题字号应仍大于正文字号")
	}
}

// TestScaledThemeShadowColor 验证模态遮罩透明度收敛，避免压灰背景。
func TestScaledThemeShadowColor(t *testing.T) {
	th := scaledTheme{Theme: theme.DefaultTheme()}
	r, g, b, a := th.Color(theme.ColorNameShadow, fyne.ThemeVariant(0)).RGBA()
	if r != 0 || g != 0 || b != 0 || a>>8 != uint32(dialogBackdropAlpha) {
		t.Errorf("遮罩色应为低透明度中性黑, 实际 RGBA=(%d,%d,%d,%d)", r, g, b, a)
	}
}
