package fyneapp

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// showCreateTableDialog 可视化建表向导：表名/引擎/ORDER BY/分区/列定义 + 实时 SQL 预览。
func (mw *MainWindow) showCreateTableDialog(database string) {
	if mw.activeConnID == "" {
		dialog.ShowInformation(tr("提示"), tr("请先选择一个连接"), mw.window)
		return
	}

	dbEntry := widget.NewEntry()
	dbEntry.SetText(database)
	tableEntry := widget.NewEntry()
	tableEntry.SetPlaceHolder(tr("表名"))
	commentEntry := widget.NewEntry()
	engineSelect := widget.NewSelect(clickhouseEngines, func(_ string) {})
	engineSelect.Selected = "MergeTree"
	orderByEntry := widget.NewEntry()
	orderByEntry.SetPlaceHolder(tr("如 id, created_at（MergeTree 系列可留空）"))
	partitionEntry := widget.NewEntry()
	primaryKeyEntry := widget.NewEntry()
	settingsEntry := widget.NewEntry()

	var columnRows []*ddlColumnRow
	columnsBox := container.NewVBox()

	preview := widget.NewLabel("")
	preview.Wrapping = fyne.TextWrapWord
	updatePreview := func() {
		def := createTableDef{
			Database: dbEntry.Text, Table: strings.TrimSpace(tableEntry.Text),
			Comment: commentEntry.Text, Engine: engineSelect.Selected,
			OrderBy: orderByEntry.Text, PartitionBy: partitionEntry.Text,
			PrimaryKey: primaryKeyEntry.Text, Settings: settingsEntry.Text,
		}
		for _, row := range columnRows {
			def.Columns = append(def.Columns, ddlColumn{
				Name: strings.TrimSpace(row.name.Text), Type: row.typeSelect.Selected,
				Default: row.defaultEntry.Text, Comment: row.commentEntry.Text,
			})
		}
		sql := buildCreateTableSQL(def)
		if sql == "" {
			preview.SetText(tr("请填写表名和至少一个列"))
		} else {
			preview.SetText(sql)
		}
	}

	addColumnRow := func() {
		row := newDDLColumnRow()
		columnRows = append(columnRows, row)
		row.remove.OnTapped = func() {
			for i, r := range columnRows {
				if r == row {
					columnRows = append(columnRows[:i], columnRows[i+1:]...)
					break
				}
			}
			columnsBox.Remove(row.widget())
			updatePreview()
		}
		columnsBox.Add(row.widget())
		updatePreview()
	}
	addColumnRow()

	for _, e := range []*widget.Entry{dbEntry, tableEntry, commentEntry, orderByEntry, partitionEntry, primaryKeyEntry, settingsEntry} {
		oldChanged := e.OnChanged
		e.OnChanged = func(s string) {
			if oldChanged != nil {
				oldChanged(s)
			}
			updatePreview()
		}
	}
	engineSelect.OnChanged = func(string) { updatePreview() }
	updatePreview()

	form := container.NewVBox(
		widget.NewLabel(tr("数据库")), dbEntry,
		widget.NewLabel(tr("表名")), tableEntry,
		widget.NewLabel(tr("表注释")), commentEntry,
		widget.NewLabel(tr("引擎")), engineSelect,
		widget.NewLabel("ORDER BY"), orderByEntry,
		widget.NewLabel("PARTITION BY"), partitionEntry,
		widget.NewLabel("PRIMARY KEY"), primaryKeyEntry,
		widget.NewLabel("SETTINGS"), settingsEntry,
		widget.NewSeparator(),
		widget.NewLabelWithStyle(tr("列定义"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		columnsBox,
		widget.NewButton(tr("+ 添加列"), addColumnRow),
		widget.NewSeparator(),
		widget.NewLabelWithStyle(tr("SQL 预览"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		preview,
	)

	content := container.NewBorder(nil, nil, nil, nil, container.NewScroll(form))
	d := dialog.NewCustomConfirm(tr("可视化建表"), tr("执行建表"), tr("取消"), content, func(ok bool) {
		if !ok {
			return
		}
		sql := buildCreateTableSQL(createTableDef{
			Database: strings.TrimSpace(dbEntry.Text), Table: strings.TrimSpace(tableEntry.Text),
			Comment: commentEntry.Text, Engine: engineSelect.Selected,
			OrderBy: orderByEntry.Text, PartitionBy: partitionEntry.Text,
			PrimaryKey: primaryKeyEntry.Text, Settings: settingsEntry.Text,
			Columns: func() []ddlColumn {
				var cols []ddlColumn
				for _, row := range columnRows {
					cols = append(cols, ddlColumn{Name: strings.TrimSpace(row.name.Text), Type: row.typeSelect.Selected, Default: row.defaultEntry.Text, Comment: row.commentEntry.Text})
				}
				return cols
			}(),
		})
		if sql == "" {
			dialog.ShowInformation(tr("提示"), tr("请填写表名和至少一个列名/类型"), mw.window)
			return
		}
		mw.executeDDL(sql, tr("建表成功"))
	}, mw.window)
	d.Resize(fyne.NewSize(620, 620))
	d.Show()
}

type ddlColumnRow struct {
	name         *widget.Entry
	typeSelect   *widget.Select
	defaultEntry *widget.Entry
	commentEntry *widget.Entry
	remove       *widget.Button
}

func newDDLColumnRow() *ddlColumnRow {
	r := &ddlColumnRow{
		name:         widget.NewEntry(),
		typeSelect:   widget.NewSelect(clickhouseTypes, nil),
		defaultEntry: widget.NewEntry(),
		commentEntry: widget.NewEntry(),
		remove:       widget.NewButton("✕", nil),
	}
	r.name.SetPlaceHolder(tr("列名"))
	r.typeSelect.Selected = "String"
	r.defaultEntry.SetPlaceHolder(tr("默认值（可选）"))
	r.commentEntry.SetPlaceHolder(tr("注释（可选）"))
	return r
}

func (r *ddlColumnRow) widget() fyne.CanvasObject {
	return container.NewHBox(
		container.NewGridWrap(fyne.NewSize(110, r.name.MinSize().Height), r.name),
		container.NewGridWrap(fyne.NewSize(170, r.typeSelect.MinSize().Height), r.typeSelect),
		container.NewGridWrap(fyne.NewSize(110, r.defaultEntry.MinSize().Height), r.defaultEntry),
		container.NewGridWrap(fyne.NewSize(110, r.commentEntry.MinSize().Height), r.commentEntry),
		r.remove,
	)
}

// showEditTableDialog 可视化编辑表：加载当前列，支持改类型/默认值/注释、重命名、删除、新增列。
func (mw *MainWindow) showEditTableDialog(database, table string) {
	if mw.activeConnID == "" {
		return
	}
	cols, err := Backend().GetTableSchema(mw.activeConnID, database, table)
	if err != nil || len(cols) == 0 {
		dialog.ShowError(fmt.Errorf(tr("无法加载表结构: %v"), err), mw.window)
		return
	}

	type editRow struct {
		original   string
		newName    *widget.Entry
		newType    *widget.Entry
		newDefault *widget.Entry
		newComment *widget.Entry
		dropCheck  *widget.Check
	}
	var rows []*editRow
	rowsBox := container.NewVBox()
	for _, c := range cols {
		r := &editRow{
			original:   c.Name,
			newName:    widget.NewEntry(),
			newType:    widget.NewEntry(),
			newDefault: widget.NewEntry(),
			newComment: widget.NewEntry(),
			dropCheck:  widget.NewCheck(tr("删除"), nil),
		}
		r.newName.SetText(c.Name)
		r.newType.SetText(c.Type)
		r.newDefault.SetText("")
		r.newComment.SetText(c.Comment)
		rows = append(rows, r)
		rowsBox.Add(container.NewHBox(
			container.NewGridWrap(fyne.NewSize(110, r.newName.MinSize().Height), r.newName),
			container.NewGridWrap(fyne.NewSize(130, r.newType.MinSize().Height), r.newType),
			container.NewGridWrap(fyne.NewSize(90, r.newDefault.MinSize().Height), r.newDefault),
			container.NewGridWrap(fyne.NewSize(110, r.newComment.MinSize().Height), r.newComment),
			r.dropCheck,
		))
	}

	addName := widget.NewEntry()
	addType := widget.NewSelect(clickhouseTypes, nil)
	addType.Selected = "String"
	addRow := container.NewHBox(
		container.NewGridWrap(fyne.NewSize(110, addName.MinSize().Height), addName),
		container.NewGridWrap(fyne.NewSize(170, addType.MinSize().Height), addType),
	)

	preview := widget.NewLabel("")
	preview.Wrapping = fyne.TextWrapWord
	buildChanges := func() []alterChange {
		var changes []alterChange
		for _, r := range rows {
			if r.dropCheck.Checked {
				changes = append(changes, alterChange{Kind: "drop", Column: r.original})
				continue
			}
			if r.newName.Text != "" && r.newName.Text != r.original {
				changes = append(changes, alterChange{Kind: "rename", Column: r.original, NewName: r.newName.Text})
			}
			if r.newType.Text != "" {
				changes = append(changes, alterChange{Kind: "modify", Column: r.original, NewType: r.newType.Text, NewComment: r.newComment.Text})
			}
		}
		if strings.TrimSpace(addName.Text) != "" {
			changes = append(changes, alterChange{Kind: "add", Column: strings.TrimSpace(addName.Text), NewType: addType.Selected})
		}
		return changes
	}
	updatePreview := func() {
		stmts := buildAlterTableSQL(database, table, buildChanges())
		if len(stmts) == 0 {
			preview.SetText(tr("无变更"))
		} else {
			preview.SetText(strings.Join(stmts, ";\n"))
		}
	}

	content := container.NewVBox(
		widget.NewLabelWithStyle(tr("列定义（名称 / 类型 / 默认值 / 注释 / 删除）"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		rowsBox,
		widget.NewSeparator(),
		widget.NewLabelWithStyle(tr("新增列（名称 / 类型）"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		addRow,
		widget.NewSeparator(),
		widget.NewLabelWithStyle(tr("ALTER 预览"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		preview,
	)
	for _, r := range rows {
		for _, e := range []*widget.Entry{r.newName, r.newType, r.newDefault, r.newComment} {
			old := e.OnChanged
			e.OnChanged = func(s string) {
				if old != nil {
					old(s)
				}
				updatePreview()
			}
		}
		r.dropCheck.OnChanged = func(bool) { updatePreview() }
	}
	addName.OnChanged = func(string) { updatePreview() }
	addType.OnChanged = func(string) { updatePreview() }
	updatePreview()

	d := dialog.NewCustomConfirm(tr("编辑表结构"), tr("执行变更"), tr("取消"), container.NewScroll(content), func(ok bool) {
		if !ok {
			return
		}
		stmts := buildAlterTableSQL(database, table, buildChanges())
		if len(stmts) == 0 {
			dialog.ShowInformation(tr("提示"), tr("没有需要执行的变更"), mw.window)
			return
		}
		if _, err := Backend().ExecuteBatch(mw.activeConnID, stmts); err != nil {
			dialog.ShowError(err, mw.window)
			return
		}
		mw.status.SetText(fmt.Sprintf(tr("已执行 %d 条 ALTER 语句"), len(stmts)))
		mw.onRefreshSidebar()
	}, mw.window)
	d.Resize(fyne.NewSize(700, 620))
	d.Show()
}

// executeDDL 执行建表/改表 DDL 并刷新侧边栏。
func (mw *MainWindow) executeDDL(sql, successMsg string) {
	if _, err := Backend().Execute(mw.activeConnID, sql); err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.status.SetText(successMsg)
	mw.editor.SetText(sql)
	mw.onRefreshSidebar()
}
