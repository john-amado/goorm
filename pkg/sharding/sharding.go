package sharding

import (
	"context"
	"database/sql"
	"fmt"
	"hash/fnv"
	"strconv"
	"sync"
	"time"
)

// ShardingStrategy 分片策略接口
type ShardingStrategy interface {
	// GetShard 获取分片信息
	// key: 分片键值
	// return: 数据库名, 表名, 错误
	GetShard(key interface{}) (string, string, error)
	
	// GetAllShards 获取所有分片信息
	// return: 数据库名到表名的映射
	GetAllShards() map[string][]string
	
	// SupportsRangeQuery 是否支持范围查询
	SupportsRangeQuery() bool
	
	// GetShardsForRange 获取范围查询涉及的分片
	// start, end: 范围起止值
	GetShardsForRange(start, end interface{}) (map[string][]string, error)
}

// ShardKeyType 分片键类型
type ShardKeyType int

const (
	// IntKey 整数类型分片键
	IntKey ShardKeyType = iota
	
	// StringKey 字符串类型分片键
	StringKey
	
	// DateKey 日期类型分片键
	DateKey
	
	// CompositeKey 复合类型分片键
	CompositeKey
)

// ShardConfig 分片配置
type ShardConfig struct {
	// Strategy 分片策略名称
	Strategy string
	
	// ShardCount 分片数量
	ShardCount int
	
	// Databases 数据库配置
	Databases []DatabaseConfig
	
	// KeyType 分片键类型
	KeyType ShardKeyType
	
	// KeyField 分片键字段名
	KeyField string
	
	// TablePrefix 表前缀
	TablePrefix string
	
	// DatabasePrefix 数据库前缀
	DatabasePrefix string
	
	// EnableCrossShardQuery 是否启用跨分片查询
	EnableCrossShardQuery bool
	
	// MaxShardConnections 每个分片最大连接数
	MaxShardConnections int
	
	// HealthCheckInterval 健康检查间隔
	HealthCheckInterval time.Duration
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	// Name 数据库名
	Name string
	
	// DSN 数据库连接字符串
	DSN string
	
	// Weight 权重（用于负载均衡）
	Weight int
	
	// Shards 该数据库包含的分片表
	Shards []int
	
	// ReadOnly 是否只读
	ReadOnly bool
}

// HashShardingStrategy 哈希分片策略
type HashShardingStrategy struct {
	config ShardConfig
}

// NewHashShardingStrategy 创建哈希分片策略
func NewHashShardingStrategy(config ShardConfig) *HashShardingStrategy {
	return &HashShardingStrategy{
		config: config,
	}
}

// GetShard 获取分片信息（基于哈希）
func (s *HashShardingStrategy) GetShard(key interface{}) (string, string, error) {
	if s.config.ShardCount <= 0 {
		return "", "", fmt.Errorf("分片数量必须大于0")
	}
	
	// 计算哈希值
	var hash uint32
	switch v := key.(type) {
	case int:
		hash = uint32(v)
	case int64:
		hash = uint32(v)
	case string:
		h := fnv.New32a()
		h.Write([]byte(v))
		hash = h.Sum32()
	default:
		return "", "", fmt.Errorf("不支持的键类型: %T", key)
	}
	
	// 计算分片索引
	shardIndex := int(hash % uint32(s.config.ShardCount))
	
	// 查找对应的数据库和表
	for _, db := range s.config.Databases {
		for _, shard := range db.Shards {
			if shard == shardIndex {
				tableName := s.getTableName(shardIndex)
				return db.Name, tableName, nil
			}
		}
	}
	
	return "", "", fmt.Errorf("未找到分片 %d 对应的数据库", shardIndex)
}

// getTableName 获取表名
func (s *HashShardingStrategy) getTableName(shardIndex int) string {
	if s.config.TablePrefix == "" {
		return fmt.Sprintf("shard_%d", shardIndex)
	}
	return fmt.Sprintf("%s_%d", s.config.TablePrefix, shardIndex)
}

// GetAllShards 获取所有分片信息
func (s *HashShardingStrategy) GetAllShards() map[string][]string {
	result := make(map[string][]string)
	
	for _, db := range s.config.Databases {
		tables := make([]string, 0, len(db.Shards))
		for _, shard := range db.Shards {
			tableName := s.getTableName(shard)
			tables = append(tables, tableName)
		}
		result[db.Name] = tables
	}
	
	return result
}

// SupportsRangeQuery 哈希分片不支持范围查询
func (s *HashShardingStrategy) SupportsRangeQuery() bool {
	return false
}

// GetShardsForRange 获取范围查询涉及的分片
func (s *HashShardingStrategy) GetShardsForRange(start, end interface{}) (map[string][]string, error) {
	// 哈希分片不支持范围查询
	return nil, fmt.Errorf("哈希分片策略不支持范围查询")
}

