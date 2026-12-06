package fyneapp

import (
	"fmt"
	"image/color"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/yuwen002/meteor-ch-workbench/internal/clickhouse"
	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

type runShortcut struct {
	name string
}

func (s *runShortcut) ShortcutName() string  { return s.name }
func (s *runShortcut) Key() fyne.KeyName     { return fyne.KeyReturn }
func (s *runShortcut) Mod() fyne.KeyModifier { return fyne.KeyModifierControl }

type stopShortcut struct {
	name string
}

func (s *stopShortcut) ShortcutName() string  { return s.name }
func (s *stopShortcut) Key() fyne.KeyName     { return fyne.KeyEscape }
func (s *stopShortcut) Mod() fyne.KeyModifier { return 0 }

type completionShortcut struct {
	name string
}

func (s *completionShortcut) ShortcutName() string  { return s.name }
func (s *completionShortcut) Key() fyne.KeyName     { return fyne.KeySpace }
func (s *completionShortcut) Mod() fyne.KeyModifier { return fyne.KeyModifierControl }

type tabItemData struct {
	*container.TabItem
	tab *QueryTab
}

type dbCacheEntry struct {
	databases []string
	tables    map[string][]clickhouse.TableInfo
	views     map[string][]clickhouse.TableInfo
	clusters  []clickhouse.ClusterInfo
	loaded    bool
	loading   bool
}

const (
	connStateUnknown int32 = iota
	connStateConnecting
	connStateConnected
	connStateFailed
)

var (
	connColorUnknown    = color.NRGBA{R: 0x9E, G: 0x9E, B: 0x9E, A: 0xFF}
	connColorConnecting = color.NRGBA{R: 0xF2, G: 0xB1, B: 0x05, A: 0xFF}
	connColorConnected  = color.NRGBA{R: 0x2E, G: 0xA0, B: 0x43, A: 0xFF}
	connColorFailed     = color.NRGBA{R: 0xD9, G: 0x30, B: 0x25, A: 0xFF}
)

type MainWindow struct {
	window fyne.Window

	sidebar          *widget.Tree
	sidebarScroll    *sidebarScroll
	lastSelectedNode widget.TreeNodeID
	editor           *sqlEditor
	status           *widget.Label
	resultTable      *ResultTable
	pageSize         int
	pageOffset       int

	autoRefresh *time.Ticker
	refreshStop chan struct{}

	appTabs   *container.AppTabs
	tabItems  []*tabItemData
	tabs      []*QueryTab
	activeIdx int

	connections  []config.Connection
	folders      []config.Folder
	activeConnID string

	dbCache     map[string]*dbCacheEntry
	nodeWidgets []*treeNodeWidget

	connStates   map[string]int32
	connStatesMu sync.Mutex

	mainSplit *container.Split
	root      fyne.CanvasObject

	sidebarLayout *fixedWidthLayout
	sidebarBox    *fyne.Container

	layoutStop chan struct{}

	connDialog *ConnectionDialog
	sidePanels *SidePanels
	exporter   *ResultExporter
}

func NewMainWindow(w fyne.Window) *MainWindow {
	mw := &MainWindow{
		window:     w,
		dbCache:    make(map[string]*dbCacheEntry),
		connStates: make(map[string]int32),
	}
	mw.connDialog = NewConnectionDialog(w, mw.refreshSidebar)
	mw.loadTabs()
	mw.buildUI()
	mw.refreshSidebar()
	mw.restoreActiveTab()
	mw.registerShortcuts()
	mw.setupLifecycle()
	mw.setupMenu()
	mw.root = mw.layout()
	return mw
}

func (mw *MainWindow) CanvasObject() fyne.CanvasObject { return mw.root }

func (mw *MainWindow) knownTables() []string {
	if mw.activeConnID == "" {
		return nil
	}
	cache := mw.dbCache[mw.activeConnID]
	if cache == nil {
		return nil
	}
	var names []string
	for _, tables := range cache.tables {
		for _, t := range tables {
			names = append(names, t.Name)
		}
	}
	for _, views := range cache.views {
		for _, v := range views {
			names = append(names, v.Name)
		}
	}
	return names
}

func (mw *MainWindow) knownColumns() []string {
	res := mw.resultTable.Result()
	if res == nil {
		return nil
	}
	names := make([]string, 0, len(res.Columns))
	for _, c := range res.Columns {
		names = append(names, c.Name)
	}
	return names
}

func (mw *MainWindow) registerShortcuts() {
	canvas := mw.window.Canvas()
	canvas.AddShortcut(&runShortcut{name: "meteor.run"}, func(_ fyne.Shortcut) {
		mw.onRunQuery()
	})
	canvas.AddShortcut(&stopShortcut{name: "meteor.stop"}, func(_ fyne.Shortcut) {
		mw.onStopQuery()
	})
	canvas.AddShortcut(&completionShortcut{name: "meteor.complete"}, func(_ fyne.Shortcut) {
		mw.editor.TriggerCompletion()
	})
}

func (mw *MainWindow) setupLifecycle() {
	mw.window.SetCloseIntercept(func() {
		mw.saveTabs()
		if mw.layoutStop != nil {
			close(mw.layoutStop)
			mw.layoutStop = nil
		}
		mw.window.Close()
	})
	mw.startLayoutWatcher()
}

func (mw *MainWindow) startLayoutWatcher() {
	stop := make(chan struct{})
	mw.layoutStop = stop
	var last fyne.Size
	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				size := mw.window.Canvas().Size()
				if size == last {
					continue
				}
				last = size
				fyne.Do(func() { mw.ApplyAdaptiveLayout() })
			}
		}
	}()
}

func (mw *MainWindow) setupMenu() {
	m := fyne.NewMainMenu(
		fyne.NewMenu("文件(F)",
			fyne.NewMenuItem("新建连接", mw.onNewConnection),
			fyne.NewMenuItem("新建标签", mw.onNewTab),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("退出", mw.window.Close),
		),
		fyne.NewMenu("编辑(E)",
			fyne.NewMenuItem("切换注释", mw.onToggleComment),
			fyne.NewMenuItem("格式化 SQL", mw.onFormatSQL),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("清空编辑器", mw.onClearEditor),
		),
		fyne.NewMenu("导航(N)",
			fyne.NewMenuItem("刷新侧边栏", mw.refreshSidebar),
		),
		fyne.NewMenu("数据库(D)",
			fyne.NewMenuItem("测试当前连接", mw.onTestActiveConn),
			fyne.NewMenuItem("EXPLAIN 当前 SQL", mw.onExplain),
		),
		fyne.NewMenu("窗口(W)",
			fyne.NewMenuItem("新建标签", mw.onNewTab),
		),
		fyne.NewMenu("帮助(H)",
			fyne.NewMenuItem("关于 Meteor CH Workbench", func() {
				d := dialog.NewInformation("关于 Meteor CH Workbench",
					"Meteor CH Workbench\n\n"+
						"基于 Go + Fyne v2 的 ClickHouse 管理工具\n"+
						"Wails/Vue → 纯 Go + Fyne 重构版\n\n"+
						"作者：浮笙\n"+
						"邮箱：yuwen002@163.com",
					mw.window)
				d.Show()
			}),
		),
	)
	mw.window.SetMainMenu(m)
}

func parseNodeID(id widget.TreeNodeID) (kind string, parts []string) {
	if id == "" {
		return "root", nil
	}
	idx := strings.Index(string(id), ":")
	if idx < 0 {
		return "unknown", nil
	}
	kind = string(id)[:idx]
	rest := string(id)[idx+1:]
	parts = strings.Split(rest, ":")
	return kind, parts
}

