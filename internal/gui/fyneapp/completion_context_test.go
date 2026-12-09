package fyneapp

import (
	"strings"
	"testing"
)

func TestSQLCompletionContextAt(t *testing.T) {
	cases := []struct {
		name   string
		sql    string
		cursor int // 用 | 标记光标，pos 为去掉标记后的 rune 偏移
		want   sqlCompletionContext
	}{
		{"from table", "SELECT * FROM |us", 14, completionTable},
		{"join table", "SELECT * FROM a JOIN |b", 21, completionTable},
		{"qualified column", "SELECT * FROM db.t WHERE t.|i", 27, completionColumn},
		{"comment", "SELECT 1 -- comm|ent", 16, completionNone},
		{"string", "SELECT 'ab|c'", 10, completionNone},
		{"general", "SELECT i|d FROM t", 7, completionGeneral},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 重新用 | 计算光标，避免手写出错
			idx := strings.Index(tc.sql, "|")
			if idx < 0 {
				t.Fatal("missing | marker")
			}
			sql := strings.Replace(tc.sql, "|", "", 1)
			if got := sqlCompletionContextAt([]rune(sql), idx); got != tc.want {
				t.Fatalf("context = %v, want %v (sql=%q)", got, tc.want, sql)
			}
		})
	}
}

func TestContextualCompletionCandidatesInsertText(t *testing.T) {
	tables := []string{"default.events", "system.one"}
	items := contextualCompletionCandidates("def", completionTable, nil, tables)
	if len(items) == 0 {
		t.Fatal("expected table candidates")
	}
	found := false
	for _, it := range items {
		if it.Label == "default.events" {
			found = true
			if it.InsertText != "`default`.`events`" {
				t.Fatalf("insert = %q", it.InsertText)
			}
		}
	}
	if !found {
		t.Fatal("default.events not in candidates")
	}

	items = contextualCompletionCandidates("co", completionGeneral, []string{"count"}, nil)
	foundFunc := false
	for _, it := range items {
		if it.Detail == "函数" {
			foundFunc = true
			if !strings.HasSuffix(it.InsertText, "(") {
				t.Fatalf("function insert should end with (, got %q", it.InsertText)
			}
		}
	}
	if !foundFunc {
		t.Fatal("no function candidate for prefix co")
	}
}

func TestCompletionNoneHasNoCandidates(t *testing.T) {
	items := contextualCompletionCandidates("x", completionNone, []string{"x"}, []string{"x"})
	if len(items) != 0 {
		t.Fatalf("comment context should not complete, got %d items", len(items))
	}
}
