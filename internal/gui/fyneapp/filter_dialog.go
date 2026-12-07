package fyneapp

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// showMultiFilterDialog 多条件筛选面板：按「列 + 操作符 + 值」添加规则，规则间以 AND/OR 连接。
// 应用时生成 WHERE 子句并改写当前 SQL 重新执行。
func (mw *MainWindow) showMultiFilterDialog() {
	res := mw.resultTable.Result()
	if res == nil || len(res.Columns) == 0 {
		dialog.ShowInformation(tr("提示"), tr("请先执行一条查询"), mw.window)
		return
	}
	currentSQL := mw.editor.Text
	var colNames []string
	for _, c := range res.Columns {
		colNames = append(colNames, c.Name)
	}

	type ruleUI struct {
		col    *widget.Select
		op     *widget.Select
		value  *widget.Entry
		join   *widget.Select // 与前一条规则的连接方式
		remove *widget.Button
		holder *fyne.Container
	}
	var rules []*ruleUI
	rulesBox := container.NewVBox()
	preview := widget.NewLabel("")
	preview.Wrapping = fyne.TextWrapWord

	rebuildPreview := func() {
		parts := []string{}
		for i, r := range rules {
			expr := filterExpression(r.col.Selected, filterOpForLabel(r.op.Selected), strings.TrimSpace(r.value.Text), false)
			if strings.TrimSpace(r.value.Text) == "" && r.op.Selected != "=" {
				continue
			}
			if i == 0 {
				parts = append(parts, expr)
			} else {
				parts = append(parts, r.join.Selected+" "+expr)
			}
		}
		if len(parts) == 0 {
			preview.SetText(tr("当前生效条件：无"))
			return
		}
		preview.SetText(fmt.Sprintf(tr("当前生效条件：WHERE %s"), strings.Join(parts, " ")))
	}

	addRule := func() {
		r := &ruleUI{
			col:    widget.NewSelect(colNames, func(string) { rebuildPreview() }),
			op:     widget.NewSelect([]string{"=", "!=", ">", ">=", "<", "<=", "LIKE", "NOT LIKE"}, func(string) { rebuildPreview() }),
			value:  widget.NewEntry(),
			join:   widget.NewSelect([]string{"AND", "OR"}, nil),
			remove: widget.NewButton("✕", nil),
		}
		r.col.Selected = colNames[0]
		r.op.Selected = "="
		r.join.Selected = "AND"
		r.value.SetPlaceHolder(tr("值"))
		r.value.OnChanged = func(string) { rebuildPreview() }
		r.join.OnChanged = func(string) { rebuildPreview() }

		row := container.NewHBox(
			container.NewGridWrap(fyne.NewSize(110, r.col.MinSize().Height), r.col),
			container.NewGridWrap(fyne.NewSize(90, r.op.MinSize().Height), r.op),
			container.NewGridWrap(fyne.NewSize(130, r.value.MinSize().Height), r.value),
			container.NewGridWrap(fyne.NewSize(70, r.join.MinSize().Height), r.join),
			r.remove,
		)
		r.holder = container.NewVBox(row)
		rules = append(rules, r)
		rulesBox.Add(r.holder)
		r.remove.OnTapped = func() {
			for i, rr := range rules {
				if rr == r {
					rules = append(rules[:i], rules[i+1:]...)
					break
				}
			}
			rulesBox.Remove(r.holder)
			rebuildPreview()
		}
		rebuildPreview()
	}
	addRule()

	header := container.NewHBox(
		widget.NewLabelWithStyle(tr("列"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel(""), widget.NewLabel(""), widget.NewLabel(tr("连接")), widget.NewLabel(""),
	)
	content := container.NewVBox(
		header, rulesBox,
		widget.NewButton(tr("+ 添加条件"), addRule),
		widget.NewSeparator(),
		preview,
	)

	d := dialog.NewCustomConfirm(tr("多条件筛选"), tr("应用"), tr("取消"), container.NewScroll(content), func(ok bool) {
		if !ok {
			return
		}
		parts := []string{}
		for i, r := range rules {
			value := strings.TrimSpace(r.value.Text)
			if value == "" && r.op.Selected != "=" {
				continue
			}
			expr := filterExpression(r.col.Selected, filterOpForLabel(r.op.Selected), value, false)
			if i == 0 {
				parts = append(parts, expr)
			} else {
				parts = append(parts, r.join.Selected+" "+expr)
			}
		}
		if len(parts) == 0 {
			dialog.ShowInformation(tr("提示"), tr("请至少填写一条筛选条件"), mw.window)
			return
		}
		rewritten := appendWhere(currentSQL, []string{strings.Join(parts, " ")})
		mw.applySQLRewrite(rewritten, tr("已应用多条件筛选"))
	}, mw.window)
	d.Resize(fyne.NewSize(620, 420))
	d.Show()
}

func filterOpForLabel(label string) filterOp {
	for _, item := range filterOpLabels {
		if item.label == label {
			return item.op
		}
	}
	return opEq
}
