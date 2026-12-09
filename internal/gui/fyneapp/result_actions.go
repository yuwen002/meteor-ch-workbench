package fyneapp

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/yuwen002/meteor-ch-workbench/internal/clickhouse"
	"strconv"
	"strings"
)

func (mw *MainWindow) onCellEdit(col, row int) {
	res := mw.resultTable.Result()
	if res == nil || row < 0 || row >= len(res.Rows) || col < 0 || col >= len(res.Columns) {
		return
	}
	tableEntry := widget.NewEntry()
	tableEntry.SetText(mw.guessTargetTable())

	colLabel := res.Columns[col].Name
	var oldVal string
	if col < len(res.Rows[row]) {
		oldVal = cellToString(res.Rows[row][col])
	}
	valEntry := widget.NewEntry()
	valEntry.SetText(oldVal)

	typeEntry := widget.NewSelect([]string{tr("自动"), tr("字符串"), tr("数值"), tr("日期时间")}, nil)
	typeEntry.Selected = tr("自动")

	// 定位列：默认自动（主键 → 唯一列 → 全列），可由用户手动指定。
	keyChoices := []string{tr("自动（主键 / 唯一列 / 全列）")}
	for _, c := range res.Columns {
		keyChoices = append(keyChoices, c.Name)
	}
	keySelect := widget.NewSelect(keyChoices, nil)
	keySelect.Selected = keyChoices[0]
	strategyLabel := widget.NewLabel("")
	updateStrategy := func() {
		manual := ""
		if keySelect.Selected != keyChoices[0] {
			manual = keySelect.Selected
		}
		strategyLabel.SetText(mw.describeKeyStrategy(row, manual == "", manual))
	}
	updateStrategy()
	keySelect.OnChanged = func(selected string) {
		updateStrategy()
		if selected == keyChoices[0] {
			mw.manualKeyCol = ""
		} else {
			mw.manualKeyCol = selected
		}
		mw.refreshKeyBadge()
	}

	// 生成当前编辑对应的 UPDATE 语句；"查看 SQL" 与提交共用，确保预览与实际执行一致。
	buildSQL := func() (string, bool) {
		if tableEntry.Text == "" {
			return "", false
		}
		newVal := strings.TrimSpace(valEntry.Text)
		valueSQL := sqlLiteralValueForEdit(newVal, typeEntry.Selected)
		where := mw.buildWhereClause(res, row, keySelect.Selected == keyChoices[0], keySelect.Selected)
		if where == "" {
			return "", false
		}
		return fmt.Sprintf("ALTER TABLE %s UPDATE %s = %s WHERE %s SETTINGS mutations_sync = 2",
			tableEntry.Text, quoteColumn(colLabel), valueSQL, where), true
	}
	viewSQLBtn := widget.NewButton(tr("查看 SQL"), func() {
		sql, ok := buildSQL()
		if !ok {
			dialog.ShowInformation(tr("提示"), tr("无法生成 WHERE 条件，请检查定位列"), mw.window)
			return
		}
		mw.showDraggableSQLPopup(tr("生成的 UPDATE 语句"), sql, nil)
	})

	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf(tr("修改 %s"), colLabel)),
		widget.NewForm(
			&widget.FormItem{Text: tr("目标表"), Widget: tableEntry},
			&widget.FormItem{Text: tr("新值"), Widget: valEntry},
			&widget.FormItem{Text: tr("值类型"), Widget: typeEntry},
			&widget.FormItem{Text: tr("定位列"), Widget: keySelect},
		),
		strategyLabel,
		viewSQLBtn,
	)

	dlg := dialog.NewCustomConfirm(tr("编辑单元格"), tr("加入待提交"), tr("取消"), content, func(ok bool) {
		if !ok || tableEntry.Text == "" {
			return
		}
		newVal := strings.TrimSpace(valEntry.Text)
		if newVal == oldVal {
			return // 值未变化，不入队
		}
		sql, built := buildSQL()
		if !built {
			dialog.ShowInformation(tr("提示"), tr("无法生成 WHERE 条件，请检查定位列"), mw.window)
			return
		}
		mw.addPendingEdit(pendingEdit{
			row: row, col: col, oldValue: oldVal, newValue: newVal,
			table: tableEntry.Text, column: colLabel, sql: sql,
		})
		mw.status.SetText(fmt.Sprintf(tr("已加入待提交（%d 项）"), len(mw.pendingEdits)))
	}, mw.window)
	dlg.Resize(fyne.NewSize(480, 300))
	dlg.Show()
}