// RangeShardingStrategy 范围分片策略
type RangeShardingStrategy struct {
	config ShardConfig
	ranges []Range
}

// Range 分片范围
type Range struct {
	Start     interface{}
	End       interface{}
	ShardIndex int
	Database  string
	Table     string
}

// NewRangeShardingStrategy 创建范围分片策略
func NewRangeShardingStrategy(config ShardConfig, ranges []Range) *RangeShardingStrategy {
	return &RangeShardingStrategy{
		config: config,
		ranges: ranges,
	}
}

// GetShard 获取分片信息（基于范围）
func (s *RangeShardingStrategy) GetShard(key interface{}) (string, string, error) {
	for _, r := range s.ranges {
		if s.inRange(key, r.Start, r.End) {
			return r.Database, r.Table, nil
		}
	}
	
	return "", "", fmt.Errorf("键值 %v 不在任何分片范围内", key)
}

// inRange 检查键值是否在范围内
func (s *RangeShardingStrategy) inRange(key, start, end interface{}) bool {
	switch k := key.(type) {
	case int:
		s, ok1 := start.(int)
		e, ok2 := end.(int)
		if ok1 && ok2 {
			return k >= s && k <= e
		}
	case int64:
		s, ok1 := start.(int64)
		e, ok2 := end.(int64)
		if ok1 && ok2 {
			return k >= s && k <= e
		}
	case string:
		s, ok1 := start.(string)
		e, ok2 := end.(string)
		if ok1 && ok2 {
			return k >= s && k <= e
		}
	case time.Time:
		s, ok1 := start.(time.Time)
		e, ok2 := end.(time.Time)
		if ok1 && ok2 {
			return (k.Equal(s) || k.After(s)) && (k.Equal(e) || k.Before(e))
		}
	}
	
	return false
}

// GetAllShards 获取所有分片信息
func (s *RangeShardingStrategy) GetAllShards() map[string][]string {
	result := make(map[string][]string)
	
	for _, r := range s.ranges {
		if tables, ok := result[r.Database]; ok {
			result[r.Database] = append(tables, r.Table)
		} else {
			result[r.Database] = []string{r.Table}
		}
	}
	
	return result
}

// SupportsRangeQuery 范围分片支持范围查询
func (s *RangeShardingStrategy) SupportsRangeQuery() bool {
	return true
}

// GetShardsForRange 获取范围查询涉及的分片
func (s *RangeShardingStrategy) GetShardsForRange(start, end interface{}) (map[string][]string, error) {
	result := make(map[string][]string)
	
	for _, r := range s.ranges {
		// 检查分片范围与查询范围是否有交集
		if s.rangesOverlap(start, end, r.Start, r.End) {
			if tables, ok := result[r.Database]; ok {
				result[r.Database] = append(tables, r.Table)
			} else {
				result[r.Database] = []string{r.Table}
			}
		}
	}
	
	if len(result) == 0 {
		return nil, fmt.Errorf("查询范围未命中任何分片")
	}
	
	return result, nil
}

// rangesOverlap 检查两个范围是否有交集
func (s *RangeShardingStrategy) rangesOverlap(start1, end1, start2, end2 interface{}) bool {
	// 简化实现：假设都是可比较类型
	// 实际需要更复杂的类型检查
	return true
}

// ShardManager 分片管理器
type ShardManager struct {
	config    ShardConfig
	strategy  ShardingStrategy
	databases map[string]*sql.DB
	mu        sync.RWMutex
}

// NewShardManager 创建分片管理器
func NewShardManager(config ShardConfig, strategy ShardingStrategy) (*ShardManager, error) {
	manager := &ShardManager{
		config:    config,
		strategy:  strategy,
		databases: make(map[string]*sql.DB),
	}
	
	// 初始化数据库连接
	for _, dbConfig := range config.Databases {
		db, err := sql.Open("mysql", dbConfig.DSN)
		if err != nil {
			return nil, fmt.Errorf("打开数据库 %s 失败: %w", dbConfig.Name, err)
		}
		
		// 配置连接池
		if config.MaxShardConnections > 0 {
			db.SetMaxOpenConns(config.MaxShardConnections)
			db.SetMaxIdleConns(config.MaxShardConnections / 2)
		}
		
		manager.databases[dbConfig.Name] = db
	}
	
	return manager, nil
}

// GetShard 获取分片数据库连接和表名
func (m *ShardManager) GetShard(key interface{}) (*sql.DB, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	dbName, tableName, err := m.strategy.GetShard(key)
	if err != nil {
		return nil, "", err
	}
	
	db, ok := m.databases[dbName]
	if !ok {
		return nil, "", fmt.Errorf("数据库 %s 未找到", dbName)
	}
	
	return db, tableName, nil
}

// GetAllShards 获取所有分片
func (m *ShardManager) GetAllShards() map[string][]string {
	return m.strategy.GetAllShards()
}

