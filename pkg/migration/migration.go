// Package migration 提供数据库架构迁移工具。
package migration

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Migration 迁移接口
type Migration interface {
	// ID 返回迁移的唯一标识符（通常是版本号+名称）
	ID() string
	
	// Up 执行迁移
	Up(ctx context.Context, tx *sql.Tx) error
	
	// Down 回滚迁移
	Down(ctx context.Context, tx *sql.Tx) error
	
	// Description 返回迁移描述
	Description() string
	
	// Version 返回迁移版本号
	Version() string
	
	// CreatedAt 返回迁移创建时间
	CreatedAt() time.Time
}

// MigrationRecord 迁移记录（存储在数据库中的版本信息）
type MigrationRecord struct {
	ID          string    `db:"id"`
	Version     string    `db:"version"`
	Description string    `db:"description"`
	AppliedAt   time.Time `db:"applied_at"`
	Duration    int64     `db:"duration_ms"` // 执行耗时（毫秒）
	Success     bool      `db:"success"`
}

// MigrationDirection 迁移方向
type MigrationDirection int

const (
	DirectionUp MigrationDirection = iota
	DirectionDown
)

// MigrationStatus 迁移状态
type MigrationStatus struct {
	Migration Migration
	Applied   bool
	Record    *MigrationRecord
}

// MigrationError 迁移错误
type MigrationError struct {
	MigrationID string
	Direction   MigrationDirection
	Err         error
}

func (e *MigrationError) Error() string {
	return fmt.Sprintf("迁移 %s 执行失败（方向: %v）: %v", e.MigrationID, e.Direction, e.Err)
}

func (e *MigrationError) Unwrap() error {
	return e.Err
}

// MigrationConfig 迁移配置
type MigrationConfig struct {
	// TableName 迁移记录表名
	TableName string
	
	// Dialect 数据库方言
	Dialect interface{}
	
	// DryRun 是否仅生成SQL而不执行
	DryRun bool
	
	// Verbose 是否输出详细日志
	Verbose bool
	
	// AllowOutOfOrder 是否允许无序执行迁移
	AllowOutOfOrder bool
	
	// ValidateOnStart 启动时验证已应用的迁移是否存在
	ValidateOnStart bool
	
	// TransactionMode 事务模式
	TransactionMode TransactionMode
}

// TransactionMode 事务模式
type TransactionMode int

const (
	// TransactionPerMigration 每个迁移单独事务
	TransactionPerMigration TransactionMode = iota
	
	// TransactionAll 所有迁移在一个事务中
	TransactionAll
	
	// TransactionNone 不使用事务
	TransactionNone
)

// DefaultConfig 默认配置
func DefaultConfig() MigrationConfig {
	return MigrationConfig{
		TableName:       "schema_migrations",
		DryRun:          false,
		Verbose:         false,
		AllowOutOfOrder: false,
		ValidateOnStart: true,
		TransactionMode: TransactionPerMigration,
	}
}

// MigrationSource 迁移源接口（用于获取迁移文件）
type MigrationSource interface {
	// GetMigrations 获取所有迁移
	GetMigrations() ([]Migration, error)
	
	// GetMigrationByID 根据ID获取迁移
	GetMigrationByID(id string) (Migration, error)
}

// MigrationExecutor 迁移执行器接口
type MigrationExecutor interface {
	// Migrate 执行迁移
	Migrate(ctx context.Context, targetVersion string) error
	
	// Rollback 回滚迁移
	Rollback(ctx context.Context, steps int) error
	
	// Status 获取迁移状态
	Status(ctx context.Context) ([]MigrationStatus, error)
	
	// CreateVersionTable 创建版本表
	CreateVersionTable(ctx context.Context) error
	
	// Validate 验证迁移一致性
	Validate(ctx context.Context) error
}

// SQLMigration SQL迁移（基于SQL文件）
type SQLMigration struct {
	id          string
	version     string
	description string
	createdAt   time.Time
	upSQL       string
	downSQL     string
}

func (m *SQLMigration) ID() string {
	return m.id
}

func (m *SQLMigration) Version() string {
	return m.version
}

func (m *SQLMigration) Description() string {
	return m.description
}

func (m *SQLMigration) CreatedAt() time.Time {
	return m.createdAt
}

func (m *SQLMigration) Up(ctx context.Context, tx *sql.Tx) error {
	if m.upSQL == "" {
		return nil
	}
	_, err := tx.ExecContext(ctx, m.upSQL)
	return err
}

func (m *SQLMigration) Down(ctx context.Context, tx *sql.Tx) error {
	if m.downSQL == "" {
		return nil
	}
	_, err := tx.ExecContext(ctx, m.downSQL)
	return err
}

// NewSQLMigration 创建SQL迁移
func NewSQLMigration(version, name, description, upSQL, downSQL string) *SQLMigration {
	return &SQLMigration{
		id:          fmt.Sprintf("%s_%s", version, name),
		version:     version,
		description: description,
		createdAt:   time.Now(),
		upSQL:       upSQL,
		downSQL:     downSQL,
	}
}

// GoMigration Go代码迁移
type GoMigration struct {
	id          string
	version     string
	description string
	createdAt   time.Time
	upFunc      func(ctx context.Context, tx *sql.Tx) error
	downFunc    func(ctx context.Context, tx *sql.Tx) error
}

func (m *GoMigration) ID() string {
	return m.id
}

func (m *GoMigration) Version() string {
	return m.version
}

func (m *GoMigration) Description() string {
	return m.description
}

func (m *GoMigration) CreatedAt() time.Time {
	return m.createdAt
}

func (m *GoMigration) Up(ctx context.Context, tx *sql.Tx) error {
	if m.upFunc == nil {
		return nil
	}
	return m.upFunc(ctx, tx)
}

func (m *GoMigration) Down(ctx context.Context, tx *sql.Tx) error {
	if m.downFunc == nil {
		return nil
	}
	return m.downFunc(ctx, tx)
}

// NewGoMigration 创建Go代码迁移
func NewGoMigration(version, name, description string, upFunc, downFunc func(ctx context.Context, tx *sql.Tx) error) *GoMigration {
	return &GoMigration{
		id:          fmt.Sprintf("%s_%s", version, name),
		version:     version,
		description: description,
		createdAt:   time.Now(),
		upFunc:      upFunc,
		downFunc:    downFunc,
	}
}

