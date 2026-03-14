package cache

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestMemoryCache_BasicOperations(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()

	// 创建区域
	region, err := cache.CreateRegion("test", 5*time.Minute)
	if err != nil {
		t.Fatalf("创建区域失败: %v", err)
	}

	// 测试设置和获取
	key := "test-key"
	value := []byte("test-value")

	err = region.Set(ctx, key, value, 0) // 0表示使用区域默认TTL
	if err != nil {
		t.Fatalf("设置缓存失败: %v", err)
	}

	retrieved, err := region.Get(ctx, key)
	if err != nil {
		t.Fatalf("获取缓存失败: %v", err)
	}

	if string(retrieved) != string(value) {
		t.Errorf("获取的缓存值不匹配: 期望 %s, 实际 %s", string(value), string(retrieved))
	}

	// 测试删除
	err = region.Delete(ctx, key)
	if err != nil {
		t.Fatalf("删除缓存失败: %v", err)
	}

	retrieved, err = region.Get(ctx, key)
	if err != nil {
		t.Fatalf("获取已删除缓存失败: %v", err)
	}

	if retrieved != nil {
		t.Errorf("删除后缓存值应为nil, 实际为 %s", string(retrieved))
	}

	// 测试存在性检查
	exists, err := region.Has(ctx, key)
	if err != nil {
		t.Fatalf("检查缓存存在失败: %v", err)
	}

	if exists {
		t.Errorf("删除后缓存不应存在")
	}
}

func TestMemoryCache_TTL(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()

	// 创建区域，TTL为1秒
	region, err := cache.CreateRegion("ttl-test", 1*time.Second)
	if err != nil {
		t.Fatalf("创建区域失败: %v", err)
	}

	key := "ttl-key"
	value := []byte("ttl-value")

	err = region.Set(ctx, key, value, 0) // 使用区域默认TTL
	if err != nil {
		t.Fatalf("设置缓存失败: %v", err)
	}

	// 立即获取，应该存在
	retrieved, err := region.Get(ctx, key)
	if err != nil {
		t.Fatalf("获取缓存失败: %v", err)
	}

	if string(retrieved) != string(value) {
		t.Errorf("获取的缓存值不匹配")
	}

	// 等待TTL过期
	time.Sleep(2 * time.Second)

	// 再次获取，应该不存在
	retrieved, err = region.Get(ctx, key)
	if err != nil {
		t.Fatalf("获取过期缓存失败: %v", err)
	}

	if retrieved != nil {
		t.Errorf("过期缓存应被清理, 实际为 %s", string(retrieved))
	}
}

func TestMemoryCache_Clear(t *testing.T) {
	ctx := context.Background()
	cache := NewMemoryCache()

	// 创建区域
	region, err := cache.CreateRegion("clear-test", 5*time.Minute)
	if err != nil {
		t.Fatalf("创建区域失败: %v", err)
	}

	// 设置多个值
	for i := 0; i < 5; i++ {
		key := string(rune('a' + i))
		value := []byte("value-" + key)
		err = region.Set(ctx, key, value, 0)
		if err != nil {
			t.Fatalf("设置缓存失败: %v", err)
		}
	}

	// 清空区域
	err = region.Clear(ctx)
	if err != nil {
		t.Fatalf("清空缓存失败: %v", err)
	}

	// 验证所有值都被清除
	for i := 0; i < 5; i++ {
		key := string(rune('a' + i))
		retrieved, err := region.Get(ctx, key)
		if err != nil {
			t.Fatalf("获取缓存失败: %v", err)
		}

		if retrieved != nil {
			t.Errorf("清空后缓存值 %s 应为nil, 实际为 %s", key, string(retrieved))
		}
	}
}

