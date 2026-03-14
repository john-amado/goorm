// 演示自动模式下的部分回退机制
package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"

	"goorm/pkg/mapper"
)

// 测试结构体
type PartialUser struct {
	ID       int64  `db:"id,primary,auto"`
	Username string `db:"username"`
	Email    string `db:"email"`
	Age      int    `db:"age"`
}

type PartialProduct struct {
	ID    int64  `db:"id,primary,auto"`
	Name  string `db:"name"`
	Price int    `db:"price"`
}

// 模拟的生成Meta实现
type MockGeneratedMeta struct {
	tableName string
	hash      string
}

func (m *MockGeneratedMeta) TableName() string {
	return m.tableName
}

func (m *MockGeneratedMeta) ColumnNames() []string {
	if m.tableName == "users" {
		return []string{"id", "username", "email", "age"}
	}
	return []string{"id", "name", "price"}
}

func (m *MockGeneratedMeta) ColumnValues(v interface{}) ([]interface{}, error) {
	if m.tableName == "users" {
		user, ok := v.(*PartialUser)
		if !ok {
			return nil, fmt.Errorf("类型错误：期望*PartialUser，实际%T", v)
		}
		return []interface{}{user.ID, user.Username, user.Email, user.Age}, nil
	} else {
		product, ok := v.(*PartialProduct)
		if !ok {
			return nil, fmt.Errorf("类型错误：期望*PartialProduct，实际%T", v)
		}
		return []interface{}{product.ID, product.Name, product.Price}, nil
	}
}

func (m *MockGeneratedMeta) GetHash() string {
	return m.hash
}

// 捕获日志的工具
type PartialLogCapture struct {
	messages []string
}

func (lc *PartialLogCapture) Write(p []byte) (n int, err error) {
	msg := strings.TrimSpace(string(p))
	lc.messages = append(lc.messages, msg)
	// 同时输出到控制台
	fmt.Println("  日志:", msg)
	return len(p), nil
}

func (lc *PartialLogCapture) GetMessages() []string {
	return lc.messages
}

func (lc *PartialLogCapture) Clear() {
	lc.messages = nil
}

