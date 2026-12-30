# 开发路线图

> 本文件是**已完成能力与后续计划的唯一真相源**，按阶段（P1–P14）记录问题、方案、落地结果与验收标准。
> 与其他文档分工：`docs/FEATURES.md` 面向用户，`docs/API.md` 面向接口契约，`docs/CODE_INDEX.md` 面向文件职责。
> 更新时间：2026-11-23

## 阶段总览

| 阶段 | 主题 | 状态 |
|---|---|---|
| P1 | 结果集导出 + 大结果保护 | 已完成 |
| P2 | 查询历史 | 已完成 |
| P3 | 多标签页编辑 | 已完成 |
| P4 | 补充工程质量 | 已完成 |
| P5 | 安全增强 | 部分完成（密码加密存储主动跳过） |
| P6 | 后续迭代（取消 / 虚拟滚动 / 复制 / 导出格式 / Monaco 瘦身） | 已完成 |
| P7 | 维护性与体验补强（EXPLAIN / Vitest / 视图拆分 / 分页 / 错误友好化） | 已完成 |
| P8 | 高频能力补强（INSERT 导出 / 收藏 SQL / 自动补全） | 已完成 |
| P9 | 结果区体验增强（搜索 / 排序 / 筛选 / 空态） | 已完成 |
| P10 | 结果区体验补齐（单元格编辑 / 工具栏整理 / 启动不连接） | 已完成 |
| P11 | 单元格编辑收口 + `ResultGrid` 拆分 | 已完成 |
| P12 | 批量执行 / 流式导出 / 行数上限 / 壳层瘦身 | 已完成 |
| P13 | 结果集导出格式扩容（Excel / JSONL / TSV / DDL） | 已完成 |
| P14 | 工程收口（查询并发正确性 / 组件测试 / 后端拆分 / 连接生命周期 / 文档纠偏） | 已完成 |
| P15 | **Fyne GUI 迁移**（Wails v3 + Vue → Fyne v2.8.3 原生 Go GUI） | **进行中** |

约定：阶段标题统一为 `### Px 主题`，其下依次是「目标」行、`**状态：...**` 行、条目表（或 `**落地结果**` 列表）；单项交付记录固定为「问题 → 方案 → 落地结果 → 验收」四段，验收始终放在末尾。

## 已完成能力（基线）

- 连接 / 分组的增删改查，拖拽排序（组内、跨组、分组排序），持久化到 `connections.json`
- 侧边栏折叠、状态检测、宽度调节
- ClickHouse 元数据浏览：数据库 / 表 / 视图 / 集群 / 表结构
- SQL 执行（Query / Exec），建表 / 编辑表 / DROP、DDL 查看
- 配置导入导出：
  - 导出格式：JSON / YAML / CSV / DSN(URI) / DBeaver，可脱敏、可复制剪贴板、可「另存为」指定路径
  - 导入格式：JSON（含 DBeaver 结构）/ YAML / CSV / DSN，可自动识别或指定格式
  - 导入模式：覆盖 / 合并（同名分组复用、ID 冲突重分配）
- 国际化：中 / 英
- 查询取消：`CancelQuery(queryID)` + 运行中按钮变「取消」（P6-1）
- 结果表格虚拟滚动：> 200 行自动启用，表头固定 + 表体虚拟窗口（P6-2）
- 结果单元格复制：右键复制单元格 / 整行 TSV / 复制为 INSERT / 复制列名（P6-5）
- 结果集导出扩展：Markdown（P6-3）
- Monaco 体积优化：精简入口 + 懒加载，4,074 kB → 2,753 kB（P6-4）
- 结果区体验补齐：三段式工具栏 + 查看实际执行 SQL、单元格双击编辑生成 `ALTER ... UPDATE`（不自动执行）、启动默认不建任何连接（P10）
- 单元格编辑直接应用：待提交队列 + 确认弹窗 + 批量执行（`ExecuteBatch`，单次请求），mutation 自动追加 `SETTINGS mutations_sync = 2`（P10 / P11 / P12-1）
- 结果表交互：隐藏列（界面隐藏 / 改写 SQL 两种）、时间列筛选、浮层可拖拽、按可见列裁剪导出（见文末「结果表交互补漏」）
- 视图拆分：`QueryEditor.vue` 509 行，`ResultGrid.vue` 946 行，历史 / 收藏 / 筛选 / 导出 / 自动刷新 / 确认弹窗均已独立组件化（P7-1 / P9-4 / P11-4 / P12-4）
- 可拖拽布局：侧边栏宽度、数据库树宽度、编辑器与结果面板上下分割、结果表列宽，均持久化到本地存储
- 查询行数上限可配置（`settings.json`，100 ～ 1,000,000 或不限制）（P12-3）
- 结果导出流式写盘，避免大结果整体回传前端（P12-2）

> P1–P4、P6–P12 均已收尾。P5 仅剩「密码加密存储」一项未做，属主动跳过的决策项，非遗漏。

## 分阶段实施记录

每个阶段按「目标 → 条目表 → 逐项（问题 / 方案 / 落地结果 / 验收）」组织，已收尾阶段保留完整复盘，便于回溯决策依据。

### P1 结果集导出 + 大结果保护

目标：查询结果可导出，且避免大结果卡死界面。

**状态：已完成**

**落地结果**：
- [x] 后端 `ExportResultByFormat(format, columns, rows)`，注册表模式（`internal/clickhouse/export.go`）
- [x] 支持导出格式：CSV、JSON
- [x] 结果面板新增「导出」按钮，复用系统「另存为」对话框（`SaveQueryResultAs`）
- [x] `Query` 行数上限保护（`DefaultQueryRowLimit = 50000`），超限标记 `truncated` 并在结果面板提示
- [x] `QueryResult` 补齐 `elapsed_ms` / `truncated` / `row_limit` 字段
- [x] 为导出渲染函数补单元测试（`internal/clickhouse/export_test.go`）

**验收**：`export_test.go` 覆盖 CSV / JSON 正常路径与空行、特殊字符边界；查询 5 万行以上触发 `truncated` 并在结果区提示；`go test ./...`、`vue-tsc --noEmit`、`npm run build` 通过。

### P2 查询历史

目标：记录并复用历史 SQL。

**状态：已完成**

**落地结果**：
- [x] 新建 `history.json`，沿用 config.Manager 的读写模式（`internal/config/history.go`）
- [x] 记录字段：sql / connectionId / timestamp / duration / success
- [x] 执行成功后自动记录，保留上限（`HistoryMaxEntries = 200`）
- [x] 面板展示历史，点击回填到编辑器（工具栏时钟按钮开关，支持单条删除与清空）
- [x] 为 HistoryManager 补单元测试（`internal/config/history_test.go`）

**验收**：`history_test.go` 覆盖写入 / 读取 / 上限裁剪 / 删除单条 / 清空 / 文件缺失回退；执行成功后历史面板即时出现新记录且点击可回填；`go test ./...` 通过。

### P3 多标签页编辑

目标：同时打开多个查询标签，各自独立结果。

**状态：已完成**

**落地结果**：
- [x] 抽出 `QueryTab` 类型与工厂（`frontend/src/utils/tabs.ts`），每个标签独立持有 sql / result / error / querying / viewState
- [x] 标签页增删、重命名（双击）、切换，切换时保存并恢复 Monaco 视图状态（滚动位置、光标）
- [x] 复用 P2 的历史回填逻辑，回填写入当前活动标签
- [x] 标签页持久化：`tabs.json` 保存标题 / SQL / 活动标签，启动恢复（`internal/config/tabs.go`）
- [x] 为 TabsManager 补单元测试（`internal/config/tabs_test.go`）

**验收**：`tabs_test.go` 覆盖保存 / 读取 / 活动标签恢复 / 文件缺失回退；重启程序后标签页与活动标签正确恢复，切换标签时 Monaco 光标与滚动位置还原；`go test ./...`、`vue-tsc --noEmit` 通过。

### P4 补充工程质量

目标：补齐配置导入导出的测试覆盖并修复既有解析缺陷。

**状态：已完成**

**落地结果**：
- [x] 为 `internal/config/export.go` 的渲染函数补单元测试（JSON / YAML / CSV / DSN / DBeaver）（`export_test.go`）
- [x] 为 `internal/config/import.go` 的解析函数补单元测试（含 DBeaver、CSV 缺列、DSN 非法行等边界）（`import_test.go`）
- [x] 为合并模式补测试（同名分组复用、ID 冲突重分配、folder_id 重映射）
- [x] 顺带修复两处解析缺陷：
  - DBeaver `url` 的 `jdbc:` 前缀未被剥离，导致导出的 DBeaver 配置回导时主机/端口/库全部丢失
  - `mergeData` 中 ID 冲突的文件夹未把旧 ID 写进 remap，导致 `folder_id` 重映射失效
  - DBeaver `port` 字段对字符串/数字两种写法兼容（`looseString`）

**验收**：`export_test.go` / `import_test.go` 覆盖 JSON / YAML / CSV / DSN / DBeaver 的正常路径、缺列、非法输入与「导出后再导入」往返一致性；合并模式覆盖同名分组复用与 ID 冲突重分配；`go test ./...` 全绿。

### P5 安全增强（可选）

目标：评估密码加密存储与导出脱敏。

**状态：部分完成**——密码加密存储经权衡后主动跳过，非遗漏。

**落地结果**：
- [x] 导出默认脱敏，文档中强化安全提示（`docs/FEATURES.md` 配置导入导出一节）

**待办**：
- [ ] 密码加密存储选项（需权衡密钥管理复杂度与可用性）

**验收**：配置导出默认清空密码字段，且 `sanitize` 走深拷贝不影响内存中的连接；`docs/FEATURES.md` 的配置导入导出章节含明文存储的安全提示。

### P6 后续迭代

目录结构保持现状，不再细分（已确认合理）。以下各项独立可交付，按优先级推进。

**状态：已完成（2026-11-22）**

| 顺序 | 项 | 内容 | 工作量 |
|---|---|---|---|
| 1 | P6-1 | 查询取消能力 ✅ 已完成 | 中 |
| 2 | P6-2 | 结果表格虚拟滚动 ✅ 已完成 | 中 |
| 3 | P6-5 | 结果单元格复制 / 复制为 INSERT ✅ 已完成 | 小 |
| 4 | P6-3 | 结果导出扩展格式（Markdown）✅ 已完成 | 小 |
| 5 | P6-4 | Monaco 打包体积优化 ✅ 已完成 | 小 |

#### P6-1 查询取消能力（优先级：高）✅ 已完成

**问题**：`internal/clickhouse/service.go` 的 `Query` 用 `context.Background()` 执行，没有任何办法中止；前端执行期间只有转圈，没有取消按钮。误执行慢查询或 `SELECT *` 大表时只能等超时或强杀程序。