func (mw *MainWindow) buildUI() {
	mw.sidebar = widget.NewTree(
		mw.treeChildUIDs,
		mw.treeIsBranch,
		mw.treeCreateNodeWidget,
		mw.treeUpdateNode,
	)
	mw.sidebar.OnSelected = mw.onSidebarSelected
	mw.sidebar.OnBranchOpened = mw.onBranchOpened
	mw.sidebarScroll = newSidebarScroll(mw.sidebar, func(pos fyne.Position) {
		mw.onTreeRightClick("root", pos)
	})

	mw.editor = newSQLEditor()
	mw.editor.SetText("-- Ctrl+Enter 执行查询\nSELECT 1")
	mw.editor.SetHintSources(mw.knownColumns, mw.knownTables)

	mw.status = widget.NewLabel("就绪")
	mw.status.Importance = widget.MediumImportance
	mw.pageSize = 100
	mw.pageOffset = 0

	mw.resultTable = NewResultTable()
	mw.resultTable.OnCellEdit(mw.onCellEdit)
	mw.resultTable.SetOnRightClick(mw.onResultTableRightClick)
	mw.rebuildAppTabs()
}

func (mw *MainWindow) treeChildUIDs(id widget.TreeNodeID) []widget.TreeNodeID {
	kind, parts := parseNodeID(id)
	switch kind {
	case "root":
		var ids []widget.TreeNodeID
		for _, f := range mw.folders {
			ids = append(ids, "folder:"+f.ID)
		}
		for _, c := range mw.connections {
			if c.FolderID == "" {
				ids = append(ids, "conn:"+c.ID)
			}
		}
		return ids
	case "folder":
		folderID := parts[0]
		var ids []widget.TreeNodeID
		for _, c := range mw.connections {
			if c.FolderID == folderID {
				ids = append(ids, "conn:"+c.ID)
			}
		}
		return ids
	case "conn":
		connID := parts[0]
		cache, ok := mw.dbCache[connID]
		if !ok || !cache.loaded {
			return nil
		}
		var ids []widget.TreeNodeID
		if len(cache.clusters) > 0 {
			ids = append(ids, "clusters:"+connID)
		}
		for _, db := range cache.databases {
			ids = append(ids, "db:"+connID+":"+db)
		}
		return ids
	case "clusters":
		connID := parts[0]
		cache, ok := mw.dbCache[connID]
		if !ok {
			return nil
		}
		var ids []widget.TreeNodeID
		for _, cl := range cache.clusters {
			ids = append(ids, "cluster_node:"+connID+":"+cl.Cluster+":"+cl.HostName)
		}
		return ids
	case "db":
		connID := parts[0]
		dbName := parts[1]
		cache, ok := mw.dbCache[connID]
		if !ok {
			return nil
		}
		var ids []widget.TreeNodeID
		for _, t := range cache.tables[dbName] {
			ids = append(ids, "tbl:"+connID+":"+dbName+":"+t.Name)
		}
		for _, v := range cache.views[dbName] {
			ids = append(ids, "view:"+connID+":"+dbName+":"+v.Name)
		}
		return ids
	case "cluster_node", "tbl", "view":
		return nil
	}
	return nil
}

func (mw *MainWindow) treeIsBranch(id widget.TreeNodeID) bool {
	kind, _ := parseNodeID(id)
	switch kind {
	case "root", "folder", "conn", "clusters", "db":
		return true
	}
	return false
}

func (mw *MainWindow) treeCreateNodeWidget(branch bool) fyne.CanvasObject {
	return newTreeNodeWidget(
		func(id widget.TreeNodeID, pos fyne.Position) {
			mw.lastSelectedNode = id
			mw.onTreeRightClick(id, pos)
		},
		func(id widget.TreeNodeID) {
			mw.lastSelectedNode = id
			mw.applySidebarSelection(id)
			if mw.treeIsBranch(id) && id != "root" {
				mw.sidebar.ToggleBranch(id)
			}
		},
		func(id widget.TreeNodeID) {
			mw.lastSelectedNode = id
			mw.onTableDoubleClick(id)
		},
		func(source widget.TreeNodeID, pos fyne.Position) {
			mw.onTreeDragDrop(source, pos)
		},
		func(source widget.TreeNodeID, pos fyne.Position) {
			kind, parts := parseNodeID(source)
			if kind != "folder" || len(parts) == 0 {
				mw.syncDropIndicator("", pos)
				return
			}
			mw.syncDropIndicator(parts[0], pos)
		},
	)
}

func (mw *MainWindow) treeUpdateNode(id widget.TreeNodeID, branch bool, o fyne.CanvasObject) {
	node := o.(*treeNodeWidget)
	node.SetNodeID(id, branch)
	node.SetSelected(id == mw.lastSelectedNode)
	mw.registerNodeWidget(node)
	mw.renderNodeText(id, node)
}

func (mw *MainWindow) renderNodeText(id widget.TreeNodeID, node *treeNodeWidget) {
	kind, parts := parseNodeID(id)
	// 只有连接节点显示状态圆点，其余节点默认隐藏。
	node.SetStatusDot(nil)

	switch kind {
	case "root":
		node.SetText("所有连接")
	case "folder":
		for _, f := range mw.folders {
			if f.ID == parts[0] {
				count := 0
				for _, c := range mw.connections {
					if c.FolderID == f.ID {
						count++
					}
				}
				if count > 0 {
					node.SetText("📁 " + f.Name + " (" + strconv.Itoa(count) + ")")
				} else {
					node.SetText("📁 " + f.Name)
				}
				return
			}
		}
		node.SetText("📁 " + parts[0])
	case "conn":
		for _, c := range mw.connections {
			if c.ID == parts[0] {
				var dot color.Color
				switch mw.connState(c.ID) {
				case connStateConnected:
					dot = connColorConnected
				case connStateConnecting:
					dot = connColorConnecting
				case connStateFailed:
					dot = connColorFailed
				default:
					dot = connColorUnknown
				}
				node.SetStatusDot(dot)
				node.SetText(c.Name + " (" + c.Host + ")")
				return
			}
		}
		node.SetStatusDot(connColorUnknown)
		node.SetText(parts[0])
	case "clusters":
		node.SetText("🗄 集群节点")
	case "db":
		node.SetText("📦 " + parts[1])
	case "tbl":
		node.SetText("📋 " + parts[2])
	case "view":
		node.SetText("👁 " + parts[2])
	case "cluster_node":
		node.SetText("🖥 " + parts[2])
	default:
		node.SetText(string(id))
	}
}

func (mw *MainWindow) setConnState(connID string, state int32) {
	mw.connStatesMu.Lock()
	if mw.connStates == nil {
		mw.connStates = make(map[string]int32)
	}
	mw.connStates[connID] = state
	mw.connStatesMu.Unlock()
}

func (mw *MainWindow) connState(connID string) int32 {
	mw.connStatesMu.Lock()
	defer mw.connStatesMu.Unlock()
	if mw.connStates == nil {
		return connStateUnknown
	}
	return mw.connStates[connID]
}

func (mw *MainWindow) isConnConnected(connID string) bool {
	return mw.connState(connID) == connStateConnected
}

func (mw *MainWindow) refreshConnNode(connID string) {
	id := "conn:" + connID
	for _, node := range mw.nodeWidgets {
		if node.NodeID() == id {
			mw.renderNodeText(id, node)
		}
	}
	if mw.sidebar != nil {
		mw.sidebar.RefreshItem(id)
	}
}

func (mw *MainWindow) refreshAllConnNodes() {
	mw.rebuildTreeUI()
}

func (mw *MainWindow) rebuildTreeUI() {
	if mw.sidebar == nil {
		return
	}
	openIDs := map[widget.TreeNodeID]bool{}
	for _, id := range mw.collectAllIDs() {
		if mw.sidebar.IsBranchOpen(id) {
			openIDs[id] = true
		}
	}

	newTree := widget.NewTree(
		mw.treeChildUIDs,
		mw.treeIsBranch,
		mw.treeCreateNodeWidget,
		mw.treeUpdateNode,
	)
	newTree.OnSelected = mw.onSidebarSelected
	newTree.OnBranchOpened = mw.onBranchOpened
	newTree.Root = ""
	mw.sidebar = newTree
	mw.nodeWidgets = nil
	mw.sidebarScroll.SetTree(newTree)

	// 恢复展开时 OpenBranch 会同步触发 OnBranchOpened，挂起回调避免重复加载
	newTree.OnBranchOpened = nil
	for id := range openIDs {
		newTree.OpenBranch(id)
	}
	newTree.OnBranchOpened = mw.onBranchOpened

	if mw.lastSelectedNode != "" {
		mw.applySidebarSelection(mw.lastSelectedNode)
	}
}

