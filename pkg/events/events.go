// Package events 为 GoORM 操作提供事件系统。
package events

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// EventType 事件类型
type EventType string

// 实体生命周期事件
const (
	// EntityEvents 实体事件
	BeforeCreate EventType = "before_create"
	AfterCreate  EventType = "after_create"
	BeforeUpdate EventType = "before_update"
	AfterUpdate  EventType = "after_update"
	BeforeDelete EventType = "before_delete"
	AfterDelete  EventType = "after_delete"
	AfterFind    EventType = "after_find"
	
	// TransactionEvents 事务事件
	BeforeCommit EventType = "before_commit"
	AfterCommit  EventType = "after_commit"
	BeforeRollback EventType = "before_rollback"
	AfterRollback  EventType = "after_rollback"
	BeforeBegin    EventType = "before_begin"
	AfterBegin     EventType = "after_begin"
	
	// SystemEvents 系统事件
	ConnectionOpened EventType = "connection_opened"
	ConnectionClosed EventType = "connection_closed"
	QueryExecuted    EventType = "query_executed"
	ErrorOccurred    EventType = "error_occurred"
)

// Event 事件接口
type Event interface {
	// Type 返回事件类型
	Type() EventType
	
	// Timestamp 返回事件发生时间
	Timestamp() time.Time
	
	// Context 返回事件上下文
	Context() context.Context
	
	// Data 返回事件数据
	Data() interface{}
	
	// StopPropagation 停止事件传播
	StopPropagation()
	
	// IsPropagationStopped 检查事件传播是否已停止
	IsPropagationStopped() bool
}

// BaseEvent 基础事件实现
type BaseEvent struct {
	eventType EventType
	timestamp time.Time
	ctx       context.Context
	data      interface{}
	stopPropagation bool
}

// NewBaseEvent 创建基础事件
func NewBaseEvent(eventType EventType, ctx context.Context, data interface{}) *BaseEvent {
	return &BaseEvent{
		eventType: eventType,
		timestamp: time.Now(),
		ctx:       ctx,
		data:      data,
		stopPropagation: false,
	}
}

// Type 返回事件类型
func (e *BaseEvent) Type() EventType {
	return e.eventType
}

// Timestamp 返回事件发生时间
func (e *BaseEvent) Timestamp() time.Time {
	return e.timestamp
}

// Context 返回事件上下文
func (e *BaseEvent) Context() context.Context {
	return e.ctx
}

// Data 返回事件数据
func (e *BaseEvent) Data() interface{} {
	return e.data
}

// StopPropagation 停止事件传播
func (e *BaseEvent) StopPropagation() {
	e.stopPropagation = true
}

// IsPropagationStopped 检查事件传播是否已停止
func (e *BaseEvent) IsPropagationStopped() bool {
	return e.stopPropagation
}

// EntityEvent 实体事件
type EntityEvent struct {
	*BaseEvent
	// Entity 实体对象
	Entity interface{}
	// EntityType 实体类型
	EntityType string
	// Operation 操作类型（create, update, delete, find）
	Operation string
}

// NewEntityEvent 创建实体事件
func NewEntityEvent(eventType EventType, ctx context.Context, entity interface{}, entityType, operation string) *EntityEvent {
	return &EntityEvent{
		BaseEvent:  NewBaseEvent(eventType, ctx, entity),
		Entity:     entity,
		EntityType: entityType,
		Operation:  operation,
	}
}

// TransactionEvent 事务事件
type TransactionEvent struct {
	*BaseEvent
	// TransactionID 事务ID
	TransactionID string
	// IsolationLevel 隔离级别
	IsolationLevel string
	// ReadOnly 是否只读
	ReadOnly bool
}

// NewTransactionEvent 创建事务事件
func NewTransactionEvent(eventType EventType, ctx context.Context, transactionID, isolationLevel string, readOnly bool) *TransactionEvent {
	return &TransactionEvent{
		BaseEvent:      NewBaseEvent(eventType, ctx, nil),
		TransactionID:  transactionID,
		IsolationLevel: isolationLevel,
		ReadOnly:       readOnly,
	}
}

// QueryEvent 查询事件
type QueryEvent struct {
	*BaseEvent
	// SQL 查询SQL
	SQL string
	// Args 查询参数
	Args []interface{}
	// Duration 执行耗时
	Duration time.Duration
	// Error 执行错误
	Error error
}

// NewQueryEvent 创建查询事件
func NewQueryEvent(eventType EventType, ctx context.Context, sql string, args []interface{}, duration time.Duration, err error) *QueryEvent {
	return &QueryEvent{
		BaseEvent: NewBaseEvent(eventType, ctx, nil),
		SQL:       sql,
		Args:      args,
		Duration:  duration,
		Error:     err,
	}
}

// ErrorEvent 错误事件
type ErrorEvent struct {
	*BaseEvent
	// Error 错误信息
	Error error
	// StackTrace 堆栈跟踪
	StackTrace string
}

