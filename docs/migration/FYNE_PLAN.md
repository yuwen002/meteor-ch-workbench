# Fyne GUI 迁移规划

> 从 Wails v3 + Vue 前端 → Fyne v2.8.3 原生 Go GUI 的渐进式迁移方案。
> 创建时间：2026-11-24
> 分支：`feat/fyne-gui`

## 1. 架构变化

### 1.1 原架构（Wails v3）

```
main.go (wails.Run)
  └── 根包 App struct (40+ 公开方法)
        ├── internal/clickhouse  (后端逻辑)
        ├── internal/config     (持久化)
        └── Wails runtime → frontend/ (Vue 3 + Vite)
```

**问题**：根包 App 依赖 Wails runtime（`wails.Call`、`runtime.Window` 等），无法脱离 Wails 运行。

### 1.2 新架构（Fyne v2）

```
main.go (Fyne app.New)
  └── internal/gui/fyneapp/  (纯 Fyne 界面层)
        └── internal/app/     (零 GUI 依赖的后端门面)
              ├── internal/clickhouse
              └── internal/config
```

**关键设计**：
- `internal/app/` 是纯 Go 服务层，不 import 任何 GUI 框架（既不 Wails 也不 Fyne）
- `internal/gui/fyneapp/` 持有 `*app.App` 单例，负责所有 UI 逻辑
- 单向依赖链，**不会循环**

### 1.3 依赖关系

```
main.go → fyne.io/fyne/v2 + internal/gui/fyneapp
internal/gui/fyneapp → internal/app + fyne.io/fyne/v2 + fyne dialog/widget/container
internal/app → internal/clickhouse + internal/config (零 GUI)
internal/clickhouse → clickhouse-go (第三方驱动)
internal/config → JSON 文件读写 (零 GUI)
```

## 2. 目录变化

| 路径 | 说明 | 状态 |
|---|---|---|
| `main.go` | Fyne 应用入口（原 Wails 入口完全重写） | ✅ 已完成 |
| `internal/app/` | 后端门面，原根包 App 迁出 | ✅ 已完成 |
| `internal/gui/fyneapp/app_state.go` | 单例后端 + Shutdown | ✅ 已完成 |
| `internal/gui/fyneapp/main_window.go` | 主窗口骨架 | ✅ 已完成 |
| `internal/gui/fyneapp/` 其他 | 各功能模块（含 12-11 新增 `sidebar_splitter.go`） | ✅ 完成 |
| `internal/clickhouse/` | 不变 | ✅ 保留 |
| `internal/config/` | 不变（settings.go 12-11 扩展布局字段） | ✅ 保留 |
| `frontend/` | Wails 前端 | ✅ 已删除（2025-11-27） |
| `wails.json` | Wails 配置 | ✅ 已删除 |
| `build/` | Wails 资源 | ✅ 已删除 |

## 3. Fyne 组件映射

| Wails/Vue 组件 | Fyne 替代 | 备注 |
|---|---|---|
| Monaco Editor + Vue 状态 | 自研双层 SQL 编辑器：`widget.Entry`（输入）+ `widget.RichText`（着色） | `sql_editor.go` / `sql_highlight.go`，像素级对齐已修复，不引入 Monaco |
| TanStack Virtual Table | `widget.Table` (v2.8 自带虚拟滚动) | |
| Ant Design Tree | `widget.Tree` (childUIDs + isBranch + create + update) | v2.8 模板模式 |
| Teleport Modal | `dialog.FormDialog` / 自定义 `container.NewOverlay` | |
| Pinia Store | 各 widget struct 的字段 | 无全局状态管理 |
| Wails `Call.ByName` | 直接方法调用 `fyneapp.Backend().Query(...)` | |
| `runtime.EventsEmit` | `fyne.Event` channel 或直接回调 | |
| i18n (Vue i18n) | 自建 `LanguagePack` 注册表 + 全局 `tr()` | ✅ 已落地（多语言包 + 字段/字典 fallback，2026-12-07） |

## 4. 迁移任务清单

### Phase 0 — 骨架搭建 ✅ 已完成

