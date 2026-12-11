package fyneapp

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/yuwen002/meteor-ch-workbench/internal/clickhouse"
)

// resultCell 是结果表格的单元格：内嵌 Label 保持原有渲染，
// 并实现 Tappable / DoubleTappable 以便接管单击与双击事件。
// 之所以自研而不用裸 Label，是因为 Fyne 的双击命中测试只在实现了
// Tappable/DoubleTappable 的对象上生效，裸 Label 会被上层 Table 拦截，
// 导致 shell 上的 DoubleTapped 永远收不到。
type resultCell struct {
	*widget.Label
	owner *ResultTable
	row   int
	col   int
}

func newResultCell(rt *ResultTable) *resultCell {
	c := &resultCell{owner: rt}
	c.Label = widget.NewLabel("")
	c.Wrapping = fyne.TextWrapOff
	c.Truncation = fyne.TextTruncateEllipsis
	return c
}

func (c *resultCell) Tapped(e *fyne.PointEvent) {
	if c.owner == nil || c.col < 0 {
		return
	}
	c.owner.scheduleCellTap(c, e)
}

func (c *resultCell) DoubleTapped(e *fyne.PointEvent) {
	if c.owner == nil || c.col < 0 {
		return
	}
	c.owner.cancelPendingTap()
	const edge = 8.0
	x := e.Position.X
	if x <= edge && c.col > 0 {
		c.owner.autoFitColumn(c.col - 1)
	} else {
		c.owner.autoFitColumn(c.col)
	}
}

func (rt *ResultTable) scheduleCellTap(c *resultCell, e *fyne.PointEvent) {
	rt.cancelPendingTap()
	if e.Position.X <= 8.0 || e.Position.X >= c.Size().Width-8.0 {
		return
	}
	targetCol, targetRow := c.col, c.row
	delay := fyne.CurrentApp().Driver().DoubleTapDelay()
	rt.pendingTap = time.AfterFunc(delay, func() {
		fyne.Do(func() {
			rt.pendingTap = nil
			rt.selectCell(targetCol, targetRow)
		})
	})
}

func (rt *ResultTable) cancelPendingTap() {
	if rt.pendingTap != nil {
		rt.pendingTap.Stop()
		rt.pendingTap = nil
	}
}

func (rt *ResultTable) selectCell(visibleCol, tableRow int) {
	if rt.result == nil || visibleCol < 0 || tableRow < 0 {
		return
	}
	actualRow := tableRow
	if rt.searchText != "" && rt.filteredRows != nil {
		if tableRow >= len(rt.filteredRows) {
			return
		}
		actualRow = rt.filteredRows[tableRow]
	}
	originalCol := rt.originalCol(visibleCol)
	if originalCol < 0 {
		return
	}
	rt.lastCol = originalCol
	rt.lastRow = actualRow
	if rt.onCellEdit != nil {
		rt.onCellEdit(originalCol, actualRow)
	}
}

type ResultTable struct {
	table        *widget.Table
	shell        *resultTableShell
	result       *clickhouse.QueryResult
	onCellEdit   func(col, row int)
	onRightClick func(col, row int, pos fyne.Position)

	searchText   string
	searchColumn int // -1 表示全列搜索；>=0 为原始列索引
	filteredRows []int

	// hiddenCols 是被「界面隐藏」的列索引集合；不改写 SQL，仅影响展示和导出/复制。
	hiddenCols map[int]bool
	// visibleCols 返回当前可见列的原始列索引列表。
	visibleColList []int

	// pendingValues 保存待提交单元格的新值，key 为 "row:col"（原始行/列索引）。
	pendingValues map[string]string

	// keyCols 是当前编辑定位列（原始列索引集合），在表头以 KEY 徽标标出。
	keyCols map[int]bool

	lastCol int
	lastRow int

	// savedColWidths 是从 settings.json 恢复的列宽缓存（列名 → 宽度）。
	// 命中时优先使用，用户双击自适应后覆盖并写回。
	savedColWidths map[string]float64
	// widths 记录当前结果各列的最终宽度（列名 → 宽度），供退出时持久化。
	widths map[string]float64

	pendingTap *time.Timer
}

