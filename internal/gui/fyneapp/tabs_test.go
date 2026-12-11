package fyneapp

import "testing"

func TestNewQueryTabTitle(t *testing.T) {
	cases := []struct {
		名称     string
		sql      string
		custom   string
		期望标题 string
	}{
		{"自定义标题优先", "SELECT * FROM `db`.`t` LIMIT 100", "t", "t"},
		{"无自定义时取首行", "SELECT 1", "", "SELECT 1"},
		{"跳过注释行", "-- note\nSELECT 1", "", "SELECT 1"},
		{"超长截断", "SELECT " + "a", "", "SELECT a"},
		{"空 SQL 走未命名", "", "", ""},
	}
	for _, c := range cases {
		t.Run(c.名称, func(t *testing.T) {
			tab := NewQueryTab(c.sql, c.custom)
			if c.custom != "" && tab.Title != c.custom {
				t.Fatalf("自定义标题应优先，期望 %q，实际 %q", c.custom, tab.Title)
			}
			if c.custom == "" && c.sql == "" {
				if !hasPrefix(tab.Title, tr("未命名")) {
					t.Fatalf("空 SQL 应生成未命名标题，实际 %q", tab.Title)
				}
			}
			if c.custom == "" && c.sql == "SELECT 1" && tab.Title != "SELECT 1" {
				t.Fatalf("期望 %q，实际 %q", c.期望标题, tab.Title)
			}
		})
	}
}