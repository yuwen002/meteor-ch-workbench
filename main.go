package main

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/lang"
	"github.com/go-gl/glfw/v3.4/glfw"

	fyneui "github.com/yuwen002/meteor-ch-workbench/internal/gui/fyneapp"
)

const appIconSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256"><rect x="8" y="8" width="240" height="240" rx="52" ry="52" fill="#172A4A"/><rect x="8" y="8" width="240" height="240" rx="52" ry="52" fill="none" stroke="#3FD6FF" stroke-opacity="0.35" stroke-width="6"/><path d="M150 28 L74 142 L120 142 L98 228 L184 108 L136 108 Z" fill="#3FD6FF"/><ellipse cx="52" cy="52" rx="10" ry="10" fill="#3FD6FF" fill-opacity="0.85"/><ellipse cx="204" cy="196" rx="8" ry="8" fill="#3FD6FF" fill-opacity="0.6"/><ellipse cx="196" cy="40" rx="6" ry="6" fill="#3FD6FF" fill-opacity="0.45"/></svg>`

var appIcon fyne.Resource = fyne.NewStaticResource("appicon.svg", []byte(appIconSVG))

func main() {
	zhHans := []byte(`{
		"(Select one)": "(请选择一项)",
		"(Select All)": "全选"
	}`)
	_ = lang.AddTranslationsForLocale(zhHans, fyne.Locale("zh-Hans"))
	_ = lang.AddTranslationsForLocale(zhHans, fyne.Locale("zh_Hans"))
	_ = lang.AddTranslationsForLocale(zhHans, fyne.Locale("zh"))

	f := app.NewWithID("meteor-ch-workbench")
	// 全局字号收敛：Fyne 默认正文 14 偏大，密集的 SQL/表格界面放宽视图更合适。
	fyneui.ApplyFontScale(f)
	f.Lifecycle().SetOnStopped(func() {
		fyneui.Shutdown()
	})

	w := f.NewWindow("Meteor CH Workbench")
	w.SetIcon(appIcon)
	// 恢复上次退出时的窗口状态：尺寸、最大化、全屏。
	restoreWindowState(w)
	var lastNormalSize fyne.Size
	savedFullscreen, savedMaximized := false, false
	if settings, err := fyneui.Backend().GetSettings(); err == nil {
		lastNormalSize = fyne.NewSize(float32(settings.WindowWidth), float32(settings.WindowHeight))
		savedFullscreen = settings.WindowFullscreen
		savedMaximized = settings.WindowMaximized
	}
	if savedFullscreen {
		fyne.Do(func() { w.SetFullScreen(true) })
	}
	mw := fyneui.NewMainWindow(w)
	mw.SetWindowStateTracker(&fyneui.WindowStateTracker{
		LastNormalSize:    func() fyne.Size { return lastNormalSize },
		SetLastNormalSize: func(s fyne.Size) { lastNormalSize = s },
		Save:              saveWindowState,
		StartMaximized:    savedMaximized,
		StartFullscreen:   savedFullscreen,
	})
	w.SetContent(mw.CanvasObject())
	if !savedFullscreen {
		if savedMaximized {
			restoreMaximized(w)
		} else {
			restoreWindowCenter(w)
		}
	}
	w.ShowAndRun()
}

const (
	baseWindowWidth  = 1024
	baseWindowHeight = 640
	minWindowWidth   = 800
	minWindowHeight  = 500
	windowFillRatio  = 0.85
)

// restoreWindowState 用 settings.json 记录的窗口尺寸初始化主窗口，未记录时退回自适应尺寸。
func restoreWindowState(w fyne.Window) {
	settings, err := fyneui.Backend().GetSettings()
	if err == nil && settings.WindowWidth > 0 && settings.WindowHeight > 0 {
		w.Resize(fyne.NewSize(float32(settings.WindowWidth), float32(settings.WindowHeight)))
		return
	}
	w.Resize(initialWindowSize(fyne.CurrentApp()))
}

// saveWindowState 退出前把当前窗口形态与普通窗口尺寸写回 settings.json。
func saveWindowState(state fyneui.WindowState) {
	settings, err := fyneui.Backend().GetSettings()
	if err != nil {
		return
	}
	settings.WindowMaximized = state.Maximized
	settings.WindowFullscreen = state.Fullscreen
	if state.NormalSize.Width > 0 && state.NormalSize.Height > 0 {
		settings.WindowWidth = float64(state.NormalSize.Width)
		settings.WindowHeight = float64(state.NormalSize.Height)
	}
	_, _ = fyneui.Backend().SaveSettings(settings)
}

// restoreMaximized 在启动时把窗口恢复成系统最大化态。
// 必须等首帧创建完成、拿到 HWND 后才调 ShowWindow，所以先延迟一拍再执行；
// 只 Resize 到工作区大小是不行的——那样窗口不会被系统的最大化停靠逻辑接管。
func restoreMaximized(w fyne.Window) {
	attempts := 0
	var tick func()
	tick = func() {
		if fyneui.IsMaximized(w) || attempts >= maximizedRestoreAttempts {
			return
		}
		attempts++
		fyneui.MaximizeWindow(w)
		time.AfterFunc(100*time.Millisecond, func() { fyne.Do(tick) })
	}
	time.AfterFunc(100*time.Millisecond, func() { fyne.Do(tick) })
}

const maximizedRestoreAttempts = 10

// restoreWindowCenter 恢复普通窗口时把窗口居中，避免出现在左上角。
func restoreWindowCenter(w fyne.Window) {
	time.AfterFunc(80*time.Millisecond, func() {
		fyne.Do(func() { w.CenterOnScreen() })
	})
}

func initialWindowSize(f fyne.App) fyne.Size {
	width, height := float32(baseWindowWidth), float32(baseWindowHeight)
	if area := fyneWindowArea(); area.Width > 0 && area.Height > 0 {
		if w := area.Width * windowFillRatio; w > width {
			width = w
		}
		if h := area.Height * windowFillRatio; h > height {
			height = h
		}
	}
	if width < minWindowWidth {
		width = minWindowWidth
	}
	if height < minWindowHeight {
		height = minWindowHeight
	}
	return fyne.NewSize(width, height)
}

func fyneWindowArea() fyne.Size {
	initGLFW()
	monitor := glfw.GetPrimaryMonitor()
	if monitor == nil {
		return fyne.Size{}
	}
	_, _, width, height := monitor.GetWorkarea()
	scaleX, _ := monitor.GetContentScale()
	if scaleX <= 0 {
		scaleX = 1
	}
	return fyne.NewSize(float32(width)/scaleX, float32(height)/scaleX)
}

func initGLFW() {
	if err := glfw.Init(); err != nil {
		return
	}
}
