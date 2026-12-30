# 代码索引

> 按文件列出职责、关键入口与依赖关系，便于人和 AI 快速定位。
> 更新时间：2026-12-11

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
│   │   ├── settings.go     SettingsFile（RowLimit / 语言 / 刷新间隔 / 保存目录 / 布局记忆）+ Normalize 边界收敛
│   │   ├── export.go       配置导出注册表（JSON/YAML/CSV/DSN/DBeaver）
│   │   └── import.go       配置导入注册表（JSON/YAML/CSV/DSN）
│   └── gui/
│       └── fyneapp/        Fyne v2 GUI 层（main_window.go 已按职责拆分）
│           ├── main_window.go       MainWindow 结构体 + 构造 + 布局 + 布局记忆（saveLayout）+ 快捷键 + 菜单 + 语言切换 + 编辑器显隐
│           ├── sidebar_splitter.go  侧边栏拖拽调宽分隔条（HResize 光标 + 宽度写回 userSidebarWidth）
│           ├── tree_pane.go         Tree 懒加载 / 渲染 / 右键菜单 / 侧边栏刷新与选中
│           ├── tree_dragdrop.go     Tree 拖拽排序 + 放置指示线
│           ├── connection_actions.go 连接测试 / 连接 / 重连 / 断开
│           ├── connection_error.go   连接失败模态弹窗（红色提示条 + 可复制错误原文）+ 同轮去重记录 connErrShown
│           ├── query_actions.go     查询执行 / EXPLAIN / 查询设置 / 定时刷新
│           ├── result_actions.go    单元格编辑待提交 / 筛选 / 结果右键菜单 / SQL 改写
│           ├── tab_bar.go           自绘标签栏 CustomTabBar + tabBarButton（HScroll 横向滚动 + 左右翻页 + 固定新标签按钮 + 选中/悬停/右键菜单 + 14 rune 截断 + 96px 最小宽度）
│           ├── tab_actions.go       标签新建/重命名/关闭（含批量）/保存/恢复 + 保存 / 打开 SQL 文件 + 表在新标签打开
│           ├── editor_actions.go    编辑器快捷操作 / 连接选择 / 文件夹排序 / 编辑器显隐切换
│           ├── result_table.go      Table 包装器：BaseWidget + TableWithHeaders + filteredRows 搜索过滤 + SecondaryTappable 右键菜单 + 列宽真实测量/缓存/双击自适应
│           ├── result_export.go     ShowFileSave 对话框 + ExportResultTo 直写
│           ├── connection_dialog.go 连接新建/编辑/删除/测试对话框 + 文件夹新建/编辑对话框
│           ├── conn_color.go        连接标识色：预设色板、hex 解析、颜色继承计算（连接自身 > 分组）、淡色底混合
│           ├── conn_color_apply.go  `setActiveConn` 统一入口 + DBeaver 风格整块着色联动：连接下拉框 / 标签栏 / 结果标题条 / 状态栏连接块 / 树行淡色底
│           ├── color_select.go      颜色选择控件：预设色板色块直选 + 选中描边 + 当前色预览
│           ├── entry_theme.go       透明 Select 主题覆写：让连接下拉框透出下层淡色底
│           ├── tree_wrapper.go      Tree 节点自定义控件：treeNodeWidget（文本/选中/拖拽/单击/双击） + sidebarScroll（持有 Tree 实例实现懒加载替换）
│           ├── side_panels.go       侧边栏四 Tab：连接 / 历史 / 收藏 / 配置
│           ├── tabs.go              QueryTab 结构体 + 持久化序列化/反序列化 + looksLikeSelect + appendLimitOffset 辅助
│           ├── i18n.go              LanguagePack 注册表 + tr() 全局翻译 + 语言探测（含 SaveSQL/OpenSQL/编辑器显隐词条）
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

### main_window.go（约 930 行）及拆分文件
2026-12-08 将原 2810 行的单文件按职责拆分，同包内直接调用，无行为变化：