func TestSessionCache_BasicOperations(t *testing.T) {
	ctx := context.Background()
	cache := NewSessionCache("test-session")

	key := "session-key"
	value := []byte("session-value")

	// 设置值
	err := cache.Set(ctx, key, value, 5*time.Minute)
	if err != nil {
		t.Fatalf("设置会话缓存失败: %v", err)
	}

	// 获取值
	retrieved, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("获取会话缓存失败: %v", err)
	}

	if string(retrieved) != string(value) {
		t.Errorf("获取的会话缓存值不匹配: 期望 %s, 实际 %s", string(value), string(retrieved))
	}

	// 删除值
	err = cache.Delete(ctx, key)
	if err != nil {
		t.Fatalf("删除会话缓存失败: %v", err)
	}

	// 验证删除
	retrieved, err = cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("获取已删除会话缓存失败: %v", err)
	}

	if retrieved != nil {
		t.Errorf("删除后会话缓存值应为nil")
	}
}

func TestCacheManager_EntityCache(t *testing.T) {
	ctx := context.Background()

	// 创建内存缓存
	memoryCache := NewMemoryCache()
	memoryCache.CreateRegion("entity", 5*time.Minute)

	// 创建缓存管理器
	cacheManager := NewCacheManager(memoryCache)

	// 注册表配置
	config := CacheConfig{
		Region:        "entity",
		TTL:           5 * time.Minute,
		UseQueryCache: false,
	}
	cacheManager.RegisterTableConfig("users", config)

	// 测试实体缓存
	userID := 1
	userData := []byte(`{"id":1,"name":"张三","email":"zhangsan@example.com"}`)

	// 设置实体缓存
	err := cacheManager.SetEntity(ctx, "users", userID, userData)
	if err != nil {
		t.Fatalf("设置实体缓存失败: %v", err)
	}

	// 获取实体缓存
	retrieved, err := cacheManager.GetEntity(ctx, "users", userID)
	if err != nil {
		t.Fatalf("获取实体缓存失败: %v", err)
	}

	if string(retrieved) != string(userData) {
		t.Errorf("获取的实体缓存值不匹配")
	}

	// 删除实体缓存
	err = cacheManager.DeleteEntity(ctx, "users", userID)
	if err != nil {
		t.Fatalf("删除实体缓存失败: %v", err)
	}

	// 验证删除
	retrieved, err = cacheManager.GetEntity(ctx, "users", userID)
	if err != nil {
		t.Fatalf("获取已删除实体缓存失败: %v", err)
	}

	if retrieved != nil {
		t.Errorf("删除后实体缓存值应为nil")
	}
}

func TestCacheManager_QueryCache(t *testing.T) {
	ctx := context.Background()

	// 创建内存缓存
	memoryCache := NewMemoryCache()
	memoryCache.CreateRegion("query", 5*time.Minute)

	// 创建缓存管理器
	cacheManager := NewCacheManager(memoryCache)

	// 注册表配置
	config := CacheConfig{
		UseQueryCache:    true,
		QueryCacheRegion: "query",
		TTL:              5 * time.Minute,
	}
	cacheManager.RegisterTableConfig("users", config)

	// 测试查询缓存
	sql := "SELECT * FROM users WHERE id = ?"
	args := []interface{}{1}
	queryData := []byte(`[{"id":1,"name":"张三"},{"id":2,"name":"李四"}]`)

	// 设置查询缓存
	err := cacheManager.SetQuery(ctx, "users", sql, args, queryData)
	if err != nil {
		t.Fatalf("设置查询缓存失败: %v", err)
	}

	// 获取查询缓存
	retrieved, err := cacheManager.GetQuery(ctx, "users", sql, args...)
	if err != nil {
		t.Fatalf("获取查询缓存失败: %v", err)
	}

	if string(retrieved) != string(queryData) {
		t.Errorf("获取的查询缓存值不匹配")
	}

	// 删除查询缓存
	err = cacheManager.DeleteQuery(ctx, "users", sql, args...)
	if err != nil {
		t.Fatalf("删除查询缓存失败: %v", err)
	}

	// 验证删除
	retrieved, err = cacheManager.GetQuery(ctx, "users", sql, args...)
	if err != nil {
		t.Fatalf("获取已删除查询缓存失败: %v", err)
	}

	if retrieved != nil {
		t.Errorf("删除后查询缓存值应为nil")
	}
}

