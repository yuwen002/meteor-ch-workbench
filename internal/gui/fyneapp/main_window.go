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

// Ctrl+D：在当前光标处添加一个光标（多个光标输入时同步编辑）。
type multiCursorShortcut struct{}

func (s *multiCursorShortcut) ShortcutName() string  { return "meteor.multiCursor" }
func (s *multiCursorShortcut) Key() fyne.KeyName     { return fyne.KeyName("d") }
func (s *multiCursorShortcut) Mod() fyne.KeyModifier { return fyne.KeyModifierControl }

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

	connDialog     *ConnectionDialog
	sidePanels     *SidePanels
	exporter       *ResultExporter
	searchScope    *widget.Select
	searchScopeBox *fyne.Container
	lastError      string
	lang           string // zh / en
	tr             langStrings

	pendingEdits []pendingEdit // 单元格编辑待提交队列
	pendingBar   *fyne.Container
	pendingLabel *widget.Label

	localizedBtns   []localizedButton
	localizedLabels []localizedLabel
	localizers      []func() // 所有语言敏感控件的统一刷新闭包
}

type localizedButton struct {
	button *widget.Button
	text   func(langStrings) string
}

type localizedLabel struct {
	label *widget.Label
	text  func(langStrings) string
}

// addLocalizer 注册一个语言切换时需要重新取文案的闭包。
// 闭包内部通过 mw.tr / tr() 读取，切换后自然取到新语言的文案。
func (mw *MainWindow) addLocalizer(fn func()) {
	mw.localizers = append(mw.localizers, fn)
}

func (mw *MainWindow) localizeButton(b *widget.Button, text func(langStrings) string) {
	mw.addLocalizer(func() { b.SetText(text(mw.tr)) })
}

func (mw *MainWindow) localizeLabel(l *widget.Label, text func(langStrings) string) {
	mw.addLocalizer(func() { l.SetText(text(mw.tr)) })
}

// refreshLocalized 即时更新所有已注册控件的文案（含侧边栏、下拉选项、状态栏）。
func (mw *MainWindow) refreshLocalized() {
	for _, fn := range mw.localizers {
		fn()
	}
	if mw.pendingLabel != nil {
		mw.pendingLabel.SetText(fmt.Sprintf(mw.tr.PendingFmt, len(mw.pendingEdits)))
	}
	if mw.sidePanels != nil {
		mw.sidePanels.refreshLanguage()
	}
}

// pendingEdit 表示一条尚未应用到数据库的单元格修改。
type pendingEdit struct {
	row      int
	col      int
	oldValue string
	newValue string
	table    string
	column   string
	sql      string
}

