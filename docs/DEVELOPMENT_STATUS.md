# 开发进度与已完成功能

> 本文是当前开发状态的快速入口，按代码是否接入、是否测试、是否完成桌面验收分开记录。
> 最后更新：2026-11-30
> 当前分支：`feat/native-gui-foundation`
> 最近代码变更基线：Gio 可视化建表表单第一阶段已接入；提交 `8da9a2c` 的 CI Run [46347034696](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/46347034696) 已通过 Linux / Windows 测试、vet 与预览构建。本轮补齐字段顺序调整和滚动列表。
>
> **统计规则：**「已实现」只表示代码路径已完成并接入，不自动等于本地测试通过或真实桌面验收通过。没有对应证据的项目不得标记为验收完成。本文不使用容易失真的单一迁移百分比。

## 1. 当前整体状态

Meteor CH Workbench 正在从旧 Wails / Vue 实现全量重写为 Go + Gio 原生桌面应用。当前以 `cmd/meteor-ch-gio` 为唯一桌面入口；旧 `frontend/`、旧 `internal/app`、`internal/config`、`internal/clickhouse` 和旧 Gio 原型仍有部分保留，仅用于功能与行为对照，不能算作新版本已完成。

当前版本定位为 **开发预览版（Preview）**，尚不是功能完整的正式发行版。

## 2. 已实现并接入新 Gio 入口

以下条目表示新入口已有对应实现；具体测试与平台验收状态见第 3 节。

### 架构与基础设施
- [x] Gio 独立启动入口及 bootstrap 组合根。
- [x] domain / application / infrastructure 分层已建立。
- [x] 新连接领域模型、连接应用用例和版本化 JSON 连接仓库。
- [x] 旧连接 JSON 的显式迁移导入路径。
- [x] ClickHouse Native / HTTP 连接配置、TLS scheme、连接池和连通性测试器。
- [x] 查询执行用例与 ClickHouse QueryContext / ExecContext 执行器，支持超时、取消、批次回调和行数上限。
- [x] 数据库、表、视图、字段结构和表详情元数据读取。
- [x] 查询历史、收藏 SQL 的领域 / 应用服务及本地文件存储。

### 当前用户界面
- [x] 连接新增、编辑、删除、连通性测试。
- [x] 连接分组、移动、排序、折叠及旧分组配置兼容。
- [x] 数据库、表、视图浏览及表结构 / DDL / 引擎 / 分区键 / 排序键 / 主键 / TTL 详情。
- [x] SQL 编辑、多标签、标签切换、关闭、重命名、排序和工作区基础恢复。
- [x] 查询执行、取消、查询结果展示。
- [x] 查询结果本地筛选、排序、列宽调整、单元格详情和复制。
- [x] 查询历史面板和收藏 SQL 面板。
- [x] CSV / TSV 结果导出；写入阶段支持取消、进度和不完整本地文件清理尝试。
- [x] 窗口后台任务登记、生命周期 Context 取消、任务关闭入口保护和连接池关闭同步。
- [x] 保存文件对话框与窗口关闭等待解耦：对话框返回后重新检查生命周期，窗口已关闭则不启动导出并尝试关闭 / 清理文件。
- [x] 收藏 SQL 面板布局与增删改查动作已从 `run.go` 拆分到 `saved_sql_view.go`；列表控件按收藏 ID 绑定，搜索过滤后不会错绑其他收藏的改名 / 删除按钮。
- [x] SQL 工作区布局已从 `run.go` 拆分到 `query_workspace_view.go`，包含表结构条、查询工作区 / 工具栏、标签栏 / 标签、SQL 编辑器与状态栏；状态模型仍由 `workspace` 统一持有。
- [x] Explorer 对象导航视图已从 `run.go` 拆分到 `explorer_view.go`，包含数据库节点、表 / 视图分组、对象节点和树行绘制；连接 / 元数据状态仍由 `workspace` 统一持有。
- [x] Windows 启动窗口尺寸根据主显示器工作区和系统 DPI 计算，不再固定 1080×660；非 Windows 暂使用安全回退尺寸。

## 3. 已有测试或 CI 证据，但仍需区分验收范围

- [x] 生命周期单元测试覆盖任务等待、取消后拒绝启动、并发注册与关闭竞态。
- [x] 导出写入测试覆盖预先取消和大结果写入中途取消。
- [x] 标签状态归档、稳定 TabID 控件绑定和查询事件有效性已有对应单元测试。
- [x] 最近历史基线 `cdfe0c1` 的 CI Run [45779342076](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45779342076) 已完成，Linux / Windows 检查成功。
- [x] Windows 启动退出修复和窗口尺寸计算：提交 `eb11e16a` 的 CI Run [45780318904](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45780318904) 中 Linux、Windows 的测试、vet 和构建均成功。
- [x] 收藏 SQL 面板拆分与控件稳定绑定：最新提交 `16c0b432` 的 CI Run [45791265139](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45791265139) Linux / Windows 检查成功。
- [x] 新架构设置模块、设置文件持久化、查询行数 / 侧栏 / 编辑器比例和深浅色主题切换已接入；提交 `ee5ff06` 对应 CI Run [45798026060](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45798026060) 的 Linux / Windows 检查成功。
- [x] Explorer 视图拆分已通过 CI：提交 `54b10ac` 对应 Run [45855866259](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45855866259)，Linux / Windows 测试、vet、预览构建成功。
- [x] 提取 Explorer 元数据响应有效性判断到 `explorer_state.go`，覆盖过期序号、连接、数据库和表的响应过滤。
- [x] 新增 `explorer_request_state.go`，统一管理 Explorer 请求序号与当前取消函数；开始新请求时取消旧请求，关闭窗口时取消并使排队响应失效。
- [x] 新增 `explorer_selection.go`，聚合数据库 / 表 / 视图 / 字段与选中上下文；连接重置、数据库切换、表切换和结构清理通过状态方法完成。
- [x] 修复 `sql_tabs.go` 仍引用旧 `requestSeq/cancelRequest` 的 CI 编译错误，统一使用 `explorerRequests.Cancel()`。

**注意：** GitHub Actions 成功只能证明对应提交在 CI 环境中的测试、静态检查和构建通过，不等于真实桌面交互已验收。

## 4. 尚未完成 / 正在推进

### 高优先级：当前迁移主线
- [x] Explorer 请求序号 / 取消函数已聚合到 `explorerRequestState`；数据库 / 表 / 视图 / 字段与选中上下文已聚合到 `explorerSelection`，UI Clickable 仍由 workspace 持有。
- [ ] 为 Explorer 补充快速切换连接 / 数据库 / 表、迟到响应、空数据库、刷新和窄窗口交互回归测试。
- [ ] 将 workspace、editor、result、explorer、history、snippets、settings 按职责继续拆分；已有子模块不重复创建。
- [ ] 检查所有后台 goroutine 和 `goWorker` 调用点，补齐生命周期边界测试。
- [ ] 验证保存对话框在父窗口销毁后的真实平台行为，以及关闭后进程是否退出。
- [ ] Windows 实机验收 Gio `app.Main` 的窗口关闭退出路径，确认不再触发 `all goroutines are asleep - deadlock`；检查初始化失败时退出码。
- [x] 设置的 domain / application / storage 已接入新架构；查询行数上限设置已接入 Gio UI 和新查询请求。
- [x] 完成深浅色主题设置入口与偏好持久化；[ ] 补齐整页控件的主题视觉回归测试。

