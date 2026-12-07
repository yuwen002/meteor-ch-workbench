package fyneapp

import (
	"fmt"
	"strings"
)

// 本文件从旧版 Wails/Vue 的 utils/ddl.ts 移植，提供可视化建表 / 编辑表的 SQL 生成。

var clickhouseEngines = []string{
	"MergeTree", "ReplacingMergeTree", "ReplacingMergeTree(version)",
	"CollapsingMergeTree(sign)", "SummingMergeTree", "AggregatingMergeTree",
	"VersionedCollapsingMergeTree(sign, version)", "Memory", "TinyLog", "Log", "Null",
	"View", "MaterializedView", "Dictionary", "Kafka", "RabbitMQ", "URL", "File(CSV)",
	"File(JSON)", "HDFS", "S3", "JDBC", "MySQL", "PostgreSQL", "MongoDB", "Redis", "Distributed",
}

var clickhouseTypes = []string{
	"String", "Int8", "Int16", "Int32", "Int64", "Int128", "Int256",
	"UInt8", "UInt16", "UInt32", "UInt64", "UInt128", "UInt256",
	"Float32", "Float64", "Decimal(10, 0)", "Decimal(10, 2)", "Decimal(18, 4)",
	"Decimal128(4)", "Decimal256(8)", "Boolean", "Date", "Date32", "DateTime",
	"DateTime64(3)", "DateTime64(6)", "UUID", "IPv4", "IPv6", "JSON", "Object",
	"Array(String)", "Array(Int32)", "Array(UInt64)", "Array(Float64)",
	"Map(String, String)", "Map(String, Int64)", "LowCardinality(String)",
	"LowCardinality(Int32)", "Nullable(String)", "Nullable(Int32)", "Nullable(UInt64)",
	"Nullable(Float64)", "Nullable(DateTime)", "FixedString(16)", "FixedString(32)",
	"FixedString(64)", "Enum8('A' = 1, 'B' = 2)", "Enum16",
}

// isMergeTreeFamily 判断引擎是否需要 ORDER BY 子句。
func isMergeTreeFamily(engine string) bool {
	switch engine {
	case "MergeTree", "ReplacingMergeTree", "ReplacingMergeTree(version)",
		"CollapsingMergeTree(sign)", "SummingMergeTree", "AggregatingMergeTree",
		"VersionedCollapsingMergeTree(sign, version)":
		return true
	}
	return false
}

type ddlColumn struct {
	Name    string
	Type    string
	Default string
	Comment string
}

type createTableDef struct {
	Database    string
	Table       string
	Comment     string
	Engine      string
	OrderBy     string
	PartitionBy string
	PrimaryKey  string
	Settings    string
	Columns     []ddlColumn
}

func sqlComment(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func buildCreateTableSQL(def createTableDef) string {
	if strings.TrimSpace(def.Table) == "" || len(def.Columns) == 0 {
		return ""
	}
	var lines []string
	for _, c := range def.Columns {
		if strings.TrimSpace(c.Name) == "" || strings.TrimSpace(c.Type) == "" {
			continue
		}
		line := "  " + quoteColumn(c.Name) + " " + c.Type
		if strings.TrimSpace(c.Default) != "" {
			line += " DEFAULT " + strings.TrimSpace(c.Default)
		}
		if strings.TrimSpace(c.Comment) != "" {
			line += " COMMENT " + sqlComment(c.Comment)
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return ""
	}
	engine := def.Engine
	if engine == "" {
		engine = "MergeTree"
	}
	sql := fmt.Sprintf("CREATE TABLE %s.%s (\n%s\n) ENGINE = %s",
		quoteColumn(def.Database), quoteColumn(def.Table), strings.Join(lines, ",\n"), engine)
	if strings.TrimSpace(def.OrderBy) != "" {
		sql += "\nORDER BY (" + strings.TrimSpace(def.OrderBy) + ")"
	} else if isMergeTreeFamily(engine) {
		sql += "\nORDER BY tuple()"
	}
	if strings.TrimSpace(def.PartitionBy) != "" {
		sql += "\nPARTITION BY " + strings.TrimSpace(def.PartitionBy)
	}
	if strings.TrimSpace(def.PrimaryKey) != "" {
		sql += "\nPRIMARY KEY (" + strings.TrimSpace(def.PrimaryKey) + ")"
	}
	if strings.TrimSpace(def.Comment) != "" {
		sql += "\nCOMMENT " + sqlComment(def.Comment)
	}
	if strings.TrimSpace(def.Settings) != "" {
		sql += "\nSETTINGS " + strings.TrimSpace(def.Settings)
	}
	return sql
}

type alterChange struct {
	Kind       string // add / drop / rename / modify
	Column     string
	NewName    string
	NewType    string
	NewDefault string
	NewComment string
	First      bool
	After      string
}

func buildAlterTableSQL(database, table string, changes []alterChange) []string {
	fullName := quoteColumn(database) + "." + quoteColumn(table)
	var stmts []string
	for _, c := range changes {
		switch c.Kind {
		case "drop":
			stmts = append(stmts, fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", fullName, quoteColumn(c.Column)))
		case "rename":
			if c.NewName != "" {
				stmts = append(stmts, fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s", fullName, quoteColumn(c.Column), quoteColumn(c.NewName)))
			}
		case "modify":
			var parts []string
			if c.NewType != "" {
				parts = append(parts, "TYPE "+c.NewType)
			}
			if c.NewDefault != "" {
				parts = append(parts, "DEFAULT "+c.NewDefault)
			}
			if c.NewComment != "" {
				parts = append(parts, "COMMENT "+sqlComment(c.NewComment))
			}
			if len(parts) > 0 {
				stmts = append(stmts, fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s %s", fullName, quoteColumn(c.Column), strings.Join(parts, " ")))
			}
		case "add":
			colDef := quoteColumn(c.Column) + " " + c.NewType
			if colDef == quoteColumn(c.Column)+" " {
				colDef = quoteColumn(c.Column) + " String"
			}
			if c.NewDefault != "" {
				colDef += " DEFAULT " + c.NewDefault
			}
			if c.NewComment != "" {
				colDef += " COMMENT " + sqlComment(c.NewComment)
			}
			pos := ""
			if c.First {
				pos = " FIRST"
			} else if c.After != "" {
				pos = " AFTER " + quoteColumn(c.After)
			}
			stmts = append(stmts, fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s%s", fullName, colDef, pos))
		}
	}
	return stmts
}
