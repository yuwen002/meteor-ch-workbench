package fyneapp

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

type SidePanels struct {
	window  fyne.Window
	editor  *sqlEditor
	appTabs *container.AppTabs

	mainWindow *MainWindow
	tabItems   []*container.TabItem // 语言切换时更新 tab 标题
	localizers []func()             // 面板内语言敏感控件的刷新闭包
}

func NewSidePanels(w fyne.Window, editor *sqlEditor, mw *MainWindow) *SidePanels {
	sp := &SidePanels{window: w, editor: editor, mainWindow: mw}
	sp.tabItems = []*container.TabItem{
		container.NewTabItem(tr("连接"), sp.buildConnectionPanel()),
		container.NewTabItem(tr("历史"), sp.buildHistoryPanel()),
		container.NewTabItem(tr("收藏"), sp.buildSavedPanel()),
		container.NewTabItem(tr("配置"), sp.buildConfigPanel()),
	}
	sp.appTabs = container.NewAppTabs(sp.tabItems...)
	return sp
}

func (sp *SidePanels) Content() *container.AppTabs {
	return sp.appTabs
}

// localize 注册面板内语言敏感控件的刷新闭包。
func (sp *SidePanels) localize(fn func()) { sp.localizers = append(sp.localizers, fn) }

// refreshLanguage 切换语言后更新 tab 标题与面板内所有已注册控件。
func (sp *SidePanels) refreshLanguage() {
	titles := []string{tr("连接"), tr("历史"), tr("收藏"), tr("配置")}
	for i, tab := range sp.tabItems {
		if i < len(titles) {
			tab.Text = titles[i]
		}
	}
	sp.appTabs.Refresh()
	for _, fn := range sp.localizers {
		fn()
	}
}

