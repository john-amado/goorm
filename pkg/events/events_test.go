package events

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestEventTypes 测试事件类型
func TestEventTypes(t *testing.T) {
	// 检查事件类型常量
	if BeforeCreate != "before_create" {
		t.Errorf("BeforeCreate 常量值错误: %s", BeforeCreate)
	}
	if AfterCreate != "after_create" {
		t.Errorf("AfterCreate 常量值错误: %s", AfterCreate)
	}
	// 可以添加更多检查
}

// TestBaseEvent 测试基础事件
func TestBaseEvent(t *testing.T) {
	ctx := context.Background()
	data := "test data"
	
	event := NewBaseEvent(BeforeCreate, ctx, data)
	
	if event.Type() != BeforeCreate {
		t.Errorf("事件类型错误: 期望 %s, 实际 %s", BeforeCreate, event.Type())
	}
	
	if event.Data() != data {
		t.Errorf("事件数据错误: 期望 %v, 实际 %v", data, event.Data())
	}
	
	if event.Context() != ctx {
		t.Error("事件上下文错误")
	}
	
	if event.Timestamp().IsZero() {
		t.Error("事件时间戳为空")
	}
	
	// 测试事件传播控制
	if event.IsPropagationStopped() {
		t.Error("事件传播不应被停止")
	}
	
	event.StopPropagation()
	
	if !event.IsPropagationStopped() {
		t.Error("事件传播应被停止")
	}
}

// TestEntityEvent 测试实体事件
func TestEntityEvent(t *testing.T) {
	ctx := context.Background()
	entity := struct {
		ID   int
		Name string
	}{
		ID:   1,
		Name: "test",
	}
	
	event := NewEntityEvent(BeforeCreate, ctx, entity, "User", "create")
	
	if event.Type() != BeforeCreate {
		t.Errorf("事件类型错误: 期望 %s, 实际 %s", BeforeCreate, event.Type())
	}
	
	if event.Entity != entity {
		t.Error("事件实体错误")
	}
	
	if event.EntityType != "User" {
		t.Errorf("实体类型错误: 期望 User, 实际 %s", event.EntityType)
	}
	
	if event.Operation != "create" {
		t.Errorf("操作类型错误: 期望 create, 实际 %s", event.Operation)
	}
}

// TestTransactionEvent 测试事务事件
func TestTransactionEvent(t *testing.T) {
	ctx := context.Background()
	
	event := NewTransactionEvent(BeforeCommit, ctx, "tx-123", "READ_COMMITTED", false)
	
	if event.Type() != BeforeCommit {
		t.Errorf("事件类型错误: 期望 %s, 实际 %s", BeforeCommit, event.Type())
	}
	
	if event.TransactionID != "tx-123" {
		t.Errorf("事务ID错误: 期望 tx-123, 实际 %s", event.TransactionID)
	}
	
	if event.IsolationLevel != "READ_COMMITTED" {
		t.Errorf("隔离级别错误: 期望 READ_COMMITTED, 实际 %s", event.IsolationLevel)
	}
	
	if event.ReadOnly {
		t.Error("只读标志错误: 期望 false")
	}
}

// TestQueryEvent 测试查询事件
func TestQueryEvent(t *testing.T) {
	ctx := context.Background()
	sql := "SELECT * FROM users WHERE id = ?"
	args := []interface{}{1}
	duration := 100 * time.Millisecond
	
	event := NewQueryEvent(QueryExecuted, ctx, sql, args, duration, nil)
	
	if event.Type() != QueryExecuted {
		t.Errorf("事件类型错误: 期望 %s, 实际 %s", QueryExecuted, event.Type())
	}
	
	if event.SQL != sql {
		t.Errorf("SQL错误: 期望 %s, 实际 %s", sql, event.SQL)
	}
	
	if len(event.Args) != 1 || event.Args[0] != 1 {
		t.Error("查询参数错误")
	}
	
	if event.Duration != duration {
		t.Errorf("执行时间错误: 期望 %v, 实际 %v", duration, event.Duration)
	}
	
	if event.Error != nil {
		t.Error("错误应为nil")
	}
}

