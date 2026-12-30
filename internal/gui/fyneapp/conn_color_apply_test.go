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
			if cs.label.Text != c.期望选中 {
				t.Fatalf("选中项 = %q, want %q", cs.label.Text, c.期望选中)
			}
		})
	}
}

func TestColorSelectSwatch(t *testing.T) {
	cs := newColorSelect("#2ea043")
	if got := cs.preview.FillColor; got != color.Color(connPalette[4].Color) {
		t.Fatalf("初始预览色块应为预设绿，实际 %v", got)
	}
	cs.set("#D93025")
	if got := cs.preview.FillColor; got != color.Color(connPalette[1].Color) {
		t.Fatalf("set 后预览色块应为红，实际 %v", got)
	}
	cs.set("")
	if cs.preview.FillColor != nil {
		t.Fatalf("空色值应清空预览色块，实际 %v", cs.preview.FillColor)
	}
}

func TestColorSelectObject(t *testing.T) {
	cs := newColorSelect("#D93025")
	obj := cs.Object()
	if len(cs.bar.Objects) != 2 {
		t.Fatalf("控件应为色块行 + 预览行两层，实际 %d 层", len(cs.bar.Objects))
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

// TestColorSelectValueAfterSelection 验证用户点击色块后，保存回调能读到正确色值。
func TestColorSelectValueAfterSelection(t *testing.T) {
	cs := newColorSelect("")
	cs.swatches[1].Tapped(nil)
	if got := cs.Value(); got != "#D93025" {
		t.Fatalf("选红后 Value = %q, want #D93025", got)
	}
	cs.swatches[0].Tapped(nil)
	if got := cs.Value(); got != "" {
		t.Fatalf("选无后 Value = %q, want 空串", got)
	}
}

// TestApplyConnColorPartialWidgets 验证初始化时序下 connColorBand 尚未创建时，
// 连接下拉框与结果标题仍能更新，不能被整体判空提前阻断。
func TestApplyConnColorPartialWidgets(t *testing.T) {
	mw := &MainWindow{
		connections:    []config.Connection{{ID: "c1", Color: "#D93025"}},
		activeConnID:   "c1",
		connSelectCard: canvas.NewRectangle(nil),
		resultHeaderBG: canvas.NewRectangle(nil),
	}
	mw.applyConnColor()
	if mw.connSelectCard.StrokeWidth != 2 {
		t.Fatalf("connColorBand 为 nil 时连接下拉框仍应描边，实际宽度 %v", mw.connSelectCard.StrokeWidth)
	}
	if mw.resultHeaderBG.FillColor == color.Color(color.Transparent) {
		t.Fatal("connColorBand 为 nil 时结果标题仍应有着色")
	}
}

// TestApplyConnColorFolderChanged 验证分组颜色修改并 refreshSidebar 重新应用后，
// 执行区颜色跟随变化（连接自身未设色时继承分组色）。
func TestApplyConnColorFolderChanged(t *testing.T) {
	mw := &MainWindow{
		connections:    []config.Connection{{ID: "c1", FolderID: "f1"}},
		folders:        []config.Folder{{ID: "f1", Color: "#2EA043"}},
		activeConnID:   "c1",
		connColorBand:  newColorBand(),
		editorTopBand:  newColorBand(),
		connSelectCard: canvas.NewRectangle(nil),
		resultHeaderBG: canvas.NewRectangle(nil),
	}
	mw.applyConnColor()
	if got := mw.connColorBand.rect.FillColor; got != color.Color(connPalette[4].Color) {
		t.Fatalf("初始应继承分组绿，实际 %v", got)
	}

	mw.folders[0].Color = "#D93025"
	mw.applyConnColor()
	if got := mw.connColorBand.rect.FillColor; got != color.Color(connPalette[1].Color) {
		t.Fatalf("分组改红后执行区应跟随变红，实际 %v", got)
	}
	if got := mw.editorTopBand.rect.FillColor; got != color.Color(connPalette[1].Color) {
		t.Fatalf("编辑器色条应跟随分组改色，实际 %v", got)
	}
}
