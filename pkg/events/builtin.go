package events

import (
	"context"
	"fmt"
	"log"
	"os"
	"reflect"
	"sync"
	"time"
)

// Built-in listeners

// LoggingListener 日志监听器
type LoggingListener struct {
	logger *log.Logger
	level  LogLevel
}

// LogLevel 日志级别
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// NewLoggingListener 创建日志监听器
func NewLoggingListener(logger *log.Logger, level LogLevel) *LoggingListener {
	if logger == nil {
		logger = log.New(os.Stdout, "[EVENTS] ", log.LstdFlags)
	}
	return &LoggingListener{
		logger: logger,
		level:  level,
	}
}

// Handle 处理事件
func (l *LoggingListener) Handle(event Event) error {
	msg := fmt.Sprintf("%s: %v", event.Type(), event.Data())
	
	switch l.level {
	case LogLevelDebug:
		l.logger.Printf("[DEBUG] %s", msg)
	case LogLevelInfo:
		l.logger.Printf("[INFO] %s", msg)
	case LogLevelWarn:
		l.logger.Printf("[WARN] %s", msg)
	case LogLevelError:
		l.logger.Printf("[ERROR] %s", msg)
	}
	
	return nil
}

// Supports 检查是否支持该事件类型
func (l *LoggingListener) Supports(eventType EventType) bool {
	// 支持所有事件类型
	return true
}

// Priority 返回优先级
func (l *LoggingListener) Priority() int {
	// 日志监听器优先级较低，最后执行
	return 100
}

// MetricsListener 指标监听器
type MetricsListener struct {
	metrics map[string]int64
	mutex   sync.RWMutex
}

// NewMetricsListener 创建指标监听器
func NewMetricsListener() *MetricsListener {
	return &MetricsListener{
		metrics: make(map[string]int64),
		mutex:   sync.RWMutex{},
	}
}

// Handle 处理事件
func (m *MetricsListener) Handle(event Event) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	eventType := string(event.Type())
	m.metrics[eventType]++
	
	// 记录查询执行时间
	if queryEvent, ok := event.(*QueryEvent); ok {
		key := fmt.Sprintf("%s_duration", eventType)
		// 这里简化处理，实际应该记录更详细的指标
		if _, exists := m.metrics[key]; !exists {
			m.metrics[key] = 0
		}
		m.metrics[key] += int64(queryEvent.Duration)
	}
	
	return nil
}

// Supports 检查是否支持该事件类型
func (m *MetricsListener) Supports(eventType EventType) bool {
	// 支持所有事件类型
	return true
}

// Priority 返回优先级
func (m *MetricsListener) Priority() int {
	// 指标监听器优先级较低
	return 90
}

// GetMetrics 获取指标
func (m *MetricsListener) GetMetrics() map[string]int64 {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	result := make(map[string]int64)
	for k, v := range m.metrics {
		result[k] = v
	}
	return result
}

// ResetMetrics 重置指标
func (m *MetricsListener) ResetMetrics() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	m.metrics = make(map[string]int64)
}

// ValidationListener 验证监听器
type ValidationListener struct {
	validator func(interface{}) error
}

// NewValidationListener 创建验证监听器
func NewValidationListener(validator func(interface{}) error) *ValidationListener {
	return &ValidationListener{
		validator: validator,
	}
}

// Handle 处理事件
func (v *ValidationListener) Handle(event Event) error {
	// 只处理BeforeCreate和BeforeUpdate事件
	if event.Type() != BeforeCreate && event.Type() != BeforeUpdate {
		return nil
	}
	
	entityEvent, ok := event.(*EntityEvent)
	if !ok {
		return nil
	}
	
	if v.validator != nil {
		return v.validator(entityEvent.Entity)
	}
	
	return nil
}

// Supports 检查是否支持该事件类型
func (v *ValidationListener) Supports(eventType EventType) bool {
	return eventType == BeforeCreate || eventType == BeforeUpdate
}

// Priority 返回优先级
func (v *ValidationListener) Priority() int {
	// 验证监听器优先级较高，先执行
	return 10
}

// AuditListener 审计监听器
type AuditListener struct {
	storage AuditStorage
}

// AuditStorage 审计存储接口
type AuditStorage interface {
	Save(record *AuditRecord) error
}

// AuditRecord 审计记录
type AuditRecord struct {
	ID          string
	EventType   EventType
	EntityType  string
	EntityID    string
	Operation   string
	Timestamp   time.Time
	UserID      string
	IPAddress   string
	Description string
	Changes     map[string]interface{}
}

// NewAuditListener 创建审计监听器
func NewAuditListener(storage AuditStorage) *AuditListener {
	return &AuditListener{
		storage: storage,
	}
}

// Handle 处理事件
func (a *AuditListener) Handle(event Event) error {
	// 只处理实体事件
	entityEvent, ok := event.(*EntityEvent)
	if !ok {
		return nil
	}
	
	// 创建审计记录
	record := &AuditRecord{
		ID:         generateID(),
		EventType:  event.Type(),
		EntityType: entityEvent.EntityType,
		Operation:  entityEvent.Operation,
		Timestamp:  event.Timestamp(),
		Changes:    make(map[string]interface{}),
	}
	
	// 保存审计记录
	if a.storage != nil {
		return a.storage.Save(record)
	}
	
	return nil
}

