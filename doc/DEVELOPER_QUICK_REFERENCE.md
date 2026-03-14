# GoORM 开发者快速参考指南

本文档为开发者提供 GoORM 的快速参考信息。当您需要使用 GoORM 时，可以快速查阅此指南获取准确的代码示例和最佳实践。

## 🚀 快速开始模板

### 1. 模型定义模板

```go
// 文件: internal/model/user.go
package model

import "time"

//goorm:table users  // 可选，指定表名
type User struct {
    ID        int64     `db:"id,primary,auto"`      // 主键，自增
    Username  string    `db:"username"`             // 普通字段
    Email     string    `db:"email,omitempty"`      // 空值忽略
    Age       int       `db:"age"`                  // 整数字段
    CreatedAt time.Time `db:"created_at"`           // 时间字段
    UpdatedAt time.Time `db:"updated_at,omitempty"` // 更新时间
}

// 关联模型示例
type Post struct {
    ID      int64     `db:"id,primary,auto"`
    Title   string    `db:"title"`
    Content string    `db:"content"`
    UserID  int64     `db:"user_id"`  // 外键
    CreatedAt time.Time `db:"created_at"`
}
```

### 2. 数据库连接模板

```go
// 文件: cmd/server/main.go
package main

import (
    "database/sql"
    "log"
    "time"
    
    _ "github.com/go-sql-driver/mysql" // MySQL驱动
    // _ "github.com/lib/pq"           // PostgreSQL驱动
    
    "goorm/pkg/builder"
    "myapp/internal/model"
)

func main() {
    // MySQL 连接
    db, err := sql.Open("mysql", "user:password@tcp(localhost:3306)/database?parseTime=true")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()
    
    // 连接池配置（推荐）
    db.SetMaxOpenConns(50)
    db.SetMaxIdleConns(25)
    db.SetConnMaxLifetime(10 * time.Minute)
    
    // 测试连接
    if err := db.Ping(); err != nil {
        log.Fatal(err)
    }
    
    // 创建查询构建器
    qb := builder.New(db, &model.User{})
    
    // 启动应用...
}
```

### 3. 基本操作模板

#### 查询操作

```go
import (
    "context"
    "goorm/pkg/builder"
    "goorm/pkg/refcache"
)

// 上下文
ctx := context.Background()

// 创建查询构建器
qb := builder.New(db, &model.User{})

// 查询单条记录
row := qb.Select().
    Where("id = ?", 1).
    QueryRow(ctx)

// 生成代码模式扫描
user, err := model.ScanUser(row)

// 反射模式扫描
var user model.User
err := refcache.Scan(row, &user)

// 查询多条记录
rows, err := qb.Select().
    Where("age > ?", 18).
    OrderBy("created_at DESC").
    Limit(10).
    Query(ctx)
if err != nil {
    log.Fatal(err)
}
defer rows.Close()

// 遍历结果
for rows.Next() {
    // 生成代码模式
    user, err := model.ScanUser(rows)
    // 或反射模式
    // var user model.User
    // err := refcache.Scan(rows, &user)
    
    if err != nil {
        log.Fatal(err)
    }
    // 处理 user...
}

// 计数查询
count, err := qb.Select("COUNT(*)").
    Where("age > ?", 18).
    Count(ctx)

// 是否存在检查
exists, err := qb.Select("1").
    Where("email = ?", "test@example.com").
    Exists(ctx)
```

#### 插入操作

```go
// 插入单条记录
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

// 批量插入
users := []model.User{
    {Username: "user1", Email: "user1@example.com", Age: 20},
    {Username: "user2", Email: "user2@example.com", Age: 22},
}
results, err := qb.InsertMany(ctx, users)
```

#### 更新操作

```go
// 条件更新
qb.Where("id = ?", 1)
updatedUser := model.User{
    Username: "john_updated",
    Email:    "john_updated@example.com",
    Age:      26,
}
affected, err := qb.Update(ctx, updatedUser)

// 批量更新
qb.Where("age < ?", 18)
updateData := map[string]interface{}{
    "status": "minor",
    "updated_at": time.Now(),
}
affected, err := qb.UpdateMap(ctx, updateData)
```

#### 删除操作

