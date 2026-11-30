package app

import (
	"strings"
	"image"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type createTableColumnInput struct {
	name, typ, defaultValue, comment widget.Editor
	remove widget.Clickable
}

type createTableFormState struct {
	open bool
	database string
	table, comment, engine, orderBy, partitionBy, primaryKey, settings widget.Editor
	columns []createTableColumnInput
	addColumn, insertSQL, close widget.Clickable
	error string
}

func (s *workspace) openCreateTableForm(database string) {
	f := &s.createTableForm
	f.open, f.database, f.error = true, database, ""
	f.table.SetText("")
	f.comment.SetText("")
	f.engine.SetText("MergeTree")
	f.orderBy.SetText("")
	f.partitionBy.SetText("")
	f.primaryKey.SetText("")
	f.settings.SetText("")
	f.columns = nil
	f.addCreateTableColumn()
}

func (f *createTableFormState) addCreateTableColumn() {
	var c createTableColumnInput
	c.typ.SetText("String")
	f.columns = append(f.columns, c)
}

func (f *createTableFormState) definition() createTableDefinition {
	def := createTableDefinition{
		Database: f.database, Table: strings.TrimSpace(f.table.Text()),
		Comment: f.comment.Text(), Engine: strings.TrimSpace(f.engine.Text()),
		OrderBy: f.orderBy.Text(), PartitionBy: f.partitionBy.Text(),
		PrimaryKey: f.primaryKey.Text(), Settings: f.settings.Text(),
	}
	for _, input := range f.columns {
		def.Columns = append(def.Columns, createTableColumn{
			Name: input.name.Text(), Type: input.typ.Text(),
			Default: input.defaultValue.Text(), Comment: input.comment.Text(),
		})
	}
	return def
}

func (s *workspace) layoutCreateTableForm(gtx layout.Context) layout.Dimensions {
	f := &s.createTableForm
	if !f.open { return layout.Dimensions{} }
	if f.close.Clicked(gtx) { f.open = false; return layout.Dimensions{} }
	if f.addColumn.Clicked(gtx) { f.addCreateTableColumn() }
	if f.insertSQL.Clicked(gtx) {
		sql, err := buildCreateTableSQL(f.definition())
		if err != nil { f.error = err.Error() } else {
			s.queryEditor.SetText(sql + ";")
			s.queryStatus = "已生成建表 SQL，可检查后执行"
			f.open = false
		}
	}
	for i := 0; i < len(f.columns); i++ {
		if f.columns[i].remove.Clicked(gtx) && len(f.columns) > 1 {
			f.columns = append(f.columns[:i], f.columns[i+1:]...)
			break
		}
	}

	field := func(gtx layout.Context, label string, editor *widget.Editor, hint string) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return styledText(s.theme, label, unit.Sp(10), colorTextMuted)(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				w := material.Editor(s.theme, editor, hint)
				w.TextSize = unit.Sp(11)
				w.Color = colorTextPrimary
				w.HintColor = colorTextMuted
				return layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(5)}.Layout(gtx, w.Layout)
			}),
		)
	}
	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: unit.Dp(8)}.Layout(gtx, styledText(s.theme, "可视化创建表 · "+f.database, unit.Sp(15), colorTextPrimary))
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "表名 *", &f.table, "table_name") }),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "表注释", &f.comment, "可选") }),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "引擎", &f.engine, "MergeTree") }),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "ORDER BY", &f.orderBy, "列名或表达式") }),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "PARTITION BY", &f.partitionBy, "分区表达式") }),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "PRIMARY KEY", &f.primaryKey, "主键表达式") }),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return field(gtx, "SETTINGS", &f.settings, "index_granularity = 8192") }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return styledText(s.theme, "字段定义", unit.Sp(12), colorTextPrimary)(gtx) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.smallButton(gtx, &f.addColumn, "＋ 添加字段", false) }),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, func() []layout.FlexChild {
				rows := make([]layout.FlexChild, 0, len(f.columns))
				for i := range f.columns {
					idx := i
					rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						c := &f.columns[idx]
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1.1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "列名", &c.name, "column") }),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "类型", &c.typ, "String / UInt64") }),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "默认值", &c.defaultValue, "可选表达式") }),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "注释", &c.comment, "可选") }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.smallButton(gtx, &c.remove, "删除", len(f.columns) <= 1) }),
						)
					}))
				}
				return rows
			}()...)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			sql, err := buildCreateTableSQL(f.definition())
			if err != nil { f.error = err.Error() } else { f.error = "" }
			if f.error != "" { return styledText(s.theme, "校验提示："+f.error, unit.Sp(10), colorWarning)(gtx) }
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(styledText(s.theme, "SQL 预览", unit.Sp(10), colorTextMuted)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					preview := material.Label(s.theme, unit.Sp(9), sql)
					preview.Color = colorTextSecondary
					preview.MaxLines = 8
					return preview.Layout(gtx)
				}),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return styledText(s.theme, "先生成 SQL 到编辑器，再确认并执行", unit.Sp(10), colorTextMuted)(gtx) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.smallButton(gtx, &f.close, "取消", false) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.primaryButton(gtx, &f.insertSQL, "生成到编辑器", false) }),
			)
		}),
	}
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		maxW, maxH := gtx.Dp(unit.Dp(1040)), gtx.Dp(unit.Dp(720))
		if maxW > gtx.Constraints.Max.X-24 { maxW = gtx.Constraints.Max.X-24 }
		if maxH > gtx.Constraints.Max.Y-24 { maxH = gtx.Constraints.Max.Y-24 }
		gtx.Constraints.Min = image.Pt(maxW, maxH)
		gtx.Constraints.Max = image.Pt(maxW, maxH)
		return s.card(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(16), Bottom: unit.Dp(16), Left: unit.Dp(18), Right: unit.Dp(18)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
			})
		})
	})
}