// addPendingEdit 加入待提交队列；同一单元格重复编辑时替换旧记录。
func (mw *MainWindow) addPendingEdit(edit pendingEdit) {
	for i := range mw.pendingEdits {
		if mw.pendingEdits[i].row == edit.row && mw.pendingEdits[i].col == edit.col {
			mw.pendingEdits[i] = edit
			mw.updatePendingBar()
			return
		}
	}
	mw.pendingEdits = append(mw.pendingEdits, edit)
	mw.updatePendingBar()
}

// updatePendingBar 刷新待提交条显示。
func (mw *MainWindow) updatePendingBar() {
	n := len(mw.pendingEdits)
	if mw.pendingLabel != nil {
		mw.pendingLabel.SetText(fmt.Sprintf(mw.tr.PendingFmt, n))
	}
	if mw.resultTable != nil {
		mw.resultTable.SetPendingEdits(mw.pendingEdits)
	}
	if mw.pendingBar == nil {
		return
	}
	if n > 0 {
		mw.pendingBar.Show()
	} else {
		mw.pendingBar.Hide()
	}
}

// discardPendingEdits 清空待提交队列（撤销所有未应用的修改）。
func (mw *MainWindow) discardPendingEdits() {
	if len(mw.pendingEdits) == 0 {
		return
	}
	n := len(mw.pendingEdits)
	mw.pendingEdits = nil
	mw.updatePendingBar()
	mw.status.SetText(fmt.Sprintf(tr("已撤销 %d 项待提交修改"), n))
}

// fillPendingEditsToEditor 把待提交的 ALTER 语句填入编辑器，供手动检查/执行。
func (mw *MainWindow) fillPendingEditsToEditor() {
	if len(mw.pendingEdits) == 0 {
		return
	}
	stmts := make([]string, 0, len(mw.pendingEdits))
	for _, p := range mw.pendingEdits {
		stmts = append(stmts, p.sql)
	}
	mw.editor.SetText(strings.Join(stmts, "\n"))
	mw.status.SetText(fmt.Sprintf(tr("已将 %d 条 ALTER 语句填入编辑器"), len(stmts)))
}

// applyPendingEdits 批量应用待提交修改，失败项保留在队列中。
func (mw *MainWindow) applyPendingEdits() {
	if len(mw.pendingEdits) == 0 {
		return
	}
	if mw.activeConnID == "" {
		dialog.ShowInformation(tr("提示"), tr("请先选择连接"), mw.window)
		return
	}
	stmts := make([]string, 0, len(mw.pendingEdits))
	for _, p := range mw.pendingEdits {
		stmts = append(stmts, p.sql)
	}
	preview := strings.Join(stmts, "\n")
	if len(preview) > 1600 {
		preview = preview[:1600] + tr("\n...（更多语句已省略）")
	}
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf(tr("即将执行 %d 条 ALTER UPDATE："), len(stmts))),
		widget.NewLabel(preview),
	)
	dlg := dialog.NewCustomConfirm(tr("应用待提交修改"), tr("应用"), tr("取消"),
		container.NewScroll(content), func(ok bool) {
			if !ok {
				return
			}
			res, err := Backend().ExecuteBatch(mw.activeConnID, stmts)
			if err != nil {
				dialog.ShowError(fmt.Errorf(tr("应用失败：%w"), err), mw.window)
				mw.status.SetText(tr("应用失败"))
				return
			}
			// 只移除执行成功的项，失败/跳过的项留在待提交条里，便于修正后重试。
			keep := make([]pendingEdit, 0)
			for i, st := range res.Statements {
				if st.Error != "" && i < len(mw.pendingEdits) {
					keep = append(keep, mw.pendingEdits[i])
				}
			}
			if len(res.Statements) == 0 && res.Failed == 0 {
				keep = nil // 后端没返回逐条结果时按全部成功处理
			}
			mw.pendingEdits = keep
			mw.updatePendingBar()
			if res.Failed > 0 {
				dialog.ShowInformation(tr("部分失败"), fmt.Sprintf(tr("成功 %d 项，失败 %d 项；失败项已保留在待提交队列。"), res.Ok, res.Failed), mw.window)
			} else {
				mw.status.SetText(fmt.Sprintf(tr("已应用 %d 项修改（%.1fms）"), res.Ok, res.ElapsedMs))
			}
			mw.onRunQuery() // 刷新结果，反映已应用的修改
		}, mw.window)
	dlg.Resize(fyne.NewSize(720, 420))
	dlg.Show()
}

