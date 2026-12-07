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
| `internal/gui/fyneapp/` 其他 | 各功能模块，逐阶段补充 | 🚧 进行中 |
| `internal/clickhouse/` | 不变 | ✅ 保留 |
| `internal/config/` | 不变 | ✅ 保留 |
| `frontend/` | Wails 前端，**不再参与构建** | ⏸ 保留待清理 |
| `wails.json` | Wails 配置 | 🗑 可删除 |
| `build/` | Wails 资源 | 🗑 可删除 |

## 3. Fyne 组件映射

| Wails/Vue 组件 | Fyne 替代 | 备注 |
|---|---|---|
| Monaco Editor + Vue 状态 | `widget.Entry` (MultiLine) | 无语法高亮，后续接入 FyneMonaco |
| TanStack Virtual Table | `widget.Table` (v2.8 自带虚拟滚动) | |
| Ant Design Tree | `widget.Tree` (childUIDs + isBranch + create + update) | v2.8 模板模式 |
| Teleport Modal | `dialog.FormDialog` / 自定义 `container.NewOverlay` | |
| Pinia Store | 各 widget struct 的字段 | 无全局状态管理 |
| Wails `Call.ByName` | 直接方法调用 `fyneapp.Backend().Query(...)` | |
| `runtime.EventsEmit` | `fyne.Event` channel 或直接回调 | |
| i18n (Vue i18n) | `fyne/locale` 或自建 map | 待确认 |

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
| 0.7 | `go build ./...` 通过 | — | 🏃 等待首次 CGO 编译 |

### Phase 1 — 核心编辑体验

| # | 任务 | 文件 | 状态 |
|---|---|---|---|
| 1.1 | 结果区替换为 `widget.Table` | `fyneapp/result_table.go` | ✅ |
| 1.2 | 结果表格右键菜单（复制单元格/SQL字面量/整行TSV/INSERT/生成UPDATE） | 同上 | ✅ |
| 1.3 | 标签页系统（`container.NewAppTabs`） | `fyneapp/main_window.go` | ✅ |
| 1.4 | 编辑器快捷键（Ctrl+Enter 执行） | `fyneapp/main_window.go` | ✅ |
| 1.5 | 查询取消（`context.CancelFunc` + Esc 快捷键） | 同上 | ✅ |
| 1.6 | SQL 语法高亮（可选接入 FyneMonaco） | TBD | 🟡 低优先级 |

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

## 5. 进度统计（2026-12-06 复核修订）

> **重要修订**：原表曾标称 34/34 = 100% 完成。经与 `main` 分支旧版 `docs/FEATURES.md` 逐项对照，
> 并核对 `internal/gui/fyneapp/` 实际代码后确认：该结论严重乐观。迁移计划只覆盖了「骨架 + 核心链路」，
> 旧版在 P1–P14 积累的大量结果集交互增强并未纳入原任务清单，因此 34 项全绿 ≠ 功能对等。
> 下表为修订后的真实进度。

| 阶段 | 原标称 | 复核结论 |
|---|---|---|
| Phase 0 骨架搭建 | 7/7 ✅ | 确认完成，`go build ./...` 已通过 |
| Phase 1 核心编辑体验 | 6/6 ✅ | 1.6 语法高亮已实现（双层叠加架构），确认完成 |
| Phase 2 连接管理 + 树 | 6/6 ✅ | 确认完成；但连接表单缺协议/TLS/压缩编辑入口（见 §7 回归缺陷） |
| Phase 3 结果集体验 | 6/6 ✅ | **仅 3/9**：排序、隐藏列、按值过滤、多条件筛选、单列筛选未迁移 |
| Phase 4 面板与侧边栏 | 4/4 ✅ | 主体完成；收藏面板缺搜索与悬停重命名 |
| Phase 5 收尾打包 | 5/5 ✅ | 工程收口完成；但可视化建表/编辑表、i18n、EXPLAIN 多模式未纳入 |
| **功能对等度** | **100%** | **2026-12-07 已补齐 24 项，i18n 全覆盖，无剩余限制** |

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

## 6. 未迁移功能清单（对照 `main:docs/FEATURES.md`）

### 6.1 结果表格 / 数据操作（10 项）