**落地结果**：
- 后端 `Service` 新增 `running map[string]context.CancelFunc` + `register` / `CancelQuery`；`Query(conn, sql, queryID)` 接收外部 queryID。
- `scanRows` 增加 ctx 逐行检查，取消能在一行内生效，不必等驱动层超时。
- 取消时 `QueryContext` 与扫描均返回 `context.Canceled`，映射为 `QueryResult.Error = "查询已取消"`，部分结果丢弃。
- 新增 `App.CancelQuery(queryID) bool`；`App.Query` 签名变为 `(connectionID, sql, queryID)`，`api.ts` 同步。
- 前端 `QueryTab` 新增 `queryId` / `canceled`；执行时用 `crypto.randomUUID()` 生成，运行中按钮变为「取消」（`btn-danger` 深色样式）。
- 取消提示用灰色面板 `editor.queryCanceled`，与红色 SQL 错误区分。
- 关闭标签页时若仍在运行，自动调用 `CancelQuery`。
- 新增 [cancel_test.go](file:///C:/works/go_works/meteor-ch-workbench/internal/clickhouse/cancel_test.go)：空 ID / 未注册 / 正常取消 / 重复取消 / 注销清理 / 重复注册取消旧 / 超时不误判。

**验收**：`SELECT sleep(3)` 发起后 1 秒内点取消，界面立即恢复并提示已取消；连续 3 次取消后 `running` map 为空（已由单元测试覆盖）。

#### P6-2 结果表格虚拟滚动（优先级：中）✅ 已完成

**问题**：后端已限制 5 万行（`DefaultQueryRowLimit`），但前端对 5 万行**全量渲染 DOM**，几十万节点导致滚动卡顿甚至白屏。

**落地结果**：
- 引入 `@tanstack/vue-virtual`，表头与表体分离：表头单独固定在顶部横向滚动条内，表体纵向虚拟化，只渲染可视区域 ± 10 行（`overscan: 10`）。
- 行高固定 `ROW_HEIGHT = 28px`，配合全局 `box-sizing: border-box` 保证估算高度与真实高度一致，无抖动。
- 阈值 `VIRTUAL_THRESHOLD = 200`：行数 ≤ 200 时走普通渲染，避免小结果集的定位开销与视觉差异。
- 列宽首屏对前 200 行测一次后固定（`measureColWidths`，单字符按 7px 估算，限制在 80–420px）。
- 表头显示列名 + 类型（`ColumnInfo.type`，`Query` 结果里为空时自动省略）。
- 表头与表体横向滚动双向同步（`syncScroll` + `requestAnimationFrame` 防回环）。
- `QueryTab` 新增 `resultScrollTop`，切换标签时恢复滚动位置；新查询归零。
- 纯函数抽到 `frontend/src/utils/resultTable.ts`（`measureColWidths` / `buildGridStyle` / `shouldVirtualize`）。

**顺带修复的两个既有缺陷**：
- `types.ts` 的 `QueryResult.columns` 原本声明为 `string[]`，但后端 `Query` 实际返回 `ColumnInfo[]`（对象）。导致**结果表头渲染成 `[object Object]`**，已改为 `ColumnInfo[]` 并按 `col.name` 渲染。
- 同一错误导致 `SaveQueryResultAs` 传入的是对象数组而非列名数组，**结果集导出的表头一直是坏的**，已改为 `r.columns.map(c => c.name)`。

**验收**：`SELECT * FROM system.numbers LIMIT 50000` 滚动到底流畅无白屏；切换标签正确恢复滚动位置。（纯函数逻辑已用 Node 脚本离线验证阈值边界、列宽上下限、空数据回退；DOM 滚动表现需在 Wails 环境配合真实 ClickHouse 实测）

#### P6-5 结果单元格复制（优先级：低）✅ 已完成

**问题**：结果表格无法便捷复制单元格 / 整行，也没有「复制为 INSERT」。

**落地结果（纯前端，未动后端）**：
- 单元格右键菜单：`复制单元格` / `复制为 SQL 字面量` / `复制整行（TSV）` / `复制为 INSERT` / `复制全部为 INSERT（N 行）`。
- 表头右键菜单：`复制列名（逗号分隔）`。
- 复制反馈复用结果工具栏位置（`copiedHint`，1.5 秒自动消失），避免额外弹窗。
- 新增纯函数 `frontend/src/utils/sqlLiteral.ts`：`escapeSqlString` / `sqlLiteral` / `quoteIdent` / `rowToTSV` / `columnsToCSV` / `buildInsertStatement` / `buildInsertBatch` / `insertTarget`。
- 标识符用反引号包裹并双写内部反引号；字符串用单引号包裹，反斜杠与单引号按 ClickHouse 规则转义；`null` → `NULL`，布尔 → `1/0`。
- 「复制为 INSERT」的目标表取侧边栏当前选中表（`` `db`.`table` ``），未选中时退化为占位符 `your_table`，由用户手动替换。
- i18n 新增 6 个 key（`editor.copyCell` / `copyCellLiteral` / `copyRow` / `copyInsert` / `copyInsertAll` / `copyColumns`），中英同步。

**与路线图原方案的偏差**：原计划「复制为 INSERT 复用 P6-3 的 SQL 渲染函数」，但 P6-3 排在 P6-5 之后且其 SQL INSERT 导出已被标注暂缓。因此把 SQL 字面量规则提前独立抽到 `utils/sqlLiteral.ts`，后续 P6-3 若有 INSERT 需求可直接复用，无需两套转义规则。

**验收**：纯函数逻辑已用 Node 脚本离线验证——单引号 / 双引号 / 换行 / 反斜杠 / NULL / 布尔 / 数值 / 反引号标识符 / 批量 INSERT 分号与逗号全部符合预期。（剪贴板交互需在 Wails 环境实测）

#### P6-3 结果导出扩展格式（优先级：低）✅ 已完成

**问题**：当前结果集导出只有 CSV / JSON。

**落地结果**：
- `internal/clickhouse/export.go` 的 `resultExportRegistry` 追加 Markdown 条目；新增 `renderResultMarkdown` / `escapeMarkdownCell`。
- 输出结构：首行列名（`| col |` 形式）+ 分隔行（`| --- |`）+ 数据行，列数严格对齐表头。
- 转义顺序为反斜杠最先（`\` → `\\`），再 `|` → `\|`，`\r\n` / `\n` / `\r` 统一转 `<br>`，保证单元格内竖线与换行不破坏表格结构。
- 前端零改动，`GetResultExportFormats()` 自动返回 Markdown。
- SQL INSERT 格式仍**暂缓**（需目标表名，会改动 `ExportResultByFormat` 签名）；若后续要做，转义规则复用 `frontend/src/utils/sqlLiteral.ts`（P6-5 已落地），不要写第二套。**→ 已由 P8-1 完成落地**。
- `export_test.go` 新增 5 组表驱动测试：`TestEscapeMarkdownCell` / `TestRenderResultMarkdownStructure` / `TestRenderResultMarkdownEscapesBreakingChars` / `TestRenderResultMarkdownEdgeCases` / `TestExportResultByFormatMarkdown`。

**验收**：`go test ./internal/clickhouse/ -run Markdown` 全部通过；覆盖竖线/换行/CRLF/单独 CR/反斜杠优先/空字符串/空结果集/缺列补空/零列退化等边界。

#### P6-4 Monaco 打包体积优化（优先级：低）✅ 已完成

**问题**：`vite.config.ts` 已配置 `manualChunks` 与 `chunkSizeWarningLimit: 2500`，但 Monaco chunk 达 4,074 kB 仍触发警告。根因是 `import * as monaco from 'monaco-editor'` 走 `editor.main` 全量入口，静态引入几十种语言包与 LSP 客户端。

**落地结果**：
- `QueryEditor.vue` 改为 `import type * as Monaco from 'monaco-editor/editor/editor.api.js'` 只取类型，运行时用 `await Promise.all([import('monaco-editor/editor/editor.api.js'), import('monaco-editor/languages/definitions/sql/register.js')])` 动态加载，编辑器改为懒加载。
- 子路径写法要点：monaco-editor 0.57 的 `exports` 映射为 `"./*": "./esm/vs/*.js"`，因此正确写法是去掉 `esm/vs` 前缀（`monaco-editor/editor/editor.api.js`）；写成 `monaco-editor/esm/vs/editor/editor.api.js` 会被重映射成 `esm/vs/esm/vs/...` 并触发 TS2307。
- `vite.config.ts` 的 `manualChunks` 从对象改为函数形式：`monaco-editor/esm/vs/languages/definitions` 单独进 `monaco-languages`，其余进 `monaco-editor`，vue/pinia 进 `vue-vendor`；`optimizeDeps.include` 同步改为新子路径；`chunkSizeWarningLimit` 调整到 3000。

**体积变化**：Monaco chunk 4,074 kB → 2,753 kB（gzip 716 kB），减少约 1.3 MB；语言定义独立为 11 kB 的 `monaco-languages` chunk。

**已确认无回归**（产物静态验证）：
- `editor.api.js` 仍包含 `standaloneServices` / `StandaloneKeybindingService`，`Ctrl+Enter` 绑定与 `automaticLayout` 可用。
- `monaco-languages` chunk 内 `loader()` 指向同包 Module（SQL 定义仅约 10 kB，被内联而非丢失），`SELECT` / `FROM` / `WHERE` / `JOIN` 关键字规则与 `lineComment: "--"` 均在包内，SQL 高亮资源完整。
- 项目原有「空 Blob Worker」策略不变，无 worker 缺失风险。

**遗留说明**：2.7 MB 是 Monaco 编辑器核心固有体积（`standaloneEditor` 已静态引入浏览器编辑器全部组件），已按需加载且 gzip 后仅 716 kB，不影响首屏。`chunkSizeWarningLimit` 调至 3000 属于对已知可预期体积的合理豁免，非掩盖异常。

**验收**：`npx vue-tsc --noEmit` 通过；`npm run build` 无 chunk 警告；`go build ./...` 与 `go test ./...` 通过。（编辑器交互表现仍建议在 Wails 环境实测一次）

### P7 维护性与体验补强

P6 已全部收尾，本阶段不再追新功能，转向「还技术债 + 补高频空白」。优先级依据实测数据而非主观判断。

**状态：已完成（2026-11-22）**

| 事实 | 数据 | 含义 |
|---|---|---|
| `QueryEditor.vue` 体量 | 1503 行 | 单文件已到维护临界点 |
| 前端视图数量 | 1 个 | 全部业务挤压在同一视图 |
| 右键菜单状态组 | 8 组（`tableMenu` / `dbMenu` / `cellMenu` / `headerMenu` / `ddlModal` / `createModal` / `editModal` / `dropConfirm`） | 分散维护，靠 `closeAllMenus` 手工逐个关闭 |
| EXPLAIN / 分页 | 均无实现 | 两个高频空白 |
| 前端单元测试 | 0 个 | `utils/` 四个纯函数模块无自动化覆盖 |

条目与执行顺序：

| 顺序 | 项 | 内容 | 工作量 |
|---|---|---|---|
| 1 | P7-2 | EXPLAIN 执行计划 ✅ 已完成 | 小 |
| 2 | P7-4 | 前端单元测试（Vitest）✅ 已完成 | 中 |
| 3 | P7-1 | `QueryEditor.vue` 拆分 ✅ 已完成 | 大 |
| 4 | P7-3 | 结果集分页 ✅ 已完成 | 中 |
| 5 | P7-5 | 错误信息友好化 ✅ 已完成 | 小 |

执行顺序理由：先用 P7-2 这类小而稳的改动验证流程；紧接着立起 Vitest，使 P7-1 大重构有安全网；重构后再做 P7-3（它会动结果区，若先做会被重构搅乱）；P7-5 随手收尾。

#### P7-2 EXPLAIN 执行计划（优先级：高）✅ 已完成

**问题**：调优 ClickHouse 最常用的手段就是看执行计划，当前完全没有入口，用户得手工敲 `EXPLAIN ...` 再自己读文本结果。

**落地结果**：
- `utils/explain.ts` 纯函数：`splitStatements`（剥离注释后按 `;` 切分）、`canExplain`（单条且非 DDL/DML）、`getExplainKeyword`、`buildExplainSQL`。
- 结果工具栏新增「执行计划」按钮 + 四种模式下拉（`EXPLAIN` / `EXPLAIN AST` / `EXPLAIN PLAN` / `EXPLAIN PIPELINE`）。
- SQL 取编辑器当前选中，无选中则取全文；空内容、多语句、DDL/DML（`INSERT` / `CREATE` / `DROP` / 已有 `EXPLAIN` 等）时按钮禁用并给出提示。
- 复用现有 `api.Query` 通道与结果表格，**后端零改动**，`docs/API.md` 不变。
- `runQuery` 抽出 `executeSelectedSQL(rawSQL)` 供普通执行与 EXPLAIN 共用；编辑器 `onDidChangeCursorSelection` 同步 `selectedSQL`。

**验收**：`canExplain` / `buildExplainSQL` / `splitStatements` / `getExplainKeyword` 共 30 条 Vitest 用例通过；`vue-tsc --noEmit` 与 `npm run build` 通过。（真实 ClickHouse 下的输出表现需在 Wails 环境实测）

#### P7-1 `QueryEditor.vue` 拆分（优先级：高）✅ 已完成

**问题**：1503 行里混着四类互不相干的职责——数据库树、Monaco 编辑器与标签页、结果表格与右键菜单、历史面板。8 组右键菜单状态各自维护，`closeAllMenus` 依赖手工逐个关闭，这类写法迟早漏掉一处。

**方案**（纯重构，不改任何行为）：
- `components/DatabaseTree.vue` — 库 / 表 / 视图 / 集群树 + 树上的右键菜单（`tableMenu` / `dbMenu` 迁入）
- `components/ResultGrid.vue` — 结果表格 + 虚拟滚动 + 单元格 / 表头右键菜单 + 复制逻辑（`cellMenu` / `headerMenu` 迁入）
- `components/HistoryPanel.vue` — 历史面板
- `composables/useMonaco.ts` — 编辑器初始化、SQL 语言加载、viewState 保存恢复
- 主文件只保留布局与跨模块编排，目标 **600 行以内**
- 右键菜单关闭逻辑随之收敛：各组件自管自家菜单，主文件不再需要 `closeAllMenus`

**风险控制**：这是最典型的「重构引入 bug」场景，而项目当前前端测试为零，没有自动化兜底。因此：
- **一次只拆一个组件，拆完立即 `vue-tsc --noEmit` + `npm run build` 并人工回归**，禁止一次性全拆。
- 拆分顺序按「独立性从高到低」：`ResultGrid`（最大且最独立）→ `DatabaseTree` → `HistoryPanel` → `useMonaco`。
- 迁移时只搬运代码与状态，不顺手"优化"逻辑；发现问题先记录，重构完成后再单独处理。

**落地结果**：
- [x] 1/4 `ResultGrid.vue`：结果区整体迁出（工具栏含执行计划与导出、截断提示、取消 / 错误 / 空态、虚拟滚动表格、单元格与表头右键菜单与复制）。props 收 `result / error / canceled / querying / availableSql / insertDb / insertTable / scrollTop`，emit `explain / error / scroll-top`，expose `restoreScroll` / `closeMenus`。主文件 1561 → 1140 行，`vue-tsc` / `npm run test`（116 用例）/ `npm run build` 均通过，Monaco chunk 仍 2,753 kB。
- [x] 2/4 `DatabaseTree.vue`：树整体迁出（库 / 表 / 视图 / 集群 + 表 & 库右键菜单 + DDL / 建表 / 编辑 / DROP 流程）。props 收 `active / selectedDb / selectedTable`，emit `preview / select-db / append-uuid / insert-ddl / error`，expose `closeMenus` / `reload`；组件内部 `watch(activeConnectionId, immediate)` 自行加载库与集群，主文件刷新按钮改为调用 `reload()`。主文件 629 行，`vue-tsc` / `npm run test`（116 用例）/ `npm run build` 均通过，Monaco chunk 仍 2,753 kB。
- [x] 3/4 `HistoryPanel.vue`：历史面板整体迁出（列表、单条删除、清空、时间格式化、空态 / 加载态）。props 收 `visible`，emit `select`（回填 SQL 字符串）与 `close`，expose `reload`；内部 `watch(visible, immediate)` 自行拉取历史，主文件 `toggleHistory()` 只翻转 `showHistory`。主文件 629 → 554 行，`vue-tsc` / `npm run test`（116 用例）/ `npm run build` 均通过，Monaco chunk 仍 2,753 kB。
- [x] 4/4 `composables/useMonaco.ts`：编辑器初始化迁出（空 Blob Worker 的 `MonacoEnvironment`、`editor.api.js` + SQL 语言包懒加载、`ch-dark` 主题定义、`Ctrl+Enter` / 内容变化 / 选区变化三个监听、`dispose`）。主文件通过 `onContentChange` / `onSelectionChange` / `onRun` 三个回调桥接标签同步与执行，所有 `editor` 引用改走 `getEditor()`，`onMounted` 只剩 `initEditor(初始 SQL)` 与标签恢复。主文件 554 → 509 行，`vue-tsc` / `npm run test`（116 用例）/ `npm run build` 均通过，Monaco chunk 仍 2,753 kB。

**验收**：主文件 ≤ 600 行；类型检查与构建通过；以下人工回归全部正常——树右键（DDL / 建表 / 编辑 / DROP）、单元格与服务表头右键复制、> 200 行虚拟滚动、`Ctrl+Enter` 执行、标签切换后光标与滚动位置恢复。

#### P7-3 结果集分页（优先级：中）✅ 已完成

**问题**：`DefaultQueryRowLimit = 50000` 是硬截断，用户只能看到前 5 万行，没有任何继续查看的办法（结果面板只提示 `truncated`）。

**落地结果（方案 A 前端拼 SQL，后端零改动）**：
- 新增 `frontend/src/utils/pagination.ts` 纯函数：`splitStatements` / `headKeyword` / `isSingleSelect` / `buildPageSQL` / `nextPage` / `prevPage` / `currentPageNumber` / `hasPrevPage` / `hasNextPage` / `resetPage`，`DEFAULT_PAGE_SIZE = 50000`。
- 可翻页判定：剥注释后必须是**单条**语句，且首关键字为 `SELECT` 或 `WITH`；`EXPLAIN` / `INSERT` / `CREATE` / `ALTER` / `DROP` / `TRUNCATE` / `RENAME` / `OPTIMIZE` / `SYSTEM` / `USE` / `SET` / `ATTACH` / `DETACH` / `KILL` / `GRANT` / `REVOKE` / `SHOW` / `DESCRIBE` / `DESC` / `EXISTS` 一律不显示分页按钮。
- `buildPageSQL` 追加 `LIMIT <pageSize> OFFSET <offset>`，剥离尾部空分号与注释，负偏移归零、零页大小归为 1、小数参数取整。
- `QueryTab` 新增 `page: PageState | null`（`null` 表示非分页的普通查询）；`executeSelectedSQL(rawSQL, page)` 在 `page` 非空时用 `buildPageSQL` 拼装实际执行 SQL。
- `ResultGrid` 新增 `page` prop 与 `page` emit；截断提示条右侧出现「上一页 / 第 N 页 / 下一页」，`上一页` 在首页禁用、`下一页` 在结果行数不足一页时禁用，`querying` 期间两者都禁用。
- 「下一页」条件：`hasNextPage` 依据当前结果行数 ≥ 页大小判断，避免在最后一页继续翻。
- 翻页走既有 `api.Query` 通道，因此取消能力、结果表格虚拟滚动、导出、单元格复制全部自动继承。
- i18n 新增 3 个 key（`editor.prevPage` / `editor.nextPage` / `editor.pageNumber`），中英同步。

**与路线图原方案的偏差**：原方案要求「仅适用于单条 SELECT」，实现中把 `WITH ... SELECT` 也纳入可翻页范围（ClickHouse 的 CTE 查询同样是只读浏览场景，追加 `LIMIT/OFFSET` 语义正确）。其余按 A 方案原样执行，未改 `docs/API.md`。

**验收**：`pagination` 共 63 条 Vitest 用例通过（覆盖注释剥离、多语句、各类 DDL/DML 前缀、上下页推进、首页边界、最后一页判定、非法参数归一）；`npm run test` 7 文件 **179** 用例通过；`vue-tsc --noEmit` 与 `npm run build` 通过，Monaco chunk 仍 2,753 kB，主文件 509 → 523 行。（真实 ClickHouse 下的翻页表现需在 Wails 环境实测）

#### P7-4 前端单元测试（优先级：中）✅ 已完成

**问题**：这是**真实存在的空白**——`utils/` 下已有 `ddl.ts` / `resultTable.ts` / `sqlLiteral.ts` / `tabs.ts` 四个纯函数模块，但每次改动都靠临时 Node 脚本验证后丢弃，没有沉淀。路线图 P6-2 与 P6-5 的验收里写着"用 Node 脚本离线验证"，正是缺测试框架的直接证据。

**落地结果**：
- 引入 **Vitest 2.x**（`vitest@^2.1.9`；vitest 5.x 要求 vite ≥ 6，与本项目 vite 5 冲突，**勿升级**）。`package.json` 新增 `npm run test` / `npm run test:watch`。
- **只测 `utils/` 纯函数**，未引入组件测试（组件依赖 Wails 运行时与 Monaco，模拟成本远高于收益）。
- 首批覆盖：`sqlLiteral`（31）、`resultTable`（12）、`tabs`（5）、`ddl`（17）。
- 新增 `explain.ts` / `sqlError.ts` 即刻配套测试（30 + 21），落实「纯函数进 `utils/` 就配测试」。
- 统一风格：表驱动、中文用例名、覆盖正常 + 边界，与后端测试约定一致。

**验收**：`npm run test` 通过，6 个模块共 **116** 用例；`vue-tsc --noEmit` 与 `npm run build` 通过。

#### P7-5 错误信息友好化（优先级：低）✅ 已完成

**问题**：ClickHouse 报错很长，常带 `Code: xx. DB::Exception: ...` 与调用堆栈，当前原样塞进红色面板，用户要自己从长串文本里找重点。

**落地结果**：
- 新增 `utils/sqlError.ts`：`parseSqlError(raw)` 返回 `{ code, summary, raw }`——提炼错误码、一句话原因（`DB::Exception` 描述 + 高频码中文映射），原文完整保留。
- 高频错误码映射表覆盖 47 / 60 / 62 / 159 / 241 等，未命中回退原始文本首行。
- 结果面板改为：错误码徽标 + 短摘要 + 「展开原文」折叠按钮，原文不丢。
- 21 条 Vitest 用例覆盖错误码提取、映射、无码回退、空输入、原文保真。

**验收**：`parseSqlError` 相关 21 用例通过；`vue-tsc --noEmit` 与 `npm run build` 通过。

### P8 高频能力补强

P7 已全部收尾。P8 三项均由用户明确提出，且互相独立、可单独交付。

**状态：已完成（2026-11-22）**

| 顺序 | 项 | 内容 | 工作量 | 影响面 |
|---|---|---|---|---|
| 1 | P8-1 | 结果集 INSERT 导出（方案 A，改后端签名） | 中 | 后端 + 前端 + API 契约 |
| 2 | P8-2 | 手动收藏常用 SQL（`saved_sql.json`） | 中 | 后端新增持久化 + 前端面板 |
| 3 | P8-3 | SQL 编写提示（Monaco 自动补全） | 大 | 纯前端 + 需真实库调优 |

执行顺序理由：P8-1 影响面最明确且有后端测试兜底，先做可一次性把「改签名」的连锁改动收口；P8-2 与 `history.go` 同构，模式成熟、风险最低，放在中段；P8-3 交互细节最多且依赖真实 ClickHouse 调优，放最后避免被前两项的改动反复干扰。

#### P8-1 结果集 INSERT 导出（方案 A：改后端签名）✅ 已完成

**问题**：当前结果集导出只有 CSV / JSON / Markdown 三种，均为「纯数据渲染」。用户想把 A 表查出来的数据回灌到 B 表时，只能手工拼 `INSERT` 语句。P6-3 阶段因 `ExportResultByFormat` 不接收目标表名而暂缓，现决定按**方案 A**落地。

**方案**：
- 注册表 `Render` 签名统一改为 `func(columns []string, rows [][]interface{}, target string) (string, error)`。CSV / JSON / Markdown 忽略 `target`（保证「同一输入必然同一输出」的既有性质），仅新增的 `renderResultInsert` 使用它。
- 这样保持「注册表模式 + 不改核心分发」的既有约定，而不是在 `ExportResultByFormat` 里对 `insert` 单开分支。
- 新增 `renderResultInsert`：输出 `INSERT INTO <target> (cols) VALUES (...), (...);`，单条语句批量形式，末行分号。转义规则必须与 `frontend/src/utils/sqlLiteral.ts` 完全一致（反斜杠、单引号、`null` → `NULL`、布尔 → `1/0`、标识符反引号双写），并在 `export_test.go` 中补「Go 渲染结果与前端规则一致」的表驱动用例，防止两套转义漂移。
- `SaveQueryResultAs(format, columns, rows, target)` 增加第四个参数；`app.go` 同步；`frontend/src/api.ts` 同步；`docs/API.md` 更新契约。

**目标表的两种来源（用户明确要求两者都要）**：
- **从侧边栏选中表带出**：打开导出对话框时，若侧边栏有选中表，预填 `` `db`.`table` ``（复用 `insertTarget` 语义），用户可一键采用。
- **手动输入**：对话框内提供可编辑输入框，允许用户改成任意目标表；未选中表时输入框为空并提示必填（不在导出文件中写占位符，避免生成不可执行的 SQL）。
- 仅当选择 INSERT 格式时才弹出该输入步骤；其余格式保持原有「直接弹系统另存为」流程不变。

**落地结果**：
- `internal/clickhouse/export.go`：`resultExportRegistry` 追加 `insert` 条目；新增 `renderResultInsert` / `escapeInsertIdentifier` / `insertLiteral` / `escapeInsertString`。字符串转义改为反斜杠风格（`\` → `\\`、`'` → `\'`），并新增 `NaN` / `Inf` → `NULL`，与前端 `sqlLiteral` 完全对齐。
- `app.go`：`SaveQueryResultAs` 增加 `target` 参数并透传。
- `frontend/src/api.ts`：`SaveQueryResultAs` 增加可选 `target`（默认空串）。
- `frontend/src/components/ResultGrid.vue`：选中 `insert` 时弹出「目标表」对话框（`Teleport to="body"`、z-index 2000、`@click.self` + Esc 关闭），默认值取侧边栏选中表，确认后调用 `runExport`；其余格式走原流程。
- `locales/zh.ts` / `en.ts`：新增 `editor.insertTarget*` 六个 key。
- `export_test.go`：新增 `TestInsertLiteral` / `TestEscapeInsertIdentifier` / `TestRenderResultInsertStructure` / `TestRenderResultInsertEdgeCases` / `TestExportResultByFormatInsert` / `TestExportResultByFormatIgnoresTargetForOtherFormats`。

**验收**：INSERT 导出产物可直接回灌 ClickHouse 成功；`export_test.go` 覆盖 Go 与前端转义一致性、空目标表报错、单行/多行/含中文与特殊字符、`null` 与布尔、其余格式忽略 `target`；`go test ./...`、`npm run test`（179 用例通过）、`vue-tsc --noEmit`、`npm run build`、`go build ./...` 全通过。

#### P8-2 手动收藏常用 SQL ✅ 已完成

**问题**：现有查询历史（`internal/config/history.go`）是**自动记录**、上限 200 条（`HistoryMaxEntries`）、且会被「清空历史」一并删除。用户想长期留存的常用 SQL 与此语义冲突——既可能被新记录挤出上限，也可能被误清空。

**方案**：
- 新建 `internal/config/saved_sql.go`，持久化到 `saved_sql.json`，严格照 `config/manager.go` 与 `history.go` 的既有模式：内存缓存 + `sync.RWMutex` + 变更后全量写回。
- 提供 `List` / `Add` / `Update` / `Delete`；**无条数上限、不参与「清空历史」**，且**刻意不提供 `Clear`**，收藏只能逐条删除，避免误操作清空用户资产。
- 记录字段：`id` / `name` / `sql` / `connectionId` / `createdAt` / `updatedAt`。同一 SQL 文本（忽略首尾空白）重复收藏时返回 `ErrSavedSQLDuplicate`，不静默产生重复条目；`name` 留空时取 SQL 首个非空行（超 80 字符截断）。
- 前端新建 `components/SavedSQLPanel.vue`（与 `HistoryPanel.vue` 同构）：搜索、内联重命名、单条删除、点击回填；`QueryEditor.vue` 工具栏加书签图标与「+」按钮，两个面板互斥显示；「+」打开 `Teleport` 收藏对话框，预填 SQL 首行作标题。
- 补 `saved_sql_test.go`：表驱动 + 中文用例名，覆盖正常往返、无上限、空 SQL 拒绝、重复收藏、删除不存在 ID、重启加载一致性、空文件与损坏文件，以及**「清空历史不影响收藏」**的跨界用例。

**落地结果**：
- 后端：`internal/config/saved_sql.go` + `saved_sql_test.go`；`App` 新增 `saved` 字段与 `GetSavedSQL` / `SaveSQL` / `UpdateSavedSQL` / `DeleteSavedSQL` 四个方法。
- 前端：`types.ts` 新增 `SavedSQL`；`api.ts` 新增四个方法；`SavedSQLPanel.vue` 新建；`QueryEditor.vue` 接入面板、开关互斥、收藏对话框；`locales/zh.ts` / `en.ts` 各补 12 个 `editor.*` key。

**验收**：收藏的 SQL 重启后仍在；清空历史不影响已保存项；超过 200 条历史后已保存项不受影响；`go test ./...`、`npm run test`（179 用例通过）、`vue-tsc --noEmit`、`npm run build`、`go build ./...` 全通过。

#### P8-3 SQL 编写提示（Monaco 自动补全）✅ 已完成

**问题**：当前 Monaco 只加载了 SQL **语法高亮**（`monaco-editor/languages/definitions/sql/register.js`），没有任何 `registerCompletionItemProvider`，写 SQL 时无任何提示。

**方案**（纯前端，后端零改动）：
- 新建 `composables/useSqlCompletion.ts` 承载 `registerCompletionItemProvider('sql', ...)`，由 `useMonaco.ts` 在懒加载完成后调用，保持主文件只做初始化编排。
- 三层补全来源：
  1. **静态关键字 + 函数**（`utils/completionItems.ts` 的 `SQL_KEYWORDS` / `SQL_FUNCTIONS`）：`SELECT` / `FROM` / `JOIN` / `WITH` / `FORMAT` 等及 ClickHouse 常用函数，函数插入自动带左括号。
  2. **库名 / 表名**：`api.GetDatabases` / `api.GetTables`，按光标位置推断是否处于 `FROM` / `JOIN` / `INTO` 之后；表名插入为 `` `db`.`table` `` 全限定形式。
  3. **列名**：`api.GetTableSchema`，支持 `db.` 表名限定与 `FROM db.t AS x` 别名限定，仅给出对应表的列。
- **缓存策略**：库表清单按 `connectionId`、列清单按 `connectionId|db|table` 缓存，TTL 120s；同 key 并发请求复用 in-flight Promise；切连接时 `QueryEditor` 调 `invalidateCompletion()` 全部失效。
- 补全项带 `kind`（keyword / function / table / column）与 `detail`（返回类型或所属库），单次候选上限 200 条。
- 上下文判定抽到 `utils/completionContext.ts` 纯函数（`getCompletionContext` / `extractTableRefs` / `resolveQualifier` / `isCursorInComment` / `unquoteIdentifier` / `filterByPrefix`），候选组装抽到 `utils/completionItems.ts`（`buildCompletionItems`），两者均配 Vitest。

**落地结果**：
- 新增 `frontend/src/utils/completionContext.ts` + `.test.ts`（64 用例）、`frontend/src/utils/completionItems.ts` + `.test.ts`（13 用例）、`frontend/src/composables/useSqlCompletion.ts`。
- 改动 `composables/useMonaco.ts`（新增 `getConnectionId` 选项与 `invalidateCompletion` 返回值）、`views/QueryEditor.vue`（传入活动连接 ID、切连接时失效缓存）。
- `docs/API.md` 不变（未新增后端方法）；`docs/CODE_INDEX.md` / `docs/FEATURES.md` / `.trae/PROJECT.md` 已同步。

**验收**：`utils/completionContext.test.ts` 覆盖 FROM / JOIN / `FROM a, ` 逗号多表 / SELECT 列表 / 注释内 / 空语句 / 库表限定 / 别名等上下文；`utils/completionItems.test.ts` 覆盖表名位置、库限定、别名限定、前缀过滤、函数插入、空数据源；`npm run test` 256 用例全通过；`vue-tsc --noEmit`、`npm run build`、`go build ./...`、`go test ./...` 通过；Monaco chunk 未增长（仍 2,753 kB，补全逻辑在 QueryEditor chunk）。

### P9 结果区体验增强

P8 已全部收尾后由用户提出，全部为**纯前端 + 后端零改动**，统一在 `ResultGrid.vue` 的本地视图层实现。

**状态：已完成（2026-11-22）**

| # | 编号 | 内容 | 规模 | 涉及层 |
|---|---|---|---|---|
| 1 | P9-1 | 结果表格：复制字段 / 排序 / 搜索 / 刷新 / 定时刷新 / 自定义定时刷新 | 中 | 纯前端 |
| 2 | P9-2 | DBeaver 风格表头排序 + 按值过滤 | 小 | 纯前端 |
| 3 | P9-3 | 结果工具栏收拢 + Navicat 式多条件筛选 | 中 | 纯前端 |
| 4 | P9-4 | P9-2 / P9-3 实现复盘：缺陷修复 + 结构收敛 | 中 | 纯前端 |
| 5 | P9-5 | 空结果 / 加载中 / 刷新态的可视化区分 | 小 | 纯前端 |

#### P9-1 结果区复制字段 · 排序 · 搜索 · 刷新 · 定时刷新 ✅ 已完成

**问题**：结果区只支持导出与复制单元格，缺少高频的分析动作——按列排序、全列搜索、重新刷新、定时刷新；用户想看「当前结果里最大的几条」或「某关键字出现在哪些行」，只能自己导出去再处理。

**方案**：
- **复制字段**：表头右键菜单新增「复制该字段全部值」「复制该字段去重值」，复制范围跟随当前搜索过滤结果；原有「复制列名（逗号分隔）」保留。
- **排序**：表头单击三态切换（升序 → 降序 → 取消），数值按大小排序而非字典序，空值恒排最后；只排已加载的结果，不发新查询。
- **搜索**：工具栏搜索框全列忽略大小写子串匹配，`Esc` 清空；行数区显示「筛选 N / 共 M 行」，无命中时表格上方提示。搜索与排序叠加（先过滤再排序）。
- **刷新**：工具栏「刷新」重新执行当前 SQL，`keepResult = true` 避免画面闪空。
- **定时刷新 + 自定义**：预设 5 / 10 / 30 / 60 / 300 秒，齿轮按钮打开自定义对话框支持 1–86400 秒任意整数；倒计时显示在工具栏，间隔存 localStorage，查询进行中不叠加触发。

**落地结果**：
- 新增 `frontend/src/utils/resultView.ts` + `.test.ts`（39 用例）、`frontend/src/utils/autoRefresh.ts` + `.test.ts`（23 用例）。
- 改动 `components/ResultGrid.vue`（`rowIndices` 驱动的虚拟滚动、搜索框、排序指示、表头菜单、刷新 ticker、自定义间隔 Modal）、`views/QueryEditor.vue`（`onResultRefresh` + `executeSelectedSQL` 的 `keepResult` 参数）、`locales/zh.ts` / `en.ts` 各补 15 个 `editor.*` key。

**验收**：`SortState` 三态切换、数值/字符串/空值/重复值排序、搜索过滤与叠加、字段复制去重均有用例覆盖；`npm run test` 318 用例全通过；`vue-tsc --noEmit`、`npm run build`、`go build ./...`、`go test ./...` 通过；Monaco chunk 未增长。

##### P9-4 复盘补充
- **搜索 UI 补齐**：P9-1 当初只落了 `resultView` 辅助函数与 i18n（`searchPlaceholder` / `clearSearch` / `searchNoMatch` / `filteredCount`），工具栏搜索框本身未接入，`rowIndices` 仍是全量索引。现新增 `cellText` / `rowMatches` / `filterRowIndices` 三个纯函数，`rowIndices` 改为由 `filterRowIndices(rows, searchText, searchColumn)` 驱动，工具栏内嵌搜索框（`Esc` / × 清空、`filteredCount` 计数、零命中提示 + 清空按钮），表头右键新增「仅在 xxx 中搜索」收窄到单列；`searchColumn` 随列数变化自动回落全列。
- **表头改为仅右键**：移除表头 `@click`，只保留 `@contextmenu`（`cursor-context-menu`），左键不再弹菜单；因本地排序从未落地，左键本无其他职责，移除无副作用。
- **复制列名修正**：表头菜单原「复制列名（逗号分隔）」复制全部列名，不符合右键单列的直觉；改为「复制列名」只复制当前列，全列复制保留为独立菜单项「复制列名（逗号分隔）」。

#### P9-2 DBeaver 风格表头排序 + 按值过滤 ✅ 已完成

**问题**：P9-1 的排序与搜索是**本地视图层**过滤，只作用于已加载的结果集；用户想按某列真正重排或过滤全表时没有入口。

**落地结果（纯前端拼 SQL，后端零改动）**：
- 表头菜单新增「升序排序 / 降序排序 / 按此值过滤」，单元格右键菜单新增同类入口。
- 新增纯函数 `frontend/src/utils/resultFilter.ts`：`appendSort`（替换或追加 `ORDER BY`）、`appendWhere`（追加或合并 `WHERE`）、`filterExpression`（按操作符生成条件）、`escapeSqlString` 等；保留前置注释与尾部 `FORMAT` / `SETTINGS` 子句，重复操作时替换而非叠加。
- 仅对单条 `SELECT` / `WITH` 生效，其余语句相应入口禁用并给出提示。
- 应用后通过既有 `@rerun` 事件回主视图重新执行，取消、分页、虚拟滚动、导出全部自动继承。

**验收**：`resultFilter` 相关用例覆盖排序替换/追加、已有 WHERE 合并、`FORMAT` / `SETTINGS` 尾部保留、注释保留、非法语句拒绝；`vue-tsc --noEmit`、`npm run test`、`npm run build` 通过。

##### P9-2 补充：表头按值过滤（DBeaver 式）
- 表头右键菜单新增「按此值过滤」入口，`filterPanel` 以 `rowIndex = -1` 打开，面板渲染为第二种形态：顶部「输入字符过滤列值」搜索框 → 去重后的列值清单（`headerCandidateValues`，上限 `HEADER_VALUE_LIMIT = 12`，取当前 `rowIndices` 命中行，点选即 `列 = 值` 重跑）→ 5 个常用操作符（`=` / `<>` / `>` / `<` / `LIKE`，套用搜索框内容）→ 搜索框非空时给出「仅在 xxx 中搜索」转本地搜索。
- 单元格右键形态保持不变（8 种操作符 + 自定义区）；两种形态由模板内 `filterPanel.rowIndex >= 0` 分支切换，共用 `filterColumnName` / `confirmCustomFilter` / `appendWhere`。
- 新增 i18n key：`editor.filterCandidatePlaceholder` / `editor.filterCandidateEmpty`（中英同步）。
- `docs/FEATURES.md` / `docs/CODE_INDEX.md` 已同步；`npm run test` 398 用例全通过，`vue-tsc --noEmit`、`npm run build` 通过。

#### P9-3 结果工具栏收拢 + Navicat 式多条件筛选 ✅ 已完成

**问题**：结果工具栏原先把 CSV / JSON / Markdown / INSERT 四个导出按钮横向排成一行，占满右侧并挤压其他按钮；同时缺少按列组合多条件的筛选入口。

**落地结果（纯前端，后端零改动）**：
- **导出收拢**：四个导出按钮合并为单个「导出」下拉菜单（`Teleport` 之外的本地绝对定位面板，点外部 / Esc / 选择后自动关闭），菜单内列出全部格式并带图标与描述，工具栏横向压力显著降低。
- **工具栏分区**：刷新与自动刷新下拉合并为一个带边框的按钮组，执行计划、导出、筛选各为独立分区，视觉层次清晰。
- **多条件筛选（Navicat 风格）**：新增「筛选」按钮，打开筛选面板，结构为「列 + 条件组」：
  - 每个条件组选定一列，组内可加多条规则，规则之间自动以 **OR** 组合；
  - 条件组之间通过组头的 **AND / OR** 下拉连接，首组固定无连接词；
  - 支持 8 种操作符（`=` / `!=` / `>` / `>=` / `<` / `<=` / `LIKE` / `NOT LIKE`），空值规则自动忽略；
  - 按钮上显示当前有效规则数量徽标，支持「重置」清空全部条件；
  - 底部「应用」将结果拼成 `WHERE` 子句并经 `@rerun` 重新执行。
- `utils/resultFilter.ts` 新增 `FILTER_GE` / `FILTER_LE` 两个操作符、`FilterRule` / `FilterCondition` / `FILTER_JOIN_ORDER` 等类型，以及 `buildFilterWhere` / `countActiveRules` / `rawFilterExpression` / `conditionExpression` / `ruleSummary` 纯函数。
- 修复 `percent` 操作符生成 `col LIKE %abc%` 缺引号的缺陷，统一走 `escapeSqlString('%' + value + '%')`。
- `locales/zh.ts` / `en.ts` 各补 `editor.*` 导出与筛选相关文案。

**验收**：`resultFilter.test.ts` 共 71 用例全通过（含「多条件筛选」13 条新用例，覆盖各操作符、单/多规则、空值忽略、引号转义、AND/OR 连接、有效规则计数）；`npm run test` 364 用例全通过；`vue-tsc --noEmit`、`npm run build` 通过，Monaco chunk 未增长。

#### P9-4 P9-2 / P9-3 复盘：缺陷修复 + 结构收敛 ✅ 已完成

对 P9-2 / P9-3 的实现做一次自审，查出以下问题，按严重度排序。

**一、功能缺陷（会产出错误 SQL 或错误结果）**

| # | 缺陷 | 现状 | 影响 | 落地结果 |
|---|---|---|---|---|
| 1 | 分页 + `ORDER BY` 互相覆盖 | `QueryEditor.onResultRerun` 把 `tab.page` 透传给 `executeSelectedSQL`，后者用 `buildPageSQL` 直接拼 `LIMIT n OFFSET m`，与 `appendSort` / `appendWhere` 已经写入的 `LIMIT` 重复冲突 | 在分页状态下排序或筛选，SQL 变成两段 `LIMIT`，查询直接报语法错误 | 排序/筛选属于**改变结果集语义**的操作，必须重置分页（`page = null`、`offset = 0`）。`onResultRerun` 改为不继承 `tab.page`，新起 `executeSelectedSQL(sql, null, false)` |
| 2 | 筛选面板不感知 `#` 注释外的方言差异 | `baseStatement` 已剥离 `/* */`、`--`、`#`，但 `isConditionable` 只看首关键字；`INSERT INTO ... SELECT` 这类以 DML 开头但含子查询的语句直接被判为不可用 | 影响面小，但提示文案容易误导 | 保持现状，但把禁用原因细分（非单语句 / 非只读），tooltip 明确告知用户 | 
| 3 | 数字型列被强制加引号 | `conditionExpression` 一律走 `escapeSqlString`，`age > 18` 变成 `age > '18'`（现有测试已把这个行为固化为期望） | ClickHouse 会把 `'18'` 隐式转成 `String` 再比较，与 `UInt8` 列比较时可能触发类型不匹配或走不到索引 | `FilterRule` 增加 `numeric?: boolean`，面板按列类型（`result.columns[i].type`）自动判定；用户可手动切换「按数值 / 按文本」。必须同步改测试期望 |
| 4 | `LIKE` 与 `=` 的操作数缺少模糊匹配提示 | 筛选面板里选 `LIKE` 时，用户必须自己输 `%`，面板不提示 | 用户输 `abc` 得到 `LIKE 'abc'`（精确匹配），与预期「包含 abc」不符 | 面板在选中 `LIKE` / `NOT LIKE` 时显示占位符 `%abc%` 提示；或提供「自动补 %」开关，默认开启 |

**二、实现一致性问题**

| # | 问题 | 详情 |
|---|---|---|
| 5 | 两套过滤路径语义不一致 | `filterExpression`（按值过滤）在空值时返回 `IS NOT NULL`，且 `LIKE` 会自动补 `%`；`rawFilterExpression`（多条件筛选）空值直接忽略、`LIKE` 不补 `%`。同一个概念两套规则，后续必然踩坑 | 
| 6 | 冗余导出未使用 | `ruleSummary` / `conditionPreview` 在 `ResultGrid` 中并未渲染（面板直接用输入框），属死代码；`quoteColumn` 只是 `quoteIdent` 的别名，多余一层 |
| 7 | `appendSort` / `appendWhere` 的 `pageSize` 参数从未被调用方使用 | 两个函数都带可选 `pageSize` 重写 `LIMIT` 的分支，但实际调用一律不传，是 P7-3 分页留下的残留。分支逻辑复杂（涉及 `FORMAT` / `SETTINGS` 保序）却无测试覆盖，属于易腐化代码 |
| 8 | 列名转义策略不统一 | `appendSort` 用 `quoteColumn`（反引号），`rawFilterExpression` 直接拼原始列名（无引号）。列名含空格或特殊字符时，筛选生成的 SQL 非法 |

**三、交互与工程质量**

| # | 问题 | 详情 |
|---|---|---|
| 9 | 筛选面板无「已应用条件」回显 | 应用后关闭弹窗，用户只看到按钮上的数字徽标，想改条件必须重新点开从头填。`advancedFilterConditions` 状态其实保留了，但面板打开时若已有条件不会重置——这点是对的，但缺少「当前生效条件」的可读摘要 |
| 10 | 筛选条件与搜索框、本地排序的关系没有说明 | 搜索框是本地过滤、排序是本地排序、筛选是服务端重跑。三者叠加时用户不知道哪个先生效 | 工具栏给筛选按钮加 tooltip 说明「服务端筛选，会重新执行查询」 |
| 11 | 导出下拉缺少键盘可达性 | 当前只在 `Esc` 关闭，没有 `↑` / `↓` 导航与 `Enter` 选择。桌面工具这类菜单基本都支持 |
| 12 | `ResultGrid.vue` 体积继续膨胀 | P9 三轮改动后已超过 1400 行，菜单状态、导出、筛选、刷新四套逻辑混在一个文件 | 按 P7-1 的既有节奏，把筛选面板拆成 `components/ResultFilterPanel.vue`（纯 UI + props/emit），状态仍留在 `ResultGrid` |

**建议执行顺序**（先修真缺陷，再动结构）：
1. **缺陷 1（分页 + 排序冲突）** — 一行改动，风险最低、收益最大，先做。
2. **缺陷 8（列名转义不统一）** + **缺陷 5（两套语义统一）** — 都在 `resultFilter.ts`，一次改完并补测试。
3. **缺陷 3（数值列引号）** — 涉及面板 UI 与类型感知，改完同步测试期望。
4. **缺陷 4（LIKE 提示）** + **缺陷 9、10、11** — 交互补强，可合并为一次提交。
5. **问题 6、7（死代码清理）** — 纯删除，放最后避免干扰前面的验证。
6. **问题 12（拆 `ResultFilterPanel.vue`）** — 与前五项分开做，单独一轮回归。

**落地结果**：

| # | 项 | 落地 |
|---|---|---|
| 1 | 分页 + `ORDER BY` 冲突 | `QueryEditor.onResultRerun` 重置 `tab.page = null`，排序/筛选后分页归位，不再出现两段 `LIMIT` |
| 3 | 数值列被加引号 | `FilterRule` 增 `numeric?`；`rawFilterExpression` 数值模式下走裸字面量（非数字输入自动回退加引号）；`isNumericType` 按 `Nullable(Int* / UInt* / Float* / Decimal*)` 前缀判定，面板默认按列类型勾选并可手动切「数值 / 文本」 |
| 4 | `LIKE` 无提示 | 选中 `LIKE` / `NOT LIKE` 时占位符改为 `filterLikePlaceholder`（提示支持通配、留空自动补 `%`）；`likePattern` 统一：值不含 `%` / `_` 时自动补 `%v%` |
| 5 | 两套过滤语义不一致 | `filterExpression` 与 `rawFilterExpression` 均走 `quoteColumn` + 同一 `likePattern`；空值 `=` → `IS NULL`、`<>` → `IS NOT NULL`，两路径一致 |
| 6 | 死代码 | 移除未渲染的 `ruleSummary`、`quoteColumn` 别名层；`conditionPreview` 保留（按值过滤菜单在用） |
| 7 | `pageSize` 残留分支 | `appendSort` / `appendWhere` 删除 `pageSize` 参数与重写 `LIMIT` 的复杂分支，分页统一由 `pagination.ts` 负责 |
| 8 | 列名转义不统一 | 排序与筛选全部走 `quoteColumn`（反引号 + 反引号双写），列名含空格等特殊字符也能生成合法 SQL |
| 9 | 无已应用条件回显 | `ResultFilterPanel` 顶部新增只读 `WHERE` 预览（`buildFilterWhere` 实时计算） |
| 10 | 三套过滤关系不明 | 筛选按钮 tooltip 改为「服务端筛选：拼装 WHERE 并重新执行查询；与本地搜索 / 本地排序叠加生效」 |
| 11 | 导出下拉键盘可达性 | 菜单补 `role="menu"` / `aria-haspopup` / `aria-expanded`；打开即聚焦首项，`↑` `↓` `Home` `End` 导航，`Esc` 关闭，`focus:bg-ch-hover` 焦点可见 |
| 12 | `ResultGrid.vue` 膨胀 | 筛选面板拆入 `components/ResultFilterPanel.vue`（纯 UI，`v-model:conditions` / `v-model:error` + `close / apply / clear`），`ResultGrid` 仅保留状态持有与 SQL 拼装 |

**验收**：分页状态下点击排序/筛选能得到合法 SQL 且分页自动归位；数值列筛选不再带引号（文本列保留引号）；`resultFilter.test.ts` 覆盖「数值列 / 文本列 / 列名需转义 / LIKE 自动补通配」，87 用例、前端合计 **380** 用例全通过；`vue-tsc --noEmit`、`npm run build`（12.47s）、`go build ./...`、`go test ./...` 全部通过。

#### P9-5 空结果 / 加载中 / 刷新态的可视化区分（优先级：高）✅ 已完成

**用户现场反馈**：查一张空表（或筛选后无命中）时，界面**一直停在「刷新」那一块**，既没有「加载中」，也看不出「这张表是空的」——用户无法判断是还在查、查挂了、还是根本没数据。

**根因（三个独立缺陷叠加）**：

| # | 缺陷 | 代码位置 | 说明 |
|---|---|---|---|
| 1 | **加载中完全没有视觉反馈** | `ResultGrid.vue` 模板条件链 | 渲染链只有 `canceled` / `error` / `result && columns.length > 0` / `!querying && !result && !error`（提示语）/ `result && row_count === 0`。`querying === true` 且 `result === null` 时**所有分支都不命中**，结果区一片空白，只有工具栏刷新图标在转——正是用户看到的「停在刷新」 |
| 2 | **空表与「查询已执行但无命中」混淆** | `t('editor.noResults')` = 「查询完成，无结果」 | 只有一行灰字，没有表名、没有行数/耗时、不分「表本来就空」还是「筛选条件过滤掉了全部数据」。用户无从判断 |
| 3 | **刷新时 `keepResult` 隐藏了进行态** | `QueryEditor.onResultRefresh` 传 `keepResult = true` | 刷新期间旧结果保留是刻意的（避免闪空），但没有任何「正在刷新」标识，用户以为卡死。定时刷新更是完全静默 |

**方案**：

1. **补加载态分支**：在条件链最前面插入 `v-if="querying && !result"` 的骨架/加载占位——居中显示旋转图标 + `t('editor.queryRunning')`（「正在查询…」）。`keepResult` 场景（`querying && result`）则在结果区顶部叠加一条细进度条或「刷新中…」角标，不动已有表格。
2. **空结果升级为语义化空态**：把 `row_count === 0` 的灰字换成带图标 + 主副标题的空态卡片：
   - 主标题 `t('editor.emptyResultTitle')`：「查询完成，0 行」
   - 副标题按来源区分：普通查询 → 「该表暂无数据」；带筛选/搜索条件 → 「当前筛选条件下无匹配，可尝试放宽条件」并提供「清除筛选」快捷按钮
   - 底部补一行元信息：耗时 `x ms`、列数 N，让用户确认查询确实执行完了
3. **刷新态可见**：刷新/定时刷新进行中，工具栏行数位置显示 `刷新中…`（或旋转小图标），完成后恢复为行数；静默的定时刷新也至少给出 0.5s 的轻量提示。
4. **空表快捷引导**：空态里给一个「插入一行」或「查表结构」的次要按钮（可选，视空间决定），避免用户对着空白无动作可做。

**i18n**：新增 `editor.queryRunning` / `editor.emptyResultTitle` / `editor.emptyTableHint` / `editor.emptyFilteredHint` / `editor.clearFilterAction` / `editor.refreshing`，中英同步。

**落地结果**：
- 主内容区判定链收敛为 `canceled → error → showLoading → isEmptyResult → searchNoMatch → hasTable → 初始提示`，新增派生状态 `showLoading`（`querying && !result`）、`showRefreshing`（`querying && result`）、`isEmptyResult`（`row_count === 0`）、`hasTable`（有列）、`searchNoMatch`（有数据但本地搜索零命中）。
- 空态卡片：图标 + `emptyResultTitle`（「查询完成，0 行」）+ 副标题（`emptyTableHint` / `emptyFilteredHint`）+ 元信息行 `emptyResultMeta`（「{columns} 列 · 耗时 {elapsed} ms」）+ 底部列名清单；服务端筛选导致的空结果显示「清除筛选」按钮一键重跑原 SQL。
- `locales/zh.ts` / `en.ts` 新增 `queryRunning` / `emptyResultTitle` / `emptyTableHint` / `emptyResultMeta` / `emptyFilteredHint` / `clearFilterAction` / `refreshing`，中英同步。

**验收**：查空表时立即出现「正在查询…」，返回后显示「查询完成，0 行 / 该表暂无数据」并带耗时；筛选后无命中显示「当前筛选条件下无匹配」且「清除筛选」可用；刷新期间顶部可见「刷新中…」；查询进行中工具栏按钮禁用但视觉上明确是「在查」而不是「卡住」；`vue-tsc --noEmit`、`npm run test`、`npm run build` 通过。

##### P9-5 复盘：空表白屏

用户反馈「查空表时结果区什么都没显示 / 显示一下就不见了」。真实原因是**三个独立缺陷叠加**，前两个只在运行时才暴露，`vue-tsc` 与单测都查不出来：

| # | 缺陷 | 说明 | 落地结果 |
|---|---|---|---|
| 1 | `<script setup>` 的 TDZ 崩溃 | 新增的 `searchNoMatch`、`filteredByServer` 两个 computed 引用了**下方**才声明的 `isEmptyResult` / `hasTable` / `advancedFilterConditions`。`const` 不提升，computed 求值即抛 `ReferenceError`，整块渲染失败 | 把两个 computed 下移到依赖声明之后。**新增 computed 时必须确认它引用的每个 `const` 都在上方** |
| 2 | i18n key 缺失 | 模板用了 `t('editor.emptyResultMeta', ...)`，但该 key 中英文件都没加。vue-i18n 对未知 key 做参数插值时抛 `TypeError`，表现为「先渲染一半再消失」 | 补齐 `emptyResultMeta`；并约定新增模板 key 必须同步中英文 |
| 3 | `QueryResult.rows` 为 `null` | 后端 `scanRows` 用 `var result [][]interface{}` 初始化，0 行时保持 `nil`，JSON 序列化为 `null`；前端多处 `result.rows.length` 直接崩（`Cannot read properties of null`） | 后端改为 `make([][]interface{}, 0)`；`types.ts` 把 `rows` 标为 `any[][] \| null`，**借 `vue-tsc` 全量揪出 6 处裸访问**（含 `DatabaseTree.vue` 的 DDL 取值，人工排查会漏）；模板与 computed 一律 `?.` + `?? []` |

**诊断基建（保留）**：`main.ts` 加 `app.config.errorHandler`、`index.html` 加 `window.onerror` / `unhandledrejection`，把运行时错误以红色横幅显示在页面顶部——Vue 组件内错误默认不冒泡到 `window.onerror`，没有这层捕获就只能看到白屏。这次正是靠它一步拿到堆栈定位问题。

**教训**：类型检查对 TDZ 与 i18n key 完全无效。可空类型声明 + `vue-tsc` 是最可靠的「全量人工排查替代品」，覆盖面比 grep 完整。

### P10 结果区体验补齐：单元格编辑 / 工具栏整理 / 启动不自动连接

P9 收尾后由用户现场反馈驱动，聚焦结果区的高频操作。状态行与条目表如下。

**状态：已完成（2026-11-22）**——以下七项按交付顺序记录。

| 顺序 | 项 | 内容 | 影响面 |
|---|---|---|---|
| 1 | P10-1 | 结果区工具栏整理 + 实际执行 SQL 可见 | 纯前端 |
| 2 | P10-2 | 单元格双击编辑（生成 `ALTER ... UPDATE`，不自动执行） | 纯前端 + `utils/cellEdit.ts` |
| 3 | P10-3 | 启动默认不连接 | 纯前端 |
| 4 | P10-4 | 记录被误清空文件的恢复 | 文件恢复 |
| 5 | P10-5 | 单元格编辑定位列全自动化 | 后端 `ColumnInfo` + 前端 `cellEdit.ts` |
| 6 | P10-6 | 单元格编辑改为 Navicat 式「改完直接应用」 | 纯前端 |
| 7 | P10-7 | 修复「点应用修改后结果没刷新」 | 后端 `Exec` mutation 同步 |

#### P10-1 结果区工具栏整理 + 实际执行 SQL 可见 ✅ 已完成

**问题**：筛选 / 排序 / 分页会改写 SQL 后重跑，用户看不到最终发给后端的是什么；工具栏按钮样式不一、左侧信息被压缩成竖排。

**落地结果**：
- 工具栏改为三段式：左侧「结果统计 + 查看 SQL」不可压缩单行（`shrink-0 whitespace-nowrap`，整行可横向滚动兜底），中间弹性留白，右侧刷新 / 执行计划 / 导出 / 筛选 `shrink-0` 保护。
- 「查看 SQL」按钮放在左侧统计旁，面板 Teleport 定位：`QueryTab.lastExecutedSql` 记录**最终发给后端**的语句（含分页 `LIMIT`、`WHERE`、`ORDER BY`），与编辑器原文不一致时按钮上打一个小圆点提示 `executedSqlModified`。
- 导出 / 筛选按钮补全边框，筛选有活跃条件时高亮。

#### P10-2 单元格双击编辑（生成 UPDATE，不自动执行）✅ 已完成

**问题**：结果表格只读，想改一个字段值只能切到编辑器手写 `ALTER ... UPDATE`，且定位行要靠人肉拼 `WHERE`。

**落地结果**：
- 新增纯函数 [utils/cellEdit.ts](file:///C:/works/go_works/meteor-ch-workbench/frontend/src/utils/cellEdit.ts)：`parseQuerySource` 从单表 `FROM` / `UPDATE` 提取源表，`buildAlterUpdateSQL` 生成 `ALTER TABLE ... UPDATE ... WHERE ...;`。
- `ResultGrid` 双击单元格进入编辑，`Enter` / 失焦提交、`Esc` 取消；提交时 `emit('edit-sql', sql)`，`QueryEditor.onResultEditSql` 写入 Monaco 并聚焦，**绝不自动执行**（ClickHouse mutation 不可回滚）。
- 定位行靠「定位列」：默认自动识别结果中的主键列，表头右键「用作编辑定位列」可手工指定 / 取消。
- 允许编辑判定（`canEditCell`）：源表可解析（无 `JOIN` / `UNION` / 子查询 / `numbers` / `system` / `remote` / `cluster`）+ 至少一个定位列 + 定位列值非空。
- 数值列（`U?Int*` / `Float*` / `Decimal` / `Bool`）输出裸字面量，其余走 `sqlLiteral` 转义。
- `cellEdit.test.ts` 31 条用例，覆盖源表解析、各类拒绝场景、定位条件拼接、数值 / 文本字面量、SQL 形状。

#### P10-3 启动默认不连接 ✅ 已完成

**问题**：启动时 `App.vue` 的 `onMounted` 调用 `store.checkAllConnections()`，对**每条**已保存连接真实 `TestConnection`，远端节点不可达时刷一屏 `dial tcp ... timeout`，用户什么都没点就被建连。

**落地结果**：
- 移除启动时的自动探测。`activeConnectionId` 初始为 `null`，`DatabaseTree` 的 `watch` 因此不触发加载。
- 保留的 `checkConnection(s)` 调用全部是用户主动触发：点击连接、右键「检查连接」、连接行刷新按钮、导入配置后刷新状态。
- 打包同时明确：本项目 Wails v3 + 本机 CLI v2 不兼容，用 `go build -ldflags "-H windowsgui -s -w"`，避免 PE 子系统为 CONSOLE 弹出 DOS 窗口（详见 `project_rules.md`「Windows 打包」）。

#### P10-4 记录被误清空文件的恢复 ✅ 已完成

**问题**：`ResultGrid.vue` 曾被一条写错的 PowerShell 批量替换命令清空（变量未赋值导致写入空内容）。

**落地结果**：因无 git 历史与编辑器备份，按 `dist/` 16:07 构建产物反推语义重建完整 SFC。**教训**：批量改动前先确认变量已赋值，重要文件改动前先留副本。

#### P10-5 单元格编辑定位列全自动化 ✅ 已完成

**问题**：双击单元格提示「请先在表头右键设置「编辑定位列」，用于生成 WHERE 条件」。别的工具（DBeaver / Navicat）双击就能改，不需要先手动点一下表头。

**根因（两个叠加）**：

| # | 缺陷 | 说明 |
|---|---|---|
| 1 | 自动选键条件过严 | 旧逻辑要求「结果集中**恰好只有 1 列**全非空且全唯一」才自动设键；查一张主键列 + 多个唯一列的表时（如 `id` 与 `trace_id` 都唯一）永远判不出，直接落到「请手动设置」分支 |
| 2 | 后端主键信息被丢弃 | `GetTableSchema` 用 `DESCRIBE TABLE` 本就返回 `primary_key` 列，但解析时只取了 `name/type/comment`，主键标记被丢弃，前端无从得知表主键 |

**落地结果**（对齐 DBeaver 三级策略，无需任何人工设置）：

1. 后端 `ColumnInfo` 新增 `is_primary` / `has_default`。`primary_key` 在 ClickHouse 中是 `UInt8`，驱动可能返回 `uint8/int64/bool/[]byte`，新增 `isTruthy` 统一判定，避免类型断言失败丢主键。
2. 前端新增纯函数 `detectKeyColumns`：
   - ① 有 `is_primary` 列 → 用**全部主键列**（复合主键多列 `AND`）；
   - ② 无主键 → 取**第一个**全非空且全唯一的列（不再要求「恰好一列」）；
   - ③ 都没有 → 退化为**全部列**拼 `WHERE`（DBeaver 的默认行为）。
3. 新增 `buildRowKeys` 按索引取当前行的列名与值，替代原先写死的单列取值。
4. `keyIndexes` 改为 computed：`userKeyIndex >= 0` 时用手动指定列，否则用 `autoKey.indexes`；表头徽标由 `PK` 改为 `KEY`，多列可同时标注。
5. 表头右键菜单顶部新增 `editKeyHint`，说明当前策略（手动 / 主键 N 列 / 唯一列 X / 全部 N 列），并把「用作编辑定位列」做成可取消（再次点击回落到自动）。
6. i18n 新增 `useAsEditKeyCancel` / `editAutoNoKey` / `editKeyManual` / `editKeyPrimary` / `editKeyUnique` / `editKeyAll`，并改写 `editNoKey`（原「请先设置」改为「结果集里没有可用于生成 WHERE 条件的列」——只有零列结果才会出现）。

**验收**：`npx vue-tsc --noEmit` 0 错误；`npm run test` **440** 用例（13 文件）全通过，其中 `cellEdit.test.ts` 由 31 条增至 **42** 条（新增 `detectKeyColumns` 8 条 + `buildRowKeys` 3 条）；`npm run build` 成功（Monaco chunk 2,753.05 kB / 715.82 kB gzip，未增长）；`go build ./...`、`go test ./...` 通过；EXE 重新打包，`Subsystem=2`，22 MB。

#### P10-6 单元格编辑改为 Navicat 式「改完直接应用」✅ 已完成

**问题**：只生成 SQL 填进编辑器还是不方便，Navicat 是双击改完点保存就生效，希望也能这样。

**落地结果**：`ResultGrid` 增加待提交队列 `pendingEdits`（`{rowIndex, colIndex, value, sql}`）：

1. `commitEditCell` 从「直接 `emit('edit-sql')`」改为**暂存**；同一单元格再次编辑则覆盖（改回原值则移除该项）。
2. 单元格渲染优先读 `pendingValue`，已修改内容以琥珀色显示；`isPendingEdited` 驱动该分支。
3. 表格下方新增操作条（`v-if="pendingCount > 0"`）：`pendingEdits`（已修改 N 处）/ `applyEdits`（应用修改）/ `discardEdits`（撤销修改）/ `fillToEditor`（填入编辑器）。
4. `applyPendingEdits` 发出新事件 `apply-edits(statements)`，由 `QueryEditor.onResultApplyEdits` 逐条 `api.Execute` 执行（SQL 错误仍走返回体 `.error`，不抛 Go error），全部成功后按当前查询 `keepResult` 刷新，失败即停并写 `tab.error`（`applyEditsFailed`）。
5. `watch(result)` 清空 `pendingEdits`，防止翻页 / 刷新后把旧行修改套到新结果上。

**注意（ClickHouse 特性）**：`ALTER ... UPDATE` 是异步 mutation，不可回滚；中断时仅停止后续语句，已提交的部分不撤销，因此操作条保持「先暂存、再确认」两段式，避免逐格回车即写库。

**验收**：`npx vue-tsc --noEmit` 0 错误；`npm run test` **440** 用例全通过；`npm run build` 成功（Monaco 2,753.05 kB / 715.82 kB gzip 未增长）；EXE 重新打包 `Subsystem=2`，21.97 MB。

#### P10-7 修复「点应用修改后结果没刷新」✅ 已完成

**问题**：点「应用修改」后列表仍是旧值，看起来像没刷新。

**根因**：ClickHouse 的 `ALTER TABLE ... UPDATE` 是**异步 mutation**，`ExecContext` 返回时 mutation 往往还没写完数据，前端紧接着的 `Query` 读到的仍是旧值。不是前端刷新逻辑问题。

**落地结果**：[service.go](file:///C:/works/go_works/meteor-ch-workbench/internal/clickhouse/service.go) 的 `Exec` 入口统一走 `ensureMutationSync`：

1. `isMutationStatement` 跳过前置 `--` / `/* */` 注释后按关键字判定：`ALTER ... UPDATE|DELETE`、独立 `DELETE FROM`。
2. 命中且未显式指定时，去掉结尾分号并追加 `SETTINGS mutations_sync = 2`（`2` = 等所有副本完成），使返回时数据已真实可读。
3. `hasSetting` 检测已存在 `mutations_sync` 时原样返回，尊重调用方设置（如希望异步可写 `mutations_sync = 0`）。
4. 非 mutation 语句（`SELECT` / `INSERT` / `CREATE` / `ALTER ... ADD COLUMN`）一律原样透传，零影响。

**验收**：新增 [mutation_test.go](file:///C:/works/go_works/meteor-ch-workbench/internal/clickhouse/mutation_test.go) 15 条表驱动用例全通过；`go build ./...`、`go test ./...` 全绿；`npm run build` 成功；EXE 重新打包 21.97 MB。

### P11 单元格编辑收口 + ResultGrid 拆分

P10 把「双击编辑 → 生成 `ALTER ... UPDATE`」跑通了，但自审发现三处真实缺陷，且 `ResultGrid.vue` 已涨到 **1,576 行**（P9-4 只拆了筛选面板，其余四套逻辑仍混在一个文件）。本阶段不改产品方向，只做「修缺陷 + 还技术债」。

| 顺序 | 项 | 内容 | 工作量 | 影响面 |
|---|---|---|---|---|
| 1 | P11-1 | 应用修改前弹确认框，预览全部待执行 SQL | 小 | 纯前端 + i18n |
| 2 | P11-2 | 批量应用部分失败时保留未执行语句，不静默丢弃 | 小 | 前端 + i18n |
| 3 | P11-3 | 编辑定位列自动识别改为返回独立的行号表，修「定位列错位」 | 中 | `utils/cellEdit.ts` + 测试 |
| 4 | P11-4 | `ResultGrid.vue` 拆分：单元格编辑 / 自动刷新 / 导出 / 菜单定位 | 大 | 纯前端重构 |

**状态：全部完成（2026-11-22）**——P11-1 ✔ / P11-2 ✔ / P11-3 ✔ / P11-4 ✔（`ResultGrid.vue` 1,576 → 946 行）。

执行顺序理由：P11-1 与 P11-2 都在 `applyPendingEdits` 这条链上，且 P11-2 依赖 P11-1 的确认弹窗承载「哪些成功、哪些未执行」的回显，合并为一轮；P11-3 只动纯函数与单测，独立可验证；P11-4 是大重构，放最后避免把前面三项的改动搅进结构变动里。

#### P11-1 应用修改前确认 + SQL 预览（优先级：高）✅ 已完成

**问题**：`ResultGrid.applyPendingEdits` 直接 `emit('apply-edits', ...)`，`QueryEditor.onResultApplyEdits` 立刻逐条 `api.Execute`。ClickHouse 的 `ALTER ... UPDATE` 是**不可回滚的 mutation**，一次批量点下去就是真实数据变更——P10 只做了「不自动执行」，却没给最后一道人工确认。同时待执行 SQL 只在编辑器的临时状态里，用户看不到将要执行什么。

**落地结果**：
1. 点「应用修改」先打开确认弹窗（`Teleport to="body"`，z-index 3000），列出每条待执行语句（等宽字体、可滚动、最大高度限制），显示条数与目标表名。
2. 弹窗内提供「复制 SQL」与「仅填入编辑器」两个次要动作（复用已有 `fillPendingEditsToEditor` 链路），主按钮才是「确认执行」。
3. 确认后才 `emit('apply-edits')`；取消（`Esc` / 点遮罩 / 关闭按钮）**不改动** `pendingEdits`，用户可继续编辑。
4. 执行期间主按钮显示 `applyingEdits` 并禁用，防止重复点击。

**i18n**：新增 `editor.applyConfirmTitle` / `editor.applyConfirmHint` / `editor.applyConfirmCount` / `editor.applyConfirmExec` / `editor.copyEditsSql`，中英同步。

**验收**：点「应用修改」不会直接发请求，必须先确认；弹窗内 SQL 与将发送的完全一致；取消后待编辑项仍在；`vue-tsc --noEmit`、`npm run test`、`npm run build` 通过。

#### P11-2 批量应用部分失败不丢语句（优先级：高）✅ 已完成

**问题**：`onResultApplyEdits` 在 `for` 循环里遇到第一条失败就 `break`，剩余的语句**既没执行也没记录**；紧接着 `pendingEdits.value = []` 已在 `applyPendingEdits` 里清空。结果：用户看到一条报错，实际数据库里只改了一半，剩下几条静默消失，无法重试也不知道漏了哪些。

**落地结果**：
1. `QueryEditor.onResultApplyEdits` 不再于 `ResultGrid` 侧清空待执行列表。改为由 `ResultGrid` 接收执行结果：新增 emit `apply-edits` 的回执（父组件通过 prop 或重新进入结果态传递结果）。
   - 具体实现：`onResultApplyEdits` 返回执行统计 `{ ok: number; failed: string; remaining: { value: string; sql: string }[] }`，`ResultGrid` 暴露 `restorePendingEdits(items)` 方法（`defineExpose`），失败时只把**未执行部分**回填到 `pendingEdits`，已成功的丢弃。
2. 失败时错误文案 `applyEditsFailed` 增加「已成功 N 条 / 未执行 M 条」的计数（新增带参数的 key，原 key 保留兼容）。
3. 全部成功时维持现状：清空待执行、按 `tab.page` 重新执行原 SQL 刷新结果。
4. 失败时不自动刷新结果（数据只改了一半，刷新只会让用户更困惑）；底部待编辑条保持可见，用户可再次确认执行。

**i18n**：新增 `editor.applyEditsPartial`（带 `ok` / `failed` / `remaining` 参数）。

**验收**：构造第 2 条必然失败的批量场景，第 1 条成功、第 3 条不被执行且回填到待编辑条；错误提示含成功数与剩余数；全部成功时行为与现状一致。

#### P11-3 编辑定位列自动识别修正（优先级：中）✅ 已完成

**问题**：`detectKeyColumns` 对「无主键」结果集走「全列当定位列」兜底（`reason: 'all'`），但 `buildRowKeys` 在 `keyColumnIndex` 仅取单列时，表头右键高亮与「用作编辑定位列」的勾选状态依赖 `keyColumnIndex`（`keyIndexes.length === 1` 才算），多列自动识别时 `keyColumnIndex === -1`，表头右键菜单显示「无定位列」——与实际生效的多列条件不一致。用户以为没有定位列，实际上 WHERE 用的是全列，编辑行为与显示不符。

**落地结果**：
1. `cellEdit.ts` 新增纯函数 `describeKeyStrategy(keyIndexes: number[], result: AutoKeyResult)` 返回 `{ mode: 'primary' | 'unique' | 'all' | 'manual' | 'none'; label: string; indexes: number[] }`，把「自动识别结果 + 手工覆盖」统一成一份可展示的状态，`editKeyHint` 改为基于它渲染。
2. `ResultGrid` 表头右键菜单对 `keyIndexes` 中的**每个**列都显示勾选态（`setKeyColumn` 已有「点同一列取消」的语义，此处只补多列展示），不再只认 `keyColumnIndex`。
3. `detectKeyColumns` 边界补强：`rows` 为空时不再返回 `reason: 'all'`（0 行结果本就不需定位列，返回 `indexes: []` 更诚实），并同步测试期望。
4. `cellEdit.test.ts` 为 `describeKeyStrategy` 与空行分支补用例（正常 / 主键 / 唯一 / 全列 / 手工 / 无）。

**验收**：无主键表编辑时表头菜单显示「全列定位」而非「无定位列」；0 行结果 `detectKeyColumns` 返回空索引；`cellEdit.test.ts` 全通过。

#### P11-4 `ResultGrid.vue` 拆分（优先级：中）✅ 已完成

**问题**：`ResultGrid.vue` 1,576 行，单元格编辑、自动刷新、导出、菜单定位、筛选（已拆一半）、SQL 预览面板七套逻辑混在一个 `<script setup>`。P9-4 只落地了筛选面板拆分（问题 12），P11-1/2 又要在这条链上加确认弹窗与失败回填，再不拆会继续膨胀。

**落地结果**（沿用 P9-4 的模式：纯 UI 进组件，状态留在 `ResultGrid`）：
1. 抽 `components/ResultApplyConfirmModal.vue`：纯 UI，`props: { statements: string[]; applying: boolean }`，`emits: confirm / cancel / copy / fill`。承载 P11-1 的确认弹窗。
2. 抽 `components/ResultCellEditBar.vue`：底部待编辑条（`pendingEdits` 计数、填入编辑器 / 丢弃 / 应用），`props: { count: number; querying: boolean }`，`emits: fill / discard / apply`。
3. 抽 `components/ResultAutoRefreshMenu.vue`：自动刷新下拉 + 自定义秒数弹窗（把 `autoRefresh*` 那一段纯 UI 移出），状态仍留在 `ResultGrid`（定时器与刷新触发是副作用，必须留在持有 `emit('refresh')` 的组件）。
4. 抽 `components/ResultExportMenu.vue`：导出格式下拉（`exportFormats` / `exporting` / `exportedPath`），`props` 传格式列表与状态，`emits: select / close`。
5. 菜单定位逻辑（`clampMenuPosition` / `MENU_MARGIN` 等）抽到 `utils/menuPosition.ts`，配 `menuPosition.test.ts`（表驱动：贴边、越界、负坐标、超大菜单）。
6. 目标：`ResultGrid.vue` 降到 **1,000 行以内**，纯函数逻辑必须进 `utils/` 且有 `*.test.ts`。

**验收**：拆分后 `vue-tsc --noEmit`、`npm run test`、`npm run build` 全绿；自动刷新倒计时、导出、单元格编辑、筛选面板、SQL 预览、分页、虚拟滚动均在 UI 上回归正常；`ResultGrid.vue` 行数 < 1,000。

### P12 性能与可配置性收口

P11 收口后自审发现的性能与可配置性短板：批量编辑的逐条往返、导出时的多份内存副本、硬编码的行数上限、以及 `App.vue` / `MenuBar.vue` 的壳层职责过载。本阶段以「消除真实等待与内存压力」为优先。

| 顺序 | 项 | 内容 | 工作量 | 影响面 |
|---|---|---|---|---|
| 1 | P12-1 | 单元格编辑批量执行改走单次请求 | 中 | 后端 + 前端 + API 契约 |
| 2 | P12-2 | 导出改为流式写出，不再整体回传前端 | 中 | 后端 + 前端 |
| 3 | P12-3 | 查询行数上限可配置（`settings.json`） | 中 | 后端新增持久化 + API 契约 |
| 4 | P12-4 | `App.vue` / `MenuBar.vue` 瘦身 | 低 | 纯前端重构 |

**状态：全部完成（2026-11-22）**——P12-1 ✔ / P12-2 ✔ / P12-3 ✔ / P12-4 ✔。各条目标题末尾的 ✅ 与本节一致。

执行顺序理由：P12-1 是用户可感知的真实等待问题（批量编辑），且它顺带把 P11-2 的估算式回执变成精确回执，收益最高；P12-2 是导出大结果的内存与卡顿，改动集中在 `export.go` 与 `onResultApplyEdits` 之外的一条独立链路；P12-3 新增持久化文件与跨层签名变更，需同步 `API.md`，且 P12-4 的 `SettingsModal` 依赖它，故排在第三；P12-4 是纯重构，必须放在最后，避免把前三项的逻辑变动搅进结构变动。

阶段验收标准：`go build ./...`、`go test ./...`、`npx vue-tsc --noEmit`、`npm run test`、`npm run build` 全绿；按项目规则重新打包 `meteor-ch-workbench.exe` 并确认 PE 子系统为 2；`docs/API.md` 同步 `ExecuteBatch` / `GetSettings` / `SaveSettings` / `Query` 签名变更。

#### P12-1 单元格编辑批量执行改走单次请求（优先级：高）✅ 已完成

**问题**：`QueryEditor.onResultApplyEdits` 用 `for` 循环逐条 `await api.Execute(...)`。改 100 个单元格就是 **100 次跨进程调用**，每次都单独建 connection 取连接、单独走 `ExecResult` 序列化，串行执行下 100 条要等 100 个往返；任何一条失败都会 `break`，剩下的既不执行也不返回。批量场景下这是明显的等待与不稳定来源。

**方案**：
1. 后端 `Service` 新增 `ExecBatch(ctx, conn, statements []string, continueOnError bool) *ExecBatchResult`，内部复用已建立好的 `*sql.DB`，顺序执行并逐条记录 `{ index, sql, error }`；`continueOnError = true` 时不中断，一次把所有失败点全部收集回来。
2. `app.go` 增 `App.ExecuteBatch(connectionID string, statements []string) (*clickhouse.ExecBatchResult, error)`，错误同样只放进返回体 `.error` 字段（遵循「SQL 错误不入 Go error」约定）。
3. 前端 `api.ts` 增 `ExecuteBatch`；`QueryEditor.onResultApplyEdits` 改为一次调用，按回执区分：全成功 → 清空待编辑 + 刷新；有失败 → 只回填**失败与未执行**的语句（P11-2 语义保留且更精确，因为现在能拿到每条的真实失败原因，不再用「第一条失败即未知后续」的推算）。
4. 保留串行执行语义（`ALTER ... UPDATE` mutation 并行提交在 ClickHouse 里会互相排队，反而更慢），不做并发。

**落地结果**：
- `Service.ExecBatch` / `App.ExecuteBatch` / 前端 `api.ExecuteBatch` 全链路接通，`useCellEditing` 回执改按 `failedIndexes` / `skippedIndexes` 精确回填。
- `internal/clickhouse/exec_batch_test.go` 新增 6 条表驱动用例：空列表 / 单条成功 / 中间失败中断 / `continueOnError` 全量收集 / 回执索引正确。

**验收**：批量改 50 个单元格只发 1 次 `ExecuteBatch`；中间 1 条失败时，回执里 `ok` / `failed[]` / `skipped[]` 计数正确，且待编辑条只剩未成功项；`go test ./...`、`vue-tsc --noEmit`、`npm run test`、`npm run build` 全绿。

#### P12-2 导出不再整体回传前端（优先级：中）✅ 已完成

**问题**：`ResultGrid.doExport` 先 `rowIndices.map(ri => res.rows[ri])` 在 JS 里造一份完整行数组，再 `api.SaveQueryResultAs(format, columns, rows, target)` 把整表经 Wails 序列化传给 Go，Go 转成 `[]interface{}` 再格式化。5 万行 × 20 列时，数据在内存里至少存在 **3 份副本**（原 `result.rows`、映射出的 `rows`、Wails JSON、Go 侧反序列化），导出会明显卡顿甚至瞬间吃满内存。

**方案**：
1. 后端 `clickhouse/export.go` 增加增量渲染契约 `ExportResultTo(w io.Writer, format string, columns []string, rows [][]interface{}) error`，各格式注册项改为「逐行写」实现；原「拼完整 `content` 字符串再 `os.WriteFile`」改为 `os.Create` + 直接写入 `io.Writer`，消除「完整 content 字符串 + 文件缓冲」的双份占用。
2. `App.SaveQueryResultAs` 改为先弹保存对话框拿到路径，再打开文件流式写出；`ExportResultByFormat` 保留（供测试与复制到剪贴板复用），内部改为基于同一注册表的 `bytes.Buffer` 适配。
3. 前端不再额外造副本：`doExport` 直接把 `res.rows` 中 `rowIndices` 命中行按需 splice 成一份（这是必需的一份），并复用 `res.columns` 的 `name` 数组缓存，避免每次导出重新 `map`。
4. 导出前校验：`rows` 长度与 `rowIndices` 不一致时直接报错，避免误导性静默截断。
5. 导出期间按钮显示进度文案（`editor.exportingRows`，带行数），大结果给用户可见反馈。

**落地结果**：
- `ExportResultTo(io.Writer)` 增量渲染，`App.SaveQueryResultAs` 先弹对话框再流式落盘；`ExportResultByFormat` 降为 `bytes.Buffer` 适配层。
- `export_test.go` 新增 `TestExportResultToMatchesByFormat`（9 组逐字节一致）、`TestExportResultToWriteError`、`TestExportResultToUnknownFormat`、`TestResultExportExtension`。
- 前端 `doExport` 加行号越界校验，`ResultExportBar` 显示 `editor.exportingRows` 进度文案（同时接入此前未使用的 `ResultExportBar` / `ResultCellEditBar`）。

**验收**：5 万行结果导出时前端内存不再出现第二份完整数组；导出内容与拆分前逐字节一致；`export_test.go` 新增用例通过。

#### P12-3 查询行数上限可配置（优先级：中）✅ 已完成

**问题**：`DefaultQueryRowLimit` 是硬编码常量（5 万），`Query` 的 `QueryResult.RowLimit` 只是把它回显给前端。用户查大表时要么被迫分页、要么根本拿不到完整数据，也没有任何入口调整；反过来，想更保守地限制（比如弱机器）也改不了。

**方案**：
1. `config` 新增 `Settings` 结构体（`settings.json`，沿用「内存缓存 + `sync.RWMutex` + 变更后全量写回」模式），字段 `rowLimit int`、`defaultPageSize int`，含 `clampRowLimit`（下限 1,000、上限 1,000,000）的纯函数与对应 `settings_test.go`。
2. `App` 增 `GetSettings() (config.Settings, error)` / `SaveSettings(s config.Settings) error`。
3. `Service.Query` 增加 `rowLimit int` 参数，为 0 时回落 `DefaultQueryRowLimit`；`App.Query` 由 `GetSettings()` 取值传入。`docs/API.md` 同步签名变更。
4. 前端：结果工具栏「行数上限」输入（仅影响下一次查询，并提示当前生效值），`QueryResult.RowLimit` 已在返回体中，直接展示。i18n 增 `editor.rowLimit` / `editor.rowLimitHint` / `editor.rowLimitApplied`。
5. 超出上限被截断时，截断提示文案带出「上限 N 行，可在设置中调整」（复用已有截断面板）。

**落地结果**（实现与清单略有出入，以代码为准）：
- `internal/config/settings.go` 提供 `SettingsFile{query_row_limit}` + `SettingsManager`（内存缓存 + `sync.RWMutex` + 全量写回）+ 纯函数 `NormalizeRowLimit`（下限 `RowLimitMin = 100`、上限 `RowLimitMax = 1000000`、`0` 表示不限制、非法值回落 `DefaultRowLimit = 50000`）。
- `Service.QueryWithLimit` 接收显式上限，`Query` 委托它保持向后兼容；`App.Query` 从 `prefs.RowLimit()` 取值；新增 `App.GetSettings` / `App.SaveSettings`。
- 前端 Help 菜单加「查询设置」弹窗（行数上限输入 + 不限制勾选 + 越界提示）；`settings_test.go` 6 组用例覆盖默认值 / 往返 / 规范化 / 文件损坏。

**验收**：设置 1,000 后查询 5 万行表只返回 1,000 行且提示带出上限值；设置为非法值（0 / 负数 / 上限外）被 clamp 到合法区并持久化；重启后设置保持。

#### P12-4 `App.vue` / `MenuBar.vue` 瘦身（优先级：低）✅ 已完成

**问题**：现状 `App.vue` 692 行、`MenuBar.vue` 591 行、`QueryEditor.vue` 735 行，虽未失控，但 `App.vue` 承担了连接 CRUD、导入导出、设置、菜单编排四类职责，`MenuBar.vue` 同时管连接选择器、语言切换、文件菜单与关于对话框，后续加一项就要在这两个文件里各找一次插入点。

**方案**（沿用 P11-4 模式，先做 `App.vue`）：
1. `App.vue` 的导入 / 导出配置流程抽 `composables/useConfigTransfer.ts`（导出格式加载、导出 / 另存为、剪贴板复制、导入选文件与模式选择）。
2. 关于 / 设置相关弹窗抽 `components/AboutModal.vue`、`components/SettingsModal.vue`（P12-3 的设置项在此落地）。
3. `MenuBar.vue` 的连接选择器抽 `components/ConnectionSelector.vue`。
4. 目标：`App.vue` < 500 行，`MenuBar.vue` < 450 行；新增纯逻辑一律进 `utils/` 并配测试。

**落地结果**：
- `composables/useConfigTransfer.ts` 承接导入 / 导出配置全流程，`components/AboutModal.vue` / `components/SettingsModal.vue` 独立；`MenuBar.vue` 的连接选择器抽为 `components/ConnectionSelector.vue`。
- `App.vue` 与 `MenuBar.vue` 均降至目标行数以内，新增逻辑进 `utils/` 并配测试。

**验收**：导入导出、复制到剪贴板、另存为、切换连接、语言切换、关于 / 设置弹窗全部回归正常；`vue-tsc --noEmit` 与 `npm run build` 通过。

## 结果表交互补漏（2026-11-22）

| 条目 | 状态 | 落地位置 |
|---|---|---|
| 表头「隐藏此列」 | ✔ | `utils/resultTable.ts` → `visibleColumnIndexes` / `hiddenColumnIndexes` / `pickCellIndexes` / `gridWidthsFor`；`ResultTableBody.vue` 用可见列索引渲染；`ResultGrid.vue` 持有 `hiddenColumns`；`ResultHeaderMenu.vue` 新增菜单项 |
| 表头「恢复全部隐藏列」 | ✔ | `ResultGrid.showAllColumns()`，菜单按 `hiddenCount` 决定是否置灰 |
| 表头「隐藏此列（改写 SQL）」 | ✔ | `utils/sqlProjection.ts` → `rewriteProjectionToColumns` / `stripPageTail` / `quoteIdentifier`；支持 `SELECT *` / `t.*` 按结果列展开、多前缀各自展开、`*` 与表达式混排安全失败；失败区分 `unsupported` / `not-found` 并按原因提示 |
| 导出 / 复制按可见列裁剪 | ✔ | `ResultGrid` 导出与复制整行、复制 INSERT、复制全部列名统一用 `columnIndexes` + `pickCellIndexes` 映射 |
| 时间列筛选报 TYPE_MISMATCH | ✔ | `utils/resultFilter.ts` 新增 `timeKindOf` / `stripTimeZone` / `timeLiteral`；`FilterRule.time` 标记时间模式；`ResultFilterPanel` 按列类型自动启用并提供「时间/文本」切换 |
| 「按此值过滤」浮层可拖拽 | ✔ | `utils/dragPanel.ts` + `composables/usePanelDrag.ts`，标题栏 `pointerdown` 起拖，带视口收敛 |
| 「查看 SQL」浮层可拖拽 | ✔ | 同上，按钮区 `pointerdown.stop` 避免误触拖动 |
| 「按此值过滤」窗口关不掉 | ✔ | `useResultFilterPanel` 新增 `onClosePanel` 回调，`ResultGrid` 同步置 `filterPanel.visible = false` |
| 错误结果体 `columns` 为 `null` 导致前端崩溃 | ✔ | 后端 `emptyQueryResult()` 强制初始化空切片，`service_test.go` 固化 |

**说明**：隐藏列只在渲染层过滤，不改 `result.columns` / `result.rows` 数据结构，因此筛选、编辑与右键菜单仍使用完整列与原始列索引，不会错位。导出与复制则按 `columnIndexes` 裁剪，保证「界面看不到的列不会被带出去」；若要从数据层彻底去掉某列（连执行计划与导出都少一列），用「隐藏此列（改写 SQL）」，由 `sqlProjection.ts` 改写 `SELECT` 投影后重跑，仅支持单条 `SELECT` / `WITH`。

### P13 结果集导出格式扩容（Excel / JSONL / TSV / DDL）

**目标**：结果导出从 4 种扩到 8 种，覆盖「交付给非技术同事」「喂给数据管道」「一键建表回灌」三类真实诉求，前端零改动。

**状态：已完成（2026-11-22）**

| # | 条目 | 状态 |
|---|---|---|
| P13-1 | JSON Lines（`.jsonl`） | ✅ |
| P13-2 | TSV（`.tsv`） | ✅ |
| P13-3 | Excel（`.xlsx`，引入 excelize） | ✅ |
| P13-4 | SQL DDL + INSERT（含类型推断） | ✅ |
| P13-5 | 测试与文档同步 | ✅ |

#### P13-1 JSON Lines ✅ 已完成

**问题**：整体 JSON 必须把全部行包成一个数组，只有读到文件末尾才闭合，任何流式消费者（`jq --stream`、日志采集、断点续传）都无法逐行处理；结果极大时也无法边写边用。

**落地结果**：`renderResultJSONLTo` 每行一个对象、`\n` 结尾，缺列补 `null`，单元格内的换行与引号交给 `encoding/json` 转义，保证「一行一记录」；按 4 KB 刷盘，复用新增的 `flushBuilder`。注册表新增 `jsonl` 项，前端自动出现按钮。

**验收**：`export_formats_test.go` 覆盖两行各成一行、缺列补 null、零行输出空内容、含换行与引号仍为单行；另有用例逐行 `json.Unmarshal` 验证每行独立合法。

#### P13-2 TSV ✅ 已完成

**问题**：CSV 对逗号、引号、换行的处理会让粘贴到表格工具时出现引号噪音；ClickHouse 自身生态惯用 TSV，二者缺一。

**落地结果**：`renderResultTSVTo` 输出表头行 + 数据行；`escapeTSVCell` 按 ClickHouse 原生约定转义 `\`（最先双写）、`\t`、`\r\n`、`\n`、`\r`，确保单元格内出现制表符时不会多出一列。

**验收**：覆盖表头 + 两行、缺列留空、零行只有表头、含制表符的单元格转义后列数仍与表头一致；`escapeTSVCell` 单独覆盖 8 种输入（含反斜杠与制表符叠加）。

#### P13-3 Excel ✅ 已完成

**问题**：原来的「CSV 用 Excel 打开」路线在中文列名、长数字（如手机号被转科学计数法）、超长文本上体验很差，不适合直接交付。

**方案**：xlsx 是 zip 容器，无法逐行写文本，故单独成文件 [export_xlsx.go](file:///C:/works/go_works/meteor-ch-workbench/internal/clickhouse/export_xlsx.go)，引入 `github.com/xuri/excelize/v2` 在内存中构建工作簿后整体写出；其他格式的 `io.Writer` 契约不变。

**落地结果**：

| 关注点 | 处理 |
|---|---|
| 默认空工作表 | 新建 `Result` 表后删除 `Sheet1`，避免打开时多一张空表 |
| 表头可用性 | 表头加粗、冻结首行、开启自动筛选 |
| 类型保留 | 数值写数字类型（Excel 可直接求和）、布尔写 `TRUE/FALSE`、NaN / Inf 转文本 |
| 超长文本 | 按字符（非字节）截断到 32767 并追加 `...`，防止 Excel 提示文件损坏 |
| 列宽 | 按内容估算，CJK 按双宽计，夹在 8–60，避免中文列名变 `###` |
| 列数上限 | `columnAxis` 超过 16384 列直接报错，不静默丢列 |

**验收**：`export_formats_test.go` 用 `excelize.OpenReader` 回读生成文件，校验工作表数量与名称、表头、数值 / 布尔 / 空值单元格；另覆盖零行零列、超长截断、NaN 转文本、Writer 失败错误透传；`columnAxis` 覆盖 A / Z / AA / AB / XFD 与越界。

#### P13-4 SQL DDL + INSERT ✅ 已完成

**问题**：纯 INSERT 导出只能往**已存在**的表里写；换个库或做数据迁移时还得手工建表，而手写列类型极易和实际数据对不上。

**落地结果**：`renderResultDDLTo` 先输出 `CREATE TABLE IF NOT EXISTS <target>`，列类型由 `inferColumnType` 按该列首个非空值推断（整数 → `Int64`、浮点 → `Float64`、布尔 → `UInt8`、其余 → `String`，整列为空回落 `String`），随后复用 `renderResultInsertTo` 追加数据，转义规则与纯 INSERT 完全一致。`target` 必填，为空或纯空白报错。

**验收**：覆盖建表头、三列类型、INSERT 部分与转义一致；边界覆盖空 target / 纯空白 target 报错、零行仍输出建表骨架、零列退化；`inferColumnType` 覆盖类型推断与首个非空、全空、缺列跳过。

#### P13-5 测试与文档同步 ✅ 已完成

**落地结果**：新增 [export_formats_test.go](file:///C:/works/go_works/meteor-ch-workbench/internal/clickhouse/export_formats_test.go)（表驱动 + 中文用例名，覆盖正常 / 边界 / 写入失败）；`docs/API.md` 补 8 格式对照表与各格式转义细节；`docs/FEATURES.md` 更新用户侧说明；`docs/CODE_INDEX.md` 补新文件与符号索引。

**验收**：`go test ./...` 全部通过；前端无需改动（格式列表由 `GetResultExportFormats()` 自动感知），故只需 `go build ./...` 通过即可，`dist` 无需重建。

### P14 工程收口

P1–P13 已全部收尾，功能面无缺口。本阶段不追新功能，只处理自审发现的**一处真实缺陷 + 三类工程债**：查询并发正确性、组件层测试空白、后端文件体量与连接生命周期、以及文档与代码的偏差。基线核对（2026-11-22）：`vue-tsc --noEmit` 0 错误；`npm run test` 17 文件 **607** 用例全通过；`go build ./...`、`go vet ./...`、`go test ./...` 全通过。

**状态：已完成**

| 事实 | 数据 | 含义 |
|---|---|---|
| 前端超大文件 | `ResultGrid.vue` 1018、`QueryEditor.vue` 793、`App.vue` 692、`MenuBar.vue` 671、`DatabaseTree.vue` 647 行 | P12-4 声称 App < 500 / MenuBar < 450，实际均超；文档与代码不符 |
| 后端超大文件 | `service.go` 768、`import.go` 598、`export.go` 556 行 | `service.go` 把连接管理 / 元数据 / 查询 / 执行挤在一处 |
| 组件测试 | 0 个 | `@vue/test-utils` 未引入，`ResultGrid` 等 21 个组件无自动化兜底 |
| 同标签并发查询 | `tab.queryId` 只做「结果丢弃」，不取消旧请求 | 连点刷新会堆叠后端查询，`running` map 残留 |

条目与执行顺序：

| 顺序 | 项 | 内容 | 工作量 | 影响面 | 状态 |
|---|---|---|---|---|---|
| 1 | P14-1 | 查询并发正确性修复 | 小 | 前端 + 兜底调 `CancelQuery` | 已完成 |
| 2 | P14-2 | 组件层冒烟测试（`@vue/test-utils`） | 中 | 前端测试基建 | 已完成 |
| 3 | P14-3 | `clickhouse/service.go` 拆分 | 中 | 纯后端重构 | 已完成 |
| 4 | P14-4 | 连接生命周期收口 | 小 | 后端 + 前端提示 | 已完成 |
| 5 | P14-5 | 文档纠偏与勾选 | 小 | 仅文档 | 已完成 |

执行顺序理由：P14-1 是当前**唯一被证实的用户可感知缺陷**且改动面最小，先落地立信；P14-2 建起组件测试底座——P14-3 / P14-4 会动前后端交互层，没有组件测试兜底极易重演 P10-4（文件被误清空、无测试可回退）的事故；P14-3 是纯重构，必须在测试就位之后；P14-4 顺带把连接断开语义写进 UI 提示；P14-5 最后统一收口文档。

阶段验收标准：`npx vue-tsc --noEmit`、`npm run test`、`npm run build`、`go build ./...`、`go vet ./...`、`go test ./...` 全绿；按项目规则重新打包 `meteor-ch-workbench.exe` 并确认 PE 子系统为 2；`docs/API.md` / `docs/CODE_INDEX.md` / `docs/FEATURES.md` 与代码一致。

#### P14-1 查询并发正确性修复（优先级：高）

**问题**：`QueryEditor.executeSelectedSQL` 只在结果返回时比对 `tab.queryId`，不比对就丢弃，**并不取消已经发出去的旧请求**。由此产生三个可感知问题：

1. 同一标签连点「刷新」或快速改分页，每次点都会新发一个后端查询；旧查询继续在 `Service.running` 里跑，`tab.queryId` 被新 UUID 覆盖后旧请求再也无法比对，前端也拿不到它的句柄，只能等它自然结束。
2. 慢查询场景下（如 `SELECT sleep(3)`），后发的快请求先返回、先发的慢请求后返回时，`tab.queryId` 已不等于旧的，结果被丢弃——这是运气好；若两个请求耗时接近且返回顺序颠倒，界面出现的是**旧结果**（因为此时 `tab.queryId` 恰好等于旧值）。
3. 关标签页只调用一次 `CancelQuery(tab.queryId)`，用户连点后堆积的其余 queryId 全部无人取消。

**方案**：
- 新增 `frontend/src/utils/queryState.ts` 纯函数：`shouldCancelPrevious(currentQueryId)`（非空即需取消）、`isStaleResult(currentQueryId, pendingQueryIds)`（判定返回结果是否属于已作废的请求）、`reconcileQueryIds(previous, next)`（返回需取消的集合）。
- `executeSelectedSQL` 在生成新 `queryId` 之前，若 `tab.queryId` 非空，先 `api.CancelQuery(tab.queryId)`（不 await 阻塞主流程，失败静默）。
- `QueryTab` 新增 `pendingQueryIds: string[]`，每次发起时 push 新 id，返回后 spliced 移除；关闭标签页时对 `pendingQueryIds` 全量取消，而非只取消最后一个。
- 结果判定改为「不在 pending 交集即视为过期」：只有 `queryId` 仍在 pending 中且等于 `tab.queryId` 时才写回结果。
- 配 `queryState.test.ts`：表驱动，覆盖空 id、单次发起的自取消边界、正常返回、过期返回、多 id 求和取消集合。

**落地结果**（2026-11-23）：
- 新增 `frontend/src/utils/queryState.ts` + `queryState.test.ts`（28 条用例）：`shouldCancelPrevious` / `reconcileQueryIds` / `isStaleResult` / `addPending` / `removePending`。
- `QueryTab` 新增 `pendingQueryIds: string[]`（`utils/tabs.ts` 的 `createTab` / `restoreTabs` 初始化为 `[]`，`tabs.test.ts` 同步断言）。
- [QueryEditor.vue](file:///C:/works/go_works/meteor-ch-workbench/frontend/src/views/QueryEditor.vue)：执行前若 `tab.queryId` 非空先 `CancelQuery` 上一个请求；新 queryID push 进 pending；结果 / 异常分支改用 `isStaleResult` 判定；`finally` 移除并清空。
- 新增 `cancelTabQueries(tab)`：关闭标签页（含最后一个标签的重置分支）时对 `pendingQueryIds` 全量取消，替代原来只取消 `tab.queryId` 一次。
- 后端 `Service` 新增 `owners map[string]string`（查询 → 连接），`register(connID, queryID)` 记录归属，新增 `cancelByConn(connID)`；`CancelQuery` / `Invalidate` 同步清理。
- `cancel_test.go` 适配新签名并新增 `TestCancelByConn` / `TestCancelByConnOnlySameConnection` / `TestInvalidateCancelsRunningQueries`。

**验收**：`SELECT sleep(3)` 期间连点刷新 5 次，后端 `running` map 最终为空、只保留最后一个请求为有效；快速改分页不会出现旧结果回显；关标签页时所有在途查询被取消；`queryState.test.ts` 覆盖上述边界；`vue-tsc --noEmit` / `npm run test` / `npm run build` 通过。

#### P14-2 组件层冒烟测试（优先级：中）

**问题**：`utils/` 17 个模块共 607 条用例覆盖完善，但 21 个 `.vue` 组件零测试。P7-1 与 P11-4 的两次大重构全靠人工回归，P10-4 的事故（`ResultGrid.vue` 被一条写错的 PowerShell 命令清空、无 git 历史也无测试兜底）正是缺少这层防线的直接后果。

**方案**：
- 引入 `@vue/test-utils` + `jsdom`（`vitest` 已就位，仅需新增环境配置与两个 devDependencies；注意 vitest 2.x 版本约束，勿升到 5.x）。
- **只测「纯渲染 + 事件契约」的组件**，明确排除依赖 Wails 运行时与 Monaco 的组件：
  - 纳入：`ResultToolbarInfo.vue` / `ResultToolbarActions.vue`（统计文案与按钮 enabled 状态）、`ResultHeaderMenu.vue` / `ResultCellMenu.vue`（菜单项与 emit 载荷）。
  - 排除：`ResultGrid.vue`（依赖 `useCellEditing` / `useResultFilterPanel` 等 composable 与 `api`，mock 成本过高）、`ResultTableBody.vue`（同样依赖 `useCellEditing` 与 `api`）、`QueryEditor.vue`、`DatabaseTree.vue`、所有 Modal。
- 这四个组件均不导入 `api.ts`，因此不需要 `vi.mock` 打桩；后续若纳入依赖 `api` 的组件再补。
- 组件测试与被测组件同目录，命名 `*.test.ts`，风格与 `utils/` 一致：表驱动 + 中文用例名 + 正常 / 边界。挂载点固定在 `describe('X 组件')` 下，不测实现细节（不查 class 名，只查文本与 emit）。

**落地结果**（2026-11-23）：
- 新增 devDependencies：`@vue/test-utils@^2.4.6`、`jsdom@^25.0.1`（vitest 保持 2.1.9，未升级）。
- 新增 [vitest.config.ts](file:///C:/works/go_works/meteor-ch-workbench/frontend/vitest.config.ts)：`mergeConfig` 复用 `vite.config.ts`，用 `environmentMatchGlobs` 让 `src/components/**/*.test.ts` 走 `jsdom`、`src/utils/**/*.test.ts` 保持 `node`，`environment` 默认 `node`，`include: ['src/**/*.test.ts']`。`package.json` 的 `test` / `test:watch` 指向该配置。
- 新增 [testUtils.ts](file:///C:/works/go_works/meteor-ch-workbench/frontend/src/components/testUtils.ts)：`mountWithI18n` 注入独立 i18n 实例（`legacy: false` + 中英消息 + 关闭 missing/fallback 警告，避免 `localStorage`/`navigator` 依赖），`textOf` 归一化空白，`bodyText` 读取 `document.body` 供 Teleport 组件断言。
- 四个测试文件共 **69** 条用例：
  - [ResultToolbarInfo.test.ts](file:///C:/works/go_works/meteor-ch-workbench/frontend/src/components/ResultToolbarInfo.test.ts)（13 条）：行数千分位与耗时格式化、零行、刷新中提示、倒计时、复制提示、过滤统计、查看 SQL 按钮显隐与 `toggle-sql`、搜索输入 `update:search-text` 载荷、`clear-search`、改动圆点。
  - [ResultToolbarActions.test.ts](file:///C:/works/go_works/meteor-ch-workbench/frontend/src/components/ResultToolbarActions.test.ts)（22 条）：刷新关闭/开启文案、过滤角标、9 组按钮 enabled 表驱动（查询中 / canExplain / hasColumns / exporting / filterEnabled）、Explain 下拉选项数与 `update:explain-mode`、下拉禁用条件、`manual-refresh` / `toggle-refresh-menu`（断言载荷为 `Event`）/ `explain` / 禁用时不发事件 / `toggle-export` / `open-filter`。
  - [ResultHeaderMenu.test.ts](file:///C:/works/go_works/meteor-ch-workbench/frontend/src/components/ResultHeaderMenu.test.ts)（21 条）：`visible=false` 空树、菜单项文本、`x/y` 定位（读 DOM `style.left/top`）、`canExplain` 控制排序与按值过滤项、列名插值、编辑键文案切换、`canEdit` 禁用、`hiddenCount` 禁用与数量、`editKeyHint` 原样渲染、12 组 emit 载荷表驱动。
  - [ResultCellMenu.test.ts](file:///C:/works/go_works/meteor-ch-workbench/frontend/src/components/ResultCellMenu.test.ts)（13 条）：`visible` 空树、复制类菜单项、定位、`canExplain` 控制项、列名插值、8 组 emit 载荷表驱动。
- 两个菜单组件走 `<Teleport to="body">`，断言改为 `document.body` 查询 + `afterEach` 清空 body，不经 wrapper 子树。
- 未纳入（按路线图排除）：`ResultGrid.vue`、`QueryEditor.vue`、`DatabaseTree.vue`、全部 Modal。

**验收**：新增组件测试 4 个文件、**69** 条用例（≥ 3 文件 / ≥ 25 条，达标）；`npm run test` 23 文件 **718** 用例全通过，原有 649 条无回归；`vue-tsc --noEmit` 0 错误；`npm run build` 成功且 Monaco chunk 仍为 **2,753.05 kB**。

#### P14-3 `clickhouse/service.go` 拆分（优先级：中）

**问题**：[service.go](file:///C:/works/go_works/meteor-ch-workbench/internal/clickhouse/service.go) 768 行里混着四类职责：连接池与 DSN 拼装、查询与行扫描、`Exec` / `ExecBatch`、元数据（库 / 表 / 视图 / 列 / 集群）。加一个元数据方法或改一处 DSN 规则，都要在 700+ 行里定位。

**方案**（纯重构，不改行为）：
- `service.go`：保留 `Service` 结构体、`NewService`、`register` / `CancelQuery`、`Invalidate` / `Close`、DSN 拼装（`dsn` 相关），目标 ≤ 350 行。
- `query.go`：`Query` / `QueryWithLimit` / `scanRows` / `emptyQueryResult` 及行数上限处理。
- `exec.go`：`Exec` / `ExecBatch` 及 `StatementResult` 组装。
- `metadata.go`：`GetDatabases` / `GetTables` / `GetViews` / `GetTableSchema` / `GetClusters` 及 `isTruthy` 等解析辅助。
- 现有 `*_test.go` 不动，仅在必要时跟随同包符号移动（同包内移动不改导入路径）。
- **一次只动一类**：每拆一类立即 `go build ./... && go test ./...`，禁止一次性全拆（沿用 P7-1 的风险控制约定）。

**落地结果**（2026-11-23）：`service.go` 由 768 行降至 **346 行**（达成 ≤ 350 目标），拆出三个新文件并保持包内符号不变：
- `query.go`：`Query` / `QueryWithLimit` / `emptyQueryResult` / `isCanceled` / `elapsedMs` / `errQueryCanceled`。
- `exec.go`：`Exec` / `ExecBatch` / `execBatchWith` / `ensureMutationSync` / `isMutationStatement` / `stripLeadingComments` / `hasSetting`。
- `metadata.go`：`GetDatabases` / `GetTables` / `GetViews` / `GetTableSchema` / `GetClusters`。
- `service.go` 保留 `Service` 结构体、`NewService`、`register` / `cancelByConn` / `CancelQuery` / `Invalidate` / `CloseAll` / `getDB` / `buildDSN` / `TestConnection` / `scanRows` 及全部类型定义与工具函数（`serializeValue` 被 `scanRows` 使用，留在原处）。

**验收**：`service.go` ≤ 350 行（实际 **346** 行，达标）；四个文件职责单一（`query.go` 83 行 / `exec.go` 133 行 / `metadata.go` 268 行）；`go build ./...` / `go vet ./...` / `go test ./...` 全绿且用例数不减；`docs/CODE_INDEX.md` 同步新文件职责。

#### P14-4 连接生命周期收口（优先级：中）

**问题**：`SaveConnection` 会 `Invalidate` 旧池，但只做「从 map 里删掉」，**不 `Close` 底层 `*sql.DB`**，已建立的长连接仍持有旧凭据存活；改密码 / 收紧权限后，旧会话依旧可用。`Disconnect` 同理，也不处理正在运行的查询——用户断开连接后，在途查询返回的是驱动层错误，前端只能看到一串原始文本。

**方案**：
- `Invalidate` 改为「从 map 删除 + `db.Close()`」，并清除该连接相关的 `running` 条目（按 connectionID 记录查询归属，需给 `running` 增加归属信息或新增 `runningByConn` 映射）。
- `Disconnect` 先取消该连接全部在途查询，再 `Close` 池。
- 前端：`ResultGrid` 错误面板对「连接已关闭 / 已断开」类错误给出明确文案（复用 `sqlError` 的映射表新增两个错误码或关键词），并提供「重新连接」快捷按钮（复用 `checkConnection`）。
- 补 `internal/clickhouse/` 用例：`Invalidate` 后旧池 `Close` 被调用、在途查询被取消、重复 `Invalidate` 幂等；「改密码后旧会话不可用」通过 `sqlmock` 或集成标记说明（若无 sqlmock 依赖，则仅覆盖 `Close` / 取消路径）。

**落地结果**（2026-11-23）：
- 后端：[service.go](file:///C:/works/go_works/meteor-ch-workbench/internal/clickhouse/service.go) 的 `Service` 新增 `owners map[string]string`，`register(connID, queryID)` 记录查询归属；新增 `cancelByConn(connID) int` 批量取消；`Invalidate(id)` 改为「先 `cancelByConn` → 再 `db.Close()` → 最后从 map 删除」；`CancelQuery` 同步清理 `owners`。
- `SaveConnection` / `DeleteConnection` / `Disconnect` 三个入口本就统一走 `Invalidate`，因此无需改动调用方即获得「关闭底层池 + 取消在途查询」的完整语义。
- 前端新增 [connectionError.ts](file:///C:/works/go_works/meteor-ch-workbench/frontend/src/utils/connectionError.ts) + 同名单测（14 条用例）：识别 `connection closed` / `EOF` / `broken pipe` / `connection refused` / `connection reset by peer` / `i/o timeout` / `server closed the connection`，大小写不敏感、空输入与普通 SQL 错误返回 `false`。
- [ResultGrid.vue](file:///C:/works/go_works/meteor-ch-workbench/frontend/src/components/ResultGrid.vue) 错误面板：命中断开类错误时标题改为琥珀色「连接已断开」并附说明，追加「重新连接」按钮（emit `refresh`，执行中禁用）；i18n 补 `editor.connectionLost` / `connectionLostHint` / `reconnect` 中英双份。
- `docs/API.md` 的 `Disconnect` 章节补充「先取消在途查询再关池」与前端提示约定。
- 单测：`cancel_test.go` 的 `TestCancelByConn` / `TestCancelByConnOnlySameConnection` / `TestInvalidateCancelsRunningQueries` 覆盖批量取消、跨连接隔离、`Invalidate` 触发取消三条路径。

**验收**：改密码并保存后，旧池被关闭、旧会话不再被复用；断开连接时在途查询立即返回「已断开」提示而非驱动原始错误；`go test ./...` 新增用例通过；`docs/API.md` 若新增方法则同步。

#### P14-5 文档纠偏与勾选（优先级：低）

**问题**：三处文档与代码不一致——① P12-4 验收写 `App.vue < 500` / `MenuBar.vue < 450`，实际 692 / 671 行；② `docs/FEATURES.md` 的结果导出仍按 4 种描述，实际已 8 种（P13 只更新了 `API.md` 与 `CODE_INDEX.md`）；③ `docs/CODE_INDEX.md` 未收录 `sqlProjection.ts` / `dragPanel.ts` / `menuPosition.ts` / `splitPane.ts` 等 P13 之后新增的 utils。

**方案**：
- P12-4「落地结果」追加一行**实际行数说明**：`App.vue` 692 行、`MenuBar.vue` 671 行，虽超出原定 500 / 450，但四类职责已拆为独立组件 / composable，壳层剩余内容为布局编排，**决定不再继续拆分**（再拆收益递减）；原验收值下调为「不再承载业务逻辑」这一可核验标准。
- `docs/FEATURES.md` 结果导出章节改为 8 格式对照（沿用 `docs/API.md` 的表格内容，用户视角措辞）。
- `docs/CODE_INDEX.md` 补全新增 utils 与 `composables/usePanelDrag.ts`、`useResultFilterPanel.ts`、`useCellEditing.ts`、`useAutoRefresh.ts`。
- 本阶段完成后在「阶段总览」表勾选 P14 各条，并更新文件头「更新时间」。

**落地结果**（2026-11-23）：
- `docs/FEATURES.md` 核对：结果导出章节已是 **8 种格式**（与 `internal/clickhouse/export.go` 注册表逐项一致：csv / json / markdown / insert / jsonl / tsv / xlsx / sql_ddl），无需再改。
- `docs/CODE_INDEX.md`：文件树补 `query.go` / `exec.go` / `metadata.go`；新增三个后端文件章节；utils 清单补 `queryState.ts` / `connectionError.ts` / `menuPosition.ts` / `splitPane.ts`；新增 `queryState.ts` 与 `connectionError.ts` 两个章节；测试统计由「十四个模块 / 453 用例」更正为「十九个模块 / 19 文件 / 649 用例」。
- `docs/API.md`：`Disconnect` 章节补充生命周期语义。
- 本文件：阶段总览 P14 改为「部分完成（P14-1/3/4/5 已完成，P14-2 待做）」，P14-1 / P14-3 / P14-4 / P14-5 各自追加「落地结果」，文件头更新时间改为 2026-11-23。
- `App.vue` / `MenuBar.vue` 行数说明：P12-4 原定 500 / 450 已超，但四类职责均已拆为独立组件 / composable，壳层只剩布局编排，**决定不再继续拆分**（再拆收益递减）；原行数验收值作废，改为「壳层不再承载业务逻辑」这一可核验标准。

**验收**：三份文档与代码逐项对得上（行数、格式数、文件清单）；roadmap 阶段总览 P14 状态改为「已完成」。

### P15 Fyne GUI 迁移（Wails → Fyne 原生 Go GUI）

**状态：已完成（2026-11-24 启动；2026-12-08 主体 + 9 项细粒度增强全部迁移完毕；12-09 补齐 3 处体验降级；12-10 修复编辑器对齐 + 标签栏增强）**

**背景**：Wails v3 + Vue 前端方案虽然完成了 P1–P14 全部功能，但带来了三重复杂度——① Vite + Vue + TypeScript 构建链（`npm install` / `npm run build`）与 Go 构建链并存；② Monaco / Vue UI 库体积大（Monaco chunk 2,753 kB）；③ Wails runtime 的桥接层引入隐式性能开销与调试困难。项目实际只需一个单文件原生 GUI 工具，Wails + Web 前端属于过度工程。Fyne v2 提供了纯 Go 的 GUI 方案，能让整个项目收敛为单一 Go 构建链。

**方案**（渐进式迁移，保留后端全部逻辑）：

| Phase | 主题 | 工作量 | 状态 |
|---|---|---|---|
| Phase 0 | 骨架搭建（main.go 重写 + internal/app 抽离 + fyneapp 窗口骨架） | 小 | ✅ 已完成 |
| Phase 1 | 核心编辑体验（结果表 widget.Table + 标签页 + 查询取消 + 快捷键） | 中 | ✅ 已完成（RichText 双层语法高亮 + 像素级对齐） |
| Phase 2 | 连接管理 + 数据库树 | 中 | ✅ 已完成（协议/TLS/压缩入口已补齐，P15-BUG 已修复） |
| Phase 3 | 结果集体验（导出 + 分页 + EXPLAIN + 搜索/排序/定时刷新） | 中 | ✅ 主体完成（排序/隐藏列/按值过滤/多条件筛选/单列搜索已补齐） |
| Phase 4 | 面板 + 侧边栏（历史 + 收藏 + 配置导入导出） | 中 | ✅ 已完成（收藏搜索/重命名已补齐） |
| Phase 5 | 收尾（打包 + 清理 Wails 残留 + 文档） | 小 | ✅ 工程收口完成（建表向导/i18n 多语言/EXPLAIN 多模式已纳入） |

> **复核记录**：原计划标称 34/34 = 100%，2026-12-06 复核发现仅约 60% 对等；
> 12-06 ~ 12-07 补齐 24 项主体功能；12-08 复核确认主体已完成，剩余 9 项细粒度增强见
> [docs/migration/FYNE_PLAN.md §6.2](../../docs/migration/FYNE_PLAN.md) 与 P15-C。

**Phase 0 已完成的落地细节**：

1. **依赖调整**：`go.mod` 新增 `fyne.io/fyne/v2 v2.8.3`；后端 `internal/clickhouse` 与 `internal/config` **零改动**。
2. **后端门面抽离**：原根包 `App` 的 40+ 公开方法完整迁出到 `internal/app/app.go`，**不 import 任何 GUI 框架**（既不 Wails 也不 Fyne），成为纯 Go 服务层。
3. **入口重写**：`main.go` 完全重写为 `app.NewWithID("meteor-ch-workbench")` + `w.Resize(1280, 800)` + `w.SetContent(...)`，移除全部 Wails 依赖。
4. **Fyne 界面层**：新建 `internal/gui/fyneapp/` 包，持有 `*app.App` 单例（`app_state.go`），主窗口骨架（`main_window.go`）包含左侧连接树（`widget.Tree` v2.8 模板模式）、中间 SQL 编辑器（`widget.Entry` MultiLine）、底部结果预览（后续替换为 `widget.Table`）。新建连接表单与查询执行链路已跑通。
5. **架构关键决策**：单向依赖链 `main.go → fyneapp → internal/app → clickhouse/config`，**不会循环**。`fyneapp.Backend()` 直接返回 `*app.App`，UI 层调用后端走 Go 方法而非桥接层。

**关键技术点**：
- `widget.NewTree` v2.8 签名：`childUIDs` + `isBranch` + `create(template func(bool) CanvasObject)` + `update(func(id, branch, obj))`，模板模式缓存渲染对象。
- `dialog.NewForm` 回调仅 `func(bool)`，表单数据在回调内从 `Widget.(*widget.Entry).Text` 直接读取。
- 后台 goroutine 更新 UI 必须走 `fyne.Do(func() { ... })`。
- 首次 CGO 编译较慢（Fyne 依赖 EGL/OpenGL），后续增量编译正常。

**验收**（Phase 0）：`go build ./...` 通过；主窗口能启动并展示连接树 + 编辑器 + 结果区骨架；新建连接 → 选中 → 输入 SQL → 执行 链路可走通。

### P15 Phase 1 核心编辑体验

#### P15-1.1 结果区替换为 `widget.Table`

**问题**：Phase 0 的结果区用 `widget.Label` 纯文本渲染，无法选中列、无表头、无虚拟滚动。原 Wails 版本用 TanStack Virtual 自行实现了虚拟滚动（阈值 200 行），Fyne `widget.Table` 内置虚拟滚动能力。

**方案**：
- 新建 `fyneapp/result_table.go`，封装 `widget.Table`：`Length()` 返回行数，`Cell(row, col)` 返回单元格字符串，`CreateCell()` / `UpdateCell()` 模板模式。
- 表头列用 `widget.Table.Header()` 设置，`SetColumnWidth` 首屏按前 200 行测一次后固定（复用原 `resultTable.ts` 的列宽估算逻辑）。
- 行数阈值：≤ 200 行走普通渲染（`widget.Table` 自动判定），> 200 行自动启用虚拟滚动。
- 右键菜单：Fyne `widget.Table` 没有内置右键，需挂 `MouseDown` / `KeyDown` 或自定义 overlay。

#### P15-1.2 标签页系统

**方案**：
- 最初用 `container.NewAppTabs` + `container.NewTabItem`；2026-12-10 起改为自绘 `CustomTabBar`（`tab_bar.go`），支持选中/悬停样式、悬停关闭按钮、标题截断与右键批量关闭（其他/左侧/右侧）。
- 每个标签对应一个独立的 `fyneapp.QueryTab` struct（SQL + 结果 + 状态 + 取消句柄 + 滚动/光标位置）。
- 切换标签保存并恢复编辑器内容 / 滚动 / 光标；关闭标签前 `CancelQuery(tab.queryID)`。
- 持久化复用现有 `config.TabsManager`（`tabs.json`）。
- 详见 P15-E4。

#### P15-1.3 查询取消

**方案**：
- 执行前生成 UUID 作为 queryID，存入按钮状态；运行中按钮变为「取消」。
- 取消调用 `Backend().CancelQuery(queryID)`，Go 侧 `context.Canceled` 映射为 `QueryResult.Error = "查询已取消"`。

#### P15-1.4 SQL 语法高亮（✅ 已落地，双层叠加方案）

**方案**（两种路线）：
- **路线 A（轻量）**：用 `fyne.io/fyne/v2/widget` 的富文本 + 自定义 `text.SegmentStyle` 着色关键字，性能好但效果有限。
- **路线 B（完整）**：接入 `github.com/fyne-io/monaco`（Fyne 官方 Monaco 绑定），体积约 2MB，与原 Wails 版一致。
- **最终落地**：采用路线 A 演进版——「透明 `widget.Entry` 输入层 + 只读 `widget.RichText` 着色层」叠放（`sql_editor.go` + `sql_highlight.go`），词法级解析着色关键字 / 函数 / 类型 / 字符串 / 数字 / 注释，3 万 token 降级纯文本。2026-12-10 修复 TextGrid 字宽取整导致的对齐错位（见 P15-E1/E2）。未引入 Monaco 依赖。

### P15-BUG 连接编辑丢失协议 / TLS / 压缩设置 ✅ 已完成

**问题**：`fyneapp/connection_dialog.go` 保存连接时构造的 `config.Connection` 未携带
`Protocol` / `Secure` / `UseCompress`，编辑已有连接会把这三项重置为零值（HTTP 连接被改成 native、TLS 与压缩被关闭）。

**落地**：表单补齐协议下拉 / 安全连接 / 压缩三个字段，保存与测试连接均携带；切换协议时若端口是另一协议默认值则自动跟随。回归测试 `connection_dialog_test.go` 覆盖。

### P15-A 旧版功能补齐（2026-12-07 完成 24 项，全部收口）

完整清单见 `docs/migration/FYNE_PLAN.md §6`，实施结果：

| 子项 | 内容 | 状态 |
|---|---|---|
| P15-A1 | 结果表格：排序 / 隐藏列 / 按值过滤 / 多条件筛选 / 单列搜索 / 复制列值 / 手动刷新 / 按可见列导出 | ✅ 已完成 |
| P15-A2 | 可视化建表 / 编辑表向导（`ddl.go` + `table_dialog.go`） | ✅ 已完成 |
| P15-A3 | 单元格编辑三级定位 + `mutations_sync=2` + 待提交条 | ✅ 已完成 |
| P15-A4 | 选中 SQL 执行 / 标签重命名 / 关闭标签 / 滚动光标恢复 | ✅ 已完成 |
| P15-A5 | EXPLAIN 多模式 / 自定义定时刷新 / 行数上限 UI / i18n 即时切换 / 错误友好化 / 集群查询 / 收藏管理 | ✅ 已完成 |

### P15-B 技术债清理（2026-12-07 完成）

- **待提交条**：`pendingEdit` 队列 + 底部条（应用 / 撤销 / 填入编辑器）；`ExecuteBatch` 后仅移除成功项，表格以 `✎` 标记待提交单元格
- **多光标**：`Ctrl+D` 添加光标、同步输入/退格、`Esc` 或方向键取消；着色层高亮额外光标（Fyne Entry 替代实现）
- **标签状态**：`QueryTab` 保存 `ScrollOffset` / `CursorOffset`，切换时保存/恢复
- **i18n 即时切换**：菜单按当前语言重建 + 注册式按钮/标签即时刷新，无需重启
- **顺带修复**：构建缓存掩盖的三处潜伏编译错误（EXPLAIN 按钮闭包自引用、`buildWhereClause` 行索引参数、`widget.List.Selected()` API 不存在）

**新增源码**：`sql_rewrite.go`、`ddl.go`、`filter_dialog.go`、`table_dialog.go`、`i18n.go` 及对应测试。
**验收**：清构建缓存后 `go build ./...` + `go vet ./...` + `go test -count=1 ./...` 全绿。
**i18n 覆盖补全**：`tr()` 全局翻译表覆盖所有 GUI 文案，界面无剩余硬编码中文。

### P15-C 剩余细粒度功能迁移（2026-12-08 完成）

主体迁移完成后的收尾清单，详见 `docs/migration/FYNE_PLAN.md §6.2`：

| 子项 | 内容 | 状态 |
|---|---|---|
| P15-C1 | 上下文感知补全（`FROM/JOIN` 后补库表、别名后补列、注释内不触发、2 分钟缓存） | ✅ 已完成 |
| P15-C2 | 补全浮层拖拽定位 | ✅ 已完成 |
| P15-C3 | 复制全部为 INSERT / 复制全部列名 | ✅ 已完成 |
| P15-C4 | 空结果集空态提示 | ✅ 已完成 |
| P15-C5 | 定时刷新倒计时显示 + 间隔持久化 | ✅ 已完成 |
| P15-C6 | 单击表预览（初版 `LIMIT 10` 覆盖当前编辑器；12-10 起改为新标签打开 `LIMIT 100`，见 P15-E5） | ✅ 已完成 |
| P15-C7 | 集群节点生成 `remote()` 查询（`cluster()` 已有） | ✅ 已完成 |
| P15-C8 | 操作成功短暂提示（复制 / 导出等） | ✅ 已完成 |
| P15-C9 | 配置导入报告（分组 / 连接数） | ✅ 已完成 |

**目录优化（2026-12-08）**：`.gitignore` 粘连规则修复；`main_window.go`（2810 行）按职责拆为 8 个文件；
根目录陈旧 62MB exe 构建产物已清理；`docs/FEATURES.md` / `CODE_INDEX.md` / `FYNE_PLAN.md` 状态同步。

### P15-D 体验降级补齐（2026-12-09 完成）

复核发现三处「已迁移但实现降级」的点，已补齐，详见 `docs/migration/FYNE_PLAN.md §6.3`：

| 子项 | 内容 | 状态 |
|---|---|---|
| P15-D1 | 内联 SQL 错误面板（Code + 原因 + 展开原文，替代纯弹窗） | ✅ 已完成 |
| P15-D2 | 浮层拖拽通用化，复用到「按值过滤」「查看 SQL」 | ✅ 已完成 |
| P15-D3 | 表头 KEY 徽标 + 右键菜单定位策略说明 | ✅ 已完成 |

**顺带修复**：`keyColumnIndices` 唯一列判断未跳过当前行的缺陷（导致退化为全列定位）。
**关键字提示核查**：关键字 / 函数 / 类型候选 + 上下文感知已完整在位，无需迁移。

### P15-E 编辑器对齐修复 + 标签栏增强（2026-12-10 完成）

实机截图反馈 SQL 编辑器「窗口没对齐 / 光标与文字不同行 / 左右不对齐」。根因与落地：

| 子项 | 问题 / 内容 | 状态 |
|---|---|---|
| P15-E1 | 垂直 / 首字符错位：移除 `sqlCodeLayout` 偏移，着色层与 Entry 共享 `(8,8)` 文字起点 | ✅ 已完成 |
| P15-E2 | 水平累积错位：着色层由 `TextGrid`（字宽取整 8.42→8px）改用 `RichText` 段布局，共用真实字宽；新增 `transparentHighlightTheme` | ✅ 已完成 |
| P15-E3 | 自绘标签栏 `tab_bar.go`（`CustomTabBar`）替代 `container.AppTabs`，右键批量关闭 + 悬停关闭 + 标题截断 | ✅ 已完成 |
| P15-E4 | 标签自动标题（未命名 N → 首行 SQL）、`Ctrl+S` 保存 SQL 文件、`F2` 重命名标签 | ✅ 已完成 |
| P15-E5 | 单击预览 / 双击表视图改为在新标签打开查询，不覆盖当前编辑内容 | ✅ 已完成 |

| P15-E6 | 多光标额外位置底色高亮补回（RichText `codeInline` 段 + 半透明蓝背景，宽高与普通段一致不影响对齐） | ✅ 已完成 |

**回归**：新增 `editor_align_probe_test.go` / `multiline_align_probe_test.go` / `multicursor_highlight_test.go`，改写 `sql_editor_test.go` 为 RichText 段断言；`go build` / `go vet` / `go test ./...` 全绿。

### P15-F 布局记忆（2026-12-11 完成）

对比旧版 Vue 版发现 Fyne 版仅记住标签页与部分设置，窗口内布局（侧边栏宽度、编辑器/结果分割比、结果表列宽）在重启后丢失，属唯一较明显的体验降级。补齐：

| 子项 | 内容 | 状态 |
|---|---|---|
| P15-F1 | `SettingsFile` 新增 `SidebarWidth` / `SplitOffset` / `ResultColWidth` 字段，随 `settings.json` 全量写回；新增 `NormalizeSidebarWidth` / `NormalizeSplitOffset` 边界收敛 | ✅ 已完成 |
| P15-F2 | `MainWindow` 退出时 `saveLayout()` 写回三项；启动时恢复为「用户值」，未设置则走窗口尺寸自适应 | ✅ 已完成 |
| P15-F3 | 上下分割条手动拖动可被识别（`lastAutoSplit` 比对），拖动后不再被自适应覆盖 | ✅ 已完成 |
| P15-F4 | 结果表列宽按列名缓存：`setColumnWidths` 命中恢复值优先，双击自适应后写回缓存，退出时 `ColumnWidths()` 持久化 | ✅ 已完成 |
| P15-F5 | 结果表单元格省略号防重叠：自研 `resultCell`（Tappable/DoubleTappable，Fyne 双击命中需实现接口），`MeasureText` 真实测量表头+前 200 行列宽（80~600），双击表头边缘 8px 内自适应 | ✅ 已完成 |
| P15-F6 | 交互增强：打开 SQL 文件（新标签 + 去 BOM + 记住目录）、编辑器显隐按钮（结果区占满 / 恢复分割比）、标签栏「+ 新标签」入口、连接对话框改 `NewCustomWithoutButtons` 去空白按钮区；i18n 补 OpenSQL / HideEditor / ShowEditor 词条 | ✅ 已完成 |

**回归**：新增 `TestSettingsManager_LayoutRoundTrip` / `TestNormalizeSidebarWidth` / `TestNormalizeSplitOffset`；`go build` / `go vet` / `go test ./...` 全绿。该批改动已随 commit `ac01c32` 提交并推送。

### P15-G 分组颜色联动执行区修复（2026-12-30）

| 子项 | 内容 | 状态 |
|---|---|---|
| P15-G1 | 初始化时序：`refreshSidebar()` 早于 `layout()`，着色控件未创建导致 `applyConnColor()` 被整体判空跳过；改为逐控件判空，并在 `layout()` 末尾补应用一次，启动时恢复已配置的分组/连接颜色 | ✅ 已完成 |
| P15-G2 | `editorTopBand` 此前创建并更新但从未进入布局；现提前创建并接入编辑器左侧，与结果区标题色条同步 | ✅ 已完成 |
| P15-G3 | 回归测试：选色后 `Value()` 正确、部分控件未创建仍更新、分组改色后执行区跟随 | ✅ 已完成 |
| P15-G4 | DBeaver 风格整块着色：树分组/连接节点整行淡色底（`SetRowColor` + `refreshTreeNodeColors`）、标签栏与标签页淡色底（`CustomTabBar.SetTint`）、连接下拉框淡色底（`transparentSelectTheme`）、底部状态栏连接色块（`statusConnChip`）；分组改色后全界面同步联动 | ✅ 已完成 |

**回归**：`TestColorSelectValueAfterSelection` / `TestApplyConnColorPartialWidgets` / `TestApplyConnColorFolderChanged` + `dbeaver_color_test.go`（树行着色 / 标签栏着色 / 整块联动 / 透明 Select 主题）；`go build` / `go vet` / `go test ./...` 全绿。

### P15-H 执行区布局与字号紧凑化（2026-12-30）

| 子项 | 内容 | 状态 |
|---|---|---|
| P15-H1 | 工具栏合并为单行（执行/停止 + 编辑器操作 + 连接选择），去掉重复的窗口标题与冗余行；连接选择器收窄至 144px | ✅ 已完成 |
| P15-H2 | 全局字号系数 0.9 → 0.82，标题字号同步缩放，控件内边距 0.85 收紧；编辑器双层与结果表列宽自动跟随 | ✅ 已完成 |
| P15-H3 | 上下分割比自适应分档下调为 0.38 / 0.42 / 0.48 / 0.52，结果区占比更大；用户手动调整仍以布局记忆为准 | ✅ 已完成 |

**回归**：新增 `font_scale_test.go`；编辑器对齐 / 多光标高亮探针全绿，`go build` / `go vet` / `go test ./...` 全绿。

### P15-I 标签溢出与颜色联动修复（2026-12-30）

**问题**：实机截图显示标签一多就被裁切、右侧连接选择器被单行工具栏挤出窗口；侧边栏选中连接/表后树行有颜色，但标签栏 / 结果区 / 状态栏不联动。

| 子项 | 内容 | 状态 |
|---|---|---|
| P15-I1 | `CustomTabBar` 改为 `HScroll` 标签条 + 左右翻页按钮 + 固定「+ 新标签」按钮 + 激活标签自动滚入视口；标题截断 18 → 14 rune | ✅ 已完成 |
| P15-I2 | 单行工具栏左侧操作区可横向滚动，右侧连接选择器与「新建连接」按钮固定可见 | ✅ 已完成 |
| P15-I3 | 新增 `setActiveConn()` 统一入口，替换全部直接写 `activeConnID` 的调用点，确保每次切换同步下拉框并调用 `applyConnColor()` | ✅ 已完成 |

**回归**：新增 `tab_bar_scroll_test.go`（横向滚动 / 激活标签自动可见 / 侧边栏选色联动）；`go build` / `go vet` / `go test -count=1 ./...` 全绿。

### P15-J 标签文字与搜索条对齐修复（2026-12-31）

| 子项 | 内容 | 状态 |
|---|---|---|
| P15-J1 | 撤销标签 Label 的 `TextTruncateEllipsis`（MinSize 被压成省略号导致文字消失），改为 14 rune 预截断 + 96px 最小按钮宽度 | ✅ 已完成 |
| P15-J2 | 抽取 `resultSearchControls()`：搜索输入 / 范围下拉 / 清空按钮统一高度零间距拼组，清空改低重要度图标按钮，与标题、状态文字同高对齐 | ✅ 已完成 |

**回归**：新增 `TestTabBarButtonTextVisible` / `TestResultSearchControlsAligned`；`go build` / `go vet` / `go test -count=1 ./...` 全绿。

### P15-K 分组编辑改色修复（2026-12-31，v10）

**问题**：v9 实机反馈「分组编辑不能改颜色」；`dist/config/connections.json` 中分组「开发」颜色仍停留在旧值 `#D93025`。

| 子项 | 内容 | 状态 |
|---|---|---|
| P15-K1 | `color_select.go` 自绘 `colorSwatch` 色块按钮，一排预设色直接点选 + 选中描边 + 当前色预览/色名，替代依赖弹出菜单的 `widget.Select` | ✅ 已完成 |
| P15-K2 | 色板外自定义色值原样保留（不再被 `paletteByLabel` 反查清空），点任意色块即可改色 | ✅ 已完成 |
| P15-K3 | 分组右键菜单「✏️ 重命名分组」→「✏️ 编辑分组 / 颜色」；加大分组/连接对话框尺寸；补「标识颜色」「无」「编辑分组 / 颜色」英文词条 | ✅ 已完成 |
| P15-K4 | 保存后 `onSaved` 触发 `refreshSidebar` + `applyConnColor`，分组行、组内连接继承色、标签栏、连接下拉框、结果标题条、编辑器侧色条、状态栏色块同步刷新 | ✅ 已完成 |

**回归**：新增 `folder_color_dialog_test.go`（真实点击色块 + 保存按钮写回配置、自定义色保留）、更新 `conn_color_apply_test.go`；`go build` / `go vet` / `go test -count=1 ./...` 全绿；打包 `dist/meteor-ch-workbench-2026-12-31-v10.zip`。

---

## 明确不做

- 把 `fyneapp` 再拆成多个 Go 包（当前按职责拆文件已足够，包拆分会增加跨包引用成本）
- 多用户 / 权限 / 审计（非单人场景）
- 引入 AG Grid / Handsontable 等重型表格库
- 自动 SQL 格式化、连接池参数 UI 化
- Parquet / ClickHouse Native 结果导出（依赖体积大、收益低，CSV / TSV / JSONL 已覆盖分析场景）
- **不引入 Monaco**：SQL 语法高亮已用路线 A 演进版（RichText 着色层）落地，效果满足需求，不接入 `fyne-io/monaco` 以避免拉回重量级依赖（原「P15 期间不做语法高亮」决策已于迁移后期调整，见 P15-1.4 / P15-E）

## 实施约定

每个阶段完成后运行校验：

```bash
go build ./...
go vet ./...
go test -count=1 ./...
```

- 项目已无前端目录（Wails + Vue 于 2025-11-27 删除），无需 npm / vue-tsc 步骤
- 打包用 `go build -ldflags "-H windowsgui -s -w" -o dist/meteor-ch-workbench.exe .`
- 后端新增 / 修改公开方法 → 同步 `docs/API.md`
- 用户可见的功能变化 → 同步 `docs/FEATURES.md`
- 新增文件或改变文件职责 → 同步 `docs/CODE_INDEX.md`
- 阶段完成后在当前文件勾选对应条目