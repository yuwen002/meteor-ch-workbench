# Meteor CH Workbench

> 跨平台 ClickHouse GUI 工作台 / A cross-platform ClickHouse GUI workbench

一个基于 **Go + Fyne v2** 构建的轻量级 ClickHouse 图形化客户端，支持 Windows / macOS / Linux。无需安装、无需前端构建，单文件 exe 即可运行。

---

## 特性

### 连接与界面
- **多连接管理** — 连接分组、拖拽排序、连接测试、TLS / LZ4 压缩
- **分组与连接标识色（DBeaver 风格）** — 一排色块直接点选，整行/整块淡色底联动树、标签栏、连接下拉框、结果标题条、编辑器侧色条与状态栏；连接自身色优先，否则继承分组色
- **多语言包** — 窗口 → 语言子菜单即时切换（zh / en 及自定义语言包），未翻译词条自动回退，写入 `settings.json`
- **布局记忆** — 侧边栏宽度、编辑器/结果分割比、结果表列宽与窗口形态持久化，下次启动恢复
- **紧凑界面** — 单行工具栏（左侧可滚动、右侧连接选择器固定可见）、标签横向滚动与翻页

### SQL 编辑与查询
- **SQL 编辑器** — 双层叠加（透明 Entry 负责输入/光标 + RichText 负责语法着色），逐字符对齐、多光标底色高亮、关键字/库表上下文提示
- **快捷执行** — `Ctrl/Cmd + Enter` 执行（有选中文本时只执行选中部分），`Esc` 停止查询
- **多标签页** — 同时开多个查询标签，各自独立结果与状态，重启自动恢复
- **查询取消** — 长查询可随时停止（CancelQuery + context）
- **结果集分页与搜索** — 每页 50/100/200/500，上一页/下一页，自动 LIMIT/OFFSET 拼接；结果区按全列搜索
- **结果集导出** — 注册表自动感知格式，CSV / TSV / JSONL / JSON / Markdown / INSERT / YAML 等
- **EXPLAIN 执行计划** — 一键查看查询计划
- **定时刷新** — 5s/10s/30s 自动重跑当前 SQL
- **单元格编辑** — 点击单元格生成 ALTER UPDATE 语句，支持 String / Number / DateTime 类型

### 辅助功能
- **查询历史** — 自动记录最近 200 条 SQL，点击回填编辑器
- **收藏 SQL** — 收藏常用查询，快速加载
- **配置导入导出** — JSON / YAML / CSV / DSN / DBeaver 多种格式，可脱敏、可合并
- **数据库 / 表 / 视图浏览** — 侧边栏树状结构（懒加载），单击预览

更细粒度的用户视角说明见 [docs/FEATURES.md](./docs/FEATURES.md)。

---

## 架构

```
┌──────────────────────────────────────────────────┐
│                 Fyne v2 GUI                      │
│  ┌─────────────────────┐  ┌──────────────────┐  │
│  │  fyneapp/main_window│  │  side_panels.go   │  │
│  │  sql_editor / tabs  │  │  connection_dialog│  │
│  │  result_table       │  │  color_select     │  │
│  └─────────┬───────────┘  └────────┬─────────┘  │
│            │      NewMainWindow     │            │
└────────────┼────────────────────────┼────────────┘
             │                       │
             ▼                       ▼
┌──────────────────────────────────────────────────┐
│              internal/app.App (纯 Go)             │
│  Query / CancelQuery / TestConnection /           │
│  GetDatabases / GetTables / GetViews /            │
│  GetClusters / SaveSQL / GetQueryHistory / ...    │
└──────────────────────┬───────────────────────────┘
                       │
                       ▼
          clickhouse-go/v2 driver
```

**单向依赖链**：`main.go → fyneapp → internal/app → clickhouse/config`，无循环依赖。后端 100% 复用，UI 只负责事件分发。

## 快速开始

### 前置依赖

- Go >= 1.22

### 开发模式

```bash
go run .
```

### 构建生产版本

```bash
go build -ldflags "-H windowsgui -s -w" -o meteor-ch-workbench.exe .
```

