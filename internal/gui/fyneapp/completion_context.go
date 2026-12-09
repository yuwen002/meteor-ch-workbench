package fyneapp

import (
	"strings"
	"time"
)

// 补全上下文：根据光标前的 SQL 判断应当优先给表、列还是通用候选。
type sqlCompletionContext int

const (
	completionGeneral sqlCompletionContext = iota
	completionTable
	completionColumn
	completionNone // 注释或字符串中，不触发补全
)

// sqlCompletionContextAt 在光标位置分析 SQL 上下文。
func sqlCompletionContextAt(chars []rune, cursor int) sqlCompletionContext {
	if cursor < 0 || cursor > len(chars) {
		return completionNone
	}
	// 光标落在注释 / 字符串 token 内时不触发补全
	for _, tok := range tokenizeSQL(string(chars)) {
		if tok.Kind == sqlTokComment || tok.Kind == sqlTokString {
			if cursor > tok.start && cursor <= tok.end {
				return completionNone
			}
		}
	}
	// 跳过光标前的空白，检查是否紧跟在 '.' 后（db. / 别名.）
	i := cursor - 1
	for i >= 0 && (chars[i] == ' ' || chars[i] == '\t' || chars[i] == '\n' || chars[i] == '\r') {
		i--
	}
	if i >= 0 && chars[i] == '.' {
		return completionColumn
	}
	// 取光标前最近的完整单词：FROM / JOIN / INTO / TABLE 之后补库表
	end := i + 1
	start := end
	for start > 0 && isCompletionRune(chars[start-1]) {
		start--
	}
	if start == end {
		return completionGeneral
	}
	word := strings.ToUpper(string(chars[start:end]))
	switch word {
	case "FROM", "JOIN", "INTO", "TABLE", "USING":
		return completionTable
	}
	// SELECT 列表与 WHERE 中以列候选优先（仍保留表与关键字）
	return completionGeneral
}

// contextualCompletionCandidates 与 sqlCompletionCandidates 类似，但按上下文裁剪候选，
// 并为库表 / 函数设置更合适的插入文本。
func contextualCompletionCandidates(prefix string, ctx sqlCompletionContext, columns, tables []string) []completionItem {
	if ctx == completionNone {
		return nil
	}
	up := strings.ToUpper(prefix)
	items := make([]completionItem, 0, 64)
	seen := make(map[string]bool)
	add := func(name, detail, insert string) {
		if name == "" {
			return
		}
		key := strings.ToUpper(name)
		if seen[key] || !strings.HasPrefix(key, up) {
			return
		}
		seen[key] = true
		if insert == "" {
			insert = name
		}
		items = append(items, completionItem{Label: name, Detail: detail, InsertText: insert})
	}
	if ctx != completionTable {
		for _, c := range columns {
			add(c, "字段", c)
		}
	}
	for _, t := range tables {
		insert := t
		if strings.Contains(t, ".") {
			parts := strings.SplitN(t, ".", 2)
			insert = "`" + parts[0] + "`.`" + parts[1] + "`"
		} else {
			insert = "`" + t + "`"
		}
		add(t, "表", insert)
	}
	if ctx != completionTable && ctx != completionColumn {
		for _, k := range sqlKeywordList {
			add(k, "关键字", k)
		}
		for _, f := range sqlHighlightFuncs {
			name := strings.ToLower(f)
			add(name, "函数", name+"(")
		}
		for _, t := range sqlTypeList {
			add(t, "类型", t)
		}
	}
	sortItemsByRank(items)
	return items
}

// tableHintCache 保存按连接缓存的库表候选，2 分钟内复用，避免连续输入反复遍历元数据。
type tableHintCache struct {
	connID string
	at     time.Time
	values []string
}

const tableHintTTL = 2 * time.Minute

func (mw *MainWindow) refreshTableHintCache() []string {
	cache := mw.dbCache[mw.activeConnID]
	var values []string
	if cache != nil {
		for db, tables := range cache.tables {
			for _, t := range tables {
				values = append(values, db+"."+t.Name)
			}
		}
		for db, views := range cache.views {
			for _, v := range views {
				values = append(values, db+"."+v.Name)
			}
		}
	}
	mw.tableHints = tableHintCache{
		connID: mw.activeConnID,
		at:     time.Now(),
		values: values,
	}
	return values
}

func (mw *MainWindow) cachedTableHints() []string {
	if mw.tableHints.connID != mw.activeConnID ||
		time.Since(mw.tableHints.at) > tableHintTTL ||
		mw.tableHints.values == nil {
		return mw.refreshTableHintCache()
	}
	return mw.tableHints.values
}
