package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/lang"
	"github.com/go-gl/glfw/v3.4/glfw"

	fyneui "github.com/yuwen002/meteor-ch-workbench/internal/gui/fyneapp"
)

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
