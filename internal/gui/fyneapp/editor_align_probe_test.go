package fyneapp

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

type alignedTextPos struct {
	text string
	pos  fyne.Position
}

// TestSQLEditorLayerAlignment 验证着色层与 Entry 输入层的文字起点一致，
// 且着色层段间使用真实字宽（8.421875px）而非 TextGrid 的取整字宽（8px）。
// 回归场景：TextGrid 把字宽取整，每字符累积 0.42px，长 SQL 下光标与着色文字左右错位。
func TestSQLEditorLayerAlignment(t *testing.T) {
	_ = test.NewApp()

	e := newSQLEditor()
	e.SetText("SELECT id FROM t")
	obj := e.EditorObject()
	obj.Resize(fyne.NewSize(600, 120))

	var positions []alignedTextPos
	collectAlignedTexts(obj, fyne.NewPos(0, 0), &positions)

	byText := make(map[string]fyne.Position)
	for _, p := range positions {
		if p.text == "" {
			continue
		}
		if _, exists := byText[p.text]; !exists {
			byText[p.text] = p.pos
		}
	}

	// 着色层首个关键字段与输入层整行文本起点应重合。
	entryPos, ok := byText["SELECT id FROM t"]
	if !ok {
		t.Fatalf("输入层整行文本未渲染, 采集到: %v", keySample(byText, 8))
	}
	// 着色层把 SELECT 作为独立段绘制，需找到它。
	gridPos, ok := byText["SELECT"]
	if !ok {
		t.Fatalf("着色层 SELECT 段未渲染, 采集到: %v", keySample(byText, 8))
	}
	if diff := gridPos.X - entryPos.X; diff < -0.5 || diff > 0.5 {
		t.Errorf("水平起点错位：着色层 x=%.2f，输入层 x=%.2f，差 %.2f", gridPos.X, entryPos.X, diff)
	}
	if diff := gridPos.Y - entryPos.Y; diff < -0.5 || diff > 0.5 {
		t.Errorf("垂直起点错位：着色层 y=%.2f，输入层 y=%.2f，差 %.2f", gridPos.Y, entryPos.Y, diff)
	}
}

// TestRichTextSegmentUsesRealCharWidth 直接断言 RichText 段间推进使用真实字宽，
// 这是光标不再左右错位的核心保证。
func TestRichTextSegmentUsesRealCharWidth(t *testing.T) {
	_ = test.NewApp()

	// 用 monospace 字符 M 构造 10 个单字符段。
	style := widget.RichTextStyleInline
	style.TextStyle = fyne.TextStyle{Monospace: true}
	var segs []widget.RichTextSegment
	for i := 0; i < 10; i++ {
		segs = append(segs, &widget.TextSegment{Text: "M", Style: style})
	}
	rt := widget.NewRichText(segs...)
	rt.Resize(fyne.NewSize(400, 40))

	var positions []alignedTextPos
	collectAlignedTexts(rt, fyne.NewPos(0, 0), &positions)
	if len(positions) < 2 {
		t.Fatalf("采集到的文本段不足: %d", len(positions))
	}
	// 真实等宽字宽应约 8.421875，接受 8.3~8.6 区间；若退回 TextGrid 的 8px 会小于 8.2。
	step := positions[1].pos.X - positions[0].pos.X
	if step < 8.3 || step > 8.6 {
		t.Errorf("段间字宽 %.6f 不是真实等宽字宽(约8.42)，可能退回取整 8px", step)
	}
}

func keySample(m map[string]fyne.Position, n int) []string {
	var out []string
	i := 0
	for k := range m {
		if i >= n {
			break
		}
		out = append(out, k)
		i++
	}
	return out
}

func collectAlignedTexts(obj fyne.CanvasObject, abs fyne.Position, out *[]alignedTextPos) {
	p := abs.Add(obj.Position())
	if txt, ok := obj.(*canvas.Text); ok {
		// 忽略纯空白段（RichText 会为对齐补空格）。
		if strings.TrimSpace(txt.Text) == "" {
			return
		}
		*out = append(*out, alignedTextPos{text: txt.Text, pos: p})
		return
	}
	if w, ok := obj.(fyne.Widget); ok {
		if r := test.WidgetRenderer(w); r != nil {
			for _, o := range r.Objects() {
				collectAlignedTexts(o, p, out)
			}
		}
		return
	}
	if c, ok := obj.(*fyne.Container); ok {
		for _, o := range c.Objects {
			collectAlignedTexts(o, p, out)
		}
	}
}
