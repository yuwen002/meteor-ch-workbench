package fyneapp

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func (mw *MainWindow) onNewTab() {
	newTab := NewQueryTab("", "")
	mw.tabs = append(mw.tabs, newTab)
	mw.tabItems = append(mw.tabItems, &tabItemData{tab: newTab})
	mw.refreshAppTabs()
	mw.tabBar.SelectIndex(len(mw.tabs) - 1)
}

func (mw *MainWindow) onRenameTab() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	mw.renameTabAt(mw.activeIdx)
}

func (mw *MainWindow) renameTabAt(idx int) {
	if idx < 0 || idx >= len(mw.tabs) {
		return
	}
	entry := widget.NewEntry()
	entry.SetText(mw.tabs[idx].Title)
	dialog.ShowForm(tr("重命名标签"), tr("保存"), tr("取消"), []*widget.FormItem{
		{Text: tr("标题"), Widget: entry},
	}, func(ok bool) {
		if !ok || strings.TrimSpace(entry.Text) == "" {
			return
		}
		mw.tabs[idx].Title = entry.Text
		mw.refreshAppTabs()
		mw.saveTabs()
	}, mw.window)
}

func (mw *MainWindow) onCloseTab() {
	mw.closeTabAt(mw.activeIdx)
}

func (mw *MainWindow) closeTabAt(idx int) {
	if len(mw.tabs) <= 1 {
		dialog.ShowInformation(tr("提示"), tr("至少需要保留一个标签"), mw.window)
		return
	}
	if idx < 0 || idx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[idx]
	if tab.QueryID != "" {
		Backend().CancelQuery(tab.QueryID)
	}
	mw.tabs = append(mw.tabs[:idx], mw.tabs[idx+1:]...)
	mw.tabItems = append(mw.tabItems[:idx], mw.tabItems[idx+1:]...)
	if mw.activeIdx == idx {
		if idx >= len(mw.tabs) {
			mw.activeIdx = len(mw.tabs) - 1
		} else {
			mw.activeIdx = idx
		}
	} else if mw.activeIdx > idx {
		mw.activeIdx--
	}
	mw.refreshAppTabs()
	mw.tabBar.SelectIndex(mw.activeIdx)
	mw.restoreActiveTab()
	mw.saveTabs()
}

func (mw *MainWindow) closeOtherTabs(idx int) {
	if len(mw.tabs) <= 1 {
		return
	}
	keepIdx := idx
	if keepIdx < 0 {
		keepIdx = mw.activeIdx
	}
	if keepIdx < 0 || keepIdx >= len(mw.tabs) {
		return
	}
	for i := len(mw.tabs) - 1; i >= 0; i-- {
		if i == keepIdx {
			continue
		}
		tab := mw.tabs[i]
		if tab.QueryID != "" {
			Backend().CancelQuery(tab.QueryID)
		}
		mw.tabs = append(mw.tabs[:i], mw.tabs[i+1:]...)
		mw.tabItems = append(mw.tabItems[:i], mw.tabItems[i+1:]...)
	}
	mw.activeIdx = keepIdx
	if mw.activeIdx >= len(mw.tabs) {
		mw.activeIdx = len(mw.tabs) - 1
	}
	mw.refreshAppTabs()
	mw.tabBar.SelectIndex(mw.activeIdx)
	mw.restoreActiveTab()
	mw.saveTabs()
}

func (mw *MainWindow) closeLeftTabs(idx int) {
	if idx <= 0 || idx >= len(mw.tabs) {
		return
	}
	for i := 0; i < idx; i++ {
		tp := mw.tabs[i]
		if tp.QueryID != "" {
			Backend().CancelQuery(tp.QueryID)
		}
	}
	mw.tabs = mw.tabs[idx:]
	mw.tabItems = mw.tabItems[idx:]
	mw.activeIdx = 0
	mw.refreshAppTabs()
	mw.tabBar.SelectIndex(mw.activeIdx)
	mw.restoreActiveTab()
	mw.saveTabs()
}

func (mw *MainWindow) closeRightTabs(idx int) {
	if idx < 0 || idx >= len(mw.tabs)-1 {
		return
	}
	for i := idx + 1; i < len(mw.tabs); i++ {
		tp := mw.tabs[i]
		if tp.QueryID != "" {
			Backend().CancelQuery(tp.QueryID)
		}
	}
	mw.tabs = mw.tabs[:idx+1]
	mw.tabItems = mw.tabItems[:idx+1]
	mw.activeIdx = idx
	mw.refreshAppTabs()
	mw.tabBar.SelectIndex(mw.activeIdx)
	mw.restoreActiveTab()
	mw.saveTabs()
}

