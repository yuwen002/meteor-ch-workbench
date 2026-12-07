package fyneapp

import (
	"fmt"
	"regexp"
	"strings"
)

// 本文件从旧版 Wails/Vue 的 resultFilter.ts / explain.ts 移植而来，
// 提供纯 Go 的 SQL 改写能力：EXPLAIN 多模式、ORDER BY 排序、WHERE 过滤。
// 仅处理单条 SELECT / WITH 语句，其余语句返回空串表示不支持。

// ---------- 通用扫描工具 ----------

// stripComments 去掉 SQL 注释（块注释 / -- / #），保留换行以便定位。
func stripComments(sql string) string {
	var b strings.Builder
	runes := []rune(sql)
	inBlock, inLine, inSingle, inDouble, inBacktick := false, false, false, false, false
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		next := rune(0)
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		switch {
		case inBlock:
			if r == '*' && next == '/' {
				inBlock = false
				i++
			} else if r == '\n' {
				b.WriteRune('\n')
			}
		case inLine:
			if r == '\n' {
				inLine = false
				b.WriteRune('\n')
			}
		case inSingle:
			b.WriteRune(r)
			if r == '\\' && i+1 < len(runes) {
				i++
				b.WriteRune(runes[i])
			} else if r == '\'' {
				inSingle = false
			}
		case inDouble:
			b.WriteRune(r)
			if r == '\\' && i+1 < len(runes) {
				i++
				b.WriteRune(runes[i])
			} else if r == '"' {
				inDouble = false
			}
		case inBacktick:
			b.WriteRune(r)
			if r == '`' {
				inBacktick = false
			}
		default:
			switch {
			case r == '/' && next == '*':
				inBlock = true
				i++
			case r == '-' && next == '-':
				inLine = true
				i++
			case r == '#':
				inLine = true
			case r == '\'':
				inSingle = true
				b.WriteRune(r)
			case r == '"':
				inDouble = true
				b.WriteRune(r)
			case r == '`':
				inBacktick = true
				b.WriteRune(r)
			default:
				b.WriteRune(r)
			}
		}
	}
	// 注释被剔除后可能留下多余空白，收敛连续空格（保留换行）
	out := strings.TrimSpace(b.String())
	lines := strings.Split(out, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	out = strings.Join(lines, "\n")
	for strings.Contains(out, "  ") {
		out = strings.ReplaceAll(out, "  ", " ")
	}
	return out
}

// splitStatements 按分号拆分 SQL（忽略注释和引号中的分号）。
func splitStatements(sql string) []string {
	body := stripComments(sql)
	var stmts []string
	var cur strings.Builder
	inSingle, inDouble, inBacktick := false, false, false
	for _, r := range body {
		switch {
		case inSingle:
			cur.WriteRune(r)
			if r == '\'' {
				inSingle = false
			}
		case inDouble:
			cur.WriteRune(r)
			if r == '"' {
				inDouble = false
			}
		case inBacktick:
			cur.WriteRune(r)
			if r == '`' {
				inBacktick = false
			}
		default:
			switch r {
			case '\'':
				inSingle = true
				cur.WriteRune(r)
			case '"':
				inDouble = true
				cur.WriteRune(r)
			case '`':
				inBacktick = true
				cur.WriteRune(r)
			case ';':
				if s := strings.TrimSpace(cur.String()); s != "" {
					stmts = append(stmts, s)
				}
				cur.Reset()
			default:
				cur.WriteRune(r)
			}
		}
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		stmts = append(stmts, s)
	}
	return stmts
}

// quoteColumn 用反引号包裹列名（已带反引号则原样返回）。
func quoteColumn(name string) string {
	if strings.HasPrefix(name, "`") && strings.HasSuffix(name, "`") {
		return name
	}
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// clauseIndex 找到 SQL 中某个关键字首次出现的位置。
func clauseIndex(upper, keyword string) int {
	re, err := regexp.Compile(`(?i)\b` + keyword + `\b`)
	if err != nil {
		return -1
	}
	loc := re.FindStringIndex(upper)
	if loc == nil {
		return -1
	}
	return loc[0]
}

// baseStatement 校验 SQL 是否可用于 WHERE / ORDER BY 改写：单条 SELECT 或 WITH。
func baseStatement(sql string) string {
	trimmed := strings.TrimSpace(sql)
	if trimmed == "" {
		return ""
	}
	noSemi := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(trimmed), ";"))
	if strings.Contains(noSemi, ";") {
		return ""
	}
	core := strings.ToUpper(stripComments(noSemi))
	if !strings.HasPrefix(core, "SELECT") && !strings.HasPrefix(core, "WITH") {
		return ""
	}
	return noSemi
}

