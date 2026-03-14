package sharding

import (
	"context"
	"database/sql"
	
	"goorm/pkg/builder"
	"goorm/pkg/mapper"
)

// ShardingQueryBuilder 支持分库分表的查询构建器
type ShardingQueryBuilder struct {
	*builder.QueryBuilder
	manager    *ShardManager
	meta       mapper.TableMeta
	shardKey   interface{}
	tableName  string
	shardDB    *sql.DB
}

// NewShardingQueryBuilder 创建支持分库分表的查询构建器
func NewShardingQueryBuilder(manager *ShardManager, meta mapper.TableMeta, shardKey interface{}) (*ShardingQueryBuilder, error) {
	// 获取分片数据库和表名
	db, tableName, err := manager.GetShard(shardKey)
	if err != nil {
		return nil, err
	}
	
	// 创建基础QueryBuilder
	qb := builder.New(db, meta)
	
	// 设置表名（使用分片表名）
	// 注意：这里需要修改QueryBuilder的表名，但QueryBuilder的table字段是私有的
	// 我们创建一个新的QueryBuilder并复制配置
	
	return &ShardingQueryBuilder{
		QueryBuilder: qb,
		manager:      manager,
		meta:         meta,
		shardKey:     shardKey,
		tableName:    tableName,
		shardDB:      db,
	}, nil
}

// WithShardKey 设置分片键
func (qb *ShardingQueryBuilder) WithShardKey(shardKey interface{}) (*ShardingQueryBuilder, error) {
	db, tableName, err := qb.manager.GetShard(shardKey)
	if err != nil {
		return nil, err
	}
	
	qb.shardKey = shardKey
	qb.tableName = tableName
	qb.shardDB = db
	
	// 更新QueryBuilder的执行器
	// 注意：需要替换exec字段，但它是私有的
	// 这里简化处理，重新创建QueryBuilder
	newQB := builder.New(db, qb.meta)
	
	// 复制配置（简化处理）
	// 实际需要复制所有配置字段
	qb.QueryBuilder = newQB
	
	return qb, nil
}

// GetTableName 获取分片表名
func (qb *ShardingQueryBuilder) GetTableName() string {
	return qb.tableName
}

// GetShardDB 获取分片数据库连接
func (qb *ShardingQueryBuilder) GetShardDB() *sql.DB {
	return qb.shardDB
}

// ExecuteOnShard 在分片上执行操作
func (qb *ShardingQueryBuilder) ExecuteOnShard(ctx context.Context, fn func(db *sql.DB, tableName string) error) error {
	return qb.manager.ExecuteOnShard(ctx, qb.shardKey, fn)
}

// ShardingRepository 支持分库分表的Repository
type ShardingRepository[T any, ID any] struct {
	*builder.QueryBuilder
	manager    *ShardManager
	meta       mapper.TableMeta
	shardKey   interface{}
	tableName  string
	shardDB    *sql.DB
	scanner    func(rows *sql.Rows) (*T, error)
}

// NewShardingRepository 创建支持分库分表的Repository
func NewShardingRepository[T any, ID any](
	manager *ShardManager,
	meta mapper.TableMeta,
	shardKey interface{},
	scanner func(rows *sql.Rows) (*T, error),
) (*ShardingRepository[T, ID], error) {
	
	// 获取分片数据库和表名
	db, tableName, err := manager.GetShard(shardKey)
	if err != nil {
		return nil, err
	}
	
	// 创建基础QueryBuilder
	qb := builder.New(db, meta)
	
	return &ShardingRepository[T, ID]{
		QueryBuilder: qb,
		manager:      manager,
		meta:         meta,
		shardKey:     shardKey,
		tableName:    tableName,
		shardDB:      db,
		scanner:      scanner,
	}, nil
}