| # | 任务 | 文件 | 状态 |
|---|---|---|---|
| 0.1 | 引入 Fyne v2.8.3 依赖 | `go.mod` | ✅ |
| 0.2 | 把根包 App 迁出到 `internal/app/` | `internal/app/app.go` | ✅ |
| 0.3 | 新建 `main.go` 作为 Fyne 入口 | `main.go` | ✅ |
| 0.4 | 新建 `fyneapp` 状态 + 后端单例 | `fyneapp/app_state.go` | ✅ |
| 0.5 | 主窗口骨架（连接树 + SQL 编辑器 + 结果区 + 查询执行） | `fyneapp/main_window.go` | ✅ |
| 0.6 | 基本查询链路跑通 | 同上 | ✅ |
| 0.7 | `go build ./...` 通过 | — | ✅ |

### Phase 1 — 核心编辑体验

| # | 任务 | 文件 | 状态 |
|---|---|---|---|
| 1.1 | 结果区替换为 `widget.Table` | `fyneapp/result_table.go` | ✅ |
| 1.2 | 结果表格右键菜单（复制单元格/SQL字面量/整行TSV/INSERT/生成UPDATE） | 同上 | ✅ |
| 1.3 | 标签页系统（现为自绘 `tab_bar.go` 的 `CustomTabBar`，非 `container.AppTabs`） | `fyneapp/tab_bar.go` / `tab_actions.go` | ✅ |
| 1.4 | 编辑器快捷键（Ctrl+Enter 执行） | `fyneapp/main_window.go` | ✅ |
| 1.5 | 查询取消（`context.CancelFunc` + Esc 快捷键） | 同上 | ✅ |
| 1.6 | SQL 语法高亮（自研双层 RichText 着色层，不接入 FyneMonaco） | `fyneapp/sql_editor.go` / `sql_highlight.go` | ✅ 已落地（2026-12-10 修复像素级对齐） |

### Phase 2 — 连接管理与数据库浏览

| # | 任务 | 文件 | 状态 |
|---|---|---|---|
| 2.1 | 新建/编辑/删除连接对话框 | `fyneapp/connection_dialog.go` | ✅ |
| 2.2 | 文件夹分组管理（新建/编辑/删除） | 同上 | ✅ |
| 2.3 | 数据库元数据树（库/表/视图/集群 + 懒加载） | `fyneapp/main_window.go` | ✅ |
| 2.4 | 表结构查看（单击 → DESCRIBE TABLE） | 同上 | ✅ |
| 2.5 | 数据库树节点右键菜单（连接/文件夹/数据库/表/视图，含 DDL 快捷操作、危险操作二次确认） | `fyneapp/tree_wrapper.go` + `main_window.go` | ✅ |
| 2.6 | 连接测试按钮 | `fyneapp/connection_dialog.go` | ✅ |

### Phase 3 — 结果集体验

| # | 任务 | 文件 | 状态 |
|---|---|---|---|
| 3.1 | 结果集导出（注册表自动感知格式，ShowFileSave + ExportResultTo 直接写 io.Writer） | `fyneapp/result_export.go` | ✅ |
| 3.2 | 结果集分页（上一页/下一页 + 每页 50/100/200/500，自动 LIMIT/OFFSET 拼接） | `fyneapp/main_window.go` + `tabs.go` | ✅ |
| 3.3 | EXPLAIN 执行计划（EXPLAIN 按钮，自动去重 EXPLAIN 前缀） | 同上 | ✅ |
| 3.4 | 结果集搜索（自研 filteredRows 行号映射，大小写不敏感、任意列匹配，搜索框 + 清除按钮） | `fyneapp/result_table.go` + `main_window.go` | ✅ |
| 3.5 | 定时刷新（PopUpMenu 5s/10s/30s/停止，time.Ticker + fyne.Do 回 UI） | 同上 | ✅ |
| 3.6 | 单元格编辑（OnSelected 回调 + ALTER UPDATE 生成器，guessTargetTable 自动猜表名） | `fyneapp/result_table.go` + `main_window.go` | ✅ |

### Phase 4 — 面板与侧边栏

| # | 任务 | 文件 | 状态 |
|---|---|---|---|
| 4.1 | 多 Tab 侧边栏（连接 / 历史 / 收藏 / 配置） | `fyneapp/side_panels.go` | ✅ |
| 4.2 | 查询历史面板（List + 点击回填 + 清空） | 同上 | ✅ |
| 4.3 | 收藏 SQL 面板（收藏当前 SQL + 加载回填） | 同上 | ✅ |
| 4.4 | 配置导入导出对话框（注册表自动感知格式） | 同上 | ✅ |

