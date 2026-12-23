package app

import (
	"fmt"
	"strings"

	"gioui.org/widget"

	metadataapp "github.com/yuwen002/meteor-ch-workbench/internal/application/metadata"
)

type editTableColumnInput struct {
	original metadataapp.Column
	name, typ, defaultValue, comment widget.Editor
	drop bool
	dropToggle widget.Clickable
}

type editTableNewColumnInput struct {
	name, typ, defaultValue, comment, after widget.Editor
	first bool
	firstToggle widget.Clickable
	remove widget.Clickable
}

type editTableFormState struct {
	open bool
	loading bool
	connectionID string
	database, table string
	columns []editTableColumnInput
	added []editTableNewColumnInput
	columnList widget.List
	addColumn, insertSQL, close widget.Clickable
	confirmDrop bool
	confirmApply bool
	confirmSQL string
	applying bool
	apply widget.Clickable
	error string
}

func (f *editTableFormState) load(database, table string, columns []metadataapp.Column) {
	f.open, f.loading, f.database, f.table = true, false, database, table
	f.error, f.confirmDrop, f.confirmApply, f.confirmSQL = "", false, false, ""
	f.columns = make([]editTableColumnInput, 0, len(columns))
	for _, column := range columns {
		input := editTableColumnInput{original: column}
		input.name.SetText(column.Name)
		input.typ.SetText(column.Type)
		input.defaultValue.SetText(column.DefaultExpression)
		input.comment.SetText(column.Comment)
		f.columns = append(f.columns, input)
	}
	f.added = nil
}

func (f *editTableFormState) appendColumn() {
	var column editTableNewColumnInput
	column.typ.SetText("String")
	if len(f.columns) > 0 {
		column.after.SetText(f.columns[len(f.columns)-1].name.Text())
	}
	f.added = append(f.added, column)
}

func (f *editTableFormState) changes() ([]tableColumnChange, error) {
	changes := make([]tableColumnChange, 0, len(f.columns)+len(f.added))
	seen := make(map[string]struct{}, len(f.columns)+len(f.added))
	originalNames := make(map[string]struct{}, len(f.columns))
	for _, column := range f.columns { originalNames[column.original.Name] = struct{}{} }
	for index, column := range f.columns {
		originalName := column.original.Name
		name := strings.TrimSpace(column.name.Text())
		if column.drop {
			changes = append(changes, tableColumnChange{Action: "drop", Column: originalName})
			continue
		}
		if name == "" {
			return nil, fmt.Errorf("现有字段第 %d 行的列名不能为空", index+1)
		}
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("字段名重复：%s", name)
		}
		if name != originalName {
			if _, reserved := originalNames[name]; reserved {
				return nil, fmt.Errorf("新列名 %s 与其他现有字段冲突；请先避免字段重命名冲突", name)
			}
		}
		seen[name] = struct{}{}
		if name != originalName {
			changes = append(changes, tableColumnChange{Action: "rename", Column: originalName, NewName: name})
		}
		newType := strings.TrimSpace(column.typ.Text())
		if newType == "" { return nil, fmt.Errorf("字段 %s 的类型不能为空", originalName) }
		newDefault := strings.TrimSpace(column.defaultValue.Text())
		newComment := column.comment.Text()
		change := tableColumnChange{Action: "modify", Column: name}
		if newType != column.original.Type {
			change.NewType = newType
		}
		if newDefault != column.original.DefaultExpression {
			change.Default = &newDefault
			change.DefaultKind = column.original.DefaultKind
			if change.DefaultKind == "" {
				change.DefaultKind = "DEFAULT"
			}
		}
		if newComment != column.original.Comment {
			change.Comment = &newComment
		}
		if change.NewType != "" || change.Default != nil || change.Comment != nil {
			changes = append(changes, change)
		}
	}
	for index, column := range f.added {
		name, columnType := strings.TrimSpace(column.name.Text()), strings.TrimSpace(column.typ.Text())
		if name == "" {
			return nil, fmt.Errorf("新增字段第 %d 行的列名不能为空", index+1)
		}
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("字段名重复：%s", name)
		}
		seen[name] = struct{}{}
		if columnType == "" {
			columnType = "String"
		}
		change := tableColumnChange{Action: "add", Column: name, NewType: columnType}
		if value := strings.TrimSpace(column.defaultValue.Text()); value != "" {
			change.Default = &value
			change.DefaultKind = "DEFAULT"
		}
		if comment := column.comment.Text(); comment != "" {
			change.Comment = &comment
		}
		if column.first {
			change.First = true
		} else {
			change.After = strings.TrimSpace(column.after.Text())
			if change.After != "" {
				if _, exists := seen[change.After]; !exists {
					return nil, fmt.Errorf("新增字段 %s 的 AFTER 目标不存在或已被删除：%s", name, change.After)
				}
			}
		}
		changes = append(changes, change)
	}
	if len(changes) == 0 {
		return nil, fmt.Errorf("表结构没有发生变化")
	}
	return changes, nil
}

func (f *editTableFormState) hasDrops() bool {
	for _, column := range f.columns {
		if column.drop {
			return true
		}
	}
	return false
}
