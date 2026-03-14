// Package cache 为 GoORM 提供查询结果缓存。
// 它支持多种缓存后端，并与查询构建器集成。
package cache

import (
	"context"
	"time"
)

// Cache 缓存接口
type Cache interface {
	// Get 获取缓存值
	Get(ctx context.Context, key string) ([]byte, error)
	
	// Set 设置缓存值
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	
	// Delete 删除缓存值
	Delete(ctx context.Context, key string) error
	
	// Clear 清空缓存
	Clear(ctx context.Context) error
	
	// Has 检查键是否存在
	Has(ctx context.Context, key string) (bool, error)
	
	// GetWithTTL 获取缓存值及其剩余TTL
	GetWithTTL(ctx context.Context, key string) ([]byte, time.Duration, error)
}

// CacheRegion 缓存区域接口
type CacheRegion interface {
	Cache
	
	// Name 返回区域名称
	Name() string
	
	// DefaultTTL 返回默认TTL
	DefaultTTL() time.Duration
	
	// SetDefaultTTL 设置默认TTL
	SetDefaultTTL(ttl time.Duration)
}

// CacheManager 缓存管理器接口
type CacheManager interface {
	// GetRegion 获取缓存区域
	GetRegion(name string) (CacheRegion, error)
	
	// CreateRegion 创建缓存区域
	CreateRegion(name string, defaultTTL time.Duration) (CacheRegion, error)
	
	// DeleteRegion 删除缓存区域
	DeleteRegion(name string) error
	
	// ListRegions 列出所有缓存区域
	ListRegions() []string
	
	// ClearAll 清空所有缓存区域
	ClearAll(ctx context.Context) error
}

// SessionCache 会话级缓存接口（一级缓存）
type SessionCache interface {
	Cache
	
	// SessionID 返回会话ID
	SessionID() string
	
	// ClearSession 清空当前会话缓存
	ClearSession(ctx context.Context) error
	
	// ExpireSession 设置会话过期时间
	ExpireSession(ctx context.Context, ttl time.Duration) error
}

// ApplicationCache 应用级缓存接口（二级缓存）
type ApplicationCache interface {
	CacheManager
	
	// Driver 返回缓存驱动名称
	Driver() string
	
	// Stats 获取缓存统计信息
	Stats(ctx context.Context) (CacheStats, error)
	
	// Ping 检查缓存是否可用
	Ping(ctx context.Context) error
}

// CacheStats 缓存统计信息
type CacheStats struct {
	Hits        uint64
	Misses      uint64
	KeysCount   uint64
	MemoryUsage uint64
	Uptime      time.Duration
}

// CachePolicy 缓存策略
type CachePolicy int

const (
	// CachePolicyReadOnly 只读缓存：查询时缓存，更新时失效
	CachePolicyReadOnly CachePolicy = iota
	
	// CachePolicyReadWrite 读写缓存：查询时缓存，更新时同时更新缓存
	CachePolicyReadWrite
	
	// CachePolicyNonStrictReadWrite 非严格读写缓存：查询时缓存，更新时失效，不立即更新缓存
	CachePolicyNonStrictReadWrite
)

// CacheConfig 缓存配置
type CacheConfig struct {
	// Region 缓存区域名称
	Region string
	
	// Policy 缓存策略
	Policy CachePolicy
	
	// TTL 缓存过期时间
	TTL time.Duration
	
	// UseQueryCache 是否使用查询缓存
	UseQueryCache bool
	
	// QueryCacheRegion 查询缓存区域名称
	QueryCacheRegion string
	
	// MaxEntries 最大条目数（0表示无限制）
	MaxEntries int
	
	// ConcurrencyStrategy 并发策略
	ConcurrencyStrategy ConcurrencyStrategy
}

// ConcurrencyStrategy 并发策略
type ConcurrencyStrategy int

const (
	// ConcurrencyStrategyNone 无并发控制
	ConcurrencyStrategyNone ConcurrencyStrategy = iota
	
	// ConcurrencyStrategyOptimistic 乐观锁
	ConcurrencyStrategyOptimistic
	
	// ConcurrencyStrategyPessimistic 悲观锁
	ConcurrencyStrategyPessimistic
)