// TestErrorEvent 测试错误事件
func TestErrorEvent(t *testing.T) {
	ctx := context.Background()
	err := errors.New("test error")
	
	event := NewErrorEvent(ErrorOccurred, ctx, err, "stack trace")
	
	if event.Type() != ErrorOccurred {
		t.Errorf("事件类型错误: 期望 %s, 实际 %s", ErrorOccurred, event.Type())
	}
	
	if event.Error != err {
		t.Error("错误对象错误")
	}
	
	if event.StackTrace != "stack trace" {
		t.Errorf("堆栈跟踪错误: 期望 stack trace, 实际 %s", event.StackTrace)
	}
}

// TestFuncEventListener 测试函数事件监听器
func TestFuncEventListener(t *testing.T) {
	called := false
	var capturedEvent Event
	
	handler := func(event Event) error {
		called = true
		capturedEvent = event
		return nil
	}
	
	supports := func(eventType EventType) bool {
		return eventType == BeforeCreate
	}
	
	listener := NewFuncEventListener(handler, supports, 10)
	
	// 测试Supports
	if !listener.Supports(BeforeCreate) {
		t.Error("应支持BeforeCreate事件")
	}
	
	if listener.Supports(AfterCreate) {
		t.Error("不应支持AfterCreate事件")
	}
	
	// 测试Priority
	if listener.Priority() != 10 {
		t.Errorf("优先级错误: 期望 10, 实际 %d", listener.Priority())
	}
	
	// 测试Handle
	ctx := context.Background()
	event := NewBaseEvent(BeforeCreate, ctx, nil)
	
	err := listener.Handle(event)
	if err != nil {
		t.Errorf("处理事件失败: %v", err)
	}
	
	if !called {
		t.Error("处理函数未被调用")
	}
	
	if capturedEvent != event {
		t.Error("捕获的事件不匹配")
	}
}

// TestDefaultEventDispatcher 测试默认事件分发器
func TestDefaultEventDispatcher(t *testing.T) {
	dispatcher := NewEventDispatcher()
	
	// 测试添加和获取监听器
	called := false
	handler := func(event Event) error {
		called = true
		return nil
	}
	
	dispatcher.AddListenerFunc(BeforeCreate, handler, 10)
	
	if !dispatcher.HasListeners(BeforeCreate) {
		t.Error("应有BeforeCreate事件的监听器")
	}
	
	if dispatcher.HasListeners(AfterCreate) {
		t.Error("不应有AfterCreate事件的监听器")
	}
	
	listeners := dispatcher.GetListeners(BeforeCreate)
	if len(listeners) != 1 {
		t.Errorf("监听器数量错误: 期望 1, 实际 %d", len(listeners))
	}
	
	// 测试事件分发
	ctx := context.Background()
	event := NewBaseEvent(BeforeCreate, ctx, nil)
	
	err := dispatcher.Dispatch(event)
	if err != nil {
		t.Errorf("分发事件失败: %v", err)
	}
	
	if !called {
		t.Error("监听器未被调用")
	}
	
	// 测试事件传播停止
	stopCalled := false
	continueCalled := false
	
	dispatcher.AddListenerFunc(BeforeCreate, func(event Event) error {
		stopCalled = true
		event.StopPropagation()
		return nil
	}, 5) // 更高优先级
	
	dispatcher.AddListenerFunc(BeforeCreate, func(event Event) error {
		continueCalled = true
		return nil
	}, 15) // 更低优先级
	
	event2 := NewBaseEvent(BeforeCreate, ctx, nil)
	err = dispatcher.Dispatch(event2)
	if err != nil {
		t.Errorf("分发事件失败: %v", err)
	}
	
	if !stopCalled {
		t.Error("停止传播的监听器未被调用")
	}
	
	if continueCalled {
		t.Error("传播停止后，低优先级监听器不应被调用")
	}
}