func NewResultTable() *ResultTable {
	rt := &ResultTable{}
	rt.lastCol = -1
	rt.lastRow = -1
	rt.searchColumn = -1
	rt.hiddenCols = make(map[int]bool)
	rt.pendingValues = make(map[string]string)
	rt.keyCols = make(map[int]bool)

	rt.table = widget.NewTableWithHeaders(
		func() (int, int) {
			if rt.result == nil || len(rt.result.Columns) == 0 {
				return 0, 0
			}
			rows := len(rt.result.Rows)
			if rt.searchText != "" && rt.filteredRows != nil {
				rows = len(rt.filteredRows)
			}
			return rows, len(rt.visibleColList)
		},
		func() fyne.CanvasObject {
			return newResultCell(rt)
		},
		func(id widget.TableCellID, o fyne.CanvasObject) {
			cell := o.(*resultCell)
			cell.row = id.Row
			cell.col = id.Col
			cell.Truncation = fyne.TextTruncateEllipsis
			if rt.result == nil {
				cell.SetText("")
				return
			}
			row := id.Row
			// id.Col 是可见列序号，映射到原始列索引
			col := rt.originalCol(id.Col)

			actualRow := row
			if rt.searchText != "" && rt.filteredRows != nil {
				if row < 0 || row >= len(rt.filteredRows) {
					cell.SetText("")
					return
				}
				actualRow = rt.filteredRows[row]
			}

			if actualRow >= 0 && actualRow < len(rt.result.Rows) && col >= 0 && col < len(rt.result.Rows[actualRow]) {
				if pending, ok := rt.pendingValues[fmt.Sprintf("%d:%d", actualRow, col)]; ok {
					cell.SetText("✎ " + pending) // 星号标记待提交
				} else {
					cell.SetText(cellToString(rt.result.Rows[actualRow][col]))
				}
			} else {
				cell.SetText("")
			}
		},
	)

	rt.table.CreateHeader = func() fyne.CanvasObject {
		l := newResultCell(rt)
		l.Importance = widget.HighImportance
		return l
	}
	rt.table.UpdateHeader = func(id widget.TableCellID, o fyne.CanvasObject) {
		cell := o.(*resultCell)
		cell.row = id.Row
		cell.col = id.Col
		if rt.result == nil {
			cell.SetText("")
			return
		}
		if id.Row == -1 {
			col := rt.originalCol(id.Col)
			if col >= 0 && col < len(rt.result.Columns) {
				colInfo := rt.result.Columns[col]
				text := colInfo.Name
				if rt.keyCols[col] {
					text = "🔑 " + text // KEY 徽标：当前编辑定位列
				}
				if colInfo.Type != "" {
					text += " (" + colInfo.Type + ")"
				}
				cell.SetText(text)
			}
		} else if id.Col == -1 {
			labelText := fmt.Sprintf("%d", id.Row+1)
			if rt.searchText != "" && rt.filteredRows != nil && id.Row >= 0 && id.Row < len(rt.filteredRows) {
				labelText = fmt.Sprintf("%d", rt.filteredRows[id.Row]+1)
			}
			cell.SetText(labelText)
		}
	}

	rt.table.ShowHeaderRow = true
	rt.table.ShowHeaderColumn = true
	rt.table.HideSeparators = false

	return rt
}

func (rt *ResultTable) Widget() fyne.CanvasObject {
	if rt.shell == nil {
		rt.shell = &resultTableShell{table: rt.table, owner: rt}
		rt.shell.ExtendBaseWidget(rt.shell)
	}
	return rt.shell
}

type resultTableShell struct {
	widget.BaseWidget
	table *widget.Table
	owner *ResultTable
}

func (s *resultTableShell) CreateRenderer() fyne.WidgetRenderer {
	return &resultTableShellRenderer{shell: s}
}

func (s *resultTableShell) TappedSecondary(e *fyne.PointEvent) {
	rt := s.owner
	if rt.result == nil || rt.lastRow < 0 || rt.lastCol < 0 {
		return
	}
	if rt.lastRow >= len(rt.result.Rows) || rt.lastCol >= len(rt.result.Columns) {
		return
	}
	if rt.onRightClick != nil {
		rt.onRightClick(rt.lastCol, rt.lastRow, e.AbsolutePosition)
	}
}

type resultTableShellRenderer struct {
	shell *resultTableShell
}

func (r *resultTableShellRenderer) Layout(size fyne.Size) {
	r.shell.table.Resize(size)
}

func (r *resultTableShellRenderer) MinSize() fyne.Size {
	return r.shell.table.MinSize()
}