参数说明：
- `-H windowsgui`：PE 子系统设为 2（Windows GUI），避免弹出 DOS 黑窗口
- `-s -w`：去掉符号表，体积约从 63 MB 降到 ~34 MB

### 校验命令

```bash
go build ./...      # 编译全量
go vet ./...        # 静态检查
go test -count=1 ./... # 单元测试（含 GUI 控件回归）
```

## 配置文件位置

默认采用**绿色软件形态**：优先读取可执行文件所在目录下的 `config\` 子目录；若 exe 路径不可读，回退到系统用户配置目录（Windows `%AppData%\meteor-ch-workbench\`、macOS `~/Library/Application Support/meteor-ch-workbench/`、Linux `~/.config/meteor-ch-workbench/`）。

包含以下 JSON 文件：
- `connections.json` — 连接列表 + 文件夹分组（含各自标识色）
- `history.json` — 查询历史
- `tabs.json` — 标签页状态（重启恢复）
- `saved_sql.json` — 收藏 SQL
- `settings.json` — 行数上限 / 界面语言 / 刷新间隔 / 上次目录 / 布局记忆 / 窗口记忆

> 手改 `settings.json` 必须保存为**无 BOM 的 UTF-8**；带 BOM 会导致整份配置被静默忽略。`connections.json` 中密码为明文存储，仅位于本机配置目录，请勿随意外发。

## 目录结构

```
.
├── main.go                           # Fyne 入口：NewMainWindow + Lifecycle
├── internal/
│   ├── app/
│   │   └── app.go                    # 业务门面：Query / CancelQuery / ...
│   ├── clickhouse/
│   │   ├── service.go                # ClickHouse 连接、查询、取消
│   │   ├── metadata.go               # 数据库 / 表 / 视图 / 集群元数据
│   │   ├── export.go                 # 结果集导出注册表（CSV/JSON/MD/INSERT/...）
│   │   └── import.go                 # 结果集导入注册表
│   ├── config/
│   │   ├── manager.go                # 连接 + 文件夹持久化
│   │   ├── settings.go               # settings.json + 布局/窗口记忆
│   │   ├── history.go                # 查询历史持久化
│   │   └── saved_sql.go              # 收藏 SQL 持久化
│   └── gui/
│       └── fyneapp/
│           ├── main_window.go        # 主窗口：布局、菜单、快捷键、语言切换
│           ├── tree_pane.go          # 侧边栏树、右键菜单、懒加载元数据
│           ├── connection_dialog.go  # 连接/分组 CRUD 对话框
│           ├── color_select.go       # 预设色板色块直选控件
│           ├── conn_color*.go        # 颜色继承计算与 DBeaver 风格着色联动
│           ├── sql_editor.go         # 双层 SQL 编辑器（输入+高亮）
│           ├── sql_highlight.go      # SQL 词法高亮着色
│           ├── tab_bar.go            # 可横向滚动标签栏
│           ├── result_table.go       # Fyne Table 封装 + 搜索/列宽
│           ├── i18n.go               # LanguagePack 注册表 + tr()
│           └── ...                   # 其余职责详见 docs/CODE_INDEX.md
└── docs/
    ├── API.md                        # 后端公开方法契约（纯 Go）
    ├── FEATURES.md                   # 用户视角功能说明
    ├── CODE_INDEX.md                 # 代码索引
    └── migration/
        └── FYNE_PLAN.md              # Fyne 迁移进度表
```

## 技术栈

| 层 | 技术 |
|----|------|
| GUI 框架 | [Fyne v2.8+](https://fyne.io/) |
| 后端 | Go 1.22+，[clickhouse-go/v2](https://github.com/ClickHouse/clickhouse-go) |
| 打包 | `go build` 直接产出可执行文件（~34 MB） |

## 迁移历史

本项目原基于 Wails v3 + Vue 3 + TypeScript，2025-11-27 删除前端目录，2026 年起迁移至 Fyne v2。详见 [docs/migration/FYNE_PLAN.md](./docs/migration/FYNE_PLAN.md)。

## License

MIT
