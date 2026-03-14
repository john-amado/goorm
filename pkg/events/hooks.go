package events

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"time"
)

// Hook 钩子接口
// 这个接口与repository.Hook兼容，但为了减少依赖，我们定义自己的版本
type Hook interface {
	// BeforeCreate 创建前钩子
	BeforeCreate(ctx context.Context, entity interface{}) error
	
	// AfterCreate 创建后钩子
	AfterCreate(ctx context.Context, entity interface{}) error
	
	// BeforeUpdate 更新前钩子
	BeforeUpdate(ctx context.Context, entity interface{}) error
	
	// AfterUpdate 更新后钩子
	AfterUpdate(ctx context.Context, entity interface{}) error
	
	// BeforeDelete 删除前钩子
	BeforeDelete(ctx context.Context, entity interface{}) error
	
	// AfterDelete 删除后钩子
	AfterDelete(ctx context.Context, entity interface{}) error
	
	// AfterFind 查询后钩子
	AfterFind(ctx context.Context, entity interface{}) error
}

// HookAdapter 钩子适配器，将Hook转换为EventListener
type HookAdapter struct {
	hook     Hook
	entityType string
	priority int
}

// NewHookAdapter 创建钩子适配器
func NewHookAdapter(hook Hook, entityType string, priority int) *HookAdapter {
	return &HookAdapter{
		hook:       hook,
		entityType: entityType,
		priority:   priority,
	}
}

// Handle 处理事件
func (a *HookAdapter) Handle(event Event) error {
	entityEvent, ok := event.(*EntityEvent)
	if !ok {
		// 非实体事件，钩子不处理
		return nil
	}
	
	// 检查实体类型是否匹配
	if a.entityType != "" && a.entityType != entityEvent.EntityType {
		return nil
	}
	
	switch event.Type() {
	case BeforeCreate:
		return a.hook.BeforeCreate(event.Context(), entityEvent.Entity)
	case AfterCreate:
		return a.hook.AfterCreate(event.Context(), entityEvent.Entity)
	case BeforeUpdate:
		return a.hook.BeforeUpdate(event.Context(), entityEvent.Entity)
	case AfterUpdate:
		return a.hook.AfterUpdate(event.Context(), entityEvent.Entity)
	case BeforeDelete:
		return a.hook.BeforeDelete(event.Context(), entityEvent.Entity)
	case AfterDelete:
		return a.hook.AfterDelete(event.Context(), entityEvent.Entity)
	case AfterFind:
		return a.hook.AfterFind(event.Context(), entityEvent.Entity)
	default:
		return nil
	}
}

// Supports 检查是否支持该事件类型
func (a *HookAdapter) Supports(eventType EventType) bool {
	// 只支持实体生命周期事件
	switch eventType {
	case BeforeCreate, AfterCreate, BeforeUpdate, AfterUpdate, BeforeDelete, AfterDelete, AfterFind:
		return true
	default:
		return false
	}
}

// Priority 返回优先级
func (a *HookAdapter) Priority() int {
	return a.priority
}

// HookRegistry 钩子注册表
type HookRegistry interface {
	// RegisterHook 注册钩子
	RegisterHook(entityType string, hook Hook, priority int)
	
	// UnregisterHook 取消注册钩子
	UnregisterHook(entityType string, hook Hook)
	
	// GetHooks 获取指定实体类型的钩子
	GetHooks(entityType string) []Hook
	
	// GetHookAdapters 获取钩子适配器
	GetHookAdapters() []EventListener
	
	// Clear 清空所有钩子
	Clear()
}

// DefaultHookRegistry 默认钩子注册表
type DefaultHookRegistry struct {
	hooks map[string][]Hook
	mutex sync.RWMutex
}

// NewHookRegistry 创建钩子注册表
func NewHookRegistry() *DefaultHookRegistry {
	return &DefaultHookRegistry{
		hooks: make(map[string][]Hook),
		mutex: sync.RWMutex{},
	}
}

// RegisterHook 注册钩子
func (r *DefaultHookRegistry) RegisterHook(entityType string, hook Hook, priority int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	// 创建适配器并注册到全局事件管理器
	adapter := NewHookAdapter(hook, entityType, priority)
	RegisterListener(adapter)
	
	// 保存钩子引用（用于后续取消注册）
	r.hooks[entityType] = append(r.hooks[entityType], hook)
}