func (r *resultTableShellRenderer) Refresh() {
	r.shell.table.Refresh()
}

func (r *resultTableShellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.shell.table}
}

func (r *resultTableShellRenderer) Destroy() {}

func (rt *ResultTable) SetResult(result *clickhouse.QueryResult) {
	rt.result = result
	rt.filteredRows = nil
	rt.hiddenCols = make(map[int]bool) // 新结果重置隐藏状态（与旧版一致）
	rt.keyCols = make(map[int]bool)    // KEY 徽标随新结果重置
	rt.searchColumn = -1
	rt.rebuildVisibleCols()
	if rt.searchText != "" && result != nil {
		rt.recomputeFilter()
	}
	if result != nil && len(result.Columns) > 0 {
		rt.setColumnWidths(result)
	}
	rt.table.Refresh()
}

// SetKeyColumns 设置当前编辑定位列（原始列索引），在表头以 KEY 徽标标出。
func (rt *ResultTable) SetKeyColumns(indices []int) {
	rt.keyCols = make(map[int]bool, len(indices))
	for _, i := range indices {
		rt.keyCols[i] = true
	}
	rt.table.Refresh()
}

// originalCol 把可见列序号映射为原始列索引。
func (rt *ResultTable) originalCol(visible int) int {
	if visible < 0 || visible >= len(rt.visibleColList) {
		return -1
	}
	return rt.visibleColList[visible]
}

// rebuildVisibleCols 根据 hiddenCols 重建可见列映射。
func (rt *ResultTable) rebuildVisibleCols() {
	rt.visibleColList = nil
	if rt.result == nil {
		return
	}
	for i := range rt.result.Columns {
		if !rt.hiddenCols[i] {
			rt.visibleColList = append(rt.visibleColList, i)
		}
	}
}

// ToggleColumnHidden 切换列的隐藏状态，返回是否仍有可见列。
func (rt *ResultTable) ToggleColumnHidden(originalCol int) bool {
	if rt.result == nil || originalCol < 0 || originalCol >= len(rt.result.Columns) {
		return true
	}
	if rt.hiddenCols[originalCol] {
		delete(rt.hiddenCols, originalCol)
	} else {
		// 至少保留一列可见
		if len(rt.visibleColList) <= 1 {
			return false
		}
		rt.hiddenCols[originalCol] = true
	}
	rt.rebuildVisibleCols()
	rt.table.Refresh()
	return true
}

func (rt *ResultTable) HiddenColumnCount() int { return len(rt.hiddenCols) }

func (rt *ResultTable) RestoreAllColumns() {
	rt.hiddenCols = make(map[int]bool)
	rt.rebuildVisibleCols()
	rt.table.Refresh()
}

// VisibleColumns 返回当前可见列的列信息（供导出/复制按可见列裁剪）。
func (rt *ResultTable) VisibleColumns() []clickhouse.ColumnInfo {
	var cols []clickhouse.ColumnInfo
	if rt.result == nil {
		return cols
	}
	for _, i := range rt.visibleColList {
		cols = append(cols, rt.result.Columns[i])
	}
	return cols
}

// VisibleRow 返回按可见列裁剪后的一行。
func (rt *ResultTable) VisibleRow(row int) []interface{} {
	if rt.result == nil || row < 0 || row >= len(rt.result.Rows) {
		return nil
	}
	var cells []interface{}
	for _, i := range rt.visibleColList {
		if i < len(rt.result.Rows[row]) {
			cells = append(cells, rt.result.Rows[row][i])
		} else {
			cells = append(cells, nil)
		}
	}
	return cells
}

func (rt *ResultTable) Result() *clickhouse.QueryResult { return rt.result }

// SetPendingEdits 同步待提交修改到表格：单元格显示新值并带 ✎ 标记。
func (rt *ResultTable) SetPendingEdits(edits []pendingEdit) {
	rt.pendingValues = make(map[string]string, len(edits))
	for _, e := range edits {
		rt.pendingValues[fmt.Sprintf("%d:%d", e.row, e.col)] = e.newValue
	}
	rt.table.Refresh()
}

func (rt *ResultTable) Clear() {
	rt.result = nil
	rt.filteredRows = nil
	rt.hiddenCols = make(map[int]bool)
	rt.visibleColList = nil
	rt.lastCol = -1
	rt.lastRow = -1
	rt.table.Refresh()
}

