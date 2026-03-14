# GoORM - 高性能、双模式的 Go SQL 操作库

GoORM 是一个对 `database/sql` 进行二次封装的库，旨在提供高灵活性、高性能的 SQL 操作。通过创新的双模式架构，既支持开发时的反射+缓存模式保证便捷性，又支持生产环境的零反射代码生成模式保证极致性能。

## 特性

- **双模式架构**：开发时使用反射+缓存保证便捷性，生产时使用零反射代码生成保证极致性能，智能自动路由
- **生产环境零反射**：通过代码生成实现类型安全的数据映射，性能与手写代码一致，无运行时反射开销
- **无 SQL 字符串**：通过链式调用构建查询，无需手写 SQL 语句
- **自动预生成**：开发时无感知自动生成代码，下次编译自动优化性能，实现渐进式性能提升
- **结构体标签驱动**：使用 `db` 标签定义表名和列名，支持扩展选项
- **多数据库支持**：原生支持 MySQL 和 PostgreSQL，可扩展更多数据库
- **事务支持**：完整的事务管理，支持嵌套事务（通过 `BeginTx`）
- **连接池优化**：内置合理的连接池默认配置，支持自定义
- **智能工厂函数**：自动检测最佳模式，简化查询构建器创建
- **命令行工具链**：提供 `goorm setup`、`goorm init`、`goorm gen`、`goorm watch`、`goorm build` 等命令

## 安装

```bash
go get goorm
```

## 快速开始

### 1. 定义模型

在您的模型文件中定义结构体，并使用 `db` 标签：

```go
package model

//goorm:table users
type User struct {
	ID       int64  `db:"id,primary,auto"`
	Username string `db:"username"`
	Email    string `db:"email"`
	Age      int    `db:"age"`
}
```

### 2. 选择工作模式

GoORM 提供灵活的工作模式选择：

#### 选项一：使用反射模式（快速开始）
如果您想快速开始，可以直接使用反射模式，无需任何代码生成步骤。反射模式使用缓存优化，性能可满足大多数开发场景。

**在程序入口处（通常是main函数）设置模式：**

```go
package main

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql" // MySQL驱动
	"goorm/pkg/builder"
	"goorm/examples/model"
)

func main() {
	// 在程序开始时设置反射模式
	builder.SetMode(builder.ModeReflect)
	
	// 连接数据库...（省略具体连接代码）
	// var db *sql.DB
	
	// 创建查询构建器（使用反射模式）
	qb := builder.NewWithModel(db, &model.User{})
	
	// 使用构建器进行查询...
}
```

#### 选项二：使用生成代码模式（生产环境推荐）
对于生产环境，推荐使用生成代码模式以获得最佳性能。

**在程序入口处（通常是main函数）设置模式：**

```go
package main

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql" // MySQL驱动
	"goorm/pkg/builder"
	"goorm/examples/model"
)

func main() {
	// 在程序开始时设置生成代码模式（严格模式）
	builder.SetMode(builder.ModeGenerated)
	
	// 连接数据库...（省略具体连接代码）
	// var db *sql.DB
	
	// 创建查询构建器（使用生成代码模式）
	// 如果缺少生成代码，系统会返回错误提示运行 goorm setup
	qb := builder.NewWithModel(db, &model.User{})
	
	// 使用构建器进行查询...
}
```

在生成代码模式下，系统会：
1. 优先使用生成的零反射代码，获得最佳性能
2. 如果结构体变更，自动检测并提示重新生成
3. 提供严格的类型安全检查，避免运行时错误

成功生成代码后，将创建 `user_gen.go` 文件，其中包含 `UserMeta` 类型和 `ScanUser` 等辅助函数。这些生成的代码提供类型安全的操作，性能与手写代码一致。

要启用生成代码模式，首先需要生成模型代码。GoORM 提供以下代码生成方式：

##### 方式一：使用 goorm setup 命令（推荐优先设置）
为了确保开发环境正确配置且结构体变更被自动监控，**推荐优先运行 `goorm setup` 命令**：

```bash
# 一键设置开发环境（推荐优先）
goorm setup
```