```go
// 条件删除
qb.Where("id = ?", 1)
affected, err := qb.Delete(ctx)

// 批量删除
qb.Where("age < ?", 18)
affected, err := qb.Delete(ctx)
```

### 4. 事务处理模板

```go
// 手动事务管理
txBuilder, err := qb.BeginTx(ctx, nil)
if err != nil {
    log.Fatal(err)
}
defer txBuilder.Rollback() // 确保回滚

// 在事务中执行操作
_, err = txBuilder.Insert(ctx, user1)
if err != nil {
    return err
}

_, err = txBuilder.Insert(ctx, user2)
if err != nil {
    return err
}

// 提交事务
err = txBuilder.Commit()

// 使用辅助函数
err = builder.WithTransaction(ctx, db, func(txBuilder *builder.QueryBuilder) error {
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

## 🔧 模式选择指南

### 模式对比

| 模式             | 设置方法                               | 适用场景                     | 使用建议                                         |
| ---------------- | -------------------------------------- | ---------------------------- | ------------------------------------------------ |
| **自动模式**     | `mapper.SetMode(mapper.ModeAuto)`      | 默认模式，大多数项目         | 推荐使用自动模式，GoORM会智能选择最佳实现        |
| **反射模式**     | `mapper.SetMode(mapper.ModeReflect)`   | 开发初期、快速原型、小型项目 | 如果您想快速开始，可以使用反射模式，无需生成代码 |
| **生成代码模式** | `mapper.SetMode(mapper.ModeGenerated)` | 生产环境、性能要求高         | 生产环境推荐生成代码模式，需要先运行 `goorm gen` |

### 模式设置示例

```go
// 在 main 函数开始处设置模式
import "goorm/pkg/mapper"

func main() {
    // 方案1: 自动模式（推荐）
    mapper.SetMode(mapper.ModeAuto)
    
    // 方案2: 反射模式（快速开始）
    // mapper.SetMode(mapper.ModeReflect)
    
    // 方案3: 生成代码模式（生产环境）
    // mapper.SetMode(mapper.ModeGenerated)
    
    // ... 数据库连接和后续代码
}
```

### 代码生成命令

```bash
# 生成单个模型文件
goorm gen -input internal/model/user.go -output internal/model/user_gen.go

# 生成整个目录
goorm gen ./internal/model

# 设置自动生成（推荐）
goorm setup
```

## 📝 错误处理模板

### 基本错误处理

```go
// 查询错误处理
rows, err := qb.Select().Where("age > ?", 18).Query(ctx)
if err != nil {
    if strings.Contains(err.Error(), "no rows") {
        // 处理无结果情况
        return nil, nil
    }
    if strings.Contains(err.Error(), "connection refused") {
        // 处理连接错误
        return nil, fmt.Errorf("数据库连接失败: %w", err)
    }
    // 其他错误
    return nil, fmt.Errorf("查询失败: %w", err)
}
defer rows.Close()

// 插入错误处理
result, err := qb.Insert(ctx, user)
if err != nil {
    // 检查唯一约束冲突
    if strings.Contains(err.Error(), "Duplicate entry") {
        return fmt.Errorf("记录已存在: %w", err)
    }
    return fmt.Errorf("插入失败: %w", err)
}

// 获取插入ID
id, err := result.LastInsertId()
if err != nil {
    return fmt.Errorf("获取插入ID失败: %w", err)
}
```

### 自定义错误类型

```go
// 定义应用错误
var (
    ErrNotFound = errors.New("记录不存在")
    ErrExists   = errors.New("记录已存在")
    ErrInvalid  = errors.New("数据无效")
)

