package events

import (
	"context"
	"time"
)

// RepositoryEventBridge Repository事件桥接器
// 这个桥接器可以将Repository的操作转换为事件
type RepositoryEventBridge struct {
	// entityType 实体类型
	entityType string
	// enabled 是否启用
	enabled bool
}

// NewRepositoryEventBridge 创建Repository事件桥接器
func NewRepositoryEventBridge(entityType string) *RepositoryEventBridge {
	return &RepositoryEventBridge{
		entityType: entityType,
		enabled:    true,
	}
}

// Enable 启用事件桥接器
func (b *RepositoryEventBridge) Enable() {
	b.enabled = true
}

// Disable 禁用事件桥接器
func (b *RepositoryEventBridge) Disable() {
	b.enabled = false
}

// BeforeCreate 创建前触发事件
func (b *RepositoryEventBridge) BeforeCreate(ctx context.Context, entity interface{}) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchEntityEvent(ctx, BeforeCreate, entity)
}

// AfterCreate 创建后触发事件
func (b *RepositoryEventBridge) AfterCreate(ctx context.Context, entity interface{}) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchEntityEvent(ctx, AfterCreate, entity)
}

// BeforeUpdate 更新前触发事件
func (b *RepositoryEventBridge) BeforeUpdate(ctx context.Context, entity interface{}) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchEntityEvent(ctx, BeforeUpdate, entity)
}

// AfterUpdate 更新后触发事件
func (b *RepositoryEventBridge) AfterUpdate(ctx context.Context, entity interface{}) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchEntityEvent(ctx, AfterUpdate, entity)
}

// BeforeDelete 删除前触发事件
func (b *RepositoryEventBridge) BeforeDelete(ctx context.Context, entity interface{}) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchEntityEvent(ctx, BeforeDelete, entity)
}

// AfterDelete 删除后触发事件
func (b *RepositoryEventBridge) AfterDelete(ctx context.Context, entity interface{}) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchEntityEvent(ctx, AfterDelete, entity)
}

// AfterFind 查询后触发事件
func (b *RepositoryEventBridge) AfterFind(ctx context.Context, entity interface{}) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchEntityEvent(ctx, AfterFind, entity)
}

// RepositoryHookToEventListener 将Repository Hook转换为EventListener
// 这个函数用于将现有的Repository Hook集成到事件系统中
func RepositoryHookToEventListener(hook interface{}, entityType string, priority int) EventListener {
	// 通过反射检查hook类型并创建适配器
	// 这里简化处理，实际需要根据具体类型进行转换
	
	// 创建一个通用的适配器
	return NewFuncEventListener(func(event Event) error {
		entityEvent, ok := event.(*EntityEvent)
		if !ok {
			return nil
		}
		
		// 检查实体类型
		if entityType != "" && entityType != entityEvent.EntityType {
			return nil
		}
		
		// 调用对应的hook方法
		// 这里简化处理，实际需要根据hook的具体类型调用对应方法
		return nil
	}, func(eventType EventType) bool {
		// 只支持实体生命周期事件
		switch eventType {
		case BeforeCreate, AfterCreate, BeforeUpdate, AfterUpdate, BeforeDelete, AfterDelete, AfterFind:
			return true
		default:
			return false
		}
	}, priority)
}

// EventListenerToRepositoryHook 将EventListener转换为Repository Hook
// 这个函数用于将事件监听器作为Repository Hook使用
func EventListenerToRepositoryHook(listener EventListener, entityType string) Hook {
	return &eventListenerHook{
		listener:   listener,
		entityType: entityType,
	}
}

// eventListenerHook 事件监听器钩子适配器
type eventListenerHook struct {
	listener   EventListener
	entityType string
}

func (h *eventListenerHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	return h.handleEvent(ctx, BeforeCreate, entity)
}

func (h *eventListenerHook) AfterCreate(ctx context.Context, entity interface{}) error {
	return h.handleEvent(ctx, AfterCreate, entity)
}

func (h *eventListenerHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	return h.handleEvent(ctx, BeforeUpdate, entity)
}

func (h *eventListenerHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	return h.handleEvent(ctx, AfterUpdate, entity)
}

func (h *eventListenerHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	return h.handleEvent(ctx, BeforeDelete, entity)
}

func (h *eventListenerHook) AfterDelete(ctx context.Context, entity interface{}) error {
	return h.handleEvent(ctx, AfterDelete, entity)
}

func (h *eventListenerHook) AfterFind(ctx context.Context, entity interface{}) error {
	return h.handleEvent(ctx, AfterFind, entity)
}

// handleEvent 处理事件
func (h *eventListenerHook) handleEvent(ctx context.Context, eventType EventType, entity interface{}) error {
	if h.listener == nil {
		return nil
	}
	
	if !h.listener.Supports(eventType) {
		return nil
	}
	
	entityType := GetEntityType(entity)
	if h.entityType != "" && h.entityType != entityType {
		return nil
	}
	
	event := NewEntityEvent(eventType, ctx, entity, entityType, getOperationFromEventType(eventType))
	return h.listener.Handle(event)
}

// TransactionEventBridge 事务事件桥接器
type TransactionEventBridge struct {
	transactionID string
	enabled       bool
}

