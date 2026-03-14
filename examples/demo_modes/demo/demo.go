// 演示GoORM不同模式下的输出行为
package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"

	"goorm/pkg/mapper"
)

// 测试结构体
type DemoUser struct {
	ID       int64  `db:"id,primary,auto"`
	Username string `db:"username"`
	Email    string `db:"email"`
	Age      int    `db:"age"`
}

type DemoProduct struct {
	ID    int64  `db:"id,primary,auto"`
	Name  string `db:"name"`
	Price int    `db:"price"`
}

// 捕获日志的工具
type LogCapture struct {
	messages []string
}

func (lc *LogCapture) Write(p []byte) (n int, err error) {
	msg := strings.TrimSpace(string(p))
	lc.messages = append(lc.messages, msg)
	// 同时输出到控制台
	fmt.Println("  日志输出:", msg)
	return len(p), nil
}

func (lc *LogCapture) GetMessages() []string {
	return lc.messages
}

func (lc *LogCapture) Clear() {
	lc.messages = nil
}

func main() {
	fmt.Println("=== GoORM 模式输出演示 ===")
	fmt.Println()

	// 创建日志捕获器
	lc := &LogCapture{}
	originalLogger := log.Writer()
	log.SetOutput(lc)
	defer log.SetOutput(originalLogger)

	// 演示1: 严格模式没有生成代码
	fmt.Println("1. 严格模式(ModeGenerated)没有生成代码")
	fmt.Println(strings.Repeat("-", 50))

	// 设置严格模式
	mapper.SetMode(mapper.ModeGenerated)

	// 清除所有已注册的生成代码（通过重新初始化）
	// 在实际场景中，这模拟了从未运行过goorm setup的情况

	fmt.Println("尝试获取DemoUser的元数据...")
	user := DemoUser{}
	meta := mapper.For(&user)

	if meta == nil {
		fmt.Println("  结果: 返回nil元数据")
	} else {
		// 检查是否是errorMeta
		tableName := meta.TableName()
		fmt.Printf("  结果: 返回元数据，表名: %s\n", tableName)

		// 尝试获取列名
		columnNames := meta.ColumnNames()
		fmt.Printf("  列名: %v\n", columnNames)

		// 尝试调用ColumnValues查看错误
		values, err := meta.ColumnValues(&user)
		if err != nil {
			fmt.Printf("  ColumnValues错误: %v\n", err)
		} else {
			fmt.Printf("  ColumnValues结果: %v\n", values)
		}
	}

	// 检查日志输出
	fmt.Println("\n  捕获的日志:")
	if len(lc.GetMessages()) == 0 {
		fmt.Println("  没有日志输出")
	} else {
		for _, msg := range lc.GetMessages() {
			fmt.Printf("  - %s\n", msg)
		}
	}

	lc.Clear()
	fmt.Println("\n" + strings.Repeat("=", 60) + "\n")

	// 演示2: 自动模式行为
	fmt.Println("2. 自动模式(ModeAuto)行为")
	fmt.Println(strings.Repeat("-", 50))

	// 设置自动模式
	mapper.SetMode(mapper.ModeAuto)

	fmt.Println("场景: 没有生成代码的情况下")
	fmt.Println("预期: 自动回退到反射模式")

	user2 := DemoUser{}
	fmt.Println("\n尝试获取DemoUser元数据...")
	userMeta := mapper.For(&user2)
	if userMeta != nil {
		fmt.Printf("  结果: 成功获取元数据，表名: %s\n", userMeta.TableName())
		columnNames := userMeta.ColumnNames()
		fmt.Printf("  列名: %v\n", columnNames)
	} else {
		fmt.Println("  结果: 获取元数据失败")
	}

	// 检查日志
	fmt.Println("\n  日志输出:")
	if len(lc.GetMessages()) == 0 {
		fmt.Println("  没有日志输出")
	} else {
		for _, msg := range lc.GetMessages() {
			fmt.Printf("  - %s\n", msg)
		}
	}

	lc.Clear()
	fmt.Println("\n" + strings.Repeat("=", 60) + "\n")

	// 演示3: 哈希校验机制
	fmt.Println("3. 哈希校验机制演示")
	fmt.Println(strings.Repeat("-", 50))

	// 计算相同结构体的哈希
	hash1 := mapper.CalculateCurrentHash(reflect.TypeOf(DemoUser{}))
	hash2 := mapper.CalculateCurrentHash(reflect.TypeOf(DemoUser{}))

	fmt.Printf("相同结构体第一次哈希: %s\n", hash1)
	fmt.Printf("相同结构体第二次哈希: %s\n", hash2)
	fmt.Printf("哈希是否一致: %v\n", hash1 == hash2)

	// 修改后的结构体
	type DemoUserModified struct {
		ID       int64  `db:"id,primary,auto"`
		Username string `db:"username"`
		Email    string `db:"email"`
		Age      int    `db:"age"`
		Address  string `db:"address"` // 新增字段
	}

	hash3 := mapper.CalculateCurrentHash(reflect.TypeOf(DemoUserModified{}))
	fmt.Printf("\n修改后结构体哈希: %s\n", hash3)
	fmt.Printf("与原始哈希是否相同: %v\n", hash1 == hash3)

	// 另一个不同的结构体
	hash4 := mapper.CalculateCurrentHash(reflect.TypeOf(DemoProduct{}))
	fmt.Printf("\n不同结构体(DemoProduct)哈希: %s\n", hash4)
	fmt.Printf("与DemoUser哈希是否相同: %v\n", hash1 == hash4)

	fmt.Println("\n" + strings.Repeat("=", 60) + "\n")

	// 演示4: 反射模式
	fmt.Println("4. 反射模式(ModeReflect)演示")
	fmt.Println(strings.Repeat("-", 50))

	// 设置反射模式
	mapper.SetMode(mapper.ModeReflect)

	fmt.Println("尝试获取DemoUser元数据...")
	user3 := DemoUser{}
	userMeta3 := mapper.For(&user3)

	if userMeta3 != nil {
		fmt.Printf("  结果: 成功获取元数据，表名: %s\n", userMeta3.TableName())
		columnNames := userMeta3.ColumnNames()
		fmt.Printf("  列名: %v\n", columnNames)

		// 测试ColumnValues
		testUser := DemoUser{
			ID:       1,
			Username: "test",
			Email:    "test@example.com",
			Age:      25,
		}
		values, err := userMeta3.ColumnValues(&testUser)
		if err != nil {
			fmt.Printf("  ColumnValues错误: %v\n", err)
		} else {
			fmt.Printf("  ColumnValues结果: %v\n", values)
		}
	} else {
		fmt.Println("  结果: 获取元数据失败")
	}

	fmt.Println("\n" + strings.Repeat("=", 60) + "\n")

	// 总结
	fmt.Println("=== 演示总结 ===")
	fmt.Println()
	fmt.Println("1. 严格模式(ModeGenerated):")
	fmt.Println("   - 缺少生成代码时返回errorMeta")
	fmt.Println("   - 输出明确的错误日志")
	fmt.Println("   - 提示运行'goorm setup'命令")
	fmt.Println()
	fmt.Println("2. 自动模式(ModeAuto):")
	fmt.Println("   - 尝试使用生成代码")
	fmt.Println("   - 如果不可用，回退到反射")
	fmt.Println("   - 按结构体粒度进行哈希校验")
	fmt.Println()
	fmt.Println("3. 哈希校验机制:")
	fmt.Println("   - 相同结构体哈希一致")
	fmt.Println("   - 不同结构体哈希不同")
	fmt.Println("   - 结构体变更后哈希变化")
	fmt.Println()
	fmt.Println("4. 反射模式(ModeReflect):")
	fmt.Println("   - 强制使用反射生成元数据")
	fmt.Println("   - 开发时快速集成，无需生成代码")
	fmt.Println()
	fmt.Println("5. 缓存机制:")
	fmt.Println("   - 哈希校验结果缓存")
	fmt.Println("   - 避免重复计算")
	fmt.Println("   - 提升性能")
}
