package fyneapp

import (
	"image/color"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type sqlTokenKind int

const (
	sqlTokPlain sqlTokenKind = iota
	sqlTokComment
	sqlTokString
	sqlTokNumber
	sqlTokKeyword
	sqlTokFunc
	sqlTokType
	sqlTokIdentifier
)

type sqlToken struct {
	Kind  sqlTokenKind
	Text  string
	start int
	end   int
}

var sqlCommentColor = fyne.ThemeColorName("sqlComment")
var sqlStringColor = fyne.ThemeColorName("sqlString")
var sqlNumberColor = fyne.ThemeColorName("sqlNumber")
var sqlKeywordColor = fyne.ThemeColorName("sqlKeyword")
var sqlFuncColor = fyne.ThemeColorName("sqlFunc")
var sqlTypeColor = fyne.ThemeColorName("sqlType")

var sqlHighlightPalette = map[fyne.ThemeColorName]color.Color{
	sqlCommentColor: color.NRGBA{R: 0x6a, G: 0x73, B: 0x7d, A: 0xff},
	sqlStringColor:  color.NRGBA{R: 0x2e, G: 0x9e, B: 0x4f, A: 0xff},
	sqlNumberColor:  color.NRGBA{R: 0xb2, G: 0x6a, B: 0x00, A: 0xff},
	sqlKeywordColor: color.NRGBA{R: 0x1c, G: 0x6a, B: 0xd8, A: 0xff},
	sqlFuncColor:    color.NRGBA{R: 0x00, G: 0x7a, B: 0x8a, A: 0xff},
	sqlTypeColor:    color.NRGBA{R: 0x8b, G: 0x3f, B: 0xc0, A: 0xff},
}

var (
	sqlHighlightKeywords []string
	sqlHighlightFuncs    []string
	sqlHighlightTypes    []string
)

func init() {
	sqlHighlightKeywords = upperAll(sqlKeywordList)
	sqlHighlightFuncs = upperAll(sqlFuncList)
	sqlHighlightTypes = upperAll(sqlTypeList)
	sort.Strings(sqlHighlightKeywords)
	sort.Strings(sqlHighlightFuncs)
	sort.Strings(sqlHighlightTypes)
}

var sqlKeywordList = []string{
	"SELECT", "FROM", "WHERE", "AND", "OR", "NOT", "IN", "IS", "NULL", "LIKE",
	"BETWEEN", "INSERT", "INTO", "VALUES", "UPDATE", "SET", "DELETE", "CREATE",
	"TABLE", "DROP", "ALTER", "ADD", "COLUMN", "INDEX", "VIEW", "AS", "JOIN",
	"LEFT", "RIGHT", "INNER", "OUTER", "ON", "GROUP", "BY", "ORDER", "HAVING",
	"LIMIT", "OFFSET", "UNION", "ALL", "DISTINCT", "CASE", "WHEN", "THEN", "ELSE",
	"END", "EXISTS", "DESCRIBE", "SHOW", "USE", "DATABASE", "DATABASES", "TABLES",
	"CLUSTER", "CLUSTERS", "WITH", "EXPLAIN", "FORMAT", "PREPARE", "EXECUTE",
	"KILL", "QUERY", "SYSTEM", "TRUNCATE", "PARTITION", "PRIMARY", "KEY",
	"FOREIGN", "REFERENCES", "CHECK", "DEFAULT", "ENGINE", "TYPE", "PREWHERE",
	"SETTINGS", "SAMPLE", "MATERIALIZE", "ATTACH", "DETACH", "RENAME", "REPLACE",
	"GRANT", "REVOKE", "OPTIMIZE", "INTERSECT", "CROSS", "FULL", "SEMI", "TOP",
	"IF", "FIRST", "LAST", "ASC", "DESC", "ALIAS", "TEMPORARY", "WINDOW",
}

var sqlFuncList = []string{
	"abs", "any", "arrayJoin", "avg", "ceil", "coalesce", "concat", "count",
	"countDistinct", "dateDiff", "dateName", "dateTrunc", "exp", "floor", "greatest",
	"has", "hex", "if", "ifNull", "intDiv", "isNull", "least", "length", "log",
	"lower", "match", "max", "min", "now", "nullIf", "position", "pow", "quantile",
	"rand", "range", "replace", "repeat", "reverse", "round", "splitByChar",
	"splitByString", "sqrt", "startsWith", "substring", "sum", "toDate",
	"toDateTime", "toFloat64", "toInt64", "toJSON", "toString", "toUInt64",
	"trim", "tupleElement", "uniq", "uniqExact", "upper", "groupArray",
	"argMax", "argMin", "sumIf", "countIf", "formatDateTime", "formatReadableSize",
	"toStartOfDay", "toStartOfHour", "toStartOfMonth", "toStartOfWeek",
	"toStartOfYear", "toYYYYMM", "toYYYYMMDD", "arrayMap", "arrayFilter",
	"arraySum", "arrayDistinct", "arrayEnumerate", "groupUniqArray", "quantiles",
	"median", "quantileExact", "stddevPop", "stddevSamp", "sumMap", "windowFunnel",
}

var sqlTypeList = []string{
	"Array", "Bool", "Date", "DateTime", "DateTime64", "Decimal", "Decimal32",
	"Decimal64", "Decimal128", "Enum", "Enum8", "Enum16", "FixedString", "Float32",
	"Float64", "IPv4", "IPv6", "Int8", "Int16", "Int32", "Int64", "Int128",
	"Int256", "Interval", "LowCardinality", "Map", "Nested", "Nothing",
	"Nullable", "String", "Tuple", "UUID", "UInt8", "UInt16", "UInt32", "UInt64",
	"UInt128", "UInt256", "AggregateFunction", "SimpleAggregateFunction",
	"CHAR", "VARCHAR", "TEXT", "BLOB", "INT", "BIGINT", "SMALLINT", "TINYINT",
	"DOUBLE", "FLOAT", "DECIMAL", "BOOLEAN", "TIMESTAMP", "DATETIME", "NUMERIC",
}

func upperAll(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = strings.ToUpper(s)
	}
	return out
}

