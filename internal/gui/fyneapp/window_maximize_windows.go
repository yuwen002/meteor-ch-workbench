//go:build windows

package fyneapp

import (
	"syscall"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// ShowWindow 的窗口状态常量。
const (
	swMaximize = 3 // SW_MAXIMIZE
	swRestore  = 9 // SW_RESTORE
)

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	procShowWindow = user32.NewProc("ShowWindow")
	procIsZoomed   = user32.NewProc("IsZoomed")
)

// nativeHandle 取出窗口底层的 HWND。Fyne 在 Windows 上通过 driver.NativeWindow 暴露原生窗口。
func nativeHandle(w fyne.Window) uintptr {
	native, ok := w.(driver.NativeWindow)
	if !ok {
		return 0
	}
	var hwnd uintptr
	native.RunNative(func(ctx any) {
		if c, ok := ctx.(driver.WindowsWindowContext); ok {
			hwnd = c.HWND
		}
	})
	return hwnd
}

// IsMaximized 判断窗口是否处于系统最大化状态（任务栏仍可见的那种，区别于 Fyne 独占全屏）。
func IsMaximized(w fyne.Window) bool {
	if w == nil || w.FullScreen() {
		return false
	}
	hwnd := nativeHandle(w)
	if hwnd == 0 {
		return false
	}
	ret, _, _ := procIsZoomed.Call(hwnd)
	return ret != 0
}

// MaximizeWindow 让窗口真正进入系统最大化态：
// 调用 Win32 的 ShowWindow(SW_MAXIMIZE)，而不只是把窗口 Resize 到工作区大小。
// 区别在于后者不会贴上屏幕边缘、也不带系统的最大化停靠行为，重启后用户会感知为「没最大化」。
func MaximizeWindow(w fyne.Window) {
	hwnd := nativeHandle(w)
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, swMaximize)
}

// RestoreWindow 把最大化的窗口还原成普通窗口。
func RestoreWindow(w fyne.Window) {
	hwnd := nativeHandle(w)
	if hwnd == 0 {
		return
	}
	procShowWindow.Call(hwnd, swRestore)
}