func (mw *MainWindow) onBranchOpened(id widget.TreeNodeID) {
	kind, parts := parseNodeID(id)
	if kind == "conn" {
		connID := parts[0]
		cache, ok := mw.dbCache[connID]
		if !ok {
			cache = &dbCacheEntry{
				tables: make(map[string][]clickhouse.TableInfo),
				views:  make(map[string][]clickhouse.TableInfo),
			}
			mw.dbCache[connID] = cache
		}
		if cache.loaded || cache.loading {
			return
		}
		cache.loading = true
		go mw.loadConnectionMeta(connID)
	}
}

func (mw *MainWindow) loadConnectionMeta(connID string) {
	cache := mw.dbCache[connID]
	if cache == nil {
		cache = &dbCacheEntry{
			tables: make(map[string][]clickhouse.TableInfo),
			views:  make(map[string][]clickhouse.TableInfo),
		}
		mw.dbCache[connID] = cache
	}
	cache.loading = true
	dbs, err := Backend().GetDatabases(connID)
	if err != nil {
		cache.loading = false
		mw.setConnState(connID, connStateFailed)
		fyne.Do(func() {
			mw.status.SetText(fmt.Sprintf("加载数据库失败: %v", err))
			mw.refreshConnNode(connID)
		})
		return
	}

	// 拿到数据库列表即视为连接成功，立即置绿并让数据库子节点出现，
	// 表/视图/集群元数据改为后台加载，避免阻塞连接状态的反馈。
	cache.databases = dbs
	cache.loaded = true
	mw.setConnState(connID, connStateConnected)
	fyne.Do(func() {
		mw.refreshConnNode(connID)
		mw.status.SetText(fmt.Sprintf("已连接，加载 %d 个数据库", len(dbs)))
		mw.sidebar.Refresh()
	})

	clusters, _ := Backend().GetClusters(connID)
	tables := make(map[string][]clickhouse.TableInfo)
	views := make(map[string][]clickhouse.TableInfo)
	for _, db := range dbs {
		t, _ := Backend().GetTables(connID, db)
		tables[db] = t
		v, _ := Backend().GetViews(connID, db)
		views[db] = v
	}

	fyne.Do(func() {
		c := mw.dbCache[connID]
		if c == nil {
			return
		}
		c.clusters = clusters
		c.tables = tables
		c.views = views
		c.loading = false
		mw.sidebar.Refresh()
	})
}

func (mw *MainWindow) rebuildAppTabs() {
	if len(mw.tabItems) == 0 {
		if len(mw.tabs) == 0 {
			mw.tabs = append(mw.tabs, NewQueryTab(""))
		}
		mw.activeIdx = 0
	}
	var items []*container.TabItem
	for _, t := range mw.tabs {
		title := t.Title
		if t.Executing {
			title = "... " + title
		}
		ti := &tabItemData{
			TabItem: container.NewTabItem(title, container.NewVBox()),
			tab:     t,
		}
		mw.tabItems = append(mw.tabItems, ti)
		items = append(items, ti.TabItem)
	}
	mw.appTabs = container.NewAppTabs(items...)
	mw.appTabs.OnSelected = func(sel *container.TabItem) {
		for i, ti := range mw.tabItems {
			if ti.TabItem == sel {
				mw.onTabSelected(i)
				return
			}
		}
	}
}

func (mw *MainWindow) refreshAppTabs() {
	var items []*container.TabItem
	for _, ti := range mw.tabItems {
		title := ti.tab.Title
		if ti.tab.Executing {
			title = "... " + title
		}
		ti.TabItem.Text = title
		items = append(items, ti.TabItem)
	}
	mw.appTabs.SetItems(items)
}

func (mw *MainWindow) layout() fyne.CanvasObject {
	runBtn := widget.NewButton("▶ 执行", mw.onRunQuery)
	runBtn.Importance = widget.HighImportance
	stopBtn := widget.NewButton("■ 停止", mw.onStopQuery)

	connNames := mw.connSelectNames()
	connSelect := widget.NewSelect(connNames, func(s string) {
		mw.onSelectConnByName(s)
	})
	connSelect.PlaceHolder = "选择连接..."
	if mw.activeConnID != "" {
		for i, c := range mw.connections {
			if c.ID == mw.activeConnID && i < len(connNames) {
				connSelect.Selected = connNames[i]
				break
			}
		}
	}

	connSelectBox := container.NewGridWrap(fyne.NewSize(160, connSelect.MinSize().Height), connSelect)

	toolbar := container.NewVBox(
		container.NewHBox(
			runBtn, stopBtn,
			layout.NewSpacer(),
			widget.NewLabelWithStyle("Meteor CH Workbench", fyne.TextAlignTrailing, fyne.TextStyle{Bold: true}),
		),
		container.NewHBox(
			widget.NewButton("// 注释", mw.onToggleComment),
			widget.NewButton("🗑 清空", mw.onClearEditor),
			widget.NewButton("⟳ 格式化", mw.onFormatSQL),
			layout.NewSpacer(),
			widget.NewLabel("连接:"), connSelectBox,
			widget.NewButton("+ 新连接", mw.onNewConnection),
			widget.NewButton("+ 新标签", mw.onNewTab),
		),
	)

	editorBox := container.NewBorder(
		nil, nil, nil, nil,
		mw.editor.EditorObject(),
	)

	mw.exporter = NewResultExporter(mw.window)
	exportBtn := widget.NewButton("导出结果", func() {
		if mw.resultTable.Result() != nil {
			mw.exporter.Export(mw.resultTable.Result())
		}
	})

	pageSizeSelect := widget.NewSelect([]string{"50", "100", "200", "500"}, func(s string) {
		fmt.Sscanf(s, "%d", &mw.pageSize)
		mw.pageOffset = 0
	})
	pageSizeSelect.Selected = "100"

	prevBtn := widget.NewButton("上一页", func() {
		if mw.pageOffset >= mw.pageSize {
			mw.pageOffset -= mw.pageSize
			mw.onRunQuery()
		}
	})
	nextBtn := widget.NewButton("下一页", func() {
		mw.pageOffset += mw.pageSize
		mw.onRunQuery()
	})

	paging := container.NewHBox(
		widget.NewLabel("每页:"), pageSizeSelect,
		prevBtn, nextBtn,
	)

	explainBtn := widget.NewButton("EXPLAIN", func() {
		mw.onExplain()
	})

	refreshMenu := fyne.NewMenu("定时刷新",
		fyne.NewMenuItem("每 5 秒", func() { mw.onToggleAutoRefresh(5) }),
		fyne.NewMenuItem("每 10 秒", func() { mw.onToggleAutoRefresh(10) }),
		fyne.NewMenuItem("每 30 秒", func() { mw.onToggleAutoRefresh(30) }),
		fyne.NewMenuItem("停止", func() { mw.onToggleAutoRefresh(0) }),
	)
	refreshBtn := widget.NewButtonWithIcon("定时刷新", nil, func() {})
	refreshBtn.OnTapped = func() {
		widget.ShowPopUpMenuAtPosition(refreshMenu, mw.window.Canvas(), fyne.CurrentApp().Driver().AbsolutePositionForObject(refreshBtn))
	}

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("🔍 搜索结果...")
	searchEntry.OnChanged = func(text string) {
		mw.resultTable.SetSearch(text)
		mw.updateStatus()
	}
	searchEntry.Validator = nil

	clearSearchBtn := widget.NewButton("✕", func() {
		searchEntry.SetText("")
		mw.resultTable.SetSearch("")
		mw.updateStatus()
	})
	searchBox := container.NewGridWrap(fyne.NewSize(200, searchEntry.MinSize().Height), searchEntry)

	resultHeader := container.NewVBox(
		container.NewHBox(
			widget.NewLabel("查询结果"),
			layout.NewSpacer(),
			widget.NewLabel("搜索:"), searchBox, clearSearchBtn,
			layout.NewSpacer(),
			mw.status,
		),
		container.NewHBox(
			paging,
			layout.NewSpacer(),
			explainBtn,
			refreshBtn,
			exportBtn,
		),
	)
	resultBox := container.NewBorder(
		resultHeader, nil, nil, nil,
		mw.resultTable.Widget(),
	)

	mainSplit := container.NewVSplit(editorBox, resultBox)
	mainSplit.Offset = 0.55

	topArea := container.NewBorder(toolbar, nil, nil, nil, mw.appTabs)
	center := container.NewBorder(topArea, nil, nil, nil, mainSplit)

	mw.sidePanels = NewSidePanels(mw.window, mw.editor, mw)
	mw.sidebarLayout = &fixedWidthLayout{width: 220}
	mw.sidebarBox = container.New(mw.sidebarLayout, mw.sidePanels.Content())
	split := container.NewBorder(nil, nil, mw.sidebarBox, nil, center)

	mw.mainSplit = mainSplit
	return split
}