func sqlWords() []string {
	out := make([]string, 0, len(sqlHighlightKeywords)+len(sqlHighlightFuncs)+len(sqlHighlightTypes))
	out = append(out, sqlHighlightKeywords...)
	out = append(out, sqlHighlightFuncs...)
	out = append(out, sqlHighlightTypes...)
	return out
}

func isSQLIdentRune(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return true
	case r == '_', r == '.':
		return true
	}
	return false
}

func isSQLDigit(r rune) bool { return r >= '0' && r <= '9' }

func tokenizeSQL(text string) []sqlToken {
	var toks []sqlToken
	chars := []rune(text)
	n := len(chars)
	i := 0
	emit := func(kind sqlTokenKind, start int) {
		toks = append(toks, sqlToken{Kind: kind, Text: string(chars[start:i]), start: start, end: i})
	}
	for i < n {
		c := chars[i]
		switch {
		case c == '-' && i+1 < n && chars[i+1] == '-':
			start := i
			for i < n && chars[i] != '\n' {
				i++
			}
			emit(sqlTokComment, start)
		case c == '#':
			start := i
			for i < n && chars[i] != '\n' {
				i++
			}
			emit(sqlTokComment, start)
		case c == '/' && i+1 < n && chars[i+1] == '*':
			start := i
			i += 2
			for i+1 < n && !(chars[i] == '*' && chars[i+1] == '/') {
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			emit(sqlTokComment, start)
		case c == '\'' || c == '"' || c == '`':
			quote := c
			start := i
			i++
			for i < n {
				if chars[i] == '\\' && quote == '\'' && i+1 < n {
					i += 2
					continue
				}
				if chars[i] == quote {
					if i+1 < n && chars[i+1] == quote {
						i += 2
						continue
					}
					i++
					break
				}
				i++
			}
			if i > n {
				i = n
			}
			emit(sqlTokString, start)
		case isSQLDigit(c) || (c == '.' && i+1 < n && isSQLDigit(chars[i+1])):
			start := i
			i++
			for i < n {
				b := chars[i]
				if isSQLDigit(b) || b == '.' || b == 'e' || b == 'E' {
					i++
					continue
				}
				if (b == '+' || b == '-') && i > 0 && (chars[i-1] == 'e' || chars[i-1] == 'E') {
					i++
					continue
				}
				break
			}
			emit(sqlTokNumber, start)
		case isSQLIdentRune(c):
			start := i
			for i < n && isSQLIdentRune(chars[i]) {
				i++
			}
			kind := classifySQLWord(string(chars[start:i]))
			toks = append(toks, sqlToken{Kind: kind, Text: string(chars[start:i]), start: start, end: i})
		default:
			start := i
			i++
			emit(sqlTokPlain, start)
		}
	}
	return toks
}

func classifySQLWord(word string) sqlTokenKind {
	up := strings.ToUpper(word)
	if up == "" {
		return sqlTokPlain
	}
	if inWordList(up, sqlHighlightKeywords) {
		return sqlTokKeyword
	}
	if inWordList(up, sqlHighlightFuncs) {
		return sqlTokFunc
	}
	if inWordList(up, sqlHighlightTypes) {
		return sqlTokType
	}
	return sqlTokIdentifier
}

func inWordList(word string, list []string) bool {
	i := sort.SearchStrings(list, word)
	return i < len(list) && list[i] == word
}

func sqlGridStyle(kind sqlTokenKind) widget.TextGridStyle {
	c, ok := sqlHighlightPalette[sqlKindColorName(kind)]
	if !ok {
		return nil
	}
	return &widget.CustomTextGridStyle{
		TextStyle: fyne.TextStyle{Monospace: true},
		FGColor:   c,
		BGColor:   color.Transparent,
	}
}

func sqlKindColorName(kind sqlTokenKind) fyne.ThemeColorName {
	switch kind {
	case sqlTokKeyword:
		return sqlKeywordColor
	case sqlTokFunc:
		return sqlFuncColor
	case sqlTokType:
		return sqlTypeColor
	case sqlTokNumber:
		return sqlNumberColor
	case sqlTokString:
		return sqlStringColor
	case sqlTokComment:
		return sqlCommentColor
	}
	return ""
}

type transparentTextGridTheme struct {
	fyne.Theme
}

func (t transparentTextGridTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground, theme.ColorNameInputBackground, theme.ColorNameInputBorder:
		return color.NRGBA{}
	}
	if c, ok := sqlHighlightPalette[name]; ok {
		return c
	}
	return t.Theme.Color(name, variant)
}

