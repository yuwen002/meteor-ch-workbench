package fyneapp

import (
	"os"
	"reflect"
	"strings"
)

// i18n：界面语言偏好持久化到 settings.json。
//
// 架构：所有文案收敛到 LanguagePack 注册表。每种语言是一个独立的包，
// 包含结构化文案（langStrings，供菜单/工具栏直接取值）与平铺字典
// （Dictionary，供 tr() 按中文原文翻译对话框/状态栏等散落文案）。
// 新增语言只需 RegisterLanguagePack 一个新包，UI 代码零改动。

type langStrings struct {
	File, Edit, Navigate, Database, Window, Help         string
	NewConnection, NewTab, SaveSQL, Exit, Quit           string
	OpenSQL                                              string
	ToggleComment, FormatSQL, ClearEditor, QuerySettings string
	RefreshSidebar, TestConn, Explain                    string
	RenameTab, CloseTab, About                           string
	Run, Stop, Refresh, Export                           string
	Search, AllColumns, PageSize, Prev, Next             string
	Results, ExplainMenu, AutoRefresh, MultiFilter       string
	RestoreColumns, Language                             string

	LastError, Tip, NoError, ErrorDetail                 string
	AboutTitle, AboutMsg                                 string
	SwitchedFmt, Comment, Clear, Format                  string
	ConnLabel, NewConnShort, NewTabShort, SelectConnHint string
	HideEditor, ShowEditor                               string
	PendingFmt, Apply, Discard, FillEditor               string
	SearchPlaceholder                                    string
}

var zhStringsDefault = langStrings{
	File: "文件(F)", Edit: "编辑(E)", Navigate: "导航(N)", Database: "数据库(D)", Window: "窗口(W)", Help: "帮助(H)",
	NewConnection: "新建连接", NewTab: "新建标签", SaveSQL: "保存 SQL 到文件", Exit: "退出", Quit: "退出",
	OpenSQL:       "打开 SQL 文件",
	ToggleComment: "切换注释", FormatSQL: "格式化 SQL", ClearEditor: "清空编辑器", QuerySettings: "查询设置（行数上限）",
	RefreshSidebar: "刷新侧边栏", TestConn: "测试当前连接", Explain: "EXPLAIN 当前 SQL",
	RenameTab: "重命名当前标签", CloseTab: "关闭当前标签", About: "关于 Meteor CH Workbench",
	Run: "▶ 执行", Stop: "■ 停止", Refresh: "刷新", Export: "导出结果",
	Search: "搜索:", AllColumns: "全列", PageSize: "每页:", Prev: "上一页", Next: "下一页",
	Results: "查询结果", ExplainMenu: "EXPLAIN", AutoRefresh: "定时刷新", MultiFilter: "多条件筛选",
	RestoreColumns: "恢复隐藏列", Language: "语言 / Language",

	LastError: "查看上次错误原文", Tip: "提示", NoError: "暂无错误记录", ErrorDetail: "错误原文",
	AboutTitle: "关于 Meteor CH Workbench",
	AboutMsg: "Meteor CH Workbench\n\n基于 Go + Fyne v2 的 ClickHouse 管理工具\n" +
		"Wails/Vue → 纯 Go + Fyne 重构版\n\n作者：浮笙\n邮箱：yuwen002@163.com",
	SwitchedFmt: "界面语言已切换为 %s。", Comment: "// 注释", Clear: "🗑 清空", Format: "⟳ 格式化",
	ConnLabel: "连接:", NewConnShort: "+ 新连接", NewTabShort: "+ 新标签", SelectConnHint: "选择连接...",
	HideEditor: "▲ 隐藏编辑器", ShowEditor: "▼ 显示编辑器",
	PendingFmt: "待提交 %d 项修改", Apply: "✔ 应用", Discard: "✕ 撤销", FillEditor: "填入编辑器",
	SearchPlaceholder: "🔍 搜索结果...",
}