// ---------- EXPLAIN ----------

var explainBlockedPrefixes = []string{
	"EXPLAIN", "INSERT", "CREATE", "ALTER", "DROP", "TRUNCATE", "RENAME",
	"OPTIMIZE", "SYSTEM", "USE", "SET", "ATTACH", "DETACH", "KILL", "GRANT", "REVOKE",
	"SHOW", "DESCRIBE", "DESC",
}

type explainMode struct {
	keyword string
	label   string
}

var explainModes = []explainMode{
	{"EXPLAIN", "EXPLAIN"},
	{"EXPLAIN AST", "EXPLAIN AST"},
	{"EXPLAIN PLAN", "EXPLAIN PLAN"},
	{"EXPLAIN PIPELINE", "EXPLAIN PIPELINE"},
}

func canExplain(sql string) bool {
	stmts := splitStatements(sql)
	if len(stmts) != 1 {
		return false
	}
	head := strings.ToUpper(strings.Join(strings.Fields(stmts[0]), " "))
	if head == "" {
		return false
	}
	for _, p := range explainBlockedPrefixes {
		if head == p || strings.HasPrefix(head, p+" ") || strings.HasPrefix(head, p+"(") {
			return false
		}
	}
	return true
}

func buildExplainSQL(sql, keyword string) string {
	stmts := splitStatements(sql)
	if len(stmts) == 0 {
		return ""
	}
	body := stmts[0]
	// 去掉已有的 EXPLAIN / EXPLAIN AST / EXPLAIN PLAN / EXPLAIN PIPELINE 前缀，避免叠加。
	upper := strings.ToUpper(body)
	for _, mode := range explainModes {
		if strings.HasPrefix(upper, mode.keyword+" ") {
			body = strings.TrimSpace(body[len(mode.keyword):])
			break
		}
	}
	if body == "" {
		return ""
	}
	return keyword + " " + body
}

// ---------- WHERE 过滤 ----------

type filterOp string

const (
	opEq      filterOp = "="
	opNe      filterOp = "!="
	opGt      filterOp = ">"
	opGe      filterOp = ">="
	opLt      filterOp = "<"
	opLe      filterOp = "<="
	opLike    filterOp = "LIKE"
	opNotLike filterOp = "NOT LIKE"
)

var filterOpLabels = []struct {
	op    filterOp
	label string
}{
	{opEq, "="}, {opNe, "!="}, {opGt, ">"}, {opGe, ">="},
	{opLt, "<"}, {opLe, "<="}, {opLike, "LIKE"}, {opNotLike, "NOT LIKE"},
}

func escapeSQLString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// sqlLiteralValue 把单元格值转成 SQL 字面量。
func sqlLiteralValue(v interface{}) string {
	if v == nil {
		return "NULL"
	}
	switch val := v.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, bool:
		return fmt.Sprintf("%v", val)
	default:
		return escapeSQLString(cellToString(v))
	}
}

// filterExpression 生成单个过滤条件。
func filterExpression(column string, op filterOp, value interface{}, percent bool) string {
	col := quoteColumn(column)
	if value == nil {
		if op == opNe {
			return col + " IS NOT NULL"
		}
		return col + " IS NULL"
	}
	if percent {
		return fmt.Sprintf("%s %s %s", col, op, escapeSQLString("%"+cellToString(value)+"%"))
	}
	if op == opLike || op == opNotLike {
		text := cellToString(value)
		if !strings.ContainsAny(text, "%_") {
			text = "%" + text + "%"
		}
		return fmt.Sprintf("%s %s %s", col, op, escapeSQLString(text))
	}
	return fmt.Sprintf("%s %s %s", col, op, sqlLiteralValue(value))
}

