# Project Map — Meteor CH Workbench

> AI 快速检索用。新会话先读这个文件，再按需深入具体文件。
> 更新时间：2026-12-31（纯 Go + Fyne v2 架构，Wails/Vue 前端已于 2025-11-27 删除）

---

## 技术栈

| 层 | 选型 |
|---|---|
| 桌面框架 | Fyne v2.8.3（纯 Go，无前端构建） |
| 后端 | Go 1.22+，clickhouse-go/v2 |
| 持久化 | `encoding/json` + `sync.RWMutex` 全量写回 |

### Windows 打包
```bash
go build -ldflags "-H windowsgui -s -w" -o meteor-ch-workbench.exe .
```
`-H windowsgui` 必须有，否则 PE 子系统是 CONSOLE（Subsystem=3），运行时会弹出 DOS 黑窗口；加上后为 Subsystem=2。详见 `.trae/rules/project_rules.md`。

---

## 架构

```
main.go
  └─> internal/gui/fyneapp (UI 层：NewMainWindow)
        └─> internal/app.App (业务门面，Backend() 单例)
              ├─> internal/clickhouse (Service：连接、查询、取消、元数据、导出)
              └─> internal/config (Manager / Settings / History / SavedSQL / Tabs)
```

**单向依赖链**：`main.go → fyneapp → internal/app → clickhouse/config`，无循环依赖。所有业务逻辑走 `internal/app.App`，UI 只负责事件分发；异步回 UI 必须用 `fyne.Do`。

---

## 后端文件（Go）

```
main.go                            Fyne 入口：NewMainWindow + Lifecycle 停止时 Shutdown()
internal/app/app.go                App 门面：全部公开方法与业务组合
internal/clickhouse/service.go     Query / Exec / ExecBatch / GetDatabases / GetTables / GetViews / GetTableSchema / GetClusters / TestConnection / CancelQuery
internal/clickhouse/metadata.go    数据库 / 表 / 视图 / 集群元数据解析
internal/clickhouse/export.go      结果集导出注册表（csv/tsv/json/jsonl/markdown/insert/sql_ddl/yaml/xlsx）
internal/config/manager.go         连接与分组持久化（connections.json，含 Color 字段）
internal/config/settings.go        settings.json（行数上限 / 语言 / 布局记忆 / 窗口记忆）
internal/config/export.go          配置导出注册表（json/yaml/csv/dsn/dbeaver）
internal/config/import.go          配置导入解析器 + 合并策略
internal/config/history.go         查询历史（history.json，上限 200）
internal/config/saved_sql.go       收藏 SQL（saved_sql.json）
internal/config/tabs.go            标签页快照（tabs.json）
```

### App 方法速查表（internal/app/app.go）

| 方法 | 用途 | 返回 |
|---|---|---|
| `GetAll` | 启动时拉全量配置 | `*config.DataFile{folders, connections}` |
| `GetConnections` / `GetConnection(id)` | 连接 CRUD 读 | |
| `SaveConnection(conn)` / `DeleteConnection(id)` | 增/改/删连接，自动 Invalidate 旧池 | |
| `TestConnection(conn)` / `Disconnect(connectionID)` | 连通性测试 / 断开池 | |
| `GetFolders` / `SaveFolder` / `DeleteFolder` | 分组 CRUD（含分组标识色） | |
| `ReorderFolders(ids)` / `ReorderConnections(ids)` | 拖拽后持久化顺序 | |
| `ExportConfig()` / `GetExportFormats()` / `ExportConfigByFormat(format, includePassword)` | 配置导出 | `(文本, 扩展名, error)` |
| `WriteExportToPath(format, includePassword, path)` | 配置导出直写路径 | error |
| `ImportConfig(raw)` / `GetImportFormats()` / `ReadFile(path)` / `ImportConfigWithOptions(raw, opts)` | 配置导入与文件读取 | `ImportResult` |
| `Query(connectionID, sql, queryID)` | SELECT/SHOW；`queryID` 用于取消，传空串不可取消 | `*clickhouse.QueryResult` |
| `CancelQuery(queryID)` | 取消正在运行的查询 | `bool` |
| `Execute(connectionID, sql)` / `ExecuteBatch(connectionID, statements)` | DDL/DML 与批量执行 | `*ExecResult` / `*ExecBatchResult` |
| `GetResultExportFormats()` / `WriteResultExportToPath(format, columns, rows, target, path)` | 结果集导出 | |
| `GetQueryHistory` / `DeleteQueryHistory` / `ClearQueryHistory` | 查询历史 | `[]HistoryEntry` |
| `GetSavedSQL` / `SaveSQL` / `UpdateSavedSQL` / `DeleteSavedSQL` | 收藏 SQL | |
| `GetTabs` / `SaveTabs(snapshot)` | 标签页快照 | `config.TabsFile` |
| `GetSettings` / `SaveSettings(settings)` | 用户偏好与布局记忆 | `config.SettingsFile` |
| `GetDatabases(id)` / `GetTables(id, db)` / `GetViews(id, db)` / `GetTableSchema(id, db, table)` / `GetClusters(id)` | 元数据浏览 | |
| `OpenConfigFolder()` / `GetAppVersion()` | 打开配置目录 / 版本 `0.2.0-fyne` | |

