package fyneapp

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/yuwen002/meteor-ch-workbench/internal/clickhouse"
)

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
	mw.editor.OnContentChanged = func(text string) {
		mw.syncActiveTabTitle(text)
	}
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
	// 状态文字包含完整错误原文，必须截断且不参与最小宽度计算，
	// 否则错误一长就会把结果区横向撑到窗口外（右上角按钮被挤出屏幕）。
	mw.status.Truncation = fyne.TextTruncateEllipsis
	mw.status.Wrapping = fyne.TextWrapOff
	mw.pageSize = 100
	mw.pageOffset = 0

	mw.resultTable = NewResultTable()
	mw.resultTable.OnCellEdit(mw.onCellEdit)
	mw.resultTable.SetOnRightClick(mw.onResultTableRightClick)

	mw.tabBar = newCustomTabBar()
	mw.tabBar.onSelected = mw.onTabSelected
	mw.tabBar.onClose = mw.closeTabAt
	mw.tabBar.onRename = mw.renameTabAt
	mw.tabBar.onCloseOther = mw.closeOtherTabs
	mw.tabBar.onCloseLeft = mw.closeLeftTabs
	mw.tabBar.onCloseRight = mw.closeRightTabs
	mw.tabBar.onNew = mw.onNewTab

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
	// 只有连接节点显示状态圆点，其余节点默认隐藏；整行底色按分组/连接标识色设置。
	node.SetStatusDot(nil)
	node.SetRowColor(nil)

	switch kind {
	case "root":
		node.SetText(tr("所有连接"))
	case "folder":
		for _, f := range mw.folders {
			if f.ID == parts[0] {
				if mark, ok := parseHexColor(f.Color); ok {
					node.SetStatusDot(mark)
					node.SetRowColor(mark)
				}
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
				// 连接行整行淡色底：连接自身色优先，否则继承分组色（DBeaver 风格）。
				if mark, ok := parseHexColor(mw.connColorHex(c.ID)); ok {
					node.SetRowColor(mark)
				}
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

// refreshTreeNodeColors 在分组/连接颜色变化后重算已缓存树节点的整行淡色底。
func (mw *MainWindow) refreshTreeNodeColors() {
	for _, node := range mw.nodeWidgets {
		if id := node.NodeID(); id != "" {
			mw.renderNodeText(id, node)
		}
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
			mw.notifyConnError(connID, err)
		})
		return
	}

	// 拿到数据库列表即视为连接成功，立即置绿并让数据库子节点出现，
	// 表/视图/集群元数据改为后台加载，避免阻塞连接状态的反馈。
	cache.databases = dbs
	cache.loaded = true
	mw.resetConnErrorHistory(connID)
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
	mw.tabItems = make([]*tabItemData, 0, len(mw.tabs))
	for _, t := range mw.tabs {
		ti := &tabItemData{tab: t}
		mw.tabItems = append(mw.tabItems, ti)
	}
	if mw.activeIdx >= len(mw.tabItems) {
		mw.activeIdx = 0
	}
	mw.tabBar.SetItems(mw.tabItems, mw.activeIdx)
	mw.tabBar.SelectIndex(mw.activeIdx)
}

func (mw *MainWindow) refreshAppTabs() {
	mw.tabBar.SetItems(mw.tabItems, mw.activeIdx)
}

func (mw *MainWindow) refreshSidebar() {
	data, err := Backend().GetAll()
	if err != nil {
		dialog.ShowError(err, mw.window)
		return
	}
	mw.connections = data.Connections
	mw.folders = data.Folders
	// 分组颜色可能刚被修改，连接继承色随之变化，需重新计算执行窗口着色。
	mw.applyConnColor()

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
		mw.setActiveConn(parts[0])
		mw.status.SetText(fmt.Sprintf(tr("已选择连接: %s"), mw.connName(mw.activeConnID)))
		mw.sidebar.Refresh()
	case "tbl", "view":
		mw.setActiveConn(parts[0])
		mw.status.SetText(fmt.Sprintf(tr("已选择: %s.%s（预览中...）"), parts[1], parts[2]))
		mw.scheduleTablePreview(id)
	case "db":
		mw.setActiveConn(parts[0])
		mw.status.SetText(fmt.Sprintf(tr("已选择数据库: %s"), parts[1]))
	}
}

// scheduleTablePreview 单击表/视图后延迟预览 LIMIT 10；双击会在窗口内取消它，避免重复查询。
func (mw *MainWindow) scheduleTablePreview(id widget.TreeNodeID) {
	if mw.previewTimer != nil {
		mw.previewTimer.Stop()
	}
	target := id
	mw.previewTimer = time.AfterFunc(220*time.Millisecond, func() {
		fyne.Do(func() {
			if mw.lastSelectedNode != target {
				return
			}
			kind, parts := parseNodeID(target)
			if (kind != "tbl" && kind != "view") || len(parts) < 3 {
				return
			}
			connID := parts[0]
			dbName := parts[1]
			objName := parts[2]
			mw.openTableInNewTab(connID, dbName, objName)
		})
	})
}

