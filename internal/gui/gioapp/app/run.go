// Package app 提供基于新 application 服务的 Gio 原生工作台入口。
package app

import (
	"context"
	"fmt"
	"image"
	"sync"
	"time"

	gio "gioui.org/app"
	"gioui.org/gesture"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	gioexplorer "gioui.org/x/explorer"

	metadataapp "github.com/yuwen002/meteor-ch-workbench/internal/application/metadata"
	queryapp "github.com/yuwen002/meteor-ch-workbench/internal/application/query"
	"github.com/yuwen002/meteor-ch-workbench/internal/bootstrap"
	"github.com/yuwen002/meteor-ch-workbench/internal/domain/queryhistory"
	savedsqldomain "github.com/yuwen002/meteor-ch-workbench/internal/domain/savedsql"
	"github.com/yuwen002/meteor-ch-workbench/internal/domain/connection"
	settingsdomain "github.com/yuwen002/meteor-ch-workbench/internal/domain/settings"
	connectionui "github.com/yuwen002/meteor-ch-workbench/internal/gui/gioapp/connection"
	workspaceui "github.com/yuwen002/meteor-ch-workbench/internal/gui/gioapp/workspace"
)

type metadataService interface {
	ListDatabases(context.Context, string) ([]string, error)
	ListTables(context.Context, string, string) ([]metadataapp.Object, error)
	ListViews(context.Context, string, string) ([]metadataapp.Object, error)
	GetTableSchema(context.Context, string, string, string) ([]metadataapp.Column, error)
	GetTableDetails(context.Context, string, string, string) (metadataapp.TableDetails, error)
}

type structObject = metadataapp.Object

type schemaResult struct {
	seq          uint64
	connectionID string
	database     string
	table        string
	columns      []metadataapp.Column
	details      metadataapp.TableDetails
	err          error
}

type queryCellSelection struct {
	row    int
	column queryapp.Column
	value  string
}

type deleteResult struct {
	id  string
	err error
}

type historySaveResult struct {
	action string
	err    error
}

type historyListResult struct {
	seq   uint64
	items []queryhistory.Entry
	err   error
}

type savedSQLResult struct {
	name   string
	action string
	err    error
}

type savedSQLListResult struct {
	seq   uint64
	items []savedsqldomain.Entry
	err   error
}

type saveResult struct {
	item connection.Connection
	err  error
}

type connectionCheck struct {
	seq       uint64
	id        string
	databases []string
	err       error
}

type editTableApplyResult struct {
	connectionID string
	database string
	table string
	statements []string
	completed int
	failedStatement string
	columns []metadataapp.Column
	details metadataapp.TableDetails
	err error
}

type objectsResult struct {
	seq          uint64
	connectionID string
	database     string
	tables       []metadataapp.Object
	views        []metadataapp.Object
	err          error
}

