package fyneapp

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const maxTabTitleRunes = 18

func truncateTabTitle(title string) string {
	runes := []rune(title)
	if len(runes) <= maxTabTitleRunes {
		return title
	}
	return string(runes[:maxTabTitleRunes-1]) + "…"
}

type tabBarButton struct {
	widget.BaseWidget

	title    string
	display  string
	selected bool
	hovered  bool

	onTap       func()
	onSecondary func(*fyne.PointEvent)
	onClose     func()

	bg      *canvas.Rectangle
	label   *widget.Label
	close   *canvas.Text
	content *fyne.Container
}

const tabCloseHitWidth = 22

func newTabBarButton(title string, onTap func(), onSecondary func(*fyne.PointEvent), onClose func()) *tabBarButton {
	b := &tabBarButton{
		title:       title,
		display:     truncateTabTitle(title),
		onTap:       onTap,
		onSecondary: onSecondary,
		onClose:     onClose,
	}
	b.ExtendBaseWidget(b)
	b.buildUI()
	return b
}

func (b *tabBarButton) buildUI() {
	th := b.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()

	b.bg = canvas.NewRectangle(th.Color(theme.ColorNameInputBackground, v))
	b.bg.CornerRadius = th.Size(theme.SizeNameSelectionRadius)

	b.label = widget.NewLabelWithStyle(b.display, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	b.close = canvas.NewText("×", theme.ForegroundColor())
	b.close.TextSize = th.Size(theme.SizeNameText) * 1.6
	b.close.Hidden = true

	inner := container.NewHBox(b.label, b.close)
	b.content = container.NewStack(b.bg, container.NewPadded(inner))
}

func (b *tabBarButton) SetTitle(t string) {
	if b.title == t {
		return
	}
	b.title = t
	b.display = truncateTabTitle(t)
	b.label.SetText(b.display)
}

func (b *tabBarButton) SetSelected(v bool) {
	b.selected = v
	b.applyStyle()
}

func (b *tabBarButton) applyStyle() {
	th := b.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()

	b.label.Importance = widget.MediumImportance
	if b.selected {
		b.bg.FillColor = th.Color(theme.ColorNameSelection, v)
	} else if b.hovered {
		b.bg.FillColor = th.Color(theme.ColorNameHover, v)
	} else {
		b.bg.FillColor = th.Color(theme.ColorNameInputBackground, v)
	}

	b.close.Hidden = !b.hovered

	b.bg.Refresh()
	b.label.Refresh()
	b.close.Refresh()
}

func (b *tabBarButton) Tapped(e *fyne.PointEvent) {
	if b.hovered && b.onClose != nil && e.Position.X >= b.Size().Width-tabCloseHitWidth {
		b.onClose()
		return
	}
	if b.onTap != nil {
		b.onTap()
	}
}

func (b *tabBarButton) SecondaryTapped(e *fyne.PointEvent) {
	if b.onSecondary != nil {
		b.onSecondary(e)
	}
}

func (b *tabBarButton) MouseIn(e *desktop.MouseEvent) {
	b.hovered = true
	b.applyStyle()
}

func (b *tabBarButton) MouseOut() {
	b.hovered = false
	b.applyStyle()
}

func (b *tabBarButton) MouseMoved(*desktop.MouseEvent) {}

func (b *tabBarButton) MouseDown(e *desktop.MouseEvent) {
	if e.Button == desktop.RightMouseButton && b.onSecondary != nil {
		b.onSecondary(&e.PointEvent)
	}
}

func (b *tabBarButton) MouseUp(*desktop.MouseEvent) {}

func (b *tabBarButton) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	b.applyStyle()
	return widget.NewSimpleRenderer(b.content)
}

type CustomTabBar struct {
	widget.BaseWidget

	items []*tabItemData
	box   *fyne.Container

	activeIdx int

	onSelected    func(int)
	onClose       func(int)
	onRename      func(int)
	onCloseOther  func(int)
	onCloseLeft   func(int)
	onCloseRight  func(int)
	onNew         func()

	newBtn *widget.Button
}

func newCustomTabBar() *CustomTabBar {
	tb := &CustomTabBar{
		activeIdx: -1,
		box:       container.NewHBox(),
	}
	tb.ExtendBaseWidget(tb)
	return tb
}

func (tb *CustomTabBar) SetItems(items []*tabItemData, activeIdx int) {
	tb.items = items
	tb.activeIdx = activeIdx
	tb.Refresh()
}

func (tb *CustomTabBar) SelectIndex(idx int) {
	if idx < 0 || idx >= len(tb.items) || idx == tb.activeIdx {
		return
	}
	tb.activeIdx = idx
	tb.Refresh()
	if tb.onSelected != nil {
		tb.onSelected(idx)
	}
}

func (tb *CustomTabBar) CreateRenderer() fyne.WidgetRenderer {
	tb.ExtendBaseWidget(tb)
	tb.rebuild()
	return widget.NewSimpleRenderer(container.NewPadded(tb.box))
}

func (tb *CustomTabBar) Refresh() {
	tb.rebuild()
	tb.BaseWidget.Refresh()
}

func (tb *CustomTabBar) rebuild() {
	if tb.box == nil {
		return
	}

	children := make([]fyne.CanvasObject, 0, len(tb.items))
	for i, ti := range tb.items {
		idx := i
		title := ti.tab.Title
		if ti.tab.Executing {
			title = "... " + title
		}
		btn := newTabBarButton(title,
			func() { tb.SelectIndex(idx) },
			func(e *fyne.PointEvent) { tb.showContextMenu(idx, e) },
			func() {
				if tb.onClose != nil {
					tb.onClose(idx)
				}
			},
		)
		btn.SetSelected(i == tb.activeIdx)
		children = append(children, btn)
	}
	if tb.onNew != nil {
		if tb.newBtn == nil {
			tb.newBtn = widget.NewButtonWithIcon("", theme.ContentAddIcon(), func() {
				if tb.onNew != nil {
					tb.onNew()
				}
			})
			tb.newBtn.Importance = widget.LowImportance
		}
		children = append(children, tb.newBtn)
	}
	tb.box.Objects = children
	tb.box.Refresh()
}

func (tb *CustomTabBar) showContextMenu(idx int, e *fyne.PointEvent) {
	if idx < 0 || idx >= len(tb.items) {
		return
	}
	btn := tb.box.Objects[idx].(*tabBarButton)
	menu := fyne.NewMenu("",
		fyne.NewMenuItem(tr("重命名"), func() {
			if tb.onRename != nil {
				tb.onRename(idx)
			}
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(tr("关闭"), func() {
			if tb.onClose != nil {
				tb.onClose(idx)
			}
		}),
	)
	if len(tb.items) > 1 {
		menu.Items = append(menu.Items,
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(tr("关闭其他"), func() {
				if tb.onCloseOther != nil {
					tb.onCloseOther(idx)
				}
			}),
		)
	}
	if idx > 0 {
		menu.Items = append(menu.Items,
			fyne.NewMenuItem(tr("关闭左侧"), func() {
				if tb.onCloseLeft != nil {
					tb.onCloseLeft(idx)
				}
			}),
		)
	}
	if idx < len(tb.items)-1 {
		menu.Items = append(menu.Items,
			fyne.NewMenuItem(tr("关闭右侧"), func() {
				if tb.onCloseRight != nil {
					tb.onCloseRight(idx)
				}
			}),
		)
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(btn).Add(e.Position)
	c := fyne.CurrentApp().Driver().CanvasForObject(btn)
	widget.ShowPopUpMenuAtPosition(menu, c, pos)
}