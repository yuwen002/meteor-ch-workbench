# 代码索引

> 按文件列出职责、关键入口与依赖关系，便于人和 AI 快速定位。
> 更新时间：2026-11-27

---

## 仓库总览

```
meteor-ch-workbench/
├── main.go                 Fyne 应用入口：NewMainWindow + Lifecycle
├── go.mod / go.sum         Go 依赖（fyne.io/fyne/v2 + clickhouse-go/v2）
├── internal/
│   ├── app/
│   │   └── app.go          业务门面：Query / CancelQuery / TestConnection / 元数据 / 持久化
│   ├── clickhouse/         数据库交互层
│   │   ├── service.go      连接池 + Query + CancelQuery + 表/视图/集群元数据
│   │   ├── metadata.go     GetDatabases / GetTables / GetViews / GetClusters
│   │   ├── query.go        QueryResult / ColumnInfo / QueryParams
│   │   ├── exec.go         DDL / EXECUTE / RowsAffected
│   │   ├── export.go       结果集导出注册表（CSV/JSON/MD/INSERT/YAML/TSV/XML）+ ExportResultTo(writer, ...)
│   │   ├── export_xlsx.go  XLSX 导出（excelize）
│   │   └── import.go       结果集导入注册表（CSV/JSON/YAML/TSV）
│   ├── config/             持久化层（JSON 文件 + sync.RWMutex）
│   │   ├── manager.go      Connection + Folder CRUD + connections.json
│   │   ├── history.go      HistoryEntry + 200 条上限 + history.json
│   │   ├── saved_sql.go   SavedSQL + 收藏 CRUD + saved_sqls.json
│   │   ├── tabs.go         TabState + Tabs 持久化 + tabs.json
│   │   ├── settings.go     AppSettings（RowLimit + 是否限制）
│   │   ├── export.go       配置导出注册表（JSON/YAML/CSV/DSN/DBeaver）
│   │   └── import.go       配置导入注册表（JSON/YAML/CSV/DSN）
│   └── gui/
│       └── fyneapp/        Fyne v2 GUI 层（main_window.go 已按职责拆分）
│           ├── main_window.go       MainWindow 结构体 + 构造 + 布局 + 快捷键 + 菜单 + 语言切换
│           ├── tree_pane.go         Tree 懒加载 / 渲染 / 右键菜单 / 侧边栏刷新与选中
│           ├── tree_dragdrop.go     Tree 拖拽排序 + 放置指示线
│           ├── connection_actions.go 连接测试 / 连接 / 重连 / 断开
│           ├── query_actions.go     查询执行 / EXPLAIN / 查询设置 / 定时刷新
│           ├── result_actions.go    单元格编辑待提交 / 筛选 / 结果右键菜单 / SQL 改写
│           ├── tab_actions.go       标签新建 / 重命名 / 关闭 / 保存 / 恢复
│           ├── editor_actions.go    编辑器快捷操作 / 连接选择 / 文件夹排序
│           ├── result_table.go      Table 包装器：BaseWidget + TableWithHeaders + filteredRows 搜索过滤 + SecondaryTappable 右键菜单
│           ├── result_export.go     ShowFileSave 对话框 + ExportResultTo 直写
│           ├── connection_dialog.go 连接新建/编辑/删除/测试对话框 + 文件夹新建/编辑对话框
│           ├── tree_wrapper.go      Tree 节点自定义控件：treeNodeWidget（文本/选中/拖拽/单击/双击） + sidebarScroll（持有 Tree 实例实现懒加载替换）
│           ├── side_panels.go       侧边栏四 Tab：连接 / 历史 / 收藏 / 配置
│           ├── tabs.go              QueryTab 结构体 + 持久化序列化/反序列化 + looksLikeSelect + appendLimitOffset 辅助
│           ├── i18n.go              LanguagePack 注册表 + tr() 全局翻译 + 语言探测
│           ├── completion_context.go 上下文感知补全 + 库表候选 2 分钟缓存
│           ├── completion_drag.go  补全浮层拖拽条
│           ├── notifications.go    1.5s toast + 空结果空态 + 刷新倒计时
│           ├── sql_rewrite.go       ORDER BY / WHERE / LIMIT / EXPLAIN SQL 改写
│           ├── ddl.go               ClickHouse CREATE / ALTER SQL 生成
│           ├── filter_dialog.go     多条件筛选对话框
│           ├── table_dialog.go      可视化建表 / 编辑表对话框
│           └── app_state.go         Backend() 全局 App 单例 + Shutdown()
└── docs/
    ├── API.md              后端公开方法契约
    ├── FEATURES.md         用户视角功能说明
    ├── CODE_INDEX.md       本文档
    └── migration/
        └── FYNE_PLAN.md    Fyne 迁移进度表
```