func NewMainWindow(w fyne.Window) *MainWindow {
	mw := &MainWindow{
		window:     w,
		dbCache:    make(map[string]*dbCacheEntry),
		connStates: make(map[string]int32),
	}
	// 语言偏好：优先读取 settings.json，缺省按系统语言探测
	if settings, err := Backend().GetSettings(); err == nil && settings.Language != "" {
		mw.lang = normalizeLanguage(settings.Language)
	} else {
		mw.lang = detectLanguage()
	}
	if mw.lang == "" {
		mw.lang = "zh"
	}
	mw.tr = stringsFor(mw.lang)
	SetCurrentLang(mw.lang)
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
		// Esc 优先退出多光标模式，否则停止查询
		if mw.editor.MultiCursorCount() > 0 && mw.editor.focused {
			mw.editor.ClearCursors()
			mw.status.SetText(tr("已取消多光标"))
			return
		}
		mw.onStopQuery()
	})
	canvas.AddShortcut(&completionShortcut{name: "meteor.complete"}, func(_ fyne.Shortcut) {
		mw.editor.TriggerCompletion()
	})
	canvas.AddShortcut(&multiCursorShortcut{}, func(_ fyne.Shortcut) {
		mw.editor.AddCursorHere()
		mw.status.SetText(fmt.Sprintf(tr("多光标：%d 个（输入时同步，Esc 取消）"), mw.editor.MultiCursorCount()))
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

// switchLanguage 切换到指定语言并持久化，立即重建菜单与全部界面文案。
// code 为空时按当前语言取反（兼容旧调用）。
func (mw *MainWindow) switchLanguage(code string) {
	if code == "" {
		code = "en"
		if mw.lang == "en" {
			code = "zh"
		}
	}
	code = normalizeLanguage(code)
	if code == mw.lang {
		return
	}
	settings, err := Backend().GetSettings()
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	settings.Language = code
	if _, err := Backend().SaveSettings(settings); err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.applyLanguage(code)
}

// applyLanguage 应用语言到全局状态并刷新所有界面控件。
func (mw *MainWindow) applyLanguage(code string) {
	code = normalizeLanguage(code)
	mw.lang = code
	mw.tr = stringsFor(code)
	SetCurrentLang(code)
	mw.setupMenu()        // 按新语言重建菜单
	mw.refreshLocalized() // 刷新工具栏、侧边栏、下拉、状态栏等全部已注册控件
}

// buildLanguageMenuItem 生成「语言」子菜单，列出所有已注册语言。
// 新增语言包后会自动出现在菜单里，无需改动 UI 代码。
func (mw *MainWindow) buildLanguageMenuItem() *fyne.MenuItem {
	langs := SupportedLanguages()
	items := make([]*fyne.MenuItem, 0, len(langs))
	for _, code := range langs {
		c := code // 闭包捕获
		label := LanguageName(code)
		if code == mw.lang {
			label = "✓ " + label
		}
		items = append(items, fyne.NewMenuItem(label, func() { mw.switchLanguage(c) }))
	}
	item := fyne.NewMenuItem(mw.tr.Language, nil)
	item.ChildMenu = fyne.NewMenu(mw.tr.Language, items...)
	return item
}

// buildMenu 按当前语言构建主菜单，供启动与语言切换时重建。
func (mw *MainWindow) buildMenu() *fyne.MainMenu {
	return fyne.NewMainMenu(
		fyne.NewMenu(mw.tr.File,
			fyne.NewMenuItem(mw.tr.NewConnection, mw.onNewConnection),
			fyne.NewMenuItem(mw.tr.NewTab, mw.onNewTab),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(mw.tr.Exit, mw.window.Close),
		),
		fyne.NewMenu(mw.tr.Edit,
			fyne.NewMenuItem(mw.tr.ToggleComment, mw.onToggleComment),
			fyne.NewMenuItem(mw.tr.FormatSQL, mw.onFormatSQL),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(mw.tr.ClearEditor, mw.onClearEditor),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(mw.tr.QuerySettings, mw.showQuerySettings),
		),
		fyne.NewMenu(mw.tr.Navigate,
			fyne.NewMenuItem(mw.tr.RefreshSidebar, mw.refreshSidebar),
		),
		fyne.NewMenu(mw.tr.Database,
			fyne.NewMenuItem(mw.tr.TestConn, mw.onTestActiveConn),
			fyne.NewMenuItem(mw.tr.Explain, mw.onExplain),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(mw.tr.LastError, func() {
				if mw.lastError == "" {
					dialog.ShowInformation(mw.tr.Tip, mw.tr.NoError, mw.window)
					return
				}
				d := dialog.NewInformation(mw.tr.ErrorDetail, mw.lastError, mw.window)
				d.Resize(fyne.NewSize(640, 400))
				d.Show()
			}),
		),
		fyne.NewMenu(mw.tr.Window,
			fyne.NewMenuItem(mw.tr.NewTab, mw.onNewTab),
			fyne.NewMenuItem(mw.tr.RenameTab, mw.onRenameTab),
			fyne.NewMenuItem(mw.tr.CloseTab, mw.onCloseTab),
			fyne.NewMenuItemSeparator(),
			mw.buildLanguageMenuItem(),
		),
		fyne.NewMenu(mw.tr.Help,
			fyne.NewMenuItem(mw.tr.About, func() {
				d := dialog.NewInformation(mw.tr.AboutTitle, mw.tr.AboutMsg, mw.window)
				d.Show()
			}),
		),
	)
}

func (mw *MainWindow) setupMenu() {
	mw.window.SetMainMenu(mw.buildMenu())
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
	mw.editor.SetText(tr("-- Ctrl+Enter 执行查询\nSELECT 1"))
	mw.editor.SetHintSources(mw.knownColumns, mw.knownTables)
	// 编辑器默认提示随语言更新；用户已改写内容时不动
	mw.addLocalizer(func() {
		hint := tr("-- Ctrl+Enter 执行查询\nSELECT 1")
		oldHintEn := "-- Ctrl+Enter to run query\nSELECT 1"
		oldHintZh := "-- Ctrl+Enter 执行查询\nSELECT 1"
		if mw.editor.Text == oldHintEn || mw.editor.Text == oldHintZh {
			mw.editor.SetText(hint)
		}
	})

	mw.status = widget.NewLabel(tr("就绪"))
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
			mw.onSidebarSelected(id)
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
		node.SetText(tr("所有连接"))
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
		node.SetText(tr("🗄 集群节点"))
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
			mw.status.SetText(fmt.Sprintf(tr("加载数据库失败: %v"), err))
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
		mw.status.SetText(fmt.Sprintf(tr("已连接，加载 %d 个数据库"), len(dbs)))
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
	// 需要随语言即时更新的控件统一注册
	locBtn := func(text func(langStrings) string, onTap func()) *widget.Button {
		b := widget.NewButton(text(mw.tr), onTap)
		mw.localizeButton(b, text)
		return b
	}
	locLabel := func(text func(langStrings) string) *widget.Label {
		l := widget.NewLabel(text(mw.tr))
		mw.localizeLabel(l, text)
		return l
	}

	runBtn := widget.NewButton(mw.tr.Run, mw.onRunQuery)
	runBtn.Importance = widget.HighImportance
	mw.localizeButton(runBtn, func(t langStrings) string { return t.Run })
	stopBtn := widget.NewButton(mw.tr.Stop, mw.onStopQuery)
	mw.localizeButton(stopBtn, func(t langStrings) string { return t.Stop })

	connNames := mw.connSelectNames()
	connSelect := widget.NewSelect(connNames, func(s string) {
		mw.onSelectConnByName(s)
	})
	connSelect.PlaceHolder = mw.tr.SelectConnHint
	mw.addLocalizer(func() {
		connSelect.PlaceHolder = mw.tr.SelectConnHint
		connSelect.Refresh()
	})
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
			locBtn(func(t langStrings) string { return t.Comment }, mw.onToggleComment),
			locBtn(func(t langStrings) string { return t.Clear }, mw.onClearEditor),
			locBtn(func(t langStrings) string { return t.Format }, mw.onFormatSQL),
			layout.NewSpacer(),
			locLabel(func(t langStrings) string { return t.ConnLabel }), connSelectBox,
			locBtn(func(t langStrings) string { return t.NewConnShort }, mw.onNewConnection),
			locBtn(func(t langStrings) string { return t.NewTabShort }, mw.onNewTab),
		),
	)

	editorBox := container.NewBorder(
		nil, nil, nil, nil,
		mw.editor.EditorObject(),
	)

	mw.exporter = NewResultExporter(mw.window)
	exportBtn := widget.NewButton(mw.tr.Export, func() {
		if mw.resultTable.Result() != nil {
			mw.exporter.ExportVisible(mw.resultTable)
		}
	})
	mw.localizeButton(exportBtn, func(t langStrings) string { return t.Export })

	pageSizeSelect := widget.NewSelect([]string{"50", "100", "200", "500"}, func(s string) {
		fmt.Sscanf(s, "%d", &mw.pageSize)
		mw.pageOffset = 0
	})
	pageSizeSelect.Selected = "100"

	prevBtn := locBtn(func(t langStrings) string { return t.Prev }, func() {
		if mw.pageOffset >= mw.pageSize {
			mw.pageOffset -= mw.pageSize
			mw.onRunQuery()
		}
	})
	nextBtn := locBtn(func(t langStrings) string { return t.Next }, func() {
		mw.pageOffset += mw.pageSize
		mw.onRunQuery()
	})

	paging := container.NewHBox(
		locLabel(func(t langStrings) string { return t.PageSize }), pageSizeSelect,
		prevBtn, nextBtn,
	)

	var explainBtn *widget.Button
	explainBtn = widget.NewButton("EXPLAIN ▾", func() {
		menu := fyne.NewMenu("EXPLAIN",
			fyne.NewMenuItem("EXPLAIN", func() { mw.onExplainWithMode("EXPLAIN") }),
			fyne.NewMenuItem("EXPLAIN AST", func() { mw.onExplainWithMode("EXPLAIN AST") }),
			fyne.NewMenuItem("EXPLAIN PLAN", func() { mw.onExplainWithMode("EXPLAIN PLAN") }),
			fyne.NewMenuItem("EXPLAIN PIPELINE", func() { mw.onExplainWithMode("EXPLAIN PIPELINE") }),
		)
		widget.ShowPopUpMenuAtPosition(menu, mw.window.Canvas(), fyne.CurrentApp().Driver().AbsolutePositionForObject(explainBtn))
	})

	// 手动刷新：重跑当前 SQL 并保留旧结果，避免画面闪空。
	manualRefreshBtn := widget.NewButton(mw.tr.Refresh, func() {
		if mw.editor.Text != "" {
			mw.runSQL(mw.editor.Text, true)
		}
	})
	mw.localizeButton(manualRefreshBtn, func(t langStrings) string { return t.Refresh })

	refreshMenu := fyne.NewMenu(tr("定时刷新"),
		fyne.NewMenuItem(tr("每 5 秒"), func() { mw.onToggleAutoRefresh(5) }),
		fyne.NewMenuItem(tr("每 10 秒"), func() { mw.onToggleAutoRefresh(10) }),
		fyne.NewMenuItem(tr("每 30 秒"), func() { mw.onToggleAutoRefresh(30) }),
		fyne.NewMenuItem(tr("每 60 秒"), func() { mw.onToggleAutoRefresh(60) }),
		fyne.NewMenuItem(tr("每 300 秒"), func() { mw.onToggleAutoRefresh(300) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(tr("自定义间隔..."), func() { mw.showCustomRefreshDialog() }),
		fyne.NewMenuItem(tr("停止"), func() { mw.onToggleAutoRefresh(0) }),
	)
	refreshBtn := widget.NewButtonWithIcon(mw.tr.AutoRefresh, nil, func() {})
	refreshBtn.OnTapped = func() {
		widget.ShowPopUpMenuAtPosition(refreshMenu, mw.window.Canvas(), fyne.CurrentApp().Driver().AbsolutePositionForObject(refreshBtn))
	}
	mw.localizeButton(refreshBtn, func(t langStrings) string { return t.AutoRefresh })

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder(mw.tr.SearchPlaceholder)
	mw.addLocalizer(func() {
		searchEntry.SetPlaceHolder(mw.tr.SearchPlaceholder)
		searchEntry.Refresh()
	})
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

	// 单列搜索范围：首次为「全列」，结果就绪后动态填充列名。
	mw.searchScope = widget.NewSelect([]string{tr("全列")}, func(label string) {
		col := -1
		if res := mw.resultTable.Result(); res != nil && label != tr("全列") {
			for i, c := range res.Columns {
				if c.Name == label {
					col = i
					break
				}
			}
		}
		mw.resultTable.SetSearchColumn(col)
		mw.updateStatus()
	})
	mw.searchScope.Selected = tr("全列")
	mw.searchScopeBox = container.NewGridWrap(fyne.NewSize(120, mw.searchScope.MinSize().Height), mw.searchScope)
	// 语言切换后重建「全列」选项（若已有结果则保留列名列表）
	mw.addLocalizer(func() {
		if mw.searchScope == nil {
			return
		}
		allLabel := tr("全列")
		options := []string{allLabel}
		if res := mw.resultTable.Result(); res != nil {
			for _, c := range res.Columns {
				options = append(options, c.Name)
			}
		}
		mw.searchScope.Options = options
		mw.searchScope.Selected = allLabel
		mw.searchScope.Refresh()
		mw.resultTable.SetSearchColumn(-1)
	})

	multiFilterBtn := widget.NewButton(mw.tr.MultiFilter, mw.showMultiFilterDialog)
	mw.localizeButton(multiFilterBtn, func(t langStrings) string { return t.MultiFilter })
	restoreColsBtn := widget.NewButton(mw.tr.RestoreColumns, func() {
		mw.resultTable.RestoreAllColumns()
		mw.status.SetText(tr("已恢复全部隐藏列"))
	})
	mw.localizeButton(restoreColsBtn, func(t langStrings) string { return t.RestoreColumns })

	resultHeader := container.NewVBox(
		container.NewHBox(
			locLabel(func(t langStrings) string { return t.Results }),
			layout.NewSpacer(),
			locLabel(func(t langStrings) string { return t.Search }), searchBox, mw.searchScopeBox, clearSearchBtn,
			layout.NewSpacer(),
			mw.status,
		),
		container.NewHBox(
			paging,
			layout.NewSpacer(),
			multiFilterBtn,
			restoreColsBtn,
			manualRefreshBtn,
			explainBtn,
			refreshBtn,
			exportBtn,
		),
	)
	// 待提交条：单元格编辑后并不立即执行，先进入队列，统一应用/撤销。
	mw.pendingLabel = widget.NewLabel(fmt.Sprintf(mw.tr.PendingFmt, 0))
	mw.pendingBar = container.NewHBox(
		mw.pendingLabel,
		locBtn(func(t langStrings) string { return t.Apply }, mw.applyPendingEdits),
		locBtn(func(t langStrings) string { return t.Discard }, mw.discardPendingEdits),
		locBtn(func(t langStrings) string { return t.FillEditor }, mw.fillPendingEditsToEditor),
	)
	mw.pendingBar.Hide()

	resultBox := container.NewBorder(
		resultHeader, mw.pendingBar, nil, nil,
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
	mw.status.SetText(tr("侧边栏已刷新"))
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
		mw.status.SetText(fmt.Sprintf(tr("已选择连接: %s"), mw.connName(mw.activeConnID)))
		mw.sidebar.Refresh()
	case "tbl", "view":
		mw.activeConnID = parts[0]
		mw.status.SetText(fmt.Sprintf(tr("已选择: %s.%s（双击执行 SELECT）"), parts[1], parts[2]))
	case "db":
		mw.activeConnID = parts[0]
		mw.status.SetText(fmt.Sprintf(tr("已选择数据库: %s"), parts[1]))
	}
}

// onTableDoubleClick 双击表/视图节点：直接填充 SELECT 并执行，结果展示在下方结果区。
func (mw *MainWindow) onTableDoubleClick(id widget.TreeNodeID) {
	kind, parts := parseNodeID(id)
	// 集群节点双击：生成 cluster() 查询片段并填入编辑器
	if kind == "cluster_node" && len(parts) >= 4 {
		mw.activeConnID = parts[0]
		clusterName := parts[2]
		sqlText := fmt.Sprintf("SELECT * FROM cluster('%s', system.one) LIMIT 100", clusterName)
		mw.editor.SetText(sqlText)
		mw.status.SetText(fmt.Sprintf(tr("已生成集群查询: %s"), sqlText))
		return
	}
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
	mw.status.SetText(fmt.Sprintf(tr("正在查询: %s"), sqlText))
	mw.onRunQuery()
}

func (mw *MainWindow) updateStatus() {
	if mw.resultTable == nil {
		return
	}
	res := mw.resultTable.Result()
	if res == nil {
		mw.status.SetText(tr("就绪"))
		return
	}
	total := mw.resultTable.FilteredRowCount()
	actualTotal := len(res.Rows)
	if mw.resultTable.SearchText() != "" {
		mw.status.SetText(fmt.Sprintf(tr("共 %d 行（搜索匹配 %d 行）"), actualTotal, total))
	} else {
		mw.status.SetText(fmt.Sprintf(tr("共 %d 行"), total))
	}
}

func (mw *MainWindow) onTreeRightClick(id widget.TreeNodeID, pos fyne.Position) {
	kind, parts := parseNodeID(id)

	makeMenu := func() *fyne.Menu {
		switch kind {
		case "root":
			return fyne.NewMenu("",
				fyne.NewMenuItem(tr("➕ 新建连接"), func() { mw.connDialog.showNew() }),
				fyne.NewMenuItem(tr("📁 新建分组"), func() { mw.connDialog.showNewFolder() }),
				fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem(tr("⟳ 刷新"), func() { mw.onRefreshSidebar() }),
			)
		case "conn":
			connID := parts[0]
			parentFolderID := mw.parentFolderOfConn(connID)
			list := mw.siblingConnIDs(parentFolderID)
			idx := indexOf(list, connID)
			var moveUp, moveDown *fyne.MenuItem
			if idx > 0 {
				moveUp = fyne.NewMenuItem(tr("上移 ↑"), func() { mw.moveConn(connID, -1) })
			}
			if idx >= 0 && idx < len(list)-1 {
				moveDown = fyne.NewMenuItem(tr("下移 ↓"), func() { mw.moveConn(connID, 1) })
			}
			var connToggleItem *fyne.MenuItem
			if mw.isConnConnected(connID) {
				connToggleItem = fyne.NewMenuItem(tr("🔌 断开连接"), func() { mw.onDisconnectConn(connID) })
			} else {
				connToggleItem = fyne.NewMenuItem(tr("⚡ 连接"), func() { mw.onConnectConn(connID) })
			}
			items := []*fyne.MenuItem{
				connToggleItem,
				fyne.NewMenuItem(tr("🔄 重连"), func() { mw.onReconnectConn(connID) }),
				fyne.NewMenuItem(tr("测试连接"), func() { mw.onTestConn(connID) }),
				fyne.NewMenuItem(tr("编辑连接"), func() { mw.connDialog.showEdit(connID) }),
				fyne.NewMenuItem(tr("删除连接"), func() { mw.connDialog.showDelete(connID) }),
			}
			moveToItems := []*fyne.MenuItem{}
			if parentFolderID != "" {
				moveToItems = append(moveToItems, fyne.NewMenuItem(tr("移到根级"), func() {
					mw.moveConnToFolder(connID, "")
				}))
			}
			for _, f := range mw.folders {
				if f.ID == parentFolderID {
					continue
				}
				fid := f.ID
				name := f.Name
				moveToItems = append(moveToItems, fyne.NewMenuItem(fmt.Sprintf(tr("移动到 %s"), name), func() {
					mw.moveConnToFolder(connID, fid)
				}))
			}
			if len(moveToItems) > 0 {
				items = append(items, fyne.NewMenuItem(tr("📂 移动到分组"), nil))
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
				fyne.NewMenuItem(tr("⟳ 刷新"), func() { mw.onRefreshSidebar() }))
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
				moveUp = fyne.NewMenuItem(tr("上移 ↑"), func() { mw.moveFolder(folderID, -1) })
			}
			if idx >= 0 && idx < len(folderIDs)-1 {
				moveDown = fyne.NewMenuItem(tr("下移 ↓"), func() { mw.moveFolder(folderID, 1) })
			}
			items := []*fyne.MenuItem{
				fyne.NewMenuItem(tr("➕ 新建连接"), func() { mw.connDialog.showNew() }),
				fyne.NewMenuItem(tr("📁 新建分组"), func() { mw.connDialog.showNewFolder() }),
				fyne.NewMenuItem(tr("✏️ 重命名分组"), func() { mw.connDialog.showEditFolder(folderID) }),
				fyne.NewMenuItem(tr("🗑 删除分组"), func() { mw.onDeleteFolder(folderID) }),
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
				fyne.NewMenuItem(tr("⟳ 刷新"), func() { mw.onRefreshSidebar() }))
			return fyne.NewMenu("", items...)
		case "db":
			connID := parts[0]
			dbName := parts[1]
			return fyne.NewMenu("",
				fyne.NewMenuItem(tr("USE 数据库"), func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("USE `%s`", dbName))
					mw.status.SetText(fmt.Sprintf("USE `%s`", dbName))
				}),
				fyne.NewMenuItem(tr("查看所有表"), func() {
					mw.activeConnID = connID
					mw.editor.SetText(fmt.Sprintf("SHOW TABLES FROM `%s`", dbName))
					mw.onRunQuery()
				}),
				fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem(tr("在此数据库创建表..."), func() {
					mw.activeConnID = connID
					mw.showCreateTableDialog(dbName)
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
				fyne.NewMenuItem(tr("编辑表结构..."), func() {
					mw.activeConnID = connID
					mw.showEditTableDialog(dbName, tblName)
				}),
				fyne.NewMenuItem("TRUNCATE TABLE ⚠️", func() {
					dlg := dialog.NewConfirm(tr("确认危险操作"),
						fmt.Sprintf(tr("确定要清空表 %s 的全部数据吗？此操作不可恢复！"), fullName),
						func(ok bool) {
							if !ok {
								return
							}
							mw.activeConnID = connID
							mw.editor.SetText(fmt.Sprintf("TRUNCATE TABLE %s", fullName))
							mw.onRunQuery()
						}, mw.window)
					dlg.SetDismissText(tr("取消"))
					dlg.Show()
				}),
				fyne.NewMenuItem("DROP TABLE ⚠️", func() {
					dlg := dialog.NewConfirm(tr("确认危险操作"),
						fmt.Sprintf(tr("确定要删除表 %s 吗？此操作不可恢复！"), fullName),
						func(ok bool) {
							if !ok {
								return
							}
							mw.activeConnID = connID
							mw.editor.SetText(fmt.Sprintf("DROP TABLE IF EXISTS %s", fullName))
							mw.onRunQuery()
						}, mw.window)
					dlg.SetDismissText(tr("取消"))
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
		dialog.ShowError(fmt.Errorf(tr("无法获取连接配置: %w"), err), mw.window)
		mw.setConnState(connID, connStateFailed)
		mw.sidebar.Refresh()
		return
	}
	err = Backend().TestConnection(*conn)
	if err != nil {
		mw.setConnState(connID, connStateFailed)
		dialog.ShowError(fmt.Errorf(tr("连接失败: %w"), err), mw.window)
	} else {
		mw.setConnState(connID, connStateConnected)
		dialog.ShowInformation(tr("测试连接"), fmt.Sprintf(tr("连接成功！\n连接: %s"), mw.connName(connID)), mw.window)
	}
	mw.refreshConnNode(connID)
}

func (mw *MainWindow) onConnectConn(connID string) {
	mw.connectConn(connID, tr("连接"), false)
}

func (mw *MainWindow) onReconnectConn(connID string) {
	Backend().Disconnect(connID)
	delete(mw.dbCache, connID)
	mw.connectConn(connID, tr("重连"), true)
}

func (mw *MainWindow) connectConn(connID, verb string, forceReload bool) {
	if cache, ok := mw.dbCache[connID]; ok {
		cache.loaded = false
		cache.loading = false
	}
	mw.setConnState(connID, connStateConnecting)
	mw.refreshConnNode(connID)
	mw.status.SetText(fmt.Sprintf("%s: %s", tr(verb), mw.connName(connID)))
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
	mw.status.SetText(fmt.Sprintf(tr("已断开连接: %s"), mw.connName(connID)))
}

func (mw *MainWindow) onTestActiveConn() {
	if mw.activeConnID == "" {
		dialog.ShowInformation(tr("测试连接"), tr("请先选择一个连接"), mw.window)
		return
	}
	mw.onTestConn(mw.activeConnID)
}

func (mw *MainWindow) onDeleteFolder(folderID string) {
	dlg := dialog.NewConfirm(tr("删除分组"), tr("确定要删除此分组吗？分组内的连接不会被删除。"), func(ok bool) {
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
	dlg.SetDismissText(tr("取消"))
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
		dialog.ShowInformation(tr("提示"), tr("请先在左侧选择一个连接"), mw.window)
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
	// 有选中文本时只执行选中部分（与旧版一致）
	if selected := mw.editor.SelectedSQL(); selected != "" {
		sql = selected
	}
	if sql == "" {
		return
	}

	tab.SQL = sql
	tab.QueryID = fmt.Sprintf("q-%d", time.Now().UnixNano())
	tab.Executing = true
	mw.refreshAppTabs()
	mw.status.SetText(tr("执行中..."))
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
			mw.status.SetText(tr("执行失败"))
			return
		}
		tab.Result = res
		if res.Error != "" {
			mw.lastError = res.Error
			mw.status.SetText(fmt.Sprintf(tr("查询失败: %s"), summarizeSQLError(res.Error)))
		} else {
			mw.status.SetText(fmt.Sprintf(tr("耗时 %.1fms  行数 %d"), res.ElapsedMs, len(res.Rows)))
			mw.resultTable.SetResult(res)
			mw.refreshSearchScope(res)
		}
		mw.saveTabs()
	})
}

// summarizeSQLError 从 ClickHouse 错误文本中提炼 Code 与一句话原因。
func summarizeSQLError(raw string) string {
	line := strings.TrimSpace(raw)
	// 多行错误取第一条非空行
	if idx := strings.IndexAny(line, "\r\n"); idx > 0 {
		line = strings.TrimSpace(line[:idx])
	}
	// 解析 "Code: 60. DB::Exception: ..." 形式
	code := ""
	if strings.HasPrefix(line, "Code: ") {
		rest := line[len("Code: "):]
		if dot := strings.Index(rest, "."); dot > 0 {
			code = strings.TrimSpace(rest[:dot])
			line = strings.TrimSpace(rest[dot+1:])
		}
	}
	line = strings.TrimPrefix(line, "DB::Exception: ")
	// 去掉异常类的包名前缀
	if idx := strings.Index(line, ": "); idx > 0 && strings.Contains(line[:idx], "Exception") {
		line = line[idx+2:]
	}
	// 取第一句
	if dot := strings.Index(line, ". "); dot > 0 {
		line = line[:dot]
	}
	if len(line) > 100 {
		line = line[:100] + "..."
	}
	if code != "" {
		return fmt.Sprintf("[Code %s] %s", code, line)
	}
	return line
}

// refreshSearchScope 用最新结果列名刷新单列搜索下拉。
func (mw *MainWindow) refreshSearchScope(res *clickhouse.QueryResult) {
	if mw.searchScope == nil || res == nil {
		return
	}
	options := []string{tr("全列")}
	for _, c := range res.Columns {
		options = append(options, c.Name)
	}
	mw.searchScope.Options = options
	mw.searchScope.Selected = tr("全列")
	mw.resultTable.SetSearchColumn(-1)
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
		mw.status.SetText(tr("正在取消..."))
	}
}

// runSQL 用给定的 SQL 覆盖当前标签并执行（供 EXPLAIN / 排序 / 过滤等改写场景复用）。
// preserveResult=true 时保留旧结果直到新结果返回，避免刷新时画面闪空。
func (mw *MainWindow) runSQL(sql string, preserveResult bool) {
	if mw.activeConnID == "" {
		dialog.ShowInformation(tr("提示"), tr("请先在左侧选择一个连接"), mw.window)
		return
	}
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	if tab.Executing {
		return
	}
	tab.SQL = sql
	tab.QueryID = fmt.Sprintf("q-%d", time.Now().UnixNano())
	tab.Executing = true
	mw.refreshAppTabs()
	mw.status.SetText(tr("执行中..."))
	if !preserveResult {
		mw.resultTable.Clear()
	}
	go mw.runQueryInTab(tab)
}

func (mw *MainWindow) onExplainWithMode(keyword string) {
	sql := strings.TrimSpace(mw.editor.Text)
	if sql == "" || !canExplain(sql) {
		dialog.ShowInformation(tr("提示"), tr("请先输入一条可解释的 SELECT / WITH 查询"), mw.window)
		return
	}
	explainSQL := buildExplainSQL(sql, keyword)
	if explainSQL == "" {
		return
	}
	mw.runSQL(explainSQL, false)
}

func (mw *MainWindow) onExplain() {
	mw.onExplainWithMode("EXPLAIN")
}

// applySQLRewrite 把改写后的 SQL 写回编辑器并执行，用于排序/过滤等交互式重写。
func (mw *MainWindow) applySQLRewrite(rewritten string, desc string) {
	if rewritten == "" {
		dialog.ShowInformation(tr("提示"), tr("当前 SQL 不支持")+desc, mw.window)
		return
	}
	mw.editor.SetText(rewritten)
	mw.pageOffset = 0
	mw.runSQL(rewritten, true)
	mw.status.SetText(fmt.Sprintf(tr("%s，已重新执行"), desc))
}

// showQuerySettings 配置查询结果行数上限（后端 config/settings.go 已实现持久化）。
func (mw *MainWindow) showQuerySettings() {
	settings, err := Backend().GetSettings()
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	entry := widget.NewEntry()
	entry.SetText(strconv.Itoa(settings.QueryRowLimit))
	unlimited := widget.NewCheck(tr("不限制（慎用，超大结果可能拖垮界面）"), nil)
	unlimited.SetChecked(settings.QueryRowLimit == config.RowLimitUnlimited)

	dialog.ShowForm(tr("查询设置"), tr("保存"), tr("取消"), []*widget.FormItem{
		{Text: tr("行数上限（100 - 1000000）"), Widget: entry},
		{Text: "", Widget: unlimited},
	}, func(ok bool) {
		if !ok {
			return
		}
		limit := 0
		if !unlimited.Checked {
			var err error
			limit, err = strconv.Atoi(strings.TrimSpace(entry.Text))
			if err != nil {
				dialog.ShowInformation(tr("提示"), tr("请输入合法数字"), mw.window)
				return
			}
		}
		current, _ := Backend().GetSettings()
		current.QueryRowLimit = limit
		if _, err := Backend().SaveSettings(current); err != nil {
			dialog.ShowError(err, mw.window)
			return
		}
		mw.status.SetText(tr("查询设置已保存"))
	}, mw.window)
}

func (mw *MainWindow) showCustomRefreshDialog() {
	entry := widget.NewEntry()
	entry.SetPlaceHolder(tr("间隔秒数（1 - 86400）"))
	dialog.ShowForm(tr("自定义定时刷新"), tr("应用"), tr("取消"), []*widget.FormItem{
		{Text: tr("秒数"), Widget: entry},
	}, func(ok bool) {
		if !ok {
			return
		}
		sec, err := strconv.Atoi(strings.TrimSpace(entry.Text))
		if err != nil || sec < 1 || sec > 86400 {
			dialog.ShowInformation(tr("提示"), tr("请输入 1 - 86400 之间的整数秒数"), mw.window)
			return
		}
		if mw.autoRefresh != nil {
			mw.onToggleAutoRefresh(0)
		}
		mw.onToggleAutoRefresh(sec)
	}, mw.window)
}

func (mw *MainWindow) onToggleAutoRefresh(intervalSec int) {
	if mw.autoRefresh != nil {
		mw.refreshStop <- struct{}{}
		mw.autoRefresh.Stop()
		mw.autoRefresh = nil
		mw.status.SetText(tr("定时刷新已停止"))
		return
	}
	if intervalSec <= 0 {
		return
	}
	mw.refreshStop = make(chan struct{})
	mw.autoRefresh = time.NewTicker(time.Duration(intervalSec) * time.Second)
	mw.status.SetText(fmt.Sprintf(tr("定时刷新已启用（每 %d 秒）"), intervalSec))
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

	colLabel := res.Columns[col].Name
	var oldVal string
	if col < len(res.Rows[row]) {
		oldVal = cellToString(res.Rows[row][col])
	}
	valEntry := widget.NewEntry()
	valEntry.SetText(oldVal)

	typeEntry := widget.NewSelect([]string{tr("自动"), tr("字符串"), tr("数值"), tr("日期时间")}, nil)
	typeEntry.Selected = tr("自动")

	// 定位列：默认自动（主键 → 唯一列 → 全列），可由用户手动指定。
	keyChoices := []string{tr("自动（主键 / 唯一列 / 全列）")}
	for _, c := range res.Columns {
		keyChoices = append(keyChoices, c.Name)
	}
	keySelect := widget.NewSelect(keyChoices, nil)
	keySelect.Selected = keyChoices[0]
	strategyLabel := widget.NewLabel("")
	updateStrategy := func() {
		strategyLabel.SetText(tr("定位策略：") + mw.describeKeyStrategy(res.Rows[row], keySelect.Selected == keyChoices[0], ""))
	}
	updateStrategy()
	keySelect.OnChanged = func(string) { updateStrategy() }

	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf(tr("修改 %s"), colLabel)),
		widget.NewForm(
			&widget.FormItem{Text: tr("目标表"), Widget: tableEntry},
			&widget.FormItem{Text: tr("新值"), Widget: valEntry},
			&widget.FormItem{Text: tr("值类型"), Widget: typeEntry},
			&widget.FormItem{Text: tr("定位列"), Widget: keySelect},
		),
		strategyLabel,
	)

	dlg := dialog.NewCustomConfirm(tr("编辑单元格"), tr("加入待提交"), tr("取消"), content, func(ok bool) {
		if !ok || tableEntry.Text == "" {
			return
		}
		newVal := strings.TrimSpace(valEntry.Text)
		if newVal == oldVal {
			return // 值未变化，不入队
		}
		valueSQL := sqlLiteralValueForEdit(newVal, typeEntry.Selected)
		where := mw.buildWhereClause(res, row, keySelect.Selected == keyChoices[0], keySelect.Selected)
		if where == "" {
			dialog.ShowInformation(tr("提示"), tr("无法生成 WHERE 条件，请检查定位列"), mw.window)
			return
		}
		sql := fmt.Sprintf("ALTER TABLE %s UPDATE %s = %s WHERE %s SETTINGS mutations_sync = 2",
			tableEntry.Text, quoteColumn(colLabel), valueSQL, where)
		mw.addPendingEdit(pendingEdit{
			row: row, col: col, oldValue: oldVal, newValue: newVal,
			table: tableEntry.Text, column: colLabel, sql: sql,
		})
		mw.status.SetText(fmt.Sprintf(tr("已加入待提交（%d 项）"), len(mw.pendingEdits)))
	}, mw.window)
	dlg.Resize(fyne.NewSize(480, 300))
	dlg.Show()
}

// addPendingEdit 加入待提交队列；同一单元格重复编辑时替换旧记录。
func (mw *MainWindow) addPendingEdit(edit pendingEdit) {
	for i := range mw.pendingEdits {
		if mw.pendingEdits[i].row == edit.row && mw.pendingEdits[i].col == edit.col {
			mw.pendingEdits[i] = edit
			mw.updatePendingBar()
			return
		}
	}
	mw.pendingEdits = append(mw.pendingEdits, edit)
	mw.updatePendingBar()
}

// updatePendingBar 刷新待提交条显示。
func (mw *MainWindow) updatePendingBar() {
	n := len(mw.pendingEdits)
	if mw.pendingLabel != nil {
		mw.pendingLabel.SetText(fmt.Sprintf(mw.tr.PendingFmt, n))
	}
	if mw.resultTable != nil {
		mw.resultTable.SetPendingEdits(mw.pendingEdits)
	}
	if mw.pendingBar == nil {
		return
	}
	if n > 0 {
		mw.pendingBar.Show()
	} else {
		mw.pendingBar.Hide()
	}
}

// discardPendingEdits 清空待提交队列（撤销所有未应用的修改）。
func (mw *MainWindow) discardPendingEdits() {
	if len(mw.pendingEdits) == 0 {
		return
	}
	n := len(mw.pendingEdits)
	mw.pendingEdits = nil
	mw.updatePendingBar()
	mw.status.SetText(fmt.Sprintf(tr("已撤销 %d 项待提交修改"), n))
}

// fillPendingEditsToEditor 把待提交的 ALTER 语句填入编辑器，供手动检查/执行。
func (mw *MainWindow) fillPendingEditsToEditor() {
	if len(mw.pendingEdits) == 0 {
		return
	}
	stmts := make([]string, 0, len(mw.pendingEdits))
	for _, p := range mw.pendingEdits {
		stmts = append(stmts, p.sql)
	}
	mw.editor.SetText(strings.Join(stmts, "\n"))
	mw.status.SetText(fmt.Sprintf(tr("已将 %d 条 ALTER 语句填入编辑器"), len(stmts)))
}

// applyPendingEdits 批量应用待提交修改，失败项保留在队列中。
func (mw *MainWindow) applyPendingEdits() {
	if len(mw.pendingEdits) == 0 {
		return
	}
	if mw.activeConnID == "" {
		dialog.ShowInformation(tr("提示"), tr("请先选择连接"), mw.window)
		return
	}
	stmts := make([]string, 0, len(mw.pendingEdits))
	for _, p := range mw.pendingEdits {
		stmts = append(stmts, p.sql)
	}
	preview := strings.Join(stmts, "\n")
	if len(preview) > 1600 {
		preview = preview[:1600] + tr("\n...（更多语句已省略）")
	}
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf(tr("即将执行 %d 条 ALTER UPDATE："), len(stmts))),
		widget.NewLabel(preview),
	)
	dlg := dialog.NewCustomConfirm(tr("应用待提交修改"), tr("应用"), tr("取消"),
		container.NewScroll(content), func(ok bool) {
			if !ok {
				return
			}
			res, err := Backend().ExecuteBatch(mw.activeConnID, stmts)
			if err != nil {
				dialog.ShowError(fmt.Errorf(tr("应用失败：%w"), err), mw.window)
				mw.status.SetText(tr("应用失败"))
				return
			}
			// 只移除执行成功的项，失败/跳过的项留在待提交条里，便于修正后重试。
			keep := make([]pendingEdit, 0)
			for i, st := range res.Statements {
				if st.Error != "" && i < len(mw.pendingEdits) {
					keep = append(keep, mw.pendingEdits[i])
				}
			}
			if len(res.Statements) == 0 && res.Failed == 0 {
				keep = nil // 后端没返回逐条结果时按全部成功处理
			}
			mw.pendingEdits = keep
			mw.updatePendingBar()
			if res.Failed > 0 {
				dialog.ShowInformation(tr("部分失败"), fmt.Sprintf(tr("成功 %d 项，失败 %d 项；失败项已保留在待提交队列。"), res.Ok, res.Failed), mw.window)
			} else {
				mw.status.SetText(fmt.Sprintf(tr("已应用 %d 项修改（%.1fms）"), res.Ok, res.ElapsedMs))
			}
			mw.onRunQuery() // 刷新结果，反映已应用的修改
		}, mw.window)
	dlg.Resize(fyne.NewSize(720, 420))
	dlg.Show()
}

