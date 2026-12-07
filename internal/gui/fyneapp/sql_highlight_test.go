package fyneapp

import (
	"testing"
)

func TestTokenizeSQL(t *testing.T) {
	tests := []struct {
		name      string
		sql       string
		wantTexts []string
		wantKinds []sqlTokenKind
	}{
		{
			name:      "空字符串",
			sql:       "",
			wantTexts: nil,
			wantKinds: nil,
		},
		{
			name:      "单行注释",
			sql:       "-- hello",
			wantTexts: []string{"-- hello"},
			wantKinds: []sqlTokenKind{sqlTokComment},
		},
		{
			name:      "井号注释",
			sql:       "# note",
			wantTexts: []string{"# note"},
			wantKinds: []sqlTokenKind{sqlTokComment},
		},
		{
			name:      "块注释",
			sql:       "/* a */",
			wantTexts: []string{"/* a */"},
			wantKinds: []sqlTokenKind{sqlTokComment},
		},
		{
			name:      "关键字加标识符",
			sql:       "SELECT id",
			wantTexts: []string{"SELECT", " ", "id"},
			wantKinds: []sqlTokenKind{sqlTokKeyword, sqlTokPlain, sqlTokIdentifier},
		},
		{
			name:      "字符串与数字",
			sql:       "x = 'a', y = 12",
			wantTexts: []string{"x", " ", "=", " ", "'a'", ",", " ", "y", " ", "=", " ", "12"},
			wantKinds: []sqlTokenKind{sqlTokIdentifier, sqlTokPlain, sqlTokPlain, sqlTokPlain, sqlTokString, sqlTokPlain, sqlTokPlain, sqlTokIdentifier, sqlTokPlain, sqlTokPlain, sqlTokPlain, sqlTokNumber},
		},
		{
			name:      "函数与类型大小写不敏感",
			sql:       "count(Int64)",
			wantTexts: []string{"count", "(", "Int64", ")"},
			wantKinds: []sqlTokenKind{sqlTokFunc, sqlTokPlain, sqlTokType, sqlTokPlain},
		},
		{
			name:      "标识符允许点",
			sql:       "db.tbl",
			wantTexts: []string{"db.tbl"},
			wantKinds: []sqlTokenKind{sqlTokIdentifier},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			toks := tokenizeSQL(tt.sql)
			if len(toks) != len(tt.wantTexts) {
				t.Fatalf("token 数量 = %d, 期望 %d (%+v)", len(toks), len(tt.wantTexts), toks)
			}
			for i := range toks {
				if toks[i].Text != tt.wantTexts[i] {
					t.Errorf("第 %d 个 token 文本 = %q, 期望 %q", i, toks[i].Text, tt.wantTexts[i])
				}
				if toks[i].Kind != tt.wantKinds[i] {
					t.Errorf("第 %d 个 token 类型 = %d, 期望 %d", i, toks[i].Kind, tt.wantKinds[i])
				}
			}
		})
	}
}

func TestSQLGridStyleCoverage(t *testing.T) {
	cases := []struct {
		kind   sqlTokenKind
		styled bool
	}{
		{sqlTokKeyword, true},
		{sqlTokFunc, true},
		{sqlTokType, true},
		{sqlTokNumber, true},
		{sqlTokString, true},
		{sqlTokComment, true},
		{sqlTokIdentifier, false},
		{sqlTokPlain, false},
	}
	for _, c := range cases {
		style := sqlGridStyle(c.kind)
		if c.styled && style == nil {
			t.Errorf("kind=%d 应有着色风格", c.kind)
		}
		if !c.styled && style != nil {
			t.Errorf("kind=%d 不应有着色风格", c.kind)
		}
	}
}

func TestSQLCompletionCandidates(t *testing.T) {
	tests := []struct {
		name       string
		prefix     string
		columns    []string
		tables     []string
		wantFirst  string
		wantEmpty  bool
		wantDetail string
	}{
		{
			name:       "字段优先于关键字",
			prefix:     "sel",
			columns:    []string{"select_id"},
			wantFirst:  "select_id",
			wantDetail: "字段",
		},
		{
			name:      "前缀无匹配返回空",
			prefix:    "zzz",
			wantEmpty: true,
		},
		{
			name:      "空前缀也能匹配关键字",
			prefix:    "",
			wantFirst: "ADD",
		},
		{
			name:       "表名补全",
			prefix:     "us",
			tables:     []string{"users"},
			wantFirst:  "users",
			wantDetail: "表",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := sqlCompletionCandidates(tt.prefix, tt.columns, tt.tables)
			if tt.wantEmpty {
				if len(items) != 0 {
					t.Fatalf("期望空结果，实际 %d 项: %+v", len(items), items)
				}
				return
			}
			if len(items) == 0 {
				t.Fatal("期望非空结果")
			}
			if items[0].Label != tt.wantFirst {
				t.Errorf("首项 = %q, 期望 %q", items[0].Label, tt.wantFirst)
			}
			if tt.wantDetail != "" && items[0].Detail != tt.wantDetail {
				t.Errorf("首项类别 = %q, 期望 %q", items[0].Detail, tt.wantDetail)
			}
		})
	}
}

func TestWordPrefixAt(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		cursor int
		want   string
	}{
		{name: "光标在词尾", text: "SELECT ab", cursor: 9, want: "ab"},
		{name: "光标后为空", text: "SELECT ", cursor: 7, want: ""},
		{name: "光标越界收敛", text: "sel", cursor: 99, want: "sel"},
		{name: "含下划线和数字", text: "a b9_c", cursor: 6, want: "b9_c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordPrefixAt([]rune(tt.text), tt.cursor)
			if got != tt.want {
				t.Errorf("wordPrefixAt(%q, %d) = %q, 期望 %q", tt.text, tt.cursor, got, tt.want)
			}
		})
	}
}

func TestSQLRowColFromTextPos(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		pos     int
		wantRow int
		wantCol int
	}{
		{name: "首行", text: "ab\ncd", pos: 1, wantRow: 0, wantCol: 1},
		{name: "次行", text: "ab\ncd", pos: 4, wantRow: 1, wantCol: 1},
		{name: "负数收敛", text: "ab", pos: -1, wantRow: 0, wantCol: 0},
		{name: "越界收敛", text: "ab", pos: 99, wantRow: 0, wantCol: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row, col := sqlRowColFromTextPos([]rune(tt.text), tt.pos)
			if row != tt.wantRow || col != tt.wantCol {
				t.Errorf("sqlRowColFromTextPos(%q, %d) = (%d,%d), 期望 (%d,%d)", tt.text, tt.pos, row, col, tt.wantRow, tt.wantCol)
			}
		})
	}
}
