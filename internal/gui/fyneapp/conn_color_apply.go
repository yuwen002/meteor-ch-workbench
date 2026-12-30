package fyneapp

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// connColorBandAlpha 是标识色填充到结果标题条时的混合强度（相对主题背景）。
// 取 0x26 让色带可辨认但不抢过标题与按钮的视觉权重，接近 DBeaver 的柔和着色。
const connColorBandAlpha uint8 = 0x26

// connColorEdgeAlpha 是连接下拉框描边的实色强度，用来强调当前连接。
const connColorEdgeAlpha uint8 = 0xFF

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

// applyConnColor 依据当前激活连接取最终标识色（连接自身 > 所属分组），
// 刷新执行窗口相关部位的着色：连接下拉框描边、结果标题色带。
func (mw *MainWindow) applyConnColor() {
	if mw.connColorBand == nil {
		return
	}
	hex := mw.connColorHex(mw.activeConnID)
	mark, ok := parseHexColor(hex)
	if !ok {
		mark = nil
	}
	mw.connColorBand.Set(mark)

	if mw.connSelectCard != nil {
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
		if mark == nil {
			mw.resultHeaderBG.FillColor = color.Transparent
		} else {
			mw.resultHeaderBG.FillColor = blendOnSurface(mark, connColorBandAlpha)
		}
		mw.resultHeaderBG.Refresh()
	}
	if mw.editorTopBand != nil {
		mw.editorTopBand.Set(mark)
	}
}

// colorCard 是包在控件外侧的圆角描边容器，用于给连接下拉框加彩色边框。
func colorCard(obj fyne.CanvasObject) (*canvas.Rectangle, *fyne.Container) {
	bg := canvas.NewRectangle(nil)
	bg.StrokeColor = theme.InputBorderColor()
	bg.StrokeWidth = 1
	bg.CornerRadius = 4
	return bg, container.NewStack(bg, container.NewPadded(obj))
}
