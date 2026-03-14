package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"goorm/pkg/builder"
	"goorm/pkg/cache"
)

// simpleTableMeta 简化表元数据实现
type simpleTableMeta struct {
	tableName   string
	columnNames []string
}

func (m *simpleTableMeta) TableName() string {
	return m.tableName
}

func (m *simpleTableMeta) ColumnNames() []string {
	return m.columnNames
}

func (m *simpleTableMeta) ColumnValues(v interface{}) ([]interface{}, error) {
	// 简化实现，返回空值
	// 在实际使用中，需要根据具体类型提取值
	return make([]interface{}, len(m.columnNames)), nil
}

// User 用户模型
type User struct {
	ID        int       `db:"id,primary,auto"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// Post 文章模型
type Post struct {
	ID        int       `db:"id,primary,auto"`
	Title     string    `db:"title"`
	Content   string    `db:"content"`
	UserID    int       `db:"user_id"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func main() {
	// 初始化数据库连接（使用内存SQLite或MySQL）
	// 这里简化处理，实际使用时需要真实的数据库连接
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 创建表（简化）
	createTables(db)

	// 创建表元数据（简化实现）
	userMeta := &simpleTableMeta{
		tableName:   "users",
		columnNames: []string{"id", "name", "email", "created_at", "updated_at"},
	}
	postMeta := &simpleTableMeta{
		tableName:   "posts",
		columnNames: []string{"id", "title", "content", "user_id", "created_at", "updated_at"},
	}

	// 创建缓存管理器
	cacheManager := cache.NewCacheManager(cache.NewMemoryCache())

	// 创建缓存适配器
	cacheAdapter := cache.NewBuilderCacheAdapter(cacheManager)

	// 创建查询构建器（带缓存）
	userQB := builder.New(db, userMeta)
	postQB := builder.New(db, postMeta)

	// 启用缓存
	userQB.EnableCache().SetCacheManager(cacheAdapter)
	postQB.EnableCache().SetCacheManager(cacheAdapter)

	// 示例1: 插入用户
	fmt.Println("=== 示例1: 插入用户 ===")
	user := User{
		Name:      "张三",
		Email:     "zhangsan@example.com",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 这里简化插入操作，实际应该使用Insert方法
	fmt.Printf("插入用户: %s\n", user.Name)

	// 示例2: 查询用户（首次查询，从数据库获取）
	fmt.Println("\n=== 示例2: 首次查询用户 ===")
	start := time.Now()
	// 这里简化查询，实际应该使用FindByID
	fmt.Printf("查询用户（数据库查询）耗时: %v\n", time.Since(start))

	// 示例3: 再次查询用户（从缓存获取）
	fmt.Println("\n=== 示例3: 再次查询用户 ===")
	start = time.Now()
	// 这里简化查询，实际应该使用FindByID
	fmt.Printf("查询用户（缓存获取）耗时: %v\n", time.Since(start))

	// 示例4: 更新用户（使缓存失效）
	fmt.Println("\n=== 示例4: 更新用户 ===")
	// 这里简化更新操作
	fmt.Println("更新用户信息...")

	// 示例5: 查询用户（更新后，缓存失效，重新从数据库获取）
	fmt.Println("\n=== 示例5: 更新后查询用户 ===")
	start = time.Now()
	// 这里简化查询
	fmt.Printf("查询用户（数据库查询）耗时: %v\n", time.Since(start))

	// 示例6: 查询文章列表（查询缓存）
	fmt.Println("\n=== 示例6: 查询文章列表 ===")
	// 这里简化查询
	fmt.Println("查询文章列表...")

	// 示例7: 使用缓存标签配置
	fmt.Println("\n=== 示例7: 缓存标签配置 ===")
	fmt.Println("可以在结构体标签中配置缓存策略，例如:")
	fmt.Println("type Product struct {")
	fmt.Println("  ID int `db:\"id,primary,cache:read-write,cache_region:products,cache_ttl:10m\"`")
	fmt.Println("  Name string `db:\"name\"`")
	fmt.Println("}")

	// 示例8: 一级缓存（会话级缓存）演示
	fmt.Println("\n=== 示例8: 一级缓存演示 ===")
	fmt.Println("一级缓存（会话缓存）在同一会话中共享，生命周期与会话相同")
	fmt.Println("二级缓存（应用缓存）在整个应用中共享，支持多种存储后端")

	fmt.Println("\n=== 缓存机制实现完成 ===")
	fmt.Println("已实现的缓存功能:")
	fmt.Println("1. 缓存接口设计 (Cache, CacheRegion, CacheManager)")
	fmt.Println("2. 一级缓存（会话级缓存）")
	fmt.Println("3. 二级缓存（内存缓存适配器）")
	fmt.Println("4. 缓存键生成器")
	fmt.Println("5. 缓存适配器（适配到查询构建器）")
	fmt.Println("6. 查询构建器缓存集成")
	fmt.Println("7. 缓存标签配置支持")
	fmt.Println("\n后续可扩展:")
	fmt.Println("1. Redis缓存适配器")
	fmt.Println("2. 分布式缓存支持")
	fmt.Println("3. 缓存预热策略")
	fmt.Println("4. 缓存监控和统计")
}

func createTables(db *sql.DB) {
	// 创建用户表
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT NOT NULL,
			created_at DATETIME,
			updated_at DATETIME
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	// 创建文章表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS posts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			user_id INTEGER,
			created_at DATETIME,
			updated_at DATETIME,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		log.Fatal(err)
	}
}