### 功能迁移
- [x] 设置页面第一版：深浅色主题、查询行数、侧栏折叠和编辑器比例；仍需验证主题下输入框 / 原生弹窗等平台控件的一致性。
- [ ] SQL 语法高亮、上下文补全、格式化和中文输入法体验。
- [ ] 完整结果集分页、更多导出格式和大结果集背压优化。
- [ ] 配置导入、导出、备份和恢复的完整新 UI 流程。
- [ ] 系统钥匙串或独立凭据存储；当前连接密码仍需进一步完善安全存储策略。
- [ ] 可视化建表、编辑 / 删除表和集群拓扑等 ClickHouse 管理能力。
- [ ] 工作区运行态、标签结果快照的持久化策略与崩溃恢复。

### 清理与发布
- [ ] 完成新入口功能替代和验收后，删除旧 Gio 原型、旧业务包和 Vue `frontend/`。
- [ ] 为 macOS / Linux 实现工作区与 DPI 查询，完成真正的跨平台启动窗口自适应。
- [ ] 完善 macOS CI，并完成 Windows / macOS / Linux 真实桌面验收。
- [ ] 增加真实 ClickHouse 集成测试。
- [ ] 测量冷启动、空闲内存、典型查询内存和发布包体积。
- [ ] 完成 Community / Pro 独立构建入口与发布流程。

## 5. 本轮开发记录：窗口关闭、导出生命周期与启动尺寸

- [x] 关闭窗口时先取消活动请求和查询，再关闭后台任务注册入口、取消生命周期 Context 并等待已登记任务退出。
- [x] 窗口事件循环返回后显式关闭服务容器和 ClickHouse 连接池；Windows 的 `gio.Main()` 不会返回，因此随后由窗口 goroutine 显式结束进程。
- [x] 导出写入阶段响应取消，关闭文件并尝试清理不完整的本地文件。
- [x] 原生保存对话框从关闭等待的 WaitGroup 中拆出；返回后检查窗口生命周期，避免窗口已销毁后继续导出。
- [x] `goWorker` 返回任务登记结果；`invalidateIfActive` 避免关闭后访问已销毁窗口。
- [ ] Windows / macOS / Linux 实机验证原生保存对话框随父窗口关闭的行为。
- [ ] 实机验证关闭窗口后进程退出、查询取消、文件句柄释放和连接池释放。
- [ ] Windows 验证主显示器工作区 / DPI 计算在 100%、125%、150%、200% 缩放下的窗口尺寸。

## 6. 当前开发顺序

1. 等待 Explorer 状态模型拆分后的最新 head CI 完成；若失败，先按失败 job / step / 日志修复。
2. Windows 实机验收 app.Main 退出修复和不同 DPI / 屏幕尺寸下的初始窗口。
3. 补充保存对话框返回、窗口关闭、任务登记失败等生命周期边界测试。
4. 全量检查后台任务入口及窗口关闭后回调，排除遗漏的 goroutine 和窗口访问。
5. 继续拆分 Explorer 请求生命周期与导航状态；本轮已抽取异步响应有效性判断并增加回归测试，下一步评估请求序号 / 取消函数的统一所有权。
6. 验证主题切换与设置面板回归测试，再继续拆分 workspace / editor / result 模块。
7. 在功能替代验收后再清理旧代码，不提前删除仍用于兼容对照的数据迁移逻辑。

## 7. 文档职责

| 文档 | 职责 |
|---|---|
| [README](../README.md) | 项目介绍、运行方式、当前预览版概况 |
| **开发进度与已完成功能（本文）** | 当前完成 / 未完成 / 验收状态和下一步任务，以此作为继续开发的快速入口 |
| [Gio 全量重写计划](architecture/GIO_REWRITE_PLAN.md) | 目标架构、重写原则、阶段和验收标准 |
| [原生 GUI 迁移记录](architecture/NATIVE_GUI_MIGRATION.md) | 迁移过程、历史决策和详细开发记录 |
| [代码索引](CODE_INDEX.md) | 当前目录结构、代码职责和依赖方向 |
| [功能说明](FEATURES.md) | 旧版功能行为清单，用于迁移盘点和回归对照；不能直接当作 Gio 当前功能清单 |
| [API 文档归档](API.md) | 旧 Wails API 参考资料，不代表新 Gio 对外 API |

## 8. 更新规则

每完成一个可独立验收的功能，必须同步更新本文：
1. 代码完成后，先标记为「已实现」，不要提前标记测试通过。
2. 对应单元测试 / CI 完成后，补充测试证据和提交 SHA。
3. 真实桌面交互完成后，再勾选平台验收项，并注明操作系统。
4. 新增或调整下一步任务时，检查是否与已完成项重复。
5. 不以提交数量、代码行数或旧版功能清单条目数计算迁移百分比。


## 2026-11-27：Explorer 视图拆分

- 将 `layoutNavigator`、`layoutDatabaseNode`、`layoutObjectNode`、`treeRow` 和 `treeGroupLabel` 从 `run.go` 移至 `explorer_view.go`。
- `run.go` 从 1,122 行减少到 926 行；视图方法仍接收原有 `workspace`，未改变数据库选择、对象加载、请求序号和元数据状态生命周期。
- 当前只完成视图层拆分，不将其误记为 Explorer 状态模型已独立；下一步应先为数据库展开 / 折叠和对象选择提取纯状态协调逻辑，再决定是否建立 presenter。
- 本轮未执行本地 gofmt、go test、go vet、build 或真实桌面 GUI 验收；以最新 head 的 Linux / Windows CI 为代码验收依据。


## 2026-11-27：Explorer 异步响应状态校验

- [x] 将数据库对象列表响应校验提取为 `isCurrentObjectsResult`，统一检查请求序号、连接 ID、数据库名。
- [x] 将表结构响应校验提取为 `isCurrentSchemaResult`，额外检查表名，避免切换表后迟到的旧表结构覆盖新选择。
- [x] 新增 `explorer_state_test.go`，覆盖当前响应、旧序号、不同连接、不同数据库和不同表等场景。
- [ ] 最新提交的 Linux / Windows CI 尚待完成；未声称本地测试已执行。

### 2026-11-27：Explorer 请求生命周期状态收敛

- 将 `requestSeq` 与 `cancelRequest` 从 `workspace` 字段收敛到 `explorerRequestState`，由 `Begin`、`Cancel`、`Sequence` 统一管理。
- 连接测试 / 数据库列表、数据库对象列表、表结构请求均通过同一状态对象生成请求序号并登记取消函数；切换目标时会先取消上一请求。
- 窗口 DestroyEvent 调用 `Cancel`，既取消当前 Explorer 请求，也递增序号，避免已经进入结果队列的响应在关闭路径继续被当作有效数据。
- 新增请求状态测试，覆盖新请求取消旧请求、显式取消使序号失效、取消后仍可开始新请求。
- 本轮代码已提交，最新 head CI 尚待完成；未执行本地 gofmt / go test / go vet / build，也未进行真实桌面验收。


## 9. 本轮开发记录：Explorer 选中上下文拆分（2026-11-27）

- 新增 `explorer_selection.go`，聚合数据库列表、当前数据库 / 表 / 对象、表 / 视图列表、字段和表详情；workspace 通过嵌入该状态模型保持现有视图访问方式，避免一次性大范围改动控件引用。
- 连接切换 / 删除时重置整个 Explorer 选择状态；数据库切换 / 折叠时清理上一个数据库的表、视图、表选择和表结构；选择表时清理旧结构，异步响应成功后再统一写入新结构。
- 新增 3 组纯状态测试，覆盖数据库切换清理、连接重置、表结构设置与清理。当前尚未有本地 gofmt / test / vet / build 记录，等待最新 head CI 验证。
- CI Run `45857092505` 的 Linux / Windows `go test ./...` 均失败，根因为 `sql_tabs.go` 两个重置方法仍引用已移除的 `requestSeq/cancelRequest`；已改为调用 `explorerRequests.Cancel()`，并统一使用 Explorer 状态模型清理选中上下文。后续提交 CI 尚待确认。