// onTableDoubleClick 双击表/视图节点：在新标签打开 SELECT 查询。
func (mw *MainWindow) onTableDoubleClick(id widget.TreeNodeID) {
	if mw.previewTimer != nil {
		mw.previewTimer.Stop()
		mw.previewTimer = nil
	}
	kind, parts := parseNodeID(id)
	if kind == "cluster_node" && len(parts) >= 3 {
		mw.setActiveConn(parts[0])
		clusterName := parts[1]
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
	mw.openTableInNewTab(parts[0], parts[1], parts[2])
}

func (mw *MainWindow) updateStatus() {
	// 连接切换/标签切换都会走到这里，顺带同步执行窗口的环境标识色。
	mw.applyConnColor()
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
				fyne.NewMenuItem(tr("✏️ 编辑分组 / 颜色"), func() { mw.connDialog.showEditFolder(folderID) }),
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
					mw.setActiveConn(connID)
					mw.editor.SetText(fmt.Sprintf("USE `%s`", dbName))
					mw.status.SetText(fmt.Sprintf("USE `%s`", dbName))
				}),
				fyne.NewMenuItem(tr("查看所有表"), func() {
					mw.setActiveConn(connID)
					mw.editor.SetText(fmt.Sprintf("SHOW TABLES FROM `%s`", dbName))
					mw.onRunQuery()
				}),
				fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem(tr("在此数据库创建表..."), func() {
					mw.setActiveConn(connID)
					mw.showCreateTableDialog(dbName)
				}),
			)
		case "cluster_node":
			if len(parts) < 3 {
				return nil
			}
			connID, clusterName, hostName := parts[0], parts[1], parts[2]
			mw.setActiveConn(connID)
			return fyne.NewMenu("",
				fyne.NewMenuItem(tr("生成 cluster() 查询"), func() {
					mw.editor.SetText(fmt.Sprintf("SELECT * FROM cluster('%s', system.one) LIMIT 100", clusterName))
					mw.showToast(tr("已生成 cluster() 查询"))
				}),
				fyne.NewMenuItem(tr("生成 remote() 查询"), func() {
					mw.editor.SetText(fmt.Sprintf("SELECT * FROM remote('%s', 'system.one') LIMIT 100", hostName))
					mw.showToast(tr("已生成 remote() 查询"))
				}),
			)
		case "tbl":
			connID := parts[0]
			dbName := parts[1]
			tblName := parts[2]
			fullName := fmt.Sprintf("`%s`.`%s`", dbName, tblName)
			return fyne.NewMenu("",
				fyne.NewMenuItem("SELECT * LIMIT 100", func() {
					mw.setActiveConn(connID)
					mw.editor.SetText(fmt.Sprintf("SELECT * FROM %s LIMIT 100", fullName))
					mw.onRunQuery()
				}),
				fyne.NewMenuItem("DESCRIBE TABLE", func() {
					mw.setActiveConn(connID)
					mw.editor.SetText(fmt.Sprintf("DESCRIBE TABLE %s", fullName))
				}),
				fyne.NewMenuItem("SHOW CREATE TABLE", func() {
					mw.setActiveConn(connID)
					mw.editor.SetText(fmt.Sprintf("SHOW CREATE TABLE %s", fullName))
				}),
				fyne.NewMenuItem(tr("编辑表结构..."), func() {
					mw.setActiveConn(connID)
					mw.showEditTableDialog(dbName, tblName)
				}),
				fyne.NewMenuItem("TRUNCATE TABLE ⚠️", func() {
					dlg := dialog.NewConfirm(tr("确认危险操作"),
						fmt.Sprintf(tr("确定要清空表 %s 的全部数据吗？此操作不可恢复！"), fullName),
						func(ok bool) {
							if !ok {
								return
							}
							mw.setActiveConn(connID)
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
							mw.setActiveConn(connID)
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
					mw.setActiveConn(connID)
					mw.editor.SetText(fmt.Sprintf("SELECT * FROM %s LIMIT 100", fullName))
					mw.onRunQuery()
				}),
				fyne.NewMenuItem("DESCRIBE VIEW", func() {
					mw.setActiveConn(connID)
					mw.editor.SetText(fmt.Sprintf("DESCRIBE TABLE %s", fullName))
				}),
				fyne.NewMenuItem("SHOW CREATE VIEW", func() {
					mw.setActiveConn(connID)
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