// describeKeyStrategy 描述当前定位列策略（用于 UI 提示）。
func (mw *MainWindow) describeKeyStrategy(row []interface{}, automatic bool, manual string) string {
	if !automatic {
		return fmt.Sprintf(tr("手动指定列 %s"), quoteColumn(manual))
	}
	if len(row) == 0 {
		return tr("无可用列")
	}
	// 简化判断：若存在非空且全行唯一的值则优先（真实主键需查 schema，此处以数据特征近似）
	return tr("自动：优先非空唯一列，否则使用全部列")
}

// buildWhereClause 按定位策略生成 WHERE 条件。
func (mw *MainWindow) buildWhereClause(res *clickhouse.QueryResult, row int, automatic bool, manual string) string {
	if row < 0 || row >= len(res.Rows) {
		return ""
	}
	rowData := res.Rows[row]
	var indices []int
	if !automatic {
		for i, c := range res.Columns {
			if c.Name == manual {
				indices = append(indices, i)
				break
			}
		}
	} else {
		// 优先主键列
		for i, c := range res.Columns {
			if c.IsPrimary {
				indices = append(indices, i)
			}
		}
		// 否则找第一个非空且在该结果集中值唯一的列（近似）
		if len(indices) == 0 && len(res.Rows) > 0 {
			for i := range res.Columns {
				if i >= len(rowData) || rowData[i] == nil {
					continue
				}
				val := cellToString(rowData[i])
				unique := true
				for _, other := range res.Rows {
					if i < len(other) && cellToString(other[i]) == val {
						unique = false
						break
					}
				}
				if unique {
					indices = []int{i}
					break
				}
			}
		}
		// 退化：全部列
		if len(indices) == 0 {
			for i := range res.Columns {
				indices = append(indices, i)
			}
		}
	}
	var parts []string
	for _, i := range indices {
		if i >= len(rowData) {
			continue
		}
		parts = append(parts, quoteColumn(res.Columns[i].Name)+" = "+sqlLiteral(rowData[i]))
	}
	return strings.Join(parts, " AND ")
}

