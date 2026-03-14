package concurrent

import (
	"context"
	"fmt"
)

// OptimisticLockHook 乐观锁钩子
// 实现 repository.Hook 接口
type OptimisticLockHook struct {
	manager LockManager
	config  OptimisticLockConfig
}

// NewOptimisticLockHook 创建乐观锁钩子
func NewOptimisticLockHook(manager LockManager, config OptimisticLockConfig) *OptimisticLockHook {
	return &OptimisticLockHook{
		manager: manager,
		config:  config,
	}
}

// BeforeCreate 创建前钩子
func (h *OptimisticLockHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	if !h.config.AutoIncrement {
		return nil
	}
	
	hasVersion, versionField := h.manager.HasVersionField(entity)
	if !hasVersion {
		return nil
	}
	
	// 设置初始版本值
	if err := h.manager.SetVersionValue(entity, versionField.InitialValue); err != nil {
		return fmt.Errorf("设置初始版本值失败: %w", err)
	}
	
	return nil
}

// AfterCreate 创建后钩子
func (h *OptimisticLockHook) AfterCreate(ctx context.Context, entity interface{}) error {
	return nil
}

// BeforeUpdate 更新前钩子
func (h *OptimisticLockHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	if !h.config.CheckOnUpdate {
		return nil
	}
	
	hasVersion, _ := h.manager.HasVersionField(entity)
	if !hasVersion {
		return nil
	}
	
	// 在实际应用中，这里应该获取数据库中的当前版本号
	// 但由于钩子无法访问数据库，版本检查应该在Update操作中执行
	// 这里只做基本的检查
	
	return nil
}

// AfterUpdate 更新后钩子
func (h *OptimisticLockHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	return nil
}

// BeforeDelete 删除前钩子
func (h *OptimisticLockHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	if !h.config.CheckOnDelete {
		return nil
	}
	
	hasVersion, _ := h.manager.HasVersionField(entity)
	if !hasVersion {
		return nil
	}
	
	// 在实际应用中，这里应该检查版本号
	// 但由于钩子无法访问数据库，版本检查应该在Delete操作中执行
	
	return nil
}

// AfterDelete 删除后钩子
func (h *OptimisticLockHook) AfterDelete(ctx context.Context, entity interface{}) error {
	return nil
}

// AfterFind 查询后钩子
func (h *OptimisticLockHook) AfterFind(ctx context.Context, entity interface{}) error {
	return nil
}

// OptimisticLockHookFactory 乐观锁钩子工厂
type OptimisticLockHookFactory struct {
	manager LockManager
}

// NewOptimisticLockHookFactory 创建乐观锁钩子工厂
func NewOptimisticLockHookFactory(manager LockManager) *OptimisticLockHookFactory {
	return &OptimisticLockHookFactory{
		manager: manager,
	}
}

// CreateHook 创建乐观锁钩子
func (f *OptimisticLockHookFactory) CreateHook(config OptimisticLockConfig) *OptimisticLockHook {
	return NewOptimisticLockHook(f.manager, config)
}

// DefaultOptimisticLockHook 默认乐观锁钩子
var DefaultOptimisticLockHook = NewOptimisticLockHook(
	NewConcurrentManager().OptimisticLock(),
	DefaultConcurrentConfig().OptimisticLock,
)

// Helper functions for Repository integration

// WithOptimisticLock 为Repository添加乐观锁支持
// 这个函数返回一个钩子，可以添加到Repository的钩子列表中
func WithOptimisticLock() *OptimisticLockHook {
	return DefaultOptimisticLockHook
}

// WithOptimisticLockConfig 使用配置为Repository添加乐观锁支持
func WithOptimisticLockConfig(config OptimisticLockConfig) *OptimisticLockHook {
	return NewOptimisticLockHook(
		NewConcurrentManager().OptimisticLock(),
		config,
	)
}

// CheckVersionBeforeUpdate 更新前检查版本（用于Repository的Update方法）
func CheckVersionBeforeUpdate(manager LockManager, entity interface{}, expectedVersion interface{}) error {
	return manager.ApplyOptimisticLock(context.Background(), entity, expectedVersion)
}

// IncrementVersionAfterUpdate 更新后递增版本（用于Repository的Update方法）
func IncrementVersionAfterUpdate(manager LockManager, entity interface{}, currentVersion interface{}) (interface{}, error) {
	return manager.CheckAndIncrementVersion(context.Background(), entity, currentVersion)
}