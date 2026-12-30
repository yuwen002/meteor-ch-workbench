package fyneapp

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	maxTabTitleRunes = 14
	tabScrollStep    = 160
)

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
	tint     color.Color // 当前连接标识色，给标签页铺淡色底（DBeaver 风格）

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
	// 标签给统一的最小宽度，短标题也不至于挤成一条；
	// 注意不能给 Label 设 Truncation，Fyne 会把它的 MinSize 宽度压成单个省略号。
	b.bg.SetMinSize(fyne.NewSize(96, 0))

	b.label = widget.NewLabelWithStyle(b.display, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	b.label.Wrapping = fyne.TextWrapOff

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

func (b *tabBarButton) SetTint(col color.Color) {
	b.tint = col
	b.applyStyle()
}

func (b *tabBarButton) applyStyle() {
	th := b.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()

	b.label.Importance = widget.MediumImportance
	if b.selected {
		if b.tint != nil {
			b.bg.FillColor = blendOnSurface(b.tint, connColorTabAlpha)
		} else {
			b.bg.FillColor = th.Color(theme.ColorNameSelection, v)
		}
	} else if b.hovered {
		b.bg.FillColor = th.Color(theme.ColorNameHover, v)
	} else if b.tint != nil {
		b.bg.FillColor = connColorTint(b.tint)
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

// CustomTabBar 是可横向滚动的自绘标签栏：标签多了不会溢出裁切，
// 左右翻页按钮与「新标签」按钮固定在两侧，始终可见。
type CustomTabBar struct {
	widget.BaseWidget

	items    []*tabItemData
	box      *fyne.Container
	bg       *canvas.Rectangle
	scroller *container.Scroll
	leftBtn  *widget.Button
	rightBtn *widget.Button
	tint     color.Color // 当前连接标识色，整条标签栏铺淡色底

	activeIdx int

	onSelected   func(int)
	onClose      func(int)
	onRename     func(int)
	onCloseOther func(int)
	onCloseLeft  func(int)
	onCloseRight func(int)
	onNew        func()

	newBtn *widget.Button
}

func newCustomTabBar() *CustomTabBar {
	tb := &CustomTabBar{
		activeIdx: -1,
		box:       container.NewHBox(),
		bg:        canvas.NewRectangle(nil),
	}
	tb.scroller = container.NewHScroll(tb.box)
	tb.leftBtn = widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() {
		tb.scrollBy(-tabScrollStep)
	})
	tb.leftBtn.Importance = widget.LowImportance
	tb.rightBtn = widget.NewButtonWithIcon("", theme.NavigateNextIcon(), func() {
		tb.scrollBy(tabScrollStep)
	})
	tb.rightBtn.Importance = widget.LowImportance
	tb.newBtn = widget.NewButtonWithIcon("", theme.ContentAddIcon(), func() {
		if tb.onNew != nil {
			tb.onNew()
		}
	})
	tb.newBtn.Importance = widget.LowImportance
	tb.ExtendBaseWidget(tb)
	tb.leftBtn.Disable()
	tb.rightBtn.Disable()
	return tb
}

// SetTint 按当前连接标识色给整条标签栏与各标签页着色，nil 恢复主题默认。
func (tb *CustomTabBar) SetTint(col color.Color) {
	if tb.tint == col {
		return
	}
	tb.tint = col
	if tb.bg != nil {
		if col == nil {
			tb.bg.FillColor = color.Transparent
		} else {
			tb.bg.FillColor = connColorTint(col)
		}
		tb.bg.Refresh()
	}
	tb.Refresh()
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

// Resize 在布局尺寸变化后重新核定滚动按钮状态与当前标签可见性。
func (tb *CustomTabBar) Resize(size fyne.Size) {
	tb.BaseWidget.Resize(size)
	tb.ensureActiveVisible()
}

func (tb *CustomTabBar) CreateRenderer() fyne.WidgetRenderer {
	tb.ExtendBaseWidget(tb)
	if tb.tint != nil && tb.bg != nil {
		tb.bg.FillColor = connColorTint(tb.tint)
	} else if tb.bg != nil {
		tb.bg.FillColor = color.Transparent
	}
	tb.rebuild()
	right := container.NewHBox(tb.rightBtn, tb.newBtn)
	bar := container.NewBorder(nil, nil, tb.leftBtn, right, tb.scroller)
	return widget.NewSimpleRenderer(container.NewStack(tb.bg, container.NewPadded(bar)))
}

func (tb *CustomTabBar) Refresh() {
	tb.rebuild()
	tb.BaseWidget.Refresh()
	tb.ensureActiveVisible()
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
		btn.SetTint(tb.tint)
		children = append(children, btn)
	}
	tb.box.Objects = children
	tb.box.Refresh()
}

// scrollBy 以固定步长左右滚动标签条，并更新翻页按钮可用状态。
func (tb *CustomTabBar) scrollBy(delta float32) {
	if tb.scroller == nil {
		return
	}
	maxOffset := tb.maxScrollOffset()
	x := tb.scroller.Offset.X + delta
	if x < 0 {
		x = 0
	}
	if x > maxOffset {
		x = maxOffset
	}
	tb.scroller.ScrollToOffset(fyne.NewPos(x, 0))
	tb.updateScrollButtons()
}

func (tb *CustomTabBar) maxScrollOffset() float32 {
	if tb.scroller == nil || tb.box == nil {
		return 0
	}
	return fyne.Max(0, tb.box.MinSize().Width-tb.scroller.Size().Width)
}

func (tb *CustomTabBar) updateScrollButtons() {
	if tb.scroller == nil || tb.leftBtn == nil || tb.rightBtn == nil {
		return
	}
	maxOffset := tb.maxScrollOffset()
	if maxOffset <= 1 {
		tb.leftBtn.Disable()
		tb.rightBtn.Disable()
		return
	}
	if tb.scroller.Offset.X <= 1 {
		tb.leftBtn.Disable()
	} else {
		tb.leftBtn.Enable()
	}
	if tb.scroller.Offset.X >= maxOffset-1 {
		tb.rightBtn.Disable()
	} else {
		tb.rightBtn.Enable()
	}
}

// ensureActiveVisible 保证当前激活标签完整落在可视范围内，避免新建或切换标签后看不到。
func (tb *CustomTabBar) ensureActiveVisible() {
	if tb.scroller == nil || tb.box == nil || tb.activeIdx < 0 || tb.activeIdx >= len(tb.box.Objects) {
		tb.updateScrollButtons()
		return
	}
	viewW := tb.scroller.Size().Width
	if viewW <= 0 {
		tb.updateScrollButtons()
		return
	}
	pad := theme.Padding()
	left := float32(0)
	for i, o := range tb.box.Objects {
		w := o.MinSize().Width
		if i == tb.activeIdx {
			right := left + w
			off := tb.scroller.Offset.X
			switch {
			case left < off:
				off = left - pad
			case right > off+viewW:
				off = right - viewW + pad
			}
			if off < 0 {
				off = 0
			}
			if off > tb.maxScrollOffset() {
				off = tb.maxScrollOffset()
			}
			if off != tb.scroller.Offset.X {
				tb.scroller.ScrollToOffset(fyne.NewPos(off, 0))
			}
			break
		}
		left += w + pad
	}
	tb.updateScrollButtons()
}

func (tb *CustomTabBar) showContextMenu(idx int, e *fyne.PointEvent) {
	if idx < 0 || idx >= len(tb.items) || idx >= len(tb.box.Objects) {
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
