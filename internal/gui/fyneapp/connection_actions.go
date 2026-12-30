package fyneapp

import (
	"fmt"

	"fyne.io/fyne/v2/dialog"
)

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
		mw.notifyConnError(connID, err)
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
	mw.resetConnErrorHistory(connID)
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
	mw.resetConnErrorHistory(connID)
	mw.setConnState(connID, connStateUnknown)
	if mw.activeConnID == connID {
		mw.setActiveConn("")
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