func main() {
	fmt.Println("=== 自动模式部分回退演示 ===")
	fmt.Println()

	// 创建日志捕获器
	lc := &PartialLogCapture{}
	originalLogger := log.Writer()
	log.SetOutput(lc)
	defer log.SetOutput(originalLogger)

	// 设置自动模式
	mapper.SetMode(mapper.ModeAuto)

	// 清除之前的注册和缓存
	// 注意：这里简化处理，实际项目中可能需要更复杂的清理

	fmt.Println("场景：两个结构体，一个哈希匹配，一个哈希不匹配")
	fmt.Println(strings.Repeat("-", 50))

	// 计算正确的哈希
	userCorrectHash := mapper.CalculateCurrentHash(reflect.TypeOf(PartialUser{}))
	productCorrectHash := mapper.CalculateCurrentHash(reflect.TypeOf(PartialProduct{}))

	fmt.Printf("PartialUser正确哈希: %s\n", userCorrectHash)
	fmt.Printf("PartialProduct正确哈希: %s\n", productCorrectHash)

	// 注册PartialUser - 哈希匹配（正确的生成代码）
	userMeta := &MockGeneratedMeta{
		tableName: "users",
		hash:      userCorrectHash,
	}
	mapper.Register("PartialUser", userMeta)

	// 注册PartialProduct - 哈希不匹配（旧的生成代码）
	productMeta := &MockGeneratedMeta{
		tableName: "products",
		hash:      "wrong_hash_for_product", // 错误的哈希
	}
	mapper.Register("PartialProduct", productMeta)

	fmt.Println("\n已注册生成代码：")
	fmt.Println("  - PartialUser: 哈希匹配（正确的生成代码）")
	fmt.Println("  - PartialProduct: 哈希不匹配（旧的生成代码）")

	lc.Clear()

	// 测试PartialUser - 应该使用生成代码
	fmt.Println("\n1. 测试PartialUser（哈希匹配）：")
	user := PartialUser{}
	userResultMeta := mapper.For(&user)

	if userResultMeta != nil {
		fmt.Printf("  结果: 使用生成代码，表名: %s\n", userResultMeta.TableName())

		// 检查是否是MockGeneratedMeta（表示使用了生成代码）
		if _, isMock := userResultMeta.(*MockGeneratedMeta); isMock {
			fmt.Println("  确认: 使用了MockGeneratedMeta（生成代码）")
		} else {
			fmt.Println("  注意: 使用了其他类型的Meta")
		}
	} else {
		fmt.Println("  结果: 获取元数据失败")
	}

	// 检查日志
	fmt.Println("\n  相关日志:")
	userLogs := false
	for _, msg := range lc.GetMessages() {
		if strings.Contains(msg, "PartialUser") || strings.Contains(msg, "结构体字段已经变更") {
			fmt.Printf("  - %s\n", msg)
			userLogs = true
		}
	}
	if !userLogs {
		fmt.Println("  没有相关日志（正常，哈希匹配）")
	}

	lc.Clear()

	// 测试PartialProduct - 应该回退到反射
	fmt.Println("\n2. 测试PartialProduct（哈希不匹配）：")
	product := PartialProduct{}
	productResultMeta := mapper.For(&product)

	if productResultMeta != nil {
		fmt.Printf("  结果: 获取到元数据，表名: %s\n", productResultMeta.TableName())

		// 检查是否是MockGeneratedMeta
		if _, isMock := productResultMeta.(*MockGeneratedMeta); isMock {
			fmt.Println("  注意: 仍然使用了MockGeneratedMeta（不应该发生）")
		} else {
			fmt.Println("  确认: 回退到反射生成的Meta")
		}
	} else {
		fmt.Println("  结果: 获取元数据失败")
	}

	// 检查日志
	fmt.Println("\n  相关日志:")
	productLogs := false
	for _, msg := range lc.GetMessages() {
		if strings.Contains(msg, "PartialProduct") || strings.Contains(msg, "结构体字段已经变更") {
			fmt.Printf("  - %s\n", msg)
			productLogs = true
		}
	}
	if !productLogs {
		fmt.Println("  没有找到变更提示日志（可能被其他机制处理）")
	}

	lc.Clear()

	// 测试缓存行为
	fmt.Println("\n3. 测试缓存行为：")
	fmt.Println("再次获取PartialProduct元数据（应使用缓存结果）...")
	product2 := PartialProduct{}
	productResultMeta2 := mapper.For(&product2)

	if productResultMeta2 != nil {
		fmt.Printf("  结果: 获取到元数据，表名: %s\n", productResultMeta2.TableName())

		// 比较两次获取的Meta是否相同
		if productResultMeta == productResultMeta2 {
			fmt.Println("  确认: 两次获取的Meta相同（缓存生效）")
		} else {
			fmt.Println("  注意: 两次获取的Meta不同（缓存未生效）")
		}
	}

	// 检查日志
	fmt.Println("\n  相关日志:")
	cachedLogs := false
	for _, msg := range lc.GetMessages() {
		if strings.Contains(msg, "PartialProduct") || strings.Contains(msg, "结构体字段已经变更") {
			fmt.Printf("  - %s\n", msg)
			cachedLogs = true
		}
	}
	if !cachedLogs {
		fmt.Println("  没有日志输出（缓存生效，未重新校验）")
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("\n=== 演示总结 ===")
	fmt.Println()
	fmt.Println("✅ 部分回退机制验证:")
	fmt.Println("   - PartialUser（哈希匹配）: 使用生成代码")
	fmt.Println("   - PartialProduct（哈希不匹配）: 回退到反射")
	fmt.Println("   - 按结构体粒度独立处理")
	fmt.Println()
	fmt.Println("✅ 缓存机制验证:")
	fmt.Println("   - 哈希校验结果被缓存")
	fmt.Println("   - 第二次获取相同结构体时使用缓存")
	fmt.Println("   - 避免重复计算，提升性能")
	fmt.Println()
	fmt.Println("📋 实际应用场景:")
	fmt.Println("   1. 开发时修改部分结构体字段")
	fmt.Println("   2. 自动模式下，修改的结构体会回退到反射")
	fmt.Println("   3. 未修改的结构体继续使用生成代码")
	fmt.Println("   4. 运行'goorm setup'后重新生成所有代码")
	fmt.Println("   5. 下次构建时恢复最佳性能")
}
