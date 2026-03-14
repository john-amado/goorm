package migration

import (
	"fmt"
	"strings"

	"goorm/pkg/driver"
)

// MigrationDialect 迁移方言接口
type MigrationDialect interface {
	// CreateTableSQL 生成创建表SQL
	CreateTableSQL(tableName string, columns []ColumnDef, options TableOptions) string
	
	// AlterTableAddColumnSQL 生成添加列SQL
	AlterTableAddColumnSQL(tableName string, column ColumnDef) string
	
	// AlterTableDropColumnSQL 生成删除列SQL
	AlterTableDropColumnSQL(tableName, columnName string) string
	
	// AlterTableModifyColumnSQL 生成修改列SQL
	AlterTableModifyColumnSQL(tableName string, column ColumnDef) string
	
	// AlterTableRenameColumnSQL 生成重命名列SQL
	AlterTableRenameColumnSQL(tableName, oldName, newName string) string
	
	// CreateIndexSQL 生成创建索引SQL
	CreateIndexSQL(indexName, tableName string, columns []string, unique bool) string
	
	// DropIndexSQL 生成删除索引SQL
	DropIndexSQL(indexName, tableName string) string
	
	// AddForeignKeySQL 生成添加外键SQL
	AddForeignKeySQL(constraintName, tableName, column, refTable, refColumn string) string
	
	// DropForeignKeySQL 生成删除外键SQL
	DropForeignKeySQL(constraintName, tableName string) string
	
	// VersionTableSQL 生成版本表SQL
	VersionTableSQL(tableName string) string
	
	// QuoteIdentifier 引用标识符
	QuoteIdentifier(name string) string
	
	// DataTypeMapping Go类型到数据库类型映射
	DataTypeMapping(goType string) string
}

// ColumnDef 列定义
type ColumnDef struct {
	Name       string
	Type       string
	Nullable   bool
	Default    string
	PrimaryKey bool
	AutoIncrement bool
	Unique     bool
	Comment    string
}

// TableOptions 表选项
type TableOptions struct {
	Engine      string // MySQL存储引擎
	Charset     string // 字符集
	Collation   string // 排序规则
	Comment     string // 表注释
}

// BaseMigrationDialect 基础迁移方言
type BaseMigrationDialect struct {
	dialect driver.Dialect
}

// NewBaseMigrationDialect 创建基础迁移方言
func NewBaseMigrationDialect(d driver.Dialect) *BaseMigrationDialect {
	return &BaseMigrationDialect{
		dialect: d,
	}
}

// CreateTableSQL 生成创建表SQL（基础实现）
func (d *BaseMigrationDialect) CreateTableSQL(tableName string, columns []ColumnDef, options TableOptions) string {
	var columnDefs []string
	
	for _, col := range columns {
		colDef := d.buildColumnDefinition(col)
		columnDefs = append(columnDefs, colDef)
	}
	
	// 添加主键约束
	var primaryKeys []string
	for _, col := range columns {
		if col.PrimaryKey {
			primaryKeys = append(primaryKeys, d.QuoteIdentifier(col.Name))
		}
	}
	
	if len(primaryKeys) > 0 {
		columnDefs = append(columnDefs, fmt.Sprintf("PRIMARY KEY (%s)", strings.Join(primaryKeys, ", ")))
	}
	
	// 构建SQL
	sql := fmt.Sprintf("CREATE TABLE %s (\n  %s\n)", 
		d.QuoteIdentifier(tableName), 
		strings.Join(columnDefs, ",\n  "))
	
	// 添加表选项
	if options.Comment != "" {
		sql += fmt.Sprintf(" COMMENT '%s'", strings.ReplaceAll(options.Comment, "'", "''"))
	}
	
	return sql
}

// buildColumnDefinition 构建列定义
func (d *BaseMigrationDialect) buildColumnDefinition(col ColumnDef) string {
	colDef := d.QuoteIdentifier(col.Name) + " " + col.Type
	
	if !col.Nullable {
		colDef += " NOT NULL"
	}
	
	if col.Default != "" {
		colDef += " DEFAULT " + col.Default
	}
	
	if col.AutoIncrement {
		colDef += " AUTO_INCREMENT"
	}
	
	if col.Unique && !col.PrimaryKey {
		colDef += " UNIQUE"
	}
	
	if col.Comment != "" {
		colDef += fmt.Sprintf(" COMMENT '%s'", strings.ReplaceAll(col.Comment, "'", "''"))
	}
	
	return colDef
}