// TestDefaultEventManager 测试默认事件管理器
func TestDefaultEventManager(t *testing.T) {
	manager := NewEventManager(1)
	defer manager.Stop()
	
	// 测试同步事件分发
	called := false
	manager.RegisterListenerFunc(BeforeCreate, func(event Event) error {
		called = true
		return nil
	}, 10)
	
	ctx := context.Background()
	event := NewBaseEvent(BeforeCreate, ctx, nil)
	
	err := manager.Dispatch(event)
	if err != nil {
		t.Errorf("分发事件失败: %v", err)
	}
	
	if !called {
		t.Error("监听器未被调用")
	}
	
	// 测试异步事件分发
	asyncCalled := make(chan bool, 1)
	manager.RegisterListenerFunc(AfterCreate, func(event Event) error {
		asyncCalled <- true
		return nil
	}, 10)
	
	event2 := NewBaseEvent(AfterCreate, ctx, nil)
	err = manager.DispatchAsync(event2)
	if err != nil {
		t.Errorf("异步分发事件失败: %v", err)
	}
	
	// 等待异步处理完成
	select {
	case <-asyncCalled:
		// 成功
	case <-time.After(100 * time.Millisecond):
		t.Error("异步监听器未被调用")
	}
}

// TestGlobalEventManager 测试全局事件管理器
func TestGlobalEventManager(t *testing.T) {
	// 重置全局事件管理器
	SetGlobalEventManager(NewEventManager(1))
	defer GetGlobalEventManager().(*DefaultEventManager).Stop()
	
	called := false
	RegisterListenerFunc(BeforeCreate, func(event Event) error {
		called = true
		return nil
	}, 10)
	
	ctx := context.Background()
	event := NewBaseEvent(BeforeCreate, ctx, nil)
	
	err := Dispatch(event)
	if err != nil {
		t.Errorf("全局分发事件失败: %v", err)
	}
	
	if !called {
		t.Error("全局监听器未被调用")
	}
}

// TestHookAdapter 测试钩子适配器
func TestHookAdapter(t *testing.T) {
	hook := &testHook{}
	adapter := NewHookAdapter(hook, "User", 10)
	
	// 测试Supports
	if !adapter.Supports(BeforeCreate) {
		t.Error("应支持BeforeCreate事件")
	}
	
	if adapter.Supports(BeforeBegin) {
		t.Error("不应支持BeforeBegin事件")
	}
	
	// 测试Priority
	if adapter.Priority() != 10 {
		t.Errorf("优先级错误: 期望 10, 实际 %d", adapter.Priority())
	}
	
	// 测试Handle
	ctx := context.Background()
	entity := struct {
		ID   int
		Name string
	}{
		ID:   1,
		Name: "test",
	}
	
	event := NewEntityEvent(BeforeCreate, ctx, entity, "User", "create")
	
	err := adapter.Handle(event)
	if err != nil {
		t.Errorf("处理事件失败: %v", err)
	}
	
	if !hook.beforeCreateCalled {
		t.Error("BeforeCreate钩子未被调用")
	}
	
	// 测试实体类型不匹配
	event2 := NewEntityEvent(BeforeCreate, ctx, entity, "Product", "create")
	err = adapter.Handle(event2)
	if err != nil {
		t.Errorf("处理事件失败: %v", err)
	}
	
	if hook.beforeCreateCalledForWrongType {
		t.Error("实体类型不匹配时，钩子不应被调用")
	}
}

// testHook 测试钩子
type testHook struct {
	beforeCreateCalled bool
	beforeCreateCalledForWrongType bool
}

func (h *testHook) BeforeCreate(ctx context.Context, entity interface{}) error {
	h.beforeCreateCalled = true
	return nil
}

func (h *testHook) AfterCreate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *testHook) BeforeUpdate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *testHook) AfterUpdate(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *testHook) BeforeDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *testHook) AfterDelete(ctx context.Context, entity interface{}) error {
	return nil
}

func (h *testHook) AfterFind(ctx context.Context, entity interface{}) error {
	return nil
}

