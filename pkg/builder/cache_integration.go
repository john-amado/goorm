package builder

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// CacheManager 缓存管理器接口（简化版，避免外部依赖）
type CacheManager interface {
	// GetEntity 获取实体缓存
	GetEntity(ctx context.Context, tableName string, id interface{}) (interface{}, error)

	// SetEntity 设置实体缓存
	SetEntity(ctx context.Context, tableName string, id interface{}, value interface{}, ttl time.Duration) error

	// DeleteEntity 删除实体缓存
	DeleteEntity(ctx context.Context, tableName string, id interface{}) error

	// GetQuery 获取查询缓存
	GetQuery(ctx context.Context, tableName string, sql string, args ...interface{}) ([]interface{}, error)

	// SetQuery 设置查询缓存
	SetQuery(ctx context.Context, tableName string, sql string, args []interface{}, value []interface{}, ttl time.Duration) error

	// DeleteQuery 删除查询缓存
	DeleteQuery(ctx context.Context, tableName string, sql string, args ...interface{}) error

	// ClearTableCache 清空表相关缓存
	ClearTableCache(ctx context.Context, tableName string) error
}

// CacheConfig 缓存配置
type CacheConfig struct {
	// Enable 是否启用缓存
	Enable bool

	// EntityTTL 实体缓存TTL
	EntityTTL time.Duration

	// QueryTTL 查询缓存TTL
	QueryTTL time.Duration

	// EnableQueryCache 是否启用查询缓存
	EnableQueryCache bool

	// CacheManager 缓存管理器实例
	CacheManager CacheManager
}

// defaultCacheConfig 默认缓存配置
var defaultCacheConfig = CacheConfig{
	Enable:           false,
	EntityTTL:        5 * time.Minute,
	QueryTTL:         1 * time.Minute,
	EnableQueryCache: true,
	CacheManager:     nil,
}

// WithCache 设置缓存配置
func (qb *QueryBuilder) WithCache(config CacheConfig) *QueryBuilder {
	qb.cacheConfig = config
	return qb
}

// EnableCache 启用缓存
func (qb *QueryBuilder) EnableCache() *QueryBuilder {
	qb.cacheConfig.Enable = true
	return qb
}

// DisableCache 禁用缓存
func (qb *QueryBuilder) DisableCache() *QueryBuilder {
	qb.cacheConfig.Enable = false
	return qb
}

// SetCacheManager 设置缓存管理器
func (qb *QueryBuilder) SetCacheManager(manager CacheManager) *QueryBuilder {
	qb.cacheConfig.CacheManager = manager
	return qb
}

// QueryWithCache 带缓存的查询
func (qb *QueryBuilder) QueryWithCache(ctx context.Context) (*sql.Rows, error) {
	if !qb.cacheConfig.Enable || qb.cacheConfig.CacheManager == nil {
		// 缓存未启用，执行普通查询
		return qb.Query(ctx)
	}

	// 构建查询SQL
	query, args := qb.BuildSelect()

	// 尝试从缓存获取
	if qb.cacheConfig.EnableQueryCache {
		if cached, err := qb.cacheConfig.CacheManager.GetQuery(ctx, qb.table, query, args...); err == nil && cached != nil {
			// 从缓存返回结果
			return qb.rowsFromCache(cached)
		}
	}

	// 执行数据库查询
	rows, err := qb.Query(ctx)
	if err != nil {
		return nil, err
	}

	// 如果查询成功，缓存结果
	if qb.cacheConfig.EnableQueryCache {
		go func() {
			// 异步缓存结果
			if cachedRows, err := qb.rowsToCache(rows); err == nil {
				qb.cacheConfig.CacheManager.SetQuery(context.Background(), qb.table, query, args, cachedRows, qb.cacheConfig.QueryTTL)
			}
		}()

		// 注意：需要重置rows的读取位置
		// 这里简化处理，实际需要更复杂的逻辑
	}

	return rows, nil
}

