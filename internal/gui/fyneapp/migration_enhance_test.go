package fyneapp

import (
	"strings"
	"testing"

	"github.com/yuwen002/meteor-ch-workbench/internal/clickhouse"
)

// TestKeyColumnIndices 覆盖编辑定位列的三级策略与手动指定。
func TestKeyColumnIndices(t *testing.T) {
	mw := &MainWindow{}

	// 1. 主键优先（复合主键多列）
	res := &clickhouse.QueryResult{
		Columns: []clickhouse.ColumnInfo{
			{Name: "a", IsPrimary: true},
			{Name: "b", IsPrimary: true},
			{Name: "c"},
		},
		Rows: [][]interface{}{{1, 2, 3}, {1, 2, 4}},
	}
	idx := mw.keyColumnIndices(res, 0, true, "")
	if len(idx) != 2 || idx[0] != 0 || idx[1] != 1 {
		t.Fatalf("主键优先失败，期望 [0 1]，实际 %v", idx)
	}

	// 2. 无主键时用首个非空唯一列
	res2 := &clickhouse.QueryResult{
		Columns: []clickhouse.ColumnInfo{{Name: "id"}, {Name: "tag"}},
		Rows:    [][]interface{}{{1, "x"}, {2, "x"}, {3, "y"}},
	}
	idx = mw.keyColumnIndices(res2, 0, true, "")
	if len(idx) != 1 || idx[0] != 0 {
		t.Fatalf("唯一列策略失败，期望 [0]，实际 %v", idx)
	}

	// 3. 无主键且无唯一列时退化为全部列
	res3 := &clickhouse.QueryResult{
		Columns: []clickhouse.ColumnInfo{{Name: "x"}, {Name: "y"}},
		Rows:    [][]interface{}{{"a", "b"}, {"a", "b"}},
	}
	idx = mw.keyColumnIndices(res3, 0, true, "")
	if len(idx) != 2 {
		t.Fatalf("全列退化失败，期望 2 列，实际 %v", idx)
	}

	// 4. 表头徽标场景（row=-1）不标记全列
	idx = mw.keyColumnIndices(res3, -1, true, "")
	if len(idx) != 0 {
		t.Fatalf("徽标场景不应标记全列，实际 %v", idx)
	}

	// 5. 手动指定列
	idx = mw.keyColumnIndices(res, 0, false, "c")
	if len(idx) != 1 || idx[0] != 2 {
		t.Fatalf("手动定位列失败，期望 [2]，实际 %v", idx)
	}
}

// TestSummarizeSQLError 覆盖错误摘要：提炼 Code、去噪、截断。
func TestSummarizeSQLError(t *testing.T) {
	raw := "Code: 60. DB::Exception: Table default.missing does not exist. (UNKNOWN_TABLE) (version 23.8)"
	got := summarizeSQLError(raw)
	if !strings.Contains(got, "[Code 60]") {
		t.Fatalf("未提炼 Code: %s", got)
	}
	if !strings.Contains(got, "Table default.missing does not exist") {
		t.Fatalf("未保留原因: %s", got)
	}
	if strings.Contains(got, "version 23.8") {
		t.Fatalf("应截取第一句: %s", got)
	}
}