// describeKeyStrategy 描述当前定位列策略（用于 UI 提示与右键菜单顶部说明）。
// 直接复用 keyColumnIndices，保证提示与实际生成的 WHERE 条件一致。
func (mw *MainWindow) describeKeyStrategy(rowIdx int, automatic bool, manual string) string {
	if !automatic {
		return fmt.Sprintf(tr("定位策略：手动指定列 %s"), quoteColumn(manual))
	}
	res := mw.resultTable.Result()
	if res == nil || len(res.Columns) == 0 {
		return tr("定位策略：无可用列")
	}
	for _, c := range res.Columns {
		if c.IsPrimary {
			return tr("定位策略：主键（自动）")
		}
	}
	// 无主键时看是否能找到唯一列；否则退化为全部列。
	indices := mw.keyColumnIndices(res, rowIdx, true, "")
	if len(indices) == 1 && len(indices) < len(res.Columns) {
		return tr("定位策略：唯一列（自动）")
	}
	return tr("定位策略：全部列（自动）")
}

// keyColumnIndices 按定位策略返回定位列的原始索引集合。
// 手动模式只用指定列；自动模式优先主键，其次第一个非空且全结果集唯一的列，最后退化为全部列。
// row 为 -1 时跳过「唯一列」判断（用于表头徽标，与具体行无关）。
func (mw *MainWindow) keyColumnIndices(res *clickhouse.QueryResult, row int, automatic bool, manual string) []int {
	if res == nil {
		return nil
	}
	var indices []int
	if !automatic {
		for i, c := range res.Columns {
			if c.Name == manual {
				indices = append(indices, i)
				break
			}
		}
		return indices
	}
	// 优先主键列
	for i, c := range res.Columns {
		if c.IsPrimary {
			indices = append(indices, i)
		}
	}
	// 否则找第一个非空且在该结果集中值唯一的列（近似）
	if len(indices) == 0 && row >= 0 && row < len(res.Rows) && len(res.Rows) > 0 {
		rowData := res.Rows[row]
		for i := range res.Columns {
			if i >= len(rowData) || rowData[i] == nil {
				continue
			}
			val := cellToString(rowData[i])
			unique := true
			for j, other := range res.Rows {
				if j == row { // 跳过当前行，否则值总等于自己，unique 永远为 false
					continue
				}
				if i < len(other) && cellToString(other[i]) == val {
					unique = false
					break
				}
			}
			if unique {
				indices = []int{i}
				break
			}
		}
	}
	// 退化：全部列（表头徽标场景不标记全列，避免整表都显示 KEY）
	if len(indices) == 0 && row >= 0 {
		for i := range res.Columns {
			indices = append(indices, i)
		}
	}
	return indices
}

// refreshKeyBadge 根据当前定位策略刷新表头 KEY 徽标。
func (mw *MainWindow) refreshKeyBadge() {
	res := mw.resultTable.Result()
	if res == nil {
		return
	}
	automatic := mw.manualKeyCol == ""
	mw.resultTable.SetKeyColumns(mw.keyColumnIndices(res, -1, automatic, mw.manualKeyCol))
}

// buildWhereClause 按定位策略生成 WHERE 条件。
func (mw *MainWindow) buildWhereClause(res *clickhouse.QueryResult, row int, automatic bool, manual string) string {
	if row < 0 || row >= len(res.Rows) {
		return ""
	}
	rowData := res.Rows[row]
	indices := mw.keyColumnIndices(res, row, automatic, manual)
	var parts []string
	for _, i := range indices {
		if i >= len(rowData) {
			continue
		}
		parts = append(parts, quoteColumn(res.Columns[i].Name)+" = "+sqlLiteral(rowData[i]))
	}
	return strings.Join(parts, " AND ")
}

func sqlLiteralValueForEdit(text, kind string) string {
	switch kind {
	case tr("数值"):
		return text
	case tr("日期时间"):
		return "toDateTime('" + strings.ReplaceAll(text, "'", "''") + "')"
	case tr("字符串"):
		return escapeSQLString(text)
	default:
		// 自动：数字字面量不加引号
		if _, err := strconv.ParseFloat(text, 64); err == nil {
			return text
		}
		return escapeSQLString(text)
	}
}