## 10. 2026-11-27：修复 Explorer 状态拆分后的标签回归测试

- CI Run [45857969115](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45857969115) 的 Linux `Test and build` 在 `go test ./...` 阶段失败；失败点不是生产代码，而是 `sql_tabs_test.go` 两个测试仍使用已嵌入 `explorerSelection` / `explorerRequestState` 取代的旧 workspace 字段。
- 将测试初始化改为显式构造 `explorerSelection` 与 `explorerRequestState`，断言同步改为检查新状态对象；保留连接清理、数据库对象清理、取消函数释放和请求序号递增的原有验证意图。
- 修复提交：`eb3f5754444193a418f0a7d83127e37a3ef29bf1`（`test(explorer): 同步标签连接测试与导航状态模型`）。
- 新 head CI Run [45858167585](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45858167585) 已排队，尚无测试 / vet / build 通过结论；未执行本地 Go 命令，也未进行真实桌面验收。
- PR #1 仍保持 Open / Draft / 未合并，base 为 `main`。


### Explorer 表切换状态回归测试补充（2026-11-27）

- 新增 `TestExplorerSelectionSelectTableClearsPreviousSchema`，验证切换表时清除旧字段 / DDL 详情，同时保留当前数据库选择。
- 测试提交：`4e10718249236f900ea7fb7405e4a2ee1919d57b`（`test(explorer): 覆盖切换表时旧结构清理`）。
- 当前 head 后续文档提交的 CI 结果仍需以最新 SHA 对应的 Actions 为准；此前 Run `45858260758` 仅对应更早提交，不作为当前 head 验收。


## 11. 2026-11-27：收拢 SQL 查询执行生命周期状态

- 当前 Explorer 状态拆分对应 CI Run [45858357453](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45858357453) 已成功完成 Linux / Windows 测试、vet 与预览构建。
- 新增 `internal/gui/gioapp/app/query_runtime_state.go`，将查询代次（`workspaceui.QueryExecution`）、执行取消函数和运行标记收拢到 `queryRuntimeState`。
- `workspace` 通过匿名嵌入该状态对象维持现有调用方式，查询事件处理、标签切换和取消流程的行为不变；同步调整查询结果与 SQL 标签测试中的状态初始化。
- 本轮尚未获得新 head 的 CI 结果；未执行本地 Go 测试 / vet / build，也未进行真实桌面 GUI 验收。


## 12. 2026-11-27：活动查询结果快照状态拆分

- 新增 `query_result_state.go`，将当前活动标签的列元数据、结果行和状态文本聚合为 `queryResultState`；`workspace` 通过匿名嵌入保留既有 UI 字段访问方式。
- 查询事件消费者将列替换、批次追加和完成状态更新委托给结果状态对象；消费者继续负责事件代次校验、历史写入、活动 / 非活动标签分流，以及 Gio 控件重置和结果视图刷新。
- `sqlTabState` 仍负责非活动标签及切换时的独立结果快照、筛选、排序和滚动状态；没有将 Gio 控件或查询取消函数放入结果快照模型。
- 新增 `query_result_state_test.go`，覆盖列元数据替换、批次追加、查询完成和错误完成时保留已有快照。
- 当前提交后需等待最新 head 的 Linux / Windows CI；未执行本地 gofmt、go test、go vet、build 或真实桌面 GUI 验收。


### 活动查询结果状态拆分后的测试初始化修复（2026-11-27）

- 首次 CI Run [45859859384](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45859859384) 的 Linux `go test ./...` 编译失败，根因是 `workspace` 已将 `queryColumns/queryData/queryStatus` 嵌入到 `queryResultState`，但 `query_events_test.go`、`result_view_test.go` 和 `sql_tabs_test.go` 的 workspace 复合字面量仍使用旧的提升字段名。Go 复合字面量不能通过字段提升初始化嵌入字段。
- 已将上述测试初始化改为显式构造 `queryResultState{...}`，保留原断言意图；没有回退生产代码拆分。
- 修复后的最新 head CI 尚在排队 / 执行，必须以最新 SHA 的 Linux / Windows 测试、vet 和构建结果作为验收结论。


### 第二轮 CI 编译问题修复（2026-11-27）

- head `aec331c595c3f40f0c31f60e2d1211ae8d99d777` 的 Linux 和 Windows `go test ./...` 均失败，Windows 日志给出了剩余位置：`sql_tabs_test.go:273`、`sql_tabs_test.go:368` 仍有内嵌字段 `queryColumns` 的单字段复合字面量。
- 已将这两处初始化改为 `queryResultState: queryResultState{queryColumns: columns}`。这是同一类测试初始化遗漏，不涉及生产逻辑。
- 修复提交后需继续以最新分支 head 的两平台 CI 结果验收；先前失败的 CI 不能作为最新提交的验收依据。


### SQL 标签结果快照复制优化（2026-11-27）

- 标签切换归档结果时不再逐行复制 `[][]any`，改为共享只读结果行切片，消除每次切换时与结果行数成正比的行容器和字节值复制。
- 安全边界来自查询结果事件：ClickHouse 执行器复制驱动返回的可变字节值，GUI 发布批次前复制行容器；事件入队后按不可变数据处理。
- 活动结果追加新批次时只扩展当前切片，不修改已有行；列变化或新查询仍通过替换 / 清空切片释放旧快照。
- 新增测试验证标签归档与活动结果共享行存储，以及活动结果追加后已保存快照的长度和内容保持稳定。
- 当前提交的 Linux / Windows 全量测试、vet 和预览构建仍以最新 head Actions 结果为准；尚未进行本地性能基准或真实桌面大结果集验收。


### 结果表格滚动缓存收敛（2026-11-27）

- 结果行已通过 Gio `widget.List` 虚拟化布局，但单元格点击控件与格式化文本缓存此前按访问过的行保留，滚动长结果集后会逐步累积。
- 本次在列表布局完成后使用 `Position.First/Count`，只保留可见行及上下各 2 行缓存；新增测试覆盖可见区、overscan、空视口和越界位置。
- 本次仅收敛单元格 UI 缓存，不改变查询结果、筛选排序索引或标签快照；仍需 CI 双平台验收及真实桌面长距离滚动验证。


### 2026-11-27：结果视图索引切片复用

- 筛选 / 排序刷新此前每次都分配新的 `[]resultRowView`，即使旧视图已经不再被当前 Gio 帧使用。
- 新增带目标切片的构建入口，刷新时复用 `workspace.resultView` 的底层数组；只写入源行索引，不修改共享只读查询结果。视图变长超过已有容量时仍由 Go 正常扩容。
- 新增测试覆盖缩小筛选、重新扩展、排序结果和底层数组复用，并确认源数据未被修改。
- 将活动 Gio 结果视图基准扩展到 1 万、10 万、50 万行，分别覆盖全局关键字筛选与组合筛选 / 排序；基准数据在计时前构建，报告内存分配。
- 本轮尚未在本地执行基准；性能数据需在开发机使用 `go test ./internal/gui/gioapp/app -run '^$' -bench BenchmarkBuildResultRowViewLargeResult -benchmem` 实测。CI 负责编译与常规测试，不将基准结果视为已测量。


### 2026-11-27：恢复排序键缓存基准

- 恢复 `BenchmarkExtendResultSortKeysReusesCache`，覆盖 1 万、10 万和 50 万行，观察已有结果集未增长时排序键缓存扩展是否产生额外分配。
- 与结果视图筛选 / 排序基准共用同一套合成数据生成器，数据准备在计时区间外完成。
- 本地基准尚未执行；性能结论仍需在目标开发机运行 `go test ./internal/gui/gioapp/app -run '^$' -bench 'Benchmark(BuildResultRowViewLargeResult|ExtendResultSortKeysReusesCache)' -benchmem` 获取。


