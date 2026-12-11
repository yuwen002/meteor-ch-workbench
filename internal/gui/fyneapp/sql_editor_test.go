package fyneapp

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestMultiCursorSyncEdit(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()

	e.SetText("SELECT a FROM t")
	e.SetCursorOffset(14) // 在 't' 前
	e.AddCursorHere()     // 额外光标 1
	e.SetCursorOffset(7)  // 主光标在 'a' 前

	if e.MultiCursorCount() != 1 {
		t.Fatalf("额外光标数不符: %d", e.MultiCursorCount())
	}
	e.insertAtAllCursors('x')
	if got, want := e.Entry.Text, "SELECT xa FROM xt"; got != want {
		t.Fatalf("同步插入结果不符: got=%q want=%q", got, want)
	}
	if got := e.Entry.CursorTextOffset(); got != 8 {
		t.Fatalf("主光标位置不符: %d", got)
	}
	if got := e.extraCursors[0]; got != 16 {
		t.Fatalf("额外光标位置不符: %d", got)
	}

	e.deleteAtAllCursors()
	if got, want := e.Entry.Text, "SELECT a FROM t"; got != want {
		t.Fatalf("同步退格结果不符: got=%q want=%q", got, want)
	}
	e.ClearCursors()
	if e.MultiCursorCount() != 0 {
		t.Fatal("ClearCursors 未清空")
	}
}

func TestEditorCursorAndScrollRestore(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()

	sql := "SELECT 1;\nSELECT * FROM t WHERE id = 1\nORDER BY id"
	e.SetText(sql)

	// 恢复到第 2 行中间位置（rune 偏移 20）
	const want = 20
	e.SetCursorOffset(want)
	if got := e.CursorOffset(); got != want {
		t.Fatalf("光标偏移不符: 期望=%d 实际=%d (row=%d col=%d)", want, got, e.Entry.CursorRow, e.Entry.CursorColumn)
	}
	if e.Entry.CursorRow != 1 {
		t.Fatalf("光标行不符: 期望=1 实际=%d", e.Entry.CursorRow)
	}

	// 越界值应被夹到文本末尾
	e.SetCursorOffset(10000)
	if got := e.CursorOffset(); got != len([]rune(sql)) {
		t.Fatalf("光标未夹到末尾: 期望=%d 实际=%d", len([]rune(sql)), got)
	}

	e.SetScrollOffset(fyne.NewPos(0, 12))
	if got := e.ScrollOffset(); got.Y != 12 {
		t.Fatalf("滚动位置不符: 期望=12 实际=%v", got)
	}
}

// richSegmentText 拼接 RichText 所有段的文本，应当与编辑器原文完全一致。
func richSegmentText(e *sqlEditor) string {
	var b strings.Builder
	for _, seg := range e.view.Segments {
		if ts, ok := seg.(*widget.TextSegment); ok {
			b.WriteString(ts.Text)
		}
	}
	return b.String()
}

// richColoredNames 返回所有被着色的段的文本（按出现顺序）。
func richColoredSegments(e *sqlEditor) []string {
	var out []string
	for _, seg := range e.view.Segments {
		if ts, ok := seg.(*widget.TextSegment); ok && ts.Style.ColorName != "" {
			out = append(out, ts.Text)
		}
	}
	return out
}

func TestSQLGridTextRoundTrip(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()

	cases := []string{
		"",
		"SELECT",
		"SELECT * FROM `maas_ops`.`access_log_hourly_local` LIMIT 100",
		"SELECT ",
		"SELECT * FROM t LIMIT 100\nSEfffzcxcvxcvxzcv",
		"-- 注释\nSELECT 1\nFROM t",
	}
	for _, input := range cases {
		t.Run(input, func(t *testing.T) {
			e.SetText(input)
			if got := richSegmentText(e); got != input {
				t.Fatalf("着色层文本与输入不一致: 输入=%q 渲染=%q", input, got)
			}
		})
	}
}

func TestSQLGridHighlightCells(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()

	e.SetText("SELECT id FROM t")
	colored := richColoredSegments(e)
	joined := strings.Join(colored, "")
	if !strings.Contains(joined, "SELECT") {
		t.Fatalf("SELECT 应为关键字并着色, 着色段=%q", colored)
	}
	if !strings.Contains(joined, "FROM") {
		t.Fatalf("FROM 应为关键字并着色, 着色段=%q", colored)
	}
	if strings.Contains(joined, "id") {
		t.Fatalf("id(标识符) 不应着色, 着色段=%q", colored)
	}
}

func TestSQLGridMultilineStyles(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()

	input := "SELECT 1\nFROM t\n-- c"
	e.SetText(input)
	joined := strings.Join(richColoredSegments(e), "")
	for _, want := range []string{"SELECT", "FROM", "-- c"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("着色层缺少 %q, 着色段=%q", want, joined)
		}
	}
}
