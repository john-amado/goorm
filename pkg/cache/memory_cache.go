package cache

import (
	"context"
	"sync"
	"time"
)

// MemoryCache 内存缓存实现（二级缓存）
type MemoryCache struct {
	regions   map[string]*memoryCacheRegion
	mu        sync.RWMutex
	createdAt time.Time
	driver    string
}

type memoryCacheRegion struct {
	name       string
	cache      map[string]*memoryCacheEntry
	mu         sync.RWMutex
	defaultTTL time.Duration
	stats      regionStats
	maxEntries int
}

type memoryCacheEntry struct {
	value      []byte
	expiresAt  time.Time
	createdAt  time.Time
	accessCount int
	lastAccess time.Time
}

type regionStats struct {
	hits        uint64
	misses      uint64
	evictions   uint64
	totalSize   uint64
}

// NewMemoryCache 创建内存缓存
func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		regions:   make(map[string]*memoryCacheRegion),
		createdAt: time.Now(),
		driver:    "memory",
	}
}

// GetRegion 获取缓存区域
func (mc *MemoryCache) GetRegion(name string) (CacheRegion, error) {
	mc.mu.RLock()
	region, exists := mc.regions[name]
	mc.mu.RUnlock()
	
	if !exists {
		return nil, nil
	}
	
	return region, nil
}

// CreateRegion 创建缓存区域
func (mc *MemoryCache) CreateRegion(name string, defaultTTL time.Duration) (CacheRegion, error) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	
	if _, exists := mc.regions[name]; exists {
		// 区域已存在，返回现有区域
		return mc.regions[name], nil
	}
	
	region := &memoryCacheRegion{
		name:       name,
		cache:      make(map[string]*memoryCacheEntry),
		defaultTTL: defaultTTL,
		maxEntries: 0, // 0表示无限制
	}
	
	mc.regions[name] = region
	return region, nil
}

// DeleteRegion 删除缓存区域
func (mc *MemoryCache) DeleteRegion(name string) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	
	delete(mc.regions, name)
	return nil
}

// ListRegions 列出所有缓存区域
func (mc *MemoryCache) ListRegions() []string {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	
	regions := make([]string, 0, len(mc.regions))
	for name := range mc.regions {
		regions = append(regions, name)
	}
	
	return regions
}

// ClearAll 清空所有缓存区域
func (mc *MemoryCache) ClearAll(ctx context.Context) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	
	for _, region := range mc.regions {
		region.mu.Lock()
		region.cache = make(map[string]*memoryCacheEntry)
		region.stats = regionStats{}
		region.mu.Unlock()
	}
	
	return nil
}

// Driver 返回缓存驱动名称
func (mc *MemoryCache) Driver() string {
	return mc.driver
}

// Stats 获取缓存统计信息
func (mc *MemoryCache) Stats(ctx context.Context) (CacheStats, error) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	
	stats := CacheStats{
		Uptime: time.Since(mc.createdAt),
	}
	
	for _, region := range mc.regions {
		region.mu.RLock()
		stats.Hits += region.stats.hits
		stats.Misses += region.stats.misses
		stats.KeysCount += uint64(len(region.cache))
		stats.MemoryUsage += region.stats.totalSize
		region.mu.RUnlock()
	}
	
	return stats, nil
}

// Ping 检查缓存是否可用
func (mc *MemoryCache) Ping(ctx context.Context) error {
	return nil // 内存缓存总是可用的
}

// region 方法实现 CacheRegion 接口

// Name 返回区域名称
func (r *memoryCacheRegion) Name() string {
	return r.name
}

// DefaultTTL 返回默认TTL
func (r *memoryCacheRegion) DefaultTTL() time.Duration {
	return r.defaultTTL
}

// SetDefaultTTL 设置默认TTL
func (r *memoryCacheRegion) SetDefaultTTL(ttl time.Duration) {
	r.defaultTTL = ttl
}

// Get 获取缓存值
func (r *memoryCacheRegion) Get(ctx context.Context, key string) ([]byte, error) {
	r.mu.RLock()
	entry, exists := r.cache[key]
	r.mu.RUnlock()
	
	if !exists {
		r.mu.Lock()
		r.stats.misses++
		r.mu.Unlock()
		return nil, nil
	}
	
	// 检查是否过期
	now := time.Now()
	if !entry.expiresAt.IsZero() && now.After(entry.expiresAt) {
		r.mu.Lock()
		delete(r.cache, key)
		r.stats.misses++
		r.stats.evictions++
		r.stats.totalSize -= uint64(len(entry.value))
		r.mu.Unlock()
		return nil, nil
	}
	
	r.mu.Lock()
	entry.accessCount++
	entry.lastAccess = now
	r.stats.hits++
	r.mu.Unlock()
	
	return entry.value, nil
}