// Supports 检查是否支持该事件类型
func (a *AuditListener) Supports(eventType EventType) bool {
	// 支持所有实体生命周期事件
	switch eventType {
	case BeforeCreate, AfterCreate, BeforeUpdate, AfterUpdate, BeforeDelete, AfterDelete:
		return true
	default:
		return false
	}
}

// Priority 返回优先级
func (a *AuditListener) Priority() int {
	// 审计监听器优先级中等
	return 50
}

// CacheListener 缓存监听器
type CacheListener struct {
	cache Cache
}

// Cache 缓存接口
type Cache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{})
	Delete(key string)
}

// NewCacheListener 创建缓存监听器
func NewCacheListener(cache Cache) *CacheListener {
	return &CacheListener{
		cache: cache,
	}
}

// Handle 处理事件
func (c *CacheListener) Handle(event Event) error {
	entityEvent, ok := event.(*EntityEvent)
	if !ok {
		return nil
	}
	
	// 根据事件类型更新缓存
	switch event.Type() {
	case AfterCreate, AfterUpdate:
		// 更新缓存
		key := fmt.Sprintf("%s:%v", entityEvent.EntityType, getEntityID(entityEvent.Entity))
		c.cache.Set(key, entityEvent.Entity)
	case AfterDelete:
		// 删除缓存
		key := fmt.Sprintf("%s:%v", entityEvent.EntityType, getEntityID(entityEvent.Entity))
		c.cache.Delete(key)
	case BeforeUpdate, BeforeDelete:
		// 可以先从缓存中读取，提高性能
		// 这里不实现具体逻辑
	}
	
	return nil
}

// Supports 检查是否支持该事件类型
func (c *CacheListener) Supports(eventType EventType) bool {
	switch eventType {
	case AfterCreate, AfterUpdate, AfterDelete, BeforeUpdate, BeforeDelete:
		return true
	default:
		return false
	}
}

// Priority 返回优先级
func (c *CacheListener) Priority() int {
	// 缓存监听器优先级较高
	return 20
}

// AsyncListener 异步监听器包装器
type AsyncListener struct {
	listener EventListener
}

// NewAsyncListener 创建异步监听器
func NewAsyncListener(listener EventListener) *AsyncListener {
	return &AsyncListener{
		listener: listener,
	}
}

// Handle 处理事件
func (a *AsyncListener) Handle(event Event) error {
	// 异步执行
	go func() {
		if err := a.listener.Handle(event); err != nil {
			// 记录错误，但不影响主流程
			log.Printf("异步监听器处理失败: %v", err)
		}
	}()
	
	return nil
}

// Supports 检查是否支持该事件类型
func (a *AsyncListener) Supports(eventType EventType) bool {
	return a.listener.Supports(eventType)
}

// Priority 返回优先级
func (a *AsyncListener) Priority() int {
	return a.listener.Priority()
}

// Helper functions

// generateID 生成ID
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// getEntityID 获取实体ID（简化版）
func getEntityID(entity interface{}) interface{} {
	// 使用反射获取ID字段
	val := reflect.ValueOf(entity)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	
	if val.Kind() != reflect.Struct {
		return nil
	}
	
	// 尝试获取ID字段
	idField := val.FieldByName("ID")
	if idField.IsValid() {
		return idField.Interface()
	}
	
	// 尝试获取Id字段
	idField = val.FieldByName("Id")
	if idField.IsValid() {
		return idField.Interface()
	}
	
	return nil
}

// Default built-in listeners

// DefaultLoggingListener 默认日志监听器
var DefaultLoggingListener = NewLoggingListener(nil, LogLevelInfo)

// DefaultMetricsListener 默认指标监听器
var DefaultMetricsListener = NewMetricsListener()

// SetupDefaultListeners 设置默认监听器
func SetupDefaultListeners() {
	RegisterListener(DefaultLoggingListener)
	RegisterListener(DefaultMetricsListener)
}

// Event helpers

// DispatchEntityEvent 分发实体事件（简化版）
func DispatchEntityEvent(ctx context.Context, eventType EventType, entity interface{}) error {
	entityType := GetEntityType(entity)
	operation := getOperationFromEventType(eventType)
	
	event := NewEntityEvent(eventType, ctx, entity, entityType, operation)
	return Dispatch(event)
}

// getOperationFromEventType 从事件类型获取操作类型
func getOperationFromEventType(eventType EventType) string {
	switch eventType {
	case BeforeCreate, AfterCreate:
		return "create"
	case BeforeUpdate, AfterUpdate:
		return "update"
	case BeforeDelete, AfterDelete:
		return "delete"
	case AfterFind:
		return "find"
	default:
		return "unknown"
	}
}

// DispatchTransactionEvent 分发事务事件
func DispatchTransactionEvent(ctx context.Context, eventType EventType, transactionID, isolationLevel string, readOnly bool) error {
	event := NewTransactionEvent(eventType, ctx, transactionID, isolationLevel, readOnly)
	return Dispatch(event)
}

// DispatchQueryEvent 分发查询事件
func DispatchQueryEvent(ctx context.Context, eventType EventType, sql string, args []interface{}, duration time.Duration, err error) error {
	event := NewQueryEvent(eventType, ctx, sql, args, duration, err)
	return Dispatch(event)
}

// DispatchErrorEvent 分发错误事件
func DispatchErrorEvent(ctx context.Context, eventType EventType, err error) error {
	// 获取堆栈跟踪（简化版）
	stackTrace := "stack trace not available in production"
	
	event := NewErrorEvent(eventType, ctx, err, stackTrace)
	return Dispatch(event)
}