func (mw *MainWindow) onTabSelected(idx int) {
	if idx == mw.activeIdx {
		return
	}
	mw.saveEditorState()
	mw.activeIdx = idx
	mw.restoreActiveTab()
	mw.saveTabs()
}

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
		mw.tabs = []*QueryTab{NewQueryTab(tr("-- Ctrl+Enter 执行查询\nSELECT 1"), "")}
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

func defaultSaveDir() string {
	if settings, err := Backend().GetSettings(); err == nil && settings.LastSaveDir != "" {
		if info, statErr := os.Stat(settings.LastSaveDir); statErr == nil && info.IsDir() {
			return settings.LastSaveDir
		}
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Dir(exe)
	}
	return ""
}

func rememberSaveDir(uri fyne.URI) {
	dir := filepath.Dir(uri.Path())
	if dir == "" || dir == "." {
		return
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return
	}
	settings, err := Backend().GetSettings()
	if err != nil {
		return
	}
	if settings.LastSaveDir == dir {
		return
	}
	settings.LastSaveDir = dir
	_, _ = Backend().SaveSettings(settings)
}

func applySaveDir(fd *dialog.FileDialog) {
	if dir := defaultSaveDir(); dir != "" {
		if lister, err := storage.ListerForURI(storage.NewFileURI(dir)); err == nil {
			fd.SetLocation(lister)
		}
	}
}

func (mw *MainWindow) onSaveSQLFile() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	sql := mw.editor.Text
	if strings.TrimSpace(sql) == "" {
		dialog.ShowInformation(tr("提示"), tr("编辑器为空，没有可保存的 SQL"), mw.window)
		return
	}

	fd := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(fmt.Errorf(tr("保存失败: %v"), err), mw.window)
			return
		}
		if writer == nil {
			return
		}
		defer writer.Close()
		if _, err := io.WriteString(writer, sql); err != nil {
			dialog.ShowError(fmt.Errorf(tr("保存失败: %v"), err), mw.window)
			return
		}
		rememberSaveDir(writer.URI())
		mw.status.SetText(tr("保存成功"))
	}, mw.window)

	applySaveDir(fd)
	fd.Show()
}

func (mw *MainWindow) onOpenSQLFile() {
	openDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(fmt.Errorf(tr("读取文件失败: %v"), err), mw.window)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()

		data, readErr := io.ReadAll(reader)
		if readErr != nil {
			dialog.ShowError(fmt.Errorf(tr("读取文件失败: %v"), readErr), mw.window)
			return
		}

		uri := reader.URI()
		rememberSaveDir(uri)
		title := uri.Name()

		content := strings.TrimPrefix(string(data), "\xEF\xBB\xBF")
		newTab := NewQueryTab(content, title)
		mw.tabs = append(mw.tabs, newTab)
		mw.tabItems = append(mw.tabItems, &tabItemData{tab: newTab})
		mw.refreshAppTabs()
		mw.tabBar.SelectIndex(len(mw.tabs) - 1)
		mw.status.SetText(fmt.Sprintf(tr("已打开: %s"), title))
	}, mw.window)

	if dir := defaultSaveDir(); dir != "" {
		if lister, err := storage.ListerForURI(storage.NewFileURI(dir)); err == nil {
			openDialog.SetLocation(lister)
		}
	}
	openDialog.SetFilter(storage.NewExtensionFileFilter([]string{".sql"}))
	openDialog.Show()
}

func sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"\\", "_", "/", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_",
	)
	s := replacer.Replace(name)
	s = strings.TrimSpace(s)
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

func (mw *MainWindow) syncActiveTabTitle(text string) {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	isAutoTitle := strings.HasPrefix(tab.Title, tr("未命名")) || strings.HasPrefix(strings.ToLower(tab.Title), "untitled")
	if !isAutoTitle {
		return
	}
	var newTitle string
	for _, line := range splitLines(text) {
		line = trimSpace(line)
		if line != "" && !hasPrefix(line, "--") && !hasPrefix(line, "#") {
			if len(line) > 40 {
				newTitle = line[:40] + "..."
			} else {
				newTitle = line
			}
			break
		}
	}
	if newTitle == "" {
		return
	}
	tab.Title = newTitle
	mw.refreshAppTabs()
}

func (mw *MainWindow) openTableInNewTab(connID, dbName, objName string) {
	fullName := fmt.Sprintf("`%s`.`%s`", dbName, objName)
	sqlText := fmt.Sprintf("SELECT * FROM %s LIMIT 100", fullName)
	newTab := NewQueryTab(sqlText, objName)
	mw.tabs = append(mw.tabs, newTab)
	mw.tabItems = append(mw.tabItems, &tabItemData{tab: newTab})
	mw.refreshAppTabs()
	idx := len(mw.tabs) - 1
	mw.tabBar.SelectIndex(idx)
	mw.activeConnID = connID
	mw.syncConnSelect()
	mw.status.SetText(fmt.Sprintf(tr("正在查询: %s"), sqlText))
	go mw.runQueryInTab(newTab)
}