**依赖方向（单向，无循环）：**

```
main.go
  └─> internal/gui/fyneapp (UI 层)
        └─> internal/app (业务门面)
              └─> internal/clickhouse (数据库交互)
              └─> internal/config (持久化)
                    └─> encoding/json
```

---

## Fyne GUI 层 (`internal/gui/fyneapp/`)

### main_window.go（约 715 行）及拆分文件
2026-12-08 将原 2810 行的单文件按职责拆分，同包内直接调用，无行为变化：

| 文件 | 职责 |
|---|---|
| `main_window.go` | `MainWindow` 结构体、构造、布局（`fixedWidthLayout` / `ApplyAdaptiveLayout`）、快捷键注册、主菜单、语言切换与文案刷新 |
| `tree_pane.go` | `parseNodeID`、Tree 构建 / 渲染 / 懒加载、连接状态圆点、侧边栏刷新与选中、Tree 右键菜单、`onTableDoubleClick` |
| `tree_dragdrop.go` | Tree 拖拽排序、放置指示线与文件夹移动 |
| `connection_actions.go` | 连接测试 / 连接 / 重连 / 断开 |
| `query_actions.go` | `onRunQuery` / `runQueryInTab`、EXPLAIN 多模式、查询设置、定时刷新 |
| `result_actions.go` | 待提交单元格编辑、多条件筛选、结果右键菜单、`guessTargetTable` |
| `tab_actions.go` | 标签新建 / 重命名 / 关闭 / 保存 / 恢复 |
| `editor_actions.go` | 注释 / 清空 / 格式化、连接选择、文件夹与连接排序 |

关键结构体仍为 `MainWindow`（持有 sidebar/sidebarScroll/lastSelectedNode/editor/resultTable/appTabs/tabs/connections/folders/dbCache/connStates/pageSize/pageOffset/autoRefresh/refreshStop/pendingEdits/localizers）。

`editor` 字段类型为 `*sqlEditor`（见 `sql_editor.go`）；`knownTables()` / `knownColumns()` 为自动补全提供表名与结果集字段候选；`completionShortcut`（Ctrl/Cmd+Space）注册到 Canvas 触发补全。

### sql_editor.go (~9 KB)
SQL 编辑器「双层」实现：
- `sqlEditor` 嵌入 `*widget.Entry`（真实输入层）+ 内嵌 `view *sqlCodeView`（只读 RichText 着色层），`EditorObject()` 返回 `container.NewScroll(container.NewStack(view, Entry))`
- `Theme()` 覆写为 `transparentEntryTheme`：把 `Foreground` / `PlaceHolder` / `InputBackground` 置为全透明，使 Entry 只保留光标与选区，文字由下层 RichText 显示；构造时需 `ExtendBaseWidget(e)` 才能让覆写生效
- Entry 与 RichText 均 `Wrapping = TextWrapOff`，由外层 `container.Scroll` 统一滚动，保证两层行高一致、不产生错位
- `refreshView()`：`tokenizeSQL` + `buildSQLSegments` 重新生成着色段；超过 3000 行或 3 万 token 降级为单段纯文本
- `TriggerCompletion()` / `showCompletion()` / `insertCompletion()`：Tab 或 Ctrl/Cmd+Space 唤出 `widget.PopUp` + `widget.List` 补全浮层，候选来自 `sqlCompletionCandidates`（字段 > 表 > 关键字 > 函数 > 类型）
- `TypedKey` 拦截 Tab：浮层已显示时插入首项，否则触发补全；`TypedRune` 输入空格时收起浮层