// UnregisterHook 取消注册钩子
func (r *DefaultHookRegistry) UnregisterHook(entityType string, hook Hook) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	hooks, exists := r.hooks[entityType]
	if !exists {
		return
	}
	
	newHooks := make([]Hook, 0, len(hooks))
	for _, h := range hooks {
		if h != hook {
			newHooks = append(newHooks, h)
		}
	}
	r.hooks[entityType] = newHooks
	
	// 从事件管理器中移除适配器
	// 这里简化处理，实际需要更复杂的逻辑来找到对应的适配器
	// 为了简化，我们不清除事件管理器中的适配器
}

// GetHooks 获取指定实体类型的钩子
func (r *DefaultHookRegistry) GetHooks(entityType string) []Hook {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	
	return r.hooks[entityType]
}

// GetHookAdapters 获取钩子适配器
func (r *DefaultHookRegistry) GetHookAdapters() []EventListener {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	
	var adapters []EventListener
	for entityType, hooks := range r.hooks {
		for _, hook := range hooks {
			// 默认优先级为0
			adapters = append(adapters, NewHookAdapter(hook, entityType, 0))
		}
	}
	
	return adapters
}

// Clear 清空所有钩子
func (r *DefaultHookRegistry) Clear() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	
	r.hooks = make(map[string][]Hook)
}

// GlobalHookRegistry 全局钩子注册表实例
var (
	globalHookRegistry HookRegistry
	registryOnce       sync.Once
)

// GetGlobalHookRegistry 获取全局钩子注册表
func GetGlobalHookRegistry() HookRegistry {
	registryOnce.Do(func() {
		globalHookRegistry = NewHookRegistry()
	})
	return globalHookRegistry
}

// RegisterGlobalHook 全局注册钩子
func RegisterGlobalHook(entityType string, hook Hook, priority int) {
	GetGlobalHookRegistry().RegisterHook(entityType, hook, priority)
}

// HookFactory 钩子工厂接口
type HookFactory interface {
	// CreateTimestampHook 创建时间戳钩子
	CreateTimestampHook() Hook
	
	// CreateValidationHook 创建验证钩子
	CreateValidationHook(validator func(interface{}) error) Hook
	
	// CreateLoggingHook 创建日志钩子
	CreateLoggingHook(logger func(string, ...interface{})) Hook
	
	// CreateAuditHook 创建审计钩子
	CreateAuditHook(auditor func(string, interface{}, string)) Hook
	
	// CreateChainHook 创建链式钩子
	CreateChainHook(hooks ...Hook) Hook
}

// DefaultHookFactory 默认钩子工厂
type DefaultHookFactory struct{}

// NewHookFactory 创建钩子工厂
func NewHookFactory() *DefaultHookFactory {
	return &DefaultHookFactory{}
}

// CreateTimestampHook 创建时间戳钩子
func (f *DefaultHookFactory) CreateTimestampHook() Hook {
	return &timestampHook{}
}

// CreateValidationHook 创建验证钩子
func (f *DefaultHookFactory) CreateValidationHook(validator func(interface{}) error) Hook {
	return &validationHook{validator: validator}
}

// CreateLoggingHook 创建日志钩子
func (f *DefaultHookFactory) CreateLoggingHook(logger func(string, ...interface{})) Hook {
	return &loggingHook{logger: logger}
}

// CreateAuditHook 创建审计钩子
func (f *DefaultHookFactory) CreateAuditHook(auditor func(string, interface{}, string)) Hook {
	return &auditHook{auditor: auditor}
}

// CreateChainHook 创建链式钩子
func (f *DefaultHookFactory) CreateChainHook(hooks ...Hook) Hook {
	return &chainHook{hooks: hooks}
}

// 内置钩子实现

// timestampHook 时间戳钩子
type timestampHook struct{}

func (h *timestampHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	// 使用反射设置时间戳字段
	return setTimestampFields(entity, "CreatedAt", "UpdatedAt")
}

func (h *timestampHook) AfterCreate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *timestampHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	// 只更新UpdatedAt字段
	return setTimestampFields(entity, "UpdatedAt")
}

func (h *timestampHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *timestampHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *timestampHook) AfterDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *timestampHook) AfterFind(ctx context.Context, entity interface{}) error {
	return nil
}

// validationHook 验证钩子
type validationHook struct {
	validator func(interface{}) error
}

func (h *validationHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	if h.validator != nil {
		return h.validator(entity)
	}
	return nil
}

func (h *validationHook) AfterCreate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *validationHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	if h.validator != nil {
		return h.validator(entity)
	}
	return nil
}

func (h *validationHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *validationHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *validationHook) AfterDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *validationHook) AfterFind(ctx context.Context, entity interface{}) error {
	return nil
}

// loggingHook 日志钩子
type loggingHook struct {
	logger func(string, ...interface{})
}

func (h *loggingHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("BeforeCreate: %+v", entity)
	}
	return nil
}

