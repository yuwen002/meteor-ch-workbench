//go:build !windows && !darwin

package fyneapp

import (
	"fyne.io/fyne/v2"
)

// Linux 等平台没有 Win32 那样统一的最大化原语（X11/Wayland 各桌面环境做法不一），
// 这里用「铺满工作区」模拟最大化，并记住/还原普通尺寸，行为与用户认知一致。
var linuxMaximized bool

// IsMaximized 判断窗口是否处于「铺满工作区」的最大化态。
func IsMaximized(w fyne.Window) bool {
	if w == nil || w.FullScreen() {
		return false
	}
	return linuxMaximized && isMaximizedSize(w.Canvas().Size())
}

// MaximizeWindow 把窗口调整到主显示器工作区大小，模拟系统最大化。
func MaximizeWindow(w fyne.Window) {
	if w == nil {
		return
	}
	area := workAreaSize()
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	linuxMaximized = true
	w.Resize(area)
}

// RestoreWindow 退出模拟最大化状态，实际尺寸由调用方按上次记录的普通尺寸还原。
func RestoreWindow(w fyne.Window) {
	linuxMaximized = false
}