func sqlLiteralValueForEdit(text, kind string) string {
	switch kind {
	case tr("数值"):
		return text
	case tr("日期时间"):
		return "toDateTime('" + strings.ReplaceAll(text, "'", "''") + "')"
	case tr("字符串"):
		return escapeSQLString(text)
	default:
		// 自动：数字字面量不加引号
		if _, err := strconv.ParseFloat(text, 64); err == nil {
			return text
		}
		return escapeSQLString(text)
	}
}

// showFilterDialog 按值过滤对话框：选择操作符 + 生成 WHERE 条件重跑。
func (mw *MainWindow) showFilterDialog(colName string, value interface{}, currentSQL string) {
	opSelect := widget.NewSelect([]string{"=", "!=", ">", ">=", "<", "<=", "LIKE", "NOT LIKE"}, nil)
	opSelect.Selected = "="
	valueEntry := widget.NewEntry()
	valueEntry.SetText(cellToString(value))

	dialog.ShowForm(fmt.Sprintf(tr("按 %s 过滤"), colName), tr("应用"), tr("取消"), []*widget.FormItem{
		{Text: tr("操作符"), Widget: opSelect},
		{Text: tr("值"), Widget: valueEntry},
	}, func(ok bool) {
		if !ok {
			return
		}
		var op filterOp
		for _, item := range filterOpLabels {
			if item.label == opSelect.Selected {
				op = item.op
				break
			}
		}
		expr := filterExpression(colName, op, strings.TrimSpace(valueEntry.Text), false)
		rewritten := appendWhere(currentSQL, []string{expr})
		mw.applySQLRewrite(rewritten, fmt.Sprintf(tr("已按 %s 过滤"), colName))
	}, mw.window)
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
	colName := res.Columns[col].Name
	currentSQL := mw.editor.Text

	clipboard := mw.window.Clipboard()

	menu := fyne.NewMenu("",
		fyne.NewMenuItem(tr("复制单元格"), func() {
			clipboard.SetContent(cellVal)
		}),
		fyne.NewMenuItem(tr("复制为 SQL 字面量"), func() {
			clipboard.SetContent(sqlLiteral(res.Rows[row][col]))
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(tr("复制整行 (TSV)"), func() {
			clipboard.SetContent(rowTSV)
		}),
		fyne.NewMenuItem(tr("复制整行 (INSERT)"), func() {
			clipboard.SetContent(insertSQL)
		}),
		fyne.NewMenuItem(tr("复制此列全部值"), func() {
			var vals []string
			for _, r := range res.Rows {
				if col < len(r) {
					vals = append(vals, cellToString(r[col]))
				}
			}
			clipboard.SetContent(strings.Join(vals, "\n"))
			mw.status.SetText(fmt.Sprintf(tr("已复制 %d 个值"), len(vals)))
		}),
		fyne.NewMenuItem(tr("复制此列去重值"), func() {
			seen := make(map[string]bool)
			var vals []string
			for _, r := range res.Rows {
				if col < len(r) {
					v := cellToString(r[col])
					if !seen[v] {
						seen[v] = true
						vals = append(vals, v)
					}
				}
			}
			clipboard.SetContent(strings.Join(vals, "\n"))
			mw.status.SetText(fmt.Sprintf(tr("已复制 %d 个去重值"), len(vals)))
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(fmt.Sprintf(tr("按 %s 升序"), colName), func() {
			mw.applySQLRewrite(appendSort(currentSQL, []sortCondition{{Column: colName}}), fmt.Sprintf(tr("已按 %s 升序"), colName))
		}),
		fyne.NewMenuItem(fmt.Sprintf(tr("按 %s 降序"), colName), func() {
			mw.applySQLRewrite(appendSort(currentSQL, []sortCondition{{Column: colName, Desc: true}}), fmt.Sprintf(tr("已按 %s 降序"), colName))
		}),
		fyne.NewMenuItem(tr("按此值过滤..."), func() {
			mw.showFilterDialog(colName, res.Rows[row][col], currentSQL)
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(tr("隐藏此列"), func() {
			if !mw.resultTable.ToggleColumnHidden(col) {
				dialog.ShowInformation(tr("提示"), tr("至少需要保留一列可见"), mw.window)
			}
		}),
		fyne.NewMenuItem(tr("改写 SQL 删除此列"), func() {
			dialog.ShowConfirm(tr("改写 SQL"), fmt.Sprintf(tr("从 SELECT 投影中删除列 %q 并重新执行？"), colName), func(ok bool) {
				if !ok {
					return
				}
				// 简化实现：在 SELECT 后显式列出除该列外的可见列
				var names []string
				for ci, c := range res.Columns {
					if ci != col {
						names = append(names, quoteColumn(c.Name))
					}
				}
				rewritten := rewriteSelectProjection(currentSQL, names)
				mw.applySQLRewrite(rewritten, fmt.Sprintf(tr("已从 SQL 删除列 %s"), colName))
			}, mw.window)
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(fmt.Sprintf(tr("在编辑器生成 UPDATE（%s）"), colName), func() {
			var whereParts []string
			for ci, cv := range res.Rows[row] {
				whereParts = append(whereParts, fmt.Sprintf("`%s` = %s", res.Columns[ci].Name, sqlLiteral(cv)))
			}
			sql := fmt.Sprintf(tr("ALTER TABLE `%s` UPDATE `%s` = <新值> WHERE %s"), tableName, colName, strings.Join(whereParts, " AND "))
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

func (mw *MainWindow) onRenameTab() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	entry := widget.NewEntry()
	entry.SetText(mw.tabs[mw.activeIdx].Title)
	dialog.ShowForm(tr("重命名标签"), tr("保存"), tr("取消"), []*widget.FormItem{
		{Text: tr("标题"), Widget: entry},
	}, func(ok bool) {
		if !ok || entry.Text == "" {
			return
		}
		mw.tabs[mw.activeIdx].Title = entry.Text
		mw.refreshAppTabs()
		mw.saveTabs()
	}, mw.window)
}

func (mw *MainWindow) onCloseTab() {
	if len(mw.tabs) <= 1 {
		dialog.ShowInformation(tr("提示"), tr("至少需要保留一个标签"), mw.window)
		return
	}
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	if tab.QueryID != "" {
		Backend().CancelQuery(tab.QueryID)
	}
	mw.tabs = append(mw.tabs[:mw.activeIdx], mw.tabs[mw.activeIdx+1:]...)
	mw.tabItems = append(mw.tabItems[:mw.activeIdx], mw.tabItems[mw.activeIdx+1:]...)
	if mw.activeIdx >= len(mw.tabs) {
		mw.activeIdx = len(mw.tabs) - 1
	}
	mw.refreshAppTabs()
	mw.appTabs.SelectIndex(mw.activeIdx)
	mw.restoreActiveTab()
	mw.saveTabs()
}

func (mw *MainWindow) onTabSelected(idx int) {
	if idx == mw.activeIdx {
		return
	}
	mw.saveEditorState() // 离开前保存 SQL + 滚动 + 光标
	mw.activeIdx = idx
	mw.restoreActiveTab()
	mw.saveTabs()
}

// saveEditorState 保存当前标签的编辑器状态。
func (mw *MainWindow) saveEditorState() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	tab.SQL = mw.editor.Text
	tab.ScrollOffset = mw.editor.ScrollOffset()
	tab.CursorOffset = mw.editor.CursorOffset()
}

func (mw *MainWindow) restoreActiveTab() {
	if mw.activeIdx < 0 || mw.activeIdx >= len(mw.tabs) {
		return
	}
	tab := mw.tabs[mw.activeIdx]
	mw.editor.SetText(tab.SQL)
	mw.editor.SetScrollOffset(tab.ScrollOffset)
	mw.editor.SetCursorOffset(tab.CursorOffset)
	if tab.Result != nil {
		mw.resultTable.SetResult(tab.Result)
		mw.status.SetText(fmt.Sprintf(tr("耗时 %.1fms  行数 %d"), tab.Result.ElapsedMs, len(tab.Result.Rows)))
	} else {
		mw.resultTable.Clear()
		mw.status.SetText(tr("就绪"))
	}
}

func (mw *MainWindow) loadTabs() {
	tf, err := Backend().GetTabs()
	if err != nil || len(tf.Tabs) == 0 {
		mw.tabs = []*QueryTab{NewQueryTab(tr("-- Ctrl+Enter 执行查询\nSELECT 1"))}
		mw.activeIdx = 0
		return
	}
	mw.tabs, mw.activeIdx = tabsFromConfig(tf)
	if mw.activeIdx >= len(mw.tabs) {
		mw.activeIdx = 0
	}
}

func (mw *MainWindow) saveTabs() {
	mw.saveEditorState()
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
	confirm := dialog.NewConfirm(tr("清空编辑器"), tr("确定要清空当前 SQL 吗？"), func(ok bool) {
		if ok {
			mw.editor.SetText("")
		}
	}, mw.window)
	confirm.SetConfirmText(tr("清空"))
	confirm.SetDismissText(tr("取消"))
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