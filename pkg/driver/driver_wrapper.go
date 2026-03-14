package driver

import (
	"fmt"
	"strings"
)

// DriverWrapper 将Driver包装为Dialect的适配器
type DriverWrapper struct {
	Driver
	driverName string
}

// NewDriverWrapper 创建Driver包装器
func NewDriverWrapper(drv Driver, name string) *DriverWrapper {
	return &DriverWrapper{
		Driver:     drv,
		driverName: name,
	}
}

// QuoteIdentifier 引用标识符，默认不引用
func (w *DriverWrapper) QuoteIdentifier(name string) string {
	return name
}

// BuildPagination 构建分页子句，默认使用LIMIT/OFFSET
func (w *DriverWrapper) BuildPagination(limit, offset int) string {
	if limit > 0 && offset > 0 {
		return fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)
	} else if limit > 0 {
		return fmt.Sprintf(" LIMIT %d", limit)
	} else if offset > 0 {
		// 默认不支持只有OFFSET没有LIMIT
		return fmt.Sprintf(" LIMIT 18446744073709551615 OFFSET %d", offset)
	}
	return ""
}

// GetAutoIncrement 获取自增主键值，默认返回空字符串
func (w *DriverWrapper) GetAutoIncrement(column string) string {
	return ""
}

// SupportsReturning 是否支持RETURNING子句，默认不支持
func (w *DriverWrapper) SupportsReturning() bool {
	return false
}

// GetNextSequence 获取序列下一个值，默认实现
func (w *DriverWrapper) GetNextSequence(sequenceName string) string {
	return fmt.Sprintf("NEXTVAL('%s')", sequenceName)
}

// DataTypeMapping Go类型到数据库类型的映射，默认实现
func (w *DriverWrapper) DataTypeMapping(goType string) string {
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

// SupportsJSON 是否支持JSON类型，默认不支持
func (w *DriverWrapper) SupportsJSON() bool {
	return false
}

// SupportsArrays 是否支持数组类型，默认不支持
func (w *DriverWrapper) SupportsArrays() bool {
	return false
}

// Name 返回驱动名称
func (w *DriverWrapper) Name() string {
	return w.driverName
}

// EscapeLike 转义LIKE表达式中的特殊字符
func (w *DriverWrapper) EscapeLike(value string) string {
	escaped := strings.ReplaceAll(value, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "%", "\\%")
	escaped = strings.ReplaceAll(escaped, "_", "\\_")
	return escaped
}

// AsDialect 将Driver转换为Dialect
// 如果Driver已经是Dialect，直接返回；否则包装它
func AsDialect(drv Driver, name string) Dialect {
	if dialect, ok := drv.(Dialect); ok {
		return dialect
	}
	return NewDriverWrapper(drv, name)
}

// DefaultDialect 根据驱动名称获取默认方言
func DefaultDialect(driverName string) Dialect {
	switch driverName {
	case "mysql":
		return NewMySQLDialect()
	case "postgres":
		return NewPostgresDialect()
	case "sqlite3":
		return NewSQLiteDialect()
	default:
		// 创建默认驱动并包装
		drv := &BaseDriver{DriverName: driverName}
		return NewDriverWrapper(drv, driverName)
	}
}