### sql_highlight.go (~9 KB)
SQL 词法分析与高亮/补全的纯逻辑层（无 UI 依赖，可单测）：
- `tokenizeSQL`：rune 级词法分析，识别 `--` / `#` / `/* */` 注释、单双引号与反引号字符串、数字、标识符
- `classifySQLWord`：二分查找把单词归类为关键字 / 函数 / 类型 / 标识符（列表大小写不敏感，`init` 中预排序）
- `sqlKeywordList` / `sqlFuncList` / `sqlTypeList`：内置 ClickHouse 关键字、常用函数、数据类型清单
- `sqlHighlightStyle` / `buildSQLSegments`：每类 token 映射到不同 `RichTextStyle`（颜色名 + 粗体）
- `sqlHighlightPalette` + `sqlHighlightTheme`：为自定义颜色名（`sqlKeyword` 等）提供实际颜色值；`sqlCodeView.Theme()` 返回该主题以让 RichText 取到颜色
- `sqlCompletionCandidates`：前缀过滤 + 去重 + 按类别优先级稳定排序；`completionItem{Label, Detail}`
- `wordPrefixAt` / `isCompletionRune` / `sqlRowColFromTextPos` / `sqlDefaultStyle` 等辅助函数
- 单测：`sql_highlight_test.go`（表驱动，覆盖空串 / 注释 / 字符串 / 数字 / 判类边界 / 往返拼接 / 补全优先级 / 前缀解析 / 行列换算）

### result_table.go (~8 KB)
Table 包装器，嵌入 `widget.BaseWidget` + `*widget.Table`，同时实现 `fyne.SecondaryTappable`：
- 包装器结构：`CreateRenderer` / `MinSize` 透传给内部 Table，`Widget()` 返回 `*ResultTable` 自身（`fyne.CanvasObject`）
- `filteredRows []int` 维护「可见行 → 原始行号」映射，所有 Table 回调自动适配
- `SetSearch(text)` → `recomputeFilter()`：全列大小写不敏感子串匹配，懒过滤
- `OnSelected` 缓存 `lastCol` / `lastRow`（绕过 Fyne Table 无公开选中 API）
- `TappedSecondary` 用缓存值触发 `onRightClick` 回调 → 弹右键菜单
- ShowHeaderRow + ShowHeaderColumn + HideSeparators
- `setColumnWidths`：采样 200 行自动计算列宽（80~420 范围）
- 辅助函数：`cellToString` / `sqlLiteral` / `buildInsertSQL` / `rowToTSV`

### tree_wrapper.go (0.9 KB)
Tree 节点自定义控件，绕过 Fyne Tree 无公开选中 API / 节点定制能力受限的问题：
- `treeNodeWidget`：嵌入 `widget.BaseWidget`，`label` + 左侧状态圆点（`canvas.Circle`，`SetStatusDot` 控制颜色/显隐，连接节点用灰/黄/绿/红）+ 正在加载提示
  - `onTapped → update`（单击：记录选中 + db/conn 节点 ToggleBranch / tbl/view 仅选中）
  - `onDoubleTapped`（双击：仅 tbl/view，350ms 窗口判定 `isDoubleTapNode`，双击状态随 `SetNodeID` 复位）
  - `TappedSecondary`（右键）→ `onRightClick`
  - `Dragged/DragEnd → onDropped`：文件夹列表拖拽排序 + 拖到文件夹
- `sidebarScroll`：持有 `*widget.Tree` 实例，`ReplaceTree` 支持「点库名点不开」场景下整体替换 + 保持展开状态

### tree_wrapper_test.go
表驱动单测：
- `TestIsDoubleTapNode`：tbl/view 参与双击判定，conn/db/未知节点不参与
- `TestTreeNodeDoubleTap`：双击只触发一次双击回调；超过 350ms 窗口不算双击；`SetNodeID` 切换节点复位双击状态；连接节点单击立即响应

### result_export.go (2.2 KB)
结果集导出对话框：
- Backend().GetResultExportFormats() 自动感知可用格式
- formatSelect（Select 控件）+ ShowFileSave URIWriteCloser
- clickhouse.ExportResultTo(writer, format.ID, cols, rows, "") 直写 io.Writer

### connection_dialog.go (4.9 KB)
连接/文件夹 CRUD：
- `NewConnectionDialog(window, onSaved)` 构造
- `showNew` / `showEdit(connID)` / `showDelete(connID)` / `showNewFolder` / `showEditFolder(folderID)`
- TestConnection 后端调用 + dialog 显示结果
- buildEditDialog 抽取的内部实现（showNew/showEdit 共用）
- 表单字段：Name / Host / Port / Database / Username / Password / Folder 归属

