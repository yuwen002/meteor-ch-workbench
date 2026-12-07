package fyneapp

import (
	"strings"
	"testing"
)

func TestBuildCreateTableSQL(t *testing.T) {
	def := createTableDef{
		Database: "db", Table: "t", Engine: "MergeTree",
		OrderBy: "id", Comment: "测试表",
		Columns: []ddlColumn{
			{Name: "id", Type: "UInt64"},
			{Name: "name", Type: "String", Comment: "姓名"},
		},
	}
	got := buildCreateTableSQL(def)
	for _, want := range []string{
		"CREATE TABLE `db`.`t`", "ENGINE = MergeTree", "ORDER BY (id)",
		"`id` UInt64", "`name` String COMMENT '姓名'", "COMMENT '测试表'",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("缺少 %q\n got:\n%s", want, got)
		}
	}
	if empty := buildCreateTableSQL(createTableDef{}); empty != "" {
		t.Errorf("空定义应返回空串, got %q", empty)
	}
}

func TestBuildCreateTableSQLDefaultOrderBy(t *testing.T) {
	got := buildCreateTableSQL(createTableDef{Database: "db", Table: "t", Engine: "MergeTree", Columns: []ddlColumn{{Name: "x", Type: "Int"}}})
	if !strings.Contains(got, "ORDER BY tuple()") {
		t.Errorf("MergeTree 无 ORDER BY 时应补 tuple(), got:\n%s", got)
	}
	got = buildCreateTableSQL(createTableDef{Database: "db", Table: "t", Engine: "Memory", Columns: []ddlColumn{{Name: "x", Type: "Int"}}})
	if strings.Contains(got, "ORDER BY") {
		t.Errorf("Memory 引擎不应有 ORDER BY, got:\n%s", got)
	}
}

func TestBuildAlterTableSQL(t *testing.T) {
	changes := []alterChange{
		{Kind: "add", Column: "age", NewType: "UInt32", First: true},
		{Kind: "rename", Column: "name", NewName: "full_name"},
		{Kind: "modify", Column: "age", NewType: "Int64", NewComment: "年龄"},
		{Kind: "drop", Column: "old"},
	}
	stmts := buildAlterTableSQL("db", "t", changes)
	if len(stmts) != 4 {
		t.Fatalf("期望 4 条语句, got %d: %v", len(stmts), stmts)
	}
	wants := []string{
		"ADD COLUMN `age` UInt32 FIRST",
		"RENAME COLUMN `name` TO `full_name`",
		"MODIFY COLUMN `age` TYPE Int64 COMMENT '年龄'",
		"DROP COLUMN `old`",
	}
	for i, want := range wants {
		if !strings.Contains(stmts[i], want) {
			t.Errorf("语句 %d 缺少 %q: %s", i, want, stmts[i])
		}
	}
}

func TestClickhouseTypeList(t *testing.T) {
	if len(clickhouseTypes) < 40 {
		t.Errorf("类型列表过少: %d", len(clickhouseTypes))
	}
	if len(clickhouseEngines) < 20 {
		t.Errorf("引擎列表过少: %d", len(clickhouseEngines))
	}
}
