package fyneapp

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"image/color"
	"testing"

	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

func TestNewColorSelect(t *testing.T) {
	cases := []struct {
		名称   string
		hex  string
		期望选中 string
	}{
		{"空值选无", "", "无"},
		{"预设色小写归一", "#2ea043", "绿 · 测试"},
		{"非预设合法色原样显示", "#ABCDEF", "#ABCDEF"},
		{"非法色退化为无", "bad", "无"},
	}
	for _, c := range cases {
		t.Run(c.名称, func(t *testing.T) {
			cs := newColorSelect(c.hex)
			if cs.sel.Selected != c.期望选中 {
				t.Fatalf("选中项 = %q, want %q", cs.sel.Selected, c.期望选中)
			}
		})
	}
}

func TestColorSelectSwatch(t *testing.T) {
	cs := newColorSelect("#2ea043")
	if got := cs.swatch.FillColor; got != color.Color(connPalette[4].Color) {
		t.Fatalf("初始色块应为预设绿，实际 %v", got)
	}
	cs.applySwatch("#D93025")
	if got := cs.swatch.FillColor; got != color.Color(connPalette[1].Color) {
		t.Fatalf("applySwatch 后色块应为红，实际 %v", got)
	}
	cs.applySwatch("")
	if cs.swatch.FillColor != nil {
		t.Fatalf("空色值应清空色块，实际 %v", cs.swatch.FillColor)
	}
}

func TestColorSelectObject(t *testing.T) {
	cs := newColorSelect("#D93025")
	obj := cs.Object()
	if len(cs.bar.Objects) != 2 {
		t.Fatalf("控件应为色块 + 下拉两层，实际 %d 层", len(cs.bar.Objects))
	}
	if obj != fyne.CanvasObject(cs.bar) {
		t.Fatalf("Object() 应直接返回色块所在容器")
	}
}

func TestApplyConnColor(t *testing.T) {
	cases := []struct {
		名称       string
		conns    []config.Connection
		folders  []config.Folder
		activeID string
		期望竖条色    *color.NRGBA
		期望描边宽度   float32
		期望背景透明   bool
	}{
		{
			名称:       "连接设色",
			conns:    []config.Connection{{ID: "c1", Color: "#D93025"}},
			activeID: "c1",
			期望竖条色:    &color.NRGBA{R: 0xD9, G: 0x30, B: 0x25, A: 0xFF},
			期望描边宽度:   2,
		},
		{
			名称:       "继承分组色",
			conns:    []config.Connection{{ID: "c1", FolderID: "f1"}},
			folders:  []config.Folder{{ID: "f1", Color: "#2EA043"}},
			activeID: "c1",
			期望竖条色:    &color.NRGBA{R: 0x2E, G: 0xA0, B: 0x43, A: 0xFF},
			期望描边宽度:   2,
		},
		{
			名称:       "无颜色时退回主题默认",
			conns:    []config.Connection{{ID: "c1"}},
			activeID: "c1",
			期望描边宽度:   1,
			期望背景透明:   true,
		},
		{
			名称:       "未激活连接",
			conns:    []config.Connection{{ID: "c1", Color: "#D93025"}},
			activeID: "",
			期望描边宽度:   1,
			期望背景透明:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.名称, func(t *testing.T) {
			mw := &MainWindow{
				connections:    c.conns,
				folders:        c.folders,
				activeConnID:   c.activeID,
				connColorBand:  newColorBand(),
				editorTopBand:  newColorBand(),
				connSelectCard: canvas.NewRectangle(nil),
				resultHeaderBG: canvas.NewRectangle(nil),
			}
			mw.applyConnColor()

			if c.期望竖条色 != nil {
				if mw.connColorBand.rect.FillColor != color.Color(*c.期望竖条色) {
					t.Fatalf("竖条色 = %v, want %v", mw.connColorBand.rect.FillColor, *c.期望竖条色)
				}
				if mw.editorTopBand.rect.FillColor != color.Color(*c.期望竖条色) {
					t.Fatalf("编辑器顶部竖条应与结果区一致，实际 %v", mw.editorTopBand.rect.FillColor)
				}
			} else if mw.connColorBand.rect.FillColor != color.Color(color.Transparent) {
				t.Fatalf("无颜色时竖条应透明，实际 %v", mw.connColorBand.rect.FillColor)
			}
			if mw.connSelectCard.StrokeWidth != c.期望描边宽度 {
				t.Fatalf("描边宽度 = %v, want %v", mw.connSelectCard.StrokeWidth, c.期望描边宽度)
			}
			if c.期望背景透明 && mw.resultHeaderBG.FillColor != color.Color(color.Transparent) {
				t.Fatalf("无颜色时标题底应透明，实际 %v", mw.resultHeaderBG.FillColor)
			}
			if !c.期望背景透明 && mw.resultHeaderBG.FillColor == color.Color(color.Transparent) {
				t.Fatalf("设色时标题底应为混合色，实际透明")
			}
		})
	}
}

func TestApplyConnColorWithoutWidgets(t *testing.T) {
	mw := &MainWindow{}
	mw.applyConnColor()
	if mw.connColorBand != nil {
		t.Fatalf("未初始化控件时不应被赋值")
	}
}

func TestApplyConnColorStrokeSwitch(t *testing.T) {
	mw := &MainWindow{
		connections:    []config.Connection{{ID: "c1", Color: "#D93025"}},
		activeConnID:   "c1",
		connColorBand:  newColorBand(),
		editorTopBand:  newColorBand(),
		connSelectCard: canvas.NewRectangle(nil),
		resultHeaderBG: canvas.NewRectangle(nil),
	}
	mw.applyConnColor()
	if mw.connSelectCard.StrokeColor != color.Color(connPalette[1].Color) {
		t.Fatalf("设色时描边应使用标识色，实际 %v", mw.connSelectCard.StrokeColor)
	}

	mw.connections = nil
	mw.applyConnColor()
	if mw.connSelectCard.StrokeWidth != 1 {
		t.Fatalf("清除颜色后描边宽度应退回 1，实际 %v", mw.connSelectCard.StrokeWidth)
	}
}
