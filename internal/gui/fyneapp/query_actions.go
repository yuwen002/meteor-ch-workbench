package fyneapp

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/yuwen002/meteor-ch-workbench/internal/clickhouse"
	"github.com/yuwen002/meteor-ch-workbench/internal/config"
	"strconv"
	"strings"
	"time"
)

func (mw *MainWindow) onRunQuery() {
	if mw.activeConnID == "" {
		dialog.ShowInformation(tr("提示"), tr("请先在左侧选择一个连接"), mw.window)
		return
	}
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	if tab.Executing {
		return
	}

	sql := mw.editor.Text
	// 有选中文本时只执行选中部分（与旧版一致）
	if selected := mw.editor.SelectedSQL(); selected != "" {
		sql = selected
	}
	if sql == "" {
		return
	}

	tab.SQL = sql
	tab.QueryID = fmt.Sprintf("q-%d", time.Now().UnixNano())
	tab.Executing = true
	mw.refreshAppTabs()
	mw.status.SetText(tr("执行中..."))
	mw.resultTable.Clear()
	mw.hideInlineError()
	mw.updateEmptyState()
	go mw.runQueryInTab(tab)
}

func (mw *MainWindow) runQueryInTab(tab *QueryTab) {
	sql := tab.SQL
	if looksLikeSelect(sql) {
		sql = appendLimitOffset(sql, mw.pageSize, mw.pageOffset)
	}
	res, err := Backend().Query(mw.activeConnID, sql, tab.QueryID)
	fyne.Do(func() {
		tab.Executing = false
		mw.refreshAppTabs()
		if err != nil {
			mw.showInlineError(err.Error())
			mw.status.SetText(tr("执行失败"))
			mw.updateEmptyState()
			return
		}
		tab.Result = res
		if res.Error != "" {
			mw.showInlineError(res.Error)
			mw.status.SetText(fmt.Sprintf(tr("查询失败: %s"), summarizeSQLError(res.Error)))
		} else {
			mw.hideInlineError()
			mw.status.SetText(fmt.Sprintf(tr("耗时 %.1fms  行数 %d"), res.ElapsedMs, len(res.Rows)))
			mw.resultTable.SetResult(res)
			mw.manualKeyCol = "" // 重新查询后回到自动定位
			mw.refreshKeyBadge()
			mw.refreshSearchScope(res)
		}
		mw.updateEmptyState()
		mw.saveTabs()
	})
}

// summarizeSQLError 从 ClickHouse 错误文本中提炼 Code 与一句话原因。
func summarizeSQLError(raw string) string {
	line := strings.TrimSpace(raw)
	// 多行错误取第一条非空行
	if idx := strings.IndexAny(line, "\r\n"); idx > 0 {
		line = strings.TrimSpace(line[:idx])
	}
	// 解析 "Code: 60. DB::Exception: ..." 形式
	code := ""
	if strings.HasPrefix(line, "Code: ") {
		rest := line[len("Code: "):]
		if dot := strings.Index(rest, "."); dot > 0 {
			code = strings.TrimSpace(rest[:dot])
			line = strings.TrimSpace(rest[dot+1:])
		}
	}
	line = strings.TrimPrefix(line, "DB::Exception: ")
	// 去掉异常类的包名前缀
	if idx := strings.Index(line, ": "); idx > 0 && strings.Contains(line[:idx], "Exception") {
		line = line[idx+2:]
	}
	// 取第一句
	if dot := strings.Index(line, ". "); dot > 0 {
		line = line[:dot]
	}
	if len(line) > 100 {
		line = line[:100] + "..."
	}
	if code != "" {
		return fmt.Sprintf("[Code %s] %s", code, line)
	}
	return line
}

// refreshSearchScope 用最新结果列名刷新单列搜索下拉。
func (mw *MainWindow) refreshSearchScope(res *clickhouse.QueryResult) {
	if mw.searchScope == nil || res == nil {
		return
	}
	options := []string{tr("全列")}
	for _, c := range res.Columns {
		options = append(options, c.Name)
	}
	mw.searchScope.Options = options
	mw.searchScope.Selected = tr("全列")
	mw.resultTable.SetSearchColumn(-1)
}

func (mw *MainWindow) onStopQuery() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	if tab.QueryID == "" {
		return
	}
	if Backend().CancelQuery(tab.QueryID) {
		mw.status.SetText(tr("正在取消..."))
	}
}

// runSQL 用给定的 SQL 覆盖当前标签并执行（供 EXPLAIN / 排序 / 过滤等改写场景复用）。
// preserveResult=true 时保留旧结果直到新结果返回，避免刷新时画面闪空。
func (mw *MainWindow) runSQL(sql string, preserveResult bool) {
	if mw.activeConnID == "" {
		dialog.ShowInformation(tr("提示"), tr("请先在左侧选择一个连接"), mw.window)
		return
	}
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	if tab.Executing {
		return
	}
	tab.SQL = sql
	tab.QueryID = fmt.Sprintf("q-%d", time.Now().UnixNano())
	tab.Executing = true
	mw.refreshAppTabs()
	mw.status.SetText(tr("执行中..."))
	if !preserveResult {
		mw.resultTable.Clear()
	}
	go mw.runQueryInTab(tab)
}