### 2026-11-27：减少全局结果筛选的字符串转换开销

- 全局关键字筛选新增 `resultFilterText`：对原生 `string` 直接读取，避免每个字符串单元格都经过 `fmt.Sprint`；数字及其他类型仍使用原有格式化回退。
- `nil` 仍显示为 `NULL`，`[]byte` 继续保留 `fmt.Sprint` 的 `[97 98]` 形式，避免改变既有筛选结果。
- 新增格式语义测试，覆盖字符串、数值、NULL 和字节切片；现有 1 万 / 10 万 / 50 万行筛选基准可用于后续量化。
- 当前尚未运行本地测试或性能基准；需要最新 head 的 Linux / Windows CI 验证，且不能据此提前宣称筛选性能提升幅度。


### 2026-11-27：统一结果值文本转换快路径

- 将原先只服务全局筛选的 `resultFilterText` 扩展为通用 `resultValueText`，原生 `string` 直接读取，其余类型保持 `fmt.Sprint` 回退。
- 全局关键字筛选、列条件筛选、单值筛选以及排序键 / 通用比较共用该转换入口，避免字符串值在这些路径重复经过格式化接口。
- 保持 NULL、字节切片、数值和时间的原有文本格式；新增测试验证排序键和列筛选仍保持大小写不敏感语义。
- 本次只消除字符串的格式化包装开销，不增加逐单元格缓存；尚无本地性能测量，等待双平台 CI。


### 2026-11-27：补充结果值转换微基准

- 新增 `BenchmarkResultValueText`，单独比较原生字符串快路径与 `fmt.Sprint`，并覆盖 int64、NULL 和 `[]byte` 回退路径。
- 该基准只隔离文本转换成本；整体筛选收益仍应结合 `BenchmarkBuildResultRowViewLargeResult` 的 1 万 / 10 万 / 50 万行结果判断，不能用微基准代替端到端测量。
- 推荐命令：`go test ./internal/gui/gioapp/app -run '^$' -bench 'Benchmark(ResultValueText|BuildResultRowViewLargeResult)' -benchmem`。
- 本轮没有本地执行基准，尚无耗时或分配数结论。


### 2026-11-27：减少结果筛选的大小写转换分配

- 新增 `resultTextContainsLowerNeedle`：ASCII 文本使用无临时字符串的大小写折叠子串匹配；遇到非 ASCII 文本或关键词时回退到原有 `strings.ToLower` 路径，保留 Unicode 大小写语义。
- 全局关键字筛选、列包含条件和单值筛选统一使用该入口；筛选关键词仍由调用方预先转为小写，不在每个单元格重复转换。
- 新增 ASCII 大小写、混合大小写及 Unicode 回退测试，并补充新旧实现对照基准；基准覆盖小写 ASCII、混合 ASCII 和 Unicode。
- 本轮未在本地执行 Go 测试或基准；需以最新 head 的 Linux / Windows CI 验证正确性，并在开发机运行 `go test ./internal/gui/gioapp/app -run '^$' -bench 'Benchmark(ResultTextContainsLowerNeedle|BuildResultRowViewLargeResult)' -benchmem` 获取实际性能数据。未测量前不宣称性能提升幅度。


### 2026-11-27：补充排序键首次构建基准

- 现有 BenchmarkExtendResultSortKeysReusesCache 只测量缓存已建立且没有新增行时的复用成本，无法反映首次排序时数值解析、时间解析和文本归一化的成本。
- 新增 BenchmarkBuildResultSortKeys，分别覆盖 int64、Decimal 字符串、时间字符串、普通文本和 NULL，规模为 1 万 / 10 万 / 50 万行；每轮重新构建缓存，将解析和分配纳入计时。
- 该基准用于识别不同 ClickHouse 列类型的排序键构建成本，不改变排序语义或缓存策略。CI 不执行性能基准，本地结果尚未取得。
- 推荐命令：go test ./internal/gui/gioapp/app -run '^$' -bench 'Benchmark(BuildResultSortKeys|ExtendResultSortKeysReusesCache)' -benchmem。


### 2026-11-27：减少普通文本排序键的时间解析开销

- `parseResultTime` 现在先检查固定宽度的 `YYYY-MM-DD` 日期前缀；普通文本、数字和空值格式不会再尝试四种时间布局。
- 对不支持的时间文本复用包级错误值，避免每个普通文本排序键都构造新的错误对象；日期前缀通过后仍按原有四种布局解析，时间识别和排序规则不变。
- 新增测试覆盖普通文本 / 数字 / 空字符串快速拒绝，以及日期、常规时间、纳秒时间和 RFC3339 时间格式。
- 这项改动针对首次排序键构建中的非时间列解析路径；CI 只验证正确性和构建，实际耗时 / 分配收益仍需在开发机运行 `BenchmarkBuildResultSortKeys` 后确认。


### 2026-11-27：压缩结果排序键中的时间表示

- 排序只比较时间点，不需要在每个缓存键中保留完整的 time.Time 对象；缓存改为保存 Unix 秒和纳秒字段，比较时先比较秒、再比较纳秒。
- 时间解析仍使用原有 parseResultTime 和四种布局；转换为 Unix 秒 / 纳秒可保留 RFC3339 时区偏移对应的绝对时间点，以及纳秒精度。支持的四位年份范围也由回归测试覆盖。
- 新增跨时区等价时刻、纳秒先后顺序、0000 / 9999 边界年份测试，并在首次构建基准中报告 B/key，便于量化排序键结构体固定占用。
- 该改动预计减少每个排序键的固定结构大小；最终以 CI 和开发机基准实测为准，未将预期收益写成已测量结果。


### 2026-11-27：数值排序键改为按需分配高精度载荷

- resultSortKey 不再内嵌 big.Rat，改为仅在值可解析为数值时创建 *big.Rat；普通文本、时间和 NULL 不再为数值载荷预留 big.Rat 结构空间。
- 比较仍调用 big.Rat.Cmp，保留 UInt64 / 高精度 Decimal 的精确比较，不转换为 float64。
- 新增测试确认文本和时间键不创建数值载荷，并验证超出常规整数范围的小数仍按精度比较。
- 数值行会额外产生一个 big.Rat 对象分配；是否改善整体内存/GC，需要结合实际数据类型比例及开发机基准验证，不能只依据结构体大小判断。


### 2026-11-27：减少 ASCII 排序键的小写字符串分配

- 排序键不再为 ASCII 文本创建 `strings.ToLower` 副本；比较时按字节执行 ASCII 大小写折叠，避免每行额外保留一份小写字符串。
- 非 ASCII 文本在构建时转换为小写后复用原有文本字段，并用一个布尔标记说明该字段已折叠；不额外增加每行一个字符串字段，控制排序键结构体大小。比较阶段复用缓存，保持既有 Unicode 大小写不敏感语义；混合 ASCII / Unicode 比较也不创建临时字符串。
- 同步扩展数值候选字符预检，覆盖 `big.Rat.SetString` 支持的十六进制 / 二进制 / 八进制前缀、分数和下划线形式，避免性能预检改变原有数值排序识别范围；最终合法性仍由 `SetString` 判断。
- 新增 ASCII 与 Unicode 排序一致性测试，以及 `0xFF`、`0b1010`、`0o17`、带前缀分数和下划线数值回归用例。
- 尚未执行本地 Go 测试 / 基准；等待最新 head 的 Linux / Windows CI 验证。


### 2026-11-27：避免非数值排序键的无效数值分配