// ExecuteOnShard 在指定分片上执行操作
func (m *ShardManager) ExecuteOnShard(ctx context.Context, key interface{}, fn func(db *sql.DB, tableName string) error) error {
	db, tableName, err := m.GetShard(key)
	if err != nil {
		return err
	}
	
	return fn(db, tableName)
}

// ExecuteOnAllShards 在所有分片上执行操作
func (m *ShardManager) ExecuteOnAllShards(ctx context.Context, fn func(db *sql.DB, tableName string) error) error {
	m.mu.RLock()
	allShards := m.strategy.GetAllShards()
	m.mu.RUnlock()
	
	var errors []error
	for dbName, tables := range allShards {
		db, ok := m.databases[dbName]
		if !ok {
			errors = append(errors, fmt.Errorf("数据库 %s 未找到", dbName))
			continue
		}
		
		for _, tableName := range tables {
			if err := fn(db, tableName); err != nil {
				errors = append(errors, fmt.Errorf("分片 %s.%s 执行失败: %w", dbName, tableName, err))
			}
		}
	}
	
	if len(errors) > 0 {
		return fmt.Errorf("分片执行失败: %v", errors)
	}
	
	return nil
}

// QueryAcrossShards 跨分片查询（仅支持简单聚合）
func (m *ShardManager) QueryAcrossShards(ctx context.Context, queryBuilder func(tableName string) string, aggregator func(results []interface{}) interface{}) (interface{}, error) {
	if !m.config.EnableCrossShardQuery {
		return nil, fmt.Errorf("跨分片查询未启用")
	}
	
	m.mu.RLock()
	allShards := m.strategy.GetAllShards()
	m.mu.RUnlock()
	
	var results []interface{}
	var errors []error
	
	for dbName, tables := range allShards {
		db, ok := m.databases[dbName]
		if !ok {
			errors = append(errors, fmt.Errorf("数据库 %s 未找到", dbName))
			continue
		}
		
		for _, tableName := range tables {
			query := queryBuilder(tableName)
			rows, err := db.QueryContext(ctx, query)
			if err != nil {
				errors = append(errors, fmt.Errorf("分片 %s.%s 查询失败: %w", dbName, tableName, err))
				continue
			}
			
			// 简化处理：只读取第一行第一列
			if rows.Next() {
				var result interface{}
				if err := rows.Scan(&result); err != nil {
					errors = append(errors, fmt.Errorf("扫描结果失败: %w", err))
				} else {
					results = append(results, result)
				}
			}
			rows.Close()
		}
	}
	
	if len(errors) > 0 {
		return nil, fmt.Errorf("跨分片查询失败: %v", errors)
	}
	
	if aggregator != nil {
		return aggregator(results), nil
	}
	
	return results, nil
}

// Close 关闭所有数据库连接
func (m *ShardManager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	var errors []error
	for name, db := range m.databases {
		if err := db.Close(); err != nil {
			errors = append(errors, fmt.Errorf("关闭数据库 %s 失败: %w", name, err))
		}
	}
	
	if len(errors) > 0 {
		return fmt.Errorf("关闭分片管理器时发生错误: %v", errors)
	}
	
	return nil
}

// HealthCheck 健康检查
func (m *ShardManager) HealthCheck(ctx context.Context) map[string]bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	results := make(map[string]bool)
	for name, db := range m.databases {
		if err := db.PingContext(ctx); err != nil {
			results[name] = false
		} else {
			results[name] = true
		}
	}
	
	return results
}

// DefaultConfig 默认配置
func DefaultConfig() ShardConfig {
	return ShardConfig{
		Strategy:              "hash",
		ShardCount:            4,
		KeyType:               IntKey,
		KeyField:              "id",
		TablePrefix:           "shard",
		DatabasePrefix:        "db",
		EnableCrossShardQuery: false,
		MaxShardConnections:   10,
		HealthCheckInterval:   30 * time.Second,
	}
}

// Helper functions

// ParseShardKey 解析分片键
func ParseShardKey(key interface{}, keyType ShardKeyType) (interface{}, error) {
	switch keyType {
	case IntKey:
		switch v := key.(type) {
		case int:
			return v, nil
		case int64:
			return int(v), nil
		case string:
			return strconv.Atoi(v)
		default:
			return nil, fmt.Errorf("无法将 %T 转换为整数", key)
		}
	case StringKey:
		return fmt.Sprintf("%v", key), nil
	case DateKey:
		// 简化处理，实际需要解析日期
		return key, nil
	default:
		return key, nil
	}
}

// BuildShardTableName 构建分片表名
func BuildShardTableName(prefix string, shardIndex int) string {
	return fmt.Sprintf("%s_%d", prefix, shardIndex)
}

// BuildShardDatabaseName 构建分片数据库名
func BuildShardDatabaseName(prefix string, shardIndex int) string {
	return fmt.Sprintf("%s_%d", prefix, shardIndex)
}