### Phase 5 — 收尾与打包

| # | 任务 | 状态 |
|---|---|---|
| 5.1 | 直接 `go build -ldflags "-H windowsgui -s -w"`，32.8MB PE Subsystem=2 | ✅ |
| 5.2 | 清理 `frontend/`、`wails.json`、更新 project_rules.md | ✅ |
| 5.3 | 重写 README（纯 Go + Fyne 架构） | ✅ |
| 5.4 | 重写 CODE_INDEX.md + API.md（清除 Wails 引用） | ✅ |
| 5.5 | 最终回归（go build/vet/test 全绿 + exe 启动验证） | ✅ |

## 5. 进度统计（2026-12-11 复核修订）

> **历史修订**：原表曾标称 34/34 = 100% 完成。2026-12-06 与 `main` 分支旧版 `docs/FEATURES.md`
> 逐项对照后确认该结论严重乐观（当时仅约 60% 对等）。2026-12-06 ~ 12-07 已补齐 24 项主体功能，
> 并修复连接编辑回归缺陷；2026-12-08 复核后确认主体迁移完成，剩余细粒度功能见 §6.2。

| 阶段 | 原标称 | 当前结论 |
|---|---|---|
| Phase 0 骨架搭建 | 7/7 ✅ | 完成 |
| Phase 1 核心编辑体验 | 6/6 ✅ | 完成（双层 RichText 着色，2026-12-10 修复像素级对齐） |
| Phase 2 连接管理 + 树 | 6/6 ✅ | 完成；协议 / TLS / 压缩编辑入口已补齐（§7 缺陷已修复） |
| Phase 3 结果集体验 | 6/6 ✅ | 主体完成（排序 / 过滤 / 隐藏列 / 单列搜索 / 复制列值 / 手动刷新已补齐） |
| Phase 4 面板与侧边栏 | 4/4 ✅ | 完成（收藏搜索 / 重命名 / 删除已补齐） |
| Phase 5 收尾打包 | 5/5 ✅ | 完成（建表向导 / i18n 多语言包 / EXPLAIN 多模式已纳入） |
| **功能对等度** | **100%** | **主体 + 9 项细粒度增强均已完成（2026-12-08）；12-09 补齐 3 处体验降级，12-10 修复编辑器对齐并增强标签栏，12-11 补齐布局记忆与交互增强，12-27 增加连接失败弹窗（见 §6.6）** |

### 2026-12-06 补齐记录

以下缺口已实现并通过 `go build` / `go vet` / `go test ./...` 全绿验证：

- **结果表格**：列排序、按值过滤（8 操作符）、多条件筛选（AND/OR）、隐藏列（界面隐藏 + 改写 SQL）、单列搜索、复制列值、手动刷新、导出按可见列裁剪
- **SQL 编辑器**：选中部分执行、EXPLAIN AST/PLAN/PIPELINE 三模式、自定义定时刷新（60s/300s/1–86400s）
- **可视化建表 / 编辑表**：26 种引擎 / 47 种类型 + SQL 预览，ALTER 批量执行
- **单元格编辑**：主键 → 唯一列 → 全列三级定位 + 手动定位列 + `mutations_sync=2`
- **其他**：行数上限 UI、标签重命名 / 关闭、集群节点双击生成查询、收藏搜索 / 重命名 / 删除、错误 Code 提炼 + 原文展开、中英文切换（轻量）、连接编辑保留协议/TLS/压缩（BUG 修复）
- **新增模块**：`sql_rewrite.go`、`ddl.go`、`filter_dialog.go`、`table_dialog.go`、`i18n.go`

### 2026-12-07 技术债清理