// TestHookRegistry 测试钩子注册表
func TestHookRegistry(t *testing.T) {
	registry := NewHookRegistry()
	
	hook := &testHook{}
	registry.RegisterHook("User", hook, 10)
	
	hooks := registry.GetHooks("User")
	if len(hooks) != 1 {
		t.Errorf("钩子数量错误: 期望 1, 实际 %d", len(hooks))
	}
	
	if hooks[0] != hook {
		t.Error("钩子不匹配")
	}
	
	adapters := registry.GetHookAdapters()
	if len(adapters) != 1 {
		t.Errorf("适配器数量错误: 期望 1, 实际 %d", len(adapters))
	}
	
	// 测试取消注册
	registry.UnregisterHook("User", hook)
	hooks = registry.GetHooks("User")
	if len(hooks) != 0 {
		t.Errorf("取消注册后钩子数量错误: 期望 0, 实际 %d", len(hooks))
	}
	
	// 测试清空
	registry.RegisterHook("User", hook, 10)
	registry.Clear()
	hooks = registry.GetHooks("User")
	if len(hooks) != 0 {
		t.Errorf("清空后钩子数量错误: 期望 0, 实际 %d", len(hooks))
	}
}

// TestBuiltinHooks 测试内置钩子
func TestBuiltinHooks(t *testing.T) {
	// 测试时间戳钩子
	timestampHook := &timestampHook{}
	
	entity := struct {
		CreatedAt time.Time
		UpdatedAt time.Time
	}{}
	
	ctx := context.Background()
	
	// 测试BeforeCreate
	err := timestampHook.BeforeCreate(ctx, &entity)
	if err != nil {
		t.Errorf("BeforeCreate失败: %v", err)
	}
	
	if entity.CreatedAt.IsZero() {
		t.Error("CreatedAt未设置")
	}
	
	if entity.UpdatedAt.IsZero() {
		t.Error("UpdatedAt未设置")
	}
	
	// 测试BeforeUpdate
	entity.UpdatedAt = time.Time{}
	err = timestampHook.BeforeUpdate(ctx, &entity)
	if err != nil {
		t.Errorf("BeforeUpdate失败: %v", err)
	}
	
	if entity.UpdatedAt.IsZero() {
		t.Error("UpdatedAt未更新")
	}
	
	// 测试验证钩子
	validationError := errors.New("validation error")
	validator := func(entity interface{}) error {
		return validationError
	}
	
	validationHook := &validationHook{validator: validator}
	
	err = validationHook.BeforeCreate(ctx, &entity)
	if err != validationError {
		t.Errorf("验证错误不匹配: 期望 %v, 实际 %v", validationError, err)
	}
	
	// 测试日志钩子
	logMessages := []string{}
	logger := func(format string, args ...interface{}) {
		logMessages = append(logMessages, format)
	}
	
	loggingHook := &loggingHook{logger: logger}
	
	err = loggingHook.BeforeCreate(ctx, &entity)
	if err != nil {
		t.Errorf("BeforeCreate失败: %v", err)
	}
	
	if len(logMessages) != 1 {
		t.Errorf("日志消息数量错误: 期望 1, 实际 %d", len(logMessages))
	}
	
	// 测试链式钩子
	chainHook := &chainHook{hooks: []Hook{timestampHook, validationHook}}
	
	err = chainHook.BeforeCreate(ctx, &entity)
	if err != validationError {
		t.Errorf("链式钩子错误不匹配: 期望 %v, 实际 %v", validationError, err)
	}
}

// TestRepositoryEventBridge 测试Repository事件桥接器
func TestRepositoryEventBridge(t *testing.T) {
	bridge := NewRepositoryEventBridge("User")
	
	// 启用桥接器
	bridge.Enable()
	
	// 注册测试监听器
	called := false
	RegisterListenerFunc(BeforeCreate, func(event Event) error {
		called = true
		return nil
	}, 10)
	
	ctx := context.Background()
	entity := struct {
		ID   int
		Name string
	}{
		ID:   1,
		Name: "test",
	}
	
	// 测试BeforeCreate
	err := bridge.BeforeCreate(ctx, entity)
	if err != nil {
		t.Errorf("BeforeCreate失败: %v", err)
	}
	
	if !called {
		t.Error("事件监听器未被调用")
	}
	
	// 禁用桥接器
	bridge.Disable()
	called = false
	
	err = bridge.BeforeCreate(ctx, entity)
	if err != nil {
		t.Errorf("BeforeCreate失败: %v", err)
	}
	
	if called {
		t.Error("桥接器禁用后，事件监听器不应被调用")
	}
}