- 对按需分配的 big.Rat 再增加轻量字符预检：普通文本和 ISO 时间字符串不再进入 big.Rat.SetString，也不会创建临时 big.Rat 对象。
- 预检保留数字、正负号、小数点、分数斜线和科学计数法字符；最终是否为合法有理数仍由 big.Rat.SetString 决定，排序比较仍使用精确有理数。
- 新增预检覆盖整数、小数、分数、科学计数法、普通文本、时间文本和无效符号串。


### 2026-11-27：收敛结果排序键缓存生命周期

- 将 workspace 中分散的排序键切片、列索引和有效标记封装为 `resultSortKeyCache`，统一处理首次构建、同列追加、切换排序列和关闭排序。
- 每次刷新按当前排序列准备缓存；排序列变化时丢弃旧列键，行数缩小时由排序键扩展逻辑重建，列定义 / 查询结果替换时通过 `resetResultWidgets` 清空缓存。
- 新增纯状态测试覆盖同列复用、切换列不串用旧值、行数缩小后重建及关闭排序释放缓存。尚未执行本地 Go 命令，等待最新 head 的 Linux / Windows CI。


### 2026-11-27：跳过普通文本列数值筛选的无效解析

- 数值比较与数值区间筛选此前会对每个实际单元格直接尝试 `big.Rat.SetString`；普通文本列即使不可能是数值，也会重复进入高精度解析路径。
- 新增 `parseResultFilterNumber`，复用排序键的数值候选字符预检，只有可能符合有理数语法的文本才创建 `big.Rat` 并解析；数值比较、等值比较和区间比较统一使用该入口。
- 保持等值条件在实际值不是数值时回退到原有文本比较；大小比较 / 数值区间遇到普通文本仍返回不匹配。
- 新增十六进制、二进制、八进制、分数、科学计数法、下划线数值、空白和普通文本回归测试；增加 1 万 / 10 万 / 50 万行普通文本列数值条件基准。
- 本轮没有本地 Go 测试或基准数据；以最新 head 的 Linux / Windows CI 验收正确性，实际性能收益仍需在开发机执行 `BenchmarkBuildResultRowViewTextNumericFilter`。


### 2026-11-27：无活动列条件时跳过筛选状态分配

- 结果视图刷新会按列数准备列筛选状态；即使用户没有启用任何列条件，之前仍会分配一份与结果列数等长的空状态切片，并在每一行遍历这些无效条件。
- `prepareResultColumnFilters` 现在先检查是否存在非空条件；没有活动条件时返回 nil，让逐行筛选直接走空切片快路径。存在条件时仍按原始列索引构建等长状态，避免稀疏条件错位。
- 新增测试覆盖全空条件返回 nil，以及稀疏条件仍准确匹配原始列；增加 64 列无活动筛选、1 万 / 10 万 / 50 万行基准。
- 本轮未执行本地 Go 测试或基准；待最新 head 的 Linux / Windows CI 验证，基准需在开发机实测后才能判断实际收益。


### 2026-11-27：稀疏列筛选只遍历活动条件

- 列筛选条件之前按结果列数保存状态；即使 64 列中只有 1 列设置条件，每行仍需遍历 64 个状态。
- 改为紧凑保存活动条件及其原始列索引，逐行筛选只遍历实际启用的条件；列索引仍指向原始结果列，越界列继续判定为不匹配。
- 更新测试覆盖空条件、稀疏列索引、匹配和阈值不匹配；增加 64 列仅 1 个活动条件的 1 万 / 10 万 / 50 万行基准。
- 未执行本地 Go 测试或基准；以最新 head 的 Linux / Windows CI 验证，性能数值需开发机实测。

### 2026-11-27：修复紧凑列筛选重构后的编译错误

- 最新 head 的 CI Run [45960486234](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45960486234) 中，Linux 与 Windows 的 `Run tests` 均在编译阶段失败；根因是筛选状态切换为 `[]indexedResultColumnFilter` 后，`between:` 分支和普通比较分支仍使用旧的 `prepared[column]` 下标赋值，单值条件适配函数也仍直接返回包装结构体。
- 已将两处分支统一改为追加 `{column, filter}`，保留原始列索引；单值适配函数改为返回包装结构中的 `filter`。这修复的是类型不匹配编译错误，不改变筛选表达式语义。
- 修复提交：`b6c3e389ce6612c0fcd0c08a09b959de8b7babff`（`fix(query): 修复紧凑列筛选条件写入`）。
- 本次未执行本地 Go 测试、vet、build 或性能基准；必须以该修复提交触发的 Linux / Windows CI 结果验收。此前 Run `45960486234` 对应旧 head，不能作为修复后的验收结论。

### 2026-11-27：同步稀疏筛选测试断言

- 修复类型错误后，CI 已进入测试阶段；Run `45961781776`（提交 `b6c3e38`）和 Run `45961800277`（提交 `0b4014f`）的 Linux / Windows 测试均发现同一条旧断言失败：`TestPreparedResultColumnFiltersPreserveColumnPositions` 仍期待保存 2 个筛选项，但紧凑切片设计只保留非空活动条件。
- 已将断言调整为仅期待 1 个活动条件，并明确验证其原始列索引仍为 1；行匹配行为断言继续保留。
- 修复提交：`b5a9dfa26cd0d720e2cf83fe65593d39c5221958`（`test(query): 更新稀疏列筛选数量断言`）。
- 本地未执行 Go 测试；等待该提交对应的 Linux / Windows CI 重新验收。此前两个失败 Run 均不代表本次测试断言修复后的结果。


### 2026-11-27：补充全局关键字与稀疏列条件组合筛选基准

- 新增 `BenchmarkBuildResultRowViewCombinedFilters`，在 64 列宽表上同时启用全局关键字和第 64 列数值条件，覆盖 1 万 / 10 万 / 50 万行。
- 基准分别测量“全局关键字优先”和“列条件优先”两种等价 AND 执行顺序；合成数据令关键字命中率约 1%、列条件命中率约 10%，用于观察先执行低成本 / 高选择性条件是否能减少后续扫描。
- 两种顺序先校验结果索引完全一致；合成行数据按 1000 种不可变模式共享，避免 50 万行 × 64 列的基准准备占用过多内存。基准只比较扫描顺序，不修改生产筛选逻辑。
- 推荐在开发机运行：`go test ./internal/gui/gioapp/app -run '^$' -bench '^BenchmarkBuildResultRowViewCombinedFilters$' -benchmem`。
- 本轮未执行本地 Go 测试或性能基准；在取得目标机器实测数据前，不调整生产筛选顺序，也不宣称性能提升。
- 当前 head `a859666d56c158bd4d0199b6c42e341a89175dc7` 的 CI Run [45962760701](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45962760701) 已通过：Linux 与 Windows 的测试、vet 和预览构建全部成功。新增基准需由后续 head CI 验证编译，性能数值仍需开发机实测。


### 2026-11-27：重整 Gio 主工作区布局

- 修正主界面长期并排显示「连接」与「对象导航」两块左侧栏的问题：两者原先分别占用约 286dp / 300dp，导致 SQL 工作区被挤压；现在合并为一个左侧导航栏，连接列表在上、数据库对象树在下，SQL 编辑器与结果区共享右侧剩余宽度。
- 未连接数据库时，左侧仅显示连接管理；隐藏数据库对象树和空的表结构提示，右侧显示连接引导页，避免展示尚不可用的数据库对象区域。
- 连接成功后，连接列表区域限制在侧栏高度的一半以内（宽屏目标 220dp、窄屏 176dp），剩余空间留给数据库 / 表 / 视图导航；左侧栏宽度按窗口模式使用 280dp / 220dp，并受可用宽度约束。
- 顶栏增加始终可见的侧栏折叠 / 展开入口，原设置中的侧栏偏好仍然持久化；折叠后主 SQL 工作区获得全部可用宽度。
- 查询历史与收藏 SQL 改为互斥展开，避免两个固定高度面板同时占据约 364dp 垂直空间；表结构摘要区默认高度从 150dp 收敛到 120dp，并按窗口高度四分之一限制。
- 新增侧栏宽度与连接区高度边界测试。本轮未运行本地 gofmt、Go 测试、vet 或构建；需由本轮 head 的 Linux / Windows CI 验证，实际不同分辨率桌面交互仍需 Windows 实机确认。


