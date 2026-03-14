package driver

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Dialect 数据库方言接口
// 扩展Driver接口，提供数据库特定的SQL语法支持
type Dialect interface {
	Driver
	
	// QuoteIdentifier 引用标识符（表名、列名等）
	QuoteIdentifier(name string) string
	
	// BuildPagination 构建分页子句
	// limit: 每页记录数，0表示不限制
	// offset: 偏移量，0表示从第一行开始
	BuildPagination(limit, offset int) string
	
	// GetAutoIncrement 获取自增主键值的SQL片段
	// 例如：MySQL的"SELECT LAST_INSERT_ID()"，PostgreSQL的"RETURNING id"
	GetAutoIncrement(column string) string
	
	// SupportsReturning 是否支持RETURNING子句
	SupportsReturning() bool
	
	// GetNextSequence 获取序列下一个值的SQL
	// sequenceName: 序列名称
	GetNextSequence(sequenceName string) string
	
	// DataTypeMapping Go类型到数据库类型的映射
	DataTypeMapping(goType string) string
	
	// SupportsJSON 是否支持JSON类型
	SupportsJSON() bool
	
	// SupportsArrays 是否支持数组类型
	SupportsArrays() bool
	
	// Name 返回方言名称
	Name() string
	
	// EscapeLike 转义LIKE表达式中的特殊字符
	EscapeLike(value string) string
}

// LockConfig 锁配置（从builder包复制，避免循环依赖）
type LockConfig struct {
	Mode       string // 锁模式：FOR UPDATE, FOR SHARE等
	Timeout    int    // 锁等待超时时间（秒），0表示不超时
	NoWait     bool   // 是否不等待锁（NOWAIT）
	SkipLocked bool   // 是否跳过已锁定的行（SKIP LOCKED）
}

// BaseDialect 基础方言实现
type BaseDialect struct {
	DriverName string
	QuoteChar  string // 引用标识符的字符
}

func (d *BaseDialect) Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open(d.DriverName, dsn)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func (d *BaseDialect) Placeholder(index int) string {
	return "?"
}

func (d *BaseDialect) QuoteIdentifier(name string) string {
	if d.QuoteChar == "" {
		return name
	}
	parts := strings.Split(name, ".")
	for i, part := range parts {
		parts[i] = d.QuoteChar + part + d.QuoteChar
	}
	return strings.Join(parts, ".")
}

func (d *BaseDialect) BuildPagination(limit, offset int) string {
	if limit > 0 && offset > 0 {
		return fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)
	} else if limit > 0 {
		return fmt.Sprintf(" LIMIT %d", limit)
	} else if offset > 0 {
		return fmt.Sprintf(" OFFSET %d", offset)
	}
	return ""
}

func (d *BaseDialect) GetAutoIncrement(column string) string {
	// 默认实现，返回空字符串，表示不支持或需要额外处理
	return ""
}

func (d *BaseDialect) SupportsReturning() bool {
	return false
}

func (d *BaseDialect) GetNextSequence(sequenceName string) string {
	return fmt.Sprintf("NEXTVAL('%s')", sequenceName)
}

func (d *BaseDialect) DataTypeMapping(goType string) string {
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

func (d *BaseDialect) SupportsJSON() bool {
	return false
}

func (d *BaseDialect) SupportsArrays() bool {
	return false
}

func (d *BaseDialect) Name() string {
	return d.DriverName
}

func (d *BaseDialect) EscapeLike(value string) string {
	// 转义通配符：%, _, \, [, ], ^
	escaped := strings.ReplaceAll(value, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "%", "\\%")
	escaped = strings.ReplaceAll(escaped, "_", "\\_")
	escaped = strings.ReplaceAll(escaped, "[", "\\[")
	escaped = strings.ReplaceAll(escaped, "]", "\\]")
	escaped = strings.ReplaceAll(escaped, "^", "\\^")
	return escaped
}

// Configure 配置数据库连接
func (d *BaseDialect) Configure(db *sql.DB, cfg Config) error {
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	if cfg.ConnMaxIdleTime > 0 {
		db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}
	return db.Ping()
}

// DefaultConfig 默认配置
func (d *BaseDialect) DefaultConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}

// splitIdentifier 分割标识符（处理带schema的情况，如 "schema.table"）
func splitIdentifier(name string) []string {
	return strings.Split(name, ".")
}

// joinIdentifier 连接标识符部分
func joinIdentifier(parts []string) string {
	return strings.Join(parts, ".")
}