// Package builder 为 GoORM 提供流畅的类型安全查询构建器。
//
// builder 包实现了可链式调用的查询构建器，无需手动拼接 SQL 字符串。
// 它与 mapper 包集成，支持反射和生成代码两种模式。
//
// 主要特性：
//   - 流畅的链式 API，用于构建复杂查询
//   - 支持 SELECT、INSERT、UPDATE、DELETE 操作
//   - 类型安全的参数绑定
//   - 支持 JOIN、WHERE 条件、ORDER BY、LIMIT 等
//   - 与 GoORM 双模式架构集成
//   - 支持多种数据库方言（MySQL、PostgreSQL）
//
// 基本使用方法：
//
//	// 为 User 模型创建查询构建器
//	qb := builder.New(db, &User{})
//
//	// 构建 SELECT 查询
//	rows, err := qb.Select().
//		Where("age > ?", 18).
//		OrderBy("created_at DESC").
//		Limit(10).
//		Query(ctx)
//
//	// 构建 INSERT 查询
//	result, err := qb.Insert(ctx, User{Name: "John", Age: 25})
//
//	// 构建 UPDATE 查询
//	_, err = qb.Where("id = ?", 1).
//		Update(ctx, User{Name: "John Updated"})
//
//	// 构建 DELETE 查询
//	_, err = qb.Where("id = ?", 1).Delete(ctx)
//
// 构建器会自动适配 mapper 包中设置的当前模式（反射或生成代码），
// 在生产环境中提供最佳性能，同时保持开发便利性。
//
// 更多高级用法，请参阅各个方法的文档。
package builder