| 文件 | 职责 |
|---|---|
| `main_window.go` | `MainWindow` 结构体、构造、布局（单行紧凑工具栏：左侧 `HScroll(toolbarActions)` 可滚动 + 右侧固定 `connArea` 连接选择器 → `tabBar` → `mainSplit` 上下分割 + 编辑器显隐 `onToggleEditor` + 编辑器左侧 `editorTopBand` 色条 + 底部状态栏连接色块 `statusConnChip`）、`fixedWidthLayout` / `ApplyAdaptiveLayout`（按窗口高度分档自适应分割比 0.38/0.42/0.48/0.52）、布局记忆（`saveLayout` 退出写回 + 启动时恢复 `userSidebarWidth` / `userSplitOffset`，`lastAutoSplit` 识别手动拖动）、快捷键注册（Ctrl+Enter / Ctrl+D / Ctrl+S / F2）、主菜单（含打开 / 保存 SQL 文件、新标签入口）、语言切换与文案刷新 |
| `tree_pane.go` | `parseNodeID`、Tree 构建 / 渲染 / 懒加载、连接状态圆点、侧边栏刷新与选中、Tree 右键菜单、单击预览 / 双击表在新标签打开 |
| `tree_dragdrop.go` | Tree 拖拽排序、放置指示线与文件夹移动 |
| `sidebar_splitter.go` | `sidebarSplitter`（`desktop.Cursor` 为 HResize）：拖动实时改 `sidebarLayout.width` 并写回 `userSidebarWidth`，DragEnd 定稿 |
| `connection_actions.go` | 连接测试 / 连接 / 重连 / 断开；连接 / 重连 / 断开时调 `resetConnErrorHistory` 清空失败提示去重 |
| `connection_error.go` | `notifyConnError`（去重后弹窗）、`showConnErrorDialog`（浅红提示条 + 深红标题 + 排查建议 + 96px 滚动错误原文 + 复制 / 关闭按钮）、`resetConnErrorHistory`（按 connID 前缀清理）、`newWrappedText`（canvas 文本手动折行以固定颜色） |
| `query_actions.go` | `onRunQuery` / `runQueryInTab`、EXPLAIN 多模式、查询设置、定时刷新 |
| `result_actions.go` | 待提交单元格编辑、多条件筛选、结果右键菜单、`guessTargetTable` |
| `tab_bar.go` | 自绘标签栏 `CustomTabBar` + `tabBarButton`：`HScroll` 横向滚动标签条 + 左右翻页按钮（`scrollBy` / `updateScrollButtons`）+ 固定「+ 新标签」按钮 + 激活标签自动滚入视口（`ensureActiveVisible`）；选中 / 悬停样式、悬停关闭按钮、标题 14 rune 截断 + 96px 按钮最小宽度（Label 不可开 `Truncation`，否则 Fyne 把 MinSize 压成省略号）、右键菜单（重命名 / 关闭 / 关闭其他 / 关闭左侧 / 关闭右侧）、`SetTint` 按当前连接标识色给整条标签栏与标签页铺淡色底；替代旧的 `container.AppTabs` |
| `tab_actions.go` | 标签新建 / 重命名 / 关闭（含批量关闭左侧/右侧/其他）/ 保存 / 恢复、`onSaveSQLFile`（Ctrl+S 另存为 .sql）、`syncActiveTabTitle`（自动标题）、`openTableInNewTab` |
| `editor_actions.go` | 注释 / 清空 / 格式化、连接选择、文件夹与连接排序、`onToggleEditor`（`mainSplit.Offset=0` 隐藏编辑器，按钮在「▲ 隐藏 / ▼ 显示」间切换） |
| `window_state.go` | `WindowStateTracker` / `WindowState`：无原生回调时用 300ms 轮询识别全屏 / 最大化切换，进入时记下切换前尺寸作为普通窗口尺寸、退出时还原；`saveWindowState` 退出前读取形态与尺寸交给 `main.go` 落盘。`StartMaximized` / `StartFullscreen` 让启动恢复时先等目标形态就位再开始比对，避免过渡态尺寸污染普通尺寸 |
| `window_maximize.go` | 全平台通用部分：`workAreaSize`（GLFW 取主显示器工作区，扣任务栏）、`sizeFillsArea` / `isMaximizedSize`（铺满判定兜底）、`ensureGLFW` |
| `window_maximize_windows.go` | `//go:build windows`：动态加载 `user32.dll`，`IsMaximized` 用 `IsZoomed`、`MaximizeWindow` / `RestoreWindow` 用 `ShowWindow(SW_MAXIMIZE / SW_RESTORE)`，经 `driver.WindowsWindowContext` 取 HWND |
| `window_maximize_darwin.go` | `//go:build darwin`：cgo 调 Cocoa，`[win isZoomed]` / `[win zoom:nil]`，经 `driver.MacWindowContext` 取 NSWindow |
| `window_maximize_other.go` | `//go:build !windows && !darwin`：Linux 等无统一最大化原语的平台，用 `Resize` 铺满工作区模拟最大化并记录状态 |
| `font_scale.go` | 全局紧凑主题 `scaledTheme`：正文/标题/辅助字号按 `appFontScale=0.82` 缩放、控件内边距按 `appPaddingScale=0.85` 缩放，保留原颜色与图标；下调模态遮罩 `ColorNameShadow` 透明度；`ApplyFontScale(a)` 幂等安装 |
| `notice_dialog.go` | 紧凑提示对话框：替代 `dialog.ShowInformation`（其图标与按钮垂直居中重叠、布局难看），单列居中排版 + 统一按钮 |
| `connection_dialog.go` | 连接新增 / 编辑对话框、连接测试（成功时用 `notice_dialog.go` 的紧凑提示） |
| `i18n.go` | 界面文案本地化表与 `localizer`，含「已连通 %s:%d」等提示文案 |

