package cache

import (
	"context"
	"sync"
	"time"
)

// CacheManagerImpl 缓存管理器实现
type CacheManagerImpl struct {
	sessionManager *SessionCacheManager
	appCache       ApplicationCache
	keyGenerator   KeyGenerator
	config         CacheConfig
	mu             sync.RWMutex
	
	// 区域配置映射
	regionConfigs map[string]*CacheConfig
}

// NewCacheManager 创建缓存管理器
func NewCacheManager(appCache ApplicationCache) *CacheManagerImpl {
	return &CacheManagerImpl{
		sessionManager: NewSessionCacheManager(),
		appCache:       appCache,
		keyGenerator:   NewDefaultKeyGenerator("goorm"),
		regionConfigs:  make(map[string]*CacheConfig),
		config: CacheConfig{
			Region:               "default",
			Policy:               CachePolicyReadOnly,
			TTL:                  5 * time.Minute,
			UseQueryCache:        true,
			QueryCacheRegion:     "query",
			ConcurrencyStrategy:  ConcurrencyStrategyNone,
		},
	}
}

// WithKeyGenerator 设置键生成器
func (cm *CacheManagerImpl) WithKeyGenerator(generator KeyGenerator) *CacheManagerImpl {
	cm.keyGenerator = generator
	return cm
}

// WithConfig 设置全局配置
func (cm *CacheManagerImpl) WithConfig(config CacheConfig) *CacheManagerImpl {
	cm.config = config
	return cm
}

// GetSessionCache 获取会话缓存
func (cm *CacheManagerImpl) GetSessionCache(sessionID string) SessionCache {
	return cm.sessionManager.GetOrCreateSession(sessionID)
}

// GetApplicationCache 获取应用缓存
func (cm *CacheManagerImpl) GetApplicationCache() ApplicationCache {
	return cm.appCache
}

// GetKeyGenerator 获取键生成器
func (cm *CacheManagerImpl) GetKeyGenerator() KeyGenerator {
	return cm.keyGenerator
}

// GetCacheKey 获取缓存键构建器
func (cm *CacheManagerImpl) GetCacheKey() *CacheKey {
	return NewCacheKey(cm.keyGenerator)
}

// GetEntityKey 获取实体缓存键
func (cm *CacheManagerImpl) GetEntityKey(tableName string, id interface{}) string {
	key := cm.GetCacheKey().WithTable(tableName)
	return key.ForEntity(id)
}

// GetQueryKey 获取查询缓存键
func (cm *CacheManagerImpl) GetQueryKey(tableName string, sql string, args ...interface{}) string {
	key := cm.GetCacheKey().WithTable(tableName)
	return key.ForQuery(sql, args...)
}

// GetEntity 获取实体缓存
func (cm *CacheManagerImpl) GetEntity(ctx context.Context, tableName string, id interface{}) ([]byte, error) {
	// 首先尝试一级缓存（会话缓存）
	if sessionID := cm.getSessionID(ctx); sessionID != "" {
		sessionCache := cm.GetSessionCache(sessionID)
		entityKey := cm.GetEntityKey(tableName, id)
		
		if value, err := sessionCache.Get(ctx, entityKey); err == nil && value != nil {
			return value, nil
		}
	}
	
	// 然后尝试二级缓存（应用缓存）
	region, err := cm.getRegionForTable(tableName)
	if err != nil {
		return nil, err
	}
	
	if region != nil {
		entityKey := cm.GetEntityKey(tableName, id)
		return region.Get(ctx, entityKey)
	}
	
	return nil, nil
}

// SetEntity 设置实体缓存
func (cm *CacheManagerImpl) SetEntity(ctx context.Context, tableName string, id interface{}, value []byte) error {
	// 设置一级缓存（会话缓存）
	if sessionID := cm.getSessionID(ctx); sessionID != "" {
		sessionCache := cm.GetSessionCache(sessionID)
		entityKey := cm.GetEntityKey(tableName, id)
		
		config := cm.getConfigForTable(tableName)
		ttl := config.TTL
		if ttl == 0 {
			ttl = cm.config.TTL
		}
		
		if err := sessionCache.Set(ctx, entityKey, value, ttl); err != nil {
			return err
		}
	}
	
	// 设置二级缓存（应用缓存）
	region, err := cm.getRegionForTable(tableName)
	if err != nil {
		return err
	}
	
	if region != nil {
		entityKey := cm.GetEntityKey(tableName, id)
		config := cm.getConfigForTable(tableName)
		ttl := config.TTL
		if ttl == 0 {
			ttl = cm.config.TTL
		}
		
		return region.Set(ctx, entityKey, value, ttl)
	}
	
	return nil
}

