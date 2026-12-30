package fyneapp

import (
	"fmt"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/yuwen002/meteor-ch-workbench/internal/config"
)

func manyTabItems(n int) []*tabItemData {
	items := make([]*tabItemData, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, &tabItemData{tab: &QueryTab{Title: fmt.Sprintf("query_%02d", i)}})
	}
	return items
}

// TestCustomTabBarScrollOverflow 验证标签数量超过可视宽度时可滚动，
// 且左右翻页按钮状态与滚动位置同步，新标签按钮始终固定在滚动区外。
func TestCustomTabBarScrollOverflow(t *testing.T) {
	_ = test.NewApp()
	tb := newCustomTabBar()
	tb.SetItems(manyTabItems(16), 0)
	tb.Resize(fyne.NewSize(400, 40))
	tb.CreateRenderer()
	tb.Resize(fyne.NewSize(400, 40))

	if tb.box.MinSize().Width <= tb.scroller.Size().Width {
		t.Fatalf("预期标签内容宽于滚动视口: content=%v view=%v", tb.box.MinSize().Width, tb.scroller.Size().Width)
	}
	if tb.leftBtn.Disabled() != true {
		t.Error("初始在最左侧时左翻页按钮应禁用")
	}
	if tb.rightBtn.Disabled() {
		t.Error("标签溢出时右翻页按钮应可用")
	}

	start := tb.scroller.Offset.X
	tb.scrollBy(tabScrollStep)
	if tb.scroller.Offset.X <= start {
		t.Errorf("右滚后偏移应增加: %v -> %v", start, tb.scroller.Offset.X)
	}
	if tb.leftBtn.Disabled() {
		t.Error("右滚后左翻页按钮应可用")
	}

	// 滚到最右端后右翻页按钮应禁用。
	tb.scrollBy(tb.box.MinSize().Width)
	if tb.scroller.Offset.X < tb.maxScrollOffset()-1 {
		t.Errorf("应滚到最右端, offset=%v max=%v", tb.scroller.Offset.X, tb.maxScrollOffset())
	}
	if !tb.rightBtn.Disabled() {
		t.Error("滚到最右端后右翻页按钮应禁用")
	}

	// 新标签按钮不应放在滚动的标签列表里，避免被挤出可视区。
	for _, o := range tb.box.Objects {
		if o == tb.newBtn {
			t.Error("新标签按钮不应位于滚动标签列表内")
		}
	}
	if tb.newBtn == nil {
		t.Error("新标签按钮应存在")
	}
}

// TestCustomTabBarAutoScrollActive 验证切换到末尾标签后自动滚动使其可见。
func TestCustomTabBarAutoScrollActive(t *testing.T) {
	_ = test.NewApp()
	tb := newCustomTabBar()
	tb.SetItems(manyTabItems(16), 0)
	tb.Resize(fyne.NewSize(400, 40))
	tb.CreateRenderer()
	tb.Resize(fyne.NewSize(400, 40))

	tb.SetItems(manyTabItems(16), 15)
	if tb.scroller.Offset.X <= 0 {
		t.Errorf("选中末尾标签后应自动右滚, offset=%v", tb.scroller.Offset.X)
	}
	pad := theme.Padding()
	left := float32(0)
	for i, o := range tb.box.Objects {
		w := o.MinSize().Width
		if i == 15 {
			if left < tb.scroller.Offset.X || left+w > tb.scroller.Offset.X+tb.scroller.Size().Width {
				t.Errorf("末尾标签未完整可见: 标签[%v,%v] 视口[%v,%v]",
					left, left+w, tb.scroller.Offset.X, tb.scroller.Offset.X+tb.scroller.Size().Width)
			}
			break
		}
		left += w + pad
	}
}

