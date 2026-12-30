package fyneapp

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

// TestDBeaverTreeRowColor 验证分组与连接节点按各自标识色铺整行淡色底，
// 连接未设色时继承分组色，选中态优先于环境色。
func TestDBeaverTreeRowColor(t *testing.T) {
	_ = test.NewApp()
	mw := &MainWindow{
		connections: []config.Connection{
			{ID: "c1", Name: "生产", FolderID: "f1"},
			{ID: "c2", Name: "测试", Color: "#D93025"},
		},
		folders: []config.Folder{{ID: "f1", Name: "生产组", Color: "#2EA043"}},
	}

	folderNode, _, _ := newTestNode()
	connNode, _, _ := newTestNode()
	otherNode, _, _ := newTestNode()
	mw.renderNodeText("folder:f1", folderNode)
	mw.renderNodeText("conn:c1", connNode)
	mw.renderNodeText("conn:c2", otherNode)

	green := color.Color(connPalette[4].Color)
	red := color.Color(connPalette[1].Color)
	if folderNode.rowColor != green {
		t.Errorf("分组行底色应为绿, 实际 %v", folderNode.rowColor)
	}
	if connNode.rowColor != green {
		t.Errorf("继承分组色的连接行底色应为绿, 实际 %v", connNode.rowColor)
	}
	if otherNode.rowColor != red {
		t.Errorf("连接自身设色应优先于分组色, 实际 %v", otherNode.rowColor)
	}

	// 渲染器应把行底色画成淡色且可见（不是透明隐藏）。
	r := connNode.CreateRenderer()
	r.Refresh()
	bg, ok := r.Objects()[0].(*canvas.Rectangle)
	if !ok {
		t.Fatalf("树节点渲染器首对象应为背景矩形, 实际 %T", r.Objects()[0])
	}
	if !bg.Visible() || bg.FillColor == color.Color(color.Transparent) || bg.FillColor == nil {
		t.Errorf("着色连接行应显示淡色底, 实际 visible=%v fill=%v", bg.Visible(), bg.FillColor)
	}
	if bg.FillColor != connColorTint(green) {
		t.Errorf("行底色应为标识色淡混合, 实际 %v", bg.FillColor)
	}

	connNode.SetSelected(true)
	r.Refresh()
	if bg.FillColor == connColorTint(green) {
		t.Error("选中态应使用主题选中色，不应与未选中淡色底相同")
	}
}

// TestDBeaverTabBarTint 验证标签栏背景与标签页按钮均按当前连接色着色。
func TestDBeaverTabBarTint(t *testing.T) {
	_ = test.NewApp()
	tb := newCustomTabBar()
	tb.SetItems([]*tabItemData{{tab: &QueryTab{Title: "q1"}}}, 0)
	mark := color.Color(connPalette[1].Color)
	tb.SetTint(mark)

	if tb.bg.FillColor != connColorTint(mark) {
		t.Errorf("标签栏底色应为淡色混合, 实际 %v", tb.bg.FillColor)
	}
	btn, ok := tb.box.Objects[0].(*tabBarButton)
	if !ok {
		t.Fatalf("首对象应为标签按钮, 实际 %T", tb.box.Objects[0])
	}
	if btn.bg.FillColor != blendOnSurface(mark, connColorTabAlpha) {
		t.Errorf("选中标签底色应更醒目, 实际 %v", btn.bg.FillColor)
	}

	// 重新渲染（CreateRenderer）时也应保持着色，不丢颜色。
	tb.CreateRenderer()
	if tb.bg.FillColor != connColorTint(mark) {
		t.Errorf("CreateRenderer 后标签栏底色不应丢失, 实际 %v", tb.bg.FillColor)
	}

	tb.SetTint(nil)
	if tb.bg.FillColor != color.Color(color.Transparent) {
		t.Errorf("清除颜色后标签栏应透明, 实际 %v", tb.bg.FillColor)
	}
}