// Enable 启用事件桥接器
func (b *TransactionEventBridge) Enable() {
	b.enabled = true
}

// Disable 禁用事件桥接器
func (b *TransactionEventBridge) Disable() {
	b.enabled = false
}

// NewTransactionEventBridge 创建事务事件桥接器
func NewTransactionEventBridge(transactionID string) *TransactionEventBridge {
	return &TransactionEventBridge{
		transactionID: transactionID,
		enabled:       true,
	}
}

// BeforeBegin 事务开始前触发事件
func (b *TransactionEventBridge) BeforeBegin(ctx context.Context, isolationLevel string, readOnly bool) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchTransactionEvent(ctx, BeforeBegin, b.transactionID, isolationLevel, readOnly)
}

// AfterBegin 事务开始后触发事件
func (b *TransactionEventBridge) AfterBegin(ctx context.Context, isolationLevel string, readOnly bool) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchTransactionEvent(ctx, AfterBegin, b.transactionID, isolationLevel, readOnly)
}

// BeforeCommit 提交前触发事件
func (b *TransactionEventBridge) BeforeCommit(ctx context.Context) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchTransactionEvent(ctx, BeforeCommit, b.transactionID, "", false)
}

// AfterCommit 提交后触发事件
func (b *TransactionEventBridge) AfterCommit(ctx context.Context) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchTransactionEvent(ctx, AfterCommit, b.transactionID, "", false)
}

// BeforeRollback 回滚前触发事件
func (b *TransactionEventBridge) BeforeRollback(ctx context.Context) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchTransactionEvent(ctx, BeforeRollback, b.transactionID, "", false)
}

// AfterRollback 回滚后触发事件
func (b *TransactionEventBridge) AfterRollback(ctx context.Context) error {
	if !b.enabled {
		return nil
	}
	
	return DispatchTransactionEvent(ctx, AfterRollback, b.transactionID, "", false)
}

// QueryEventBridge 查询事件桥接器
type QueryEventBridge struct {
	enabled bool
}

// Enable 启用事件桥接器
func (b *QueryEventBridge) Enable() {
	b.enabled = true
}

// Disable 禁用事件桥接器
func (b *QueryEventBridge) Disable() {
	b.enabled = false
}

// NewQueryEventBridge 创建查询事件桥接器
func NewQueryEventBridge() *QueryEventBridge {
	return &QueryEventBridge{
		enabled: true,
	}
}

// BeforeQuery 查询前触发事件
func (b *QueryEventBridge) BeforeQuery(ctx context.Context, sql string, args []interface{}) (context.Context, error) {
	if !b.enabled {
		return ctx, nil
	}
	
	// 记录开始时间
	startTime := time.Now()
	
	// 将开始时间存储到上下文中
	ctx = context.WithValue(ctx, queryStartTimeKey{}, startTime)
	
	return ctx, nil
}

// AfterQuery 查询后触发事件
func (b *QueryEventBridge) AfterQuery(ctx context.Context, sql string, args []interface{}, err error) error {
	if !b.enabled {
		return nil
	}
	
	// 从上下文中获取开始时间
	startTime, ok := ctx.Value(queryStartTimeKey{}).(time.Time)
	if !ok {
		startTime = time.Now()
	}
	
	duration := time.Since(startTime)
	
	return DispatchQueryEvent(ctx, QueryExecuted, sql, args, duration, err)
}

// queryStartTimeKey 查询开始时间上下文键
type queryStartTimeKey struct{}

// Integration helpers

// SetupRepositoryIntegration 设置Repository集成
// 这个函数初始化默认的集成配置
func SetupRepositoryIntegration() {
	// 设置默认监听器
	SetupDefaultListeners()
	
	// 注册全局钩子工厂
	// 这里可以添加更多集成逻辑
}

// CreateRepositoryEventBridge 创建Repository事件桥接器（兼容Repository.Hook接口）
func CreateRepositoryEventBridge(entityType string) Hook {
	return NewRepositoryEventBridge(entityType)
}

// CreateTransactionEventBridge 创建事务事件桥接器
func CreateTransactionEventBridge(transactionID string) *TransactionEventBridge {
	return NewTransactionEventBridge(transactionID)
}

// CreateQueryEventBridge 创建查询事件桥接器
func CreateQueryEventBridge() *QueryEventBridge {
	return NewQueryEventBridge()
}

// Global bridges

// GlobalRepositoryEventBridge 全局Repository事件桥接器
var GlobalRepositoryEventBridge = NewRepositoryEventBridge("")

// GlobalTransactionEventBridge 全局事务事件桥接器
var GlobalTransactionEventBridge = NewTransactionEventBridge("global")

// GlobalQueryEventBridge 全局查询事件桥接器
var GlobalQueryEventBridge = NewQueryEventBridge()

// EnableGlobalBridges 启用全局桥接器
func EnableGlobalBridges() {
	GlobalRepositoryEventBridge.Enable()
	GlobalTransactionEventBridge.Enable()
	GlobalQueryEventBridge.Enable()
}

// DisableGlobalBridges 禁用全局桥接器
func DisableGlobalBridges() {
	GlobalRepositoryEventBridge.Disable()
	GlobalTransactionEventBridge.Disable()
	GlobalQueryEventBridge.Disable()
}