// 在 Repository 中使用
func (r *UserRepo) FindByID(ctx context.Context, id int64) (*model.User, error) {
    row := r.qb.Select().Where("id = ?", id).QueryRow(ctx)
    
    var user model.User
    err := model.ScanUser(row)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, ErrNotFound
        }
        return nil, fmt.Errorf("查询失败: %w", err)
    }
    
    return &user, nil
}
```

## 🏗️ 项目结构建议

### 推荐的项目结构

```
myapp/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口
├── internal/
│   ├── model/                   # 数据模型
│   │   ├── user.go
│   │   ├── user_gen.go          # 生成的代码（提交到版本控制）
│   │   ├── post.go
│   │   └── post_gen.go
│   ├── repository/              # 数据访问层
│   │   ├── user_repository.go
│   │   ├── post_repository.go
│   │   └── base_repository.go   # 基础 Repository
│   └── service/                 # 业务逻辑层
│       ├── user_service.go
│       └── post_service.go
├── pkg/                         # 可复用的包（可选）
│   └── database/
│       └── connection.go        # 数据库连接封装
└── go.mod
```

### Repository 模式示例

```go
// internal/repository/user_repository.go
package repository

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
    
    "myapp/internal/model"
    "goorm/pkg/builder"
)

type UserRepository interface {
    FindByID(ctx context.Context, id int64) (*model.User, error)
    FindByEmail(ctx context.Context, email string) (*model.User, error)
    Create(ctx context.Context, user *model.User) error
    Update(ctx context.Context, user *model.User) error
    Delete(ctx context.Context, id int64) error
}

type userRepository struct {
    qb *builder.QueryBuilder
}

func NewUserRepository(db *sql.DB) UserRepository {
    return &userRepository{
        qb: builder.New(db, &model.User{}),
    }
}

func (r *userRepository) FindByID(ctx context.Context, id int64) (*model.User, error) {
    row := r.qb.Select().Where("id = ?", id).QueryRow(ctx)
    
    var user model.User
    err := model.ScanUser(row)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, nil // 或自定义错误
        }
        return nil, fmt.Errorf("查询用户失败: %w", err)
    }
    
    return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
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

## ⚡ 性能优化建议

以下是提高 GoORM 应用性能的几点建议：

1. **使用生成代码模式**：
   ```go
   // 生产环境使用生成代码模式
   mapper.SetMode(mapper.ModeGenerated)
   // 并运行: goorm gen ./...
   ```

2. **合理使用连接池**：
   ```go
   // 根据负载调整连接池
   db.SetMaxOpenConns(100)  // 根据数据库限制调整
   db.SetMaxIdleConns(50)
   db.SetConnMaxLifetime(30 * time.Minute)
   ```

3. **使用批量操作**：
   ```go
   // 批量插入比循环插入更快
   users := []model.User{...}
   results, err := qb.InsertMany(ctx, users)
   ```

4. **避免 N+1 查询**：
   ```go
   // 使用预加载
   users, err := qb.Select().
       With("Posts", func(q *builder.QueryBuilder) {
           q.Limit(5)
       }).
       FindAll(ctx)
   ```

## 🔍 调试技巧

### 查看当前模式

```go
import "goorm/pkg/mapper"

func debugMode() {
    currentMode := mapper.GetMode()
    fmt.Printf("当前模式: %v\n", currentMode)
    // ModeAuto = 0, ModeReflect = 1, ModeGenerated = 2
}
```

### 检查生成代码是否可用

```go
func checkGeneratedCode() {
    // 尝试使用生成代码
    user := model.User{}
    meta := mapper.For(&user)
    
    if meta == nil {
        fmt.Println("警告: 没有可用的生成代码")
        fmt.Println("建议运行: goorm gen ./...")
    } else {
        fmt.Printf("表名: %s\n", meta.TableName())
        fmt.Printf("列名: %v\n", meta.ColumnNames())
    }
}
```

## 📚 相关文档链接

- [完整开发者指南](DEVELOPER_GUIDE.md) - 详细的 API 文档和示例
- [README.md](README.md) - 项目概述和快速开始
- [CONTRIBUTING.md](CONTRIBUTING.md) - 贡献指南
- [examples/](examples/) - 代码示例目录

---

## 💡 使用提示

使用 GoORM 时，请记住以下几点：

1. **导入正确的包**：主要使用 `builder` 包
2. **提供完整示例**：包括错误处理和资源清理
3. **考虑模式选择**：根据场景选择合适的模式
4. **注意性能**：生产环境推荐生成代码模式
5. **检查边界情况**：空值处理、错误处理等

通过此快速参考指南，您应该能够快速上手 GoORM 的大多数使用场景。

**最后更新**: 2026-03-08  
**适用版本**: GoORM 0.1.0+