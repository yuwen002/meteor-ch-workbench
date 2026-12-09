package fyneapp

import (
	"strings"
	"testing"

	"github.com/yuwen002/meteor-ch-workbench/internal/clickhouse"
)

func TestBuildInsertAllSQL(t *testing.T) {
	rt := NewResultTable()
	rt.SetResult(&clickhouse.QueryResult{
		Columns: []clickhouse.ColumnInfo{{Name: "id"}, {Name: "name"}},
		Rows: [][]interface{}{
			{1, "a"},
			{2, "b"},
		},
	})

	sql := buildInsertAllSQL(rt, "db.t")
	if !strings.Contains(sql, "INSERT INTO db.t (`id`, `name`) VALUES") {
		t.Fatalf("unexpected header: %s", sql)
	}
	if !strings.Contains(sql, "(1, 'a'),\n(2, 'b')") {
		t.Fatalf("unexpected values: %s", sql)
	}

	// 隐藏列后，INSERT 只应包含可见列
	rt.ToggleColumnHidden(0)
	sql = buildInsertAllSQL(rt, "db.t")
	if strings.Contains(sql, "`id`") || !strings.Contains(sql, "('a'),\n('b')") {
		t.Fatalf("hidden column leaked into INSERT: %s", sql)
	}
}