func (sp *SidePanels) buildConnectionPanel() fyne.CanvasObject {
	title := widget.NewLabelWithStyle(tr("连接"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	newConnBtn := widget.NewButton(tr("+ 连接"), sp.mainWindow.onNewConnection)
	newGroupBtn := widget.NewButton(tr("+ 分组"), sp.mainWindow.connDialog.showNewFolder)
	refreshBtn := widget.NewButton(tr("⟳ 刷新"), sp.mainWindow.onRefreshSidebar)
	sp.localize(func() {
		title.SetText(tr("连接"))
		newConnBtn.SetText(tr("+ 连接"))
		newGroupBtn.SetText(tr("+ 分组"))
		refreshBtn.SetText(tr("⟳ 刷新"))
	})
	header := container.NewVBox(
		title,
		container.NewHBox(newConnBtn, newGroupBtn, refreshBtn),
	)
	return container.NewBorder(
		header, nil, nil, nil,
		sp.mainWindow.sidebarScroll,
	)
}

func (sp *SidePanels) buildHistoryPanel() fyne.CanvasObject {
	list := widget.NewList(
		func() int {
			entries, _ := Backend().GetQueryHistory()
			return len(entries)
		},
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel(""),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			entries, _ := Backend().GetQueryHistory()
			if i < 0 || i >= len(entries) {
				return
			}
			h := entries[i]
			box := o.(*fyne.Container)
			title := box.Objects[0].(*widget.Label)
			sub := box.Objects[1].(*widget.Label)
			title.SetText(truncateSQL(h.SQL, 50))
			status := tr("成功")
			if !h.Success {
				status = tr("失败")
			}
			sub.SetText(fmt.Sprintf("%s · %.0fms · %s", h.Timestamp.Format(time.Stamp), h.DurationMs, status))
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		entries, _ := Backend().GetQueryHistory()
		if id < 0 || id >= len(entries) {
			return
		}
		sp.editor.SetText(entries[id].SQL)
		if entries[id].ConnectionID != "" {
			sp.mainWindow.activeConnID = entries[id].ConnectionID
			sp.mainWindow.sidebar.Refresh()
		}
	}

	clearBtn := widget.NewButton(tr("清空"), func() {
		_ = Backend().ClearQueryHistory()
		list.Refresh()
	})
	histTitle := widget.NewLabelWithStyle(tr("查询历史"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	sp.localize(func() {
		clearBtn.SetText(tr("清空"))
		histTitle.SetText(tr("查询历史"))
		list.Refresh() // 状态列「成功/失败」文案随语言更新
	})

	return container.NewBorder(
		container.NewHBox(histTitle, clearBtn),
		nil, nil, nil,
		container.NewScroll(list),
	)
}

func (sp *SidePanels) buildSavedPanel() fyne.CanvasObject {
	allSaved, _ := Backend().GetSavedSQL()
	var filtered []config.SavedSQL

	var list *widget.List
	selectedID := widget.ListItemID(-1) // Fyne List 没有公开的 Selected()，自行记录选中项
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder(tr("搜索标题或 SQL..."))

	refresh := func() {
		allSaved, _ = Backend().GetSavedSQL()
		keyword := strings.ToLower(strings.TrimSpace(searchEntry.Text))
		filtered = nil
		for _, s := range allSaved {
			if keyword == "" || strings.Contains(strings.ToLower(s.Name), keyword) || strings.Contains(strings.ToLower(s.SQL), keyword) {
				filtered = append(filtered, s)
			}
		}
		list.Refresh()
	}
	searchEntry.OnChanged = func(_ string) { refresh() }

	list = widget.NewList(
		func() int { return len(filtered) },
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				widget.NewLabel(""),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if i < 0 || i >= len(filtered) {
				return
			}
			s := filtered[i]
			box := o.(*fyne.Container)
			box.Objects[0].(*widget.Label).SetText(s.Name)
			box.Objects[1].(*widget.Label).SetText(truncateSQL(s.SQL, 50))
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(filtered) {
			return
		}
		selectedID = id
		sp.editor.SetText(filtered[id].SQL)
	}
	refresh()

	saveBtn := widget.NewButton(tr("+ 收藏"), func() {
		nameEntry := widget.NewEntry()
		content := container.NewVBox(
			widget.NewLabel(tr("为当前 SQL 起个名字")),
			nameEntry,
		)
		popup := widget.NewModalPopUp(content, sp.window.Canvas())
		nameEntry.OnSubmitted = func(name string) {
			if name == "" {
				popup.Hide()
				return
			}
			_, _ = Backend().SaveSQL(name, sp.editor.Text, sp.mainWindow.activeConnID)
			popup.Hide()
			refresh()
		}
		popup.Show()
	})

	renameBtn := widget.NewButton(tr("重命名"), func() {
		id := selectedID
		if id < 0 || id >= len(filtered) {
			dialog.ShowInformation(tr("提示"), tr("请先选中一条收藏"), sp.window)
			return
		}
		s := filtered[id]
		nameEntry := widget.NewEntry()
		nameEntry.SetText(s.Name)
		dialog.ShowForm(tr("重命名收藏"), tr("保存"), tr("取消"), []*widget.FormItem{
			{Text: tr("标题"), Widget: nameEntry},
		}, func(ok bool) {
			if !ok || nameEntry.Text == "" {
				return
			}
			if _, err := Backend().UpdateSavedSQL(s.ID, nameEntry.Text, s.SQL); err != nil {
				dialog.ShowError(err, sp.window)
				return
			}
			refresh()
		}, sp.window)
	})

	deleteBtn := widget.NewButton(tr("删除"), func() {
		id := selectedID
		if id < 0 || id >= len(filtered) {
			return
		}
		s := filtered[id]
		dialog.ShowConfirm(tr("删除收藏"), fmt.Sprintf(tr("确定删除 %q 吗？"), s.Name), func(ok bool) {
			if !ok {
				return
			}
			if err := Backend().DeleteSavedSQL(s.ID); err != nil {
				dialog.ShowError(err, sp.window)
				return
			}
			refresh()
		}, sp.window)
	})

	savedTitle := widget.NewLabelWithStyle(tr("收藏 SQL"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	sp.localize(func() {
		saveBtn.SetText(tr("+ 收藏"))
		renameBtn.SetText(tr("重命名"))
		deleteBtn.SetText(tr("删除"))
		savedTitle.SetText(tr("收藏 SQL"))
		searchEntry.SetPlaceHolder(tr("搜索标题或 SQL..."))
		searchEntry.Refresh()
	})

	return container.NewBorder(
		container.NewVBox(
			container.NewHBox(savedTitle, saveBtn, renameBtn, deleteBtn),
			searchEntry,
		),
		nil, nil, nil,
		container.NewScroll(list),
	)
}

func (sp *SidePanels) buildConfigPanel() fyne.CanvasObject {
	exportFormats := Backend().GetExportFormats()
	var formatNames []string
	for _, f := range exportFormats {
		formatNames = append(formatNames, f.Name)
	}
	formatSelect := widget.NewSelect(formatNames, func(_ string) {})
	if len(formatNames) > 0 {
		formatSelect.Selected = formatNames[0]
	}

	passwordCheck := widget.NewCheck(tr("包含密码"), func(_ bool) {})

	exportBtn := widget.NewButton(tr("导出配置"), func() {
		idx := 0
		for i, n := range formatNames {
			if n == formatSelect.Selected {
				idx = i
				break
			}
		}
		if idx >= len(exportFormats) {
			return
		}
		format := exportFormats[idx]
		content, _, err := Backend().ExportConfigByFormat(format.ID, passwordCheck.Checked)
		if err != nil {
			dialog.ShowError(err, sp.window)
			return
		}
		textEntry := widget.NewMultiLineEntry()
		textEntry.SetText(content)
		textEntry.Wrapping = fyne.TextWrapWord
		copyBtn := widget.NewButton(tr("复制"), func() {
			sp.window.Clipboard().SetContent(content)
			sp.mainWindow.showToast(tr("已复制导出内容"))
		})
		dlg := dialog.NewCustom(tr("导出配置 (")+format.Name+")", tr("关闭"),
			container.NewBorder(copyBtn, nil, nil, nil, container.NewScroll(textEntry)),
			sp.window)
		dlg.Resize(fyne.NewSize(500, 400))
		dlg.Show()
	})

	importEntry := widget.NewMultiLineEntry()
	importEntry.SetPlaceHolder(tr("粘贴配置文件内容..."))

	importMode := widget.NewSelect([]string{tr("覆盖"), tr("合并")}, func(_ string) {})
	importMode.Selected = tr("覆盖")

	importBtn := widget.NewButton(tr("导入配置"), func() {
		if importEntry.Text == "" {
			return
		}
		mode := "replace"
		if importMode.Selected == tr("合并") {
			mode = "merge"
		}
		result, err := Backend().ImportConfigWithOptions(importEntry.Text, config.ImportOptions{Mode: mode})
		if err != nil {
			dialog.ShowError(err, sp.window)
			return
		}
		report := fmt.Sprintf(tr("导入完成\n格式: %s\n模式: %s\n导入分组: %d\n导入连接: %d\n当前分组总数: %d\n当前连接总数: %d"),
			result.Format, mode, result.ImportedFolders, result.ImportedConns, result.TotalFolders, result.TotalConns)
		dialog.ShowInformation(tr("导入报告"), report, sp.window)
		sp.mainWindow.refreshSidebar()
	})

	exportTitle := widget.NewLabelWithStyle(tr("导出"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	formatLabel := widget.NewLabel(tr("格式:"))
	importTitle := widget.NewLabelWithStyle(tr("导入"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	autoFormatLabel := widget.NewLabel(tr("格式自动识别"))
	importModeLabel := widget.NewLabel(tr("导入模式:"))
	sp.localize(func() {
		passwordCheck.SetText(tr("包含密码"))
		exportBtn.SetText(tr("导出配置"))
		importBtn.SetText(tr("导入配置"))
		importMode.Options = []string{tr("覆盖"), tr("合并")}
		importMode.Selected = tr("覆盖")
		importMode.Refresh()
		exportTitle.SetText(tr("导出"))
		formatLabel.SetText(tr("格式:"))
		importTitle.SetText(tr("导入"))
		autoFormatLabel.SetText(tr("格式自动识别"))
		importModeLabel.SetText(tr("导入模式:"))
		importEntry.SetPlaceHolder(tr("粘贴配置文件内容..."))
		importEntry.Refresh()
	})

	return container.NewBorder(
		nil, nil, nil, nil,
		container.NewScroll(container.NewVBox(
			exportTitle,
			container.NewHBox(formatLabel, formatSelect),
			passwordCheck,
			exportBtn,
			widget.NewSeparator(),
			importTitle,
			autoFormatLabel,
			importEntry,
			container.NewHBox(importModeLabel, importMode),
			importBtn,
		)),
	)
}

func truncateSQL(s string, max int) string {
	if len(s) == 0 {
		return tr("(空)")
	}
	for _, line := range splitLines(s) {
		line = trimSpace(line)
		if line != "" {
			if len(line) > max {
				return line[:max] + "..."
			}
			return line
		}
	}
	return tr("(空)")
}