// appendWhere 把过滤条件拼到 SQL 的 WHERE 子句（已有 WHERE 则追加 AND）。
func appendWhere(sql string, conditions []string) string {
	body := baseStatement(sql)
	if body == "" || len(conditions) == 0 {
		return ""
	}
	upper := strings.ToUpper(body)
	tail := -1
	for _, kw := range []string{"GROUP BY", "ORDER BY", "LIMIT", "FORMAT", "SETTINGS"} {
		if idx := clauseIndex(upper, kw); idx >= 0 && (tail == -1 || idx < tail) {
			tail = idx
		}
	}
	head := body
	suffix := ""
	if tail >= 0 {
		head, suffix = body[:tail], body[tail:]
	}
	where := strings.Join(conditions, " AND ")
	var merged string
	if clauseIndex(strings.ToUpper(head), "WHERE") >= 0 {
		merged = strings.TrimRight(head, " \t\r\n") + " AND " + where
	} else {
		merged = strings.TrimRight(head, " \t\r\n") + "\nWHERE " + where
	}
	if suffix != "" {
		return merged + "\n" + strings.TrimSpace(suffix)
	}
	return merged
}

// ---------- ORDER BY 排序 ----------

type sortCondition struct {
	Column string
	Desc   bool
}

// rewriteSelectProjection 把单条 SELECT 的投影列表改写为指定的列（用于「改写 SQL 删除此列」）。
// 仅处理 SELECT 且投影列表为简单列名 / 星号的情况，复杂表达式返回空串表示不支持。
func rewriteSelectProjection(sql string, columns []string) string {
	body := baseStatement(sql)
	if body == "" || len(columns) == 0 {
		return ""
	}
	trimmed := strings.TrimLeft(body, " \t\r\n")
	if !strings.HasPrefix(strings.ToUpper(trimmed), "SELECT") {
		return ""
	}
	rest := trimmed[len("SELECT"):]
	if !strings.HasPrefix(rest, " ") && !strings.HasPrefix(rest, "\t") && !strings.HasPrefix(rest, "\n") {
		return ""
	}
	// 找到 FROM 关键字（忽略引号中的 FROM）
	upper := strings.ToUpper(body)
	fromIdx := -1
	for i := 0; i+4 <= len(body); i++ {
		if upper[i:i+4] == "FROM" && (i == 0 || !isWordByte(body[i-1])) && (i+4 >= len(body) || !isWordByte(body[i+4])) {
			fromIdx = i
			break
		}
	}
	if fromIdx < 0 {
		return ""
	}
	projection := strings.TrimSpace(body[len("SELECT"):fromIdx])
	// 安全校验：投影列表只允许标识符 / 星号 / 逗号 / 空白 / 点号 / 反引号
	for _, r := range projection {
		if !(r == '*' || r == ',' || r == '.' || r == '`' || r == '_' || r == ' ' || r == '\t' || r == '\n' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return ""
		}
	}
	return "SELECT " + strings.Join(columns, ", ") + " " + strings.TrimSpace(body[fromIdx:])
}

func isWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_'
}

// appendSort 把排序条件拼到 SQL（替换已有 ORDER BY，保留 LIMIT/FORMAT 等尾部子句）。
func appendSort(sql string, sorts []sortCondition) string {
	body := baseStatement(sql)
	if body == "" || len(sorts) == 0 {
		return ""
	}
	upper := strings.ToUpper(body)
	coreEnd := len(body)
	for _, kw := range []string{"LIMIT", "FORMAT", "SETTINGS", "INTO OUTFILE"} {
		if idx := clauseIndex(upper, kw); idx >= 0 && idx < coreEnd {
			coreEnd = idx
		}
	}
	core, tail := body[:coreEnd], body[coreEnd:]
	if idx := clauseIndex(strings.ToUpper(core), "ORDER BY"); idx >= 0 {
		core = core[:idx]
	}
	var parts []string
	for _, s := range sorts {
		dir := "ASC"
		if s.Desc {
			dir = "DESC"
		}
		parts = append(parts, quoteColumn(s.Column)+" "+dir)
	}
	orderBy := "ORDER BY " + strings.Join(parts, ", ")
	result := strings.TrimRight(core, " \t\r\n") + "\n" + orderBy
	if tail != "" {
		result += "\n" + strings.TrimSpace(tail)
	}
	return result
}
