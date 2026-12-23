package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	queryapp "github.com/yuwen002/meteor-ch-workbench/internal/application/query"
)

// alterConfirmationSnapshot 将执行目标和完整语句序列绑定为确认快照。
func alterConfirmationSnapshot(database, table string, statements []string) string {
	return database + "\\x00" + table + "\\x00" + strings.Join(statements, "\\x00")
}

// isEditTableApplyForForm 确保异步执行结果只回写到发起该操作的表单目标。
func isEditTableApplyForForm(form *editTableFormState, result editTableApplyResult) bool {
	return form != nil && form.connectionID != "" && form.connectionID == result.connectionID && form.database == result.database && form.table == result.table
}

// executeAlterStatements 按生成顺序逐条执行；遇到第一条失败立即停止，返回已成功数量和失败语句。
func executeAlterStatements(ctx context.Context, statements []string, execute func(context.Context, string) error) (int, string, error) {
	completed := 0
	for _, statement := range statements {
		if err := ctx.Err(); err != nil {
			return completed, statement, err
		}
		if err := execute(ctx, statement); err != nil {
			return completed, statement, err
		}
		completed++
	}
	return completed, "", nil
}

func (s *workspace) applyEditTableChanges() {
	f := &s.editTableForm
	if !s.connected || s.selectedID == "" {
		f.error = "请先连接数据库，再应用表结构变更。"
		return
	}
	changes, err := f.changes()
	if err != nil {
		f.error = err.Error()
		return
	}
	statements, err := buildAlterTableSQL(f.database, f.table, changes)
	if err != nil {
		f.confirmApply = false
		f.confirmSQL = ""
		f.error = err.Error()
		return
	}
	snapshot := alterConfirmationSnapshot(f.database, f.table, statements)
	if !f.confirmApply || f.confirmSQL != snapshot {
		f.confirmApply = true
		f.confirmSQL = snapshot
		if f.hasDrops() {
			f.error = "此操作包含 DROP COLUMN，执行后该列数据将被删除。再次点击“确认应用”后才会执行；每条 ALTER 独立提交，失败时不会自动回滚已成功语句。"
		} else {
			f.error = fmt.Sprintf("即将对 %s.%s 执行 %d 条 ALTER 语句。每条语句独立执行，失败后停止且不回滚此前成功的语句；再次点击确认继续。", f.database, f.table, len(statements))
		}
		return
	}
	if s.editTableForm.applying {
		return
	}
	if f.connectionID == "" || f.connectionID != s.selectedID || f.database != s.selectedDatabase {
		f.error = "当前连接或数据库与编辑目标不一致。请切回打开表结构时使用的连接和数据库，再应用变更。"
		return
	}
	connectionID := s.selectedID
	database, table := f.database, f.table
	f.applying = true
	f.error = "正在逐条执行 ALTER…"
	parent := s.lifecycleCtx
	if parent == nil {
		parent = s.lifecycleParent()
	}
	s.goWorker(func() {
		ctx, cancel := context.WithTimeout(parent, 3*time.Minute)
		defer cancel()
		completed, failed, execErr := executeAlterStatements(ctx, statements, func(ctx context.Context, statement string) error {
			_, err := s.services.Queries.Execute(ctx, queryapp.Request{
				ConnectionID: connectionID,
				SQL: strings.TrimSpace(statement),
				Mode: queryapp.ModeExec,
				Timeout: 45*time.Second,
			}, nil, nil)
			return err
		})
		result := editTableApplyResult{connectionID: connectionID, database: database, table: table, statements: statements, completed: completed, failedStatement: failed, err: execErr}
		if execErr == nil {
			result.columns, result.err = s.services.Metadata.GetTableSchema(ctx, connectionID, database, table)
			if result.err == nil {
				result.details, result.err = s.services.Metadata.GetTableDetails(ctx, connectionID, database, table)
			}
		}
		select {
		case s.editTableApplyResults <- result:
		case <-parent.Done():
			return
		}
		s.window.Invalidate()
	})
}