// showFilterDialog 按值过滤浮层：选择操作符 + 生成 WHERE 条件重跑。标题栏可拖动。
func (mw *MainWindow) showFilterDialog(colName string, value interface{}, currentSQL string) {
	opSelect := widget.NewSelect([]string{"=", "!=", ">", ">=", "<", "<=", "LIKE", "NOT LIKE"}, nil)
	opSelect.Selected = "="
	valueEntry := widget.NewEntry()
	valueEntry.SetText(cellToString(value))

	apply := func() {
		var op filterOp
		for _, item := range filterOpLabels {
			if item.label == opSelect.Selected {
				op = item.op
				break
			}
		}
		expr := filterExpression(colName, op, strings.TrimSpace(valueEntry.Text), false)
		rewritten := appendWhere(currentSQL, []string{expr})
		mw.applySQLRewrite(rewritten, fmt.Sprintf(tr("已按 %s 过滤"), colName))
	}

	canvas := mw.window.Canvas()
	if canvas == nil {
		return
	}
	form := widget.NewForm(
		&widget.FormItem{Text: tr("操作符"), Widget: opSelect},
		&widget.FormItem{Text: tr("值"), Widget: valueEntry},
	)
	var popup *widget.PopUp
	handle := newPopupDragHandle(fmt.Sprintf(tr("按 %s 过滤"), colName), canvas, func() *widget.PopUp { return popup })
	applyBtn := widget.NewButton(tr("应用"), func() {
		popup.Hide()
		apply()
	})
	cancelBtn := widget.NewButton(tr("取消"), func() { popup.Hide() })
	body := container.NewVBox(
		form,
		container.NewHBox(layout.NewSpacer(), cancelBtn, applyBtn),
	)
	content := container.NewBorder(handle, nil, nil, nil, body)
	popup = widget.NewPopUp(content, canvas)
	popup.Resize(fyne.NewSize(420, 180))
	cs := canvas.Size()
	ps := popup.Size()
	x := (cs.Width - ps.Width) / 2
	y := (cs.Height - ps.Height) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	popup.ShowAtPosition(fyne.NewPos(x, y))
}