关键结构体仍为 `MainWindow`（持有 sidebar/sidebarScroll/sidebarLayout/sidebarSplitter/lastSelectedNode/editor/editorToggleBtn/editorHidden/editorSplitOff/resultTable/**tabBar**/mainSplit/tabs/tabItems/connections/folders/dbCache/connStates/pageSize/pageOffset/autoRefresh/refreshStop/pendingEdits/localizers/connErrShown，以及布局记忆字段 userSidebarWidth / userSplitOffset / lastAutoSplit）。
2026-12-10 起 `appTabs *container.AppTabs` 已改为 `tabBar *CustomTabBar`；侧边栏的 `appTabs` 保留在 `side_panels.go`，二者不再混淆。

`editor` 字段类型为 `*sqlEditor`（见 `sql_editor.go`）；`knownTables()` / `knownColumns()` 为自动补全提供表名与结果集字段候选；`completionShortcut`（Ctrl/Cmd+Space）注册到 Canvas 触发补全。

### sql_editor.go (~16 KB)
SQL 编辑器「双层」实现（2026-12-10 对齐修复）：
- `sqlEditor` 嵌入 `*widget.Entry`（真实输入层）+ `view *widget.RichText`（只读着色层），`EditorObject()` 返回 `container.NewScroll(container.NewStack(codeTheme, inputTheme))`
- **对齐根因与修复**：旧着色层用 `widget.TextGrid`，其把等宽字宽取整（真实 `8.421875px` → `8px`），每字符累积约 0.42px，长 SQL 下光标与着色文字左右错位；同时旧 `sqlCodeLayout` 给着色层加了 top/bottom 偏移，与 Entry 内部 `(8,8)` 文字起点不一致，导致垂直与首字符错位。现改用与 Entry 内部同款 `RichText` 段布局，二者共享相同 `innerPadding` 与真实字宽算法，去掉所有额外偏移即可像素级重合。`sqlCodeLayout` 已删除。
- `transparentEntryTheme`：把 Entry 的 `Foreground` / `PlaceHolder` / `InputBackground` 置为全透明，只保留光标与选区；构造时 `ExtendBaseWidget(e)` 让覆写生效
- `codeTheme` 用 `transparentHighlightTheme` 包裹 RichText，解析语法高亮自定义色名并让背景/描边透明；`fixEntryTheme()` 同时刷新 `codeTheme`，防止主题把高亮色重置为默认前景色
- Entry 与 RichText 均 `Wrapping = TextWrapOff`，由外层 `container.Scroll` 统一滚动；首次着色延迟到主题包裹完成后执行
- `refreshView()`：`tokenizeSQL` → `applyHighlight` 逐 rune 记录样式（含空白），按「样式 + 是否多光标」合并为 `TextSegment`；额外光标所在 rune 用 `sqlCursorSegmentStyle`（基于 `RichTextStyleCodeInline`，绘制半透明蓝底色且宽度与普通段一致）；空文本 / 超过 3000 行 / 3 万 token 降级为单段纯文本
- 多光标：`AddCursorHere` / `ClearCursors` / `insertAtAllCursors` / `deleteAtAllCursors` 均会 `refreshView()` 重绘高亮（同步输入/删除后位置已变，需二次刷新）
- `OnContentChanged func(text string)` 外部钩子：文本变化时回调（用于同步标签自动标题）
- `TriggerCompletion()` / `showCompletion()` / `insertCompletion()`：Tab 或 Ctrl/Cmd+Space 唤出 `widget.PopUp` + `widget.List` 补全浮层，候选来自 `sqlCompletionCandidates`（字段 > 表 > 关键字 > 函数 > 类型）
- `TypedKey` 拦截 Tab：浮层已显示时插入首项，否则触发补全；`TypedRune` 输入空格时收起浮层
- 对齐回归测试：`editor_align_probe_test.go`（文字起点 + 真实字宽）、`multiline_align_probe_test.go`（多行长 SQL 对齐）