| # | 功能 | 落地方式 |
|---|---|---|
| 1 | 单元格编辑待提交条 | `pendingEdit` 队列 + 底部待提交条（应用 / 撤销 / 填入编辑器）；批量执行后失败项保留，表格以 `✎` 标记待提交单元格 |
| 2 | 多光标 | Fyne Entry 无原生多光标，实现务实替代：`Ctrl+D` 添加光标、同步输入/退格、方向键或 `Esc` 取消，额外光标在着色层高亮 |
| 3 | 标签切换恢复滚动 / 光标 | `QueryTab` 保存 `ScrollOffset` / `CursorOffset`，`onTabSelected` 保存、`restoreActiveTab` 恢复 |
| 4 | i18n 即时切换 | `LanguagePack` 注册表 + 统一 `addLocalizer` 刷新；切换时重建菜单并刷新全部控件，无需重启 |

### i18n 覆盖补全（2026-12-07）

- 全局 `tr()` + `zhToEn` 映射表覆盖 250+ 条文案；主菜单、工具栏、对话框、面板、状态提示全部接入
- 切换语言时菜单重建 + 全部已注册控件即时刷新（工具栏 / 侧边栏 tab / 面板按钮 / 下拉选项 / 编辑器提示 / placeholder），修复了此前切换后中英混杂的问题
- **多语言包架构**：`LanguagePack{Code, Name, Strings, Dictionary}` 注册表替代原二元硬编码。新增语言只需 `RegisterLanguagePack`（提供 Code/Name 与部分字典/字段即可，缺失部分自动回退英文），UI 代码零改动；窗口 → 语言子菜单自动列出所有已注册语言，当前语言带 ✓。已通过日语测试包验证扩展性
- 边界：`internal/clickhouse` / `internal/config` 中未在界面展示的格式描述与日志文本保持中文

## 6. 功能迁移清单（对照 `main:docs/FEATURES.md`）

### 6.1 已迁移（2026-12-06 ~ 12-07 补齐，共 24 项）

| 分组 | 已落地功能 | 落地文件 |
|---|---|---|
| 结果表格 / 数据操作 | 列排序、按值过滤（8 操作符）、多条件筛选（AND/OR）、隐藏列（界面隐藏 + 改写 SQL）、单列搜索、复制列值（含去重）、手动刷新、导出按可见列裁剪、错误 Code 提炼 + 原文展开、待提交条 + 三级定位 + `mutations_sync=2` | `result_table.go`、`sql_rewrite.go`、`filter_dialog.go`、`result_export.go`、`main_window.go` |
| SQL 编辑器体验 | 选中部分执行、EXPLAIN AST/PLAN/PIPELINE、自定义定时刷新、多光标替代实现、双击标签重命名、切换标签恢复滚动 / 光标 | `sql_editor.go`、`main_window.go`、`tabs.go` |
| 可视化建表 / 编辑表 | 26 种引擎 / 47 种列类型 + SQL 预览，ALTER MOD/REN/ADD/DROP | `ddl.go`、`table_dialog.go` |
| 定时刷新与设置 | 60s / 300s 档 + 自定义 1–86400 秒、行数上限 UI | `main_window.go` |
| 其他 | EXPLAIN 多模式、集群 `cluster()` 查询、i18n `LanguagePack` 多语言注册表、收藏搜索 / 重命名 / 删除、连接编辑字段保留 | `i18n.go`、`side_panels.go`、`connection_dialog.go` |

### 6.2 细粒度功能（2026-12-08 已全部迁移）

| # | 功能 | 旧版实现 | 当前状态 |
|---|---|---|---|
| 1 | 上下文感知补全（`FROM/JOIN` 后补库表、别名后补列、注释内不触发、2 分钟缓存） | P8-3 | ✅ `completion_context.go` |
| 2 | 补全浮层拖拽定位 | P8-3 | ✅ `completion_drag.go` |
| 3 | 复制全部为 INSERT 语句 | P9-1 | ✅ `buildInsertAllSQL` |
| 4 | 复制全部列名 / 单列名 | P9-1 | ✅ 结果右键菜单 |
| 5 | 空结果集空态提示 | P9-1 | ✅ `notifications.go` |
| 6 | 定时刷新倒计时显示 + 间隔持久化 | P9-1 | ✅ `settings.json` + 倒计时标签 |
| 7 | 单击表预览 | 基线 | ✅ 延迟 220ms，双击取消；12-10 起改为新标签打开 `LIMIT 100`（见 §6.4） |
| 8 | 集群节点生成 `remote()` 查询 | 基线 | ✅ `cluster()` / `remote()` 双菜单 |
| 9 | 操作成功短暂提示（复制 / 导出等） | P8-2 | ✅ 1.5s toast |
| 10 | 配置导入报告（分组 / 连接数） | P8-2 | ✅ 覆盖 / 合并 + 报告弹窗 |