func (mw *MainWindow) onExplainWithMode(keyword string) {
	sql := strings.TrimSpace(mw.editor.Text)
	if sql == "" || !canExplain(sql) {
		dialog.ShowInformation(tr("提示"), tr("请先输入一条可解释的 SELECT / WITH 查询"), mw.window)
		return
	}
	explainSQL := buildExplainSQL(sql, keyword)
	if explainSQL == "" {
		return
	}
	mw.runSQL(explainSQL, false)
}

func (mw *MainWindow) onExplain() {
	mw.onExplainWithMode("EXPLAIN")
}

// applySQLRewrite 把改写后的 SQL 写回编辑器并执行，用于排序/过滤等交互式重写。
func (mw *MainWindow) applySQLRewrite(rewritten string, desc string) {
	if rewritten == "" {
		dialog.ShowInformation(tr("提示"), tr("当前 SQL 不支持")+desc, mw.window)
		return
	}
	mw.editor.SetText(rewritten)
	mw.pageOffset = 0
	mw.runSQL(rewritten, true)
	mw.status.SetText(fmt.Sprintf(tr("%s，已重新执行"), desc))
}

// showQuerySettings 配置查询结果行数上限（后端 config/settings.go 已实现持久化）。
func (mw *MainWindow) showQuerySettings() {
	settings, err := Backend().GetSettings()
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	entry := widget.NewEntry()
	entry.SetText(strconv.Itoa(settings.QueryRowLimit))
	unlimited := widget.NewCheck(tr("不限制（慎用，超大结果可能拖垮界面）"), nil)
	unlimited.SetChecked(settings.QueryRowLimit == config.RowLimitUnlimited)

	dialog.ShowForm(tr("查询设置"), tr("保存"), tr("取消"), []*widget.FormItem{
		{Text: tr("行数上限（100 - 1000000）"), Widget: entry},
		{Text: "", Widget: unlimited},
	}, func(ok bool) {
		if !ok {
			return
		}
		limit := 0
		if !unlimited.Checked {
			var err error
			limit, err = strconv.Atoi(strings.TrimSpace(entry.Text))
			if err != nil {
				dialog.ShowInformation(tr("提示"), tr("请输入合法数字"), mw.window)
				return
			}
		}
		current, _ := Backend().GetSettings()
		current.QueryRowLimit = limit
		if _, err := Backend().SaveSettings(current); err != nil {
			dialog.ShowError(err, mw.window)
			return
		}
		mw.status.SetText(tr("查询设置已保存"))
	}, mw.window)
}

func (mw *MainWindow) showCustomRefreshDialog() {
	entry := widget.NewEntry()
	entry.SetPlaceHolder(tr("间隔秒数（1 - 86400）"))
	dialog.ShowForm(tr("自定义定时刷新"), tr("应用"), tr("取消"), []*widget.FormItem{
		{Text: tr("秒数"), Widget: entry},
	}, func(ok bool) {
		if !ok {
			return
		}
		sec, err := strconv.Atoi(strings.TrimSpace(entry.Text))
		if err != nil || sec < 1 || sec > 86400 {
			dialog.ShowInformation(tr("提示"), tr("请输入 1 - 86400 之间的整数秒数"), mw.window)
			return
		}
		if mw.autoRefresh != nil {
			mw.onToggleAutoRefresh(0)
		}
		mw.onToggleAutoRefresh(sec)
	}, mw.window)
}

// onToggleAutoRefresh 启动 / 切换 / 停止定时刷新。
// intervalSec 为 0 表示停止；非 0 时无论当前是否运行都会切换到新间隔，并写入 settings.json。
func (mw *MainWindow) onToggleAutoRefresh(intervalSec int) {
	if intervalSec < 0 {
		return
	}
	settings, err := Backend().GetSettings()
	if err == nil {
		settings.RefreshInterval = intervalSec
		if _, err := Backend().SaveSettings(settings); err != nil {
			dialog.ShowError(err, mw.window)
		}
	}

	// 先彻底停掉旧的 ticker 与倒计时，再按新间隔重建。
	if mw.refreshStop != nil {
		close(mw.refreshStop)
		mw.refreshStop = nil
	}
	if mw.autoRefresh != nil {
		mw.autoRefresh.Stop()
		mw.autoRefresh = nil
	}
	mw.stopRefreshCountdown()

	if intervalSec <= 0 {
		mw.refreshIntervalSec = 0
		mw.refreshDeadline = time.Time{}
		mw.status.SetText(tr("定时刷新已停止"))
		return
	}

	duration := time.Duration(intervalSec) * time.Second
	stop := make(chan struct{})
	ticker := time.NewTicker(duration)
	mw.refreshStop = stop
	mw.autoRefresh = ticker
	mw.refreshIntervalSec = intervalSec
	mw.refreshDeadline = time.Now().Add(duration)
	mw.startRefreshCountdown()
	mw.status.SetText(fmt.Sprintf(tr("定时刷新已启用（每 %d 秒）"), intervalSec))
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				fyne.Do(func() {
					mw.refreshDeadline = time.Now().Add(duration)
					mw.updateRefreshCountdownLabel()
				})
				fyne.Do(mw.runAutoRefresh)
			}
		}
	}()
}

// runAutoRefresh 定时触发的查询：无连接或空 SQL 时静默跳过，避免启动时反复弹窗。
func (mw *MainWindow) runAutoRefresh() {
	if mw.activeConnID == "" || strings.TrimSpace(mw.editor.Text) == "" {
		return
	}
	mw.onRunQuery()
}
