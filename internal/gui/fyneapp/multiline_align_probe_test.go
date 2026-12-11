package fyneapp

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestSQLEditorMultilineAlignment 验证多行长 SQL 下每一行着色层与输入层起点重合，
// 且长距离推进使用真实字宽（8.421875px）而非 TextGrid 的取整 8px。
// 这是实际截图场景：取整字宽会让行内越靠后的字符错位越明显。
func TestSQLEditorMultilineAlignment(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	first := "SELECT * FROM `maas_ops`.`dws_billing_detail_local_v2` LIMIT 10;"
	second := "SELECT id FROM t WHERE x = 1"
	e.SetText(first + "\n" + second)
	obj := e.EditorObject()
	obj.Resize(fyne.NewSize(700, 160))

	var pos []alignedTextPos
	collectAlignedTexts(obj, fyne.NewPos(0, 0), &pos)

	// Entry 层每行一个完整文本 canvas.Text。
	var entryFirst, entrySecond fyne.Position
	foundFirst, foundSecond := false, false
	// 着色层按段绘制，收集所有 "SELECT" 段的 y。
	var selectYs []float32
	for _, p := range pos {
		switch p.text {
		case first:
			entryFirst, foundFirst = p.pos, true
		case second:
			entrySecond, foundSecond = p.pos, true
		case "SELECT":
			selectYs = append(selectYs, p.pos.Y)
		}
	}
	if !foundFirst || !foundSecond {
		t.Fatalf("输入层两行文本未完整渲染: first=%v second=%v", foundFirst, foundSecond)
	}
	if len(selectYs) < 2 {
		t.Fatalf("着色层两行 SELECT 段未渲染: %v", selectYs)
	}

	// 第一行：着色层与输入层起点重合。
	if diff := selectYs[0] - entryFirst.Y; diff < -0.5 || diff > 0.5 {
		t.Errorf("第一行垂直错位: 着色层 y=%.3f 输入层 y=%.3f", selectYs[0], entryFirst.Y)
	}
	// 第二行：着色层 SELECT 段应与输入层第二行同高（find 匹配的 y）。
	matched := false
	for _, y := range selectYs {
		if d := y - entrySecond.Y; d >= -0.5 && d <= 0.5 {
			matched = true
			break
		}
	}
	if !matched {
		t.Errorf("第二行着色层与输入层未垂直对齐: entryY=%.3f selectYs=%v", entrySecond.Y, selectYs)
	}

	// 长距离水平推进：FROM 之后 15 个字符（空格 + `maas_ops`）到点号，
	// 应推进 15×8.421875；若用 TextGrid 的 8px 会少约 6px。
	byText := make(map[string]fyne.Position)
	for _, p := range pos {
		if _, exists := byText[p.text]; !exists {
			byText[p.text] = p.pos
		}
	}
	dot, okDot := byText["."]
	from, okFrom := byText["FROM"]
	if okDot && okFrom {
		expected := from.X + 15*8.421875
		if diff := dot.X - expected; diff < -1 || diff > 1 {
			t.Errorf("长距离水平推进偏差过大: 点号 x=%.3f 期望≈%.3f 差=%.3f", dot.X, expected, diff)
		}
	}
}