> 上表 10 行中第 8 项原已落地 `cluster()`，实际新增 9 项，均已完成。
> 已确认无需迁移的旧版能力：关闭运行中标签取消查询、50000 行上限、XLSX / JSONL / TSV 导出。

### 6.3 降级项补齐（2026-12-09）

2026-12-09 复核发现三处「已迁移但实现降级」的功能点，已补齐至旧版同等体验：

| # | 降级点 | 补齐方式 | 文件 |
|---|---|---|---|
| 1 | SQL 错误仅状态栏摘要 + 弹窗，无内联展示 | 结果区新增内联错误面板：提炼 Code + 一句话原因，「展开原文」查看完整错误；成功查询后自动隐藏 | `main_window.go`、`notifications.go`、`query_actions.go` |
| 2 | 仅补全浮层可拖拽，「按此值过滤」「查看 SQL」浮层不可拖 | 拖拽手柄抽成通用 `popupDragHandle`（带窗口内约束），复用到按值过滤浮层；单元格编辑新增「查看 SQL」可拖拽浮层 | `completion_drag.go`、`result_actions.go` |
| 3 | 单元格编辑缺 KEY 徽标与表头定位策略说明 | 表头用 🔑 标出当前定位列；右键菜单顶部 + 编辑对话框显示定位策略（主键 / 唯一列 / 全列 / 手动） | `result_table.go`、`result_actions.go` |

**顺带修复**：`keyColumnIndices` 唯一列判断原先未跳过当前行，导致 `unique` 永远为 false、退化为全列定位；现已跳过当前行，复合主键 / 唯一列策略恢复正常。新增 `migration_enhance_test.go` 覆盖。

**关键字提示核查结论**：当前补全系统已完整支持 ClickHouse 关键字 / 函数 / 类型候选（`sqlKeywordList` / `sqlFuncList` / `sqlTypeList`），
上下文感知（FROM/JOIN 后补库表、点号后补列、注释/字符串内不触发）、函数自动带左括号、库表候选 2 分钟缓存均已在位，无需迁移。
旧版「右侧显示返回类型或所属库」在当前实现中简化为候选类型标签（字段 / 表 / 关键字 / 函数 / 类型），属可接受的范围收窄。

### 6.4 编辑器对齐修复与标签栏增强（2026-12-10）

用户实机截图反馈 SQL 编辑器「窗口没对齐 / 光标与文字不同行 / 左右不对齐」。定位为双层编辑器着色层使用了 `widget.TextGrid`：

| 问题 | 根因 | 修复 |
|---|---|---|
| 垂直方向 / 首字符错位 | 旧 `sqlCodeLayout` 给着色层加了 `border*2` 的 top/bottom 偏移，文字起点与 Entry 内部 `(8,8)` 不一致 | 移除 `sqlCodeLayout`，着色层与 Entry 叠放共享相同内边距 |
| 水平方向累积错位 | `TextGrid` 把等宽字宽取整（真实 `8.421875px` → `8px`），每字符累积约 0.42px，越靠后偏移越大 | 着色层改用与 Entry 内部同款 `widget.RichText` 段布局，共用真实字宽；`refreshView` 按 token 生成 `TextSegment`，`transparentHighlightTheme` 提供高亮色 |

同时落地几处标签栏与编辑器增强：

- **自绘标签栏**：新增 `tab_bar.go`（`CustomTabBar` + `tabBarButton`）替代 `container.AppTabs`；支持选中 / 悬停配色、悬停关闭按钮、18 rune 标题截断、右键菜单（重命名 / 关闭 / 关闭其他 / 关闭左侧 / 关闭右侧）；布局顺序调整为 toolbar → tabBar → 主区
- **标签自动标题**：`NewQueryTab` 空 SQL 用「未命名 N」编号；`editor.OnContentChanged` → `syncActiveTabTitle` 取首行非空 SQL 更新标题，手动命名后不再覆盖
- **保存 SQL 文件**：`Ctrl+S` / 文件菜单 / 工具栏「保存 SQL 到文件」，另存为 `.sql`；`sanitizeFilename` 过滤非法字符
- **重命名快捷键**：`F2`
- **表查询在新标签打开**：单击预览与双击表 / 视图改为 `openTableInNewTab`，在新标签执行 `LIMIT 100`，不再覆盖当前编辑内容（原单击为 `LIMIT 10` 覆盖当前编辑器）
- **i18n**：`langStrings` 增补 `SaveSQL` 字段与「保存 SQL 到文件 / 保存成功 / 另存为」等词条

