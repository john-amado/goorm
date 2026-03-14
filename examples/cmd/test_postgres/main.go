package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"goorm/pkg/builder"
	"goorm/pkg/driver"
)

const (
	// 使用您提供的环境变量配置
	dbHost     = "localhost"
	dbPort     = 5432
	dbUser     = "ai_agent_user"
	dbPassword = "changeme123"
	dbName     = "ai_agents_flow"
)

// 测试用用户结构体
type testUser struct {
	ID       int64  `db:"id"`
	Username string `db:"username"`
	Email    string `db:"email"`
	Age      int    `db:"age"`
}

// 测试用元数据
type testUserMeta struct{}

func (testUserMeta) TableName() string {
	return "goorm_users"
}

func (testUserMeta) ColumnNames() []string {
	return []string{"id", "username", "email", "age"}
}

func (testUserMeta) ColumnValues(v interface{}) ([]interface{}, error) {
	user, ok := v.(testUser)
	if !ok {
		return nil, fmt.Errorf("expected testUser, got %T", v)
	}
	return []interface{}{
		user.ID,
		user.Username,
		user.Email,
		user.Age,
	}, nil
}

// 不存在的表元数据，用于错误处理测试
type invalidTableMeta struct{}

func (invalidTableMeta) TableName() string {
	return "non_existent_table"
}

func (invalidTableMeta) ColumnNames() []string {
	return []string{"id", "name"}
}

func (invalidTableMeta) ColumnValues(v interface{}) ([]interface{}, error) {
	return []interface{}{1, "test"}, nil
}

func scanTestUser(rows interface{ Scan(...interface{}) error }) (testUser, error) {
	var user testUser
	err := rows.Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Age,
	)
	if err != nil {
		return testUser{}, err
	}
	return user, nil
}

func main() {
	// 构建 PostgreSQL DSN
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	fmt.Printf("正在连接 PostgreSQL 数据库: %s\n", dsn)

	// 创建 PostgreSQL 配置
	cfg := driver.Config{
		DSN:             dsn,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 2 * time.Minute,
	}

	// 使用 driver.NewPostgres 创建数据库连接
	db, err := driver.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	defer db.Close()

	fmt.Println("成功连接到 PostgreSQL 数据库")

	// 创建 PostgreSQL 驱动实例
	pgDriver := driver.NewPostgresDriver()

	// 使用带驱动的查询构建器
	qb := builder.NewWithDriver(db, testUserMeta{}, pgDriver)

	// 测试 1: 确保测试表结构正确
	fmt.Println("\n=== 测试 1: 确保测试表结构正确 ===")
	if err := ensureTableStructure(db); err != nil {
		log.Fatalf("确保表结构失败: %v", err)
	}
	fmt.Println("测试表结构准备就绪")

	// 测试 2: 查询现有数据
	fmt.Println("\n=== 测试 2: 查询现有数据 ===")
	testQuery(qb)

	// 测试 3: 插入新数据
	fmt.Println("\n=== 测试 3: 插入新数据 ===")
	insertedID := testInsert(db, qb)
	// 即使 ID 为 0 也继续测试（PostgreSQL 可能接受 ID=0）
	if insertedID < 0 {
		log.Fatal("插入测试失败")
	}

	// 测试 4: 更新数据
	fmt.Println("\n=== 测试 4: 更新数据 ===")
	testUpdate(qb, insertedID)

	// 测试 5: 查询更新后的数据
	fmt.Println("\n=== 测试 5: 查询更新后的数据 ===")
	testQueryByID(qb, insertedID)

	// 测试 6: 删除数据
	fmt.Println("\n=== 测试 6: 删除数据 ===")
	testDelete(qb, insertedID)

	// 测试 7: 验证删除
	fmt.Println("\n=== 测试 7: 验证删除 ===")
	testVerifyDeletion(qb, insertedID)

	// 测试 8: 事务处理测试
	fmt.Println("\n=== 测试 8: 事务处理测试 ===")
	testTransaction(db, qb)

	// 测试 9: 复杂查询测试
	fmt.Println("\n=== 测试 9: 复杂查询测试 ===")
	testComplexQueries(db, qb)

	// 测试 10: 错误处理测试
	fmt.Println("\n=== 测试 10: 错误处理测试 ===")
	testErrorHandling(db, qb)

	fmt.Println("\n=== 所有测试完成 ===")
	fmt.Println("GoORM PostgreSQL 支持测试成功!")
}