type fixedWidthLayout struct {
	width float32
}

func (l *fixedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	min := fyne.NewSize(l.width, 0)
	for _, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		ms := o.MinSize()
		if ms.Height > min.Height {
			min.Height = ms.Height
		}
	}
	if min.Height < 300 {
		min.Height = 300
	}
	return min
}

func (l *fixedWidthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		o.Resize(fyne.NewSize(l.width, size.Height))
		o.Move(fyne.NewPos(0, 0))
	}
}

func (mw *MainWindow) ApplyAdaptiveLayout() {
	canvasSize := mw.window.Canvas().Size()
	if canvasSize.Width <= 0 || canvasSize.Height <= 0 {
		return
	}

	sidebarWidth := canvasSize.Width * 0.18
	if sidebarWidth < 180 {
		sidebarWidth = 180
	}
	if sidebarWidth > 360 {
		sidebarWidth = 360
	}
	if mw.sidebarLayout != nil && mw.sidebarLayout.width != sidebarWidth {
		mw.sidebarLayout.width = sidebarWidth
		if mw.sidebarBox != nil {
			mw.sidebarBox.Refresh()
		}
	}

	if mw.mainSplit != nil {
		var splitOffset float64
		switch {
		case canvasSize.Height < 560:
			splitOffset = 0.42
		case canvasSize.Height < 720:
			splitOffset = 0.48
		case canvasSize.Height < 900:
			splitOffset = 0.55
		default:
			splitOffset = 0.60
		}
		if mw.mainSplit.Offset != splitOffset {
			mw.mainSplit.Offset = splitOffset
			mw.mainSplit.Refresh()
		}
	}
}

func (mw *MainWindow) refreshSidebar() {
	data, err := Backend().GetAll()
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.connections = data.Connections
	mw.folders = data.Folders

	openIDs := map[widget.TreeNodeID]bool{}
	if mw.sidebar != nil {
		for _, id := range mw.collectAllIDs() {
			if mw.sidebar.IsBranchOpen(id) {
				openIDs[id] = true
			}
		}
	}

	newTree := widget.NewTree(
		mw.treeChildUIDs,
		mw.treeIsBranch,
		mw.treeCreateNodeWidget,
		mw.treeUpdateNode,
	)
	newTree.OnSelected = mw.onSidebarSelected
	newTree.OnBranchOpened = mw.onBranchOpened
	newTree.Root = ""
	mw.sidebar = newTree
	mw.nodeWidgets = nil
	mw.sidebarScroll.SetTree(newTree)

	// 恢复展开时 OpenBranch 会同步触发 OnBranchOpened，挂起回调避免重复加载
	newTree.OnBranchOpened = nil
	for id := range openIDs {
		newTree.OpenBranch(id)
	}
	newTree.OnBranchOpened = mw.onBranchOpened

	selected := mw.lastSelectedNode
	for _, node := range mw.nodeWidgets {
		node.SetSelected(node.NodeID() == selected)
	}
}

func (mw *MainWindow) onRefreshSidebar() {
	expandedConns := []string{}
	if mw.sidebar != nil {
		for _, c := range mw.connections {
			if mw.sidebar.IsBranchOpen("conn:" + c.ID) {
				expandedConns = append(expandedConns, c.ID)
			}
		}
	}
	mw.dbCache = make(map[string]*dbCacheEntry)
	mw.refreshSidebar()
	for _, connID := range expandedConns {
		mw.dbCache[connID] = &dbCacheEntry{
			tables: make(map[string][]clickhouse.TableInfo),
			views:  make(map[string][]clickhouse.TableInfo),
		}
		go mw.loadConnectionMeta(connID)
	}
	mw.status.SetText("侧边栏已刷新")
}

func (mw *MainWindow) collectAllIDs() []widget.TreeNodeID {
	var ids []widget.TreeNodeID
	for _, f := range mw.folders {
		ids = append(ids, "folder:"+f.ID)
	}
	for _, c := range mw.connections {
		ids = append(ids, "conn:"+c.ID)
	}
	return ids
}

func (mw *MainWindow) onSidebarSelected(id widget.TreeNodeID) {
	mw.lastSelectedNode = id
	kind, parts := parseNodeID(id)

	switch kind {
	case "conn":
		mw.activeConnID = parts[0]
		mw.status.SetText(fmt.Sprintf("已选择连接: %s", mw.connName(mw.activeConnID)))
		mw.sidebar.Refresh()
	case "tbl", "view":
		mw.activeConnID = parts[0]
		mw.status.SetText(fmt.Sprintf("已选择: %s.%s（双击执行 SELECT）", parts[1], parts[2]))
	case "db":
		mw.activeConnID = parts[0]
		mw.status.SetText(fmt.Sprintf("已选择数据库: %s", parts[1]))
	}
}

// onTableDoubleClick 双击表/视图节点：直接填充 SELECT 并执行，结果展示在下方结果区。
func (mw *MainWindow) onTableDoubleClick(id widget.TreeNodeID) {
	kind, parts := parseNodeID(id)
	if kind != "tbl" && kind != "view" {
		return
	}
	if len(parts) < 3 {
		return
	}
	connID := parts[0]
	dbName := parts[1]
	objName := parts[2]
	mw.activeConnID = connID
	fullName := fmt.Sprintf("`%s`.`%s`", dbName, objName)
	sqlText := fmt.Sprintf("SELECT * FROM %s LIMIT 100", fullName)
	mw.editor.SetText(sqlText)
	mw.status.SetText(fmt.Sprintf("正在查询: %s", sqlText))
	mw.onRunQuery()
}

func (mw *MainWindow) updateStatus() {
	if mw.resultTable == nil {
		return
	}
	res := mw.resultTable.Result()
	if res == nil {
		mw.status.SetText("就绪")
		return
	}
	total := mw.resultTable.FilteredRowCount()
	actualTotal := len(res.Rows)
	if mw.resultTable.SearchText() != "" {
		mw.status.SetText(fmt.Sprintf("共 %d 行（搜索匹配 %d 行）", actualTotal, total))
	} else {
		mw.status.SetText(fmt.Sprintf("共 %d 行", total))
	}
}