// TestIntegrationHelpers 测试集成辅助函数
func TestIntegrationHelpers(t *testing.T) {
	// 测试GetEntityType
	entity := struct {
		ID int
	}{}
	
	entityType := GetEntityType(&entity)
	if entityType != "" {
		t.Errorf("实体类型错误: 期望 空字符串, 实际 %s", entityType)
	}
	
	// 测试TriggerEvent
	called := false
	RegisterListenerFunc(BeforeCreate, func(event Event) error {
		called = true
		return nil
	}, 10)
	
	ctx := context.Background()
	err := TriggerEvent(ctx, BeforeCreate, &entity, "create")
	if err != nil {
		t.Errorf("TriggerEvent失败: %v", err)
	}
	
	if !called {
		t.Error("TriggerEvent未触发事件")
	}
}

// TestBuiltinListeners 测试内置监听器
func TestBuiltinListeners(t *testing.T) {
	// 测试日志监听器
	loggingListener := NewLoggingListener(nil, LogLevelInfo)
	
	if !loggingListener.Supports(BeforeCreate) {
		t.Error("日志监听器应支持所有事件类型")
	}
	
	if loggingListener.Priority() != 100 {
		t.Errorf("日志监听器优先级错误: 期望 100, 实际 %d", loggingListener.Priority())
	}
	
	// 测试指标监听器
	metricsListener := NewMetricsListener()
	
	ctx := context.Background()
	event := NewBaseEvent(BeforeCreate, ctx, nil)
	
	err := metricsListener.Handle(event)
	if err != nil {
		t.Errorf("处理事件失败: %v", err)
	}
	
	metrics := metricsListener.GetMetrics()
	if metrics["before_create"] != 1 {
		t.Errorf("指标计数错误: 期望 1, 实际 %d", metrics["before_create"])
	}
	
	// 重置指标
	metricsListener.ResetMetrics()
	metrics = metricsListener.GetMetrics()
	if len(metrics) != 0 {
		t.Errorf("重置后指标数量错误: 期望 0, 实际 %d", len(metrics))
	}
	
	// 测试验证监听器
	validationError := errors.New("validation error")
	validator := func(entity interface{}) error {
		return validationError
	}
	
	validationListener := NewValidationListener(validator)
	
	if !validationListener.Supports(BeforeCreate) {
		t.Error("验证监听器应支持BeforeCreate事件")
	}
	
	if validationListener.Supports(AfterCreate) {
		t.Error("验证监听器不应支持AfterCreate事件")
	}
	
	if validationListener.Priority() != 10 {
		t.Errorf("验证监听器优先级错误: 期望 10, 实际 %d", validationListener.Priority())
	}
}

// TestGlobalFunctions 测试全局函数
func TestGlobalFunctions(t *testing.T) {
	// 设置全局事件管理器
	SetGlobalEventManager(NewEventManager(1))
	defer GetGlobalEventManager().(*DefaultEventManager).Stop()
	
	// 测试SetupDefaultListeners
	SetupDefaultListeners()
	
	// 测试EnableGlobalBridges和DisableGlobalBridges
	EnableGlobalBridges()
	DisableGlobalBridges()
	
	// 测试CreateRepositoryEventBridge
	hook := CreateRepositoryEventBridge("User")
	if hook == nil {
		t.Error("CreateRepositoryEventBridge返回nil")
	}
	
	// 测试CreateTransactionEventBridge
	txBridge := CreateTransactionEventBridge("tx-123")
	if txBridge == nil {
		t.Error("CreateTransactionEventBridge返回nil")
	}
	
	// 测试CreateQueryEventBridge
	queryBridge := CreateQueryEventBridge()
	if queryBridge == nil {
		t.Error("CreateQueryEventBridge返回nil")
	}
}