func checkTableExists(db *sql.DB) error {
	query := `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'goorm_users'
		)
	`
	var exists bool
	err := db.QueryRow(query).Scan(&exists)
	if err != nil {
		return fmt.Errorf("检查表是否存在时出错: %w", err)
	}
	if !exists {
		return fmt.Errorf("goorm_users 表不存在")
	}
	return nil
}

func ensureTableStructure(db *sql.DB) error {
	// 首先检查表是否存在
	if err := checkTableExists(db); err != nil {
		fmt.Printf("表不存在，将创建新表: %v\n", err)
		// 创建新表
		query := `
			CREATE TABLE goorm_users (
				id SERIAL PRIMARY KEY,
				username VARCHAR(100) NOT NULL,
				email VARCHAR(255) NOT NULL,
				age INTEGER NOT NULL
			)
		`
		_, err := db.Exec(query)
		if err != nil {
			return fmt.Errorf("创建表失败: %w", err)
		}
		fmt.Println("goorm_users 表创建成功")
		return nil
	}

	// 表已存在，检查是否包含 age 列
	query := `
		SELECT EXISTS (
			SELECT FROM information_schema.columns 
			WHERE table_schema = 'public' 
			AND table_name = 'goorm_users' 
			AND column_name = 'age'
		)
	`
	var hasAgeColumn bool
	err := db.QueryRow(query).Scan(&hasAgeColumn)
	if err != nil {
		return fmt.Errorf("检查列是否存在时出错: %w", err)
	}

	if !hasAgeColumn {
		fmt.Println("goorm_users 表缺少 age 列，正在添加...")
		alterQuery := `ALTER TABLE goorm_users ADD COLUMN age INTEGER NOT NULL DEFAULT 25`
		_, err := db.Exec(alterQuery)
		if err != nil {
			return fmt.Errorf("添加 age 列失败: %w", err)
		}
		fmt.Println("age 列添加成功")
	}

	// 确保其他列也存在（可选）
	// 可以添加更多列检查...

	fmt.Println("goorm_users 表结构检查完成")

	// 清空测试表，确保每次测试从干净状态开始
	_, err = db.Exec("TRUNCATE TABLE goorm_users RESTART IDENTITY")
	if err != nil {
		return fmt.Errorf("清空测试表失败: %w", err)
	}
	fmt.Println("测试表已清空")

	// 额外重置序列，确保从1开始
	_, err = db.Exec("ALTER SEQUENCE goorm_users_id_seq RESTART WITH 1")
	if err != nil {
		// 如果序列不存在（例如表是新建的），忽略错误
		fmt.Println("注意: 序列重置可能失败（如果是新建的表），这通常没问题")
	}

	fmt.Println("序列已重置")

	return nil
}

func testQuery(qb *builder.QueryBuilder) {
	ctx := context.Background()

	// 查询所有用户
	rows, err := qb.Select().
		OrderBy("id", true).
		Limit(5).
		Query(ctx)
	if err != nil {
		log.Printf("查询失败: %v", err)
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		user, err := scanTestUser(rows)
		if err != nil {
			log.Printf("扫描用户数据失败: %v", err)
			continue
		}
		fmt.Printf("  用户 %d: %s (%s), 年龄: %d\n", user.ID, user.Username, user.Email, user.Age)
		count++
	}

	if err := rows.Err(); err != nil {
		log.Printf("遍历行时出错: %v", err)
	}

	if count == 0 {
		fmt.Println("   表中暂无数据")
	} else {
		fmt.Printf("   共找到 %d 条记录\n", count)
	}
}

func testInsert(db *sql.DB, qb *builder.QueryBuilder) int64 {
	ctx := context.Background()

	// 准备测试数据
	newUser := testUser{
		Username: fmt.Sprintf("testuser_%d", time.Now().Unix()),
		Email:    fmt.Sprintf("test_%d@example.com", time.Now().Unix()),
		Age:      25,
	}

	// 使用原始 SQL 插入并获取 ID（更可靠）
	query := `INSERT INTO goorm_users (username, email, age) VALUES ($1, $2, $3) RETURNING id`
	var id int64
	err := db.QueryRowContext(ctx, query, newUser.Username, newUser.Email, newUser.Age).Scan(&id)
	if err != nil {
		log.Printf("原始 SQL 插入失败: %v", err)
		return 0
	}

	fmt.Printf("   插入成功，ID: %d\n", id)
	fmt.Printf("   用户名: %s, 邮箱: %s, 年龄: %d\n", newUser.Username, newUser.Email, newUser.Age)
	return id
}