这个命令将：
1. 创建配置文件（如果不存在）
2. 启用预生成模式（自动监控结构体变更）
3. 生成现有模型代码
4. 提供完整的工作流指南

设置完成后，系统会自动监控结构体变更，并在开发时自动重新生成代码，确保生成代码与结构体始终保持一致。



##### 方式二：使用命令行工具
```bash
# 生成单个模型文件
goorm gen -input user.go -output user_gen.go

# 生成整个项目的模型代码
goorm gen ./...
```

#### 选项三：使用自动模式（默认）
自动模式会智能选择最佳实现：优先使用生成代码，若未生成则回退到反射+缓存。

```go
// 默认就是自动模式，无需特殊配置
builder.SetMode(builder.ModeAuto) // 可选，因为这是默认值
```

### 3. 连接数据库

以下是一个完整的连接数据库示例，展示如何在main函数中初始化GoORM：

```go
package main

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql" // MySQL驱动
	"goorm/pkg/builder"
	"goorm/examples/model"
)

func main() {
	// 连接数据库
	db, err := sql.Open("mysql", "user:password@tcp(localhost:3306)/database")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// 测试连接
	if err := db.Ping(); err != nil {
		panic(err)
	}

	// 创建查询构建器（使用自动模式，无需特殊设置）
	// 自动模式会智能选择：优先生成代码，若无则使用反射
	qb := builder.NewWithModel(db, &model.User{})
	
	// 使用构建器进行查询...
}
```

### 4. 基本操作示例

#### 查询

```go
// SELECT * FROM users WHERE age > 18 LIMIT 10
rows, err := qb.Select().
	Where("age > ?", 18).
	Limit(10).
	Query(ctx)
defer rows.Close()

// 生成代码模式：使用生成的 ScanUser 函数
for rows.Next() {
	user, err := model.ScanUser(rows) // 仅在生成代码模式下可用
	// 处理 user
}

// 反射模式：使用通用扫描方式
import "goorm/pkg/refcache"
for rows.Next() {
	var user model.User
	err := refcache.Scan(rows, &user)
	// 处理 user
}
```

#### 插入

```go
newUser := model.User{
	Username: "john",
	Email:    "john@example.com",
	Age:      25,
}
result, err := qb.Insert(ctx, newUser)
id, _ := result.LastInsertId()
```

#### 更新

```go
qb.Where("id = ?", 1)
updatedUser := model.User{
	Username: "john_updated",
	Email:    "john_updated@example.com",
	Age:      26,
}
_, err = qb.Update(ctx, updatedUser)
```

#### 删除

```go
qb.Where("id = ?", 1)
_, err = qb.Delete(ctx)
```

### 5. 事务处理

```go
// 开始事务
txBuilder, err := qb.BeginTx(ctx, nil)
if err != nil {
	panic(err)
}
defer txBuilder.Rollback()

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
```

## 高级功能

### 自定义查询条件

```go
// 复杂 WHERE 条件
qb.Where("age > ? AND email LIKE ?", 18, "%@example.com")

// 排序
qb.OrderBy("created_at", false) // DESC

// 分页
qb.Limit(20).Offset(40)
```

### 选择特定列

```go
// SELECT username, email FROM users
qb.Select("username", "email")
```

### 连接池配置

```go
import (
	"database/sql"
	"time"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "user:password@tcp(localhost:3306)/database")
	if err != nil {
		panic(err)
	}
	
	// 配置连接池
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(10 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	
	// 测试连接
	if err := db.Ping(); err != nil {
		panic(err)
	}
}
```

## 双模式架构与预生成

GoORM 采用创新的双模式架构，既保证开发时的便捷性，又提供生产环境的高性能。

### 双模式工作原理

GoORM 提供三种运行模式：

| 模式                         | 描述                                        | 适用场景                     |
| ---------------------------- | ------------------------------------------- | ---------------------------- |
| **自动模式 (Auto)**          | 优先使用生成代码，若未生成则回退到反射+缓存 | 默认模式，适合大多数项目     |
| **反射模式 (Reflect)**       | 强制使用反射+缓存，无需生成代码             | 开发初期、小型项目、快速原型 |
| **生成代码模式 (Generated)** | 强制使用生成代码，若未生成则报错            | 生产环境、性能要求高的场景   |