func (mw *MainWindow) onTreeRightClick(id widget.TreeNodeID, pos fyne.Position) {
	kind, parts := parseNodeID(id)

	makeMenu := func() *fyne.Menu {
		switch kind {
		case "root":
			return fyne.NewMenu("",
				fyne.NewMenuItem("➕ 新建连接", func() { mw.connDialog.showNew() }),
				fyne.NewMenuItem("📁 新建分组", func() { mw.connDialog.showNewFolder() }),
				fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem("⟳ 刷新", func() { mw.onRefreshSidebar() }),
			)
		case "conn":
			connID := parts[0]
			parentFolderID := mw.parentFolderOfConn(connID)
			list := mw.siblingConnIDs(parentFolderID)
			idx := indexOf(list, connID)
			var moveUp, moveDown *fyne.MenuItem
			if idx > 0 {
				moveUp = fyne.NewMenuItem("上移 ↑", func() { mw.moveConn(connID, -1) })
			}
			if idx >= 0 && idx < len(list)-1 {
				moveDown = fyne.NewMenuItem("下移 ↓", func() { mw.moveConn(connID, 1) })
			}
			var connToggleItem *fyne.MenuItem
			if mw.isConnConnected(connID) {
				connToggleItem = fyne.NewMenuItem("🔌 断开连接", func() { mw.onDisconnectConn(connID) })
			} else {
				connToggleItem = fyne.NewMenuItem("⚡ 连接", func() { mw.onConnectConn(connID) })
			}
			items := []*fyne.MenuItem{
				connToggleItem,
				fyne.NewMenuItem("🔄 重连", func() { mw.onReconnectConn(connID) }),
				fyne.NewMenuItem("测试连接", func() { mw.onTestConn(connID) }),
				fyne.NewMenuItem("编辑连接", func() { mw.connDialog.showEdit(connID) }),
				fyne.NewMenuItem("删除连接", func() { mw.connDialog.showDelete(connID) }),
			}
			moveToItems := []*fyne.MenuItem{}
			if parentFolderID != "" {
				moveToItems = append(moveToItems, fyne.NewMenuItem("移到根级", func() {
					mw.moveConnToFolder(connID, "")
				}))
			}
			for _, f := range mw.folders {
				if f.ID == parentFolderID {
					continue
				}
				fid := f.ID
				name := f.Name
				moveToItems = append(moveToItems, fyne.NewMenuItem("移动到 "+name, func() {
					mw.moveConnToFolder(connID, fid)
				}))
			}
			if len(moveToItems) > 0 {
				items = append(items, fyne.NewMenuItem("📂 移动到分组", nil))
				items[len(items)-1].ChildMenu = fyne.NewMenu("", moveToItems...)
			}
			if moveUp != nil || moveDown != nil {
				items = append(items, fyne.NewMenuItemSeparator())
				if moveUp != nil {
					items = append(items, moveUp)
				}
				if moveDown != nil {
					items = append(items, moveDown)
				}
			}
			items = append(items, fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem("⟳ 刷新", func() { mw.onRefreshSidebar() }))
			return fyne.NewMenu("", items...)
		case "folder":
			folderID := parts[0]
			var folderIDs []string
			for _, f := range mw.folders {
				folderIDs = append(folderIDs, f.ID)
			}
			idx := indexOf(folderIDs, folderID)
			var moveUp, moveDown *fyne.MenuItem
			if idx > 0 {
				moveUp = fyne.NewMenuItem("上移 ↑", func() { mw.moveFolder(folderID, -1) })
			}
			if idx >= 0 && idx < len(folderIDs)-1 {
				moveDown = fyne.NewMenuItem("下移 ↓", func() { mw.moveFolder(folderID, 1) })
			}
			items := []*fyne.MenuItem{
				fyne.NewMenuItem("➕ 新建连接", func() { mw.connDialog.showNew() }),
				fyne.NewMenuItem("📁 新建分组", func() { mw.connDialog.showNewFolder() }),
				fyne.NewMenuItem("✏️ 重命名分组", func() { mw.connDialog.showEditFolder(folderID) }),
				fyne.NewMenuItem("🗑 删除分组", func() { mw.onDeleteFolder(folderID) }),
			}
			if moveUp != nil || moveDown != nil {
				items = append(items, fyne.NewMenuItemSeparator())
				if moveUp != nil {
					items = append(items, moveUp)
				}
				if moveDown != nil {
					items = append(items, moveDown)
				}
			}
			items = append(items, fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem("⟳ 刷新", func() { mw.onRefreshSidebar() }))
			return fyne.NewMenu("", items...)
		case "db":
			connID := parts[0]
			dbName := parts[1]
			return fyne.NewMenu("",
				fyne.NewMenuItem("USE 数据库", func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("USE `%s`", dbName))
					mw.status.SetText(fmt.Sprintf("USE `%s`", dbName))
				}),
				fyne.NewMenuItem("查看所有表", func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("SHOW TABLES FROM `%s`", dbName))
					mw.onRunQuery()
				}),
			)
		case "tbl":
			connID := parts[0]
			dbName := parts[1]
			tblName := parts[2]
			fullName := fmt.Sprintf("`%s`.`%s`", dbName, tblName)
			return fyne.NewMenu("",
				fyne.NewMenuItem("SELECT * LIMIT 100", func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("SELECT * FROM %s LIMIT 100", fullName))
				}),
				fyne.NewMenuItem("DESCRIBE TABLE", func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("DESCRIBE TABLE %s", fullName))
				}),
				fyne.NewMenuItem("SHOW CREATE TABLE", func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("SHOW CREATE TABLE %s", fullName))
				}),
				fyne.NewMenuItem("TRUNCATE TABLE ⚠️", func() {
					dlg := dialog.NewConfirm("确认危险操作",
						fmt.Sprintf("确定要清空表 %s 的全部数据吗？此操作不可恢复！", fullName),
						func(ok bool) {
							if !ok {
								return
							}
							mw.activeConnID = connID
							mw.editor.SetText(fmt.Sprintf("TRUNCATE TABLE %s", fullName))
							mw.onRunQuery()
						}, mw.window)
					dlg.SetDismissText("取消")
					dlg.Show()
				}),
				fyne.NewMenuItem("DROP TABLE ⚠️", func() {
					dlg := dialog.NewConfirm("确认危险操作",
						fmt.Sprintf("确定要删除表 %s 吗？此操作不可恢复！", fullName),
						func(ok bool) {
							if !ok {
								return
							}
							mw.activeConnID = connID
							mw.editor.SetText(fmt.Sprintf("DROP TABLE IF EXISTS %s", fullName))
							mw.onRunQuery()
						}, mw.window)
					dlg.SetDismissText("取消")
					dlg.Show()
				}),
			)
		case "view":
			connID := parts[0]
			dbName := parts[1]
			viewName := parts[2]
			fullName := fmt.Sprintf("`%s`.`%s`", dbName, viewName)
			return fyne.NewMenu("",
				fyne.NewMenuItem("SELECT * LIMIT 100", func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("SELECT * FROM %s LIMIT 100", fullName))
				}),
				fyne.NewMenuItem("DESCRIBE VIEW", func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("DESCRIBE TABLE %s", fullName))
				}),
				fyne.NewMenuItem("SHOW CREATE VIEW", func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("SHOW CREATE TABLE %s", fullName))
				}),
			)
		default:
			return nil
		}
	}

	menu := makeMenu()
	if menu != nil {
		widget.ShowPopUpMenuAtPosition(menu, mw.window.Canvas(), pos)
	}
}

func (mw *MainWindow) onTestConn(connID string) {
	conn, err := Backend().GetConnection(connID)
	if err != nil || conn == nil {
		dialog.ShowError(fmt.Errorf("无法获取连接配置: %w", err), mw.window)
		mw.setConnState(connID, connStateFailed)
		mw.sidebar.Refresh()
		return
	}
	err = Backend().TestConnection(*conn)
	if err != nil {
		mw.setConnState(connID, connStateFailed)
		dialog.ShowError(fmt.Errorf("连接失败: %w", err), mw.window)
	} else {
		mw.setConnState(connID, connStateConnected)
		dialog.ShowInformation("测试连接", fmt.Sprintf("连接成功！\n连接: %s", mw.connName(connID)), mw.window)
	}
	mw.refreshConnNode(connID)
}

func (mw *MainWindow) onConnectConn(connID string) {
	mw.connectConn(connID, "连接", false)
}

func (mw *MainWindow) onReconnectConn(connID string) {
	Backend().Disconnect(connID)
	delete(mw.dbCache, connID)
	mw.connectConn(connID, "重连", true)
}

func (mw *MainWindow) connectConn(connID, verb string, forceReload bool) {
	if cache, ok := mw.dbCache[connID]; ok {
		cache.loaded = false
		cache.loading = false
	}
	mw.setConnState(connID, connStateConnecting)
	mw.refreshConnNode(connID)
	mw.status.SetText(fmt.Sprintf("正在%s: %s", verb, mw.connName(connID)))
	if mw.sidebar == nil {
		return
	}
	nodeID := "conn:" + connID
	if forceReload {
		// 分支已展开时 OpenBranch 不会再次触发 OnBranchOpened，需先收起再展开
		mw.sidebar.CloseBranch(nodeID)
	}
	mw.sidebar.OpenBranch(nodeID)
}