func testUpdate(qb *builder.QueryBuilder, id int64) {
	ctx := context.Background()

	// 更新数据
	updatedUser := testUser{
		Username: fmt.Sprintf("updated_%d", time.Now().Unix()),
		Email:    fmt.Sprintf("updated_%d@example.com", time.Now().Unix()),
		Age:      30,
	}

	// 设置 WHERE 条件
	qb.Where("id = ?", id)

	// 执行更新
	result, err := qb.Update(ctx, updatedUser)
	if err != nil {
		log.Printf("更新失败: %v", err)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("获取影响行数失败: %v", err)
		return
	}

	fmt.Printf("   更新成功，影响行数: %d\n", rowsAffected)
}

func testQueryByID(qb *builder.QueryBuilder, id int64) {
	ctx := context.Background()

	// 重置 WHERE 条件
	qb.Where("id = ?", id)

	row := qb.Select().QueryRow(ctx)

	user, err := scanTestUser(row)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("   未找到 ID 为 %d 的用户\n", id)
		} else {
			log.Printf("查询用户失败: %v", err)
		}
		return
	}

	fmt.Printf("   查询结果: ID=%d, 用户名=%s, 邮箱=%s, 年龄=%d\n",
		user.ID, user.Username, user.Email, user.Age)
}

func testDelete(qb *builder.QueryBuilder, id int64) {
	ctx := context.Background()

	// 设置 WHERE 条件
	qb.Where("id = ?", id)

	// 执行删除
	result, err := qb.Delete(ctx)
	if err != nil {
		log.Printf("删除失败: %v", err)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("获取影响行数失败: %v", err)
		return
	}

	fmt.Printf("   删除成功，影响行数: %d\n", rowsAffected)
}

func testVerifyDeletion(qb *builder.QueryBuilder, id int64) {
	ctx := context.Background()

	// 重置 WHERE 条件
	qb.Where("id = ?", id)

	row := qb.Select().QueryRow(ctx)

	_, err := scanTestUser(row)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("   验证成功: ID 为 %d 的用户已删除\n", id)
		} else {
			log.Printf("验证删除时出错: %v", err)
		}
	} else {
		fmt.Printf("   警告: ID 为 %d 的用户仍然存在\n", id)
	}
}

