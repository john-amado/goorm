package concurrent

import (
	"context"
	"database/sql"
	"time"
)

// RepositoryRetryWrapper Repository重试包装器
type RepositoryRetryWrapper struct {
	retryManager RetryManager
	config       RetryConfig
}

// NewRepositoryRetryWrapper 创建Repository重试包装器
func NewRepositoryRetryWrapper(retryManager RetryManager, config RetryConfig) *RepositoryRetryWrapper {
	return &RepositoryRetryWrapper{
		retryManager: retryManager,
		config:       config,
	}
}

// WrapUpdate 包装Update操作，支持重试
func (w *RepositoryRetryWrapper) WrapUpdate(updateFunc func(context.Context, interface{}) error) func(context.Context, interface{}) error {
	return func(ctx context.Context, entity interface{}) error {
		return w.retryManager.ExecuteWithRetry(ctx, func() error {
			return updateFunc(ctx, entity)
		}, w.config)
	}
}

// WrapDelete 包装Delete操作，支持重试
func (w *RepositoryRetryWrapper) WrapDelete(deleteFunc func(context.Context, interface{}) error) func(context.Context, interface{}) error {
	return func(ctx context.Context, entity interface{}) error {
		return w.retryManager.ExecuteWithRetry(ctx, func() error {
			return deleteFunc(ctx, entity)
		}, w.config)
	}
}

// WrapTransaction 包装事务操作，支持重试
func (w *RepositoryRetryWrapper) WrapTransaction(txFunc func(context.Context, *sql.Tx) error) func(context.Context, *sql.Tx) error {
	return func(ctx context.Context, tx *sql.Tx) error {
		return w.retryManager.ExecuteTxWithRetry(ctx, tx, func() error {
			return txFunc(ctx, tx)
		}, w.config)
	}
}

// WrapRepositoryOperation 包装Repository操作，支持重试
func (w *RepositoryRetryWrapper) WrapRepositoryOperation(operation func() error) func() error {
	return func() error {
		return w.retryManager.ExecuteWithRetry(context.Background(), operation, w.config)
	}
}

// DefaultRepositoryRetryWrapper 默认Repository重试包装器
var DefaultRepositoryRetryWrapper = NewRepositoryRetryWrapper(
	NewConcurrentManager().Retry(),
	DefaultConcurrentConfig().Retry,
)

// WithRetry 使用默认重试配置包装Update操作
func WithRetry(updateFunc func(context.Context, interface{}) error) func(context.Context, interface{}) error {
	return DefaultRepositoryRetryWrapper.WrapUpdate(updateFunc)
}

// WithRetryConfig 使用自定义重试配置包装Update操作
func WithRetryConfig(config RetryConfig, updateFunc func(context.Context, interface{}) error) func(context.Context, interface{}) error {
	wrapper := NewRepositoryRetryWrapper(
		NewConcurrentManager().Retry(),
		config,
	)
	return wrapper.WrapUpdate(updateFunc)
}

// Helper functions for integration

// ShouldRetryOnOptimisticLock 检查乐观锁错误并决定是否重试
func ShouldRetryOnOptimisticLock(err error, config RetryConfig) bool {
	if err == nil {
		return false
	}
	
	if !config.RetryOnOptimisticLock {
		return false
	}
	
	return IsOptimisticLockError(err)
}

// ExecuteWithOptimisticLockRetry 在乐观锁冲突时重试执行操作
func ExecuteWithOptimisticLockRetry(ctx context.Context, fn func() error, maxAttempts int) error {
	config := RetryConfig{
		MaxAttempts:            maxAttempts,
		InitialDelay:           100 * time.Millisecond,
		MaxDelay:               2 * time.Second,
		Multiplier:             2.0,
		RetryOnOptimisticLock:  true,
		RetryOnDeadlock:        false,
	}
	
	manager := NewConcurrentManager().Retry()
	return manager.ExecuteWithRetry(ctx, fn, config)
}