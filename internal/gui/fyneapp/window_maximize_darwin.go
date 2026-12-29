//go:build darwin

package fyneapp

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#import <Cocoa/Cocoa.h>

static bool windowIsZoomed(void *handle) {
	NSWindow *win = (NSWindow *)handle;
	if (win == nil) {
		return false;
	}
	return [win isZoomed];
}

static void windowZoom(void *handle) {
	NSWindow *win = (NSWindow *)handle;
	if (win == nil) {
		return;
	}
	[win zoom:nil];
}

static void windowUnzoom(void *handle) {
	NSWindow *win = (NSWindow *)handle;
	if (win == nil) {
		return;
	}
	if ([win isZoomed]) {
		[win zoom:nil];
	}
}
*/
import "C"

import (
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// nativeHandle 取出窗口底层的 NSWindow 指针。
func nativeHandle(w fyne.Window) uintptr {
	native, ok := w.(driver.NativeWindow)
	if !ok {
		return 0
	}
	var nsWindow uintptr
	native.RunNative(func(ctx any) {
		if c, ok := ctx.(driver.MacWindowContext); ok {
			nsWindow = c.NSWindow
		}
	})
	return nsWindow
}

// IsMaximized 判断窗口是否处于系统放大（zoom）状态，对应绿色按钮的行为。
func IsMaximized(w fyne.Window) bool {
	if w == nil || w.FullScreen() {
		return false
	}
	handle := nativeHandle(w)
	if handle == 0 {
		return false
	}
	return bool(C.windowIsZoomed(unsafe.Pointer(handle)))
}

// MaximizeWindow 触发系统放大（zoom），对应点击标题栏绿色按钮的效果。
func MaximizeWindow(w fyne.Window) {
	handle := nativeHandle(w)
	if handle == 0 {
		return
	}
	C.windowZoom(unsafe.Pointer(handle))
}

// RestoreWindow 把放大状态的窗口还原成普通窗口。
func RestoreWindow(w fyne.Window) {
	handle := nativeHandle(w)
	if handle == 0 {
		return
	}
	C.windowUnzoom(unsafe.Pointer(handle))
}