**关键约定**：
- `Query` / `Execute` 的 SQL 错误放返回体的 `.error` 字段，Go error 为 nil；GUI 层从 `.error` 读，不当作网络异常。
- `Query` 行数上限 `DefaultQueryRowLimit = 50000`，可由 `settings.json` 的 `query_row_limit` 覆盖，`0` 表示不限制；超限置 `truncated = true`。
- 导出/导入均用注册表模式：新增格式只需在对应 `export.go` / `import.go` 追加一项。
- 配置导出脱敏基于深拷贝（`sanitize`），不会污染内存中的真实配置。

---

## Fyne GUI 文件地图（internal/gui/fyneapp/）

| 文件 | 职责 |
|---|---|
| `main_window.go` | 主窗口布局、菜单、快捷键、语言切换、单行工具栏、结果搜索控件组、布局记忆 |
| `app_state.go` | `Backend()` 全局 App 单例 + `Shutdown()` |
| `tree_pane.go` | 侧边栏树、右键菜单、懒加载元数据、分组/连接行着色、`refreshSidebar()` |
| `tree_wrapper.go` | `treeNodeWidget`（整行淡色底 `SetRowColor`、状态圆点、单击/双击/拖拽）+ `sidebarScroll` |
| `tree_dragdrop.go` | 树节点拖拽排序 |
| `connection_dialog.go` | 连接与分组的新建/编辑/删除/测试对话框 |
| `color_select.go` | `colorSwatch` 色块直选控件 + 预览色与色名 |
| `conn_color.go` | 预设色板、hex 解析、颜色继承（连接自身 > 分组）、`blendOnSurface` |
| `conn_color_apply.go` | `setActiveConn()` 统一入口 + `applyConnColor()` 全界面着色联动 |
| `entry_theme.go` | 透明 Select 主题覆写（让连接下拉框透出下层淡色底） |
| `sql_editor.go` | 双层 SQL 编辑器（透明 Entry 输入 + RichText 着色）+ 提示/补全 |
| `sql_highlight.go` | SQL 词法着色与多光标底色合并 |
| `completion_context.go` / `completion_drag.go` | 上下文感知库表补全（2 分钟缓存）+ 补全浮层拖拽 |
| `tab_bar.go` | `CustomTabBar`：HScroll 横向滚动 + 翻页按钮 + 固定「+ 新标签」+ 着色 |
| `tabs.go` | `QueryTab` 结构体与持久化 |
| `tab_actions.go` / `editor_actions.go` / `query_actions.go` / `result_actions.go` | 标签 / 编辑器 / 查询 / 结果区动作分发 |
| `result_table.go` | `NewResultTable`：Fyne Table 封装、搜索过滤、列宽测量与缓存、单元格编辑 |
| `result_export.go` | `ShowFileSave` + `Backend().WriteResultExportToPath` |
| `side_panels.go` | 侧边栏四 Tab：连接 / 历史 / 收藏 / 配置 |
| `sidebar_splitter.go` | 侧边栏拖拽调宽 |
| `i18n.go` | `LanguagePack` 注册表 + 全局 `tr()` + 语言探测 |
| `font_scale.go` | 全局字号系数 0.82 + 控件内边距缩放 |
| `connection_error.go` / `notice_dialog.go` / `notifications.go` | 连接失败模态弹窗、提示对话框、toast |
| `ddl.go` / `table_dialog.go` / `filter_dialog.go` / `sql_rewrite.go` | DDL 生成 / 可视化建表 / 多条件筛选 / SQL 改写 |
| `window_state.go` / `window_maximize*.go` | 窗口形态记忆与跨平台最大化 |

---

## 关键数据结构（internal/config）

```go
Folder          { ID, Name, Color }                       // Color 为空表示未设置
Connection      { ID, FolderID, Name, Host, Port, Protocol, User, Password, Database, Secure, UseCompress, Color }
DataFile        { Folders, Connections }
SettingsFile    { QueryRowLimit, Language, RefreshInterval, LastSaveDir,
                  SidebarWidth, SplitOffset, ResultColWidth(map),
                  WindowMaximized, WindowFullscreen, WindowWidth, WindowHeight }
```

---

## 配置文件

默认采用**绿色软件形态**：优先 `exe 所在目录/config/`；exe 路径不可读时回退到系统用户配置目录。

| 文件 | 说明 |
|---|---|
| `connections.json` | 连接与分组（含各自标识色），**密码明文存储** |
| `history.json` | 查询历史，上限 200 |
| `saved_sql.json` | 收藏 SQL，无上限，不受清空历史影响 |
| `tabs.json` | 标签页快照（标题 + SQL + 激活索引） |
| `settings.json` | 行数上限、语言、刷新间隔、上次目录、布局记忆、窗口记忆（**必须无 BOM UTF-8**） |