### 2026-11-27：补齐原生 GUI 右键菜单迁移清单

- 回查旧 Vue 组件后确认，右键菜单属于既有功能，不应因 Gio 布局重构而删除。旧版数据库树包含数据库右键“在此创建表”；表 / 视图右键包含预览、查看 DDL、编辑表、删除表（确认后执行）。
- 旧版结果单元格右键包含复制单元格、复制 SQL 字面量、复制整行、复制单行 / 全部 INSERT，以及升序 / 降序和按值筛选；结果表头右键包含复制列名、复制全部列名、复制列值 / 去重列值、仅搜索当前列、排序、按值筛选、隐藏列 / 显示全部列和编辑键设置。
- 当前 Gio 对象树仅注册普通点击，结果单元格仅支持点击查看详情，尚未接入右键事件和上下文菜单；连接列表目前有独立的“更多”操作入口，但不能替代右键交互。该差异记录为功能迁移缺口，不标记为已恢复。
- 恢复顺序：先建立统一的 Gio 右键菜单交互层和菜单状态测试；再恢复数据库 / 表对象菜单及 DDL、建表、编辑、删除动作；随后恢复结果单元格和表头菜单，并逐项复用已有复制、筛选、排序、导出 / 编辑能力。对于新架构暂不具备的应用服务，不显示空菜单项，也不伪造成功操作。
- 最新 head `0e7ea642efeab57fd734cb82c216457f2aa2f6c8` 的 CI Run [45966152628](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45966152628) 已完成，Linux / Windows 测试、vet 和预览构建通过。右键菜单恢复尚未进入代码实现，需后续提交和新 head CI 验收。
- PR #1 继续保持 Open / Draft、base `main`、未合并；本轮未执行本地 Go 测试、vet、build 或桌面实机验证。


### 2026-11-27：恢复 Gio 原生界面右键交互（第一阶段）

- 在 Gio 工作区增加统一的次要鼠标键事件监听和上下文操作状态，避免继续依赖旧 Vue / WebView 的 `contextmenu` 事件。
- 连接列表右键连接项会展开已有操作区（测试、编辑、排序、删除等）；连接分组右键会展开已有分组操作（改名、排序、删除）。复用现有操作逻辑，不额外复制业务实现。
- 数据库节点右键提供复制数据库名、生成建表 SQL 模板、刷新对象；表 / 视图节点右键提供预览、生成 SELECT、生成 SHOW CREATE、ALTER 模板、DROP SQL 模板和复制完整名称。DDL / DROP 目前写入 SQL 编辑器供用户检查，不会在右键时直接执行破坏性语句。
- 结果单元格右键提供复制单元格、复制 SQL 字面量、复制整行、生成单条 / 全部 INSERT、按值筛选、升序 / 降序；表头右键提供复制列名、复制全部列名、复制列值 / 去重列值、把全局关键字转为当前列条件、排序、隐藏列和恢复全部列。
- 增加 SQL 字面量转义测试和各类上下文菜单动作完整性测试；结果单元格右键事件缓存随可见行回收，切换结果列时重置隐藏列状态。
- 连接右键操作复用当前“更多操作”区域；对象和结果右键菜单当前采用窄窗口友好的纵向操作列表。后续仍需补充表创建 / 编辑 / 删除的专用表单和确认流程、列隐藏交互测试，以及 Windows / Linux 实机鼠标验证。
- 本轮未执行本地 Go 测试、vet、gofmt 或 build；以本轮最新 head 的 Linux / Windows CI 为准。上一文档提交 head 的 CI Run [45967175813](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45967175813) 已通过，但不代表本轮右键代码已通过验收。
- PR #1 继续保持 Open / Draft、base `main`、未合并。

### 2026-11-27：修复 Gio 右键事件未注册命中区域

- 回查第一阶段右键实现发现，`watchSecondaryClick` 只调用了通用 `event.Op` 注册事件目标，却没有添加 `pointer.InputOp`。Gio 因此没有对应的鼠标命中区域，数据库、对象、结果单元格和表头的右键回调都无法收到次要按键事件；这解释了界面看似接入了右键、实际仍无法触发的问题。
- 已改为显式注册 `pointer.InputOp{Tag: tag, Types: pointer.Press}`，保留现有菜单动作与业务回调，不改变左键点击、排序和单元格详情行为。
- 目前数据库和对象菜单中的创建 / 编辑 / 删除仍是 SQL 模板或待迁移项，不应视为旧版完整功能已恢复；下一步继续补齐安全确认与真实应用动作，并增加 Gio 事件级测试。
- 本轮未执行本地 Go 测试、vet、gofmt 或桌面实机操作；必须以本次提交对应的 Linux / Windows CI 和用户实机右键验收为准。
## 2026-11-27：旧版功能迁移盘点与右键事件修复

### 迁移盘点口径

以 `docs/FEATURES.md` 的 12 个一级功能域为基准，逐项检查 Gio 新入口代码；“有服务层”不等于“有可用 UI”，“有 SQL 模板”不等于“有可视化管理动作”。本次静态盘点结果：

| 功能域（共 12 项） | Gio 当前状态 | 尚未同步 / 差异 |
|---|---|---|
| 连接管理 | 部分完成 | 新建、编辑、删除、测试和分组已有 UI；旧版断开 / 自动重连及完整右键菜单行为仍需核对与验收 |
| SQL 编辑器 | 部分完成 | 编辑、多标签、执行 / 取消已接入；语法高亮、上下文补全、格式化和完整快捷键行为未迁移 |
| 查询历史 | 已接入基础能力 | 搜索、回填、刷新、删除已接入；清空全部和完整右键行为需核对 |
| 收藏 SQL | 部分完成 | 新增、搜索、回填、重命名、删除已接入；自定义标题入口及更多批量管理未迁移 |
| 标签页恢复 | 部分完成 | 标题与 SQL 可恢复；查询结果快照、编辑光标 / 滚动等完整恢复能力未完成 |
| 数据库 / 表 / 视图浏览 | 部分完成 | 树浏览、结构 / DDL / 表详情已有；旧版单击预览、右键预览 / DDL / 编辑 / 删除的完整交互未完成 |
| 可视化建表 | 未完成 | 当前右键仅能生成 CREATE TABLE SQL 模板，没有建表表单、列定义器和 SQL 预览确认 |
| 可视化编辑表 | 未完成 | 当前右键仅能生成 ALTER 模板，没有加载结构后的变更编辑器、差异预览和执行确认 |
| 集群面板 | 未完成 | `system.clusters` 集群 / 分片 / 副本浏览和 SQL 片段插入未接入 |
| 国际化 | 未完成 | 语言自动检测、切换和偏好持久化未接入 |
| 配置导入导出 | 未完成 | JSON / YAML / CSV / DSN 等导入导出完整 UI 流程未接入 |
| 配置文件 / 本地存储 | 部分完成 | 连接、历史、收藏和设置已有本地存储；完整备份恢复、凭据安全存储和旧配置全量兼容仍需补齐 |

**统计结论：** 12 个功能域中，查询历史的基础能力已接入，6 个功能域为部分完成，5 个主要能力尚未迁移。逐条子功能仍需按旧版行为清单验收，不用一级功能域数量推算整体完成率。