func (mw *MainWindow) onDisconnectConn(connID string) {
	Backend().Disconnect(connID)
	delete(mw.dbCache, connID)
	mw.setConnState(connID, connStateUnknown)
	if mw.activeConnID == connID {
		mw.activeConnID = ""
	}
	mw.refreshSidebar()
	if mw.sidebar != nil {
		mw.sidebar.CloseBranch("conn:" + connID)
	}
	mw.status.SetText(fmt.Sprintf("已断开连接: %s", mw.connName(connID)))
}

func (mw *MainWindow) onTestActiveConn() {
	if mw.activeConnID == "" {
		dialog.ShowInformation("测试连接", "请先选择一个连接", mw.window)
		return
	}
	mw.onTestConn(mw.activeConnID)
}

func (mw *MainWindow) onDeleteFolder(folderID string) {
	dlg := dialog.NewConfirm("删除分组", "确定要删除此分组吗？分组内的连接不会被删除。", func(ok bool) {
		if !ok {
			return
		}
		err := Backend().DeleteFolder(folderID)
		if err != nil {
			dialog.ShowError(err, mw.window)
			return
		}
		mw.refreshSidebar()
	}, mw.window)
	dlg.SetDismissText("取消")
	dlg.Show()
}

func (mw *MainWindow) connName(id string) string {
	for _, c := range mw.connections {
		if c.ID == id {
			return c.Name
		}
	}
	return id
}

func (mw *MainWindow) onRunQuery() {
	if mw.activeConnID == "" {
		dialog.ShowInformation("提示", "请先在左侧选择一个连接", mw.window)
		return
	}
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	if tab.Executing {
		return
	}

	sql := mw.editor.Text
	if sql == "" {
		return
	}

	tab.SQL = sql
	tab.QueryID = fmt.Sprintf("q-%d", time.Now().UnixNano())
	tab.Executing = true
	mw.refreshAppTabs()
	mw.status.SetText("执行中...")
	mw.resultTable.Clear()
	go mw.runQueryInTab(tab)
}

func (mw *MainWindow) runQueryInTab(tab *QueryTab) {
	sql := tab.SQL
	if looksLikeSelect(sql) {
		sql = appendLimitOffset(sql, mw.pageSize, mw.pageOffset)
	}
	res, err := Backend().Query(mw.activeConnID, sql, tab.QueryID)
	fyne.Do(func() {
		tab.Executing = false
		mw.refreshAppTabs()
		if err != nil {
			dialog.ShowError(err, mw.window)
			mw.status.SetText("执行失败")
			return
		}
		tab.Result = res
		if res.Error != "" {
			mw.status.SetText(fmt.Sprintf("错误: %s", res.Error))
		} else {
			mw.status.SetText(fmt.Sprintf("耗时 %.1fms  行数 %d", res.ElapsedMs, len(res.Rows)))
			mw.resultTable.SetResult(res)
		}
		mw.saveTabs()
	})
}

func (mw *MainWindow) onStopQuery() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	if tab.QueryID == "" {
		return
	}
	if Backend().CancelQuery(tab.QueryID) {
		mw.status.SetText("正在取消...")
	}
}

func (mw *MainWindow) onExplain() {
	sql := strings.TrimSpace(mw.editor.Text)
	if sql == "" {
		dialog.ShowInformation("提示", "请先输入 SQL", mw.window)
		return
	}
	upper := strings.ToUpper(sql)
	if strings.HasPrefix(upper, "EXPLAIN") {
		sql = strings.TrimSpace(sql[len("EXPLAIN"):])
	}
	explainSQL := "EXPLAIN " + sql

	tab := mw.tabs[mw.activeIdx]
	if tab.Executing {
		return
	}
	tab.SQL = explainSQL
	tab.QueryID = fmt.Sprintf("q-%d", time.Now().UnixNano())
	tab.Executing = true
	mw.refreshAppTabs()
	mw.status.SetText("EXPLAIN 执行中...")
	mw.resultTable.Clear()
	go mw.runQueryInTab(tab)
}

func (mw *MainWindow) onToggleAutoRefresh(intervalSec int) {
	if mw.autoRefresh != nil {
		mw.refreshStop <- struct{}{}
		mw.autoRefresh.Stop()
		mw.autoRefresh = nil
		mw.status.SetText("定时刷新已停止")
		return
	}
	if intervalSec <= 0 {
		return
	}
	mw.refreshStop = make(chan struct{})
	mw.autoRefresh = time.NewTicker(time.Duration(intervalSec) * time.Second)
	mw.status.SetText(fmt.Sprintf("定时刷新已启用（每 %d 秒）", intervalSec))
	go func() {
		for {
			select {
			case <-mw.refreshStop:
				return
			case <-mw.autoRefresh.C:
				fyne.Do(func() { mw.onRunQuery() })
			}
		}
	}()
}

func (mw *MainWindow) onCellEdit(col, row int) {
	res := mw.resultTable.Result()
	if res == nil || row < 0 || row >= len(res.Rows) || col < 0 || col >= len(res.Columns) {
		return
	}
	tableEntry := widget.NewEntry()
	tableEntry.SetText(mw.guessTargetTable())

	var oldVal string
	if row < len(res.Rows) && col < len(res.Rows[row]) {
		oldVal = fmt.Sprintf("%v", res.Rows[row][col])
	}
	valEntry := widget.NewEntry()
	valEntry.SetText(oldVal)

	typeEntry := widget.NewSelect([]string{"String", "Number", "DateTime"}, func(_ string) {})
	typeEntry.Selected = "String"

	colLabel := res.Columns[col].Name

	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("修改 %s", colLabel)),
		widget.NewForm(
			&widget.FormItem{Text: "目标表", Widget: tableEntry},
			&widget.FormItem{Text: "新值", Widget: valEntry},
			&widget.FormItem{Text: "值类型", Widget: typeEntry},
		),
	)

	dlg := dialog.NewCustom("生成 ALTER UPDATE", "生成 SQL", content, mw.window)
	dlg.Resize(fyne.NewSize(420, 240))
	dlg.SetOnClosed(func() {
		if tableEntry.Text == "" {
			return
		}
		newVal := valEntry.Text
		switch typeEntry.Selected {
		case "Number":
			mw.editor.SetText(fmt.Sprintf(
				"ALTER TABLE %s UPDATE %s = %v WHERE %s = %s",
				tableEntry.Text, colLabel, newVal, colLabel, oldVal,
			))
		case "DateTime":
			mw.editor.SetText(fmt.Sprintf(
				"ALTER TABLE %s UPDATE %s = toDateTime('%s') WHERE %s = '%s'",
				tableEntry.Text, colLabel, newVal, colLabel, oldVal,
			))
		default:
			mw.editor.SetText(fmt.Sprintf(
				"ALTER TABLE %s UPDATE %s = '%s' WHERE %s = '%s'",
				tableEntry.Text, colLabel, newVal, colLabel, oldVal,
			))
		}
	})
	dlg.Show()
}