func TestKeyGenerator(t *testing.T) {
	generator := NewDefaultKeyGenerator("goorm")

	// 测试实体键生成
	entityKey := generator.GenerateEntityKey("users", 123)
	expectedEntityKey := "goorm:entity:123"
	if entityKey != expectedEntityKey {
		t.Errorf("实体键生成不匹配: 期望 %s, 实际 %s", expectedEntityKey, entityKey)
	}

	// 测试查询键生成
	sql := "SELECT * FROM users WHERE id = ?"
	args := []interface{}{123}
	queryKey := generator.GenerateQueryKey("users", sql, args...)

	// 查询键包含哈希值，不能精确匹配，但应包含前缀和表名
	if !strings.Contains(queryKey, "goorm:query:users:") {
		t.Errorf("查询键应包含前缀和表名, 实际 %s", queryKey)
	}

	// 测试区域键生成
	regionKey := generator.GenerateRegionKey("users", "posts")
	if !strings.Contains(regionKey, "goorm:users:posts") {
		t.Errorf("区域键应包含前缀和区域名, 实际 %s", regionKey)
	}
}

func TestCachePolicies(t *testing.T) {
	// 测试缓存策略常量
	if CachePolicyReadOnly != 0 {
		t.Errorf("CachePolicyReadOnly 应为 0, 实际为 %d", CachePolicyReadOnly)
	}

	if CachePolicyReadWrite != 1 {
		t.Errorf("CachePolicyReadWrite 应为 1, 实际为 %d", CachePolicyReadWrite)
	}

	if CachePolicyNonStrictReadWrite != 2 {
		t.Errorf("CachePolicyNonStrictReadWrite 应为 2, 实际为 %d", CachePolicyNonStrictReadWrite)
	}

	// 测试并发策略常量（常量已移除，注释掉测试）
	// if CacheConcurrencyStrategyNone != 0 {
	// 	t.Errorf("CacheConcurrencyStrategyNone 应为 0, 实际为 %d", CacheConcurrencyStrategyNone)
	// }
	//
	// if CacheConcurrencyStrategyReadWrite != 1 {
	// 	t.Errorf("CacheConcurrencyStrategyReadWrite 应为 1, 实际为 %d", CacheConcurrencyStrategyReadWrite)
	// }
	//
	// if CacheConcurrencyStrategyNonStrictReadWrite != 2 {
	// 	t.Errorf("CacheConcurrencyStrategyNonStrictReadWrite 应为 2, 实际为 %d", CacheConcurrencyStrategyNonStrictReadWrite)
	// }
}

func TestAdapter(t *testing.T) {
	ctx := context.Background()

	// 创建内存缓存
	memoryCache := NewMemoryCache()
	memoryCache.CreateRegion("adapter-test", 5*time.Minute)

	// 创建缓存管理器
	cacheManager := NewCacheManager(memoryCache)

	// 创建适配器
	adapter := NewBuilderCacheAdapter(cacheManager)

	// 测试实体缓存适配
	userID := 1
	userValue := map[string]interface{}{
		"id":    1,
		"name":  "张三",
		"email": "zhangsan@example.com",
	}

	// 设置实体缓存
	err := adapter.SetEntity(ctx, "users", userID, userValue, 5*time.Minute)
	if err != nil {
		t.Fatalf("适配器设置实体缓存失败: %v", err)
	}

	// 获取实体缓存
	retrieved, err := adapter.GetEntity(ctx, "users", userID)
	if err != nil {
		t.Fatalf("适配器获取实体缓存失败: %v", err)
	}

	// 验证获取的值
	if retrieved == nil {
		t.Errorf("适配器获取的实体缓存值为nil")
	}

	// 注意：由于JSON序列化/反序列化，类型可能改变
	// 这里只验证不为nil
}
