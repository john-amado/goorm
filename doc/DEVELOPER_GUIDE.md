# GoORM 开发者指南

本文档为开发者提供详细的 GoORM 使用指南。由于 GoORM 是一个相对较新的库，本指南旨在帮助开发者理解如何正确使用 GoORM 的各种功能，同时也适合作为 AI 代码助手的参考文档。

## 📋 目录

1. [概述](#概述)
2. [安装](#安装)
3. [快速开始](#快速开始)
4. [模型定义](#模型定义)
5. [数据库连接](#数据库连接)
6. [基本操作](#基本操作)
7. [事务处理](#事务处理)
8. [模式选择](#模式选择)
9. [错误处理](#错误处理)
10. [高级功能](#高级功能)
11. [常见问题](#常见问题)

## 概述

GoORM 是一个高性能、双模式的 Go SQL 操作库。它提供两种工作模式：
- **反射模式**：使用反射加缓存，便于快速开发
- **生成代码模式**：使用零反射生成代码，提供生产环境最佳性能
- **自动模式**：智能选择最佳实现（默认模式）

### 核心包

```go
import (
    "goorm/pkg/builder"     // 查询构建器（主要入口）
    "goorm/pkg/mapper"      // 元数据管理（双模式核心）
    "goorm/pkg/driver"      // 数据库驱动抽象
    "goorm/pkg/generator"   // 代码生成器
    "goorm/pkg/refcache"    // 反射缓存实现
)
```

## 安装

```bash
# 安装 GoORM
go get goorm

# 如果需要使用 MySQL
go get github.com/go-sql-driver/mysql

# 如果需要使用 PostgreSQL
go get github.com/lib/pq
```

## 快速开始

### 1. 定义模型

```go
// 在 model/user.go 文件中
package model

//goorm:table users  // 表名注释（可选，默认使用结构体名称的小写）
type User struct {
    ID       int64  `db:"id,primary,auto"`    // 主键，自增
    Username string `db:"username"`           // 普通字段
    Email    string `db:"email,omitempty"`    // 空值忽略
    Age      int    `db:"age"`
    CreatedAt time.Time `db:"created_at"`     // 时间字段
}
```

### 2. 创建数据库连接

```go
package main

import (
    "database/sql"
    "log"
    "time"
    _ "github.com/go-sql-driver/mysql" // MySQL驱动
)

func main() {
    // MySQL 连接
    db, err := sql.Open("mysql", "user:password@tcp(localhost:3306)/database?parseTime=true")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()
    
    // 配置连接池
    db.SetMaxOpenConns(50)
    db.SetMaxIdleConns(25)
    db.SetConnMaxLifetime(10 * time.Minute)
    
    // 测试连接
    if err := db.Ping(); err != nil {
        log.Fatal(err)
    }
    
    // 后续代码...
}
```

### 3. 创建查询构建器

```go
import (
    "goorm/pkg/builder"
    "goorm/examples/model" // 你的模型包
)

func main() {
    // ... 数据库连接代码 ...
    
    // 创建查询构建器（使用自动模式）
    qb := builder.New(db, &model.User{})
    
    // 或者指定元数据（生成代码模式下）
    // qb := builder.New(db, model.UserMeta{})
    
    // 后续操作...
}
```

## 模型定义

### 结构体标签

| 标签选项                     | 说明       | 示例                   |
| ---------------------------- | ---------- | ---------------------- |
| `db:"column_name"`           | 指定列名   | `db:"username"`        |
| `db:"column_name,primary"`   | 主键标识   | `db:"id,primary"`      |
| `db:"column_name,auto"`      | 自增标识   | `db:"id,primary,auto"` |
| `db:"column_name,omitempty"` | 空值忽略   | `db:"email,omitempty"` |
| `db:"column_name,json"`      | JSON序列化 | `db:"metadata,json"`   |

### 表名注释

```go
//goorm:table users  // 指定表名为 users
type User struct {
    // 字段定义...
}

// 如果不指定，默认使用结构体名称的小写形式（如 user）
```

### 关联关系（TODO: 未来版本支持）

```go
// 一对多关联
type Post struct {
    ID      int64  `db:"id,primary,auto"`
    Title   string `db:"title"`
    UserID  int64  `db:"user_id"`
    // 关联标签（未来版本）
    // User    *User  `db:"user,belongs_to"`
}

// 多对多关联
type Tag struct {
    ID   int64  `db:"id,primary,auto"`
    Name string `db:"name"`
    // Posts []*Post `db:"posts,many_to_many"`
}
```

## 数据库连接

### MySQL 连接

```go
import (
    "database/sql"
    _ "github.com/go-sql-driver/mysql"
)

func main() {
    // 基本连接
    db, err := sql.Open("mysql", "user:password@tcp(localhost:3306)/database")
    
    // 带参数连接
    dsn := "user:password@tcp(localhost:3306)/database?charset=utf8mb4&parseTime=True&loc=Local"
    db, err := sql.Open("mysql", dsn)
}
```

### PostgreSQL 连接

```go
import (
    "database/sql"
    _ "github.com/lib/pq"
)

func main() {
    // 基本连接
    db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=secret dbname=mydb sslmode=disable")
    
    // URL 格式
    db, err := sql.Open("postgres", "postgres://user:password@localhost/dbname?sslmode=disable")
}
```

### 使用 GoORM 驱动抽象

```go
import (
    "goorm/pkg/driver"
    "goorm/pkg/builder"
)

func main() {
    // 使用 MySQL 驱动
    mysqlDriver := driver.NewMySQL()
    db, err := mysqlDriver.Open("user:password@tcp(localhost:3306)/database")
    
    // 或者直接使用 sql.Open，然后创建构建器时指定驱动
    qb := builder.NewWithDriver(db, &model.User{}, driver.NewMySQL())
}
```

## 基本操作

### 查询操作

```go
import (
    "context"
    "goorm/pkg/builder"
)

// 创建上下文
ctx := context.Background()

// 1. 查询所有记录
rows, err := qb.Select().
    Where("age > ?", 18).
    OrderBy("created_at DESC").
    Limit(10).
    Query(ctx)
if err != nil {
    log.Fatal(err)
}
defer rows.Close()

// 遍历结果（生成代码模式）
for rows.Next() {
    user, err := model.ScanUser(rows)  // 需要生成代码
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("User: %+v\n", user)
}

// 遍历结果（反射模式）
import "goorm/pkg/refcache"
for rows.Next() {
    var user model.User
    err := refcache.Scan(rows, &user)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("User: %+v\n", user)
}

// 2. 查询单条记录
row := qb.Select().
    Where("id = ?", 1).
    QueryRow(ctx)

var user model.User
// 生成代码模式
user, err := model.ScanUser(row)
// 反射模式
err := refcache.Scan(row, &user)

// 3. 查询特定列
rows, err := qb.Select("username", "email").
    Where("age > ?", 18).
    Query(ctx)

// 4. 计数查询
count, err := qb.Select("COUNT(*)").
    Where("age > ?", 18).
    Count(ctx)

// 5. 是否存在检查
exists, err := qb.Select("1").
    Where("email = ?", "test@example.com").
    Exists(ctx)
```

### 插入操作

```go
// 1. 插入单条记录
newUser := model.User{
    Username: "john",
    Email:    "john@example.com",
    Age:      25,
}
result, err := qb.Insert(ctx, newUser)
if err != nil {
    log.Fatal(err)
}
id, _ := result.LastInsertId()
fmt.Printf("插入成功，ID: %d\n", id)

// 2. 批量插入
users := []model.User{
    {Username: "user1", Email: "user1@example.com", Age: 20},
    {Username: "user2", Email: "user2@example.com", Age: 22},
}
results, err := qb.InsertMany(ctx, users)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("批量插入 %d 条记录\n", len(results))
```

### 更新操作

```go
// 1. 条件更新
qb.Where("id = ?", 1)
updatedUser := model.User{
    Username: "john_updated",
    Email:    "john_updated@example.com",
    Age:      26,
}
affected, err := qb.Update(ctx, updatedUser)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("更新了 %d 条记录\n", affected)

// 2. 批量更新
qb.Where("age < ?", 18)
updateData := map[string]interface{}{
    "status": "minor",
    "updated_at": time.Now(),
}
affected, err := qb.UpdateMap(ctx, updateData)

// 3. 增量更新（如年龄+1）
qb.Where("id = ?", 1)
affected, err := qb.UpdateExpr(ctx, "age = age + ?", 1)
```

### 删除操作

```go
// 1. 条件删除
qb.Where("id = ?", 1)
affected, err := qb.Delete(ctx)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("删除了 %d 条记录\n", affected)

// 2. 批量删除
qb.Where("age < ?", 18)
affected, err := qb.Delete(ctx)

// 3. 清空表（慎用）
affected, err := qb.DeleteAll(ctx)
```

## 事务处理

```go
// 1. 开始事务
txBuilder, err := qb.BeginTx(ctx, nil)
if err != nil {
    log.Fatal(err)
}
defer txBuilder.Rollback() // 确保发生错误时回滚

// 2. 在事务中执行操作
_, err = txBuilder.Insert(ctx, model.User{
    Username: "user1",
    Email:    "user1@example.com",
    Age:      25,
})
if err != nil {
    return err // 回滚会自动执行
}

_, err = txBuilder.Insert(ctx, model.User{
    Username: "user2",
    Email:    "user2@example.com",
    Age:      30,
})
if err != nil {
    return err
}

// 3. 提交事务
err = txBuilder.Commit()
if err != nil {
    log.Fatal(err)
}

// 4. 事务辅助函数
err = builder.WithTransaction(ctx, db, func(txBuilder *builder.QueryBuilder) error {
    // 在事务中执行操作
    _, err := txBuilder.Insert(ctx, user1)
    if err != nil {
        return err
    }
    
    _, err = txBuilder.Insert(ctx, user2)
    if err != nil {
        return err
    }
    
    return nil // 自动提交
})
```

## 模式选择

GoORM 提供三种运行模式，可以通过 `mapper.SetMode()` 设置：

### 1. 自动模式（默认）

```go
import "goorm/pkg/mapper"

func main() {
    // 自动模式（默认）：优先使用生成代码，若未生成则回退到反射
    mapper.SetMode(mapper.ModeAuto)
    
    // 或者不设置，默认就是自动模式
}
```

### 2. 反射模式

```go
func main() {
    // 反射模式：强制使用反射+缓存，无需生成代码
    mapper.SetMode(mapper.ModeReflect)
    
    // 适合开发初期、小型项目或快速原型
}
```

### 3. 生成代码模式

```go
func main() {
    // 生成代码模式：强制使用生成代码，若未生成则报错
    mapper.SetMode(mapper.ModeGenerated)
    
    // 生产环境推荐，需要先运行代码生成
    // goorm gen ./...
}
```

### 4. 代码生成

```bash
# 生成单个模型文件
goorm gen -input model/user.go -output model/user_gen.go

# 生成整个目录的模型代码
goorm gen ./model

# 设置自动生成（推荐）
goorm setup
```

## 错误处理

### 常见错误类型

```go
import (
    "errors"
    "fmt"
)

func handleQuery(qb *builder.QueryBuilder) error {
    // 执行查询
    rows, err := qb.Select().Where("age > ?", 18).Query(ctx)
    if err != nil {
        // 检查特定错误
        if strings.Contains(err.Error(), "no rows in result set") {
            return errors.New("未找到符合条件的记录")
        }
        
        // 数据库连接错误
        if strings.Contains(err.Error(), "connection refused") {
            return errors.New("数据库连接失败，请检查连接配置")
        }
        
        // 其他错误
        return fmt.Errorf("查询失败: %w", err)
    }
    defer rows.Close()
    
    // ... 处理结果
    
    return nil
}
```

### 验证错误

```go
// 插入前的数据验证
func validateUser(user model.User) error {
    if user.Username == "" {
        return errors.New("用户名不能为空")
    }
    
    if user.Age < 0 || user.Age > 150 {
        return errors.New("年龄必须在 0-150 之间")
    }
    
    // 邮箱格式验证
    if !strings.Contains(user.Email, "@") {
        return errors.New("邮箱格式不正确")
    }
    
    return nil
}

// 使用验证
newUser := model.User{Username: "john", Age: 25, Email: "john@example.com"}
if err := validateUser(newUser); err != nil {
    log.Fatal("数据验证失败:", err)
}

result, err := qb.Insert(ctx, newUser)
if err != nil {
    log.Fatal("插入失败:", err)
}
```

### 错误包装

```go
import "github.com/pkg/errors"

func createUser(qb *builder.QueryBuilder, user model.User) error {
    // 验证数据
    if err := validateUser(user); err != nil {
        return errors.Wrap(err, "用户数据验证失败")
    }
    
    // 执行插入
    result, err := qb.Insert(ctx, user)
    if err != nil {
        return errors.Wrap(err, "插入用户记录失败")
    }
    
    // 获取插入ID
    id, err := result.LastInsertId()
    if err != nil {
        return errors.Wrap(err, "获取插入ID失败")
    }
    
    fmt.Printf("用户创建成功，ID: %d\n", id)
    return nil
}

// 调用时处理错误
if err := createUser(qb, user); err != nil {
    log.Printf("创建用户失败: %+v\n", err) // 使用 %+v 打印堆栈信息
}
```

## 高级功能

### 预加载（关联查询）

```go
// 查询用户及其关联的帖子（一对多）
users, err := qb.Select().
    With("Posts", func(q *builder.QueryBuilder) {
        q.OrderBy("created_at DESC").Limit(5)
    }).
    Where("age > ?", 18).
    FindAll(ctx)

// 嵌套预加载
users, err := qb.Select().
    With("Posts.Comments", func(q *builder.QueryBuilder) {
        q.Where("is_deleted = ?", false)
    }).
    FindAll(ctx)
```

### 软删除

```go
// 在模型中添加软删除字段
type User struct {
    ID        int64     `db:"id,primary,auto"`
    Username  string    `db:"username"`
    DeletedAt time.Time `db:"deleted_at,omitempty"` // 软删除字段
}

// 软删除（实际是更新 deleted_at 字段）
qb.Where("id = ?", 1)
affected, err := qb.SoftDelete(ctx)

// 查询时自动过滤已删除的记录（默认行为）
users, err := qb.Select().Where("age > ?", 18).FindAll(ctx)

// 包含已删除的记录
users, err := qb.Select().WithDeleted().Where("age > ?", 18).FindAll(ctx)

// 恢复已删除的记录
qb.Where("id = ?", 1)
affected, err := qb.Restore(ctx)
```

### 分页查询

```go
// 简单分页
page := 1
pageSize := 10
offset := (page - 1) * pageSize

rows, err := qb.Select().
    OrderBy("created_at DESC").
    Limit(pageSize).
    Offset(offset).
    Query(ctx)

// 获取总记录数（用于计算总页数）
total, err := qb.Select("COUNT(*)").Count(ctx)
totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
```

### 复杂查询条件

```go
// 1. AND 条件
qb.Where("age > ? AND status = ?", 18, "active")

// 2. OR 条件
qb.Where("age < ? OR age > ?", 18, 60)

// 3. IN 查询
ages := []int{18, 20, 22}
qb.WhereIn("age", ages)

// 4. LIKE 查询
qb.Where("username LIKE ?", "%john%")

// 5. BETWEEN 查询
qb.Where("age BETWEEN ? AND ?", 18, 30)

// 6. 原生 SQL 条件
qb.WhereRaw("DATE(created_at) = CURDATE()")

// 7. 条件组合
qb.Where("age > ?", 18).
    AndWhere("status = ?", "active").
    OrWhere("email LIKE ?", "%admin%")
```

### 聚合查询

```go
// 1. 计数
count, err := qb.Select("COUNT(*)").Count(ctx)

// 2. 求和
totalAge, err := qb.Select("SUM(age)").SumInt(ctx)

// 3. 平均值
avgAge, err := qb.Select("AVG(age)").AvgFloat(ctx)

// 4. 最大值/最小值
maxAge, err := qb.Select("MAX(age)").MaxInt(ctx)
minAge, err := qb.Select("MIN(age)").MinInt(ctx)

// 5. 分组统计
rows, err := qb.Select("status", "COUNT(*) as count").
    GroupBy("status").
    Having("COUNT(*) > ?", 5).
    Query(ctx)
```

## 常见问题

### Q1: 如何选择使用反射模式还是生成代码模式？

**选择建议：**
- **开发初期/快速原型**：使用反射模式（`ModeReflect`），无需代码生成步骤
- **生产环境**：使用生成代码模式（`ModeGenerated`），获得最佳性能
- **大多数情况**：使用自动模式（`ModeAuto`），让 GoORM 智能选择

### Q2: 生成的代码文件应该提交到版本控制吗？

**建议：** 是的，生成的 `*_gen.go` 文件应该提交到版本控制，这样：
1. 其他开发者无需重新生成
2. CI/CD 流水线可以直接使用
3. 确保生产环境的一致性

### Q3: 如何处理数据库迁移？

目前 GoORM 不包含迁移工具，建议：
1. 使用专门的迁移工具（如 golang-migrate）
2. 在应用启动时检查表结构
3. 未来版本可能会集成迁移功能

### Q4: 支持哪些数据库？

目前支持：
- ✅ MySQL
- ✅ PostgreSQL
- ⚠️ SQLite（基础支持）

### Q5: 如何处理复杂 JOIN 查询？

当前版本建议：
1. 使用预加载（`With()`）处理常见关联
2. 复杂 JOIN 可以使用原生 SQL
3. 未来版本会增强 JOIN 构建器

## 最佳实践

### 1. 项目结构

```
myapp/
├── cmd/
│   └── server/
│       └── main.go          # 应用入口
├── internal/
│   ├── model/               # 数据模型
│   │   ├── user.go
│   │   ├── user_gen.go      # 生成的代码
│   │   ├── post.go
│   │   └── post_gen.go
│   └── repository/          # 数据访问层
│       ├── user_repo.go
│       └── post_repo.go
└── go.mod
```

### 2. 代码组织

```go
// internal/repository/user_repo.go
package repository

import (
    "context"
    "myapp/internal/model"
    "goorm/pkg/builder"
)

type UserRepository struct {
    qb *builder.QueryBuilder
}

func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{
        qb: builder.New(db, &model.User{}),
    }
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
    row := r.qb.Select().Where("email = ?", email).QueryRow(ctx)
    
    var user model.User
    err := model.ScanUser(row) // 生成代码模式
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, nil // 未找到
        }
        return nil, err
    }
    
    return &user, nil
}
```

### 3. 错误处理策略

```go
// 定义应用错误类型
var (
    ErrUserNotFound = errors.New("用户不存在")
    ErrEmailExists  = errors.New("邮箱已存在")
)

// 在 Repository 中转换错误
func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
    // 检查邮箱是否已存在
    existing, err := r.FindByEmail(ctx, user.Email)
    if err != nil {
        return fmt.Errorf("查询用户失败: %w", err)
    }
    
    if existing != nil {
        return ErrEmailExists
    }
    
    // 执行插入
    result, err := r.qb.Insert(ctx, *user)
    if err != nil {
        return fmt.Errorf("创建用户失败: %w", err)
    }
    
    id, err := result.LastInsertId()
    if err != nil {
        return fmt.Errorf("获取插入ID失败: %w", err)
    }
    
    user.ID = id
    return nil
}
```

## 总结

GoORM 是一个功能丰富、性能优异的 Go ORM 库。使用 GoORM 时，应注意以下几点：

1. **导入正确的包**：主要使用 `builder` 包
2. **选择合适的模式**：根据场景选择合适的模式
3. **提供完整示例**：包括模型定义、连接、操作和错误处理
4. **注意错误处理**：Go 的错误处理很重要，不要忽略错误
5. **考虑性能**：生产环境推荐使用生成代码模式

通过本指南，您应该能够掌握 GoORM 的主要功能和使用方法。

---

**最后更新**: 2026-03-08  
**GoORM 版本**: 0.1.0  
**Go 版本要求**: 1.21+