var enStringsDefault = langStrings{
	File: "File(F)", Edit: "Edit(E)", Navigate: "Navigate(N)", Database: "Database(D)", Window: "Window(W)", Help: "Help(H)",
	NewConnection: "New connection", NewTab: "New tab", SaveSQL: "Save SQL to file", Exit: "Exit", Quit: "Exit",
	OpenSQL:       "Open SQL file",
	ToggleComment: "Toggle comment", FormatSQL: "Format SQL", ClearEditor: "Clear editor", QuerySettings: "Query settings (row limit)",
	RefreshSidebar: "Refresh sidebar", TestConn: "Test current connection", Explain: "EXPLAIN current SQL",
	RenameTab: "Rename current tab", CloseTab: "Close current tab", About: "About Meteor CH Workbench",
	Run: "▶ Run", Stop: "■ Stop", Refresh: "Refresh", Export: "Export result",
	Search: "Search:", AllColumns: "All columns", PageSize: "Page size:", Prev: "Prev", Next: "Next",
	Results: "Query result", ExplainMenu: "EXPLAIN", AutoRefresh: "Auto refresh", MultiFilter: "Multi-condition filter",
	RestoreColumns: "Restore columns", Language: "Language / 语言",

	LastError: "View last error", Tip: "Tip", NoError: "No error recorded", ErrorDetail: "Error details",
	AboutTitle: "About Meteor CH Workbench",
	AboutMsg: "Meteor CH Workbench\n\nA ClickHouse client built with Go + Fyne v2\n" +
		"Rewritten from Wails/Vue to pure Go + Fyne\n\nAuthor: Fusheng\nEmail: yuwen002@163.com",
	SwitchedFmt: "Interface language switched to %s.", Comment: "// Comment", Clear: "🗑 Clear", Format: "⟳ Format",
	ConnLabel: "Connection:", NewConnShort: "+ New conn", NewTabShort: "+ New tab", SelectConnHint: "Select connection...",
	HideEditor: "▲ Hide editor", ShowEditor: "▼ Show editor",
	PendingFmt: "%d pending edits", Apply: "✔ Apply", Discard: "✕ Discard", FillEditor: "Fill editor",
	SearchPlaceholder: "🔍 Search results...",
}

// LanguagePack 是一种语言的完整文案包。
type LanguagePack struct {
	Code       string            // 语言代码，如 zh / en / ja
	Name       string            // 菜单中显示的本地化名称，如 中文 / English / 日本語
	Strings    langStrings       // 结构化文案（菜单、工具栏、状态栏等高频取值）
	Dictionary map[string]string // 平铺字典：中文原文 → 该语言译文；源语言可留空
}

var (
	languagePacks    = map[string]*LanguagePack{}
	languageOrder    []string
	defaultLanguage  = "zh"
	fallbackLanguage = "en"
)

// RegisterLanguagePack 注册一种语言。代码大小写不敏感；后注册的同代码覆盖前者。
// 新增语言包时只需调用本函数，UI 代码无需任何改动。
func RegisterLanguagePack(pack LanguagePack) {
	code := strings.ToLower(strings.TrimSpace(pack.Code))
	if code == "" {
		return
	}
	pack.Code = code
	if _, exists := languagePacks[code]; !exists {
		languageOrder = append(languageOrder, code)
	}
	languagePacks[code] = &pack
}

// SupportedLanguages 返回按注册顺序排列的语言代码列表。
func SupportedLanguages() []string {
	out := make([]string, len(languageOrder))
	copy(out, languageOrder)
	// 未注册任何包时保证至少有内置语言可用
	if len(out) == 0 {
		ensureBuiltinPacks()
		out = make([]string, len(languageOrder))
		copy(out, languageOrder)
	}
	return out
}

func ensureBuiltinPacks() {
	if len(languagePacks) > 0 {
		return
	}
	RegisterLanguagePack(LanguagePack{
		Code: "zh", Name: "中文", Strings: zhStringsDefault,
	})
	RegisterLanguagePack(LanguagePack{
		Code: "en", Name: "English", Strings: enStringsDefault, Dictionary: zhToEn,
	})
}