**多光标底色高亮（已补回）**：RichText 方案一度移除旧 `TextGrid` 的 `CustomTextGridStyle{BGColor}` 标记，导致额外光标无可见底色。现已用 Fyne `RichTextStyleCodeInline` 段恢复——该段会绘制紧贴文字的背景矩形且宽度与普通段一致（不改变对齐）；`applyHighlight` 把额外光标所在 rune 单独切段，`transparentHighlightTheme` 的 `ColorNameInputBackground` 返回半透明蓝 `multiCursorHighlightBG`（普通段不绘制背景、Entry 层用独立透明主题，均不受影响）；插入/删除后补一次 `refreshView()` 确保高亮跟随光标位置。

**回归测试**：新增 `editor_align_probe_test.go`（文字起点 + 真实字宽）、`multiline_align_probe_test.go`（多行长 SQL 对齐）、`multicursor_highlight_test.go`（多光标段背景 / 无光标时无背景 / 底色 / 加高亮后仍对齐），并改写 `sql_editor_test.go` 为 RichText 段断言；`go build` / `go vet` / `go test ./...` 全绿。

### 6.5 布局记忆与交互增强（2026-12-11）

对照旧版 Vue 发现：窗口内布局（侧边栏宽度、编辑器/结果分割比、结果表列宽）重启即丢，是迁移后唯一明显的体验降级。本批补齐布局记忆，并顺手完善几处交互细节。

| # | 增强点 | 落地方式 | 文件 |
|---|---|---|---|
| 1 | 侧边栏拖拽调宽 | 新增 `sidebarSplitter`（`desktop.Cursor` 为 HResize），拖动实时改 `sidebarLayout.width`、DragEnd 写回 `userSidebarWidth` | `sidebar_splitter.go` |
| 2 | 布局记忆持久化 | `SettingsFile` 新增 `SidebarWidth` / `SplitOffset` / `ResultColWidth`（JSON 键 `result_col_widths`）；`saveLayout()` 退出写回，启动时恢复；`Normalize*` 做边界收敛 | `settings.go`、`main_window.go` |
| 3 | 手动分割不被覆盖 | `lastAutoSplit` 比对当前 `mainSplit.Offset`，识别用户拖动后 `userSplitOffset` 定稿，自适应不再覆盖 | `main_window.go` |
| 4 | 结果表列宽记忆 | `measureColumnWidth` 用 `fyne.MeasureText` 真实测量表头 + 前 200 行（80~600）；`setColumnWidths` 命中列名缓存优先，双击表头边缘 `autoFitColumn` 重算并写回，退出 `ColumnWidths()` 持久化 | `result_table.go` |
| 5 | 单元格省略号防重叠 | 自研 `resultCell` 实现 Tappable/DoubleTappable（Fyne 双击命中只对实现接口的对象生效），`TextTruncateEllipsis` 让长文本不越界 | `result_table.go` |
| 6 | 打开 SQL 文件 | 文件菜单 / 工具栏「打开 SQL 文件」→ `dialog.NewFileOpen`，去 BOM 后 `NewQueryTab` 在新标签打开，记住上次目录 | `tab_actions.go`、`i18n.go` |
| 7 | 编辑器显隐 | 工具栏「▲ 隐藏 / ▼ 显示编辑器」把 `mainSplit.Offset=0` 让结果区占满，再点恢复上次分割比 | `editor_actions.go`、`i18n.go` |
| 8 | 其他交互 | 标签栏接入「+ 新标签」按钮、移除工具栏冗余入口；连接对话框改 `NewCustomWithoutButtons` 去底部空白按钮区 | `main_window.go`、`tab_bar.go`、`connection_dialog.go` |

