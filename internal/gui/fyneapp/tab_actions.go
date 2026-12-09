package fyneapp

import (
	"fmt"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func (mw *MainWindow) onNewTab() {
	newTab := NewQueryTab("")
	mw.tabs = append(mw.tabs, newTab)
	ti := &tabItemData{
		TabItem: container.NewTabItem(newTab.Title, container.NewVBox()),
		tab:     newTab,
	}
	mw.tabItems = append(mw.tabItems, ti)
	mw.refreshAppTabs()
	mw.appTabs.SelectIndex(len(mw.tabs) - 1)
}

func (mw *MainWindow) onRenameTab() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	entry := widget.NewEntry()
	entry.SetText(mw.tabs[mw.activeIdx].Title)
	dialog.ShowForm(tr("重命名标签"), tr("保存"), tr("取消"), []*widget.FormItem{
		{Text: tr("标题"), Widget: entry},
	}, func(ok bool) {
		if !ok || entry.Text == "" {
			return
		}
		mw.tabs[mw.activeIdx].Title = entry.Text
		mw.refreshAppTabs()
		mw.saveTabs()
	}, mw.window)
}

func (mw *MainWindow) onCloseTab() {
	if len(mw.tabs) <= 1 {
		dialog.ShowInformation(tr("提示"), tr("至少需要保留一个标签"), mw.window)
		return
	}
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	if tab.QueryID != "" {
		Backend().CancelQuery(tab.QueryID)
	}
	mw.tabs = append(mw.tabs[:mw.activeIdx], mw.tabs[mw.activeIdx+1:]...)
	mw.tabItems = append(mw.tabItems[:mw.activeIdx], mw.tabItems[mw.activeIdx+1:]...)
	if mw.activeIdx >= len(mw.tabs) {
		mw.activeIdx = len(mw.tabs) - 1
	}
	mw.refreshAppTabs()
	mw.appTabs.SelectIndex(mw.activeIdx)
	mw.restoreActiveTab()
	mw.saveTabs()
}

func (mw *MainWindow) onTabSelected(idx int) {
	if idx == mw.activeIdx {
		return
	}
	mw.saveEditorState() // 离开前保存 SQL + 滚动 + 光标
	mw.activeIdx = idx
	mw.restoreActiveTab()
	mw.saveTabs()
}

// saveEditorState 保存当前标签的编辑器状态。
func (mw *MainWindow) saveEditorState() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	tab.SQL = mw.editor.Text
	tab.ScrollOffset = mw.editor.ScrollOffset()
	tab.CursorOffset = mw.editor.CursorOffset()
}

func (mw *MainWindow) restoreActiveTab() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	mw.editor.SetText(tab.SQL)
	mw.editor.SetScrollOffset(tab.ScrollOffset)
	mw.editor.SetCursorOffset(tab.CursorOffset)
	if tab.Result != nil {
		mw.resultTable.SetResult(tab.Result)
		mw.status.SetText(fmt.Sprintf(tr("耗时 %.1fms  行数 %d"), tab.Result.ElapsedMs, len(tab.Result.Rows)))
	} else {
		mw.resultTable.Clear()
		mw.status.SetText(tr("就绪"))
	}
}

func (mw *MainWindow) loadTabs() {
	tf, err := Backend().GetTabs()
	if err != nil || len(tf.Tabs) == 0 {
		mw.tabs = []*QueryTab{NewQueryTab(tr("-- Ctrl+Enter 执行查询\nSELECT 1"))}
		mw.activeIdx = 0
		return
	}
	mw.tabs, mw.activeIdx = tabsFromConfig(tf)
	if mw.activeIdx >= len(mw.tabs) {
		mw.activeIdx = 0
	}
}

func (mw *MainWindow) saveTabs() {
	mw.saveEditorState()
	tf := tabsToConfig(mw.tabs, mw.activeIdx)
	_ = Backend().SaveTabs(tf)
}

func (mw *MainWindow) onNewConnection() {
	mw.connDialog.showNew()
}

func (mw *MainWindow) onEditConnection(connID string) {
	mw.connDialog.showEdit(connID)
}