func (rt *ResultTable) OnCellEdit(fn func(col, row int)) {
	rt.onCellEdit = fn
	rt.table.OnSelected = func(id widget.TableCellID) {
		if id.Row < 0 || id.Col < 0 {
			return
		}
		actualRow := id.Row
		if rt.searchText != "" && rt.filteredRows != nil {
			if id.Row >= len(rt.filteredRows) {
				return
			}
			actualRow = rt.filteredRows[id.Row]
		}
		originalCol := rt.originalCol(id.Col)
		if originalCol < 0 {
			return
		}
		rt.lastCol = originalCol
		rt.lastRow = actualRow
	}
}

func (rt *ResultTable) SetOnRightClick(fn func(col, row int, pos fyne.Position)) {
	rt.onRightClick = fn
}

func (rt *ResultTable) SetSearch(text string) {
	rt.searchText = strings.TrimSpace(text)
	rt.recomputeFilter()
	rt.table.Refresh()
}

func (rt *ResultTable) SearchText() string { return rt.searchText }

// SetSearchColumn 设置搜索范围：-1 为全列，>=0 为原始列索引。
func (rt *ResultTable) SetSearchColumn(col int) {
	rt.searchColumn = col
	rt.recomputeFilter()
	rt.table.Refresh()
}

func (rt *ResultTable) SearchColumn() int { return rt.searchColumn }

func (rt *ResultTable) FilteredRowCount() int {
	if rt.searchText == "" || rt.filteredRows == nil {
		if rt.result != nil {
			return len(rt.result.Rows)
		}
		return 0
	}
	return len(rt.filteredRows)
}

func (rt *ResultTable) recomputeFilter() {
	if rt.searchText == "" || rt.result == nil {
		rt.filteredRows = nil
		return
	}
	needle := strings.ToLower(rt.searchText)
	var matches []int
	for ri, row := range rt.result.Rows {
		if rt.searchColumn >= 0 {
			// 仅搜索指定列
			if rt.searchColumn < len(row) && strings.Contains(strings.ToLower(cellToString(row[rt.searchColumn])), needle) {
				matches = append(matches, ri)
			}
			continue
		}
		for _, cell := range row {
			if strings.Contains(strings.ToLower(cellToString(cell)), needle) {
				matches = append(matches, ri)
				break
			}
		}
	}
	rt.filteredRows = matches
}

func (rt *ResultTable) setColumnWidths(result *clickhouse.QueryResult) {
	sampleSize := len(result.Rows)
	if sampleSize > 200 {
		sampleSize = 200
	}
	if rt.widths == nil {
		rt.widths = make(map[string]float64)
	}

	for visibleIdx, originalCol := range rt.visibleColList {
		name := result.Columns[originalCol].Name
		width := rt.measureColumnWidth(result, originalCol, sampleSize)
		if saved, ok := rt.savedColWidths[name]; ok && saved > 0 {
			width = float32(saved)
		}
		rt.widths[name] = float64(width)
		rt.table.SetColumnWidth(visibleIdx, width)
	}
}

// SetSavedColumnWidths 注入从 settings.json 恢复的列宽缓存（列名 → 宽度）。
func (rt *ResultTable) SetSavedColumnWidths(widths map[string]float64) {
	rt.savedColWidths = widths
}

// ColumnWidths 返回当前结果各列的实际宽度（列名 → 宽度），供退出时持久化。
func (rt *ResultTable) ColumnWidths() map[string]float64 {
	if rt.result == nil || len(rt.widths) == 0 {
		return nil
	}
	out := make(map[string]float64, len(rt.visibleColList))
	for _, originalCol := range rt.visibleColList {
		if originalCol < 0 || originalCol >= len(rt.result.Columns) {
			continue
		}
		name := rt.result.Columns[originalCol].Name
		if w, ok := rt.widths[name]; ok && w > 0 {
			out[name] = w
		}
	}
	return out
}

func (rt *ResultTable) columnDisplayName(originalCol int) string {
	if rt.result == nil || originalCol < 0 || originalCol >= len(rt.result.Columns) {
		return ""
	}
	col := rt.result.Columns[originalCol]
	text := col.Name
	if rt.keyCols[originalCol] {
		text = "🔑 " + text
	}
	if col.Type != "" {
		text += " (" + col.Type + ")"
	}
	return text
}