func (h *loggingHook) AfterCreate(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("AfterCreate: %+v", entity)
	}
	return nil
}

func (h *loggingHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("BeforeUpdate: %+v", entity)
	}
	return nil
}

func (h *loggingHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("AfterUpdate: %+v", entity)
	}
	return nil
}

func (h *loggingHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("BeforeDelete: %+v", entity)
	}
	return nil
}

func (h *loggingHook) AfterDelete(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("AfterDelete: %+v", entity)
	}
	return nil
}

func (h *loggingHook) AfterFind(ctx context.Context, entity interface{}) error {
	if h.logger != nil {
		h.logger("AfterFind: %+v", entity)
	}
	return nil
}

// auditHook 审计钩子
type auditHook struct {
	auditor func(string, interface{}, string)
}

func (h *auditHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	if h.auditor != nil {
		h.auditor("create", entity, "before")
	}
	return nil
}

func (h *auditHook) AfterCreate(ctx context.Context, entity interface{}) error {
	if h.auditor != nil {
		h.auditor("create", entity, "after")
	}
	return nil
}

func (h *auditHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	if h.auditor != nil {
		h.auditor("update", entity, "before")
	}
	return nil
}

func (h *auditHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	if h.auditor != nil {
		h.auditor("update", entity, "after")
	}
	return nil
}

func (h *auditHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	if h.auditor != nil {
		h.auditor("delete", entity, "before")
	}
	return nil
}

func (h *auditHook) AfterDelete(ctx context.Context, entity interface{}) error {
	if h.auditor != nil {
		h.auditor("delete", entity, "after")
	}
	return nil
}

func (h *auditHook) AfterFind(ctx context.Context, entity interface{}) error {
	return nil
}

// chainHook 链式钩子
type chainHook struct {
	hooks []Hook
}

func (h *chainHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.BeforeCreate(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h *chainHook) AfterCreate(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.AfterCreate(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h *chainHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.BeforeUpdate(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h *chainHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.AfterUpdate(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h *chainHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.BeforeDelete(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h *chainHook) AfterDelete(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.AfterDelete(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (h *chainHook) AfterFind(ctx context.Context, entity interface{}) error {
	for _, hook := range h.hooks {
		if err := hook.AfterFind(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

// Helper functions

// setTimestampFields 设置时间戳字段
func setTimestampFields(entity interface{}, fieldNames ...string) error {
	val := reflect.ValueOf(entity)
	if val.Kind() != reflect.Ptr || val.IsNil() {
		return fmt.Errorf("实体必须是非空指针")
	}
	
	val = val.Elem()
	if val.Kind() != reflect.Struct {
		return fmt.Errorf("实体必须指向结构体")
	}
	
	now := time.Now()
	
	for _, fieldName := range fieldNames {
		field := val.FieldByName(fieldName)
		if !field.IsValid() || !field.CanSet() {
			continue
		}
		
		// 根据字段类型设置值
		switch field.Type().String() {
		case "time.Time":
			field.Set(reflect.ValueOf(now))
		case "*time.Time":
			field.Set(reflect.ValueOf(&now))
		case "int64":
			field.SetInt(now.Unix())
		case "int":
			field.SetInt(int64(now.Unix()))
		case "string":
			field.SetString(now.Format(time.RFC3339))
		}
	}
	
	return nil
}

// GetEntityType 获取实体类型
func GetEntityType(entity interface{}) string {
	if entity == nil {
		return ""
	}
	
	t := reflect.TypeOf(entity)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	
	return t.Name()
}

// TriggerHook 触发钩子（用于与Repository集成）
func TriggerHook(ctx context.Context, hook Hook, eventType EventType, entity interface{}) error {
	if hook == nil {
		return nil
	}
	
	switch eventType {
	case BeforeCreate:
		return hook.BeforeCreate(ctx, entity)
	case AfterCreate:
		return hook.AfterCreate(ctx, entity)
	case BeforeUpdate:
		return hook.BeforeUpdate(ctx, entity)
	case AfterUpdate:
		return hook.AfterUpdate(ctx, entity)
	case BeforeDelete:
		return hook.BeforeDelete(ctx, entity)
	case AfterDelete:
		return hook.AfterDelete(ctx, entity)
	case AfterFind:
		return hook.AfterFind(ctx, entity)
	default:
		return nil
	}
}

// TriggerEvent 触发事件（封装版）
func TriggerEvent(ctx context.Context, eventType EventType, entity interface{}, operation string) error {
	entityType := GetEntityType(entity)
	event := NewEntityEvent(eventType, ctx, entity, entityType, operation)
	return Dispatch(event)
}