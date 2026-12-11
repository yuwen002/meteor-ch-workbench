package fyneapp

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// richSegmentTextAll 拼接 RichText 所有段的文本，用于断言文本完整无损。
func richSegmentTextAll(rt *widget.RichText) string {
	var b strings.Builder
	for _, seg := range rt.Segments {
		if ts, ok := seg.(*widget.TextSegment); ok {
			b.WriteString(ts.Text)
		}
	}
	return b.String()
}

// TestMultiCursorHighlightSegments 验证额外光标所在字符被切成 codeInline 段
// （Fyne 会为其绘制背景矩形），从而实现多光标底色高亮；同时文本保持完整。
func TestMultiCursorHighlightSegments(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()

	e.SetText("ABCDEF")
	// 在位置 2 和 4 添加额外光标（0-based rune 偏移）。
	e.SetCursorOffset(2)
	e.AddCursorHere()
	e.SetCursorOffset(4)
	e.AddCursorHere()

	// 文本必须完整无损。
	if got := richSegmentTextAll(e.view); got != "ABCDEF" {
		t.Fatalf("着色层文本不完整: got=%q want=%q", got, "ABCDEF")
	}

	// codeInline 段的 Visual() 是 fyne.Container（内含背景矩形 + 文本），
	// 普通段是 *canvas.Text。统计带背景的段文本。
	var marked []string
	for _, seg := range e.view.Segments {
		ts, ok := seg.(*widget.TextSegment)
		if !ok {
			continue
		}
		if _, isContainer := ts.Visual().(*fyne.Container); isContainer {
			marked = append(marked, ts.Text)
		}
	}
	joined := strings.Join(marked, "")
	if joined != "C"+"E" {
		t.Fatalf("多光标高亮段不符: got=%q want=%q（位置 2/4 对应 C/E）", joined, "CE")
	}
}

// TestNoHighlightWithoutCursors 验证无多光标时所有段都是普通文本（无背景矩形），
// 确保 InputBackground 改为高亮色不会让整篇 SQL 都带上底色。
func TestNoHighlightWithoutCursors(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()
	e.SetText("SELECT id FROM t")

	for i, seg := range e.view.Segments {
		ts, ok := seg.(*widget.TextSegment)
		if !ok {
			continue
		}
		if _, isText := ts.Visual().(*canvas.Text); !isText {
			t.Fatalf("段 %d (%q) 无多光标时仍带背景，Visual=%T", i, ts.Text, ts.Visual())
		}
	}
}

// TestMultiCursorHighlightColor 验证高亮底色取自 transparentHighlightTheme 的
// ColorNameInputBackground，且为可见的半透明蓝（alpha > 0）。
func TestMultiCursorHighlightColor(t *testing.T) {
	_ = test.NewApp()
	th := transparentHighlightTheme{Theme: theme.Current()}
	c := th.Color(theme.ColorNameInputBackground, fyne.ThemeVariant(0))
	nrgba, ok := c.(color.NRGBA)
	if !ok {
		t.Fatalf("高亮底色类型不符: %T", c)
	}
	if nrgba.A == 0 {
		t.Fatalf("高亮底色 alpha 为 0，不可见: %v", nrgba)
	}
	if nrgba.B <= nrgba.R || nrgba.B <= nrgba.G {
		t.Fatalf("高亮底色不是偏蓝色: %v", nrgba)
	}

	// 普通前景仍回落到基础主题（非全透明），确保未标记字符正常显示。
	fg := th.Color(theme.ColorNameForeground, fyne.ThemeVariant(0))
	if fgc, ok := fg.(color.NRGBA); ok && fgc.A == 0 {
		t.Fatalf("前景色被错误透明化: %v", fg)
	}
}

// TestMultiCursorHighlightDoesNotShiftAlign 验证加多光标高亮后，着色层文字起点
// 仍与输入层重合（背景矩形不改变段宽）。
func TestMultiCursorHighlightDoesNotShiftAlign(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	e.SetText("SELECT id FROM t")
	e.SetCursorOffset(7)
	e.AddCursorHere()
	obj := e.EditorObject()
	obj.Resize(fyne.NewSize(600, 120))

	var pos []alignedTextPos
	collectAlignedTexts(obj, fyne.NewPos(0, 0), &pos)
	byText := make(map[string]fyne.Position)
	for _, p := range pos {
		if _, exists := byText[p.text]; !exists {
			byText[p.text] = p.pos
		}
	}
	entryPos, okEntry := byText["SELECT id FROM t"]
	// 多光标在位置 7，把 "SELECT " 之后切开；首个关键字段仍是 "SELECT"。
	gridPos, okGrid := byText["SELECT"]
	if !okEntry || !okGrid {
		t.Fatalf("文本未渲染: entry=%v grid=%v, sample=%v", okEntry, okGrid, keySample(byText, 8))
	}
	if diff := gridPos.X - entryPos.X; diff < -0.5 || diff > 0.5 {
		t.Errorf("加高亮后水平起点错位: 着色层 x=%.2f 输入层 x=%.2f 差=%.2f", gridPos.X, entryPos.X, diff)
	}
	if diff := gridPos.Y - entryPos.Y; diff < -0.5 || diff > 0.5 {
		t.Errorf("加高亮后垂直起点错位: 着色层 y=%.2f 输入层 y=%.2f 差=%.2f", gridPos.Y, entryPos.Y, diff)
	}
}
