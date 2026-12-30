package fyneapp

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// colorSelect 是颜色选择控件：左侧色块实时预览，右侧下拉选色名。
// 用预设色板而非自由取色器，避免自研取色 UI，同时保证不同主题下可读。
type colorSelect struct {
	sel    *widget.Select
	swatch *canvas.Rectangle
	bar    *fyne.Container
}

// newColorSelect 按当前色值构建控件，currentHex 为空表示「无」。
func newColorSelect(currentHex string) *colorSelect {
	cs := &colorSelect{swatch: canvas.NewRectangle(nil)}
	cs.swatch.SetMinSize(fyne.NewSize(24, 20))
	cs.swatch.CornerRadius = 3

	cs.sel = widget.NewSelect(paletteLabels(), func(label string) {
		cs.applySwatch(paletteByLabel(label))
	})
	cs.sel.Selected = paletteLabel(normalizePaletteHex(currentHex))

	cs.bar = container.NewHBox(cs.swatch, cs.sel)
	cs.applySwatch(normalizePaletteHex(currentHex))
	return cs
}

func (cs *colorSelect) applySwatch(hex string) {
	if c, ok := parseHexColor(hex); ok {
		cs.swatch.FillColor = c
	} else {
		cs.swatch.FillColor = nil
	}
	cs.swatch.Refresh()
}

// Value 返回当前选择的规范色值，空字符串表示不设置颜色。
func (cs *colorSelect) Value() string {
	return paletteByLabel(cs.sel.Selected)
}

// Object 返回可直接放入表单的组件。
func (cs *colorSelect) Object() fyne.CanvasObject { return cs.bar }