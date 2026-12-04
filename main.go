package main

import (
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
	f.Lifecycle().SetOnStopped(func() {
		fyneui.Shutdown()
	})

	w := f.NewWindow("Meteor CH Workbench")
	w.SetIcon(appIcon)
	w.Resize(initialWindowSize(f))
	mw := fyneui.NewMainWindow(w)
	w.SetContent(mw.CanvasObject())
	w.CenterOnScreen()
	w.ShowAndRun()
}

const (
	baseWindowWidth  = 1024
	baseWindowHeight = 640
	minWindowWidth   = 800
	minWindowHeight  = 500
	windowFillRatio  = 0.85
)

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