**回归测试**：`settings_test.go` 新增 `TestSettingsManager_LayoutRoundTrip` / `TestNormalizeSidebarWidth` / `TestNormalizeSplitOffset`；`go build` / `go vet` / `go test ./...` 全绿。该批改动已随 commit `ac01c32` 提交并推送。

### 6.6 连接失败提示（2026-12-27）

用户反馈连接失败时状态栏提示不明显、且要求「同一失败只提醒一次但主动重试必须重新提醒」。

| 问题 | 根因 | 落地 |
|---|---|---|
| 失败不可见 | 展开树的 `loadConnectionMeta` 失败时只改状态灯与状态栏文字 | `notifyConnError` 在 `fyne.Do` 内弹出模态对话框：浅红提示条（`#FDECEA`）+ 深红加粗标题（`#B71C1C`）+ 排查建议（`#7F1D1D`）+ 96px 滚动错误原文 +「复制错误 / 关闭」 |
| 弹窗被挤出屏幕 | 状态栏 `widget.Label` 默认不换行，长错误把它撑成整行宽度，整个结果区最小宽度溢出画布 | 状态栏 `Truncation = TextTruncateEllipsis` 并用 `container.NewGridWrap(240)` 限宽，弹窗宽度按画布自适应（上限 520、下限 300） |
| 反复展开刷屏 | 去重键在整个会话只增不减 | 去重键改为「connID + 错误原文」，由 `resetConnErrorHistory` 在连接 / 重连 / 断开 / 连接成功时按 connID 前缀清空 |
| 提示文字看不清 | `widget.Label` 的 `LowImportance` 在浅色主题渲染成极浅灰，浅红底上几乎不可见；且 `Label` 无 `Color` 字段、`Theme` 不可赋值 | 改用 `canvas.Text`（`newWrappedText` 手动折行），颜色固定为深红，不受明暗主题影响 |

文件：`connection_error.go`（新增）、`connection_actions.go`、`tree_pane.go`、`main_window.go`；`go build` / `go vet` / `go test ./internal/gui/...` 全绿。

### 6.7 分组编辑改色修复（2026-12-31，v10）

用户反馈「分组编辑不能改颜色」：编辑分组修改标识色并保存后，`dist/config/connections.json` 中的分组颜色未变化。

| 问题 | 根因 | 落地 |
|---|---|---|
| 下拉色名不可靠 | `colorSelect` 依赖 `widget.Select` 弹出菜单，弹层位置/尺寸与对话框约束耦合，且直接赋值 `Selected` 未 `Refresh()` | 自绘 `colorSwatch` 色块按钮，一排预设色直接点选 + 高亮描边 + 预览色与色名，彻底去掉弹出菜单 |
| 自定义色被清空 | 色板外 hex 经 `paletteByLabel` 反查返回空，打开编辑窗口即静默清空 | `normalizePaletteHex` 保留合法自定义色；预览区显示原色值，点任意色块即可改色 |
| 入口不直观 | 分组右键菜单名为「✏️ 重命名分组」 | 改为「✏️ 编辑分组 / 颜色」，并加大分组/连接对话框尺寸容纳色块行 |
| 英文遗漏 | 「标识颜色」「无」「编辑分组 / 颜色」未入英文包 | 补齐 `zhToEn` 词条 |

文件：`color_select.go`、`connection_dialog.go`、`tree_pane.go`、`i18n.go`；回归测试 `folder_color_dialog_test.go`（真实点击色块 + 保存按钮写回配置、自定义色保留）+ 更新 `conn_color_apply_test.go`；`go build` / `go vet` / `go test -count=1 ./...` 全绿。

## 7. 回归缺陷（已修复）

**连接编辑丢失协议 / TLS / 压缩设置**：`connection_dialog.go` 的 `buildEditDialog` 保存时构造的
`config.Connection` 未携带 `Protocol` / `Secure` / `UseCompress`，编辑任意已有连接会把这三项重置为零值。
旧版表单支持 Native / HTTP 协议选择、TLS 与 LZ4 压缩开关。

**修复（2026-12-06）**：表单补齐协议下拉、安全连接、压缩勾选；保存与测试连接均携带三个字段。
回归测试见 `connection_dialog_test.go`。

