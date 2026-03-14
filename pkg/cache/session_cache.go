package cache

import (
	"context"
	"sync"
	"time"
)

// SessionCacheImpl 会话级缓存实现（一级缓存）
type SessionCacheImpl struct {
	sessionID string
	cache     map[string]*cacheEntry
	mu        sync.RWMutex
	createdAt time.Time
	ttl       time.Duration
}

type cacheEntry struct {
	value      []byte
	expiresAt  time.Time
	createdAt  time.Time
	accessCount int
}

// NewSessionCache 创建会话级缓存
func NewSessionCache(sessionID string) *SessionCacheImpl {
	return &SessionCacheImpl{
		sessionID: sessionID,
		cache:     make(map[string]*cacheEntry),
		createdAt: time.Now(),
	}
}

// Get 获取缓存值
func (sc *SessionCacheImpl) Get(ctx context.Context, key string) ([]byte, error) {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	
	entry, exists := sc.cache[key]
	if !exists {
		return nil, nil
	}
	
	// 检查是否过期
	if sc.ttl > 0 && time.Now().After(entry.expiresAt) {
		delete(sc.cache, key)
		return nil, nil
	}
	
	entry.accessCount++
	return entry.value, nil
}

// Set 设置缓存值
func (sc *SessionCacheImpl) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	
	entry := &cacheEntry{
		value:     value,
		createdAt: time.Now(),
		accessCount: 0,
	}
	
	if ttl > 0 {
		entry.expiresAt = time.Now().Add(ttl)
	} else if sc.ttl > 0 {
		entry.expiresAt = time.Now().Add(sc.ttl)
	} else {
		// 永不过期
		entry.expiresAt = time.Time{}
	}
	
	sc.cache[key] = entry
	return nil
}

// Delete 删除缓存值
func (sc *SessionCacheImpl) Delete(ctx context.Context, key string) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	
	delete(sc.cache, key)
	return nil
}

// Clear 清空缓存
func (sc *SessionCacheImpl) Clear(ctx context.Context) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	
	sc.cache = make(map[string]*cacheEntry)
	return nil
}

// Has 检查键是否存在
func (sc *SessionCacheImpl) Has(ctx context.Context, key string) (bool, error) {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	
	entry, exists := sc.cache[key]
	if !exists {
		return false, nil
	}
	
	// 检查是否过期
	if sc.ttl > 0 && time.Now().After(entry.expiresAt) {
		delete(sc.cache, key)
		return false, nil
	}
	
	return true, nil
}

// GetWithTTL 获取缓存值及其剩余TTL
func (sc *SessionCacheImpl) GetWithTTL(ctx context.Context, key string) ([]byte, time.Duration, error) {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	
	entry, exists := sc.cache[key]
	if !exists {
		return nil, 0, nil
	}
	
	// 检查是否过期
	if sc.ttl > 0 && time.Now().After(entry.expiresAt) {
		delete(sc.cache, key)
		return nil, 0, nil
	}
	
	var remainingTTL time.Duration
	if !entry.expiresAt.IsZero() {
		remainingTTL = time.Until(entry.expiresAt)
		if remainingTTL < 0 {
			remainingTTL = 0
		}
	}
	
	entry.accessCount++
	return entry.value, remainingTTL, nil
}

// SessionID 返回会话ID
func (sc *SessionCacheImpl) SessionID() string {
	return sc.sessionID
}

// ClearSession 清空当前会话缓存
func (sc *SessionCacheImpl) ClearSession(ctx context.Context) error {
	return sc.Clear(ctx)
}

// ExpireSession 设置会话过期时间
func (sc *SessionCacheImpl) ExpireSession(ctx context.Context, ttl time.Duration) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	
	sc.ttl = ttl
	// 为所有现有条目更新过期时间
	if ttl > 0 {
		expiresAt := time.Now().Add(ttl)
		for _, entry := range sc.cache {
			entry.expiresAt = expiresAt
		}
	}
	
	return nil
}

// Stats 获取缓存统计信息
func (sc *SessionCacheImpl) Stats() SessionCacheStats {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	
	stats := SessionCacheStats{
		SessionID:   sc.sessionID,
		CreatedAt:   sc.createdAt,
		EntryCount:  len(sc.cache),
		TotalMemory: 0,
	}
	
	now := time.Now()
	expiredCount := 0
	
	for _, entry := range sc.cache {
		// 计算内存使用（近似值）
		stats.TotalMemory += uint64(len(entry.value))
		stats.TotalAccessCount += entry.accessCount
		
		// 统计过期条目
		if sc.ttl > 0 && now.After(entry.expiresAt) {
			expiredCount++
		}
	}
	
	stats.ExpiredCount = expiredCount
	stats.Uptime = time.Since(sc.createdAt)
	
	return stats
}

// SessionCacheStats 会话缓存统计信息
type SessionCacheStats struct {
	SessionID        string
	CreatedAt        time.Time
	EntryCount       int
	ExpiredCount     int
	TotalMemory      uint64
	TotalAccessCount int
	Uptime           time.Duration
}

// SessionCacheManager 会话缓存管理器
type SessionCacheManager struct {
	sessions map[string]*SessionCacheImpl
	mu       sync.RWMutex
}

// NewSessionCacheManager 创建会话缓存管理器
func NewSessionCacheManager() *SessionCacheManager {
	return &SessionCacheManager{
		sessions: make(map[string]*SessionCacheImpl),
	}
}

// GetOrCreateSession 获取或创建会话缓存
func (m *SessionCacheManager) GetOrCreateSession(sessionID string) *SessionCacheImpl {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if session, exists := m.sessions[sessionID]; exists {
		return session
	}
	
	session := NewSessionCache(sessionID)
	m.sessions[sessionID] = session
	return session
}

// GetSession 获取会话缓存
func (m *SessionCacheManager) GetSession(sessionID string) (*SessionCacheImpl, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	session, exists := m.sessions[sessionID]
	return session, exists
}

// RemoveSession 移除会话缓存
func (m *SessionCacheManager) RemoveSession(sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	delete(m.sessions, sessionID)
}

// ClearAllSessions 清空所有会话缓存
func (m *SessionCacheManager) ClearAllSessions() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.sessions = make(map[string]*SessionCacheImpl)
}

// Stats 获取所有会话统计信息
func (m *SessionCacheManager) Stats() []SessionCacheStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	stats := make([]SessionCacheStats, 0, len(m.sessions))
	for _, session := range m.sessions {
		stats = append(stats, session.Stats())
	}
	
	return stats
}