func (rt *ResultTable) measureColumnWidth(result *clickhouse.QueryResult, originalCol int, sampleSize int) float32 {
	textSize := theme.TextSize()
	maxWidth := fyne.MeasureText(rt.columnDisplayName(originalCol), textSize, fyne.TextStyle{Bold: true}).Width
	for ri := 0; ri < sampleSize; ri++ {
		if ri < len(result.Rows) && originalCol < len(result.Rows[ri]) {
			cellStr := cellToString(result.Rows[ri][originalCol])
			if w := fyne.MeasureText(cellStr, textSize, fyne.TextStyle{}).Width; w > maxWidth {
				maxWidth = w
			}
		}
	}
	width := maxWidth + 24
	if width < 80 {
		width = 80
	}
	if width > 600 {
		width = 600
	}
	return width
}

func (rt *ResultTable) autoFitColumn(visibleIdx int) {
	if rt.result == nil || visibleIdx < 0 || visibleIdx >= len(rt.visibleColList) {
		return
	}
	originalCol := rt.visibleColList[visibleIdx]
	if originalCol < 0 || originalCol >= len(rt.result.Columns) {
		return
	}
	sampleSize := len(rt.result.Rows)
	if sampleSize > 200 {
		sampleSize = 200
	}
	width := rt.measureColumnWidth(rt.result, originalCol, sampleSize)
	rt.table.SetColumnWidth(visibleIdx, width)
	if rt.savedColWidths == nil {
		rt.savedColWidths = make(map[string]float64)
	}
	rt.savedColWidths[rt.result.Columns[originalCol].Name] = float64(width)
	if rt.widths == nil {
		rt.widths = make(map[string]float64)
	}
	rt.widths[rt.result.Columns[originalCol].Name] = float64(width)
	rt.table.Refresh()
}

func cellToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	default:
		s := fmt.Sprintf("%v", val)
		if idx := strings.Index(s, "{"); idx >= 0 && len(s) > idx+10 {
			return s[:idx+10] + "..."
		}
		return s
	}
}

func sqlLiteral(v interface{}) string {
	s := cellToString(v)
	if v == nil || s == "" {
		return "NULL"
	}
	if _, ok := v.(string); ok {
		return "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
	if _, ok := v.([]byte); ok {
		return "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
	switch val := v.(type) {
	case int, int32, int64, float32, float64, bool:
		return fmt.Sprintf("%v", val)
	default:
		return "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
}

func buildInsertSQL(columns []clickhouse.ColumnInfo, row []interface{}, tableName string) string {
	if tableName == "" {
		tableName = "your_table"
	}
	var colNames []string
	var values []string
	for ci := range columns {
		colNames = append(colNames, "`"+columns[ci].Name+"`")
		if ci < len(row) {
			values = append(values, sqlLiteral(row[ci]))
		} else {
			values = append(values, "NULL")
		}
	}
	return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tableName, strings.Join(colNames, ", "), strings.Join(values, ", "))
}

// buildInsertAllSQL 把全部可见行生成一条多行 VALUES 的 INSERT 语句。
func buildInsertAllSQL(rt *ResultTable, tableName string) string {
	if rt == nil || rt.result == nil || len(rt.visibleColList) == 0 {
		return ""
	}
	if tableName == "" {
		tableName = "your_table"
	}
	cols := rt.VisibleColumns()
	var colNames []string
	for _, c := range cols {
		colNames = append(colNames, "`"+c.Name+"`")
	}
	var tuples []string
	for ri := range rt.result.Rows {
		visible := rt.VisibleRow(ri)
		var values []string
		for ci := range cols {
			if ci < len(visible) {
				values = append(values, sqlLiteral(visible[ci]))
			} else {
				values = append(values, "NULL")
			}
		}
		tuples = append(tuples, "("+strings.Join(values, ", ")+")")
	}
	return fmt.Sprintf("INSERT INTO %s (%s) VALUES\n%s",
		tableName, strings.Join(colNames, ", "), strings.Join(tuples, ",\n"))
}

func rowToTSV(row []interface{}) string {
	var parts []string
	for _, v := range row {
		s := cellToString(v)
		s = strings.ReplaceAll(s, "\t", "\\t")
		s = strings.ReplaceAll(s, "\n", "\\n")
		parts = append(parts, s)
	}
	return strings.Join(parts, "\t")
}