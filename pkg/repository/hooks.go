package repository

import (
	"context"
	"time"
)

// TimestampHook 时间戳钩子，自动设置创建时间和更新时间
type TimestampHook struct{}

func (h TimestampHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	// 尝试设置created_at字段
	if settable, ok := entity.(interface{ SetCreatedAt(time.Time) }); ok {
		settable.SetCreatedAt(time.Now())
	}
	
	// 尝试设置updated_at字段
	if settable, ok := entity.(interface{ SetUpdatedAt(time.Time) }); ok {
		settable.SetUpdatedAt(time.Now())
	}
	
	return nil
}

func (h TimestampHook) AfterCreate(ctx context.Context, entity interface{}) error {
	// 创建后无需操作
	return nil
}

func (h TimestampHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	// 尝试设置updated_at字段
	if settable, ok := entity.(interface{ SetUpdatedAt(time.Time) }); ok {
		settable.SetUpdatedAt(time.Now())
	}
	
	return nil
}

func (h TimestampHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	// 更新后无需操作
	return nil
}

func (h TimestampHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	// 删除前无需操作
	return nil
}

func (h TimestampHook) AfterDelete(ctx context.Context, entity interface{}) error {
	// 删除后无需操作
	return nil
}

func (h TimestampHook) AfterFind(ctx context.Context, entity interface{}) error {
	// 查询后无需操作
	return nil
}

// ValidationHook 验证钩子，在保存前验证实体
type ValidationHook struct {
	validator func(interface{}) error
}

// NewValidationHook 创建验证钩子
func NewValidationHook(validator func(interface{}) error) *ValidationHook {
	return &ValidationHook{validator: validator}
}

func (h ValidationHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	if h.validator != nil {
		return h.validator(entity)
	}
	return nil
}

func (h ValidationHook) AfterCreate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h ValidationHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	if h.validator != nil {
		return h.validator(entity)
	}
	return nil
}

func (h ValidationHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h ValidationHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h ValidationHook) AfterDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h ValidationHook) AfterFind(ctx context.Context, entity interface{}) error {
	return nil
}

// LoggingHook 日志钩子，记录操作日志
type LoggingHook struct {
	logger func(string, ...interface{})
}

// NewLoggingHook 创建日志钩子
func NewLoggingHook(logger func(string, ...interface{})) *LoggingHook {
	return &LoggingHook{logger: logger}
}

func (h LoggingHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("BeforeCreate: %+v", entity)
	}
	return nil
}

func (h LoggingHook) AfterCreate(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("AfterCreate: %+v", entity)
	}
	return nil
}

func (h LoggingHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("BeforeUpdate: %+v", entity)
	}
	return nil
}

func (h LoggingHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("AfterUpdate: %+v", entity)
	}
	return nil
}

func (h LoggingHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("BeforeDelete: %+v", entity)
	}
	return nil
}

func (h LoggingHook) AfterDelete(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("AfterDelete: %+v", entity)
	}
	return nil
}

func (h LoggingHook) AfterFind(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("AfterFind: %+v", entity)
	}
	return nil
}

// ChainHook 链式钩子，组合多个钩子
type ChainHook struct {
	hooks []Hook
}

// NewChainHook 创建链式钩子
func NewChainHook(hooks ...Hook) *ChainHook {
	return &ChainHook{hooks: hooks}
}

func (h ChainHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.BeforeCreate(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h ChainHook) AfterCreate(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.AfterCreate(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h ChainHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.BeforeUpdate(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h ChainHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.AfterUpdate(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h ChainHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.BeforeDelete(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h ChainHook) AfterDelete(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.AfterDelete(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h ChainHook) AfterFind(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.AfterFind(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

// NoopHook 空操作钩子，什么也不做（用于测试）
type NoopHook struct{}

func (h NoopHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h NoopHook) AfterCreate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h NoopHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h NoopHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h NoopHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h NoopHook) AfterDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h NoopHook) AfterFind(ctx context.Context, entity interface{}) error {
	return nil
}