### side_panels.go (6.6 KB)
侧边栏 AppTabs（四个 TabItem）：
- **连接 Tab**：`buildConnectionPanel` — 嵌入 main_window.sidebar + "+ 连接" / "+ 文件夹" 按钮
- **历史 Tab**：`buildHistoryPanel` — widget.List + OnSelected 回填编辑器 + Backend().GetQueryHistory / ClearQueryHistory
- **收藏 Tab**：`buildSavedPanel` — widget.List + OnSelected 回填 + Modal 收藏对话框（SaveSQL）
- **配置 Tab**：`buildConfigPanel` — GetExportFormats + passwordCheck + ExportConfigByFormat + ImportConfig
- `truncateSQL(s, max)` — 取第一条非空行截断显示

### tabs.go (2.8 KB)
QueryTab + 持久化工具：
- `QueryTab` 结构体：ID / Title / SQL / QueryID / Executing / Result（clickhouse.QueryResult）
- `splitTabsFromBackend` / `restoreTabsFromBackend`：Backend().LoadTabs / SaveTabs 序列化/反序列化
- `NewQueryTab(sql)` 默认标题 "新查询"
- 辅助函数：`splitLines` / `trimSpace` / `looksLikeSelect`（SELECT/WITH/SHOW/DESCRIBE/EXPLAIN）/ `appendLimitOffset`（已有 LIMIT 时跳过，OFFSET>0 时拼 LIMIT n OFFSET m）

### app_state.go (0.2 KB)
Backend() 全局单例 + Shutdown() 入口。

---

## 后端门面 (`internal/app/app.go`)

所有 UI 层调后端的统一入口。**不依赖任何 GUI 代码**。

```go
type App struct {
    svc  *clickhouse.Service
    cfg  *config.Manager
    hist *config.HistoryManager
    saved *config.SavedSQLManager
    tabs *config.TabManager
    settings *config.SettingsManager
}
```

关键公开方法：
| 方法 | 职责 |
|------|------|
| `Query(connID, sql, queryID string) (*clickhouse.QueryResult, error)` | 执行查询，queryID 为空则不可取消 |
| `CancelQuery(queryID string) bool` | 停止正在运行的查询 |
| `TestConnection(connID string) error` | 验证连通性 |
| `GetAllConnections() []config.Connection` | 列表 |
| `UpsertConnection(c config.Connection) error` | 新增/修改（全量写回） |
| `DeleteConnection(id string) error` | 删除 |
| `GetFolders() []config.Folder` | 列表 |
| `UpsertFolder(f config.Folder) error` | 新增/修改 |
| `GetDatabases(connID string) ([]clickhouse.DatabaseInfo, error)` | 元数据 |
| `GetTables(connID, db string) ([]clickhouse.TableInfo, error)` | 元数据 |
| `GetViews(connID, db string) ([]clickhouse.ViewInfo, error)` | 元数据 |
| `GetClusters(connID string) ([]clickhouse.ClusterInfo, error)` | 元数据 |
| `GetResultExportFormats() []clickhouse.ResultExportFormat` | 注册表自动感知 |
| `GetExportFormats() []config.ExportFormat` | 配置导出格式 |
| `ExportConfigByFormat(fmtID string, sanitize bool) (string, []string, error)` | 导出 |
| `ImportConfig(content string) error` | 自动识别格式导入 |
| `GetQueryHistory() ([]config.HistoryEntry, error)` | 历史 |
| `ClearQueryHistory() error` | 清空历史 |
| `SaveSQL(name, sql, connID string) (config.SavedSQL, error)` | 收藏 |
| `GetSavedSQL() ([]config.SavedSQL, error)` | 收藏列表 |
| `LoadTabs() ([]config.TabState, int, error)` | 标签页恢复 |
| `SaveTabs(tabs []config.TabState, activeIdx int) error` | 标签页持久化 |

---

## clickhouse 层 (`internal/clickhouse/`)

### service.go (14 KB)
核心服务：`Service{connections map[string]*connWrapper}`。每个 connWrapper 持有 `driver.Conn` + `running map[string]context.CancelFunc`（query cancellation）。
- `Query(ctx, connID, sql, queryID string)` — 注册 context 到 running → 执行查询 → 注销 → 返回
- `CancelQuery(queryID string) bool` — 从 running 取 CancelFunc 并执行
- 连接懒加载：首次 Query 时按 Connection 配置建连接

