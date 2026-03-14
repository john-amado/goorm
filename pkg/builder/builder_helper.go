package builder

import (
	"database/sql"

	"goorm/pkg/driver"
	"goorm/pkg/mapper"
)

// NewWithModel 通过模型实例创建查询构建器
// 自动检测是否使用生成代码或反射
// 示例: qb := NewWithModel(db, &User{})
func NewWithModel(db *sql.DB, model interface{}) *QueryBuilder {
	meta := mapper.For(model)
	return &QueryBuilder{
		exec:    db,
		meta:    meta,
		driver:  driver.NewMySQLDriver(),
		table:   meta.TableName(),
		columns: meta.ColumnNames(),
	}
}

// NewWithModelAndDriver 通过模型实例和指定驱动创建查询构建器
// 示例: qb := NewWithModelAndDriver(db, &User{}, driver.NewPostgresDriver())
func NewWithModelAndDriver(db *sql.DB, model interface{}, drv driver.Driver) *QueryBuilder {
	meta := mapper.For(model)
	return &QueryBuilder{
		exec:    db,
		meta:    meta,
		driver:  drv,
		table:   meta.TableName(),
		columns: meta.ColumnNames(),
	}
}

// NewWithModelAndTx 通过模型实例和事务创建查询构建器
// 示例: qb := NewWithModelAndTx(tx, &User{})
func NewWithModelAndTx(tx *sql.Tx, model interface{}) *QueryBuilder {
	meta := mapper.For(model)
	return &QueryBuilder{
		exec:    tx,
		meta:    meta,
		driver:  driver.NewMySQLDriver(),
		table:   meta.TableName(),
		columns: meta.ColumnNames(),
	}
}

// AutoGenerate 尝试自动生成所有模型的代码
// 开发时调用，扫描项目并生成缺失的代码
func AutoGenerate() error {
	// TODO: 实现自动扫描和生成
	// 1. 扫描项目中的模型文件
	// 2. 检查是否有生成代码
	// 3. 调用generator生成缺失的代码
	return nil
}

// SetMode 设置运行模式（方便用户调用）
func SetMode(mode mapper.Mode) {
	mapper.SetMode(mode)
}

// EnableDevMode 启用开发模式（自动生成代码）
func EnableDevMode() {
	// 设置开发模式环境变量
	// 在refcache包中会检查这个环境变量
	// 实际实现应该设置环境变量或全局标志
}

// ForceGenerated 强制使用生成代码模式
func ForceGenerated() {
	mapper.SetMode(mapper.ModeGenerated)
}

// ForceReflect 强制使用反射模式
func ForceReflect() {
	mapper.SetMode(mapper.ModeReflect)
}