package main

import (
	"fmt"
	"goorm/examples/model"
	"goorm/pkg/mapper"
	"goorm/pkg/refcache"
)

func main() {
	fmt.Println("=== 测试哈希校验和按结构体回退机制 ===")

	// 启用预生成模式
	fmt.Println("1. 启用预生成模式...")
	refcache.SetPregenEnabled(true)

	// 设置运行模式为自动
	fmt.Println("2. 设置运行模式为 ModeAuto...")
	mapper.SetMode(mapper.ModeAuto)

	// 测试Product结构体
	fmt.Println("\n3. 测试Product结构体（已修改字段，生成代码过时）...")
	product := model.Product{
		ID:          1,
		Name:        "Test Product",
		Price:       99.99,
		Stock:       10,
		Description: "New description field",
	}

	// 获取元数据
	meta := mapper.For(product)

	// 检查是否使用生成代码
	if productMeta, ok := meta.(model.ProductMeta); ok {
		fmt.Printf("   ✅ Product使用生成代码，哈希: %s\n", productMeta.GetHash())
	} else {
		fmt.Println("   ⚠️  Product回退到反射模式（哈希校验失败）")
	}

	// 测试User结构体（未修改）
	fmt.Println("\n4. 测试User结构体（未修改字段）...")
	user := model.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
		Age:      25,
	}

	userMeta := mapper.For(user)
	if _, ok := userMeta.(model.UserMeta); ok {
		fmt.Println("   ✅ User使用生成代码")
	} else {
		fmt.Println("   ⚠️  User回退到反射模式")
	}

	// 检查生成代码可用性
	fmt.Println("\n5. 检查生成代码可用性...")
	fmt.Printf("   Product生成代码可用: %v\n", mapper.IsGeneratedAvailable(product))
	fmt.Printf("   User生成代码可用: %v\n", mapper.IsGeneratedAvailable(user))

	fmt.Println("\n=== 测试完成 ===")
}