**分组/连接颜色未联动执行区（2026-12-30 修复）**：`refreshSidebar()` 在 `layout()` 之前调用，此时
`connColorBand` 等着色控件尚未创建，`applyConnColor()` 被整体判空提前返回；`layout()` 完成后又未补调，
导致启动后已配置的分组/连接颜色不显示。另 `editorTopBand` 虽创建并更新，却从未加入布局，编辑器侧色条永不可见。
修复：`applyConnColor()` 改为逐控件判空；`layout()` 末尾补调一次；`editorTopBand` 提前创建并接入编辑器左侧。
回归测试见 `conn_color_apply_test.go`（选色保存值 / 部分控件判空 / 分组改色联动）。

**DBeaver 风格整块着色对齐（2026-12-30）**：上一轮仅做了 4px 竖条与描边，视觉上不像 DBeaver 的成块环境色。
按 DBeaver 截图重做为整行/整块淡色底（`connColorTintAlpha = 0x38`，选中标签 `0x55`）：
- `treeNodeWidget.SetRowColor` + `renderNodeText`：分组节点与每个连接节点整行铺淡色底（连接自身色 > 分组继承色），
  状态圆点继续表示连接状态，选中态优先用主题选中色；`refreshTreeNodeColors()` 供分组改色后重算全部缓存节点。
- `CustomTabBar.SetTint`：整条标签栏与各标签页铺当前连接淡色底。
- `colorCard` + `transparentSelectTheme`：连接下拉框自身背景透明，露出下层淡色底，外侧保留实色描边。
- 底部状态栏新增 `statusConnChip` / `statusConnLabel` 连接色块，随语言切换刷新文案。
回归测试见 `dbeaver_color_test.go`；`go build` / `go vet` / `go test ./...` 全绿。

**执行区布局与字号紧凑化（2026-12-30）**：对照实机截图，顶部工具栏两行 + 重复窗口标题占垂直空间、默认字号 0.9 仍偏大。
- `font_scale.go`：`appFontScale` 0.9 → 0.82，标题字号同步缩放，`appPaddingScale = 0.85` 收紧内边距。
- `main_window.go`：工具栏合并为单行 HBox（执行/停止 + 编辑器操作 + 连接选择），移除窗口标题标签；连接选择器收窄到 144px；
  `ApplyAdaptiveLayout` 分割比分档下调为 0.38 / 0.42 / 0.48 / 0.52，结果区占比更大（用户手动拖动过的仍走布局记忆）。
- 回归测试 `font_scale_test.go`；编辑器双层对齐与多光标高亮探针全绿，`go build` / `go vet` / `go test ./...` 全绿。

**标签溢出与颜色联动修复（2026-12-30）**：实机截图反馈标签一多就显示不全、且执行区颜色消失。
- `tab_bar.go`：标签条改为 `container.NewHScroll(tb.box)` + 左右翻页按钮 + 固定「+ 新标签」按钮；`scrollBy` / `updateScrollButtons` / `ensureActiveVisible` 处理翻页与激活标签自动可见；标题截断 18 → 14 rune。
- `main_window.go`：单行工具栏改为左侧 `HScroll(toolbarActions)` + 右侧固定 `connArea`，避免连接选择器被挤出窗口。
- `conn_color_apply.go`：新增 `setActiveConn()` 统一入口，替换所有直接写 `activeConnID` 的位置（侧边栏选中、右键菜单、表预览、历史回填、下拉框、断开连接），确保每次切换都同步下拉框并调用 `applyConnColor()`。
- 回归测试 `tab_bar_scroll_test.go`（横向滚动 / 激活标签自动可见 / 侧边栏选色联动）；`go build` / `go vet` / `go test ./...` 全绿。

**标签文字与搜索条对齐修复（2026-12-31）**：v8 实机截图显示标签文字缩成「…」、结果区搜索控件上下错位。
- `tab_bar.go`：撤销 `label.Truncation = fyne.TextTruncateEllipsis`（Fyne 将开启截断的 Label MinSize 宽度压成单字符 + 省略号），改为预截断 14 rune + `bg.SetMinSize(96, 0)`。
- `main_window.go`：抽取 `resultSearchControls()`，三个搜索控件统一高度、零间距拼成一组，清空按钮改低重要度 `CancelIcon`；状态文字同高，消除错位与零散白框。
- 回归测试新增 `TestTabBarButtonTextVisible` / `TestResultSearchControlsAligned`。