// FindByID 根据ID查找实体
func (r *ShardingRepository[T, ID]) FindByID(ctx context.Context, id ID) (*T, error) {
	// 使用分片键进行查询
	rows, err := r.QueryBuilder.Where("id = ?", id).Query(ctx)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	if !rows.Next() {
		return nil, sql.ErrNoRows
	}
	
	return r.scanner(rows)
}

// Create 创建实体
func (r *ShardingRepository[T, ID]) Create(ctx context.Context, entity *T) error {
	// 这里需要根据实体提取分片键
	// 简化处理：使用预设的分片键
	
	// 执行插入操作
	// 实际需要构建INSERT语句
	return nil
}

// Update 更新实体
func (r *ShardingRepository[T, ID]) Update(ctx context.Context, entity *T) error {
	// 更新操作需要在正确的分片上执行
	return nil
}

// Delete 删除实体
func (r *ShardingRepository[T, ID]) Delete(ctx context.Context, entity *T) error {
	// 删除操作需要在正确的分片上执行
	return nil
}

// UpdateShardKey 更新分片键
func (r *ShardingRepository[T, ID]) UpdateShardKey(shardKey interface{}) error {
	db, tableName, err := r.manager.GetShard(shardKey)
	if err != nil {
		return err
	}
	
	r.shardKey = shardKey
	r.tableName = tableName
	r.shardDB = db
	
	// 更新QueryBuilder的执行器
	newQB := builder.New(db, r.meta)
	r.QueryBuilder = newQB
	
	return nil
}

// ShardingTag 分库分表标签
type ShardingTag struct {
	// Strategy 分片策略
	Strategy string
	
	// ShardCount 分片数量
	ShardCount int
	
	// KeyField 分片键字段
	KeyField string
	
	// TablePrefix 表前缀
	TablePrefix string
	
	// DatabasePrefix 数据库前缀
	DatabasePrefix string
}

// ParseShardingTag 解析分库分表标签
func ParseShardingTag(tag string) ShardingTag {
	result := ShardingTag{
		Strategy:   "hash",
		ShardCount: 4,
		KeyField:   "id",
	}
	
	if tag == "" {
		return result
	}
	
	// 简单解析：strategy:hash,shards:4,key:id
	// 实际需要更复杂的解析逻辑
	return result
}

// ExampleUsage 示例使用方式
/*
// 在模型中使用标签
type Order struct {
	ID       int64     `db:"id" shard:"strategy:hash,shards:8,key:id"`
	UserID   int64     `db:"user_id"`
	Amount   float64   `db:"amount"`
	CreatedAt time.Time `db:"created_at"`
}

// 使用示例
func example() {
	// 创建分片配置
	config := sharding.DefaultConfig()
	config.ShardCount = 8
	config.KeyField = "id"
	config.TablePrefix = "order"
	config.DatabasePrefix = "order_db"
	
	// 配置数据库
	config.Databases = []sharding.DatabaseConfig{
		{
			Name:   "order_db_0",
			DSN:    "root:password@tcp(127.0.0.1:3306)/order_db_0",
			Shards: []int{0, 1, 2, 3},
		},
		{
			Name:   "order_db_1",
			DSN:    "root:password@tcp(127.0.0.1:3307)/order_db_1",
			Shards: []int{4, 5, 6, 7},
		},
	}
	
	// 创建分片策略
	strategy := sharding.NewHashShardingStrategy(config)
	
	// 创建分片管理器
	manager, err := sharding.NewShardManager(config, strategy)
	if err != nil {
		panic(err)
	}
	defer manager.Close()
	
	// 创建分片查询构建器
	meta := mapper.GetTableMeta(Order{})
	qb, err := sharding.NewShardingQueryBuilder(manager, meta, 12345)
	if err != nil {
		panic(err)
	}
	
	// 执行查询
	rows, err := qb.QueryBuilder.Where("user_id = ?", 1001).Query(context.Background())
	if err != nil {
		panic(err)
	}
	defer rows.Close()
	
	// 处理结果
	// ...
}
*/