// DeleteEntity 删除实体缓存
func (cm *CacheManagerImpl) DeleteEntity(ctx context.Context, tableName string, id interface{}) error {
	// 删除一级缓存
	if sessionID := cm.getSessionID(ctx); sessionID != "" {
		sessionCache := cm.GetSessionCache(sessionID)
		entityKey := cm.GetEntityKey(tableName, id)
		sessionCache.Delete(ctx, entityKey)
	}
	
	// 删除二级缓存
	region, err := cm.getRegionForTable(tableName)
	if err != nil {
		return err
	}
	
	if region != nil {
		entityKey := cm.GetEntityKey(tableName, id)
		return region.Delete(ctx, entityKey)
	}
	
	return nil
}

// GetQuery 获取查询缓存
func (cm *CacheManagerImpl) GetQuery(ctx context.Context, tableName string, sql string, args ...interface{}) ([]byte, error) {
	if !cm.config.UseQueryCache {
		return nil, nil
	}
	
	region, err := cm.getQueryCacheRegion()
	if err != nil {
		return nil, err
	}
	
	if region != nil {
		queryKey := cm.GetQueryKey(tableName, sql, args...)
		return region.Get(ctx, queryKey)
	}
	
	return nil, nil
}

// SetQuery 设置查询缓存
func (cm *CacheManagerImpl) SetQuery(ctx context.Context, tableName string, sql string, args []interface{}, value []byte) error {
	if !cm.config.UseQueryCache {
		return nil
	}
	
	region, err := cm.getQueryCacheRegion()
	if err != nil {
		return err
	}
	
	if region != nil {
		queryKey := cm.GetQueryKey(tableName, sql, args...)
		ttl := cm.config.TTL
		return region.Set(ctx, queryKey, value, ttl)
	}
	
	return nil
}

// DeleteQuery 删除查询缓存
func (cm *CacheManagerImpl) DeleteQuery(ctx context.Context, tableName string, sql string, args ...interface{}) error {
	if !cm.config.UseQueryCache {
		return nil
	}
	
	region, err := cm.getQueryCacheRegion()
	if err != nil {
		return err
	}
	
	if region != nil {
		queryKey := cm.GetQueryKey(tableName, sql, args...)
		return region.Delete(ctx, queryKey)
	}
	
	return nil
}

// ClearTableCache 清空表相关缓存
func (cm *CacheManagerImpl) ClearTableCache(ctx context.Context, tableName string) error {
	// 清空一级缓存中的表相关缓存
	if sessionID := cm.getSessionID(ctx); sessionID != "" {
		sessionCache := cm.GetSessionCache(sessionID)
		// 这里简化处理：清空整个会话缓存
		// 实际项目中应该更精细地清除特定表的缓存
		sessionCache.Clear(ctx)
	}
	
	// 清空二级缓存中的表相关缓存
	// 这里简化处理，实际应该根据缓存键模式删除
	// 暂时跳过，因为实现较复杂
	
	return nil
}

// RegisterTableConfig 注册表缓存配置
func (cm *CacheManagerImpl) RegisterTableConfig(tableName string, config CacheConfig) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	
	cm.regionConfigs[tableName] = &config
}

// getSessionID 从上下文获取会话ID
func (cm *CacheManagerImpl) getSessionID(ctx context.Context) string {
	// 这里简化处理，实际应该从上下文获取会话ID
	// 例如通过中间件设置的session ID
	return ""
}

// getRegionForTable 获取表的缓存区域
func (cm *CacheManagerImpl) getRegionForTable(tableName string) (CacheRegion, error) {
	config := cm.getConfigForTable(tableName)
	regionName := config.Region
	if regionName == "" {
		regionName = cm.config.Region
	}
	
	return cm.appCache.GetRegion(regionName)
}

// getQueryCacheRegion 获取查询缓存区域
func (cm *CacheManagerImpl) getQueryCacheRegion() (CacheRegion, error) {
	regionName := cm.config.QueryCacheRegion
	if regionName == "" {
		regionName = "query"
	}
	
	return cm.appCache.GetRegion(regionName)
}

// getConfigForTable 获取表的缓存配置
func (cm *CacheManagerImpl) getConfigForTable(tableName string) CacheConfig {
	cm.mu.RLock()
	config, exists := cm.regionConfigs[tableName]
	cm.mu.RUnlock()
	
	if exists {
		return *config
	}
	
	return cm.config
}

