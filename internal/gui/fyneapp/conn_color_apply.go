package fyneapp

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// colorBand 是「随当前连接着色」的横向色带：左侧固定宽度的实色竖条 + 右侧淡色底。
// 传 nil 表示不设置颜色，此时自动隐藏，退回主题默认观感。
type colorBand struct {
	rect *canvas.Rectangle
}

func newColorBand() *colorBand {
	r := canvas.NewRectangle(nil)
	r.SetMinSize(fyne.NewSize(4, 0))
	r.CornerRadius = 2
	return &colorBand{rect: r}
}

func (cb *colorBand) Object() fyne.CanvasObject { return cb.rect }

func (cb *colorBand) Set(mark color.Color) {
	if mark == nil {
		cb.rect.FillColor = color.Transparent
	} else {
		cb.rect.FillColor = mark
	}
	cb.rect.Refresh()
}

// setActiveConn 统一切换当前激活连接，同步下拉框并联动 DBeaver 风格着色。
// 所有改变 activeConnID 的入口都必须走这里，避免只改状态不刷新颜色。
func (mw *MainWindow) setActiveConn(connID string) {
	if mw.activeConnID == connID {
		return
	}
	mw.activeConnID = connID
	mw.syncConnSelect()
	mw.applyConnColor()
}

// applyConnColor 依据当前激活连接取最终标识色（连接自身 > 所属分组），
// 按 DBeaver 风格联动刷新：连接下拉框、标签栏、结果标题条、底部状态栏连接块，
// 以及侧边栏中每个分组/连接节点各自的整行淡色底。
func (mw *MainWindow) applyConnColor() {
	hex := mw.connColorHex(mw.activeConnID)
	mark, ok := parseHexColor(hex)
	if !ok {
		mark = nil
	}
	// 逐控件判空：初始化时 refreshSidebar 早于 layout，部分控件可能尚未创建；
	// 不能因其中一个为 nil 而阻断其它控件更新，layout 完成后还会再补调一次。
	if mw.connColorBand != nil {
		mw.connColorBand.Set(mark)
	}
	if mw.editorTopBand != nil {
		mw.editorTopBand.Set(mark)
	}

	tint := color.Color(color.Transparent)
	if mark != nil {
		tint = connColorTint(mark)
	}

	if mw.connSelectCard != nil {
		mw.connSelectCard.FillColor = tint
		if mark == nil {
			mw.connSelectCard.StrokeColor = theme.InputBorderColor()
			mw.connSelectCard.StrokeWidth = 1
		} else {
			mw.connSelectCard.StrokeColor = mark
			mw.connSelectCard.StrokeWidth = 2
		}
		mw.connSelectCard.Refresh()
	}

	if mw.resultHeaderBG != nil {
		mw.resultHeaderBG.FillColor = tint
		mw.resultHeaderBG.Refresh()
	}

	if mw.tabBar != nil {
		mw.tabBar.SetTint(mark)
	}

	if mw.statusConnChip != nil {
		mw.statusConnChip.FillColor = tint
		mw.statusConnChip.Refresh()
	}
	if mw.statusConnLabel != nil {
		name := mw.connNameByID(mw.activeConnID)
		if name == "" {
			name = tr("未选择连接")
		}
		if mw.statusConnLabel.Text != name {
			mw.statusConnLabel.SetText(name)
		}
	}

	// 树节点各自按自身/所属分组色着色，不随激活连接改变。
	mw.refreshTreeNodeColors()
}

// colorCard 是包在控件外侧的圆角描边容器，用于给连接下拉框加彩色边框。
func colorCard(obj fyne.CanvasObject) (*canvas.Rectangle, *fyne.Container) {
	bg := canvas.NewRectangle(nil)
	bg.StrokeColor = theme.InputBorderColor()
	bg.StrokeWidth = 1
	bg.CornerRadius = 4
	return bg, container.NewStack(bg, container.NewPadded(obj))
}