func (mw *MainWindow) onResultTableRightClick(col, row int, pos fyne.Position) {
	res := mw.resultTable.Result()
	if res == nil {
		return
	}
	if row < 0 || row >= len(res.Rows) || col < 0 || col >= len(res.Columns) {
		return
	}

	cellVal := cellToString(res.Rows[row][col])
	rowTSV := rowToTSV(res.Rows[row])
	tableName := mw.guessTargetTable()
	insertSQL := buildInsertSQL(res.Columns, res.Rows[row], tableName)
	colName := res.Columns[col].Name
	currentSQL := mw.editor.Text

	clipboard := mw.window.Clipboard()

	// 菜单顶部说明当前编辑定位策略（主键 / 唯一列 / 全列 / 手动）。
	strategyTip := mw.describeKeyStrategy(row, mw.manualKeyCol == "", mw.manualKeyCol)

	menu := fyne.NewMenu("",
		fyne.NewMenuItem(strategyTip, nil),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(tr("复制单元格"), func() {
			clipboard.SetContent(cellVal)
			mw.showToast(tr("已复制单元格"))
		}),
		fyne.NewMenuItem(tr("复制为 SQL 字面量"), func() {
			clipboard.SetContent(sqlLiteral(res.Rows[row][col]))
			mw.showToast(tr("已复制 SQL 字面量"))
		}),
		fyne.NewMenuItem(tr("复制此列名"), func() {
			clipboard.SetContent(colName)
			mw.showToast(tr("已复制列名"))
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(tr("复制整行 (TSV)"), func() {
			clipboard.SetContent(rowTSV)
			mw.showToast(tr("已复制整行"))
		}),
		fyne.NewMenuItem(tr("复制整行 (INSERT)"), func() {
			clipboard.SetContent(insertSQL)
			mw.showToast(tr("已复制 INSERT"))
		}),
		fyne.NewMenuItem(tr("复制全部为 INSERT"), func() {
			sql := buildInsertAllSQL(mw.resultTable, tableName)
			if sql == "" {
				return
			}
			clipboard.SetContent(sql)
			mw.showToast(fmt.Sprintf(tr("已复制全部 %d 行为 INSERT"), len(res.Rows)))
		}),
		fyne.NewMenuItem(tr("复制列名（逗号分隔）"), func() {
			names := make([]string, 0, len(res.Columns))
			for _, c := range mw.resultTable.VisibleColumns() {
				names = append(names, c.Name)
			}
			clipboard.SetContent(strings.Join(names, ", "))
			mw.showToast(tr("已复制全部列名"))
		}),
		fyne.NewMenuItem(tr("复制此列全部值"), func() {
			var vals []string
			for _, r := range res.Rows {
				if col < len(r) {
					vals = append(vals, cellToString(r[col]))
				}
			}
			clipboard.SetContent(strings.Join(vals, "\n"))
			mw.status.SetText(fmt.Sprintf(tr("已复制 %d 个值"), len(vals)))
			mw.showToast(fmt.Sprintf(tr("已复制 %d 个值"), len(vals)))
		}),
		fyne.NewMenuItem(tr("复制此列去重值"), func() {
			seen := make(map[string]bool)
			var vals []string
			for _, r := range res.Rows {
				if col < len(r) {
					v := cellToString(r[col])
					if !seen[v] {
						seen[v] = true
						vals = append(vals, v)
					}
				}
			}
			clipboard.SetContent(strings.Join(vals, "\n"))
			mw.status.SetText(fmt.Sprintf(tr("已复制 %d 个去重值"), len(vals)))
			mw.showToast(fmt.Sprintf(tr("已复制 %d 个去重值"), len(vals)))
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(fmt.Sprintf(tr("按 %s 升序"), colName), func() {
			mw.applySQLRewrite(appendSort(currentSQL, []sortCondition{{Column: colName}}), fmt.Sprintf(tr("已按 %s 升序"), colName))
		}),
		fyne.NewMenuItem(fmt.Sprintf(tr("按 %s 降序"), colName), func() {
			mw.applySQLRewrite(appendSort(currentSQL, []sortCondition{{Column: colName, Desc: true}}), fmt.Sprintf(tr("已按 %s 降序"), colName))
		}),
		fyne.NewMenuItem(tr("按此值过滤..."), func() {
			mw.showFilterDialog(colName, res.Rows[row][col], currentSQL)
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(tr("隐藏此列"), func() {
			if !mw.resultTable.ToggleColumnHidden(col) {
				dialog.ShowInformation(tr("提示"), tr("至少需要保留一列可见"), mw.window)
			}
		}),
		fyne.NewMenuItem(tr("改写 SQL 删除此列"), func() {
			dialog.ShowConfirm(tr("改写 SQL"), fmt.Sprintf(tr("从 SELECT 投影中删除列 %q 并重新执行？"), colName), func(ok bool) {
				if !ok {
					return
				}
				// 简化实现：在 SELECT 后显式列出除该列外的可见列
				var names []string
				for ci, c := range res.Columns {
					if ci != col {
						names = append(names, quoteColumn(c.Name))
					}
				}
				rewritten := rewriteSelectProjection(currentSQL, names)
				mw.applySQLRewrite(rewritten, fmt.Sprintf(tr("已从 SQL 删除列 %s"), colName))
			}, mw.window)
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(fmt.Sprintf(tr("在编辑器生成 UPDATE（%s）"), colName), func() {
			var whereParts []string
			for ci, cv := range res.Rows[row] {
				whereParts = append(whereParts, fmt.Sprintf("`%s` = %s", res.Columns[ci].Name, sqlLiteral(cv)))
			}
			sql := fmt.Sprintf(tr("ALTER TABLE `%s` UPDATE `%s` = <新值> WHERE %s"), tableName, colName, strings.Join(whereParts, " AND "))
			mw.editor.SetText(sql)
		}),
	)

	widget.ShowPopUpMenuAtPosition(menu, mw.window.Canvas(), pos)
}

func (mw *MainWindow) guessTargetTable() string {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return ""
	}
	sql := strings.ToUpper(strings.TrimSpace(mw.tabs[mw.activeIdx].SQL))
	idx := strings.Index(sql, "FROM ")
	if idx < 0 {
		idx = strings.Index(sql, "JOIN ")
	}
	if idx < 0 {
		return ""
	}
	rest := mw.tabs[mw.activeIdx].SQL[idx+5:]
	rest = strings.TrimSpace(rest)
	end := len(rest)
	for i, c := range rest {
		if c == ' ' || c == '\n' || c == '\r' || c == ';' {
			end = i
			break
		}
	}
	if end == 0 {
		return ""
	}
	return rest[:end]
}
