package fyneapp

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestSQLGridTextRoundTrip(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()

	cases := []struct {
		name  string
		input string
		rows  int
	}{
		{"空文本", "", 1},
		{"单行关键字", "SELECT", 1},
		{"完整语句", "SELECT * FROM `maas_ops`.`access_log_hourly_local` LIMIT 100", 1},
		{"末尾空格", "SELECT ", 1},
		{"两行", "SELECT * FROM t LIMIT 100\nSEfffzcxcvxcvxzcv", 2},
		{"三行带注释", "-- 注释\nSELECT 1\nFROM t", 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e.SetText(c.input)
			if got := e.view.Text(); got != c.input {
				t.Fatalf("TextGrid 文本与输入不一致: 输入=%q 渲染=%q", c.input, got)
			}
			if len(e.view.Rows) != c.rows {
				t.Fatalf("行数不符: 期望=%d 实际=%d", c.rows, len(e.view.Rows))
			}
		})
	}
}

func TestSQLGridHighlightCells(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()

	e.SetText("SELECT id FROM t")
	if len(e.view.Rows) != 1 {
		t.Fatalf("应为单行, 实际 %d 行", len(e.view.Rows))
	}
	row := e.view.Rows[0]
	if len(row.Cells) != len("SELECT id FROM t") {
		t.Fatalf("列数不符: %d", len(row.Cells))
	}
	if row.Cells[0].Style == nil {
		t.Fatalf("S 应为关键字, 未着色")
	}
	if row.Cells[7].Style != nil {
		t.Fatalf("i(标识符) 不应着色")
	}
	if row.Cells[10].Style == nil {
		t.Fatalf("FROM 中 F 应为关键字, 未着色")
	}
	t.Logf("first rune=%q color=%v", row.Cells[0].Rune, row.Cells[0].Style.TextColor())
}

func TestSQLGridMultilineStyles(t *testing.T) {
	_ = test.NewApp()
	e := newSQLEditor()
	_ = e.EditorObject()

	input := "SELECT 1\nFROM t\n-- c"
	e.SetText(input)
	if len(e.view.Rows) != 3 {
		t.Fatalf("应为 3 行, 实际 %d", len(e.view.Rows))
	}
	if e.view.Rows[0].Cells[0].Style == nil {
		t.Fatalf("第 1 行 SELECT 未着色")
	}
	if e.view.Rows[1].Cells[0].Style == nil {
		t.Fatalf("第 2 行 FROM 未着色")
	}
	if e.view.Rows[2].Cells[0].Style == nil {
		t.Fatalf("第 3 行注释未着色")
	}
}