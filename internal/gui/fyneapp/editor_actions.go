package fyneapp

import (
	"regexp"
	"strings"

	"fyne.io/fyne/v2/dialog"
)

func (mw *MainWindow) connSelectNames() []string {
	names := make([]string, 0, len(mw.connections))
	for _, c := range mw.connections {
		if c.Name != "" {
			names = append(names, c.Name)
		} else {
			names = append(names, c.Host)
		}
	}
	return names
}

func (mw *MainWindow) onSelectConnByName(name string) {
	for _, c := range mw.connections {
		if c.Name == name || (c.Name == "" && c.Host == name) {
			mw.activeConnID = c.ID
			mw.updateStatus()
			mw.refreshSidebar()
			mw.applyConnColor()
			if mw.dbCache[c.ID] == nil || !mw.dbCache[c.ID].loaded {
				mw.loadConnectionMeta(c.ID)
			}
			return
		}
	}
}

func (mw *MainWindow) connNameByID(connID string) string {
	for _, c := range mw.connections {
		if c.ID == connID {
			if c.Name != "" {
				return c.Name
			}
			return c.Host
		}
	}
	return ""
}

func (mw *MainWindow) syncConnSelect() {
	if mw.connSelect == nil {
		return
	}
	name := mw.connNameByID(mw.activeConnID)
	if mw.connSelect.Selected != name {
		mw.connSelect.Selected = name
		mw.connSelect.Refresh()
	}
}

func (mw *MainWindow) onToggleEditor() {
	if mw.mainSplit == nil {
		return
	}
	if !mw.editorHidden {
		mw.editorSplitOff = mw.mainSplit.Offset
		mw.mainSplit.Offset = 0
		mw.editorHidden = true
		if mw.editorToggleBtn != nil {
			mw.editorToggleBtn.SetText(mw.tr.ShowEditor)
		}
	} else {
		off := mw.editorSplitOff
		if off <= 0 || off >= 1 {
			off = 0.55
		}
		mw.mainSplit.Offset = off
		mw.editorHidden = false
		if mw.editorToggleBtn != nil {
			mw.editorToggleBtn.SetText(mw.tr.HideEditor)
		}
	}
	mw.mainSplit.Refresh()
}

func (mw *MainWindow) onToggleComment() {
	text := mw.editor.Text
	cursor := mw.editor.CursorRow
	if cursor < 0 || cursor >= len(text) {
		return
	}
	lines := strings.Split(text, "\n")
	if cursor >= len(lines) {
		return
	}
	line := lines[cursor]
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "--") {
		lines[cursor] = strings.Replace(line, "-- ", "", 1)
		lines[cursor] = strings.Replace(lines[cursor], "--", "", 1)
	} else {
		if strings.HasPrefix(line, "\t") {
			lines[cursor] = strings.Replace(line, "\t", "\t-- ", 1)
		} else {
			lines[cursor] = "-- " + line
		}
	}
	mw.editor.SetText(strings.Join(lines, "\n"))
}

func (mw *MainWindow) onClearEditor() {
	if strings.TrimSpace(mw.editor.Text) == "" {
		return
	}
	confirm := dialog.NewConfirm(tr("清空编辑器"), tr("确定要清空当前 SQL 吗？"), func(ok bool) {
		if ok {
			mw.editor.SetText("")
		}
	}, mw.window)
	confirm.SetConfirmText(tr("清空"))
	confirm.SetDismissText(tr("取消"))
	confirm.Show()
}

var sqlKeywords = []string{
	"SELECT", "FROM", "WHERE", "AND", "OR", "NOT", "IN", "IS", "NULL", "LIKE", "BETWEEN",
	"INSERT", "INTO", "VALUES", "UPDATE", "SET", "DELETE", "CREATE", "TABLE", "DROP",
	"ALTER", "ADD", "COLUMN", "INDEX", "VIEW", "AS", "JOIN", "LEFT", "RIGHT", "INNER",
	"OUTER", "ON", "GROUP", "BY", "ORDER", "HAVING", "LIMIT", "OFFSET", "UNION",
	"ALL", "DISTINCT", "CASE", "WHEN", "THEN", "ELSE", "END", "EXISTS", "DESCRIBE",
	"SHOW", "USE", "DATABASE", "DATABASES", "TABLES", "CLUSTER", "CLUSTERS", "WITH",
	"EXPLAIN", "FORMAT", "JSON", "TSV", "CSV", "PREPARE", "EXECUTE", "KILL", "QUERY",
	"SYSTEM", "SELECT", "TRUNCATE", "PARTITION", "PRIMARY", "KEY", "FOREIGN",
	"REFERENCES", "CHECK", "DEFAULT", "AUTO_INCREMENT", "ENGINE", "TYPE",
	"TINYINT", "SMALLINT", "INT", "BIGINT", "FLOAT", "DOUBLE", "DECIMAL", "CHAR",
	"VARCHAR", "TEXT", "BLOB", "DATE", "DATETIME", "TIMESTAMP", "BOOLEAN",
}

func (mw *MainWindow) onFormatSQL() {
	text := mw.editor.Text
	if strings.TrimSpace(text) == "" {
		return
	}
	result := text
	for _, kw := range sqlKeywords {
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(kw) + `\b`)
		result = re.ReplaceAllString(result, kw)
	}
	mw.editor.SetText(result)
}

func indexOf(list []string, target string) int {
	for i, s := range list {
		if s == target {
			return i
		}
	}
	return -1
}

func (mw *MainWindow) parentFolderOfConn(connID string) string {
	for _, c := range mw.connections {
		if c.ID == connID {
			return c.FolderID
		}
	}
	return ""
}

func (mw *MainWindow) siblingConnIDs(folderID string) []string {
	var ids []string
	for _, c := range mw.connections {
		if c.FolderID == folderID {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

func (mw *MainWindow) moveConn(connID string, dir int) {
	parentFolderID := mw.parentFolderOfConn(connID)
	siblings := mw.siblingConnIDs(parentFolderID)
	idx := indexOf(siblings, connID)
	if idx < 0 {
		return
	}
	j := idx + dir
	if j < 0 || j >= len(siblings) {
		return
	}
	siblings[idx], siblings[j] = siblings[j], siblings[idx]

	var allIDs []string
	for _, c := range mw.connections {
		allIDs = append(allIDs, c.ID)
	}

	before := indexOf(allIDs, siblings[idx])
	after := indexOf(allIDs, siblings[j])
	allIDs[before], allIDs[after] = allIDs[after], allIDs[before]

	err := Backend().ReorderConnections(allIDs)
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.refreshSidebar()
}

func (mw *MainWindow) moveFolder(folderID string, dir int) {
	var ids []string
	for _, f := range mw.folders {
		ids = append(ids, f.ID)
	}
	idx := indexOf(ids, folderID)
	if idx < 0 {
		return
	}
	j := idx + dir
	if j < 0 || j >= len(ids) {
		return
	}
	ids[idx], ids[j] = ids[j], ids[idx]

	err := Backend().ReorderFolders(ids)
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.refreshSidebar()
}