// Run 使用新架构服务启动 Gio 窗口，不再依赖旧 internal/app.Service。
func Run(window *gio.Window, services *bootstrap.Services) error {
	if services == nil || services.Connections == nil || services.Folders == nil || services.Metadata == nil || services.Queries == nil || services.History == nil || services.SavedSQL == nil || services.Settings == nil {
		return fmt.Errorf("新架构应用服务未初始化")
	}
	preferences := settingsdomain.Default()
	if loaded, loadErr := services.Settings.Load(context.Background()); loadErr == nil {
		preferences = loaded
	}
	model, err := connectionui.NewModel(services.Connections, services.Folders)
	if err != nil {
		return err
	}
	explorer := gioexplorer.NewExplorer(window)
	lifecycleCtx, cancelLifecycle := context.WithCancel(context.Background())
	state := &workspace{
		lifecycleCtx: lifecycleCtx,
		cancelLifecycle: cancelLifecycle,
		window:           window,
		explorer:         explorer,
		services:         services,
		queryRowLimit:    preferences.QueryRowLimit,
		settingsPreferences: preferences,
		connectionSidebarCollapsed: preferences.SidebarCollapsed,
		connections:      model,
		theme:            material.NewTheme(),
		checkResults:     make(chan connectionCheck, 4),
		saveResults:      make(chan saveResult, 2),
		deleteResults:    make(chan deleteResult, 4),
		historyResults:   make(chan historySaveResult, 16),
		historyListResults: make(chan historyListResult, 2),
		savedSQLResults:  make(chan savedSQLResult, 4),
		savedSQLListResults: make(chan savedSQLListResult, 2),
		objectResults:    make(chan objectsResult, 8),
		schemaResults:    make(chan schemaResult, 4),
		editTableApplyResults: make(chan editTableApplyResult, 2),
		queryResults:     make(chan queryEvent, queryResultQueueCapacity),
		sqlWorkspace:     workspaceui.NewTabs(),
		sqlTabStates:     map[workspaceui.TabID]sqlTabState{1: {SortColumn: -1}},
		queryRows:        widget.List{List: layout.List{Axis: layout.Vertical}},
		savedSQLList:     widget.List{List: layout.List{Axis: layout.Vertical}},
		queryHorizontal:  widget.List{List: layout.List{Axis: layout.Horizontal}},
		queryDetailRows:  widget.List{List: layout.List{Axis: layout.Vertical}},
		queryCellClicks:  make(map[int64]*widget.Clickable),
		queryCellRightClicks: make(map[int64]*rightClickTag),
		databaseRightClicks: make(map[string]*rightClickTag),
		objectRightClicks: make(map[string]*rightClickTag),
		hiddenResultColumns: make(map[int]bool),
		resultCellText:   make(map[int64]string),
		exportResults:    make(chan exportResult, 4),
		resultSortColumn: -1,
		databaseClicks:   make(map[string]*widget.Clickable),
		objectClicks:     make(map[string]*widget.Clickable),
		databaseList:     widget.List{List: layout.List{Axis: layout.Vertical}},
		objectList:       widget.List{List: layout.List{Axis: layout.Vertical}},
		objectTreeList:   widget.List{List: layout.List{Axis: layout.Vertical}},
		columnList:       widget.List{List: layout.List{Axis: layout.Vertical}},
	}
	state.applyTheme(preferences.Theme)
	state.connectionView, err = connectionui.NewView(model, state.reloadConnections, state.selectConnection)
	if err != nil {
		return err
	}
	state.connectionView.SetOnSave(state.saveConnection)
	state.connectionView.SetOnDelete(state.deleteConnection)
	state.queryEditor.SingleLine = false
	state.goWorker(state.reloadConnections)

	var ops op.Ops
	for {
		event := window.Event()
		state.explorer.ListenEvents(event)
		switch e := event.(type) {
		case gio.DestroyEvent:
			state.explorerRequests.Cancel()
			state.cancelActiveQuery("窗口已关闭")
			// 取消入口请求后关闭后台任务注册，再等待所有已登记任务退出。
			state.shutdownWorkers()
			return e.Err
		case gio.FrameEvent:
			gtx := gio.NewContext(&ops, e)
			state.drainResults()
			state.drainExportResults()
			state.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

type workspace struct {
	window            *gio.Window
	lifecycleCtx      context.Context
	cancelLifecycle   context.CancelFunc
	lifecycleMu       sync.Mutex
	lifecycleClosing  bool
	workers           sync.WaitGroup
	services          *bootstrap.Services
	connections       *connectionui.Model
	connectionView    *connectionui.View
	theme             *material.Theme
	checkResults      chan connectionCheck
	saveResults       chan saveResult
	deleteResults     chan deleteResult
	historyResults    chan historySaveResult
	historyListResults chan historyListResult
	historyToggle     widget.Clickable
	historyVisible    bool
	historySearch     widget.Editor
	historyList       widget.List
	historyItems      []queryhistory.Entry
	historyClicks     []widget.Clickable
	historyDeleteClicks []widget.Clickable
	historyClear      widget.Clickable
	historyRefresh    widget.Clickable
	historyListSeq    uint64
	savedSQLResults   chan savedSQLResult
	savedSQLListResults chan savedSQLListResult
	saveSQL           widget.Clickable
	savedSQLToggle    widget.Clickable
	savedSQLRefresh   widget.Clickable
	savedSQLVisible   bool
	savedSQLSearch    widget.Editor
	savedSQLList      widget.List
	savedSQLItems     []savedsqldomain.Entry
	savedSQLControls map[string]*savedSQLItemControls
	savedSQLRenameID  string
	savedSQLRenameEditor widget.Editor
	savedSQLRenameSave widget.Clickable
	savedSQLListSeq   uint64
	objectResults     chan objectsResult
	schemaResults     chan schemaResult
	editTableApplyResults chan editTableApplyResult
	queryResults      chan queryEvent
	queryEditor       widget.Editor
	sqlWorkspace      *workspaceui.Tabs
	sqlTabStates      map[workspaceui.TabID]sqlTabState
	sqlTabClicks      map[workspaceui.TabID]*widget.Clickable
	sqlTabCloseClicks map[workspaceui.TabID]*widget.Clickable
	sqlTabList        widget.List
	sqlNewTab         widget.Clickable
	queryRows         widget.List
	queryHorizontal   widget.List
	queryDetailRows   widget.List
	queryCellClicks   map[int64]*widget.Clickable
	queryCellRightClicks map[int64]*rightClickTag
	resultHeaderRightClicks []*rightClickTag
	databaseRightClicks map[string]*rightClickTag
	objectRightClicks map[string]*rightClickTag
	contextMenu contextMenuState
	createTableForm createTableFormState
	editTableForm editTableFormState
	hiddenResultColumns map[int]bool
	selectedQueryCell *queryCellSelection
	queryDetailClose  widget.Clickable
	queryDetailCopy   widget.Clickable
	queryRun          widget.Clickable
	queryCancel       widget.Clickable
	queryRuntimeState

	queryResultState
	queryRowLimit     int
	settingsToggle    widget.Clickable
	settingsVisible   bool
	settingsRowLimitEditor widget.Editor
	settingsRatioEditor widget.Editor
	settingsSidebarToggle widget.Clickable
	settingsThemeToggle widget.Clickable
	settingsStatus    string
	settingsSave      widget.Clickable
	settingsCancel    widget.Clickable
	settingsPreferences settingsdomain.Preferences

	resultView           []resultRowView
	resultViewDirty      bool
	resultSortKeyCache   resultSortKeyCache
	resultCellText       map[int64]string
	resultHeaderChildren []layout.FlexChild
	resultRowChildren    []layout.FlexChild
	resultPixelWidths    []int
	resultFilter         widget.Editor
	resultFilterLast     string
	resultFilterClear    widget.Clickable
	columnFilterEditors  []widget.Editor
	columnFilterLast     []string
	columnFilterClears   []widget.Clickable
	columnFilterClearAll widget.Clickable
	sortClicks           []widget.Clickable
	resultSortColumn     int
	resultSortDescending bool
	columnWidths         []unit.Dp
	columnDrags          []gesture.Drag
	columnDragLastX      []float32
	columnDragActive     []bool

	exportCSV     widget.Clickable
	exportTSV     widget.Clickable
	exportRunning bool
	exportResults chan exportResult
	explorer      *gioexplorer.Explorer

	databaseClicks             map[string]*widget.Clickable
	objectClicks               map[string]*widget.Clickable
	refreshObjects             widget.Clickable
	refreshConnection          widget.Clickable
	explorerSelection
	databaseList               widget.List
	objectList                 widget.List
	objectTreeList             widget.List
	columnList                 widget.List
	selectedID                 string
	selectedName               string
	connected                  bool
	connectionSidebarCollapsed bool
	sidebarToggle              widget.Clickable
	retryConnection            widget.Clickable
	loading                    string
	status                     string
	explorerRequests           explorerRequestState
}

func (s *workspace) saveConnection(item connection.Connection) {
	s.goWorker(func() {
		ctx, cancel := context.WithTimeout(s.lifecycleParent(), 10*time.Second)
		defer cancel()
		saved, err := s.connections.Save(ctx, item)
		result := saveResult{item: saved, err: err}
		select {
		case s.saveResults <- result:
		default:
		}
		s.window.Invalidate()
	})
}

func (s *workspace) deleteConnection(id string) {
	s.goWorker(func() {
		ctx, cancel := context.WithTimeout(s.lifecycleParent(), 10*time.Second)
		defer cancel()
		err := s.connections.Delete(ctx, id)
		select {
		case s.deleteResults <- deleteResult{id: id, err: err}:
		default:
		}
		s.window.Invalidate()
	})
}

func (s *workspace) reloadConnections() {
	ctx, cancel := context.WithTimeout(s.lifecycleParent(), 10*time.Second)
	defer cancel()
	if err := s.connections.Reload(ctx); err != nil {
		// 配置读取失败时不能静默显示空侧栏；侧栏空状态直接展示实际路径和错误。
		s.status = fmt.Sprintf("加载连接配置失败 · 配置文件：%s · 原因：%v", s.services.ConfigPath, err)
		s.connectionView.SetDiagnostic(s.status)
		s.window.Invalidate()
		return
	}
	snapshot := s.connections.Snapshot()
	s.status = fmt.Sprintf("配置正常 · %d 个连接 · %d 个分组 · %s", len(snapshot.Items), len(snapshot.Folders), s.services.ConfigPath)
	s.connectionView.SetDiagnostic(s.status)
	s.window.Invalidate()
}

func (s *workspace) selectConnection(item connection.Connection) {
	s.selectConnectionForTab(item, false)
}

func (s *workspace) selectConnectionForTab(item connection.Connection, preserveDatabase bool) {
	preserveDatabase = shouldPreserveTabDatabase(s.selectedID, item.ID, preserveDatabase)
	if s.queryRunning {
		s.cancelActiveQuery("查询已取消（切换连接）")
	}
	s.selectedID = item.ID
	s.selectedName = item.Name
	if tabID := s.sqlWorkspace.ActiveID(); tabID != 0 {
		tabState := s.sqlTabStates[tabID]
		tabState.ConnectionID = item.ID
		tabState.ConnectionName = item.Name
		if !preserveDatabase {
			tabState.Database = ""
		}
		s.sqlTabStates[tabID] = tabState
	}
	s.connected = false
	s.explorerSelection.ResetConnection()
	s.loading = "正在测试连接并读取数据库…"
	ctx, cancel := context.WithTimeout(s.lifecycleParent(), 15*time.Second)
	seq := s.explorerRequests.Begin(cancel)
	s.goWorker(func() {
		defer cancel()
		err := s.connections.Test(ctx, item)
		var databases []string
		if err == nil {
			databases, err = s.services.Metadata.ListDatabases(ctx, item.ID)
		}
		select {
		case s.checkResults <- connectionCheck{seq: seq, id: item.ID, databases: databases, err: err}:
		default:
			// 新请求会使旧结果失效；队列满时丢弃即可，避免窗口退出后阻塞后台 goroutine。
		}
		s.window.Invalidate()
	})
}

func (s *workspace) selectDatabase(name string) {
	if !s.connected || s.selectedID == "" {
		return
	}
	s.explorerSelection.SelectDatabase(name)
	if tabID := s.sqlWorkspace.ActiveID(); tabID != 0 {
		tabState := s.sqlTabStates[tabID]
		tabState.Database = name
		s.sqlTabStates[tabID] = tabState
	}
	s.loading = "正在读取表和视图…"
	ctx, cancel := context.WithTimeout(s.lifecycleParent(), 20*time.Second)
	seq, connectionID := s.explorerRequests.Begin(cancel), s.selectedID
	s.goWorker(func() {
		defer cancel()
		tables, err := s.services.Metadata.ListTables(ctx, connectionID, name)
		var views []structObject
		if err == nil {
			views, err = s.services.Metadata.ListViews(ctx, connectionID, name)
		}
		result := objectsResult{seq: seq, connectionID: connectionID, database: name, tables: tables, views: views, err: err}
		select {
		case s.objectResults <- result:
		default:
			// 数据库切换时旧结果已失效，队列满时不阻塞后台请求。
		}
		s.window.Invalidate()
	})
}

func databaseNameExists(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func (s *workspace) drainResults() {
	s.drainQueryResults()
	for {
		select {
		case result := <-s.editTableApplyResults:
			form := &s.editTableForm
			if isEditTableApplyForForm(form, result) {
				form.applying = false
				if result.err != nil {
					form.confirmApply = false
					form.confirmSQL = ""
					form.error = fmt.Sprintf("应用失败（已成功执行 %d/%d 条）。失败语句：%s；原因：%v。已成功执行的 DDL 不会自动回滚。", result.completed, len(result.statements), result.failedStatement, result.err)
				} else {
					form.load(result.database, result.table, result.columns)
					form.open = true
					form.error = fmt.Sprintf("已成功应用 %d 条 ALTER 语句，表结构已重新读取。", result.completed)
				}
			}
			if s.selectedID == result.connectionID && s.selectedDatabase == result.database {
				if result.err == nil {
					s.queryStatus = "表结构已更新"
					s.selectDatabase(result.database)
				} else {
					s.queryStatus = "表结构变更失败；请根据错误检查已执行语句"
				}
			}
		case result := <-s.saveResults:
			if result.err != nil {
				s.status = "保存连接失败：" + result.err.Error()
				continue
			}
			s.status = "连接已保存，正在测试连接…"
			s.selectConnection(result.item)
		case result := <-s.historyResults:
			if result.err != nil {
				action := result.action
				if action == "" { action = "保存查询历史" }
				s.status = action + "失败：" + result.err.Error()
			} else if result.action != "" {
				s.status = result.action + "成功"
				s.reloadHistory()
			} else if s.historyVisible {
				s.reloadHistory()
			}
		case result := <-s.historyListResults:
			if result.seq != s.historyListSeq { continue }
			if result.err != nil {
				s.status = "读取查询历史失败：" + result.err.Error()
			} else {
				s.historyItems = result.items
				s.historyClicks = make([]widget.Clickable, len(result.items))
				s.historyDeleteClicks = make([]widget.Clickable, len(result.items))
			}
		case result := <-s.savedSQLResults:
			if result.err != nil {
				action := result.action
				if action == "" { action = "收藏 SQL" }
				s.status = action + "失败：" + result.err.Error()
			} else {
				if result.action == "删除收藏" {
					s.status = "已删除收藏 SQL"
				} else if result.action == "重命名收藏" {
					s.status = "已重命名收藏 SQL：" + result.name
					s.savedSQLRenameID = ""
				} else {
					s.status = "已收藏 SQL：" + result.name
				}
				s.reloadSavedSQL()
			}
		case result := <-s.savedSQLListResults:
			if result.seq != s.savedSQLListSeq { continue }
			if result.err != nil {
				s.status = "读取收藏 SQL 失败：" + result.err.Error()
			} else {
				s.savedSQLItems = result.items
				s.syncSavedSQLControls(result.items)
			}
		case result := <-s.deleteResults:
			if result.err != nil {
				s.status = "删除连接失败：" + result.err.Error()
			} else {
				for tabID, tabState := range s.sqlTabStates {
					if tabState.ConnectionID == result.id {
						tabState.Status = "关联连接已删除，请重新选择连接"
						s.sqlTabStates[tabID] = tabState
					}
				}
				if s.selectedID == result.id {
					if s.queryRunning {
						s.cancelActiveQuery("查询已取消（连接已删除）")
					}
					s.selectedID = ""
					s.selectedName = ""
					s.connected = false
					s.explorerRequests.Cancel()
					s.explorerSelection.ResetConnection()
				}
				s.status = "连接已删除"
			}
		case result := <-s.checkResults:
			if result.seq != s.explorerRequests.Sequence() || result.id != s.selectedID {
				continue
			}
			s.loading = ""
			if result.err != nil {
				s.connected = false
				s.status = "连接测试或数据库读取失败：" + result.err.Error()
				s.explorerSelection.SetDatabases(nil)
			} else {
				s.connected = true
				s.explorerSelection.SetDatabases(result.databases)
				s.status = fmt.Sprintf("连接成功 · %d 个数据库", len(result.databases))
				if tabID := s.sqlWorkspace.ActiveID(); tabID != 0 {
					tabState := s.sqlTabStates[tabID]
					if database, missing := databaseForConnectedTab(tabState, result.id, result.databases); database != "" {
						s.selectDatabase(database)
					} else if missing {
						s.queryStatus = "此标签页上次使用的数据库已不存在：" + tabState.Database
					}
				}
			}
		case result := <-s.objectResults:
			if !isCurrentObjectsResult(result, s.explorerRequests.Sequence(), s.selectedID, s.selectedDatabase) {
				continue
			}
			s.loading = ""
			if result.err != nil {
				s.status = "读取数据库对象失败：" + result.err.Error()
				continue
			}
			s.explorerSelection.SetObjects(result.tables, result.views)
			s.status = fmt.Sprintf("%s · %d 张表 · %d 个视图", result.database, len(result.tables), len(result.views))
		case result := <-s.schemaResults:
			if !isCurrentSchemaResult(result, s.explorerRequests.Sequence(), s.selectedID, s.selectedDatabase, s.selectedTable) {
				continue
			}
			s.loading = ""
			if result.err != nil {
				if s.editTableForm.open && s.editTableForm.database == result.database && s.editTableForm.table == result.table {
					s.editTableForm.loading = false
					s.editTableForm.error = "读取表结构失败：" + result.err.Error()
				}
				s.status = "读取表结构失败：" + result.err.Error()
				continue
			}
			s.explorerSelection.SetSchema(result.columns, result.details)
			if s.editTableForm.open && s.editTableForm.connectionID == result.connectionID && s.editTableForm.database == result.database && s.editTableForm.table == result.table && s.editTableForm.loading {
				s.editTableForm.load(result.database, result.table, result.columns)
			}
			s.status = fmt.Sprintf("%s · %d 个字段", result.table, len(result.columns))
		default:
			return
		}
	}
}

func (s *workspace) layout(gtx layout.Context) layout.Dimensions {
	connectedID, connectingID := "", ""
	if s.connected {
		connectedID = s.selectedID
	}
	if s.selectedID != "" && s.loading != "" {
		connectingID = s.selectedID
	}
	s.connectionView.SetConnectionStatus(s.selectedID, connectedID, connectingID)
	// 整屏底色直接铺一层不透明矩形，避免任何录制/回放机制带来透明缝隙。
	paint.FillShape(gtx.Ops, colorAppBackground, clip.Rect{Max: gtx.Constraints.Max}.Op())
	outer := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(s.layoutTopBar),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(16), Right: unit.Dp(16), Top: unit.Dp(14), Bottom: unit.Dp(14)}.Layout(gtx, s.layoutWorkbench)
		}),
		layout.Rigid(s.layoutStatusBar),
	)
	return layout.Stack{Alignment: layout.Center}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions { return outer }),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return s.connectionView.Modal(gtx, s.theme)
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			if !s.settingsVisible { return layout.Dimensions{} }
			return s.layoutSettingsPanel(gtx)
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			if !s.createTableForm.open { return layout.Dimensions{} }
			return s.layoutCreateTableForm(gtx)
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			if !s.editTableForm.open { return layout.Dimensions{} }
			return s.layoutEditTableForm(gtx)
		}),
	)
}

