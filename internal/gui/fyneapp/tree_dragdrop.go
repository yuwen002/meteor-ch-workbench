package fyneapp

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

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
