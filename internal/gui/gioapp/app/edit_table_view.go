package app

import (
	"image"
	"strconv"
	"strings"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

func (s *workspace) openEditTableForm(database, table string) {
	f := &s.editTableForm
	if f.applying { return }
	f.open, f.connectionID, f.database, f.table = true, s.selectedID, database, table
	f.loading, f.error, f.confirmDrop = true, "", false
	f.columns, f.added = nil, nil
	if database == s.selectedDatabase && table == s.selectedTable && len(s.columns) > 0 {
		f.load(database, table, s.columns)
		return
	}
	s.loadTableSchema(table)
}

func (s *workspace) layoutEditTableForm(gtx layout.Context) layout.Dimensions {
	f := &s.editTableForm
	if !f.open { return layout.Dimensions{} }
	if f.close.Clicked(gtx) && !f.applying { f.open = false; return layout.Dimensions{} }
	if f.addColumn.Clicked(gtx) && !f.loading && !f.applying { f.appendColumn() }
	if f.apply.Clicked(gtx) && !f.loading && !f.applying {
		s.applyEditTableChanges()
	}
	if f.insertSQL.Clicked(gtx) && !f.loading && !f.applying {
		changes, err := f.changes()
		if err != nil {
			f.error = err.Error()
		} else if f.hasDrops() && !f.confirmDrop {
			f.confirmDrop = true
			f.error = "检测到删除字段操作。请再次点击确认；DROP COLUMN 会删除该字段及其数据。"
		} else {
			statements, buildErr := buildAlterTableSQL(f.database, f.table, changes)
			if buildErr != nil {
				f.error = buildErr.Error()
			} else {
				s.queryEditor.SetText("-- 表结构变更预览：请检查 SQL 后手动执行\n" + strings.Join(statements, ";\n") + ";")
				s.queryStatus = "已生成 ALTER SQL 到编辑器；未自动执行"
				f.open = false
			}
		}
	}
	if !f.hasDrops() { f.confirmDrop = false }
	if f.applying { f.error = "正在逐条执行 ALTER；请勿关闭窗口或切换连接。" }

	field := func(gtx layout.Context, label string, editor *widget.Editor, hint string) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(styledText(s.theme, label, unit.Sp(9), colorTextMuted)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				w := material.Editor(s.theme, editor, hint)
				w.TextSize = unit.Sp(10)
				w.Color = colorTextPrimary
				w.HintColor = colorTextMuted
				return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(3)}.Layout(gtx, w.Layout)
			}),
		)
	}
	children := []layout.FlexChild{
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return styledText(s.theme, "编辑表结构 · "+f.database+"."+f.table, unit.Sp(14), colorTextPrimary)(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.smallButton(gtx, &f.close, "关闭", false) }),
			)
		}),
		layout.Rigid(s.divider),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if f.loading { return styledText(s.theme, "正在读取表结构…", unit.Sp(11), colorTextMuted)(gtx) }
			if f.applying { return styledText(s.theme, "正在应用表结构变更…", unit.Sp(11), colorWarning)(gtx) }
			return styledText(s.theme, "修改现有字段名称、类型、默认值和注释；删除字段需二次确认。", unit.Sp(10), colorTextMuted)(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if f.loading || len(f.columns) == 0 { return layout.Dimensions{} }
			return styledText(s.theme, "现有字段（"+formatCount(len(f.columns))+"）", unit.Sp(11), colorTextPrimary)(gtx)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if f.loading { return layout.Dimensions{} }
			f.columnList.Axis = layout.Vertical
			return material.List(s.theme, &f.columnList).Layout(gtx, len(f.columns), func(gtx layout.Context, index int) layout.Dimensions {
				column := &f.columns[index]
				if column.dropToggle.Clicked(gtx) {
					column.drop = !column.drop
					f.confirmDrop = false
					f.error = ""
				}
				return layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(3)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return s.surface(gtx, colorSurfaceSubtle, radiusS, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(6)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									label := "保留"
									if column.drop { label = "☑ 标记删除（DROP）" } else { label = "□ 保留字段" }
									return s.smallButton(gtx, &column.dropToggle, label, false)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "列名", &column.name, "column_name") }),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "类型", &column.typ, "String") }),
									)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "默认值表达式", &column.defaultValue, "表达式；留空移除") }),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "注释", &column.comment, "可选") }),
									)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if column.original.DefaultKind == "" { return layout.Dimensions{} }
									return styledText(s.theme, "原默认类型："+column.original.DefaultKind, unit.Sp(9), colorTextMuted)(gtx)
								}),
							)
						})
					})
				})
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return styledText(s.theme, "新增字段", unit.Sp(11), colorTextPrimary)(gtx) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.smallButton(gtx, &f.addColumn, "＋ 添加", f.loading) }),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if len(f.added) == 0 { return styledText(s.theme, "尚未添加新字段", unit.Sp(10), colorTextMuted)(gtx) }
			children := make([]layout.FlexChild, 0, len(f.added))
			for index := range f.added {
				column := &f.added[index]
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if column.firstToggle.Clicked(gtx) { column.first = !column.first }
					if column.remove.Clicked(gtx) {
						f.added = append(f.added[:index], f.added[index+1:]...)
						return layout.Dimensions{}
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "新列名", &column.name, "column_name") }),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "类型", &column.typ, "String") }),
							)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "默认值", &column.defaultValue, "可选") }),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return field(gtx, "注释", &column.comment, "可选") }),
							)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									label := "位置：AFTER"
									if column.first { label = "位置：FIRST" }
									return s.smallButton(gtx, &column.firstToggle, label, false)
								}),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									if column.first { return layout.Dimensions{} }
									return field(gtx, "位于字段之后", &column.after, "existing_column")
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.smallButton(gtx, &column.remove, "移除", false) }),
							)
						}),
						layout.Rigid(s.divider),
					)
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			changes, err := f.changes()
			if err != nil { return layout.Dimensions{} }
			statements, err := buildAlterTableSQL(f.database, f.table, changes)
			if err != nil { return layout.Dimensions{} }
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(styledText(s.theme, "ALTER SQL 预览", unit.Sp(10), colorTextMuted)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					preview := material.Label(s.theme, unit.Sp(9), strings.Join(statements, ";\\n")+";")
					preview.Color = colorTextSecondary
					preview.MaxLines = 5
					return preview.Layout(gtx)
				}),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if f.error != "" { return styledText(s.theme, f.error, unit.Sp(9), colorWarning)(gtx) }
			return layout.Dimensions{}
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return styledText(s.theme, "仅生成到 SQL 编辑器，不会自动执行 DDL", unit.Sp(9), colorTextMuted)(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return s.smallButton(gtx, &f.close, "取消", f.applying) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					label := "生成 ALTER SQL"
					if f.confirmDrop { label = "确认生成含 DROP 的 SQL" }
					return s.smallButton(gtx, &f.insertSQL, label, f.loading || f.applying)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					label := "应用变更"
					if changes, err := f.changes(); err == nil {
						if statements, err := buildAlterTableSQL(f.database, f.table, changes); err == nil && f.confirmApply && f.confirmSQL == alterConfirmationSnapshot(f.database, f.table, statements) {
							label = "确认应用变更"
							if f.hasDrops() { label = "确认应用（含 DROP）" }
						}
					}
					return s.primaryButton(gtx, &f.apply, label, f.loading || f.applying || !s.connected)
				}),
			)
		}),
	}
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		maxW, maxH := gtx.Dp(unit.Dp(1040)), gtx.Dp(unit.Dp(760))
		if maxW > gtx.Constraints.Max.X-24 { maxW = gtx.Constraints.Max.X-24 }
		if maxH > gtx.Constraints.Max.Y-24 { maxH = gtx.Constraints.Max.Y-24 }
		gtx.Constraints.Min, gtx.Constraints.Max = image.Pt(maxW, maxH), image.Pt(maxW, maxH)
		return s.card(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(14), Bottom: unit.Dp(14), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
			})
		})
	})
}

func formatCount(value int) string {
	return strconv.Itoa(value)
}