func (s *workspace) layoutWelcome(gtx layout.Context) layout.Dimensions {
	return s.card(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(unit.Dp(56)), gtx.Dp(unit.Dp(56)))
					fillRounded(gtx, size, radiusM, colorAccent)
					return layout.Dimensions{Size: size}
				}),
				layout.Rigid(layout.Spacer{Height: spaceL}.Layout),
				layout.Rigid(styledText(s.theme, "Meteor CH Workbench", unit.Sp(26), colorTextPrimary)),
				layout.Rigid(layout.Spacer{Height: spaceS}.Layout),
				layout.Rigid(styledText(s.theme, "轻量级 ClickHouse 数据库 IDE", unit.Sp(13), colorTextSecondary)),
				layout.Rigid(layout.Spacer{Height: spaceXL}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					message, dot := "尚未连接数据库", colorTextMuted
					if s.selectedName != "" && s.loading != "" {
						message, dot = "正在连接 · "+s.selectedName, colorWarning
					}
					if s.selectedName != "" && s.loading == "" && !s.connected {
						message, dot = "连接失败 · "+s.selectedName, colorWarning
					}
					return s.statusPill(gtx, dot, message, adaptiveMaxLines(gtx))
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if s.status == "" {
						return layout.Dimensions{}
					}
					return layout.Inset{Top: spaceS}.Layout(gtx, styledText(s.theme, s.status, unit.Sp(12), colorTextMuted))
				}),
				layout.Rigid(layout.Spacer{Height: spaceXL}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					var click *widget.Clickable
					label := "刷新连接列表"
					if s.selectedID != "" && s.loading == "" && !s.connected {
						click = &s.retryConnection
						label = "重新连接"
					} else {
						click = &s.refreshConnection
					}
					if click.Clicked(gtx) {
						if s.selectedID != "" && s.loading == "" && !s.connected {
							for _, item := range s.connections.Snapshot().Items {
								if item.ID == s.selectedID {
									s.selectConnection(item)
									break
								}
							}
						} else {
							s.reloadConnections()
						}
					}
					button := material.Button(s.theme, click, label)
					button.CornerRadius = radiusS
					button.Inset = layout.Inset{Left: unit.Dp(18), Right: unit.Dp(18), Top: unit.Dp(8), Bottom: unit.Dp(8)}
					button.TextSize = unit.Sp(12)
					return button.Layout(gtx)
				}),
			)
		})
	})
}
func (s *workspace) layoutTopBar(gtx layout.Context) layout.Dimensions {
	compact := isCompact(gtx)
	inset := layout.Inset{Left: spaceXL, Right: spaceXL, Top: spaceM, Bottom: spaceM}
	if compact {
		inset.Left, inset.Right = spaceM, spaceM
	}
	return s.topSurface(gtx, colorSurface, func(gtx layout.Context) layout.Dimensions {
		return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			children := make([]layout.FlexChild, 0, 6)
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(gtx.Dp(unit.Dp(30)), gtx.Dp(unit.Dp(30)))
						fillRounded(gtx, size, radiusS, colorAccent)
						return layout.Dimensions{Size: size}
					}),
					layout.Rigid(layout.Spacer{Width: spaceM}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						titleText := "Meteor CH Workbench"
						if compact {
							titleText = "Meteor CH"
						}
						widgets := []layout.FlexChild{layout.Rigid(styledText(s.theme, titleText, unit.Sp(15), colorTextPrimary))}
						if !compact {
							widgets = append(widgets, layout.Rigid(styledText(s.theme, "轻量级 ClickHouse 数据库 IDE", unit.Sp(10), colorTextMuted)))
						}
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, widgets...)
					}),
				)
			}))
			spacerWidth := unit.Dp(32)
			if compact {
				spacerWidth = spaceM
			}
			children = append(children, layout.Rigid(layout.Spacer{Width: spacerWidth}.Layout))
			children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				label, dot := "未连接 · 选择连接开始工作", colorTextMuted
				if s.selectedName != "" && s.loading != "" {
					label = "正在连接 · " + s.selectedName
					dot = colorWarning
				}
				if s.connected {
					label = "已连接 · " + s.selectedName
					dot = colorSuccess
				}
				if s.selectedName != "" && s.loading == "" && !s.connected {
					label = "连接失败 · " + s.selectedName
					dot = colorWarning
				}
				return s.statusPill(gtx, dot, label, adaptiveMaxLines(gtx))
			}))
			children = append(children, layout.Rigid(layout.Spacer{Width: spaceXS}.Layout))
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if s.sidebarToggle.Clicked(gtx) {
					s.toggleSidebarPreference()
				}
				label := "收起侧栏"
				if s.connectionSidebarCollapsed {
					label = "展开侧栏"
				}
				if compact {
					label = "侧栏"
				}
				return s.smallButton(gtx, &s.sidebarToggle, label, false)
			}))
			children = append(children, layout.Rigid(layout.Spacer{Width: spaceXS}.Layout))
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if s.settingsToggle.Clicked(gtx) { s.openSettings() }
				return s.smallButton(gtx, &s.settingsToggle, "设置", false)
			}))
			children = append(children, layout.Rigid(layout.Spacer{Width: spaceXS}.Layout))
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if s.refreshConnection.Clicked(gtx) {
					s.reloadConnections()
				}
				label := "刷新连接"
				if compact {
					label = "刷新"
				}
				button := material.Button(s.theme, &s.refreshConnection, label)
				button.TextSize = unit.Sp(11)
				button.Inset = layout.Inset{Left: unit.Dp(12), Right: unit.Dp(12), Top: unit.Dp(6), Bottom: unit.Dp(6)}
				button.CornerRadius = radiusS
				return button.Layout(gtx)
			}))
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, children...)
		})
	})
}

