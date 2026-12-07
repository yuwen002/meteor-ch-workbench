package fyneapp

import (
	"strings"
	"testing"
)

func TestBuildExplainSQL(t *testing.T) {
	cases := []struct {
		name, sql, keyword, want string
	}{
		{"简单查询", "SELECT 1", "EXPLAIN", "EXPLAIN SELECT 1"},
		{"AST", "SELECT * FROM t", "EXPLAIN AST", "EXPLAIN AST SELECT * FROM t"},
		{"已有 EXPLAIN 前缀", "EXPLAIN SELECT 1", "EXPLAIN PIPELINE", "EXPLAIN PIPELINE SELECT 1"},
		{"带注释", "-- hello\nSELECT 1", "EXPLAIN", "EXPLAIN SELECT 1"},
		{"带分号", "SELECT 1;", "EXPLAIN", "EXPLAIN SELECT 1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := buildExplainSQL(c.sql, c.keyword); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestCanExplain(t *testing.T) {
	if !canExplain("SELECT 1") || !canExplain("WITH x AS (SELECT 1) SELECT * FROM x") {
		t.Error("SELECT/WITH 应可 EXPLAIN")
	}
	for _, sql := range []string{"INSERT INTO t VALUES (1)", "CREATE TABLE t (x Int)", "SELECT 1; SELECT 2", "EXPLAIN SELECT 1", "SHOW TABLES"} {
		if canExplain(sql) {
			t.Errorf("%q 不应可 EXPLAIN", sql)
		}
	}
}

func TestAppendSort(t *testing.T) {
	sorts := []sortCondition{{Column: "age", Desc: true}, {Column: "name"}}
	cases := []struct {
		name, sql, want string
	}{
		{"基础", "SELECT * FROM t", "ORDER BY `age` DESC, `name` ASC"},
		{"带 LIMIT", "SELECT * FROM t LIMIT 10", "ORDER BY `age` DESC, `name` ASC\nLIMIT 10"},
		{"替换已有 ORDER BY", "SELECT * FROM t ORDER BY id LIMIT 10", "ORDER BY `age` DESC, `name` ASC\nLIMIT 10"},
		{"带 SETTINGS", "SELECT * FROM t SETTINGS max_threads=1", "ORDER BY `age` DESC, `name` ASC\nSETTINGS max_threads=1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := appendSort(c.sql, sorts)
			if !strings.Contains(got, c.want) {
				t.Errorf("got %q, want contains %q", got, c.want)
			}
		})
	}
	if got := appendSort("INSERT INTO t VALUES (1)", sorts); got != "" {
		t.Errorf("非 SELECT 应返回空串, got %q", got)
	}
}

func TestAppendWhere(t *testing.T) {
	conds := []string{"`age` > 18"}
	cases := []struct {
		name, sql, want string
	}{
		{"无 WHERE", "SELECT * FROM t", "WHERE `age` > 18"},
		{"已有 WHERE", "SELECT * FROM t WHERE name = 'a'", "AND `age` > 18"},
		{"带 ORDER BY", "SELECT * FROM t ORDER BY id", "WHERE `age` > 18\nORDER BY id"},
		{"带 LIMIT", "SELECT * FROM t LIMIT 10", "WHERE `age` > 18\nLIMIT 10"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := appendWhere(c.sql, conds)
			if !strings.Contains(got, c.want) {
				t.Errorf("got %q, want contains %q", got, c.want)
			}
		})
	}
}

func TestFilterExpression(t *testing.T) {
	cases := []struct {
		op    filterOp
		value interface{}
		want  string
	}{
		{opEq, "abc", "`col` = 'abc'"},
		{opEq, 42, "`col` = 42"},
		{opLike, "abc", "`col` LIKE '%abc%'"},
		{opLike, "%abc%", "`col` LIKE '%abc%'"},
		{opEq, nil, "`col` IS NULL"},
		{opNe, nil, "`col` IS NOT NULL"},
	}
	for _, c := range cases {
		if got := filterExpression("col", c.op, c.value, false); got != c.want {
			t.Errorf("op=%s value=%v: got %q, want %q", c.op, c.value, got, c.want)
		}
	}
	if got := filterExpression("col", opEq, "abc", true); got != "`col` = '%abc%'" {
		t.Errorf("percent: got %q", got)
	}
}

func TestStripComments(t *testing.T) {
	got := stripComments("-- a\nSELECT 'x;--y' /* b */ FROM t # c")
	want := "SELECT 'x;--y' FROM t"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if stmts := splitStatements("SELECT 1; SELECT 'a;b';"); len(stmts) != 2 {
		t.Errorf("splitStatements got %d statements: %v", len(stmts), stmts)
	}
}
