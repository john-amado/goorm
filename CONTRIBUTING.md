# GoORM 贡献指南

感谢您对 GoORM 项目的关注！我们欢迎各种形式的贡献，包括但不限于：
- 报告 Bug
- 提出新功能建议
- 改进文档
- 提交代码修复或新功能
- 优化性能

## 开发环境设置

### 1. Fork 和克隆仓库

```bash
# 1. Fork 仓库到您的 GitHub 账户
# 2. 克隆您的 Fork
git clone https://github.com/your-username/goorm.git
cd goorm

# 3. 添加上游仓库
git remote add upstream https://github.com/goorm/goorm.git
```

### 2. 安装依赖

```bash
# 确保您已安装 Go 1.21 或更高版本
go version

# 下载依赖
go mod download
```

### 3. 构建和测试

```bash
# 构建所有二进制文件
go build ./cmd/...

# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./pkg/mapper -v
```

### 4. 设置开发环境

```bash
# 使用 GoORM 的自带工具设置开发环境
./goorm setup
```

## 贡献流程

### 1. 创建分支

```bash
# 从 main 分支创建功能分支
git checkout main
git pull upstream main
git checkout -b feature/your-feature-name
```

分支命名规范：
- `feature/` - 新功能
- `bugfix/` - Bug 修复
- `docs/` - 文档改进
- `refactor/` - 重构

### 2. 进行修改

在修改代码时，请遵循以下准则：

#### 代码风格
- 遵循 Go 官方代码风格
- 使用 `gofmt` 格式化代码
- 遵循项目现有的命名约定

#### 测试要求
- 新增功能必须包含测试
- Bug 修复必须包含回归测试
- 保持或提高测试覆盖率

#### 文档更新
- 更新相关文档（README、代码注释等）
- 如果添加新功能，请在 examples/ 中添加示例

### 3. 提交代码

```bash
# 添加更改
git add .

# 提交（使用有意义的提交信息）
git commit -m "feat(mapper): add hash verification for generated code"

# 推送到您的 Fork
git push origin feature/your-feature-name
```

提交信息格式：
```
<type>(<scope>): <subject>

<body>

<footer>
```

类型（type）：
- `feat`: 新功能
- `fix`: Bug 修复
- `docs`: 文档更新
- `style`: 代码格式
- `refactor`: 重构
- `test`: 测试相关
- `chore`: 构建/工具相关

### 4. 创建 Pull Request

1. 访问您的 GitHub Fork
2. 点击 "New Pull Request"
3. 选择正确的分支
4. 填写 PR 描述模板：
   - **问题描述**：解决了什么问题
   - **解决方案**：如何解决的
   - **测试**：如何测试的
   - **影响**：对现有功能的影响

## 代码审查

所有提交的代码都会经过审查。审查者会关注：

1. **代码质量**
   - 是否符合 Go 最佳实践
   - 是否有潜在的性能问题
   - 错误处理是否恰当

2. **测试覆盖**
   - 新代码是否有足够的测试
   - 测试是否覆盖边界情况

3. **文档完整**
   - 公共 API 是否有文档
   - 是否有使用示例

4. **向后兼容**
   - 是否破坏现有 API
   - 是否有迁移路径

## 项目结构

了解项目结构有助于更好的贡献：

```
goorm/
├── cmd/              # 命令行工具
│   ├── generator/    # 代码生成器
│   └── goorm/        # 主命令行工具
├── pkg/              # 核心库代码
│   ├── mapper/       # 双模式元数据管理
│   ├── builder/      # 查询构建器
│   ├── driver/       # 数据库驱动
│   └── ...           # 其他包
├── examples/         # 示例代码
└── doc/             # 项目文档
```

## 双模式架构

GoORM 的核心是双模式架构：

1. **反射模式**：开发时使用，自动缓存元数据
2. **生成代码模式**：生产时使用，零反射最佳性能
3. **自动模式**：智能切换，优先使用生成代码

贡献时请确保理解这一架构，并在相关包中保持一致性。

## 测试指南

### 运行测试
```bash
# 运行所有测试
go test ./...

# 运行测试并生成覆盖率报告
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# 运行基准测试
go test ./... -bench=.
```

### 添加新测试
- 测试文件命名：`*_test.go`
- 测试函数命名：`TestXxx`
- 基准测试函数命名：`BenchmarkXxx`

### 测试数据
- 使用 `testdata/` 目录存放测试数据
- 使用 `examples/model/` 中的示例结构体进行测试

## 文档贡献

### 代码注释
- 所有导出的函数、类型、变量都需要文档
- 使用 GoDoc 风格注释
- 包级文档放在 `doc.go` 文件中

### 用户文档
- README.md - 主要文档
- examples/ - 代码示例
- doc/ - 详细设计文档

### API 文档
运行 `go doc` 生成 API 文档：
```bash
# 查看包文档
go doc ./pkg/mapper

# 查看特定类型
go doc ./pkg/mapper.TableMeta
```

## 常见问题

### Q: 如何添加新的数据库驱动？
A: 在 `pkg/driver/` 目录下创建新的驱动实现，参考现有的 `mysql.go` 和 `postgres.go`。

### Q: 如何扩展代码生成器？
A: 修改 `pkg/generator/generator.go` 和 `cmd/generator/main.go`。

### Q: 如何调试双模式切换？
A: 使用 `examples/demo_modes/` 中的演示程序。

## 获取帮助

- 查看现有 Issue 和 PR
- 阅读项目文档
- 在 Issue 中提问

感谢您的贡献！您的每一份努力都将帮助 GoORM 变得更好。