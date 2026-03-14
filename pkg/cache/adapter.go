package cache

import (
	"context"
	"encoding/json"
	"time"

	"goorm/pkg/builder"
)

// BuilderCacheAdapter 适配器：将cache包适配到builder.CacheManager接口
type BuilderCacheAdapter struct {
	cacheManager *CacheManagerImpl
}

// NewBuilderCacheAdapter 创建适配器
func NewBuilderCacheAdapter(cacheManager *CacheManagerImpl) *BuilderCacheAdapter {
	return &BuilderCacheAdapter{
		cacheManager: cacheManager,
	}
}

// GetEntity 获取实体缓存
func (a *BuilderCacheAdapter) GetEntity(ctx context.Context, tableName string, id interface{}) (interface{}, error) {
	data, err := a.cacheManager.GetEntity(ctx, tableName, id)
	if err != nil || data == nil {
		return nil, err
	}
	
	// 反序列化JSON数据
	var result interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	
	return result, nil
}

// SetEntity 设置实体缓存
func (a *BuilderCacheAdapter) SetEntity(ctx context.Context, tableName string, id interface{}, value interface{}, ttl time.Duration) error {
	// 序列化为JSON
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	
	return a.cacheManager.SetEntity(ctx, tableName, id, data)
}

// DeleteEntity 删除实体缓存
func (a *BuilderCacheAdapter) DeleteEntity(ctx context.Context, tableName string, id interface{}) error {
	return a.cacheManager.DeleteEntity(ctx, tableName, id)
}

// GetQuery 获取查询缓存
func (a *BuilderCacheAdapter) GetQuery(ctx context.Context, tableName string, sql string, args ...interface{}) ([]interface{}, error) {
	data, err := a.cacheManager.GetQuery(ctx, tableName, sql, args...)
	if err != nil || data == nil {
		return nil, err
	}
	
	// 反序列化JSON数据
	var results []interface{}
	if err := json.Unmarshal(data, &results); err != nil {
		return nil, err
	}
	
	return results, nil
}

// SetQuery 设置查询缓存
func (a *BuilderCacheAdapter) SetQuery(ctx context.Context, tableName string, sql string, args []interface{}, value []interface{}, ttl time.Duration) error {
	// 序列化为JSON
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	
	return a.cacheManager.SetQuery(ctx, tableName, sql, args, data)
}

// DeleteQuery 删除查询缓存
func (a *BuilderCacheAdapter) DeleteQuery(ctx context.Context, tableName string, sql string, args ...interface{}) error {
	return a.cacheManager.DeleteQuery(ctx, tableName, sql, args...)
}

// ClearTableCache 清空表相关缓存
func (a *BuilderCacheAdapter) ClearTableCache(ctx context.Context, tableName string) error {
	return a.cacheManager.ClearTableCache(ctx, tableName)
}

// DefaultCacheAdapter 默认缓存适配器（使用内存缓存）
var DefaultCacheAdapter builder.CacheManager

func init() {
	// 创建默认的内存缓存适配器
	memoryCache := NewMemoryCache()
	// 创建默认区域
	memoryCache.CreateRegion("default", 5*time.Minute)
	memoryCache.CreateRegion("query", 1*time.Minute)
	
	cacheManager := NewCacheManager(memoryCache)
	adapter := NewBuilderCacheAdapter(cacheManager)
	DefaultCacheAdapter = adapter
}

// EnableBuilderCache 启用查询构建器缓存
func EnableBuilderCache(qb *builder.QueryBuilder) *builder.QueryBuilder {
	// 获取默认缓存适配器
	if DefaultCacheAdapter != nil {
		qb.SetCacheManager(DefaultCacheAdapter)
		qb.EnableCache()
	}
	return qb
}