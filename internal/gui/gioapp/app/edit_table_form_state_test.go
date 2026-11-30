package app

import (
	"strings"
	"testing"

	metadataapp "github.com/yuwen002/meteor-ch-workbench/internal/application/metadata"
)

func TestEditTableFormBuildsChangesFromSnapshot(t *testing.T) {
	form := editTableFormState{}
	form.load("analytics", "events", []metadataapp.Column{
		{Name: "id", Type: "UInt64", IsPrimary: true},
		{Name: "created_at", Type: "DateTime", DefaultKind: "MATERIALIZED", DefaultExpression: "now()", HasDefault: true, Comment: "created"},
		{Name: "legacy", Type: "String"},
	})
	form.columns[0].name.SetText("event_id")
	form.columns[1].defaultValue.SetText("today()")
	form.columns[1].comment.SetText("")
	form.columns[2].drop = true
	form.appendColumn()
	form.added[0].name.SetText("source")
	form.added[0].typ.SetText("LowCardinality(String)")
	form.added[0].defaultValue.SetText("'api'")
	form.added[0].after.SetText("event_id")

	changes, err := form.changes()
	if err != nil { t.Fatal(err) }
	got, err := buildAlterTableSQL("analytics", "events", changes)
	if err != nil { t.Fatal(err) }
	want := []string{
		"ALTER TABLE `analytics`.`events` RENAME COLUMN `id` TO `event_id`",
		"ALTER TABLE `analytics`.`events` MODIFY COLUMN `created_at` MATERIALIZED today() COMMENT ''",
		"ALTER TABLE `analytics`.`events` DROP COLUMN `legacy`",
		"ALTER TABLE `analytics`.`events` ADD COLUMN `source` LowCardinality(String) DEFAULT 'api' AFTER `event_id`",
	}
	if len(got) != len(want) { t.Fatalf("SQL 数量=%d, got=%#v", len(got), got) }
	for i := range want {
		if got[i] != want[i] { t.Fatalf("SQL[%d]=%q, want %q", i, got[i], want[i]) }
	}
	if !form.hasDrops() { t.Fatal("包含删除字段时 hasDrops() 应为 true") }
}

func TestEditTableFormRejectsDuplicateNames(t *testing.T) {
	form := editTableFormState{}
	form.load("db", "events", []metadataapp.Column{{Name:"id",Type:"UInt64"},{Name:"name",Type:"String"}})
	form.columns[1].name.SetText("id")
	_, err := form.changes()
	if err == nil || !strings.Contains(err.Error(), "字段名重复") {
		t.Fatalf("重复字段名应被拒绝，err=%v", err)
	}
}

func TestEditTableFormRequiresNamesForAddedColumns(t *testing.T) {
	form := editTableFormState{}
	form.load("db", "events", []metadataapp.Column{{Name:"id",Type:"UInt64"}})
	form.appendColumn()
	_, err := form.changes()
	if err == nil || !strings.Contains(err.Error(), "新增字段") {
		t.Fatalf("新增字段缺少名称应被拒绝，err=%v", err)
	}
}

func TestBuildAlterTableSQLPreservesDefaultKind(t *testing.T) {
	got, err := buildAlterTableSQL("db", "events", []tableColumnChange{
		{Action:"modify", Column:"created_at", DefaultKind:"MATERIALIZED", Default:stringValue("now()")},
		{Action:"add", Column:"alias_value", NewType:"String", DefaultKind:"ALIAS", Default:stringValue("toString(id)")},
	})
	if err != nil { t.Fatal(err) }
	if !strings.Contains(got[0], "MATERIALIZED now()") || !strings.Contains(got[1], "ALIAS toString(id)") {
		t.Fatalf("默认值类型丢失: %#v", got)
	}
}

func TestEditTableFormRejectsAfterMissingOrDroppedColumn(t *testing.T) {
	form := editTableFormState{}
	form.load("db", "events", []metadataapp.Column{{Name:"id",Type:"UInt64"},{Name:"legacy",Type:"String"}})
	form.columns[1].drop = true
	form.appendColumn()
	form.added[0].name.SetText("source")
	form.added[0].after.SetText("legacy")
	_, err := form.changes()
	if err == nil || !strings.Contains(err.Error(), "AFTER 目标不存在") {
		t.Fatalf("AFTER 指向已删除字段应被拒绝，err=%v", err)
	}
}

func TestEditTableFormRejectsEmptyTypeAndRenameCollision(t *testing.T) {
	form := editTableFormState{}
	form.load("db", "events", []metadataapp.Column{{Name:"id",Type:"UInt64"},{Name:"name",Type:"String"}})
	form.columns[0].name.SetText("renamed")
	form.columns[0].typ.SetText("")
	if _, err := form.changes(); err == nil || !strings.Contains(err.Error(), "类型不能为空") {
		t.Fatalf("字段类型为空应被拒绝，err=%v", err)
	}
	form.columns[0].typ.SetText("UInt64")
	form.columns[0].name.SetText("name")
	if _, err := form.changes(); err == nil || !strings.Contains(err.Error(), "字段冲突") {
		t.Fatalf("重命名冲突应被拒绝，err=%v", err)
	}
}
