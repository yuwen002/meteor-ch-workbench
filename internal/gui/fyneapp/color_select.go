package fyneapp

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// colorSwatch 是可直接点击的色块按钮。
// 相比 widget.Select 弹出菜单，色块所见即所得，不会被弹层位置、尺寸或焦点遮挡影响。
type colorSwatch struct {
	widget.BaseWidget
	fill     *canvas.Rectangle
	ring     *canvas.Rectangle
	slash    *canvas.Line
	selected bool
	onTap    func()
}

func newColorSwatch(hex string, onTap func()) *colorSwatch {
	s := &colorSwatch{onTap: onTap}
	s.fill = canvas.NewRectangle(nil)
	s.fill.CornerRadius = 4
	if c, ok := parseHexColor(hex); ok {
		s.fill.FillColor = c
	} else {
		// 「无」：底色 + 灰色描边 + 斜线，与纯白色块区分开。
		s.fill.FillColor = theme.Color(theme.ColorNameBackground)
		s.fill.StrokeColor = theme.Color(theme.ColorNameDisabled)
		s.fill.StrokeWidth = 1
		s.slash = canvas.NewLine(theme.Color(theme.ColorNameDisabled))
		s.slash.StrokeWidth = 1.5
	}
	s.ring = canvas.NewRectangle(color.Transparent)
	s.ring.StrokeColor = theme.Color(theme.ColorNamePrimary)
	s.ring.StrokeWidth = 2
	s.ring.CornerRadius = 6
	s.ring.Hide()
	s.ExtendBaseWidget(s)
	return s
}

func (s *colorSwatch) Tapped(*fyne.PointEvent) {
	if s.onTap != nil {
		s.onTap()
	}
}

func (s *colorSwatch) SetSelected(selected bool) {
	if s.selected == selected {
		return
	}
	s.selected = selected
	s.Refresh()
}

func (s *colorSwatch) CreateRenderer() fyne.WidgetRenderer {
	objs := []fyne.CanvasObject{s.fill, s.ring}
	if s.slash != nil {
		objs = append(objs, s.slash)
	}
	return &colorSwatchRenderer{swatch: s, objects: objs}
}

type colorSwatchRenderer struct {
	swatch  *colorSwatch
	objects []fyne.CanvasObject
}

func (r *colorSwatchRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *colorSwatchRenderer) Destroy()                     {}
func (r *colorSwatchRenderer) MinSize() fyne.Size           { return fyne.NewSize(28, 28) }

func (r *colorSwatchRenderer) Layout(size fyne.Size) {
	const pad = 3
	r.swatch.fill.Move(fyne.NewPos(pad, pad))
	r.swatch.fill.Resize(fyne.NewSize(size.Width-pad*2, size.Height-pad*2))
	r.swatch.ring.Move(fyne.NewPos(0, 0))
	r.swatch.ring.Resize(size)
	if r.swatch.slash != nil {
		r.swatch.slash.Position1 = fyne.NewPos(pad+2, size.Height-pad-2)
		r.swatch.slash.Position2 = fyne.NewPos(size.Width-pad-2, pad+2)
		r.swatch.slash.Refresh()
	}
}

func (r *colorSwatchRenderer) Refresh() {
	if r.swatch.selected {
		r.swatch.ring.Show()
	} else {
		r.swatch.ring.Hide()
	}
	r.swatch.fill.Refresh()
	r.swatch.ring.Refresh()
	r.Layout(r.swatch.Size())
}

// colorSelect 是分组/连接颜色选择器：一排色块直接点选 + 当前色预览与名称。
// 用预设色板而非自由取色器，避免自研取色 UI，同时保证不同主题下可读。
type colorSelect struct {
	chosen   string
	swatches []*colorSwatch
	preview  *canvas.Rectangle
	label    *widget.Label
	bar      *fyne.Container
}

// newColorSelect 按当前色值构建控件，currentHex 为空表示「无」。
// 色板外的自定义色值会原样保留，不会在打开编辑窗口时被清空。
func newColorSelect(currentHex string) *colorSelect {
	cs := &colorSelect{chosen: normalizePaletteHex(currentHex)}
	row := container.NewHBox()
	for _, c := range connPalette {
		hex := c.Hex
		sw := newColorSwatch(hex, func() { cs.set(hex) })
		cs.swatches = append(cs.swatches, sw)
		row.Add(sw)
	}

	cs.preview = canvas.NewRectangle(nil)
	cs.preview.SetMinSize(fyne.NewSize(24, 16))
	cs.preview.CornerRadius = 3
	cs.label = widget.NewLabel("")
	cs.bar = container.NewVBox(row, container.NewHBox(cs.preview, cs.label))
	cs.syncUI()
	return cs
}

func (cs *colorSelect) set(hex string) {
	cs.chosen = normalizePaletteHex(hex)
	cs.syncUI()
}

func (cs *colorSelect) syncUI() {
	for i, sw := range cs.swatches {
		sw.SetSelected(strings.EqualFold(connPalette[i].Hex, cs.chosen))
	}
	if c, ok := parseHexColor(cs.chosen); ok {
		cs.preview.FillColor = c
		cs.preview.StrokeColor = color.Transparent
		cs.preview.StrokeWidth = 0
		cs.label.SetText(paletteLabel(cs.chosen))
	} else {
		cs.preview.FillColor = nil
		cs.preview.StrokeColor = theme.Color(theme.ColorNameDisabled)
		cs.preview.StrokeWidth = 1
		cs.label.SetText(tr("无"))
	}
	cs.preview.Refresh()
}

// Value 返回当前选择的规范色值，空字符串表示不设置颜色。
func (cs *colorSelect) Value() string { return cs.chosen }

// Object 返回可直接放入表单的组件。
func (cs *colorSelect) Object() fyne.CanvasObject { return cs.bar }