// TestSetActiveConnRefreshesColors 验证所有切换激活连接的入口统一联动执行区着色，
// 修复侧边栏选中连接/表时颜色不跟随的问题。
func TestSetActiveConnRefreshesColors(t *testing.T) {
	_ = test.NewApp()
	mw := &MainWindow{
		connections: []config.Connection{
			{ID: "c1", Name: "生产", Color: "#D93025"},
			{ID: "c2", Name: "测试", Color: "#2EA043"},
		},
		connSelect:      widget.NewSelect([]string{"生产", "测试"}, nil),
		connSelectCard:  canvas.NewRectangle(nil),
		resultHeaderBG:  canvas.NewRectangle(nil),
		statusConnChip:  canvas.NewRectangle(nil),
		statusConnLabel: widget.NewLabel(""),
		tabBar:          newCustomTabBar(),
	}
	mw.tabBar.SetItems([]*tabItemData{{tab: &QueryTab{Title: "q1"}}}, 0)

	mw.setActiveConn("c1")
	red := color.Color(connPalette[1].Color)
	if mw.tabBar.tint != red {
		t.Errorf("选中生产连接后标签栏应着红, 实际 %v", mw.tabBar.tint)
	}
	if mw.resultHeaderBG.FillColor != connColorTint(red) {
		t.Errorf("结果标题条应着红, 实际 %v", mw.resultHeaderBG.FillColor)
	}
	if mw.statusConnLabel.Text != "生产" || mw.connSelect.Selected != "生产" {
		t.Errorf("状态栏/下拉框未同步: status=%q select=%q", mw.statusConnLabel.Text, mw.connSelect.Selected)
	}

	// 模拟从侧边栏点选另一连接：颜色应立即切换，不必再手动调用 applyConnColor。
	mw.setActiveConn("c2")
	green := color.Color(connPalette[4].Color)
	if mw.tabBar.tint != green {
		t.Errorf("切换测试连接后标签栏应着绿, 实际 %v", mw.tabBar.tint)
	}
	if mw.resultHeaderBG.FillColor != connColorTint(green) || mw.statusConnChip.FillColor != connColorTint(green) {
		t.Errorf("切换连接后结果标题/状态栏色块应着绿, 实际 %v / %v",
			mw.resultHeaderBG.FillColor, mw.statusConnChip.FillColor)
	}
	if mw.statusConnLabel.Text != "测试" || mw.connSelect.Selected != "测试" {
		t.Errorf("状态栏/下拉框未同步: status=%q select=%q", mw.statusConnLabel.Text, mw.connSelect.Selected)
	}
}

// TestTabBarButtonTextVisible 防止 Label 开启 Truncation 后 MinSize 被压成单个省略号，
// 导致标签文字完全看不见（v8 实机截图缺陷）。
func TestTabBarButtonTextVisible(t *testing.T) {
	_ = test.NewApp()
	tb := newCustomTabBar()
	tb.SetItems(manyTabItems(12), 0)
	tb.Resize(fyne.NewSize(400, 40))
	tb.CreateRenderer()

	for i, o := range tb.box.Objects {
		btn, ok := o.(*tabBarButton)
		if !ok {
			t.Fatalf("对象 %d 不是标签按钮: %T", i, o)
		}
		if btn.label.Truncation != fyne.TextTruncateOff {
			t.Errorf("标签 %d 不应开启 Truncation，否则 Fyne 会把 MinSize 压成省略号", i)
		}
		if btn.label.MinSize().Width < 40 {
			t.Errorf("标签 %d 文字最小宽度过小(%v)，文字会看不见", i, btn.label.MinSize().Width)
		}
		if btn.MinSize().Width < 90 {
			t.Errorf("标签 %d 按钮最小宽度过小(%v)", i, btn.MinSize().Width)
		}
		if btn.display == "" || btn.display == "…" {
			t.Errorf("标签 %d 显示文本异常: %q", i, btn.display)
		}
	}
}

// TestResultSearchControlsAligned 验证搜索输入、范围下拉、清空按钮统一高度，
// 且标题条中状态文字与搜索组等高，不再上下错位。
func TestResultSearchControlsAligned(t *testing.T) {
	_ = test.NewApp()
	entry := widget.NewEntry()
	entry.SetPlaceHolder("搜索结果...")
	scope := widget.NewSelect([]string{"全列"}, nil)
	scope.Selected = "全列"
	clearBtn := widget.NewButtonWithIcon("", theme.CancelIcon(), nil)
	clearBtn.Importance = widget.LowImportance

	group, ctrlH := resultSearchControls(entry, scope, clearBtn)
	if len(group.Objects) != 3 {
		t.Fatalf("搜索组应含 3 个控件")
	}
	for i, o := range group.Objects {
		wrap := o.(*fyne.Container)
		if got := wrap.MinSize().Height; got != ctrlH {
			t.Errorf("搜索组第 %d 项高度 %v != 统一高度 %v", i, got, ctrlH)
		}
	}
	if ctrlH < entry.MinSize().Height || ctrlH < scope.MinSize().Height {
		t.Errorf("统一高度 %v 小于控件自身最小高度", ctrlH)
	}
	// 清空按钮为低重要度图标按钮，不再是带白框的「✕」文本按钮。
	if clearBtn.Importance != widget.LowImportance {
		t.Errorf("清空按钮应为低重要度图标按钮")
	}
}