// Set 设置缓存值
func (r *memoryCacheRegion) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// 检查是否达到最大条目限制
	if r.maxEntries > 0 && len(r.cache) >= r.maxEntries {
		// 需要淘汰一些条目
		r.evictEntries()
	}
	
	// 删除旧条目（如果存在）
	if oldEntry, exists := r.cache[key]; exists {
		r.stats.totalSize -= uint64(len(oldEntry.value))
	}
	
	entry := &memoryCacheEntry{
		value:      value,
		createdAt:  time.Now(),
		lastAccess: time.Now(),
		accessCount: 0,
	}
	
	if ttl > 0 {
		entry.expiresAt = time.Now().Add(ttl)
	} else if r.defaultTTL > 0 {
		entry.expiresAt = time.Now().Add(r.defaultTTL)
	}
	
	r.cache[key] = entry
	r.stats.totalSize += uint64(len(value))
	
	return nil
}

// Delete 删除缓存值
func (r *memoryCacheRegion) Delete(ctx context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if entry, exists := r.cache[key]; exists {
		delete(r.cache, key)
		r.stats.totalSize -= uint64(len(entry.value))
		r.stats.evictions++
	}
	
	return nil
}

// Clear 清空缓存
func (r *memoryCacheRegion) Clear(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.cache = make(map[string]*memoryCacheEntry)
	r.stats = regionStats{}
	
	return nil
}

// Has 检查键是否存在
func (r *memoryCacheRegion) Has(ctx context.Context, key string) (bool, error) {
	r.mu.RLock()
	entry, exists := r.cache[key]
	r.mu.RUnlock()
	
	if !exists {
		return false, nil
	}
	
	// 检查是否过期
	now := time.Now()
	if !entry.expiresAt.IsZero() && now.After(entry.expiresAt) {
		r.mu.Lock()
		delete(r.cache, key)
		r.stats.evictions++
		r.stats.totalSize -= uint64(len(entry.value))
		r.mu.Unlock()
		return false, nil
	}
	
	return true, nil
}

// GetWithTTL 获取缓存值及其剩余TTL
func (r *memoryCacheRegion) GetWithTTL(ctx context.Context, key string) ([]byte, time.Duration, error) {
	r.mu.RLock()
	entry, exists := r.cache[key]
	r.mu.RUnlock()
	
	if !exists {
		r.mu.Lock()
		r.stats.misses++
		r.mu.Unlock()
		return nil, 0, nil
	}
	
	now := time.Now()
	if !entry.expiresAt.IsZero() && now.After(entry.expiresAt) {
		r.mu.Lock()
		delete(r.cache, key)
		r.stats.misses++
		r.stats.evictions++
		r.stats.totalSize -= uint64(len(entry.value))
		r.mu.Unlock()
		return nil, 0, nil
	}
	
	var remainingTTL time.Duration
	if !entry.expiresAt.IsZero() {
		remainingTTL = time.Until(entry.expiresAt)
		if remainingTTL < 0 {
			remainingTTL = 0
		}
	}
	
	r.mu.Lock()
	entry.accessCount++
	entry.lastAccess = now
	r.stats.hits++
	r.mu.Unlock()
	
	return entry.value, remainingTTL, nil
}

// evictEntries 淘汰条目（LRU策略）
func (r *memoryCacheRegion) evictEntries() {
	// 找到最少访问的条目
	var oldestKey string
	var oldestAccess time.Time
	first := true
	
	for key, entry := range r.cache {
		if first || entry.lastAccess.Before(oldestAccess) {
			oldestKey = key
			oldestAccess = entry.lastAccess
			first = false
		}
	}
	
	if oldestKey != "" {
		entry := r.cache[oldestKey]
		delete(r.cache, oldestKey)
		r.stats.totalSize -= uint64(len(entry.value))
		r.stats.evictions++
	}
}

// RegionStats 获取区域统计信息
func (r *memoryCacheRegion) RegionStats() regionStats {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	return r.stats
}

// SetMaxEntries 设置最大条目数
func (r *memoryCacheRegion) SetMaxEntries(max int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.maxEntries = max
	// 如果当前条目数超过最大值，淘汰一些条目
	if max > 0 && len(r.cache) > max {
		for len(r.cache) > max {
			r.evictEntries()
		}
	}
}