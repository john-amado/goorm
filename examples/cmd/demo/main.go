package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"goorm/examples/model"
	"goorm/pkg/builder"
	"goorm/pkg/driver"
)

func demoAPIs() {
	// 引用 driver 包以避免导入未使用错误
	_ = driver.NewPostgresDriver
	
	fmt.Println("=== GoORM API 演示 ===")

	// 演示查询构建器 API
	fmt.Println("1. 查询构建器示例:")
	fmt.Println("   qb := builder.New(db, model.UserMeta{})")
	fmt.Println("   rows, err := qb.Select().Where(\"age > ?\", 18).Limit(10).Query(ctx)")
	fmt.Println("")

	fmt.Println("2. 插入示例:")
	fmt.Println("   user := model.User{Username: \"john\", Email: \"john@example.com\", Age: 25}")
	fmt.Println("   result, err := qb.Insert(ctx, user)")
	fmt.Println("")

	fmt.Println("3. 更新示例:")
	fmt.Println("   qb.Where(\"id = ?\", 1)")
	fmt.Println("   updatedUser := model.User{Username: \"john_updated\", Email: \"john_updated@example.com\", Age: 26}")
	fmt.Println("   _, err = qb.Update(ctx, updatedUser)")
	fmt.Println("")

	fmt.Println("4. 删除示例:")
	fmt.Println("   qb.Where(\"id = ?\", 1)")
	fmt.Println("   _, err = qb.Delete(ctx)")
	fmt.Println("")

	fmt.Println("")
	fmt.Println("=== PostgreSQL 支持 ===")
	fmt.Println("使用 driver.NewPostgresDriver() 创建 PostgreSQL 驱动:")
	fmt.Println("   pgDriver := driver.NewPostgresDriver()")
	fmt.Println("   qb := builder.NewWithDriver(db, model.UserMeta{}, pgDriver)")
	fmt.Println("   // 或者使用 driver.NewPostgres() 创建数据库连接")
	fmt.Println("   // db, err := driver.NewPostgres(driver.Config{DSN: \"postgres://user:pass@localhost/dbname\"})")
	fmt.Println("")

	fmt.Println("=== 使用真实数据库 ===")
	fmt.Println("取消注释 main 函数中的数据库连接代码，并配置正确的 DSN")
	fmt.Println("MySQL 示例: db, err := sql.Open(\"mysql\", \"user:password@tcp(localhost:3306)/database\")")
	fmt.Println("PostgreSQL 示例: db, err := sql.Open(\"postgres\", \"postgres://user:password@localhost/dbname\")")
}

func main() {
	// 在实际使用中，这里需要真实的数据库连接
	// 例如：db, err := sql.Open("mysql", "user:pass@/dbname")
	var db *sql.DB // 假设已初始化

	// 如果 db 为 nil，则只演示 API 用法，不执行实际查询
	if db == nil {
		fmt.Println("注意：数据库连接为 nil，只演示 API 用法")
		fmt.Println("请取消注释下面的代码并配置真实的数据库连接")
		// 演示 API 用法后返回
		demoAPIs()
		return
	}

	// 创建查询构建器
	qb := builder.New(db, model.UserMeta{})

	// 查询示例：SELECT * FROM users WHERE age > 18 LIMIT 10
	rows, err := qb.Select().
		Where("age > ?", 18).
		Limit(10).
		Query(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		user, err := model.ScanUser(rows)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("User: %+v\n", user)
	}

	// 插入示例
	newUser := model.User{
		Username: "john",
		Email:    "john@example.com",
		Age:      25,
	}
	result, err := qb.Insert(context.Background(), newUser)
	if err != nil {
		log.Fatal(err)
	}
	id, _ := result.LastInsertId()
	fmt.Printf("Inserted user with ID: %d\n", id)

	// 更新示例
	qb.Where("id = ?", id)
	updatedUser := model.User{
		Username: "john_updated",
		Email:    "john_updated@example.com",
		Age:      26,
	}
	_, err = qb.Update(context.Background(), updatedUser)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("User updated")

	// 删除示例
	_, err = qb.Delete(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("User deleted")
}
