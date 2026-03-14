package cache

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// KeyGenerator 缓存键生成器
type KeyGenerator interface {
	// GenerateEntityKey 生成实体缓存键
	GenerateEntityKey(tableName string, id interface{}) string
	
	// GenerateQueryKey 生成查询缓存键
	GenerateQueryKey(tableName string, sql string, args ...interface{}) string
	
	// GenerateRegionKey 生成带区域的缓存键
	GenerateRegionKey(region, key string) string
}

// DefaultKeyGenerator 默认键生成器
type DefaultKeyGenerator struct {
	// Prefix 键前缀
	Prefix string
	
	// Separator 分隔符
	Separator string
}

// NewDefaultKeyGenerator 创建默认键生成器
func NewDefaultKeyGenerator(prefix string) *DefaultKeyGenerator {
	return &DefaultKeyGenerator{
		Prefix:    prefix,
		Separator: ":",
	}
}

// GenerateEntityKey 生成实体缓存键
func (g *DefaultKeyGenerator) GenerateEntityKey(tableName string, id interface{}) string {
	return fmt.Sprintf("%s%s%s%s%v", g.Prefix, g.Separator, "entity", g.Separator, id)
}

// GenerateQueryKey 生成查询缓存键
func (g *DefaultKeyGenerator) GenerateQueryKey(tableName string, sql string, args ...interface{}) string {
	// 规范化SQL：去除多余空白
	sql = strings.TrimSpace(sql)
	sql = strings.Join(strings.Fields(sql), " ")
	
	// 计算SQL和参数的哈希值
	hash := fnv.New64a()
	hash.Write([]byte(sql))
	
	for _, arg := range args {
		// 将参数转换为字符串表示
		argStr := fmt.Sprintf("%v", arg)
		hash.Write([]byte(argStr))
	}
	
	hashValue := hash.Sum64()
	return fmt.Sprintf("%s%s%s%s%s%s%d", 
		g.Prefix, g.Separator, "query", g.Separator, 
		tableName, g.Separator, hashValue)
}

// GenerateRegionKey 生成带区域的缓存键
func (g *DefaultKeyGenerator) GenerateRegionKey(region, key string) string {
	return fmt.Sprintf("%s%s%s%s%s", g.Prefix, g.Separator, region, g.Separator, key)
}

// CacheKey 缓存键构建器
type CacheKey struct {
	generator KeyGenerator
	region    string
	tableName string
}

// NewCacheKey 创建缓存键构建器
func NewCacheKey(generator KeyGenerator) *CacheKey {
	return &CacheKey{
		generator: generator,
	}
}

// WithRegion 设置区域
func (k *CacheKey) WithRegion(region string) *CacheKey {
	k.region = region
	return k
}

// WithTable 设置表名
func (k *CacheKey) WithTable(tableName string) *CacheKey {
	k.tableName = tableName
	return k
}

// ForEntity 生成实体键
func (k *CacheKey) ForEntity(id interface{}) string {
	key := k.generator.GenerateEntityKey(k.tableName, id)
	if k.region != "" {
		return k.generator.GenerateRegionKey(k.region, key)
	}
	return key
}

// ForQuery 生成查询键
func (k *CacheKey) ForQuery(sql string, args ...interface{}) string {
	key := k.generator.GenerateQueryKey(k.tableName, sql, args...)
	if k.region != "" {
		return k.generator.GenerateRegionKey(k.region, key)
	}
	return key
}

// ForCustom 生成自定义键
func (k *CacheKey) ForCustom(customKey string) string {
	if k.region != "" {
		return k.generator.GenerateRegionKey(k.region, customKey)
	}
	return customKey
}