// NewErrorEvent 创建错误事件
func NewErrorEvent(eventType EventType, ctx context.Context, err error, stackTrace string) *ErrorEvent {
	return &ErrorEvent{
		BaseEvent:  NewBaseEvent(eventType, ctx, err),
		Error:      err,
		StackTrace: stackTrace,
	}
}

// EventListener 事件监听器接口
type EventListener interface {
	// Handle 处理事件
	Handle(event Event) error
	
	// Supports 检查是否支持该事件类型
	Supports(eventType EventType) bool
	
	// Priority 返回监听器优先级（数字越小优先级越高）
	Priority() int
}

// EventHandler 事件处理函数类型
type EventHandler func(event Event) error

// FuncEventListener 函数事件监听器
type FuncEventListener struct {
	handler  EventHandler
	supports func(EventType) bool
	priority int
}

// NewFuncEventListener 创建函数事件监听器
func NewFuncEventListener(handler EventHandler, supports func(EventType) bool, priority int) *FuncEventListener {
	return &FuncEventListener{
		handler:  handler,
		supports: supports,
		priority: priority,
	}
}

// Handle 处理事件
func (l *FuncEventListener) Handle(event Event) error {
	return l.handler(event)
}

// Supports 检查是否支持该事件类型
func (l *FuncEventListener) Supports(eventType EventType) bool {
	if l.supports != nil {
		return l.supports(eventType)
	}
	return true
}

// Priority 返回监听器优先级
func (l *FuncEventListener) Priority() int {
	return l.priority
}

// EventDispatcher 事件分发器
type EventDispatcher interface {
	// Dispatch 分发事件
	Dispatch(event Event) error
	
	// AddListener 添加事件监听器
	AddListener(listener EventListener)
	
	// RemoveListener 移除事件监听器
	RemoveListener(listener EventListener)
	
	// AddListenerFunc 添加函数监听器
	AddListenerFunc(eventType EventType, handler EventHandler, priority int)
	
	// GetListeners 获取指定事件类型的监听器
	GetListeners(eventType EventType) []EventListener
	
	// HasListeners 检查是否有监听器
	HasListeners(eventType EventType) bool
}

// DefaultEventDispatcher 默认事件分发器
type DefaultEventDispatcher struct {
	listeners map[EventType][]EventListener
	mutex     sync.RWMutex
}

// NewEventDispatcher 创建事件分发器
func NewEventDispatcher() *DefaultEventDispatcher {
	return &DefaultEventDispatcher{
		listeners: make(map[EventType][]EventListener),
		mutex:     sync.RWMutex{},
	}
}

// Dispatch 分发事件
func (d *DefaultEventDispatcher) Dispatch(event Event) error {
	d.mutex.RLock()
	listeners, exists := d.listeners[event.Type()]
	d.mutex.RUnlock()
	
	if !exists || len(listeners) == 0 {
		return nil
	}
	
	// 按优先级排序
	sortedListeners := make([]EventListener, len(listeners))
	copy(sortedListeners, listeners)
	
	// 简单的冒泡排序（监听器数量通常不多）
	for i := 0; i < len(sortedListeners); i++ {
		for j := i + 1; j < len(sortedListeners); j++ {
			if sortedListeners[i].Priority() > sortedListeners[j].Priority() {
				sortedListeners[i], sortedListeners[j] = sortedListeners[j], sortedListeners[i]
			}
		}
	}
	
	// 依次调用监听器
	for _, listener := range sortedListeners {
		if event.IsPropagationStopped() {
			break
		}
		
		if err := listener.Handle(event); err != nil {
			return fmt.Errorf("事件监听器处理失败: %w", err)
		}
	}
	
	return nil
}

// AddListener 添加事件监听器
func (d *DefaultEventDispatcher) AddListener(listener EventListener) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	
	for eventType := range d.listeners {
		if listener.Supports(eventType) {
			d.listeners[eventType] = append(d.listeners[eventType], listener)
		}
	}
	
	// 如果监听器支持所有事件，需要特殊处理
	// 这里简化处理，假设监听器有Supports方法
}

// RemoveListener 移除事件监听器
func (d *DefaultEventDispatcher) RemoveListener(listener EventListener) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	
	for eventType, listeners := range d.listeners {
		newListeners := make([]EventListener, 0, len(listeners))
		for _, l := range listeners {
			if l != listener {
				newListeners = append(newListeners, l)
			}
		}
		d.listeners[eventType] = newListeners
	}
}

// AddListenerFunc 添加函数监听器
func (d *DefaultEventDispatcher) AddListenerFunc(eventType EventType, handler EventHandler, priority int) {
	listener := NewFuncEventListener(handler, func(et EventType) bool {
		return et == eventType
	}, priority)
	
	d.mutex.Lock()
	defer d.mutex.Unlock()
	
	d.listeners[eventType] = append(d.listeners[eventType], listener)
}

