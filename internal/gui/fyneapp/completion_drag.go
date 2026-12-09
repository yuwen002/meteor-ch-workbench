package fyneapp

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// popupDragHandle 是浮层顶部的通用拖拽条：按住即可拖动整个浮层，并把它约束在窗口内。
// getPopup 延迟取得浮层实例，避免「手柄先于浮层创建」的初始化顺序问题。
type popupDragHandle struct {
	widget.BaseWidget
	label    *widget.Label
	canvas   fyne.Canvas
	getPopup func() *widget.PopUp
}

func newPopupDragHandle(title string, canvas fyne.Canvas, getPopup func() *widget.PopUp) *popupDragHandle {
	h := &popupDragHandle{
		label:    widget.NewLabel("⠿ " + title),
		canvas:   canvas,
		getPopup: getPopup,
	}
	h.label.TextStyle = fyne.TextStyle{Italic: true}
	h.ExtendBaseWidget(h)
	return h
}

func (h *popupDragHandle) Dragged(e *fyne.DragEvent) {
	popup := h.getPopup()
	if popup == nil || h.canvas == nil {
		return
	}
	pos := popup.Position()
	x := pos.X + e.Dragged.DX
	y := pos.Y + e.Dragged.DY
	size := popup.Size()
	cs := h.canvas.Size()
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if cs.Width > 0 && x+size.Width > cs.Width {
		x = cs.Width - size.Width
	}
	if cs.Height > 0 && y+size.Height > cs.Height {
		y = cs.Height - size.Height
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	popup.Move(fyne.NewPos(x, y))
}

func (h *popupDragHandle) DragEnd() {}

func (h *popupDragHandle) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(h.label)
}

// newCompletionDragHandle 为补全浮层构建拖拽手柄，保持原有调用签名。
func newCompletionDragHandle(e *sqlEditor) *popupDragHandle {
	canvas := fyne.CurrentApp().Driver().CanvasForObject(e.Entry)
	return newPopupDragHandle(tr("拖动补全浮层"), canvas, func() *widget.PopUp { return e.popup })
}

// newDraggablePopup 用给定内容构建一个可拖拽浮层，标题栏可拖动并约束在窗口内。
// 调用方负责设置尺寸、显示位置与关闭逻辑；返回浮层与已附加拖拽手柄的内容容器。
func newDraggablePopup(title string, canvas fyne.Canvas, body fyne.CanvasObject) (*widget.PopUp, *fyne.Container) {
	var popup *widget.PopUp
	handle := newPopupDragHandle(title, canvas, func() *widget.PopUp { return popup })
	content := container.NewBorder(handle, nil, nil, nil, body)
	popup = widget.NewPopUp(content, canvas)
	return popup, content
}

// showDraggableSQLPopup 弹出一个可拖拽的 SQL 浮层（用于「查看 SQL」等）。
// 浮层居中显示，标题栏可拖动并约束在窗口内；非模态，不打断当前操作。
func (mw *MainWindow) showDraggableSQLPopup(title, content string, actions fyne.CanvasObject) {
	canvas := mw.window.Canvas()
	if canvas == nil {
		return
	}
	var popup *widget.PopUp
	handle := newPopupDragHandle(title, canvas, func() *widget.PopUp { return popup })
	code := widget.NewLabel(content)
	code.Wrapping = fyne.TextWrapWord
	code.TextStyle = fyne.TextStyle{Monospace: true}
	closeBtn := widget.NewButton(tr("关闭"), func() {
		if popup != nil {
			popup.Hide()
		}
	})
	var bottom fyne.CanvasObject = closeBtn
	if actions != nil {
		bottom = container.NewHBox(actions, closeBtn)
	}
	popupContent := container.NewBorder(handle, bottom, nil, nil, container.NewScroll(code))
	popup = widget.NewPopUp(popupContent, canvas)
	popup.Resize(fyne.NewSize(560, 300))
	cs := canvas.Size()
	ps := popup.Size()
	x := (cs.Width - ps.Width) / 2
	y := (cs.Height - ps.Height) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	popup.ShowAtPosition(fyne.NewPos(x, y))
}