### sql_highlight.go (~10 KB)
SQL 词法分析与高亮/补全的纯逻辑层（无 UI 依赖，可单测）：
- `tokenizeSQL`：rune 级词法分析，识别 `--` / `#` / `/* */` 注释、单双引号与反引号字符串、数字、标识符
- `classifySQLWord`：二分查找把单词归类为关键字 / 函数 / 类型 / 标识符（列表大小写不敏感，`init` 中预排序）
- `sqlKeywordList` / `sqlFuncList` / `sqlTypeList`：内置 ClickHouse 关键字、常用函数、数据类型清单
- `sqlKindColorName` / `sqlGridStyle`：token 类型 → 自定义颜色名（`sqlKeyword` 等）→ `TextGridStyle`（`sqlGridStyle` 仅供旧测试覆盖）；编辑器实际着色走 `sqlTokenSegmentStyle` / `sqlPlainSegmentStyle`（在 `sql_editor.go`）
- `sqlHighlightPalette` + `transparentTextGridTheme` / `transparentHighlightTheme`：为自定义颜色名提供实际颜色值并让背景/描边透明；后者供 RichText 着色层使用，且其 `ColorNameInputBackground` 返回 `multiCursorHighlightBG`（半透明蓝）作为多光标底色
- `multiCursorHighlightBG`：多光标额外位置的高亮底色（半透明蓝）
- `sqlCompletionCandidates`：前缀过滤 + 去重 + 按类别优先级稳定排序；`completionItem{Label, Detail, InsertText}`
- `wordPrefixAt` / `isCompletionRune` / `sqlRowColFromTextPos` / `sqlDefaultStyle` 等辅助函数
- 单测：`sql_highlight_test.go`（表驱动，覆盖空串 / 注释 / 字符串 / 数字 / 判类边界 / 往返拼接 / 补全优先级 / 前缀解析 / 行列换算）