### metadata.go (7 KB)
`GetDatabases(connID)` / `GetTables(connID, db)` / `GetViews(connID, db)` / `GetClusters(connID)` — 直接跑 SHOW / system.tables / system.clusters 查询

### query.go (3.4 KB)
`QueryResult` / `ColumnInfo` / `QueryParams` 类型定义

### export.go (19 KB)
结果集导出**注册表**：
```go
var ResultExporters = map[string]ResultExporter{
    "csv": {...}, "json": {...}, "markdown": {...},
    "insert": {...}, "yaml": {...}, "tsv": {...}, "xml": {...},
}
```
- `ExportResultTo(w io.Writer, formatID string, columns []string, rows [][]interface{}, tableName string) (int64, error)` — **直接写 io.Writer**，Fyne GUI 层 ShowFileSave 的 URIWriteCloser 直接传入即可
- `GetResultExportFormats() []ResultExportFormat` — UI 层用来渲染格式下拉

### export_xlsx.go (7 KB)
XLSX 格式的独立实现（excelize 库），不进注册表（体积大 + 需额外依赖）

### import.go (17 KB)
结果集导入注册表（CSV/JSON/YAML/TSV），配合 IMPORT 生成

### exec.go (5.3 KB)
DDL / EXECUTE / RowsAffected

---

## config 层 (`internal/config/`)

### manager.go (12 KB)
Connection + Folder 管理。JSON 全量写回 + `sync.RWMutex`。
- `Connections` / `Folders` 字段
- `UpsertConnection` / `DeleteConnection` / `UpsertFolder` / `DeleteFolder`
- 自动去重（按 Host+Port 检查）

### history.go (3.9 KB)
查询历史：HistoryEntry{SQL, Success, DurationMs, ConnectionID, Timestamp}。200 条上限，按时间倒序。

### saved_sql.go (5.6 KB)
收藏 SQL：SavedSQL{Name, SQL, ConnectionID, CreatedAt}。

### tabs.go (3.5 KB)
标签页持久化：TabState{Title, SQL} + activeIdx。重启恢复。

### settings.go (3.5 KB)
AppSettings{RowLimit int, NoLimit bool}。

### export.go (9.3 KB)
配置导出注册表（JSON/YAML/CSV/DSN/DBeaver）。sanitize 字段深拷贝后清空密码。

### import.go (17 KB)
配置导入注册表。JSON/YAML/CSV/DSN 自动识别（按首字节/扩展名/键名特征匹配）。

---

## 附录：测试文件

```
internal/clickhouse/
  ├── cancel_test.go            Query 取消测试
  ├── exec_batch_test.go        批量执行测试
  ├── export_test.go            导出往返一致性
  ├── export_formats_test.go    各格式覆盖
  ├── mutation_test.go          ALTER 测试
  └── service_test.go           连接基础测试

internal/config/
  ├── export_test.go            配置导出往返
  ├── history_test.go           历史持久化
  ├── import_test.go            配置导入自动识别
  ├── saved_sql_test.go         收藏持久化
  ├── settings_test.go          设置持久化
  └── tabs_test.go              标签页持久化
```

全部采用表驱动 + 中文用例名 + 覆盖正常/边界/往返。

---

## 已废弃的旧前端

项目原使用 **Wails v3 + Vue 3 + TypeScript + Tailwind CSS + Monaco Editor** 作为 GUI 层，源码位于 `frontend/` 目录（已于 2025-11-27 整体删除）。旧 UI 包含：
- Monaco Editor SQL 编辑器（懒加载 + SQL 语言包）
- 数据库树 + 结果网格（@tanstack/vue-virtual 虚拟滚动）
- 右键菜单、多条件筛选面板、单元格编辑栏
- vue-i18n 中英双语
- Vite 构建产物 → Wails runtime embed

迁移原因：Vue 前端构建链路复杂（npm/Vite/Tailwind/Monaco）、Wails CLI 版本不兼容、桌面打包体积大（含完整浏览器 runtime）。迁移至 Go + Fyne 后，**零前端依赖、33 MB 单文件、跨平台原生 GUI**。

迁移进度见 `docs/migration/FYNE_PLAN.md`。