// detectLanguage 按系统语言探测默认语言，返回匹配到的已注册语言代码。
func detectLanguage() string {
	loc := os.Getenv("LANG")
	if loc == "" {
		loc = os.Getenv("LC_ALL")
	}
	if loc == "" {
		loc = os.Getenv("LANGUAGE")
	}
	if strings.TrimSpace(loc) == "" {
		return defaultLanguage // 系统语言未知时用默认语言
	}
	return resolveLanguage(loc)
}

// normalizeLanguage 把任意语言标签（zh-CN / en_US / ja / 未知）归一到已注册代码。
// 未知语言回退到 fallbackLanguage。
func normalizeLanguage(lang string) string {
	code := resolveLanguage(lang)
	if code == "" {
		return fallbackLanguage
	}
	return code
}

func resolveLanguage(lang string) string {
	ensureBuiltinPacks()
	lower := strings.ToLower(strings.TrimSpace(lang))
	if lower == "" {
		return fallbackLanguage // 空/未知标签回退英文（兼容旧行为）
	}
	// 精确匹配（zh / en / ja）
	if _, ok := languagePacks[lower]; ok {
		return lower
	}
	// 区域标签前缀（zh-CN → zh, en_US → en）
	if idx := strings.IndexAny(lower, "-_"); idx > 0 {
		base := lower[:idx]
		if _, ok := languagePacks[base]; ok {
			return base
		}
	}
	// 兼容旧的 zh_* 判定：即便 zh 包未注册也尝试匹配任意以 zh 开头的代码
	for code := range languagePacks {
		if strings.HasPrefix(lower, code) {
			return code
		}
	}
	return ""
}

// stringsFor 返回某语言的结构化文案。未提供的字段逐项回退到 fallback 语言，
// 因此新增语言包只需填写想翻译的字段，其余自动继承，UI 代码零改动。
func stringsFor(lang string) langStrings {
	ensureBuiltinPacks()
	result := enStringsDefault // fallback 基线
	code := normalizeLanguage(lang)
	if pack := languagePacks[code]; pack != nil {
		src := reflect.ValueOf(pack.Strings)
		dst := reflect.ValueOf(&result).Elem()
		for i := 0; i < src.NumField(); i++ {
			v := src.Field(i).String()
			if v != "" {
				dst.Field(i).SetString(v)
			}
		}
	}
	return result
}

// LanguageName 返回某语言的本地化显示名。
func LanguageName(code string) string {
	ensureBuiltinPacks()
	if pack := languagePacks[normalizeLanguage(code)]; pack != nil {
		return pack.Name
	}
	return code
}

// ---------- 全局翻译表：对话框 / 面板等静态文案 ----------

var currentLang = "zh"

// SetCurrentLang 同步全局语言，供 tr() 使用（MainWindow 构造与切换时调用）。
func SetCurrentLang(lang string) {
	code := normalizeLanguage(lang)
	if code != "" {
		currentLang = code
	}
}

// tr 按当前语言翻译文案。查找顺序：当前语言字典 → fallback 语言字典 → 原文。
// 源语言（默认语言，中文）直接返回原文；新语言包只需提供部分字典项，
// 其余自动回退到 fallback 语言，不会出现大片中文。
func tr(s string) string {
	ensureBuiltinPacks()
	if currentLang == defaultLanguage {
		return s // 源语言，字典键即中文原文
	}
	if pack := languagePacks[currentLang]; pack != nil {
		if translated, ok := pack.Dictionary[s]; ok {
			return translated
		}
	}
	if currentLang != fallbackLanguage {
		if pack := languagePacks[fallbackLanguage]; pack != nil {
			if translated, ok := pack.Dictionary[s]; ok {
				return translated
			}
		}
	}
	return s
}

