package fyneapp

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// showToast 在窗口底部短暂显示一条提示（1.5 秒后自动消失）。
// 供复制成功、导出完成等轻量操作反馈使用，不打断当前操作。
func (mw *MainWindow) showToast(message string) {
	fyne.Do(func() {
		if mw.toastPopup != nil {
			mw.toastPopup.Hide()
			mw.toastPopup = nil
		}
		canvas := mw.window.Canvas()
		if canvas == nil {
			return
		}
		label := widget.NewLabel(message)
		box := container.NewHBox(label)
		pad := fyne.NewSize(24, 12)
		popup := widget.NewPopUp(box, canvas)
		size := box.MinSize().Add(pad)
		popup.Resize(size)
		canvasSize := canvas.Size()
		x := (canvasSize.Width - size.Width) / 2
		y := canvasSize.Height - size.Height - 24
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		popup.ShowAtPosition(fyne.NewPos(x, y))
		mw.toastPopup = popup
		time.AfterFunc(1500*time.Millisecond, func() {
			fyne.Do(func() {
				if mw.toastPopup == popup {
					popup.Hide()
					mw.toastPopup = nil
				}
			})
		})
	})
}

// showInlineError 在结果区内联展示 SQL 错误：提炼 Code + 一句话原因，原文默认折叠。
func (mw *MainWindow) showInlineError(raw string) {
	if mw.errorPanel == nil {
		return
	}
	mw.lastError = raw
	mw.errorExpanded = false
	mw.errorSummary.SetText(summarizeSQLError(raw))
	mw.errorDetails.SetText(raw)
	mw.errorDetails.Hide()
	mw.errorToggleBtn.SetText(tr("展开原文"))
	mw.errorVisible = true
	mw.emptyState.Hide()
	mw.errorPanel.Show()
	mw.errorPanel.Refresh()
}

// hideInlineError 隐藏内联错误面板（查询成功或开始前调用）。
func (mw *MainWindow) hideInlineError() {
	if mw.errorPanel == nil || !mw.errorVisible {
		return
	}
	mw.errorVisible = false
	mw.errorPanel.Hide()
}

// updateEmptyState 根据当前结果与搜索状态显示空态提示。
func (mw *MainWindow) updateEmptyState() {
	if mw.errorVisible {
		mw.emptyState.Hide()
		return
	}
	if mw.emptyState == nil || mw.resultTable == nil {
		return
	}
	res := mw.resultTable.Result()
	show := res != nil && len(res.Columns) > 0 && mw.resultTable.FilteredRowCount() == 0
	if !show {
		mw.emptyState.Hide()
		return
	}
	if mw.resultTable.SearchText() != "" {
		mw.emptyLabel.SetText(fmt.Sprintf(tr("没有匹配「%s」的行"), mw.resultTable.SearchText()))
		mw.emptyAction.SetText(tr("清除筛选"))
		mw.emptyAction.Show()
	} else {
		mw.emptyLabel.SetText(fmt.Sprintf(tr("查询完成，0 行\n该表暂无数据\n列数 %d · 耗时 %.1fms"),
			len(res.Columns), res.ElapsedMs))
		mw.emptyAction.Hide()
	}
	mw.emptyState.Show()
	mw.emptyState.Refresh()
}

// startRefreshCountdown 启动每秒更新的倒计时显示。
func (mw *MainWindow) startRefreshCountdown() {
	if mw.refreshCountdownStop != nil {
		close(mw.refreshCountdownStop)
		mw.refreshCountdownStop = nil
	}
	stop := make(chan struct{})
	mw.refreshCountdownStop = stop
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				fyne.Do(mw.updateRefreshCountdownLabel)
			}
		}
	}()
	mw.updateRefreshCountdownLabel()
}

// stopRefreshCountdown 停止倒计时并隐藏标签。
func (mw *MainWindow) stopRefreshCountdown() {
	if mw.refreshCountdownStop != nil {
		close(mw.refreshCountdownStop)
		mw.refreshCountdownStop = nil
	}
	mw.updateRefreshCountdownLabel()
}

// updateRefreshCountdownLabel 刷新「下次刷新 Ns」标签。
func (mw *MainWindow) updateRefreshCountdownLabel() {
	if mw.refreshCountdown == nil {
		return
	}
	if mw.refreshIntervalSec <= 0 || mw.refreshDeadline.IsZero() {
		mw.refreshCountdown.SetText("")
		mw.refreshCountdown.Hide()
		return
	}
	sec := int(time.Until(mw.refreshDeadline).Seconds())
	if sec < 0 {
		sec = 0
	}
	mw.refreshCountdown.SetText(fmt.Sprintf(tr("下次刷新 %ds"), sec))
	mw.refreshCountdown.Show()
}