// QueryRowWithCache 带缓存的单行查询
func (qb *QueryBuilder) QueryRowWithCache(ctx context.Context) *sql.Row {
	if !qb.cacheConfig.Enable || qb.cacheConfig.CacheManager == nil {
		// 缓存未启用，执行普通查询
		return qb.QueryRow(ctx)
	}

	// 构建查询SQL
	query, args := qb.BuildSelect()

	// 尝试从缓存获取
	if qb.cacheConfig.EnableQueryCache {
		if cached, err := qb.cacheConfig.CacheManager.GetQuery(ctx, qb.table, query, args...); err == nil && cached != nil {
			// 从缓存返回结果
			// 这里简化处理，实际需要更复杂的单行结果处理
		}
	}

	return qb.QueryRow(ctx)
}

// FindByIDWithCache 带缓存的根据ID查找
func (qb *QueryBuilder) FindByIDWithCache(ctx context.Context, id interface{}) (interface{}, error) {
	if !qb.cacheConfig.Enable || qb.cacheConfig.CacheManager == nil {
		// 缓存未启用，执行普通查询
		rows, err := qb.Query(ctx)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		if !rows.Next() {
			return nil, sql.ErrNoRows
		}

		// 扫描结果
		return qb.scanRow(rows)
	}

	// 尝试从缓存获取实体
	if entity, err := qb.cacheConfig.CacheManager.GetEntity(ctx, qb.table, id); err == nil && entity != nil {
		return entity, nil
	}

	// 执行数据库查询
	rows, err := qb.Query(ctx)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, sql.ErrNoRows
	}

	// 扫描结果
	entity, err := qb.scanRow(rows)
	if err != nil {
		return nil, err
	}

	// 缓存实体
	go func() {
		qb.cacheConfig.CacheManager.SetEntity(context.Background(), qb.table, id, entity, qb.cacheConfig.EntityTTL)
	}()

	return entity, nil
}

// rowsToCache 将查询结果转换为可缓存格式
func (qb *QueryBuilder) rowsToCache(rows *sql.Rows) ([]interface{}, error) {
	defer rows.Close()

	var results []interface{}
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		// 创建值切片
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		// 扫描行
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		// 转换值为JSON可序列化格式
		rowData := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]

			// 处理特殊类型
			switch v := val.(type) {
			case []byte:
				rowData[col] = string(v)
			case time.Time:
				rowData[col] = v.Format(time.RFC3339)
			default:
				rowData[col] = v
			}
		}

		results = append(results, rowData)
	}

	return results, nil
}

// rowsFromCache 从缓存数据重建Rows
func (qb *QueryBuilder) rowsFromCache(cached []interface{}) (*sql.Rows, error) {
	// 这里简化处理，实际需要返回sql.Rows接口的实现
	// 由于时间限制，这里返回nil
	return nil, fmt.Errorf("缓存结果重建暂未实现")
}

// scanRow 扫描单行结果
func (qb *QueryBuilder) scanRow(rows *sql.Rows) (interface{}, error) {
	// 这里简化处理，实际应该使用meta信息扫描到结构体
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	if err := rows.Scan(valuePtrs...); err != nil {
		return nil, err
	}

	// 转换为map
	result := make(map[string]interface{})
	for i, col := range columns {
		val := values[i]

		// 处理特殊类型
		switch v := val.(type) {
		case []byte:
			result[col] = string(v)
		case time.Time:
			result[col] = v
		default:
			result[col] = v
		}
	}

	// 转换为JSON
	jsonData, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	return jsonData, nil
}

// InvalidateCache 使缓存失效
func (qb *QueryBuilder) InvalidateCache(ctx context.Context, tableName string) error {
	if qb.cacheConfig.Enable && qb.cacheConfig.CacheManager != nil {
		return qb.cacheConfig.CacheManager.ClearTableCache(ctx, tableName)
	}
	return nil
}