func (s *workspace) panel(gtx layout.Context, child layout.Widget) layout.Dimensions {
	size := gtx.Constraints.Max
	if gtx.Constraints.Min.X > 0 {
		size.X = gtx.Constraints.Min.X
	}
	if gtx.Constraints.Min.Y > 0 {
		size.Y = gtx.Constraints.Min.Y
	}
	// 圆角半径不得超过短边一半，避免 clip.RRect 在小尺寸下生成退化路径。
	r := gtx.Dp(radiusM)
	if limit := min(size.X, size.Y) / 2; r > limit {
		r = limit
	}
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillRounded(gtx, size, radiusM, colorSurface)
			return layout.Dimensions{Size: size}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			if r > 0 {
				defer clip.RRect{Rect: image.Rectangle{Max: size}, NE: r, NW: r, SE: r, SW: r}.Push(gtx.Ops).Pop()
			}
			gtx.Constraints.Min = image.Point{}
			gtx.Constraints.Max = size
			return child(gtx)
		}),
	)
}

// layoutWorkbench 采用单一左侧工作区：连接列表与对象树纵向合并，
// 右侧只保留 SQL 编辑器和结果，避免连接侧栏与对象导航并排重复占宽。
func (s *workspace) layoutWorkbench(gtx layout.Context) layout.Dimensions {
	children := make([]layout.FlexChild, 0, 3)
	if !s.connectionSidebarCollapsed {
		preferredWidth := gtx.Dp(unit.Dp(280))
		if isCompact(gtx) {
			preferredWidth = gtx.Dp(unit.Dp(220))
		}
		width := workspaceSidebarWidth(gtx.Constraints.Max.X, preferredWidth)
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Pt(width, gtx.Constraints.Max.Y)
			gtx.Constraints.Max = image.Pt(width, gtx.Constraints.Max.Y)
			return s.layoutSidebar(gtx)
		}))
		children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout))
	}
	children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		if !s.connected {
			return s.layoutWelcome(gtx)
		}
		return s.layoutQueryWorkspace(gtx)
	}))
	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, children...)
}