// 多光标额外位置在着色层的高亮底色（半透明蓝，不遮挡下层文字）。
var multiCursorHighlightBG = color.NRGBA{R: 70, G: 150, B: 255, A: 120}

// transparentHighlightTheme 用于 RichText 着色层：解析语法高亮自定义色名，
// 并让背景/描边透明（只叠文字），其余颜色回落到基础主题。
// ColorNameInputBackground 例外：它用于 inline-code 段的背景矩形，这里返回
// 多光标高亮色，使被标记为 codeInline 的字符显示底色。普通文本段不绘制背景，
// 因此不受影响（Entry 输入层用独立的 transparentEntryTheme，仍保持全透明）。
type transparentHighlightTheme struct {
	fyne.Theme
}

func (t transparentHighlightTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground, theme.ColorNameInputBorder:
		return color.NRGBA{}
	case theme.ColorNameInputBackground:
		return multiCursorHighlightBG
	}
	if c, ok := sqlHighlightPalette[name]; ok {
		return c
	}
	return t.Theme.Color(name, variant)
}

type completionItem struct {
	Label      string
	Detail     string
	InsertText string // 可选：实际插入编辑器的文本（库表/函数会补全反引号或左括号）
}

func sqlCompletionCandidates(prefix string, columns []string, tables []string) []completionItem {
	up := strings.ToUpper(prefix)
	items := make([]completionItem, 0, 64)
	seen := make(map[string]bool)
	add := func(name, detail string) {
		if name == "" {
			return
		}
		key := strings.ToUpper(name)
		if seen[key] || !strings.HasPrefix(key, up) {
			return
		}
		seen[key] = true
		items = append(items, completionItem{Label: name, Detail: detail})
	}
	for _, c := range columns {
		add(c, "字段")
	}
	for _, t := range tables {
		add(t, "表")
	}
	for _, k := range sqlKeywordList {
		add(k, "关键字")
	}
	for _, f := range sqlHighlightFuncs {
		add(strings.ToLower(f), "函数")
	}
	for _, t := range sqlTypeList {
		add(t, "类型")
	}
	sortItemsByRank(items)
	return items
}

func sortItemsByRank(items []completionItem) {
	sort.SliceStable(items, func(i, j int) bool {
		ri, rj := completionRank(items[i].Detail), completionRank(items[j].Detail)
		if ri != rj {
			return ri < rj
		}
		return items[i].Label < items[j].Label
	})
}

func completionRank(detail string) int {
	switch detail {
	case "字段":
		return 0
	case "表":
		return 1
	case "关键字":
		return 2
	case "函数":
		return 3
	case "类型":
		return 4
	}
	return 5
}
