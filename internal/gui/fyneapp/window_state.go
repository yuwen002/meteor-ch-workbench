package fyneapp

import (
	"time"

	"fyne.io/fyne/v2"
)

// WindowStateTracker 把窗口状态的读写委托给 main.go（最终落到 settings.json）。
type WindowStateTracker struct {
	LastNormalSize    func() fyne.Size
	SetLastNormalSize func(fyne.Size)
	Save              func(state WindowState)
	// StartMaximized 表示当前进程启动时就是要恢复成最大化/全屏，
	// 此时应跳过「进入最大化=记录普通尺寸」的判定，避免把最大化尺寸误记成普通尺寸。
	StartMaximized  bool
	StartFullscreen bool
}

// WindowState 是退出时需要记忆的窗口形态。
type WindowState struct {
	Maximized  bool
	Fullscreen bool
	NormalSize fyne.Size
}

// SetWindowStateTracker 注册窗口状态记录器，退出时保存最大化/全屏状态与普通窗口尺寸。
// Fyne 没有全屏与最大化变化的回调，这里用与布局监听同频的轮询识别形态切换：
// 切入最大化/全屏时记下切换前的尺寸作为普通窗口尺寸，切回时把它还原回去。
func (mw *MainWindow) SetWindowStateTracker(t *WindowStateTracker) {
	mw.windowState = t
	if t == nil {
		return
	}
	stop := make(chan struct{})
	mw.windowStateStop = stop
	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()
		// 启动时若需恢复成最大化/全屏，窗口要等首帧后才真正切换。
		// 先等目标形态就位，再开始比对，否则会把过渡态的中间尺寸误当成普通尺寸。
		if t.StartMaximized || t.StartFullscreen {
			for {
				select {
				case <-stop:
					return
				case <-ticker.C:
					if mw.matchesStartState(t) {
						goto watch
					}
				}
			}
		}
	watch:
		lastFull := mw.window.FullScreen()
		lastMax := mw.isMaximized()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				isFull := mw.window.FullScreen()
				isMax := mw.isMaximized()

				if isFull != lastFull {
					lastFull = isFull
					if isFull {
						// 进入全屏：此刻的画布尺寸仍是切换前的窗口尺寸。
						mw.rememberNormalSize()
						continue
					}
					mw.restoreNormalSize()
					continue
				}
				if isMax != lastMax {
					lastMax = isMax
					if isMax {
						mw.rememberNormalSize()
						continue
					}
					mw.restoreNormalSize()
				}
			}
		}
	}()
}

// isMaximized 判断窗口是否处于系统最大化态（区别于 Fyne 独占全屏）。
func (mw *MainWindow) isMaximized() bool {
	return IsMaximized(mw.window)
}

// matchesStartState 判断窗口是否已进入启动时要恢复的目标形态。
func (mw *MainWindow) matchesStartState(t *WindowStateTracker) bool {
	if t.StartFullscreen {
		return mw.window.FullScreen()
	}
	return mw.isMaximized()
}

func (mw *MainWindow) rememberNormalSize() {
	if t := mw.windowState; t != nil && t.SetLastNormalSize != nil {
		if size := mw.window.Canvas().Size(); size.Width > 0 && size.Height > 0 {
			t.SetLastNormalSize(size)
		}
	}
}

func (mw *MainWindow) restoreNormalSize() {
	if t := mw.windowState; t != nil && t.LastNormalSize != nil {
		if normal := t.LastNormalSize(); normal.Width > 0 && normal.Height > 0 {
			mw.window.Resize(normal)
		}
	}
}

// saveWindowState 读取当前形态与普通窗口尺寸并交给外部保存（退出前调用）。
func (mw *MainWindow) saveWindowState() {
	if mw.windowState == nil || mw.windowState.Save == nil {
		return
	}
	full := mw.window.FullScreen()
	max := mw.isMaximized()
	normal := mw.window.Canvas().Size()
	if t := mw.windowState; (full || max) && t.LastNormalSize != nil {
		if last := t.LastNormalSize(); last.Width > 0 && last.Height > 0 {
			normal = last
		}
	}
	if normal.Width <= 0 || normal.Height <= 0 {
		return
	}
	mw.windowState.Save(WindowState{Maximized: max, Fullscreen: full, NormalSize: normal})
}