// primaryButton 用于主操作（执行查询），用强调色与次要按钮区分开。
func (s *workspace) primaryButton(gtx layout.Context, click *widget.Clickable, label string, disabled bool) layout.Dimensions {
	button := material.Button(s.theme, click, label)
	button.TextSize = unit.Sp(12)
	button.Inset = layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14), Top: unit.Dp(5), Bottom: unit.Dp(5)}
	button.CornerRadius = radiusS
	button.Background = colorAccent
	button.Color = s.theme.Palette.ContrastFg
	if disabled {
		button.Background = colorSurfaceSubtle
		button.Color = colorTextSecondary
	}
	return button.Layout(gtx)
}

// smallButton 统一小尺寸次要按钮，避免各处手写字号与内边距。
func (s *workspace) smallButton(gtx layout.Context, click *widget.Clickable, label string, disabled bool) layout.Dimensions {
	button := material.Button(s.theme, click, label)
	button.TextSize = unit.Sp(11)
	button.Inset = layout.Inset{Left: unit.Dp(8), Right: unit.Dp(8), Top: unit.Dp(3), Bottom: unit.Dp(3)}
	button.CornerRadius = radiusS
	button.Background = colorSurfaceSubtle
	button.Color = colorTextSecondary
	if disabled {
		button.Color = colorTextMuted
	}
	return button.Layout(gtx)
}

func (s *workspace) loadTableSchema(table string) {
	if s.selectedID == "" || s.selectedDatabase == "" || table == "" {
		return
	}
	s.explorerSelection.SelectTable(table)
	s.loading = "正在读取表结构与 DDL…"
	ctx, cancel := context.WithTimeout(s.lifecycleParent(), 20*time.Second)
	seq, connectionID, database := s.explorerRequests.Begin(cancel), s.selectedID, s.selectedDatabase
	s.goWorker(func() {
		defer cancel()
		columns, err := s.services.Metadata.GetTableSchema(ctx, connectionID, database, table)
		var details metadataapp.TableDetails
		if err == nil {
			details, err = s.services.Metadata.GetTableDetails(ctx, connectionID, database, table)
		}
		select {
		case s.schemaResults <- schemaResult{seq: seq, connectionID: connectionID, database: database, table: table, columns: columns, details: details, err: err}:
		default:
		}
		s.window.Invalidate()
	})
}