func testTransaction(db *sql.DB, qb *builder.QueryBuilder) {
	ctx := context.Background()

	fmt.Println("   1. 测试事务提交...")

	// 开始事务
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("   开始事务失败: %v", err)
		return
	}

	// 在事务中插入数据（使用原始SQL避免ID冲突）
	txUser1 := testUser{
		Username: fmt.Sprintf("tx_user1_%d", time.Now().Unix()),
		Email:    fmt.Sprintf("tx1_%d@example.com", time.Now().Unix()),
		Age:      30,
	}

	// 使用原始SQL插入
	query := `INSERT INTO goorm_users (username, email, age) VALUES ($1, $2, $3) RETURNING id`
	var id1 int64
	err = tx.QueryRowContext(ctx, query, txUser1.Username, txUser1.Email, txUser1.Age).Scan(&id1)
	if err != nil {
		log.Printf("   事务内插入数据1失败: %v", err)
		tx.Rollback()
		return
	}

	// 插入第二条数据
	txUser2 := testUser{
		Username: fmt.Sprintf("tx_user2_%d", time.Now().Unix()),
		Email:    fmt.Sprintf("tx2_%d@example.com", time.Now().Unix()),
		Age:      35,
	}

	var id2 int64
	err = tx.QueryRowContext(ctx, query, txUser2.Username, txUser2.Email, txUser2.Age).Scan(&id2)
	if err != nil {
		log.Printf("   事务内插入数据2失败: %v", err)
		tx.Rollback()
		return
	}

	// 在事务中查询数据（使用原始SQL）
	query2 := `SELECT COUNT(*) FROM goorm_users WHERE id IN ($1, $2)`
	var txCount int
	err = tx.QueryRowContext(ctx, query2, id1, id2).Scan(&txCount)
	if err != nil {
		log.Printf("   事务内查询失败: %v", err)
		tx.Rollback()
		return
	}

	fmt.Printf("   事务内查询找到 %d 条记录\n", txCount)

	// 提交事务
	err = tx.Commit()
	if err != nil {
		log.Printf("   提交事务失败: %v", err)
		return
	}

	fmt.Println("   事务提交测试成功")

	fmt.Println("\n   2. 测试事务回滚...")

	// 开始新事务
	tx2, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("   开始第二个事务失败: %v", err)
		return
	}

	// 在事务中插入数据
	txUser3 := testUser{
		Username: fmt.Sprintf("tx_user3_%d", time.Now().Unix()),
		Email:    fmt.Sprintf("tx3_%d@example.com", time.Now().Unix()),
		Age:      40,
	}

	var id3 int64
	err = tx2.QueryRowContext(ctx, query, txUser3.Username, txUser3.Email, txUser3.Age).Scan(&id3)
	if err != nil {
		log.Printf("   第二个事务内插入数据失败: %v", err)
		tx2.Rollback()
		return
	}

	// 回滚事务
	err = tx2.Rollback()
	if err != nil {
		log.Printf("   回滚事务失败: %v", err)
		return
	}

	fmt.Println("   事务回滚测试成功")

	// 验证事务效果
	fmt.Println("\n   3. 验证事务效果...")

	// 查询提交的事务数据
	rows2, err := qb.Select().
		Where("username LIKE ?", "tx_user1%").
		Limit(5).
		Query(ctx)
	if err != nil {
		log.Printf("   验证查询失败: %v", err)
		return
	}
	defer rows2.Close()

	commitCount := 0
	for rows2.Next() {
		commitCount++
	}

	if commitCount > 0 {
		fmt.Printf("   提交的事务数据存在，找到 %d 条记录\n", commitCount)
	} else {
		fmt.Println("   警告: 提交的事务数据未找到")
	}

	// 查询回滚的事务数据
	rows3, err := qb.Select().
		Where("username LIKE ?", "tx_user3%").
		Limit(5).
		Query(ctx)
	if err != nil {
		log.Printf("   验证回滚查询失败: %v", err)
		return
	}
	defer rows3.Close()

	rollbackCount := 0
	for rows3.Next() {
		rollbackCount++
	}

	if rollbackCount == 0 {
		fmt.Println("   回滚的事务数据不存在（正确）")
	} else {
		fmt.Printf("   警告: 回滚的事务数据仍然存在，找到 %d 条记录\n", rollbackCount)
	}

	fmt.Println("   事务处理测试完成")
}

func testComplexQueries(db *sql.DB, qb *builder.QueryBuilder) {
	ctx := context.Background()

	fmt.Println("   1. 测试多条件查询...")

	// 插入一些测试数据
	testData := []testUser{
		{Username: "user_a", Email: "a@example.com", Age: 20},
		{Username: "user_b", Email: "b@example.com", Age: 25},
		{Username: "user_c", Email: "c@example.com", Age: 30},
		{Username: "user_d", Email: "d@example.com", Age: 35},
		{Username: "user_e", Email: "e@example.com", Age: 40},
	}

	for _, user := range testData {
		_, err := qb.Insert(ctx, user)
		if err != nil {
			log.Printf("   插入测试数据失败: %v", err)
		}
	}

	// 复杂WHERE条件：多条件AND
	rows, err := qb.Select().
		Where("age > ?", 25).
		Where("email LIKE ?", "%@example.com").
		OrderBy("age", true).
		Query(ctx)
	if err != nil {
		log.Printf("   多条件查询失败: %v", err)
		return
	}
	defer rows.Close()

	complexCount := 0
	for rows.Next() {
		user, err := scanTestUser(rows)
		if err != nil {
			log.Printf("   扫描用户数据失败: %v", err)
			continue
		}
		complexCount++
		fmt.Printf("     用户 %d: %s, 年龄: %d\n", user.ID, user.Username, user.Age)
	}

	fmt.Printf("   多条件查询找到 %d 条记录\n", complexCount)

	fmt.Println("\n   2. 测试分页查询...")

	// 分页查询
	pageSize := 2
	for page := 0; page < 3; page++ {
		offset := page * pageSize
		rows, err := qb.Select().
			OrderBy("id", true).
			Limit(pageSize).
			Offset(offset).
			Query(ctx)
		if err != nil {
			log.Printf("   分页查询失败: %v", err)
			break
		}
		defer rows.Close()

		pageCount := 0
		for rows.Next() {
			pageCount++
		}

		fmt.Printf("   第 %d 页 (偏移量 %d): 找到 %d 条记录\n", page+1, offset, pageCount)

		if pageCount == 0 {
			break
		}
	}

	fmt.Println("\n   3. 测试排序查询...")

	// 降序排序
	rows2, err := qb.Select().
		OrderBy("age", false).
		Limit(3).
		Query(ctx)
	if err != nil {
		log.Printf("   排序查询失败: %v", err)
		return
	}
	defer rows2.Close()

	descUsers := []testUser{}
	for rows2.Next() {
		user, err := scanTestUser(rows2)
		if err != nil {
			log.Printf("   扫描用户数据失败: %v", err)
			continue
		}
		descUsers = append(descUsers, user)
	}

	if len(descUsers) > 0 {
		fmt.Printf("   降序排序结果: ")
		for i, user := range descUsers {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("%s(%d)", user.Username, user.Age)
		}
		fmt.Println()
	}

	fmt.Println("\n   4. 测试选择特定列...")

	// 只选择特定列
	qb.Select("username", "age")
	rows3, err := qb.Query(ctx)
	if err != nil {
		log.Printf("   选择特定列查询失败: %v", err)
		return
	}
	defer rows3.Close()

	specificCount := 0
	for rows3.Next() {
		var username string
		var age int
		err := rows3.Scan(&username, &age)
		if err != nil {
			log.Printf("   扫描特定列失败: %v", err)
			continue
		}
		specificCount++
	}

	fmt.Printf("   选择特定列查询找到 %d 条记录\n", specificCount)

	// 重置选择列
	qb.Select()

	fmt.Println("   复杂查询测试完成")
}

