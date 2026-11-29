package app

import (
	"reflect"
	"strings"
	"testing"
)

func stringValue(value string) *string { return &value }

func TestBuildAlterTableSQL(t *testing.T) {
	got, err := buildAlterTableSQL("analytics", "event`log", []tableColumnChange{
		{Action: "modify", Column: "event`name", NewType: "LowCardinality(String)", Default: stringValue("''"), Comment: stringValue("owner's event")},
		{Action: "rename", Column: "old", NewName: "new`name"},
		{Action: "add", Column: "created_at", NewType: "DateTime64(3)", Default: stringValue("now64(3)"), After: "id"},
		{Action: "add", Column: "first_col", First: true},
		{Action: "drop", Column: "unused"},
	})
	if err != nil { t.Fatalf("buildAlterTableSQL() error = %v", err) }
	want := []string{
		"ALTER TABLE `analytics`.`event``log` MODIFY COLUMN `event``name` TYPE LowCardinality(String) DEFAULT '' COMMENT 'owner''s event'",
		"ALTER TABLE `analytics`.`event``log` RENAME COLUMN `old` TO `new``name`",
		"ALTER TABLE `analytics`.`event``log` ADD COLUMN `created_at` DateTime64(3) DEFAULT now64(3) AFTER `id`",
		"ALTER TABLE `analytics`.`event``log` ADD COLUMN `first_col` String FIRST",
		"ALTER TABLE `analytics`.`event``log` DROP COLUMN `unused`",
	}
	if !reflect.DeepEqual(got, want) { t.Fatalf("buildAlterTableSQL() = %#v, want %#v", got, want) }
}

func TestBuildAlterTableSQLCanRemoveDefaultAndClearComment(t *testing.T) {
	got, err := buildAlterTableSQL("db", "t", []tableColumnChange{{
		Action: "modify", Column: "value", Default: stringValue(""), Comment: stringValue(""),
	}})
	if err != nil { t.Fatal(err) }
	if len(got) != 1 || !strings.Contains(got[0], "REMOVE DEFAULT COMMENT ''") {
		t.Fatalf("unexpected SQL: %#v", got)
	}
}

func TestBuildAlterTableSQLRejectsInvalidChanges(t *testing.T) {
	tests := []struct {
		name string
		db, table string
		changes []tableColumnChange
		want string
	}{
		{name:"missing database", table:"t", changes:[]tableColumnChange{{Action:"drop",Column:"id"}}, want:"数据库"},
		{name:"no changes", db:"db", table:"t", want:"没有待应用"},
		{name:"missing column", db:"db", table:"t", changes:[]tableColumnChange{{Action:"drop"}}, want:"缺少列名"},
		{name:"rename without new name", db:"db", table:"t", changes:[]tableColumnChange{{Action:"rename",Column:"id"}}, want:"新列名"},
		{name:"empty modify", db:"db", table:"t", changes:[]tableColumnChange{{Action:"modify",Column:"id"}}, want:"没有指定"},
		{name:"unknown action", db:"db", table:"t", changes:[]tableColumnChange{{Action:"truncate",Column:"id"}}, want:"不支持"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := buildAlterTableSQL(tt.db, tt.table, tt.changes)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want containing %q", err, tt.want)
			}
		})
	}
}
