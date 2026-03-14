package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"goorm/examples/model"
	"goorm/pkg/driver"
	"goorm/pkg/migration"
	"goorm/pkg/repository"
)

func main() {
	fmt.Println("=== 数据库迁移与ORM集成演示 ===")
	
	// 创建临时目录用于迁移文件
	tmpDir, err := os.MkdirTemp("", "migration-orm-demo-*")
	if err != nil {
		log.Fatal("创建临时目录失败:", err)
	}
	defer os.RemoveAll(tmpDir)
	
	fmt.Printf("迁移文件目录: %s\n", tmpDir)
	
	// 创建迁移文件
	createMigrationFiles(tmpDir)
	
	// 使用SQLite内存数据库进行测试
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		log.Fatal("打开数据库失败:", err)
	}
	defer db.Close()
	
	// 创建MySQL方言
	mysqlDialect := driver.NewMySQLDialect()
	
	// 创建迁移配置
	config := migration.DefaultConfig()
	config.TableName = "orm_migrations"
	config.Verbose = true
	
	// 创建文件源
	source := migration.NewFileSource(tmpDir)
	
	// 创建迁移管理器
	mgr := migration.NewMigrationManager(db, mysqlDialect, source, config)
	
	ctx := context.Background()
	
	// 步骤1: 创建版本表
	fmt.Println("\n=== 步骤1: 创建版本表 ===")
	if err := mgr.CreateVersionTable(ctx); err != nil {
		log.Fatal("创建版本表失败:", err)
	}
	fmt.Println("版本表创建成功")
	
	// 步骤2: 执行迁移
	fmt.Println("\n=== 步骤2: 执行迁移 ===")
	if err := mgr.Migrate(ctx, ""); err != nil {
		log.Fatal("执行迁移失败:", err)
	}
	fmt.Println("迁移执行完成")
	
	// 步骤3: 创建UserRepository并测试
	fmt.Println("\n=== 步骤3: 创建UserRepository并测试 ===")
	
	// 创建UserRepository
	userRepo, err := createUserRepository(db)
	if err != nil {
		log.Fatal("创建UserRepository失败:", err)
	}
	
	// 测试CRUD操作
	testCRUDOperations(ctx, userRepo)
	
	// 步骤4: 查看迁移状态
	fmt.Println("\n=== 步骤4: 迁移状态 ===")
	statuses, err := mgr.Status(ctx)
	if err != nil {
		log.Fatal("获取迁移状态失败:", err)
	}
	
	fmt.Printf("迁移状态 (%d 个迁移):\n", len(statuses))
	for _, status := range statuses {
		applied := "未应用"
		if status.Applied {
			applied = "已应用"
		}
		fmt.Printf("  - %s: %s\n", status.Migration.Description(), applied)
	}
	
	fmt.Println("\n=== 迁移与ORM集成演示完成 ===")
}

// createUserRepository 创建UserRepository
func createUserRepository(db *sql.DB) (repository.Repository[model.User, int64], error) {
	// 创建scanner函数
	scanner := func(rows *sql.Rows) (*model.User, error) {
		user, err := model.ScanUser(rows)
		if err != nil {
			return nil, err
		}
		return &user, nil
	}
	
	// 创建UserMeta实例
	userMeta := model.UserMeta{}
	
	// 创建基础仓库
	repo := repository.NewBaseRepository[model.User, int64](db, userMeta, scanner)
	
	return repo, nil
}

