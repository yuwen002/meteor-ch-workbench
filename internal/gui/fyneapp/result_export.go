package fyneapp

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/yuwen002/meteor-ch-workbench/internal/clickhouse"
)

type ResultExporter struct {
	window fyne.Window
}

func NewResultExporter(w fyne.Window) *ResultExporter {
	return &ResultExporter{window: w}
}

// Export 导出完整结果集。
func (re *ResultExporter) Export(result *clickhouse.QueryResult) {
	if result == nil || len(result.Columns) == 0 {
		dialog.ShowInformation(tr("提示"), tr("没有可导出的结果集"), re.window)
		return
	}
	cols := make([]string, len(result.Columns))
	for i, c := range result.Columns {
		cols[i] = c.Name
	}
	re.exportColumns(cols, result.Rows)
}

// ExportVisible 按当前可见列导出（隐藏的列不进入文件，与旧版行为一致）。
func (re *ResultExporter) ExportVisible(rt *ResultTable) {
	res := rt.Result()
	if res == nil || len(res.Columns) == 0 {
		dialog.ShowInformation(tr("提示"), tr("没有可导出的结果集"), re.window)
		return
	}
	visibleCols := rt.VisibleColumns()
	cols := make([]string, len(visibleCols))
	for i, c := range visibleCols {
		cols[i] = c.Name
	}
	var rows [][]interface{}
	for ri := range res.Rows {
		rows = append(rows, rt.VisibleRow(ri))
	}
	re.exportColumns(cols, rows)
}

func (re *ResultExporter) exportColumns(cols []string, rows [][]interface{}) {
	if len(cols) == 0 {
		dialog.ShowInformation(tr("提示"), tr("没有可导出的列"), re.window)
		return
	}
	formats := Backend().GetResultExportFormats()
	if len(formats) == 0 {
		dialog.ShowInformation(tr("提示"), tr("未找到可用的导出格式"), re.window)
		return
	}

	var formatNames []string
	for _, f := range formats {
		formatNames = append(formatNames, fmt.Sprintf("%s (%s)", f.Name, f.Extension))
	}

	formatSelect := widget.NewSelect(formatNames, func(_ string) {})
	formatSelect.Selected = formatNames[0]

	exportBtn := widget.NewButton(tr("导出"), func() {
		idx := 0
		for i, name := range formatNames {
			if name == formatSelect.Selected {
				idx = i
				break
			}
		}
		format := formats[idx]

		fd := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(fmt.Errorf(tr("打开文件失败: %w"), err), re.window)
				return
			}
			if writer == nil {
				return
			}
			defer writer.Close()

			_, err = clickhouse.ExportResultTo(writer, format.ID, cols, rows, "")
			if err != nil {
				dialog.ShowError(fmt.Errorf(tr("导出失败: %w"), err), re.window)
				return
			}
			rememberSaveDir(writer.URI())
			dialog.ShowInformation(tr("导出成功"),
				fmt.Sprintf(tr("已导出 %d 行到 %s"), len(rows), writer.URI().Name()),
				re.window)
		}, re.window)
		applySaveDir(fd)
		fd.Show()
	})
	exportBtn.Importance = widget.HighImportance

	content := container.NewVBox(
		widget.NewForm(
			&widget.FormItem{Text: tr("导出格式"), Widget: formatSelect},
		),
		container.NewHBox(exportBtn),
	)

	custom := dialog.NewCustom(tr("导出结果集"), "", content, re.window)
	custom.Resize(fyne.NewSize(400, 180))
	custom.Show()
}