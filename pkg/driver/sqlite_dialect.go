package driver

import (
	"database/sql"
	"fmt"
	"strings"
)

// SQLiteDialect SQLite方言实现
type SQLiteDialect struct {
	BaseDialect
}

// NewSQLiteDialect 创建SQLite方言实例
func NewSQLiteDialect() *SQLiteDialect {
	return &SQLiteDialect{
		BaseDialect: BaseDialect{
			DriverName: "sqlite3",
			QuoteChar:  `"`,
		},
	}
}

// Placeholder SQLite使用?作为占位符
func (d *SQLiteDialect) Placeholder(index int) string {
	return "?"
}

// BuildPagination 构建分页子句，SQLite使用LIMIT/OFFSET语法
func (d *SQLiteDialect) BuildPagination(limit, offset int) string {
	if limit > 0 && offset > 0 {
		return fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)
	} else if limit > 0 {
		return fmt.Sprintf(" LIMIT %d", limit)
	} else if offset > 0 {
		// SQLite不支持只有OFFSET没有LIMIT
		return fmt.Sprintf(" LIMIT -1 OFFSET %d", offset)
	}
	return ""
}

// GetAutoIncrement 获取自增主键值，SQLite使用last_insert_rowid()
func (d *SQLiteDialect) GetAutoIncrement(column string) string {
	return "SELECT last_insert_rowid()"
}

// SupportsReturning SQLite 3.35.0+支持RETURNING子句
func (d *SQLiteDialect) SupportsReturning() bool {
	// 默认假设支持，实际版本检测较复杂
	return true
}

// GetNextSequence 获取序列下一个值，SQLite不支持序列
func (d *SQLiteDialect) GetNextSequence(sequenceName string) string {
	// SQLite不支持序列
	return ""
}

// DataTypeMapping Go类型到SQLite类型的映射
func (d *SQLiteDialect) DataTypeMapping(goType string) string {
	// SQLite使用动态类型，但建议使用以下映射
	switch goType {
	case "int", "int8", "int16", "int32", "uint", "uint8", "uint16", "uint32", "int64", "uint64":
		return "INTEGER"
	case "float32", "float64":
		return "REAL"
	case "string":
		return "TEXT"
	case "bool":
		return "INTEGER" // SQLite没有布尔类型，用0/1表示
	case "time.Time":
		return "TEXT" // ISO8601字符串格式
	case "[]byte":
		return "BLOB"
	case "[]int", "[]int64", "[]string", "[]float64":
		// SQLite不支持原生数组类型，使用JSON或BLOB存储
		return "TEXT" // 存储为JSON字符串
	default:
		return "TEXT"
	}
}

// SupportsJSON SQLite通过JSON1扩展支持JSON
func (d *SQLiteDialect) SupportsJSON() bool {
	return true
}

// SupportsArrays SQLite不支持原生数组类型
func (d *SQLiteDialect) SupportsArrays() bool {
	return false
}

// Name 返回方言名称
func (d *SQLiteDialect) Name() string {
	return "sqlite3"
}

// EscapeLike 转义LIKE表达式中的特殊字符
func (d *SQLiteDialect) EscapeLike(value string) string {
	// SQLite使用反斜杠转义通配符
	escaped := strings.ReplaceAll(value, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "%", "\\%")
	escaped = strings.ReplaceAll(escaped, "_", "\\_")
	return escaped
}

// OpenWithConfig 使用配置打开SQLite数据库连接
func (d *SQLiteDialect) OpenWithConfig(cfg Config) (*sql.DB, error) {
	db, err := d.Open(cfg.DSN)
	if err != nil {
		return nil, err
	}
	if err := d.Configure(db, cfg); err != nil {
		return nil, err
	}
	return db, nil
}

// NewSQLite 创建SQLite数据库连接（便捷函数）
func NewSQLite(cfg Config) (*sql.DB, error) {
	dialect := NewSQLiteDialect()
	return dialect.OpenWithConfig(cfg)
}

// DefaultSQLiteConfig SQLite默认配置
func DefaultSQLiteConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxOpenConns:    1, // SQLite通常使用单个连接
		MaxIdleConns:    1,
		ConnMaxLifetime: 0, // 不限制连接生命周期
		ConnMaxIdleTime: 0,
	}
}