// AlterTableAddColumnSQL 生成添加列SQL
func (d *BaseMigrationDialect) AlterTableAddColumnSQL(tableName string, column ColumnDef) string {
	colDef := d.buildColumnDefinition(column)
	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", 
		d.QuoteIdentifier(tableName), colDef)
}

// AlterTableDropColumnSQL 生成删除列SQL
func (d *BaseMigrationDialect) AlterTableDropColumnSQL(tableName, columnName string) string {
	return fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", 
		d.QuoteIdentifier(tableName), d.QuoteIdentifier(columnName))
}

// AlterTableModifyColumnSQL 生成修改列SQL
func (d *BaseMigrationDialect) AlterTableModifyColumnSQL(tableName string, column ColumnDef) string {
	colDef := d.buildColumnDefinition(column)
	return fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s", 
		d.QuoteIdentifier(tableName), colDef)
}

// AlterTableRenameColumnSQL 生成重命名列SQL
func (d *BaseMigrationDialect) AlterTableRenameColumnSQL(tableName, oldName, newName string) string {
	return fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s", 
		d.QuoteIdentifier(tableName), d.QuoteIdentifier(oldName), d.QuoteIdentifier(newName))
}

// CreateIndexSQL 生成创建索引SQL
func (d *BaseMigrationDialect) CreateIndexSQL(indexName, tableName string, columns []string, unique bool) string {
	indexType := "INDEX"
	if unique {
		indexType = "UNIQUE INDEX"
	}
	
	quotedColumns := make([]string, len(columns))
	for i, col := range columns {
		quotedColumns[i] = d.QuoteIdentifier(col)
	}
	
	return fmt.Sprintf("CREATE %s %s ON %s (%s)", 
		indexType, d.QuoteIdentifier(indexName), d.QuoteIdentifier(tableName),
		strings.Join(quotedColumns, ", "))
}

// DropIndexSQL 生成删除索引SQL
func (d *BaseMigrationDialect) DropIndexSQL(indexName, tableName string) string {
	return fmt.Sprintf("DROP INDEX %s ON %s", 
		d.QuoteIdentifier(indexName), d.QuoteIdentifier(tableName))
}

// AddForeignKeySQL 生成添加外键SQL
func (d *BaseMigrationDialect) AddForeignKeySQL(constraintName, tableName, column, refTable, refColumn string) string {
	return fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s (%s)", 
		d.QuoteIdentifier(tableName), d.QuoteIdentifier(constraintName), 
		d.QuoteIdentifier(column), d.QuoteIdentifier(refTable), d.QuoteIdentifier(refColumn))
}

// DropForeignKeySQL 生成删除外键SQL
func (d *BaseMigrationDialect) DropForeignKeySQL(constraintName, tableName string) string {
	return fmt.Sprintf("ALTER TABLE %s DROP FOREIGN KEY %s", 
		d.QuoteIdentifier(tableName), d.QuoteIdentifier(constraintName))
}

// VersionTableSQL 生成版本表SQL
func (d *BaseMigrationDialect) VersionTableSQL(tableName string) string {
	// 通用版本表结构
	return fmt.Sprintf(`
CREATE TABLE IF NOT EXISTS %s (
	id VARCHAR(255) PRIMARY KEY,
	version VARCHAR(50) NOT NULL,
	description TEXT,
	applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	success BOOLEAN NOT NULL DEFAULT true,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_version (version),
	INDEX idx_applied_at (applied_at)
)`, d.QuoteIdentifier(tableName))
}

// QuoteIdentifier 引用标识符
func (d *BaseMigrationDialect) QuoteIdentifier(name string) string {
	if d.dialect != nil {
		return d.dialect.QuoteIdentifier(name)
	}
	// 默认实现
	return `"` + name + `"`
}

