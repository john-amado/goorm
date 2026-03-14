// Package repository 提供仓储模式实现。
package repository

import (
	"context"
	"database/sql"

	"goorm/pkg/builder"
	"goorm/pkg/mapper"
)

// Repository 持久化管理器接口
// T 表示实体类型，ID 表示主键类型
type Repository[T any, ID any] interface {
	// FindByID 根据主键查找实体
	FindByID(ctx context.Context, id ID) (*T, error)
	
	// Find 使用查询构建器查找实体列表
	Find(ctx context.Context, qb *builder.QueryBuilder) ([]*T, error)
	
	// FindOne 使用查询构建器查找单个实体
	FindOne(ctx context.Context, qb *builder.QueryBuilder) (*T, error)
	
	// FindAll 查找所有实体
	FindAll(ctx context.Context) ([]*T, error)
	
	// Create 创建实体
	Create(ctx context.Context, entity *T) error
	
	// Update 更新实体
	Update(ctx context.Context, entity *T) error
	
	// Delete 删除实体
	Delete(ctx context.Context, entity *T) error
	
	// DeleteByID 根据主键删除实体
	DeleteByID(ctx context.Context, id ID) error
	
	// Save 保存实体（插入或更新）
	Save(ctx context.Context, entity *T) error
	
	// Count 统计实体数量
	Count(ctx context.Context) (int64, error)
	
	// CountBy 使用查询构建器统计数量
	CountBy(ctx context.Context, qb *builder.QueryBuilder) (int64, error)
	
	// Exists 检查实体是否存在
	Exists(ctx context.Context, id ID) (bool, error)
	
	// ExistsBy 使用查询构建器检查是否存在
	ExistsBy(ctx context.Context, qb *builder.QueryBuilder) (bool, error)
	
	// CreateMany 批量创建实体
	CreateMany(ctx context.Context, entities []*T) error
	
	// UpdateMany 批量更新实体（基于条件）
	UpdateMany(ctx context.Context, qb *builder.QueryBuilder, updates map[string]interface{}) (int64, error)
	
	// DeleteMany 批量删除实体（基于条件）
	DeleteMany(ctx context.Context, qb *builder.QueryBuilder) (int64, error)
	
	// WithTransaction 在事务中执行操作
	WithTransaction(ctx context.Context, fn func(txRepo Repository[T, ID]) error) error
	
	// BeginTx 开始事务
	BeginTx(ctx context.Context, opts *sql.TxOptions) (Repository[T, ID], error)
	
	// Commit 提交事务
	Commit() error
	
	// Rollback 回滚事务
	Rollback() error
}

// Hook 生命周期钩子接口
type Hook interface {
	// BeforeCreate 创建前钩子
	BeforeCreate(ctx context.Context, entity interface{}) error
	
	// AfterCreate 创建后钩子
	AfterCreate(ctx context.Context, entity interface{}) error
	
	// BeforeUpdate 更新前钩子
	BeforeUpdate(ctx context.Context, entity interface{}) error
	
	// AfterUpdate 更新后钩子
	AfterUpdate(ctx context.Context, entity interface{}) error
	
	// BeforeDelete 删除前钩子
	BeforeDelete(ctx context.Context, entity interface{}) error
	
	// AfterDelete 删除后钩子
	AfterDelete(ctx context.Context, entity interface{}) error
	
	// AfterFind 查询后钩子
	AfterFind(ctx context.Context, entity interface{}) error
}

// RepositoryConfig 仓库配置
type RepositoryConfig struct {
	// TableName 表名（如果与实体名不同）
	TableName string
	
	// PrimaryKey 主键字段名，默认为 "id"
	PrimaryKey string
	
	// AutoIncrement 是否自增
	AutoIncrement bool
	
	// Hooks 生命周期钩子
	Hooks []Hook
	
	// EnableSoftDelete 启用软删除
	EnableSoftDelete bool
	
	// SoftDeleteColumn 软删除字段名，默认为 "deleted_at"
	SoftDeleteColumn string
}

// BaseRepository 基础仓库实现
type BaseRepository[T any, ID any] struct {
	db      *sql.DB
	tx      *sql.Tx
	meta    mapper.TableMeta
	config  RepositoryConfig
	scanner func(rows *sql.Rows) (*T, error)
}

// NewBaseRepository 创建基础仓库
func NewBaseRepository[T any, ID any](
	db *sql.DB,
	meta mapper.TableMeta,
	scanner func(rows *sql.Rows) (*T, error),
	config ...RepositoryConfig,
) *BaseRepository[T, ID] {
	repo := &BaseRepository[T, ID]{
		db:      db,
		meta:    meta,
		scanner: scanner,
	}
	
	if len(config) > 0 {
		repo.config = config[0]
	} else {
		repo.config = RepositoryConfig{
			PrimaryKey:      "id",
			AutoIncrement:   true,
			EnableSoftDelete: false,
			SoftDeleteColumn: "deleted_at",
		}
	}
	
	// 如果没有指定表名，使用元数据的表名
	if repo.config.TableName == "" {
		repo.config.TableName = meta.TableName()
	}
	
	return repo
}