// zhToEn 是英文包的字典（中文原文 → 英文）。注册英文语言包时传入。
// 新增语言只需提供同类字典并调用 RegisterLanguagePack。
var zhToEn = map[string]string{
	"升序": "Ascending", "过滤": "Filter", "降序": "Descending", "(根级)": "(Root)", "(空)": "(empty)",
	"+ 分组": "+ Group", "+ 收藏": "+ Favorite", "+ 添加列": "+ Add column", "+ 添加条件": "+ Add condition",
	"+ 连接": "+ Connection", "ALTER 预览": "ALTER preview", "SQL 预览": "SQL preview", "USE 数据库": "USE database",
	"⚡ 连接": "⚡ Connect", "✏️ 重命名分组": "✏️ Rename group", "✏️ 编辑分组 / 颜色": "✏️ Edit group / color",
	"标识颜色": "Accent color", "无": "None", "➕ 新建连接": "➕ New connection",
	"⟳ 刷新": "⟳ Refresh", "上移 ↑": "Move up ↑", "下移 ↓": "Move down ↓",
	"不限制（慎用，超大结果可能拖垮界面）": "Unlimited (caution: huge results may slow the UI)", "中文": "Chinese",
	"为当前 SQL 起个名字": "Name this SQL", "主机": "Host",
	"从 SELECT 投影中删除列 %q 并重新执行？": "Remove column %q from SELECT projection and re-run?",
	"传输压缩": "Transfer compression", "侧边栏已刷新": "Sidebar refreshed", "保存": "Save",
	"保存 SQL 到文件": "Save SQL to file", "保存成功": "Saved successfully", "保存失败: %v": "Failed to save: %v",
	"打开 SQL 文件": "Open SQL file", "读取文件失败: %v": "Failed to read file: %v",
	"已打开: %s": "Opened: %s",
	"另存为":     "Save as", "SQL 文件 (*.sql)": "SQL file (*.sql)",
	"修改 %s": "Edit %s", "值": "Value", "值类型": "Value type", "停止": "Stop",
	"共 %d 行": "%d rows total", "共 %d 行（搜索匹配 %d 行）": "%d rows total (%d matched)",
	"关闭": "Close", "分组不存在: %s": "Group not found: %s", "分组名称": "Group name",
	"列": "Column", "列名": "Column name", "列定义": "Column definitions",
	"列定义（名称 / 类型 / 默认值 / 注释 / 删除）": "Column definitions (name / type / default / comment / delete)",
	"创建": "Create", "删除": "Delete", "删除分组": "Delete group", "删除收藏": "Delete favorite",
	"删除连接": "Delete connection", "加入待提交": "Add to pending",
	"加载数据库失败: %v": "Failed to load databases: %v", "包含密码": "Include password", "协议": "Protocol",
	"即将执行 %d 条 ALTER UPDATE：": "About to execute %d ALTER UPDATE statements:",
	"可视化建表":                   "Visual table creation", "名称不能为空": "Name cannot be empty",
	"启用传输压缩 (LZ4)":      "Enable transfer compression (LZ4)",
	"在此数据库创建表...":       "Create table in this database...",
	"在编辑器生成 UPDATE（%s）": "Generate UPDATE in editor (%s)",
	"复制":                "Copy", "复制为 SQL 字面量": "Copy as SQL literal", "复制单元格": "Copy cell",
	"复制整行 (INSERT)": "Copy row (INSERT)", "复制整行 (TSV)": "Copy row (TSV)",
	"复制此列全部值": "Copy all values in column", "复制此列去重值": "Copy distinct values in column",
	"多光标：%d 个（输入时同步，Esc 取消）": "Multi-cursor: %d (synchronized input, Esc to cancel)",
	"失败": "Failed", "如 id, created_at（MergeTree 系列可留空）": "e.g. id, created_at (can be empty for MergeTree)",
	"字符串": "String", "安全连接": "Secure connection", "安全连接 (TLS / HTTPS)": "Secure connection (TLS / HTTPS)",
	"定位列": "Key column", "定位策略：": "Key strategy:",
	"定时刷新已停止": "Auto refresh stopped", "定时刷新已启用（每 %d 秒）": "Auto refresh enabled (every %d seconds)",
	"密码": "Password", "导入": "Import", "导入配置": "Import config", "导出": "Export",
	"导出失败: %w": "Export failed: %w", "导出成功": "Export successful", "导出格式": "Export format",
	"导出结果集": "Export result set", "导出配置": "Export config", "导出配置 (": "Export config (",
	"就绪": "Ready", "已从 SQL 删除列": "Column removed from SQL",
	"已加入待提交（%d 项）": "Added to pending (%d items)", "已取消多光标": "Multi-cursor cancelled",
	"已复制 %d 个值": "Copied %d values", "已复制 %d 个去重值": "Copied %d distinct values",
	"已导出 %d 行到 %s":          "Exported %d rows to %s",
	"已将 %d 条 ALTER 语句填入编辑器": "Filled %d ALTER statements into editor",
	"已应用 %d 项修改（%.1fms）":    "Applied %d changes (%.1fms)",
	"已应用多条件筛选":              "Multi-condition filter applied", "已恢复全部隐藏列": "All hidden columns restored",
	"已执行 %d 条 ALTER 语句": "Executed %d ALTER statements", "已按": "Applied by",
	"已撤销 %d 项待提交修改": "Discarded %d pending edits", "已断开连接: %s": "Disconnected: %s",
	"已生成集群查询:": "Generated cluster query:", "已连接，加载 %d 个数据库": "Connected, loaded %d databases",
	"已选择: %s.%s（双击执行 SELECT）": "Selected: %s.%s (double-click to SELECT)",
	"已选择数据库: %s":              "Database selected: %s", "已选择连接: %s": "Connection selected: %s",
	"应用": "Apply", "应用失败": "Apply failed", "应用失败：%w": "Apply failed: %w",
	"应用待提交修改": "Apply pending edits", "建表成功": "Table created", "引擎": "Engine",
	"当前 SQL 不支持": "Current SQL not supported", "当前生效条件：WHERE": "Active filter: WHERE",
	"当前生效条件：无": "Active filter: none", "成功": "Success",
	"成功 %d 项，失败 %d 项；失败项已保留在待提交队列。": "%d succeeded, %d failed; failed items kept in pending queue.",
	"所属分组": "Group", "所有连接": "All connections", "手动指定列": "Manual key column",
	"打开文件失败: %w": "Failed to open file: %w", "执行中...": "Executing...", "执行变更": "Apply changes",
	"执行失败": "Execution failed", "执行建表": "Create table",
	"按 %s 升序": "ORDER BY %s ASC", "按 %s 过滤": "Filter by %s", "按 %s 降序": "ORDER BY %s DESC",
	"按此值过滤...": "Filter by this value...", "提示": "Tip",
	"搜索标题或 SQL...": "Search title or SQL...", "操作符": "Operator", "收藏": "Favorites",
	"收藏 SQL": "Favorite SQL", "改写 SQL": "Rewrite SQL", "改写 SQL 删除此列": "Rewrite SQL to remove this column",
	"数值": "Number", "数据库": "Database", "新值": "New value", "新增列（名称 / 类型）": "New column (name / type)",
	"新建分组": "New group", "无变更": "No changes", "无可用列": "No columns available",
	"无法加载表结构: %v":          "Failed to load table schema: %v",
	"无法生成 WHERE 条件，请检查定位列": "Cannot generate WHERE clause, check key column",
	"无法获取连接配置: %w":         "Failed to get connection config: %w", "日期时间": "DateTime",
	"暂无错误记录": "No error recorded", "未命名": "Untitled", "未找到可用的导出格式": "No export formats available",
	"查看上次错误原文": "View last error", "查看所有表": "Show all tables", "查询历史": "Query history",
	"查询结果": "Query result", "查询设置": "Query settings", "查询设置已保存": "Query settings saved",
	"查询设置（行数上限）": "Query settings (row limit)", "标题": "Title", "格式:": "Format:",
	"格式化 SQL": "Format SQL", "格式自动识别": "Auto-detect type", "正在取消...": "Cancelling...",
	"正在查询: %s": "Querying: %s", "每 10 秒": "Every 10 seconds", "每 30 秒": "Every 30 seconds",
	"每 300 秒": "Every 300 seconds", "每 5 秒": "Every 5 seconds", "每 60 秒": "Every 60 seconds",
	"每页:": "Page size:", "没有可导出的列": "No columns to export", "没有可导出的结果集": "No result set to export",
	"没有需要执行的变更": "No changes to apply", "注释（可选）": "Comment (optional)",
	"测试当前连接": "Test current connection", "测试连接": "Test connection", "清空": "Clear",
	"清空编辑器": "Clear editor", "用户名": "User", "界面语言已切换为 %s。": "Interface language switched to %s.",
	"目标表": "Target table", "确定删除 %q 吗？": "Delete %q?",
	"确定要删除此分组吗？分组内的连接不会被删除。": "Delete this group? Connections inside will not be deleted.",
	"确定要删除表 %s 吗？此操作不可恢复！":   "Delete table %s? This cannot be undone!",
	"确定要删除连接 %q 吗？":          "Delete connection %q?", "确定要清空当前 SQL 吗？": "Clear current SQL?",
	"确定要清空表 %s 的全部数据吗？此操作不可恢复！": "Truncate all data in table %s? This cannot be undone!",
	"确认危险操作": "Confirm dangerous operation", "秒数": "Seconds", "移到根级": "Move to root",
	"端口": "Port", "粘贴配置文件内容...": "Paste config content...", "编辑分组": "Edit group",
	"编辑单元格": "Edit cell", "编辑表结构": "Edit table structure", "编辑表结构...": "Edit table structure...",
	"编辑连接": "Edit connection", "耗时 %.1fms  行数 %d": "%.1fms  %d rows",
	"自动": "Auto", "自动（主键 / 唯一列 / 全列）": "Auto (PK / unique / all columns)",
	"自动：优先非空唯一列，否则使用全部列": "Auto: prefer non-empty unique column, otherwise all columns",
	"自定义定时刷新":            "Custom auto refresh", "自定义间隔...": "Custom interval...",
	"至少需要保留一个标签": "At least one tab must remain", "至少需要保留一列可见": "At least one column must remain visible",
	"行数上限（100 - 1000000）": "Row limit (100 - 1000000)", "表名": "Table name", "表注释": "Table comment",
	"请先在左侧选择一个连接": "Select a connection on the left first", "请先执行一条查询": "Run a query first",
	"请先输入一条可解释的 SELECT / WITH 查询": "Enter an explainable SELECT / WITH query first",
	"请先选中一条收藏":                    "Select a favorite first", "请先选择一个连接": "Select a connection first",
	"请先选择连接": "Select a connection first", "请填写表名和至少一个列": "Enter table name and at least one column",
	"请填写表名和至少一个列名/类型":       "Enter table name and at least one column name/type",
	"请至少填写一条筛选条件":           "Add at least one filter condition",
	"请输入 1 - 86400 之间的整数秒数": "Enter an integer between 1 and 86400 seconds",
	"请输入合法数字":               "Enter a valid number", "连接": "Connection", "连接:": "Connection:",
	"连接名称": "Connection name", "连接失败: %w": "Connection failed: %w",
	"连接成功！\n连接: %s": "Connected!\nConnection: %s", "连接测试通过": "Connection test passed", "已连通 %s:%d": "Connected to %s:%d",
	"退出": "Exit", "选择连接...": "Select connection...", "未选择连接": "No connection", "部分失败": "Partial failure",
	"▲ 隐藏编辑器": "▲ Hide editor", "▼ 显示编辑器": "▼ Show editor",
	"配置": "Config", "配置已导入，请刷新连接列表": "Config imported, refresh connection list",
	"重命名": "Rename", "重命名当前标签": "Rename current tab", "重命名收藏": "Rename favorite",
	"重命名标签": "Rename tab", "重连": "Reconnect", "错误原文": "Error details",
	"间隔秒数（1 - 86400）": "Interval in seconds (1 - 86400)", "隐藏此列": "Hide this column",
	"默认值（可选）": "Default value (optional)", "默认数据库": "Default database",
	"📁 新建分组": "📁 New group", "📂 移动到分组": "📂 Move to group", "🔄 重连": "🔄 Reconnect",
	"🔌 断开连接": "🔌 Disconnect", "🔍 搜索结果...": "🔍 Search results...", "🗄 集群节点": "🗄 Cluster node",
	"🗑 删除分组": "🗑 Delete group", "🗑 清空": "🗑 Clear",

	"取消": "Cancel", "全列": "All columns", "历史": "History",
	"多条件筛选": "Multi-condition filter", "定时刷新": "Auto refresh", "新建连接": "New connection",
	"已按 %s 升序": "Ordered by %s ASC", "已按 %s 降序": "Ordered by %s DESC",
	"已从 SQL 删除列 %s":   "Column %s removed from SQL",
	"已生成集群查询: %s":     "Generated cluster query: %s",
	"当前生效条件：WHERE %s": "Active filter: WHERE %s",
	"已按 %s 过滤":        "Filtered by %s", "移动到 %s": "Move to %s",
	"查询失败: %s": "Query failed: %s", "%s，已重新执行": "%s, re-executed",
	"手动指定列 %s":                                     "Manual key column %s",
	"\n...（更多语句已省略）":                               "\n... (more statements omitted)",
	"-- Ctrl+Enter 执行查询\nSELECT 1":                 "-- Ctrl+Enter to run query\nSELECT 1",
	"ALTER TABLE `%s` UPDATE `%s` = <新值> WHERE %s": "ALTER TABLE `%s` UPDATE `%s` = <new value> WHERE %s",

	// 2026-12-08 细粒度迁移新增文案
	"已复制单元格": "Copied cell", "已复制 SQL 字面量": "Copied SQL literal",
	"已复制列名": "Copied column name", "已复制整行": "Copied row", "已复制 INSERT": "Copied INSERT",
	"已复制全部 %d 行为 INSERT": "Copied all %d rows as INSERT", "已复制全部列名": "Copied all column names",
	"已复制导出内容": "Copied exported content", "拖动补全浮层": "Drag completion popup",
	"下次刷新 %ds": "Next refresh in %ds", "清除筛选": "Clear filter",
	"展开原文": "Show details", "收起原文": "Hide details", "SQL 执行出错": "SQL execution error",
	"查看 SQL": "View SQL", "生成的 UPDATE 语句": "Generated UPDATE statement",
	"定位策略：手动指定列 %s": "Key strategy: manual column %s", "定位策略：无可用列": "Key strategy: no available column",
	"定位策略：主键（自动）": "Key strategy: primary key (auto)", "定位策略：唯一列（自动）": "Key strategy: unique column (auto)",
	"定位策略：全部列（自动）":                        "Key strategy: all columns (auto)",
	"没有匹配「%s」的行":                          "No rows matching \"%s\"",
	"查询完成，0 行\n该表暂无数据\n列数 %d · 耗时 %.1fms": "Query done, 0 rows\nThis table has no data\n%d columns · %.1fms",
	"已选择: %s.%s（预览中...）":                  "Selected: %s.%s (previewing...)", "正在预览: %s": "Previewing: %s",
	"生成 cluster() 查询": "Generate cluster() query", "生成 remote() 查询": "Generate remote() query",
	"已生成 cluster() 查询": "Generated cluster() query", "已生成 remote() 查询": "Generated remote() query",
	"导入模式:": "Import mode:", "覆盖": "Replace", "合并": "Merge", "导入报告": "Import report",
	"导入完成\n格式: %s\n模式: %s\n导入分组: %d\n导入连接: %d\n当前分组总数: %d\n当前连接总数: %d": "Import complete\nFormat: %s\nMode: %s\nImported groups: %d\nImported connections: %d\nTotal groups: %d\nTotal connections: %d",
}

// 兼容别名：既有代码与测试仍可用 zhStrings / enStrings 引用内置文案。
var (
	zhStrings = zhStringsDefault
	enStrings = enStringsDefault
)

func init() {
	ensureBuiltinPacks()
}
