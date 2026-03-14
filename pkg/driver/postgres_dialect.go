package driver

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// PostgresDialect PostgreSQL方言实现
type PostgresDialect struct {
	*PostgresDriver
}

// NewPostgresDialect 创建PostgreSQL方言实例
func NewPostgresDialect() *PostgresDialect {
	return &PostgresDialect{
		PostgresDriver: NewPostgresDriver(),
	}
}

// QuoteIdentifier 引用标识符，PostgreSQL使用双引号
func (d *PostgresDialect) QuoteIdentifier(name string) string {
	parts := splitIdentifier(name)
	for i, part := range parts {
		parts[i] = `"` + part + `"`
	}
	return joinIdentifier(parts)
}

// BuildPagination 构建分页子句，PostgreSQL使用LIMIT/OFFSET语法
func (d *PostgresDialect) BuildPagination(limit, offset int) string {
	if limit > 0 && offset > 0 {
		return fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)
	} else if limit > 0 {
		return fmt.Sprintf(" LIMIT %d", limit)
	} else if offset > 0 {
		return fmt.Sprintf(" OFFSET %d", offset)
	}
	return ""
}

// GetAutoIncrement 获取自增主键值，PostgreSQL使用RETURNING子句
func (d *PostgresDialect) GetAutoIncrement(column string) string {
	// PostgreSQL使用RETURNING子句，这里返回空字符串，实际在插入语句中处理
	return ""
}

// SupportsReturning PostgreSQL支持RETURNING子句
func (d *PostgresDialect) SupportsReturning() bool {
	return true
}

// GetNextSequence 获取序列下一个值，PostgreSQL使用nextval函数
func (d *PostgresDialect) GetNextSequence(sequenceName string) string {
	return fmt.Sprintf("nextval('%s')", sequenceName)
}

// DataTypeMapping Go类型到PostgreSQL类型的映射
func (d *PostgresDialect) DataTypeMapping(goType string) string {
	switch goType {
	case "int", "int8", "int16", "int32", "uint", "uint8", "uint16", "uint32":
		return "INTEGER"
	case "int64", "uint64":
		return "BIGINT"
	case "float32":
		return "REAL"
	case "float64":
		return "DOUBLE PRECISION"
	case "string":
		return "VARCHAR"
	case "bool":
		return "BOOLEAN"
	case "time.Time":
		return "TIMESTAMP"
	case "[]byte":
		return "BYTEA"
	case "[]int":
		return "INTEGER[]"
	case "[]int64":
		return "BIGINT[]"
	case "[]string":
		return "TEXT[]"
	case "[]float64":
		return "DOUBLE PRECISION[]"
	default:
		return "TEXT"
	}
}

// SupportsJSON PostgreSQL支持JSON和JSONB类型
func (d *PostgresDialect) SupportsJSON() bool {
	return true
}

// SupportsArrays PostgreSQL支持原生数组类型
func (d *PostgresDialect) SupportsArrays() bool {
	return true
}

// Name 返回方言名称
func (d *PostgresDialect) Name() string {
	return "postgres"
}

// EscapeLike 转义LIKE表达式中的特殊字符
func (d *PostgresDialect) EscapeLike(value string) string {
	// PostgreSQL使用反斜杠转义通配符
	escaped := strings.ReplaceAll(value, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "%", "\\%")
	escaped = strings.ReplaceAll(escaped, "_", "\\_")
	return escaped
}

// OpenWithConfig 使用配置打开数据库连接
func (d *PostgresDialect) OpenWithConfig(cfg Config) (*sql.DB, error) {
	return d.PostgresDriver.OpenWithConfig(cfg)
}

// Configure 配置数据库连接
func (d *PostgresDialect) Configure(db *sql.DB, cfg Config) error {
	return d.PostgresDriver.Configure(db, cfg)
}

// DefaultConfig PostgreSQL默认配置
func (d *PostgresDialect) DefaultConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}