### result_table.go (~14 KB)
Table 包装器，嵌入 `widget.BaseWidget` + `*widget.Table`，同时实现 `fyne.SecondaryTappable`：
- 包装器结构：`CreateRenderer` / `MinSize` 透传给内部 Table，`Widget()` 返回 `*ResultTable` 自身（`fyne.CanvasObject`）
- `filteredRows []int` 维护「可见行 → 原始行号」映射，所有 Table 回调自动适配
- `SetSearch(text)` → `recomputeFilter()`：全列大小写不敏感子串匹配，懒过滤
- `OnSelected` 缓存 `lastCol` / `lastRow`（绕过 Fyne Table 无公开选中 API）
- `TappedSecondary` 用缓存值触发 `onRightClick` 回调 → 弹右键菜单
- ShowHeaderRow + ShowHeaderColumn + HideSeparators
- **单元格 `resultCell`**（2026-12-11）：自研 `CanvasObject` 实现 `Tappable` + `DoubleTappable`（Fyne 双击命中测试只对实现该接口的对象生效，裸 Label 会被上层 Table 拦截）；`Truncation = TextTruncateEllipsis` 让长文本显示省略号不越界重叠；单击经 `scheduleCellTap` 延迟（对齐系统双击时长）判定，双击表头左右边缘 8px 内调 `autoFitColumn` 自适应列宽
- **列宽**（2026-12-11）：`measureColumnWidth` 用 `fyne.MeasureText` 按真实字体测量表头 + 前 200 行取最大值（限 80~600）；`setColumnWidths` 命中 `savedColWidths`（按列名缓存，来自 settings.json）优先；`autoFitColumn` 双击后重算并写回缓存；`SetSavedColumnWidths` / `ColumnWidths` 供布局记忆注入与退出持久化
- 辅助函数：`cellToString` / `sqlLiteral` / `buildInsertSQL` / `rowToTSV` / `columnDisplayName`

### tree_wrapper.go (0.9 KB)
Tree 节点自定义控件，绕过 Fyne Tree 无公开选中 API / 节点定制能力受限的问题：
- `treeNodeWidget`：嵌入 `widget.BaseWidget`，`label` + 左侧状态圆点（`canvas.Circle`，`SetStatusDot` 控制颜色/显隐，连接节点用灰/黄/绿/红）+ 整行淡色底（`SetRowColor` 设置分组/连接标识色，选中态优先）+ 正在加载提示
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
- buildEditDialog 抽取的内部实现（showNew/showEdit 共用），2026-12-11 改用 `dialog.NewCustomWithoutButtons` 去掉底部空白按钮区（自定义内容里已有保存 / 测试按钮）
- 表单字段：Name / Host / Port / Database / Username / Password / Protocol / TLS / 压缩 / Folder 归属 / 标识颜色（色块直选）
- `showEditFolder` 编辑分组名称与标识颜色；保存后经 `onSaved` 回调刷新侧边栏与执行区着色

### side_panels.go (6.6 KB)
侧边栏 AppTabs（四个 TabItem）：
- **连接 Tab**：`buildConnectionPanel` — 嵌入 main_window.sidebar + "+ 连接" / "+ 文件夹" 按钮
- **历史 Tab**：`buildHistoryPanel` — widget.List + OnSelected 回填编辑器 + Backend().GetQueryHistory / ClearQueryHistory
- **收藏 Tab**：`buildSavedPanel` — widget.List + OnSelected 回填 + Modal 收藏对话框（SaveSQL）
- **配置 Tab**：`buildConfigPanel` — GetExportFormats + passwordCheck + ExportConfigByFormat + ImportConfig
- `truncateSQL(s, max)` — 取第一条非空行截断显示

### tabs.go (2.8 KB)
QueryTab + 持久化工具：
- `QueryTab` 结构体：ID / Title / SQL / QueryID / Executing / Result（clickhouse.QueryResult）/ ScrollOffset / CursorOffset
- `splitTabsFromBackend` / `restoreTabsFromBackend`：Backend().LoadTabs / SaveTabs 序列化/反序列化
- `NewQueryTab(sql)`：标题取首个非空、非注释行的前 40 字符；空 SQL 用 `untitledCounter` 生成「未命名 N」（避免多标签重名）
- 辅助函数：`splitLines` / `trimSpace` / `looksLikeSelect`（SELECT/WITH/SHOW/DESCRIBE/EXPLAIN）/ `appendLimitOffset`（已有 LIMIT 时跳过，OFFSET>0 时拼 LIMIT n OFFSET m）