### 本轮右键修复

- 上一提交误用了当前 Gio 版本不存在的 `pointer.InputOp`，导致 Linux / Windows `go test ./...` 均在 `context_menu.go:35` 编译失败（Run `45972207706`）。
- 改用 Gio 标准命中区域方式：在控件当前裁剪范围内 `clip.Rect.Push`，注册 `event.Op`，再恢复裁剪状态；事件仍通过 `pointer.Filter` 读取次要按键。
- 当前代码已修复 API 使用错误；需等待新 head CI 验证编译、测试、vet 和预览构建。右键在 Windows 桌面真实点击验收前不标记为完成。
- 现有菜单动作仍有明显缺口：对象菜单的编辑 / 删除目前只是 SQL 模板，不是实际编辑表 UI 或带确认的删除操作；数据库创建表也只是模板。结果表头菜单暂缺编辑定位键、隐藏列 SQL 改写等旧版能力；按值过滤当前只写入本地列过滤输入，不等价于旧版服务端 WHERE 面板。
- 下一阶段优先顺序：先让数据库 / 对象 / 单元格 / 表头右键稳定触发并可关闭；随后实现可视化建表、编辑表和删除确认；再补齐结果表头 / 单元格菜单差异；最后推进 SQL 编辑器高级能力、分页与完整导出、配置导入导出、集群和国际化。

### 2026-11-27：修正结果右键复制与 INSERT 目标

- 对照旧版结果表格功能说明，发现 Gio 右键的「复制整行」和「复制 INSERT」仍然包含已隐藏列，与旧版“按当前可见列裁剪”的行为不一致；INSERT 目标也始终使用 `table_name` 占位符，没有优先使用对象导航当前选中的表。
- 新增统一的可见列索引计算：复制整行、生成单条 INSERT、生成全部 INSERT 均跳过隐藏列，并保持列名和值的原始索引对应；当列全部隐藏时不生成空列 INSERT。
- INSERT 目标现在优先使用当前选中的数据库 / 表，数据库或表名中的反引号会正确转义；没有选中表时才回退到 `table_name` 占位符。
- 新增测试覆盖隐藏列裁剪、目标表选择、标识符反引号转义和复制整行行为。
- 代码提交：`9451e9f`（修复右键复制与 INSERT 列范围）；测试提交：`51c71af`（补充右键复制与 INSERT 回归测试）。
- 本轮未执行本地 Go 测试、vet、gofmt、build 或桌面实机操作；上一 head 的 CI Run [45975108075](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45975108075) 已通过，但它不包含本轮两项提交。本轮必须以最新 head 对应的 Linux / Windows CI 为准。
- 下一步继续处理右键菜单的真实功能迁移：对象树的可视化建表 / 编辑表 / 删除确认，以及结果表头的编辑定位键和 SQL 投影隐藏等缺口；不将 SQL 模板视为功能完成。
- PR #1 继续保持 Open / Draft、base `main`、未合并；不推进版本号。
### 2026-11-27：修复结果右键回归测试的状态初始化

- 最新 head `331a179dd8c6334fa3b20b48f681fd3363475806` 对应 CI Run [45980671484](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/45980671484) 的 Linux / Windows `Run tests` 均失败，失败位置为 `internal/gui/gioapp/app/context_menu_test.go`：测试直接初始化 `workspace.selectedDatabase`、`selectedTable`、`queryColumns`、`queryData`，但这些字段分别嵌入在 `explorerSelection` 与 `queryResultState` 中。
- 已按实际状态聚合结构修正测试：选中数据库 / 表通过 `explorerSelection` 初始化，结果列与数据通过 `queryResultState` 初始化；生产代码未因此改变。
- 修复提交：`feb4272670188076aed913e46c006ff3470ee3b0`（修复结果右键测试状态初始化）。
- 本地未执行 Go 测试、vet、gofmt 或 build；等待新 head 的 Linux / Windows CI 验证。
- 后续迁移仍按旧版 `docs/FEATURES.md` 对照：优先补齐数据库 / 表的可视化建表、编辑和删除确认，再恢复结果表头定位键、SQL 投影隐藏及服务端筛选 / 排序等行为。

## 13. 2026-11-27：迁入建表 DDL 生成核心

- 新增 `internal/gui/gioapp/app/create_table_ddl.go`，建立 Gio 建表定义模型与纯函数 SQL 生成器；覆盖数据库 / 表名反引号转义、列名转义、默认表达式、列注释与表注释转义、引擎、ORDER BY、PARTITION BY、PRIMARY KEY、SETTINGS。
- 对 MergeTree 系列默认补充 `ORDER BY tuple()`；非 MergeTree 引擎不擅自添加排序键。
- 增加数据库 / 表名 / 列定义校验和重复列名检查，避免空定义或重复列直接生成 DDL。
- 数据库右键「创建表 SQL」已改为调用新生成器，生成可编辑 SQL 到编辑器；这只是迁移了 DDL 核心和 SQL 模板入口，**尚未实现旧版可视化建表表单、列增删排序和实时预览 UI**。
- 新增 `create_table_ddl_test.go`，覆盖复杂标识符、注释引号、默认值、MergeTree 默认排序、Memory 引擎和无效定义。
- 代码提交：`996fa868`（DDL 核心）、`de5d867c`（测试）、`c2890204`（右键入口接入）。当前最新 head 的 CI 尚待检查；本轮未执行本地 gofmt / go test / go vet / build，也未进行真实桌面 GUI 验收。


## 14. 2026-11-29：迁入编辑表结构 ALTER SQL 核心

- 上一轮建表 DDL 提交 `e48cccd5` 的当前 head CI 已完成：Windows preview 与 Test and build 均成功。
- 新增 `internal/gui/gioapp/app/edit_table_ddl.go`，迁入旧版编辑表结构的核心变更模型与 SQL 生成逻辑，支持 MODIFY / RENAME / ADD（FIRST / AFTER）/ DROP。
- 修改列支持类型、默认表达式和注释；通过指针区分「不修改」与「清空默认值 / 注释」，生成逐条 ALTER 语句，便于后续 UI 逐条预览和定位失败项。
- 对数据库、表、列名及必需的新列名做校验；拒绝空变更、空修改和未知操作类型；标识符与注释沿用统一转义逻辑。
- 新增 `edit_table_ddl_test.go`，覆盖四类变更、特殊标识符、默认值 / 注释清空以及无效输入。
- 对象右键「生成 ALTER 模板」入口已接入新生成器，不再直接拼接 ALTER SQL 字符串。
- 本轮提交：`df452d6e`（生成核心）、`ae4f1f06`（测试）、`93431ac7`（右键入口接入）。
- **迁移边界**：可视化编辑表 Modal 尚未迁入；尚未实现从 DESCRIBE 载入完整字段、字段差异列表、执行前确认、逐条执行和失败后刷新。DROP 仍只是 SQL 模板，不是安全删除功能。
- 本轮未在本地运行 gofmt / go test / go vet / build，未进行 Windows / macOS / Linux 桌面实机验收；以最新 head CI 为准。


## 15. 2026-11-30：Gio 可视化建表表单第一阶段