#### 模式配置

```go
import "goorm/pkg/builder"

// 设置运行模式
builder.SetMode(builder.ModeReflect)    // 强制反射模式
builder.SetMode(builder.ModeGenerated)  // 强制生成代码模式
builder.SetMode(builder.ModeAuto)       // 自动模式（默认）
```

### 自动预生成

GoORM 可以在开发时自动预生成代码，实现用户无感知的优化：

```go
import "goorm/pkg/refcache"

// 启用预生成模式
refcache.SetPregenEnabled(true)

// 或通过环境变量控制
// GOORM_NO_PREGEN=true 禁用预生成
```

**推荐**：运行 `goorm setup` 命令会自动启用预生成模式，无需手动调用上述API。

**预生成工作流程**：
1. 开发时首次使用结构体，触发反射操作
2. 系统在后台自动生成对应的 `_gen.go` 文件
3. 下次编译时自动使用生成代码，提升性能
4. 防抖机制避免频繁生成

### 命令行工具链

GoORM 提供完整的命令行工具链：

```bash
# 一键设置开发环境（推荐新用户）
goorm setup

# 初始化项目配置
goorm init

# 生成所有模型的代码
goorm gen

# 监控文件变化并自动生成
goorm watch

# 构建项目（自动生成代码）
goorm build ./...
```

### PostgreSQL 支持

GoORM 原生支持 PostgreSQL：

```go
import (
	"database/sql"
	_ "github.com/lib/pq" // PostgreSQL驱动
	"goorm/pkg/builder"
	"goorm/pkg/driver"
)

func main() {
	// 连接PostgreSQL
	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=secret dbname=mydb sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// 使用PostgreSQL驱动创建查询构建器
	qb := builder.NewWithModelAndDriver(db, &model.User{}, driver.NewPostgresDriver())
	
	// PostgreSQL特有的占位符风格 ($1, $2, $3) 会自动处理
}
```

## 代码生成器（生成代码模式专用）

在生成代码模式下，代码生成器解析结构体标签并生成以下内容。如果您使用反射模式，则不需要生成这些代码。

- `TableName` 常量
- `UserMeta` 类型（实现 `builder.TableMeta` 接口）
- `ScanUser` 函数（用于从 `*sql.Rows` 扫描数据）
- `Values` 方法（返回结构体字段值的切片）

### 标签选项

- `db:"column_name"`：指定列名
- `db:"column_name,primary"`：主键标识
- `db:"column_name,auto"`：自增标识
- `db:"column_name,omitempty"`：空值忽略（插入/更新时）

### 表名注释

使用 `//goorm:table table_name` 注释指定表名，否则使用结构体名称的小写形式。

## 性能考虑

- **生产环境零反射**：在生成代码模式下，所有数据映射通过类型安全代码完成，无运行时反射开销
- **开发环境反射优化**：在反射模式下，使用反射缓存减少开销，保证开发便捷性
- **预处理语句**：构建器生成的 SQL 使用参数化查询，避免 SQL 注入并允许数据库缓存执行计划
- **连接池优化**：合理的默认配置，可根据负载调整，支持自定义配置

## 限制

- 复杂 JOIN 操作需要手写 SQL（未来版本可能支持）
- 生成代码模式需要额外的编译步骤（可通过预生成自动完成，反射模式无此要求）

## 未来规划

- SQLite 数据库支持
- 关联查询（JOIN）构建器
- 迁移工具
- 更丰富的标签选项（如索引、默认值、外键）
- 查询性能分析工具

## 开发者文档

GoORM 提供了详细的文档来帮助开发者理解和使用本库：

- **[开发者指南](doc/DEVELOPER_GUIDE.md)** - 详细的 API 文档、完整示例和最佳实践
- **[开发者快速参考指南](doc/DEVELOPER_QUICK_REFERENCE.md)** - 快速查阅的代码模板和模式选择指南

这些文档提供了完整的代码示例和使用指导，也适合作为 AI 代码助手的参考文档。

## 贡献

欢迎提交 Issue 和 Pull Request。

## 许可证

MIT