package driver

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// MySQLDialect MySQL方言实现
type MySQLDialect struct {
	*MySQLDriver
}

// NewMySQLDialect 创建MySQL方言实例
func NewMySQLDialect() *MySQLDialect {
	return &MySQLDialect{
		MySQLDriver: NewMySQLDriver(),
	}
}

// QuoteIdentifier 引用标识符，MySQL使用反引号
func (d *MySQLDialect) QuoteIdentifier(name string) string {
	parts := splitIdentifier(name)
	for i, part := range parts {
		parts[i] = "`" + part + "`"
	}
	return joinIdentifier(parts)
}

// BuildPagination 构建分页子句，MySQL使用LIMIT/OFFSET语法
func (d *MySQLDialect) BuildPagination(limit, offset int) string {
	if limit > 0 && offset > 0 {
		return fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)
	} else if limit > 0 {
		return fmt.Sprintf(" LIMIT %d", limit)
	} else if offset > 0 {
		// MySQL不支持只有OFFSET没有LIMIT，所以设置一个大数作为LIMIT
		return fmt.Sprintf(" LIMIT 18446744073709551615 OFFSET %d", offset)
	}
	return ""
}

// GetAutoIncrement 获取自增主键值，MySQL使用LAST_INSERT_ID()
func (d *MySQLDialect) GetAutoIncrement(column string) string {
	return "SELECT LAST_INSERT_ID()"
}

// SupportsReturning MySQL不支持RETURNING子句
func (d *MySQLDialect) SupportsReturning() bool {
	return false
}

// GetNextSequence 获取序列下一个值，MySQL不支持序列，使用AUTO_INCREMENT替代
func (d *MySQLDialect) GetNextSequence(sequenceName string) string {
	// MySQL不支持标准序列，使用自定义实现
	return fmt.Sprintf("(SELECT next_val FROM %s FOR UPDATE)", sequenceName)
}

// DataTypeMapping Go类型到MySQL类型的映射
func (d *MySQLDialect) DataTypeMapping(goType string) string {
	switch goType {
	case "int", "int8", "int16", "int32", "uint", "uint8", "uint16", "uint32":
		return "INT"
	case "int64", "uint64":
		return "BIGINT"
	case "float32":
		return "FLOAT"
	case "float64":
		return "DOUBLE"
	case "string":
		return "VARCHAR(255)"
	case "bool":
		return "TINYINT(1)"
	case "time.Time":
		return "DATETIME"
	case "[]byte":
		return "BLOB"
	case "[]int", "[]int64", "[]string", "[]float64":
		// MySQL不支持原生数组类型，使用JSON存储
		return "JSON"
	default:
		return "TEXT"
	}
}

// SupportsJSON MySQL 5.7+支持JSON类型
func (d *MySQLDialect) SupportsJSON() bool {
	return true
}

// SupportsArrays MySQL不支持原生数组类型
func (d *MySQLDialect) SupportsArrays() bool {
	return false
}

// Name 返回方言名称
func (d *MySQLDialect) Name() string {
	return "mysql"
}

// EscapeLike 转义LIKE表达式中的特殊字符
func (d *MySQLDialect) EscapeLike(value string) string {
	// MySQL使用反斜杠转义通配符
	escaped := strings.ReplaceAll(value, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "%", "\\%")
	escaped = strings.ReplaceAll(escaped, "_", "\\_")
	return escaped
}

// OpenWithConfig 使用配置打开数据库连接
func (d *MySQLDialect) OpenWithConfig(cfg Config) (*sql.DB, error) {
	return d.MySQLDriver.OpenWithConfig(cfg)
}

// Configure 配置数据库连接
func (d *MySQLDialect) Configure(db *sql.DB, cfg Config) error {
	return d.MySQLDriver.Configure(db, cfg)
}

// DefaultConfig MySQL默认配置
func (d *MySQLDialect) DefaultConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}