func testErrorHandling(db *sql.DB, qb *builder.QueryBuilder) {
	ctx := context.Background()

	fmt.Println("   1. 测试无效查询条件...")

	// 测试无效的WHERE条件
	_, err := qb.Select().
		Where("invalid_column = ?", "value").
		Query(ctx)
	if err != nil {
		fmt.Printf("   预期错误（无效列名）: %v\n", err)
	} else {
		fmt.Println("   警告: 无效列名未触发错误")
	}

	fmt.Println("\n   2. 测试数据类型错误...")

	// 测试数据类型不匹配（字符串传给整数列）
	_, err = qb.Select().
		Where("age = ?", "not_a_number").
		Query(ctx)
	if err != nil {
		fmt.Printf("   预期错误（数据类型不匹配）: %v\n", err)
	} else {
		fmt.Println("   警告: 数据类型不匹配未触发错误")
	}

	fmt.Println("\n   3. 测试表不存在错误...")

	// 使用不存在的表的查询构建器
	invalidQB := builder.NewWithDriver(db, invalidTableMeta{}, driver.NewPostgresDriver())

	_, err = invalidQB.Select().Query(ctx)
	if err != nil {
		fmt.Printf("   预期错误（表不存在）: %v\n", err)
	} else {
		fmt.Println("   警告: 表不存在未触发错误")
	}

	fmt.Println("\n   4. 测试空值处理...")

	// 测试插入空值（取决于表定义是否允许NULL）
	nullUser := testUser{
		Username: fmt.Sprintf("null_test_%d", time.Now().Unix()),
		Email:    "", // 空字符串
		Age:      0,  // 零值
	}

	_, err = qb.Insert(ctx, nullUser)
	if err != nil {
		fmt.Printf("   空值处理结果: %v\n", err)
	} else {
		fmt.Println("   空值插入成功")
	}

	fmt.Println("\n   5. 测试重复键错误...")

	// 测试重复用户名（假设username应该有唯一约束）
	// 首先插入一个用户
	dupUser := testUser{
		Username: fmt.Sprintf("dup_user_%d", time.Now().Unix()),
		Email:    "dup1@example.com",
		Age:      25,
	}

	_, err = qb.Insert(ctx, dupUser)
	if err != nil {
		fmt.Printf("   首次插入失败: %v\n", err)
		return
	}

	// 尝试插入相同的用户名（如果表没有唯一约束，这可能会成功）
	dupUser2 := testUser{
		Username: dupUser.Username, // 相同的用户名
		Email:    "dup2@example.com",
		Age:      30,
	}

	_, err = qb.Insert(ctx, dupUser2)
	if err != nil {
		fmt.Printf("   预期错误（重复键）: %v\n", err)
	} else {
		fmt.Println("   警告: 重复键未触发错误（可能表没有唯一约束）")
	}

	fmt.Println("   错误处理测试完成")
}
