package fyneapp

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestAddLanguagePackWithoutUICodeChanges 验证新增语言包只需 RegisterLanguagePack，
// 无需改动任何 UI 代码：新语言自动出现在列表/菜单，未翻译字段回退英文。
func TestAddLanguagePackWithoutUICodeChanges(t *testing.T) {
	// 注册一个模拟的日语包：只提供名称、两个字典项、一个结构化字段
	RegisterLanguagePack(LanguagePack{
		Code: "ja",
		Name: "日本語",
		Strings: langStrings{
			Run: "▶ 実行",
		},
		Dictionary: map[string]string{
			"取消": "キャンセル",
			"连接": "接続",
		},
	})

	// 1. 自动出现在支持语言列表
	found := false
	for _, code := range SupportedLanguages() {
		if code == "ja" {
			found = true
		}
	}
	if !found {
		t.Fatal("新注册的语言未出现在 SupportedLanguages")
	}

	// 2. normalizeLanguage 能识别区域标签
	if got := normalizeLanguage("ja-JP"); got != "ja" {
		t.Fatalf("ja-JP 归一失败: %q", got)
	}

	// 3. 结构化文案：已提供字段用日语，未提供字段回退英文
	js := stringsFor("ja")
	if js.Run != "▶ 実行" {
		t.Fatalf("已翻译字段不符: %q", js.Run)
	}
	if js.File != enStringsDefault.File {
		t.Fatalf("未翻译字段应回退英文: got=%q want=%q", js.File, enStringsDefault.File)
	}

	// 4. tr()：已提供字典项用日语，未提供项回退英文，再无则原文
	SetCurrentLang("ja")
	if got := tr("取消"); got != "キャンセル" {
		t.Fatalf("字典翻译失败: %q", got)
	}
	if got := tr("导出格式"); got != "Export format" {
		t.Fatalf("未收录项应回退英文: %q", got)
	}
	if got := tr("未收录文案"); got != "未收录文案" {
		t.Fatalf("字典与回退都没有时应保持原文: %q", got)
	}

	// 5. 菜单自动包含新语言项，并带当前语言勾选标记
	app := test.NewApp()
	mw := &MainWindow{window: app.NewWindow("test"), lang: "ja", tr: stringsFor("ja")}
	item := mw.buildLanguageMenuItem()
	if item.ChildMenu == nil || len(item.ChildMenu.Items) == 0 {
		t.Fatal("语言子菜单为空")
	}
	hasJa, hasCheck := false, false
	for _, sub := range item.ChildMenu.Items {
		if sub.Label == "✓ 日本語" {
			hasJa = true
			hasCheck = true
		}
	}
	if !hasJa {
		t.Fatal("语言菜单缺少新注册的日语")
	}
	if !hasCheck {
		t.Fatal("当前语言未显示勾选标记")
	}

	// 6. 切回中文验证源语言行为不受影响
	SetCurrentLang("zh")
	if got := tr("取消"); got != "取消" {
		t.Fatalf("中文模式应保持原文: %q", got)
	}
	_ = fyne.CurrentApp()
}