### tab_actions.go（标签与文件操作）
- `onNewTab` / `onRenameTab` / `renameTabAt` / `onCloseTab` / `closeTabAt`：单标签增删改，关闭时取消运行中的查询、修正 `activeIdx`、恢复邻接标签
- `closeOtherTabs` / `closeLeftTabs` / `closeRightTabs`：标签右键菜单的批量关闭，均保留至少一个标签
- `onSaveSQLFile`：Ctrl+S / 文件菜单 / 工具栏「保存 SQL 到文件」，走 `dialog.ShowFileSave` 写 `.sql`；空编辑器提示；`rememberSaveDir` / `defaultSaveDir` 记住上次目录
- `onOpenSQLFile`（2026-12-11）：文件菜单 / 工具栏「打开 SQL 文件」，走 `dialog.NewFileOpen` 读取 `.sql`，去掉 UTF-8 BOM 后 `NewQueryTab(content, uri.Name())` 在新标签打开（以文件名作标题），不覆盖当前编辑内容
- `sanitizeFilename(name)`：替换 Windows 非法文件名字符、限长 80 字符
- `syncActiveTabTitle(text)`：仅对「未命名 N」自动标题，取首个非空非注释行（≤40 字符 + `...`）更新标签标题；由 `editor.OnContentChanged` 触发
- `openTableInNewTab(connID, db, obj)`：单击预览 / 双击表视图时新建标签执行 `SELECT * FROM ... LIMIT 100`，不覆盖当前编辑内容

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

### settings.go
`SettingsFile` 持久化到 settings.json：
- 业务字段：`QueryRowLimit` / `Language` / `RefreshInterval` / `LastSaveDir`
- 布局字段（2026-12-11）：`SidebarWidth`（侧边栏宽度 px）、`SplitOffset`（编辑器/结果分割比 0.15~0.85）、`ResultColWidth map[string]float64`（结果表列名 → 宽度 px，JSON 键 `result_col_widths`）
- `NormalizeRefreshInterval` / `NormalizeRowLimit` / `NormalizeSidebarWidth` / `NormalizeSplitOffset`：读取时边界收敛，防止异常值破坏布局
- 默认值：0 表示未设置，走窗口尺寸自适应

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
  ├── settings_test.go          设置持久化 + 布局字段往返 + Normalize 边界
  └── tabs_test.go              标签页持久化

internal/gui/fyneapp/
  ├── editor_align_probe_test.go     着色层与 Entry 文字起点 + 真实字宽对齐（12-10）
  ├── multiline_align_probe_test.go  多行长 SQL 双层对齐（12-10）
  ├── sql_highlight_test.go          SQL 词法分析与补全优先级
  ├── sql_editor_test.go             多光标同步 / 光标滚动恢复 / RichText 文本往返与着色
  ├── multicursor_highlight_test.go  多光标底色段 / 无光标无底色 / 底色色值 / 加高亮后仍对齐
  ├── sql_rewrite_test.go            ORDER BY / WHERE / EXPLAIN / 投影裁剪
  ├── ddl_test.go                    ClickHouse DDL 生成
  ├── connection_dialog_test.go      连接编辑字段保留回归
  ├── conn_color_apply_test.go       选色保存值 / 判空 / 分组改色联动
  ├── dbeaver_color_test.go          树行整行淡色底 / 标签栏与状态栏联动 / 透明 Select 主题
  ├── tab_bar_scroll_test.go         标签条横向滚动 / 激活标签自动可见 / 标签文字可见 / 搜索条等高对齐 / setActiveConn 颜色联动
  ├── font_scale_test.go             全局紧凑主题字号/内边距缩放与遮罩透明度
  ├── i18n_test.go / i18n_multipack_test.go  翻译兜底 / 多语言包注册
  ├── migration_enhance_test.go      定位列唯一判断等迁移增强
  ├── completion_context_test.go     上下文感知补全
  ├── result_insert_all_test.go      复制全部为 INSERT
  └── tree_wrapper_test.go           Tree 双击判定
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