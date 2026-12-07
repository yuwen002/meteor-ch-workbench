package fyneapp

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestTrGlobalTranslation(t *testing.T) {
	SetCurrentLang("zh")
	if got := tr("取消"); got != "取消" {
		t.Fatalf("中文模式不应翻译: %q", got)
	}
	SetCurrentLang("en")
	if got := tr("取消"); got != "Cancel" {
		t.Fatalf("英文模式翻译失败: %q", got)
	}
	if got := tr("未收录文案"); got != "未收录文案" {
		t.Fatalf("未收录文案应保持原文: %q", got)
	}
	SetCurrentLang("zh") // 恢复默认，避免影响其他测试
}

func TestStringsForLanguage(t *testing.T) {
	if got := stringsFor("zh-CN").Run; got != zhStrings.Run {
		t.Fatalf("中文文案不符: %q", got)
	}
	if got := stringsFor("en-US").Run; got != enStrings.Run {
		t.Fatalf("英文文案不符: %q", got)
	}
	if got := stringsFor("").Run; got != enStrings.Run {
		t.Fatalf("未知语言应回退英文: %q", got)
	}
}

// 验证语言切换后注册的按钮/标签能即时更新文案。
func TestLocalizedWidgetsRefreshImmediately(t *testing.T) {
	app := test.NewApp()
	mw := &MainWindow{window: app.NewWindow("test"), tr: stringsFor("zh")}

	runBtn := widget.NewButton("", nil)
	label := widget.NewLabel("")
	mw.localizeButton(runBtn, func(s langStrings) string { return s.Run })
	mw.localizeLabel(label, func(s langStrings) string { return s.Results })

	mw.lang = "en"
	mw.tr = stringsFor("en")
	mw.refreshLocalized()

	if runBtn.Text != enStrings.Run {
		t.Fatalf("按钮未即时切换: got=%q want=%q", runBtn.Text, enStrings.Run)
	}
	if label.Text != enStrings.Results {
		t.Fatalf("标签未即时切换: got=%q want=%q", label.Text, enStrings.Results)
	}

	// 菜单也能按当前语言重建
	menu := mw.buildMenu()
	if menu.Items[0].Label != enStrings.File {
		t.Fatalf("菜单未使用当前语言: got=%q want=%q", menu.Items[0].Label, enStrings.File)
	}
	_ = fyne.CurrentApp() // 确保测试在 Fyne app 环境运行
}