// testCRUDOperations 测试CRUD操作
func testCRUDOperations(ctx context.Context, repo repository.Repository[model.User, int64]) {
	fmt.Println("\n--- 测试创建用户 ---")
	user1 := &model.User{
		Username: "john_doe",
		Email:    "john@example.com",
		Age:      30,
	}
	
	if err := repo.Create(ctx, user1); err != nil {
		log.Printf("创建用户失败: %v", err)
	} else {
		fmt.Printf("用户创建成功: %s (ID: %d)\n", user1.Username, user1.ID)
	}
	
	user2 := &model.User{
		Username: "jane_smith",
		Email:    "jane@example.com",
		Age:      25,
	}
	
	if err := repo.Create(ctx, user2); err != nil {
		log.Printf("创建用户失败: %v", err)
	} else {
		fmt.Printf("用户创建成功: %s (ID: %d)\n", user2.Username, user2.ID)
	}
	
	fmt.Println("\n--- 测试查询用户 ---")
	
	// 查找所有用户
	users, err := repo.FindAll(ctx)
	if err != nil {
		log.Printf("查询所有用户失败: %v", err)
	} else {
		fmt.Printf("共找到 %d 个用户:\n", len(users))
		for _, u := range users {
			fmt.Printf("  - %s (%s), 年龄: %d\n", u.Username, u.Email, u.Age)
		}
	}
	
	// 根据ID查找用户
	if user1.ID > 0 {
		foundUser, err := repo.FindByID(ctx, user1.ID)
		if err != nil {
			log.Printf("根据ID查找用户失败: %v", err)
		} else {
			fmt.Printf("根据ID找到用户: %s (%s)\n", foundUser.Username, foundUser.Email)
		}
	}
	
	fmt.Println("\n--- 测试更新用户 ---")
	if user2.ID > 0 {
		user2.Age = 26
		if err := repo.Update(ctx, user2); err != nil {
			log.Printf("更新用户失败: %v", err)
		} else {
			fmt.Printf("用户更新成功: %s 年龄更新为 %d\n", user2.Username, user2.Age)
		}
	}
	
	fmt.Println("\n--- 测试删除用户 ---")
	if user1.ID > 0 {
		if err := repo.DeleteByID(ctx, user1.ID); err != nil {
			log.Printf("删除用户失败: %v", err)
		} else {
			fmt.Printf("用户删除成功: ID %d\n", user1.ID)
		}
	}
	
	// 验证删除后的用户数量
	count, err := repo.Count(ctx)
	if err != nil {
		log.Printf("统计用户数量失败: %v", err)
	} else {
		fmt.Printf("删除后剩余用户数量: %d\n", count)
	}
}

// createMigrationFiles 创建示例迁移文件
func createMigrationFiles(dir string) {
	// 迁移1: 创建用户表（与User模型匹配）
	migration1Up := `CREATE TABLE users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT NOT NULL,
	email TEXT NOT NULL,
	age INTEGER NOT NULL,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX idx_users_username ON users(username);
CREATE UNIQUE INDEX idx_users_email ON users(email);
`

	migration1Down := `DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_username;
DROP TABLE IF EXISTS users;
`

	// 迁移2: 创建文章表（用于扩展演示）
	migration2Up := `CREATE TABLE posts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	content TEXT NOT NULL,
	user_id INTEGER NOT NULL,
	status TEXT DEFAULT 'draft',
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_posts_user_id ON posts(user_id);
CREATE INDEX idx_posts_status ON posts(status);
`

	migration2Down := `DROP INDEX IF EXISTS idx_posts_status;
DROP INDEX IF EXISTS idx_posts_user_id;
DROP TABLE IF EXISTS posts;
`

	// 写入迁移文件
	writeMigrationFile(dir, "001_create_users.up.sql", migration1Up)
	writeMigrationFile(dir, "001_create_users.down.sql", migration1Down)
	writeMigrationFile(dir, "002_create_posts.up.sql", migration2Up)
	writeMigrationFile(dir, "002_create_posts.down.sql", migration2Down)
	
	fmt.Println("创建了以下迁移文件:")
	fmt.Println("  - 001_create_users.up.sql")
	fmt.Println("  - 001_create_users.down.sql")
	fmt.Println("  - 002_create_posts.up.sql")
	fmt.Println("  - 002_create_posts.down.sql")
}

// writeMigrationFile 写入迁移文件
func writeMigrationFile(dir, filename, content string) {
	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		log.Fatal("写入迁移文件失败:", err)
	}
}