---

## 关键机制速查

- **颜色继承与联动**：`connColorHex()` 计算最终色（连接自身 > 分组）；`setActiveConn()` 是改动 `activeConnID` 的唯一入口，必调 `applyConnColor()`；`applyConnColor()` 逐控件判空并刷新树行、标签栏、连接下拉框、结果标题条、编辑器侧条、状态栏色块。改分组色后经 `refreshSidebar()` 重算。
- **i18n 扩展**：`RegisterLanguagePack(LanguagePack{Code, Name, Strings, Dictionary})`；新增语言只需提供字典，未翻译字段自动 fallback，UI 代码零改动；切换时统一刷新全部已注册控件。
- **SQL 编辑器对齐**：`Entry` 与 `RichText` 叠加，按 token 生成 `TextSegment` 避免 `TextGrid` 字宽取整导致的累积错位；多光标字符用 `RichTextStyleCodeInline` 提供背景矩形。
- **搜索条对齐**：`resultSearchControls()` 统一搜索框 / 范围下拉 / 清空按钮高度并零间距拼组。

---

## 测试

```bash
go build ./...          # 编译全量
go vet ./...            # 静态检查
go test -count=1 ./...  # 全量单测（含 GUI 控件回归）
```

- 测试文件与被测文件同目录，命名 `*_test.go`，表驱动风格，用例名用中文描述场景。
- 必须覆盖：正常路径 + 边界（空值 / 缺列 / 非法输入）+ 往返一致性。
- GUI 回归用 `fyne.io/fyne/v2/test` 的 `test.NewApp()`；覆盖颜色联动、色块直选与保存、标签可见与滚动、编辑器对齐、字号缩放、i18n 多语言包。

---

## 开发命令

```bash
go run .                                                      # 开发模式
go build -ldflags "-H windowsgui -s -w" -o meteor-ch-workbench.exe .  # Windows 打包
go build ./... && go vet ./... && go test -count=1 ./...      # 校验
```

---

## 文档索引

| 文件 | 内容 |
|---|---|
| `README.md` | 项目首页 / 快速开始 |
| `docs/API.md` | 后端公开方法契约（纯 Go） |
| `docs/FEATURES.md` | 用户视角功能说明 |
| `docs/CODE_INDEX.md` | 代码索引：逐文件职责与改动路径速查 |
| `docs/migration/FYNE_PLAN.md` | Fyne 迁移进度表（唯一真相源） |
| `.trae/PROJECT.md`（本文件） | AI 快速检索地图 |
| `.trae/rules/project_rules.md` | 开发规则与 Git 提交约定 |
| `.trae/rules/roadmap.md` | 已完成能力 + 后续计划 |

---

## 快速上手：我想改 X，应该看哪？

| 想做的事 | 改哪些文件 |
|---|---|
| 加一个后端 API | `internal/app/app.go` 加公开方法 → `internal/clickhouse/` 或 `internal/config/` 实现 → `docs/API.md` |
| 改分组/连接颜色或色板 | `conn_color.go`（色板与继承）+ `color_select.go`（色块控件）+ `conn_color_apply.go`（联动） |
| 改颜色选择器 / 编辑分组表单 | `color_select.go` + `connection_dialog.go` + `tree_pane.go`（右键菜单） |
| 改侧边栏树节点 / 右键菜单 | `tree_pane.go` + `tree_wrapper.go` + `tree_dragdrop.go` |
| 改 SQL 编辑器输入 / 高亮 / 对齐 | `sql_editor.go` + `sql_highlight.go` + `completion_context.go` |
| 改标签栏滚动 / 标题 / 着色 | `tab_bar.go` + `tab_actions.go` + `tabs.go` |
| 改结果表搜索 / 列宽 / 单元格编辑 | `result_table.go` + `result_actions.go` |
| 改结果导出 | `internal/clickhouse/export.go` 注册表追加 + `result_export.go` |
| 改配置导出/导入格式 | `internal/config/export.go` / `import.go` 注册表追加 + 对应 `*_test.go` |
| 改界面语言或加新语言包 | `i18n.go` 的 `zhToEn` / `RegisterLanguagePack` + `main_window.go` 菜单 |
| 改字号 / 内边距 | `font_scale.go` |
| 改布局记忆 / 窗口记忆 | `internal/config/settings.go` + `main_window.go` + `window_state.go` |
| 改设置字段 | `internal/config/settings.go` → `docs/API.md` 的 `SettingsFile` |
| 改连接表单字段 | `internal/config/manager.go` → `connection_dialog.go` → `docs/API.md` |
| 改查询行数上限 | `internal/config/settings.go` 的 `DefaultQueryRowLimit` |
| 改历史保留条数 | `internal/config/history.go` 的 `HistoryMaxEntries` |
| 改打包方式 | `.trae/rules/project_rules.md` + `README.md` |