// DataTypeMapping Go类型到数据库类型映射
func (d *BaseMigrationDialect) DataTypeMapping(goType string) string {
	if d.dialect != nil {
		return d.dialect.DataTypeMapping(goType)
	}
	
	// 默认映射
	switch goType {
	case "int", "int8", "int16", "int32", "uint", "uint8", "uint16", "uint32":
		return "INTEGER"
	case "int64", "uint64":
		return "BIGINT"
	case "float32":
		return "FLOAT"
	case "float64":
		return "DOUBLE"
	case "string":
		return "VARCHAR(255)"
	case "bool":
		return "BOOLEAN"
	case "time.Time":
		return "TIMESTAMP"
	case "[]byte":
		return "BLOB"
	default:
		return "TEXT"
	}
}

// MySQLMigrationDialect MySQL迁移方言
type MySQLMigrationDialect struct {
	*BaseMigrationDialect
}

// NewMySQLMigrationDialect 创建MySQL迁移方言
func NewMySQLMigrationDialect() *MySQLMigrationDialect {
	base := NewBaseMigrationDialect(nil)
	return &MySQLMigrationDialect{
		BaseMigrationDialect: base,
	}
}

// VersionTableSQL MySQL版本表SQL
func (d *MySQLMigrationDialect) VersionTableSQL(tableName string) string {
	return fmt.Sprintf(`
CREATE TABLE IF NOT EXISTS %s (
	id VARCHAR(255) PRIMARY KEY,
	version VARCHAR(50) NOT NULL,
	description TEXT,
	applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	success TINYINT(1) NOT NULL DEFAULT 1,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_version (version),
	INDEX idx_applied_at (applied_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`, d.QuoteIdentifier(tableName))
}

// PostgreSQLMigrationDialect PostgreSQL迁移方言
type PostgreSQLMigrationDialect struct {
	*BaseMigrationDialect
}

// NewPostgreSQLMigrationDialect 创建PostgreSQL迁移方言
func NewPostgreSQLMigrationDialect() *PostgreSQLMigrationDialect {
	base := NewBaseMigrationDialect(nil)
	return &PostgreSQLMigrationDialect{
		BaseMigrationDialect: base,
	}
}

// VersionTableSQL PostgreSQL版本表SQL
func (d *PostgreSQLMigrationDialect) VersionTableSQL(tableName string) string {
	return fmt.Sprintf(`
CREATE TABLE IF NOT EXISTS %s (
	id VARCHAR(255) PRIMARY KEY,
	version VARCHAR(50) NOT NULL,
	description TEXT,
	applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	success BOOLEAN NOT NULL DEFAULT true,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
)`, d.QuoteIdentifier(tableName))
}

// CreateIndexSQL PostgreSQL创建索引SQL
func (d *PostgreSQLMigrationDialect) CreateIndexSQL(indexName, tableName string, columns []string, unique bool) string {
	indexType := "INDEX"
	if unique {
		indexType = "UNIQUE INDEX"
	}
	
	quotedColumns := make([]string, len(columns))
	for i, col := range columns {
		quotedColumns[i] = d.QuoteIdentifier(col)
	}
	
	return fmt.Sprintf("CREATE %s %s ON %s (%s)", 
		indexType, d.QuoteIdentifier(indexName), d.QuoteIdentifier(tableName),
		strings.Join(quotedColumns, ", "))
}

// SQLiteMigrationDialect SQLite迁移方言
type SQLiteMigrationDialect struct {
	*BaseMigrationDialect
}

// NewSQLiteMigrationDialect 创建SQLite迁移方言
func NewSQLiteMigrationDialect() *SQLiteMigrationDialect {
	base := NewBaseMigrationDialect(nil)
	return &SQLiteMigrationDialect{
		BaseMigrationDialect: base,
	}
}

// VersionTableSQL SQLite版本表SQL
func (d *SQLiteMigrationDialect) VersionTableSQL(tableName string) string {
	return fmt.Sprintf(`
CREATE TABLE IF NOT EXISTS %s (
	id TEXT PRIMARY KEY,
	version TEXT NOT NULL,
	description TEXT,
	applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	success INTEGER NOT NULL DEFAULT 1,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
)`, d.QuoteIdentifier(tableName))
}

// GetMigrationDialect 根据驱动获取迁移方言
func GetMigrationDialect(driverName string) MigrationDialect {
	switch driverName {
	case "mysql":
		return NewMySQLMigrationDialect()
	case "postgres", "postgresql":
		return NewPostgreSQLMigrationDialect()
	case "sqlite", "sqlite3":
		return NewSQLiteMigrationDialect()
	default:
		return NewBaseMigrationDialect(nil)
	}
}