func (mw *MainWindow) onResultTableRightClick(col, row int, pos fyne.Position) {
	res := mw.resultTable.Result()
	if res == nil {
		return
	}
	if row < 0 || row >= len(res.Rows) || col < 0 || col >= len(res.Columns) {
		return
	}

	cellVal := cellToString(res.Rows[row][col])
	rowTSV := rowToTSV(res.Rows[row])
	tableName := mw.guessTargetTable()
	insertSQL := buildInsertSQL(res.Columns, res.Rows[row], tableName)

	clipboard := mw.window.Clipboard()

	menu := fyne.NewMenu("",
		fyne.NewMenuItem("复制单元格", func() {
			clipboard.SetContent(cellVal)
		}),
		fyne.NewMenuItem("复制为 SQL 字面量", func() {
			clipboard.SetContent(sqlLiteral(res.Rows[row][col]))
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("复制整行 (TSV)", func() {
			clipboard.SetContent(rowTSV)
		}),
		fyne.NewMenuItem("复制整行 (INSERT)", func() {
			clipboard.SetContent(insertSQL)
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(fmt.Sprintf("在编辑器生成 UPDATE（%s）", res.Columns[col].Name), func() {
			colLabel := res.Columns[col].Name
			oldLiteral := sqlLiteral(res.Rows[row][col])
			var whereParts []string
			for ci, cv := range res.Rows[row] {
				colName := res.Columns[ci].Name
				whereParts = append(whereParts, fmt.Sprintf("`%s` = %s", colName, sqlLiteral(cv)))
			}
			sql := fmt.Sprintf("ALTER TABLE `%s` UPDATE `%s` = <新值> WHERE %s", tableName, colLabel, strings.Join(whereParts, " AND "))
			_ = oldLiteral
			mw.editor.SetText(sql)
		}),
	)

	widget.ShowPopUpMenuAtPosition(menu, mw.window.Canvas(), pos)
}

func (mw *MainWindow) guessTargetTable() string {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return ""
	}
	sql := strings.ToUpper(strings.TrimSpace(mw.tabs[mw.activeIdx].SQL))
	idx := strings.Index(sql, "FROM ")
	if idx < 0 {
		idx = strings.Index(sql, "JOIN ")
	}
	if idx < 0 {
		return ""
	}
	rest := mw.tabs[mw.activeIdx].SQL[idx+5:]
	rest = strings.TrimSpace(rest)
	end := len(rest)
	for i, c := range rest {
		if c == ' ' || c == '\n' || c == '\r' || c == ';' {
			end = i
			break
		}
	}
	if end == 0 {
		return ""
	}
	return rest[:end]
}

func (mw *MainWindow) onNewTab() {
	newTab := NewQueryTab("")
	mw.tabs = append(mw.tabs, newTab)
	ti := &tabItemData{
		TabItem: container.NewTabItem(newTab.Title, container.NewVBox()),
		tab:     newTab,
	}
	mw.tabItems = append(mw.tabItems, ti)
	mw.refreshAppTabs()
	mw.appTabs.SelectIndex(len(mw.tabs) - 1)
}

func (mw *MainWindow) onTabSelected(idx int) {
	if idx == mw.activeIdx {
		return
	}
	if mw.activeIdx >= 0 && mw.activeIdx < len(mw.tabs) {
		mw.tabs[mw.activeIdx].SQL = mw.editor.Text
	}
	mw.activeIdx = idx
	mw.restoreActiveTab()
	mw.saveTabs()
}

func (mw *MainWindow) restoreActiveTab() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	mw.editor.SetText(tab.SQL)
	if tab.Result != nil {
		mw.resultTable.SetResult(tab.Result)
		mw.status.SetText(fmt.Sprintf("耗时 %.1fms  行数 %d", tab.Result.ElapsedMs, len(tab.Result.Rows)))
	} else {
		mw.resultTable.Clear()
		mw.status.SetText("就绪")
	}
}

func (mw *MainWindow) loadTabs() {
	tf, err := Backend().GetTabs()
	if err != nil || len(tf.Tabs) == 0 {
		mw.tabs = []*QueryTab{NewQueryTab("-- Ctrl+Enter 执行查询\nSELECT 1")}
		mw.activeIdx = 0
		return
	}
	mw.tabs, mw.activeIdx = tabsFromConfig(tf)
	if mw.activeIdx >= len(mw.tabs) {
		mw.activeIdx = 0
	}
}

func (mw *MainWindow) saveTabs() {
	if mw.activeIdx >= 0 && mw.activeIdx < len(mw.tabs) {
		mw.tabs[mw.activeIdx].SQL = mw.editor.Text
	}
	tf := tabsToConfig(mw.tabs, mw.activeIdx)
	_ = Backend().SaveTabs(tf)
}

func (mw *MainWindow) onNewConnection() {
	mw.connDialog.showNew()
}

func (mw *MainWindow) onEditConnection(connID string) {
	mw.connDialog.showEdit(connID)
}

func (mw *MainWindow) connSelectNames() []string {
	names := make([]string, 0, len(mw.connections))
	for _, c := range mw.connections {
		if c.Name != "" {
			names = append(names, c.Name)
		} else {
			names = append(names, c.Host)
		}
	}
	return names
}

func (mw *MainWindow) onSelectConnByName(name string) {
	for _, c := range mw.connections {
		if c.Name == name || (c.Name == "" && c.Host == name) {
			mw.activeConnID = c.ID
			mw.updateStatus()
			mw.refreshSidebar()
			if mw.dbCache[c.ID] == nil || !mw.dbCache[c.ID].loaded {
				mw.loadConnectionMeta(c.ID)
			}
			return
		}
	}
}

func (mw *MainWindow) onToggleComment() {
	text := mw.editor.Text
	cursor := mw.editor.CursorRow
	if cursor < 0 || cursor >= len(text) {
		return
	}
	lines := strings.Split(text, "\n")
	if cursor >= len(lines) {
		return
	}
	line := lines[cursor]
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "--") {
		lines[cursor] = strings.Replace(line, "-- ", "", 1)
		lines[cursor] = strings.Replace(lines[cursor], "--", "", 1)
	} else {
		if strings.HasPrefix(line, "\t") {
			lines[cursor] = strings.Replace(line, "\t", "\t-- ", 1)
		} else {
			lines[cursor] = "-- " + line
		}
	}
	mw.editor.SetText(strings.Join(lines, "\n"))
}

func (mw *MainWindow) onClearEditor() {
	if strings.TrimSpace(mw.editor.Text) == "" {
		return
	}
	confirm := dialog.NewConfirm("清空编辑器", "确定要清空当前 SQL 吗？", func(ok bool) {
		if ok {
			mw.editor.SetText("")
		}
	}, mw.window)
	confirm.SetConfirmText("清空")
	confirm.SetDismissText("取消")
	confirm.Show()
}

var sqlKeywords = []string{
	"SELECT", "FROM", "WHERE", "AND", "OR", "NOT", "IN", "IS", "NULL", "LIKE", "BETWEEN",
	"INSERT", "INTO", "VALUES", "UPDATE", "SET", "DELETE", "CREATE", "TABLE", "DROP",
	"ALTER", "ADD", "COLUMN", "INDEX", "VIEW", "AS", "JOIN", "LEFT", "RIGHT", "INNER",
	"OUTER", "ON", "GROUP", "BY", "ORDER", "HAVING", "LIMIT", "OFFSET", "UNION",
	"ALL", "DISTINCT", "CASE", "WHEN", "THEN", "ELSE", "END", "EXISTS", "DESCRIBE",
	"SHOW", "USE", "DATABASE", "DATABASES", "TABLES", "CLUSTER", "CLUSTERS", "WITH",
	"EXPLAIN", "FORMAT", "JSON", "TSV", "CSV", "PREPARE", "EXECUTE", "KILL", "QUERY",
	"SYSTEM", "SELECT", "TRUNCATE", "PARTITION", "PRIMARY", "KEY", "FOREIGN",
	"REFERENCES", "CHECK", "DEFAULT", "AUTO_INCREMENT", "ENGINE", "TYPE",
	"TINYINT", "SMALLINT", "INT", "BIGINT", "FLOAT", "DOUBLE", "DECIMAL", "CHAR",
	"VARCHAR", "TEXT", "BLOB", "DATE", "DATETIME", "TIMESTAMP", "BOOLEAN",
}

func (mw *MainWindow) onFormatSQL() {
	text := mw.editor.Text
	if strings.TrimSpace(text) == "" {
		return
	}
	result := text
	for _, kw := range sqlKeywords {
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(kw) + `\b`)
		result = re.ReplaceAllString(result, kw)
	}
	mw.editor.SetText(result)
}

func indexOf(list []string, target string) int {
	for i, s := range list {
		if s == target {
			return i
		}
	}
	return -1
}

func (mw *MainWindow) parentFolderOfConn(connID string) string {
	for _, c := range mw.connections {
		if c.ID == connID {
			return c.FolderID
		}
	}
	return ""
}