// TestDBeaverApplyConnColorBlocks 验证分组改色后，
// 连接选择器、标签栏、状态栏连接块与树节点整行同步联动。
func TestDBeaverApplyConnColorBlocks(t *testing.T) {
	_ = test.NewApp()
	folderNode, _, _ := newTestNode()
	connNode, _, _ := newTestNode()
	folderNode.SetNodeID("folder:f1", true)
	connNode.SetNodeID("conn:c1", false)
	mw := &MainWindow{
		connections:     []config.Connection{{ID: "c1", Name: "线上集群", FolderID: "f1"}},
		folders:         []config.Folder{{ID: "f1", Color: "#2EA043"}},
		activeConnID:    "c1",
		connColorBand:   newColorBand(),
		editorTopBand:   newColorBand(),
		connSelectCard:  canvas.NewRectangle(nil),
		resultHeaderBG:  canvas.NewRectangle(nil),
		statusConnChip:  canvas.NewRectangle(nil),
		statusConnLabel: widget.NewLabel(""),
		tabBar:          newCustomTabBar(),
		nodeWidgets:     []*treeNodeWidget{folderNode, connNode},
	}
	mw.applyConnColor()

	green := color.Color(connPalette[4].Color)
	wantTint := connColorTint(green)
	if mw.connSelectCard.FillColor != wantTint {
		t.Errorf("连接选择器淡色底 = %v, want %v", mw.connSelectCard.FillColor, wantTint)
	}
	if mw.resultHeaderBG.FillColor != wantTint {
		t.Errorf("结果标题淡色底 = %v, want %v", mw.resultHeaderBG.FillColor, wantTint)
	}
	if mw.statusConnChip.FillColor != wantTint {
		t.Errorf("状态栏连接块淡色底 = %v, want %v", mw.statusConnChip.FillColor, wantTint)
	}
	if mw.statusConnLabel.Text != "线上集群" {
		t.Errorf("状态栏连接名 = %q, want 线上集群", mw.statusConnLabel.Text)
	}
	if mw.tabBar.tint != green {
		t.Errorf("标签栏标识色 = %v, want %v", mw.tabBar.tint, green)
	}
	if connNode.rowColor != green {
		t.Errorf("树连接行初始应继承分组绿, 实际 %v", connNode.rowColor)
	}

	// 分组改色后重新应用，所有块与树行都应跟随。
	mw.folders[0].Color = "#D93025"
	mw.applyConnColor()
	red := color.Color(connPalette[1].Color)
	wantRedTint := connColorTint(red)
	if mw.connSelectCard.FillColor != wantRedTint || mw.statusConnChip.FillColor != wantRedTint {
		t.Errorf("分组改红后连接选择器/状态栏应跟随变红, 实际 %v / %v",
			mw.connSelectCard.FillColor, mw.statusConnChip.FillColor)
	}
	if mw.tabBar.tint != red {
		t.Errorf("分组改红后标签栏应跟随变红, 实际 %v", mw.tabBar.tint)
	}
	if connNode.rowColor != red || folderNode.rowColor != red {
		t.Errorf("分组改红后树行应跟随变红, 实际 %v / %v", connNode.rowColor, folderNode.rowColor)
	}
}

// TestTransparentSelectTheme 验证连接下拉框透明主题仅透明化输入背景/边框，
// 其余颜色仍来自基础主题，保证文字可读。
func TestTransparentSelectTheme(t *testing.T) {
	_ = test.NewApp()
	base := fyne.CurrentApp().Settings().Theme()
	th := transparentSelectTheme{Theme: base}
	if got := th.Color(theme.ColorNameInputBackground, fyne.ThemeVariant(0)); got != color.Color(color.Transparent) {
		t.Errorf("InputBackground 应透明, 实际 %v", got)
	}
	if got := th.Color(theme.ColorNameForeground, fyne.ThemeVariant(0)); got != base.Color(theme.ColorNameForeground, fyne.ThemeVariant(0)) {
		t.Errorf("Foreground 应回退基础主题, 实际 %v", got)
	}
}