- [x] 数据库节点右键菜单由“创建表 SQL”占位动作升级为“可视化创建表”，打开原生 Gio 表单。
- [x] 表单支持填写表名、表注释、引擎、ORDER BY、PARTITION BY、PRIMARY KEY、SETTINGS。
- [x] 字段列表支持新增和删除；每列可编辑列名、ClickHouse 类型、默认值和注释。
- [x] 表单预览复用 `buildCreateTableSQL`，由同一生成器完成字段 / 表名校验、重复列检查和 SQL 转义。
- [x] “生成到编辑器”将校验通过的 DDL 放入当前 SQL 编辑器，保留用户检查后再执行的安全步骤；本阶段不自动执行 DDL。
- [x] 字段列表提供上移 / 下移操作，生成 DDL 时按调整后的字段顺序输出；移动时保留该字段的编辑器值与控件状态。
- [ ] 引擎和类型当前为可编辑文本输入，尚未提供可搜索的预设选择器。
- [x] 字段列表使用 Gio `material.List` 独立滚动区域，字段较多时不再挤压 SQL 预览和底部操作区。
- [x] 字段行增加窄窗口响应式布局：宽度不足时改为上下分组的两列编辑，排序 / 删除操作独立占一行。
- [ ] 尚未进行本地 gofmt / go test / go vet / build 或真实桌面交互验收；本轮代码提交后的 CI 结果待最新 head 检查。
- 本轮新增 `create_table_view.go`，并修改 `run.go`、`context_menu.go` 接入表单状态和弹窗。
- 最新前置基线 `5fd234a` 对应 CI Run [46272410950](https://github.com/yuwen002/meteor-ch-workbench/actions/runs/46272410950) 已通过 Linux / Windows 检查；本轮提交产生新 head 后必须重新以新 SHA 验证。


## 16. 2026-11-30：建表字段顺序与滚动体验

- [x] 为每个字段增加上移 / 下移操作，首行禁用上移、末行禁用下移。
- [x] 使用整行状态对象移动字段，列名、类型、默认值、注释和控件状态随字段一起移动。
- [x] 字段列表改为独立滚动区域，字段数量增加时保持弹窗标题、表级属性、SQL 预览和底部操作区域稳定。
- [x] 新增字段移动测试，覆盖向前 / 向后移动、编辑值保留和越界索引不改变原列表。
- [ ] 最新提交的 CI 尚待验证；本轮没有本地执行 gofmt / go test / go vet / build，也没有真实桌面验收。
- 下一步：先验证本轮 CI；随后完善窄窗口字段行布局和 ClickHouse 引擎 / 类型选择体验，再进入可视化编辑表结构（DESCRIBE 加载、差异编辑、ALTER 预览与确认执行）。

- [x] 本轮继续增加字段行的窄窗口布局，避免四个编辑器和三个操作按钮在小尺寸窗口内横向挤压。

## 2026-11-30：补齐编辑表结构所需的字段默认值元数据

- [x] 扩展应用层 `metadata.Column`，新增 `DefaultKind` 与 `DefaultExpression`，同时保留原有 `HasDefault`，避免破坏现有调用方。
- [x] ClickHouse 元数据读取器从 `system.columns` 读取的默认值类型和表达式不再丢弃，完整传递给 GUI 层；可区分 DEFAULT、MATERIALIZED、ALIAS 等定义类型及其表达式。
- [x] 扩展元数据读取器测试，验证普通字段无默认值、默认值字段的类型和表达式均被正确保留。
- [ ] 可视化编辑表结构表单尚未迁入；下一步基于该元数据实现字段加载、修改 / 重命名 / 新增 / 删除、ALTER 预览和执行前确认。
- [ ] 本轮提交的 Linux / Windows CI 尚待验证；未执行本地 gofmt、go test、go vet、build，也未进行真实桌面 GUI 验收。

## 2026-11-30：可视化编辑表结构第一阶段

- [x] 新增 Gio 编辑表结构弹层，从 ClickHouse 元数据加载现有字段快照，保留字段名、类型、默认值表达式、默认值类型和注释。
- [x] 支持现有字段重命名、类型修改、默认值表达式修改 / 清空、注释修改，以及标记删除。
- [x] 支持新增字段、类型 / 默认值 / 注释填写，以及 FIRST / AFTER 位置设置。
- [x] 新增变更计算与校验：重复列名、空列名、空类型、AFTER 指向不存在或已删除字段、重命名冲突会阻止生成 SQL。
- [x] ALTER SQL 生成器保留 DEFAULT / MATERIALIZED / ALIAS 类型，避免编辑已有默认表达式时丢失原定义类型。
- [x] 表对象右键菜单增加“编辑表结构”入口；表单实时展示 ALTER SQL 预览，确认生成后写入当前 SQL 编辑器，明确不自动执行。
- [x] 删除字段需二次确认后才生成含 DROP COLUMN 的 SQL；确认只代表生成 SQL，不代表执行。
- [ ] 尚未实现表结构变更的自动执行、逐条执行失败定位、执行后自动刷新结构；当前需用户检查 SQL 并手动执行。
- [ ] 尚未在真实桌面窗口验收表单滚动、窄屏布局、字段编辑焦点与右键交互。
- [ ] 本轮 CI 尚待完成；未执行本地 gofmt、go test、go vet 或 build。


## 2026-11-30：编辑表结构变更逐条应用第一阶段

- [x] 编辑表结构弹层增加“应用变更”入口；执行前展示确认提示，包含 DROP 时明确警告列数据删除风险。
- [x] 复用应用层 Query Service 的 `ModeExec` 执行 ALTER，不在 GUI 直接访问数据库连接池。
- [x] 每条 ALTER 独立执行并按顺序处理；第一条失败立即停止，记录失败语句、已成功数量和错误原因。
- [x] 全部 ALTER 成功后重新读取表字段和表详情，并刷新当前数据库对象列表。
- [x] 增加执行顺序、失败即停止、取消上下文的单元测试。
- [ ] ClickHouse ALTER 的异步 DDL / 分布式 DDL 完成状态尚未轮询；当前以执行接口返回成功作为单条语句成功，不代表所有副本已完成最终应用。
- [ ] 尚未进行本地 gofmt / go test / go vet / build 和真实桌面执行验收；以本次提交最新 SHA 的 Linux / Windows CI 为准。
- [ ] 失败后已成功执行的 DDL 不会自动回滚；需要用户根据显示的失败语句和进度人工修复或重新打开表结构编辑器。


## 2026-12-23：隔离编辑表结构的连接上下文

- [x] 编辑表结构表单在打开时固定记录连接 ID；执行前校验当前连接和数据库仍与表单目标一致，防止切换连接后把 ALTER 发往错误的数据库。
- [x] 表结构异步加载响应增加连接 ID 匹配；切换连接后，迟到的旧连接结构响应不会填入当前表单。
- [x] ALTER 执行结果仅回写到与原连接 / 数据库 / 表一致的表单；Explorer 刷新也仅在当前仍选中该连接和数据库时触发。
- [x] 增加纯状态判断函数，覆盖执行结果目标一致与连接 / 数据库 / 表不一致的场景。
- [ ] 最新 head 的 Linux / Windows CI 尚待验证；未执行本地 gofmt、go test、go vet、build，也未进行真实桌面操作验收。
- [ ] ClickHouse 异步 DDL / 分布式 DDL 完成状态仍未轮询；执行接口返回成功不代表所有副本均已完成。


### 2026-12-23：将 ALTER 二次确认绑定到完整 SQL 快照

- [x] 复核发现原有确认状态虽然记录了 `confirmSQL` 字段，但执行路径未比较该快照；用户第一次确认后若继续编辑字段，第二次点击可能执行已变化的 SQL。
- [x] 新增确认快照，包含数据库、表名和完整 ALTER 语句序列；目标或任何语句发生变化时必须重新确认。
- [x] 确认按钮文案仅在当前 SQL 与已确认快照一致时显示“确认应用”，避免 UI 暗示旧确认仍有效。
- [x] 增加快照对数据库、表和 SQL 内容变化的回归测试。
- [ ] 最新 head 的 Linux / Windows CI 尚待验证；未执行本地 Go 命令或真实桌面操作验收。