// GetListeners 获取指定事件类型的监听器
func (d *DefaultEventDispatcher) GetListeners(eventType EventType) []EventListener {
	d.mutex.RLock()
	defer d.mutex.RUnlock()
	
	return d.listeners[eventType]
}

// HasListeners 检查是否有监听器
func (d *DefaultEventDispatcher) HasListeners(eventType EventType) bool {
	d.mutex.RLock()
	defer d.mutex.RUnlock()
	
	listeners, exists := d.listeners[eventType]
	return exists && len(listeners) > 0
}

// EventManager 事件管理器
type EventManager interface {
	// Dispatch 分发事件
	Dispatch(event Event) error
	
	// DispatchAsync 异步分发事件
	DispatchAsync(event Event) error
	
	// RegisterListener 注册事件监听器
	RegisterListener(listener EventListener)
	
	// UnregisterListener 取消注册事件监听器
	UnregisterListener(listener EventListener)
	
	// RegisterListenerFunc 注册函数监听器
	RegisterListenerFunc(eventType EventType, handler EventHandler, priority int)
	
	// GetDispatcher 获取事件分发器
	GetDispatcher() EventDispatcher
}

// DefaultEventManager 默认事件管理器
type DefaultEventManager struct {
	dispatcher EventDispatcher
	asyncQueue chan Event
	asyncWorkers int
	stopChan   chan struct{}
	wg         sync.WaitGroup
}

// NewEventManager 创建事件管理器
func NewEventManager(asyncWorkers int) *DefaultEventManager {
	if asyncWorkers < 1 {
		asyncWorkers = 1
	}
	
	manager := &DefaultEventManager{
		dispatcher:   NewEventDispatcher(),
		asyncQueue:   make(chan Event, 100),
		asyncWorkers: asyncWorkers,
		stopChan:     make(chan struct{}),
	}
	
	// 启动异步工作者
	for i := 0; i < asyncWorkers; i++ {
		manager.wg.Add(1)
		go manager.asyncWorker(i)
	}
	
	return manager
}

// Dispatch 分发事件
func (m *DefaultEventManager) Dispatch(event Event) error {
	return m.dispatcher.Dispatch(event)
}

// DispatchAsync 异步分发事件
func (m *DefaultEventManager) DispatchAsync(event Event) error {
	select {
	case m.asyncQueue <- event:
		return nil
	default:
		return fmt.Errorf("异步事件队列已满")
	}
}

// RegisterListener 注册事件监听器
func (m *DefaultEventManager) RegisterListener(listener EventListener) {
	m.dispatcher.AddListener(listener)
}

// UnregisterListener 取消注册事件监听器
func (m *DefaultEventManager) UnregisterListener(listener EventListener) {
	m.dispatcher.RemoveListener(listener)
}

// RegisterListenerFunc 注册函数监听器
func (m *DefaultEventManager) RegisterListenerFunc(eventType EventType, handler EventHandler, priority int) {
	m.dispatcher.AddListenerFunc(eventType, handler, priority)
}

// GetDispatcher 获取事件分发器
func (m *DefaultEventManager) GetDispatcher() EventDispatcher {
	return m.dispatcher
}

// Stop 停止事件管理器
func (m *DefaultEventManager) Stop() {
	close(m.stopChan)
	m.wg.Wait()
}

// asyncWorker 异步工作者
func (m *DefaultEventManager) asyncWorker(id int) {
	defer m.wg.Done()
	
	for {
		select {
		case <-m.stopChan:
			return
		case event := <-m.asyncQueue:
			if err := m.dispatcher.Dispatch(event); err != nil {
				// 记录异步事件处理错误，但不阻塞
				// 在实际应用中，可以记录到日志系统
			}
		}
	}
}

// GlobalEventManager 全局事件管理器实例
var (
	globalEventManager EventManager
	once               sync.Once
)

// GetGlobalEventManager 获取全局事件管理器
func GetGlobalEventManager() EventManager {
	once.Do(func() {
		globalEventManager = NewEventManager(3)
	})
	return globalEventManager
}

// SetGlobalEventManager 设置全局事件管理器
func SetGlobalEventManager(manager EventManager) {
	globalEventManager = manager
}

// Dispatch 全局分发事件
func Dispatch(event Event) error {
	return GetGlobalEventManager().Dispatch(event)
}

// DispatchAsync 全局异步分发事件
func DispatchAsync(event Event) error {
	return GetGlobalEventManager().DispatchAsync(event)
}

// RegisterListener 全局注册事件监听器
func RegisterListener(listener EventListener) {
	GetGlobalEventManager().RegisterListener(listener)
}

// UnregisterListener 全局取消注册事件监听器
func UnregisterListener(listener EventListener) {
	GetGlobalEventManager().UnregisterListener(listener)
}

// RegisterListenerFunc 全局注册函数监听器
func RegisterListenerFunc(eventType EventType, handler EventHandler, priority int) {
	GetGlobalEventManager().RegisterListenerFunc(eventType, handler, priority)
}