func (mw *MainWindow) siblingConnIDs(folderID string) []string {
	var ids []string
	for _, c := range mw.connections {
		if c.FolderID == folderID {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

func (mw *MainWindow) moveConn(connID string, dir int) {
	parentFolderID := mw.parentFolderOfConn(connID)
	siblings := mw.siblingConnIDs(parentFolderID)
	idx := indexOf(siblings, connID)
	if idx < 0 {
		return
	}
	j := idx + dir
	if j < 0 || j >= len(siblings) {
		return
	}
	siblings[idx], siblings[j] = siblings[j], siblings[idx]

	var allIDs []string
	for _, c := range mw.connections {
		allIDs = append(allIDs, c.ID)
	}

	before := indexOf(allIDs, siblings[idx])
	after := indexOf(allIDs, siblings[j])
	allIDs[before], allIDs[after] = allIDs[after], allIDs[before]

	err := Backend().ReorderConnections(allIDs)
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.refreshSidebar()
}

func (mw *MainWindow) moveFolder(folderID string, dir int) {
	var ids []string
	for _, f := range mw.folders {
		ids = append(ids, f.ID)
	}
	idx := indexOf(ids, folderID)
	if idx < 0 {
		return
	}
	j := idx + dir
	if j < 0 || j >= len(ids) {
		return
	}
	ids[idx], ids[j] = ids[j], ids[idx]

	err := Backend().ReorderFolders(ids)
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.refreshSidebar()
}

func containsNodeWidget(list []*treeNodeWidget, w *treeNodeWidget) bool {
	for _, n := range list {
		if n == w {
			return true
		}
	}
	return false
}

func (mw *MainWindow) registerNodeWidget(node *treeNodeWidget) {
	if containsNodeWidget(mw.nodeWidgets, node) {
		return
	}
	mw.nodeWidgets = append(mw.nodeWidgets, node)
}

func (mw *MainWindow) applySidebarSelection(selected widget.TreeNodeID) {
	for _, node := range mw.nodeWidgets {
		node.SetSelected(node.NodeID() == selected)
	}
}

func (mw *MainWindow) moveConnToFolder(connID, folderID string) {
	if mw.parentFolderOfConn(connID) == folderID {
		return
	}
	conn, err := Backend().GetConnection(connID)
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	conn.FolderID = folderID
	if err := Backend().SaveConnection(*conn); err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.refreshSidebar()
}

func (mw *MainWindow) onTreeDragDrop(source widget.TreeNodeID, pos fyne.Position) {
	kind, parts := parseNodeID(source)
	if kind != "conn" && kind != "folder" {
		return
	}

	target, targetTopHalf := mw.nodeWidgetAtPosition(pos)
	mw.syncDropIndicator("", pos)
	if target == nil {
		return
	}
	tid := target.NodeID()
	if tid == source {
		return
	}
	if _, tp := parseNodeID(tid); tp == nil {
		return
	}

	switch kind {
	case "conn":
		connID := parts[0]
		newFolderID := ""
		tkind, tparts := parseNodeID(tid)
		switch tkind {
		case "folder":
			newFolderID = tparts[0]
		case "conn", "root":
			newFolderID = ""
		default:
			return
		}
		if mw.parentFolderOfConn(connID) == newFolderID {
			return
		}
		mw.moveConnToFolder(connID, newFolderID)
	case "folder":
		folderID := parts[0]
		beforeFolderID := mw.computeDropBeforeFolder(folderID, tid, targetTopHalf)
		if beforeFolderID == dropToTail {
			mw.moveFolderToEnd(folderID)
			return
		}
		if beforeFolderID == "" {
			return
		}
		mw.moveFolderBefore(folderID, beforeFolderID)
	}
}

const dropToTail = "\x00tail"

func (mw *MainWindow) moveFolderToEnd(folderID string) {
	ids := make([]string, 0, len(mw.folders))
	for _, f := range mw.folders {
		if f.ID == folderID {
			continue
		}
		ids = append(ids, f.ID)
	}
	ids = append(ids, folderID)
	if indexOf(ids, folderID) == mw.folderIndex(folderID) {
		return
	}
	if err := Backend().ReorderFolders(ids); err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.refreshSidebar()
}

func (mw *MainWindow) syncDropIndicator(dragFolderID string, pos fyne.Position) {
	for _, node := range mw.nodeWidgets {
		node.ClearDropIndicator()
	}
	if dragFolderID == "" {
		return
	}
	target, topHalf := mw.nodeWidgetAtPosition(pos)
	if target == nil {
		return
	}
	tid := target.NodeID()
	if _, tp := parseNodeID(tid); tp == nil {
		return
	}
	if before := mw.computeDropBeforeFolder(dragFolderID, tid, topHalf); before != "" {
		target.SetDropIndicator(topHalf)
	}
}

func (mw *MainWindow) computeDropBeforeFolder(dragFolderID string, targetID widget.TreeNodeID, topHalf bool) string {
	tkind, tparts := parseNodeID(targetID)
	if tparts == nil {
		return ""
	}

	firstSeparationSlot := func(fromIdx int) string {
		for i := fromIdx; i < len(mw.folders); i++ {
			if mw.folders[i].ID != dragFolderID {
				return mw.folders[i].ID
			}
		}
		return dropToTail
	}

	switch tkind {
	case "folder":
		if tparts[0] == dragFolderID {
			return ""
		}
		if topHalf {
			return tparts[0]
		}
		return firstSeparationSlot(mw.folderIndex(tparts[0]) + 1)
	case "conn":
		parent := mw.parentFolderOfConn(tparts[0])
		if parent == "" || parent == dragFolderID {
			from := 0
			if parent != "" {
				from = mw.folderIndex(parent) + 1
			}
			return firstSeparationSlot(from)
		}
		if topHalf {
			return parent
		}
		return firstSeparationSlot(mw.folderIndex(parent) + 1)
	case "root":
		if topHalf {
			return firstSeparationSlot(0)
		}
		return dropToTail
	}
	return ""
}

func (mw *MainWindow) nodeWidgetAtPosition(pos fyne.Position) (*treeNodeWidget, bool) {
	var target *treeNodeWidget
	var targetDist float32 = -1
	var targetRel float32
	for _, node := range mw.nodeWidgets {
		if !node.Visible() {
			continue
		}
		driver := fyne.CurrentApp().Driver()
		if driver == nil {
			continue
		}
		nodePos := driver.AbsolutePositionForObject(node)
		sz := node.Size()
		if sz.Height <= 0 || sz.Width <= 0 {
			continue
		}
		if pos.Y < nodePos.Y || pos.Y > nodePos.Y+sz.Height {
			continue
		}
		if pos.X < nodePos.X-40 {
			continue
		}
		centerY := nodePos.Y + sz.Height/2
		dist := float32(pos.Y - centerY)
		if dist < 0 {
			dist = -dist
		}
		if targetDist < 0 || dist < targetDist {
			targetDist = dist
			target = node
			targetRel = float32(pos.Y-nodePos.Y) / sz.Height
		}
	}
	return target, targetRel < 0.5
}

func (mw *MainWindow) folderIndex(folderID string) int {
	for i, f := range mw.folders {
		if f.ID == folderID {
			return i
		}
	}
	return -1
}

func (mw *MainWindow) moveFolderBefore(folderID, beforeFolderID string) {
	var ids []string
	for _, f := range mw.folders {
		ids = append(ids, f.ID)
	}
	src := indexOf(ids, folderID)
	dst := indexOf(ids, beforeFolderID)
	if src < 0 || dst < 0 || src == dst {
		return
	}
	ids = append(ids[:src], ids[src+1:]...)
	if src < dst {
		dst--
	}
	if dst < 0 {
		dst = 0
	}
	if dst > len(ids) {
		dst = len(ids)
	}
	ids = append(ids, "")
	copy(ids[dst+1:], ids[dst:])
	ids[dst] = folderID
	if indexOf(ids, folderID) == src {
		return
	}
	if err := Backend().ReorderFolders(ids); err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.refreshSidebar()
}