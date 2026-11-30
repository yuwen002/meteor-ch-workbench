package app

import (
	"fmt"
	"strings"
)

// tableColumnChange 描述单列 ALTER 操作。Default / Comment 使用指针，
// 以区分「不修改」与「显式清空」。
type tableColumnChange struct {
	Action  string
	Column  string
	NewName string
	NewType string
	DefaultKind string
	Default *string
	Comment *string
	After   string
	First   bool
}

// buildAlterTableSQL 将表结构编辑操作转换为有序 ALTER 语句。
// 每个变更独立生成一条语句，便于界面逐条预览并定位执行失败项。
func buildAlterTableSQL(database, table string, changes []tableColumnChange) ([]string, error) {
	database, table = strings.TrimSpace(database), strings.TrimSpace(table)
	if database == "" || table == "" {
		return nil, fmt.Errorf("数据库和表名不能为空")
	}
	if len(changes) == 0 {
		return nil, fmt.Errorf("没有待应用的表结构变更")
	}
	target := quoteDDLIdentifier(database) + "." + quoteDDLIdentifier(table)
	statements := make([]string, 0, len(changes))
	for index, change := range changes {
		column := strings.TrimSpace(change.Column)
		if column == "" {
			return nil, fmt.Errorf("第 %d 项变更缺少列名", index+1)
		}
		quotedColumn := quoteDDLIdentifier(column)
		var statement string
		switch strings.ToLower(strings.TrimSpace(change.Action)) {
		case "drop":
			statement = "ALTER TABLE " + target + " DROP COLUMN " + quotedColumn
		case "rename":
			newName := strings.TrimSpace(change.NewName)
			if newName == "" {
				return nil, fmt.Errorf("第 %d 项重命名缺少新列名", index+1)
			}
			statement = "ALTER TABLE " + target + " RENAME COLUMN " + quotedColumn + " TO " + quoteDDLIdentifier(newName)
		case "modify":
			parts := make([]string, 0, 3)
			if value := strings.TrimSpace(change.NewType); value != "" {
				parts = append(parts, "TYPE "+value)
			}
			if change.Default != nil {
				if strings.TrimSpace(*change.Default) == "" {
					parts = append(parts, "REMOVE DEFAULT")
				} else {
					kind := strings.ToUpper(strings.TrimSpace(change.DefaultKind))
					if kind == "" { kind = "DEFAULT" }
					if kind != "DEFAULT" && kind != "MATERIALIZED" && kind != "ALIAS" { return nil, fmt.Errorf("第 %d 项默认值类型不支持：%s", index+1, kind) }
					parts = append(parts, kind+" "+strings.TrimSpace(*change.Default))
				}
			}
			if change.Comment != nil {
				parts = append(parts, "COMMENT "+quoteDDLComment(*change.Comment))
			}
			if len(parts) == 0 {
				return nil, fmt.Errorf("第 %d 项修改没有指定任何字段", index+1)
			}
			statement = "ALTER TABLE " + target + " MODIFY COLUMN " + quotedColumn + " " + strings.Join(parts, " ")
		case "add":
			columnType := strings.TrimSpace(change.NewType)
			if columnType == "" {
				columnType = "String"
			}
			definition := quotedColumn + " " + columnType
			if change.Default != nil && strings.TrimSpace(*change.Default) != "" {
				kind := strings.ToUpper(strings.TrimSpace(change.DefaultKind))
				if kind == "" { kind = "DEFAULT" }
				if kind != "DEFAULT" && kind != "MATERIALIZED" && kind != "ALIAS" { return nil, fmt.Errorf("第 %d 项默认值类型不支持：%s", index+1, kind) }
				definition += " " + kind + " " + strings.TrimSpace(*change.Default)
			}
			if change.Comment != nil && *change.Comment != "" {
				definition += " COMMENT " + quoteDDLComment(*change.Comment)
			}
			position := ""
			if change.First {
				position = " FIRST"
			} else if after := strings.TrimSpace(change.After); after != "" {
				position = " AFTER " + quoteDDLIdentifier(after)
			}
			statement = "ALTER TABLE " + target + " ADD COLUMN " + definition + position
		default:
			return nil, fmt.Errorf("第 %d 项变更类型不支持：%s", index+1, change.Action)
		}
		statements = append(statements, statement)
	}
	return statements, nil
}