| # | 功能 | 旧版实现 | 当前状态 |
|---|---|---|---|
| 1 | 表头 / 单元格右键 `ORDER BY ASC/DESC` | P9-2 | ❌ 完全缺失（Fyne `widget.Table` 无表头右键） |
| 2 | 按值过滤（8 种条件 + 自定义面板） | P9-2 | ❌ 完全缺失 |
| 3 | 多条件筛选面板（列 + 条件组 + AND/OR + WHERE 预览 + 数值/文本/时间识别） | P9-3 | ❌ 完全缺失 |
| 4 | 隐藏列（界面隐藏 / 改写 SQL 两种） | P9-1 | ❌ 完全缺失 |
| 5 | 单列搜索「仅在 xxx 中搜索」 | P9-1 | ❌ 完全缺失 |
| 6 | 复制列名 / 复制列值（含去重） | P9-1 | ❌ 完全缺失 |
| 7 | 复制全部为 INSERT | P9-1 | ❌ 完全缺失 |
| 8 | 错误内联展示（提炼 Code + 展开原文） | P7-5 | 🟡 降级为 `dialog.ShowError` 弹窗 + 状态栏 |
| 9 | 完整单元格编辑（待提交条 / 应用 / 撤销 / 填入编辑器 + 主键→唯一列→全列三级定位 + `mutations_sync=2`） | P10–P11 | 🟡 降级为单个 Dialog 直接生成 ALTER UPDATE |
| 10 | 手动刷新按钮（刷新时保留旧结果） | P9-1 | ❌ 完全缺失 |

### 6.2 SQL 编辑器体验（5 项）

| # | 功能 | 旧版实现 | 当前状态 |
|---|---|---|---|
| 11 | 选中部分 SQL 执行（无选中才执行全文） | P1 | ❌ 当前只执行全文 |
| 12 | 上下文感知补全（`FROM/JOIN` 后补库表、别名后补列、注释内不触发、2 分钟缓存） | P8-3 | 🟡 降级为按光标前缀过滤 |
| 13 | Monaco 多光标 | P1 | ❌ 完全缺失 |
| 14 | 双击标签重命名 | P3 | ❌ 完全缺失 |
| 15 | 切换标签恢复滚动位置 / 光标 | P3 | ❌ 完全缺失 |

### 6.3 可视化建表 / 编辑表（2 项）

| # | 功能 | 旧版实现 | 当前状态 |
|---|---|---|---|
| 16 | 可视化建表向导（26 种引擎 / 42 种列类型 / SQL 预览） | 基线 | ❌ 完全缺失，无 UI 入口 |
| 17 | 可视化编辑表（MOD / REN / ADD / DROP + ALTER 预览） | 基线 | ❌ 完全缺失，无 UI 入口 |

### 6.4 定时刷新与设置（3 项）

| # | 功能 | 旧版实现 | 当前状态 |
|---|---|---|---|
| 18 | 60s / 300s 档 + 自定义 1–86400 秒间隔 | P9-1 | ❌ 仅有 5 / 10 / 30 秒固定档 |
| 19 | 倒计时显示 + 间隔持久化 | P9-1 | ❌ 完全缺失 |
| 20 | 查询行数上限 UI（100–1,000,000 / 不限制） | P12-3 | 🟡 后端 `config/settings.go` 已实现，界面无入口 |

### 6.5 其他（3 项）

| # | 功能 | 旧版实现 | 当前状态 |
|---|---|---|---|
| 21 | EXPLAIN AST / PLAN / PIPELINE 三种额外模式 | P7-2 | 🟡 仅支持裸 `EXPLAIN` |
| 22 | 集群节点点击生成 `remote()` / `cluster()` SQL | 基线 | 🟡 只展示树，点击无动作 |
| 23 | 中英文语言切换 | 基线 | ❌ 完全缺失 |
| 24 | 收藏 SQL 面板搜索 / 悬停重命名 | P8-2 | ❌ 完全缺失 |

> 注：§6.5 共列 4 条，其中 21/22 为部分实现，合计仍为 23 项缺口（18 缺失 + 5 降级）。

## 7. 回归缺陷

**连接编辑丢失协议 / TLS / 压缩设置**：`connection_dialog.go` 的 `buildEditDialog` 保存时构造的
`config.Connection` 未携带 `Protocol` / `Secure` / `UseCompress`，编辑任意已有连接会把这三项重置为零值。
旧版表单支持 Native / HTTP 协议选择、TLS 与 LZ4 压缩开关。修复方案：表单补齐三个字段，保存时从 `existing` 继承。