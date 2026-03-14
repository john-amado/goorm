package concurrent

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestOptimisticLockError 测试乐观锁错误
func TestOptimisticLockError(t *testing.T) {
	if !IsOptimisticLockError(OptimisticLockError) {
		t.Error("IsOptimisticLockError应返回true")
	}

	if IsOptimisticLockError(errors.New("其他错误")) {
		t.Error("IsOptimisticLockError应返回false")
	}
}

// TestLockModes 测试锁模式
func TestLockModes(t *testing.T) {
	if LockModeForUpdate != "FOR UPDATE" {
		t.Errorf("LockModeForUpdate值错误: %s", LockModeForUpdate)
	}

	if LockModeForShare != "FOR SHARE" {
		t.Errorf("LockModeForShare值错误: %s", LockModeForShare)
	}

	if LockModeNoWait != "NOWAIT" {
		t.Errorf("LockModeNoWait值错误: %s", LockModeNoWait)
	}

	if LockModeSkipLocked != "SKIP LOCKED" {
		t.Errorf("LockModeSkipLocked值错误: %s", LockModeSkipLocked)
	}
}

// TestVersionField 测试版本字段
func TestVersionField(t *testing.T) {
	field := VersionField{
		Name:         "Version",
		Type:         "int",
		InitialValue: 1,
		IncrementBy:  1,
	}

	if field.Name != "Version" {
		t.Errorf("字段名错误: %s", field.Name)
	}

	if field.Type != "int" {
		t.Errorf("字段类型错误: %s", field.Type)
	}

	if field.InitialValue != 1 {
		t.Errorf("初始值错误: %v", field.InitialValue)
	}

	if field.IncrementBy != 1 {
		t.Errorf("递增值错误: %v", field.IncrementBy)
	}
}

// TestOptimisticLockConfig 测试乐观锁配置
func TestOptimisticLockConfig(t *testing.T) {
	config := OptimisticLockConfig{
		VersionField: VersionField{
			Name:         "Version",
			Type:         "int",
			InitialValue: 1,
			IncrementBy:  1,
		},
		CheckOnUpdate: true,
		CheckOnDelete: false,
		AutoIncrement: true,
	}

	if !config.CheckOnUpdate {
		t.Error("CheckOnUpdate应为true")
	}

	if config.CheckOnDelete {
		t.Error("CheckOnDelete应为false")
	}

	if !config.AutoIncrement {
		t.Error("AutoIncrement应为true")
	}
}

// TestPessimisticLockConfig 测试悲观锁配置
func TestPessimisticLockConfig(t *testing.T) {
	config := PessimisticLockConfig{
		Mode:       LockModeForUpdate,
		Timeout:    10,
		SkipLocked: false,
		NoWait:     false,
	}

	if config.Mode != LockModeForUpdate {
		t.Errorf("锁模式错误: %s", config.Mode)
	}

	if config.Timeout != 10 {
		t.Errorf("超时时间错误: %d", config.Timeout)
	}

	if config.SkipLocked {
		t.Error("SkipLocked应为false")
	}

	if config.NoWait {
		t.Error("NoWait应为false")
	}
}

// TestRetryConfig 测试重试配置
func TestRetryConfig(t *testing.T) {
	config := RetryConfig{
		MaxAttempts:           3,
		InitialDelay:          100 * time.Millisecond,
		MaxDelay:              2 * time.Second,
		Multiplier:            2.0,
		RetryOnOptimisticLock: true,
		RetryOnDeadlock:       true,
	}

	if config.MaxAttempts != 3 {
		t.Errorf("最大重试次数错误: %d", config.MaxAttempts)
	}

	if config.InitialDelay != 100*time.Millisecond {
		t.Errorf("初始延迟错误: %v", config.InitialDelay)
	}

	if config.MaxDelay != 2*time.Second {
		t.Errorf("最大延迟错误: %v", config.MaxDelay)
	}

	if config.Multiplier != 2.0 {
		t.Errorf("倍数错误: %f", config.Multiplier)
	}

	if !config.RetryOnOptimisticLock {
		t.Error("RetryOnOptimisticLock应为true")
	}

	if !config.RetryOnDeadlock {
		t.Error("RetryOnDeadlock应为true")
	}
}

// TestConcurrentConfig 测试并发控制配置
func TestConcurrentConfig(t *testing.T) {
	config := DefaultConcurrentConfig()

	if !config.Enabled {
		t.Error("默认配置应启用并发控制")
	}

	if config.OptimisticLock.VersionField.Name != "Version" {
		t.Errorf("乐观锁版本字段名错误: %s", config.OptimisticLock.VersionField.Name)
	}

	if config.PessimisticLock.Mode != LockModeForUpdate {
		t.Errorf("悲观锁模式错误: %s", config.PessimisticLock.Mode)
	}

	if config.Retry.MaxAttempts != 3 {
		t.Errorf("重试次数错误: %d", config.Retry.MaxAttempts)
	}
}

// TestNewConcurrentManager 测试创建并发管理器
func TestNewConcurrentManager(t *testing.T) {
	manager := NewConcurrentManager()

	if manager == nil {
		t.Fatal("并发管理器创建失败")
	}

	if manager.OptimisticLock() == nil {
		t.Error("乐观锁管理器为空")
	}

	if manager.PessimisticLock() == nil {
		t.Error("悲观锁管理器为空")
	}

	if manager.Retry() == nil {
		t.Error("重试管理器为空")
	}

	config := manager.DefaultConfig()
	if !config.Enabled {
		t.Error("默认配置应启用并发控制")
	}
}

// TestDefaultLockManager 测试默认锁管理器
func TestDefaultLockManager(t *testing.T) {
	manager := &defaultLockManager{}

	// 测试没有版本字段的实体
	entity := struct {
		Name string
	}{
		Name: "test",
	}

	hasVersion, versionField := manager.HasVersionField(&entity)
	if hasVersion {
		t.Error("没有版本字段的实体应返回false")
	}

	if versionField != nil {
		t.Error("没有版本字段的实体应返回nil")
	}

	// 测试有版本字段的实体
	versionedEntity := struct {
		Name    string
		Version int
	}{
		Name:    "test",
		Version: 1,
	}

	hasVersion, versionField = manager.HasVersionField(&versionedEntity)
	if !hasVersion {
		t.Error("有版本字段的实体应返回true")
	}

	if versionField == nil {
		t.Fatal("版本字段配置为空")
	}

	if versionField.Name != "Version" {
		t.Errorf("版本字段名错误: %s", versionField.Name)
	}

	// 测试获取版本值
	version, err := manager.GetVersionValue(&versionedEntity)
	if err != nil {
		t.Fatalf("获取版本值失败: %v", err)
	}

	if version != 1 {
		t.Errorf("版本值错误: %v", version)
	}

	// 测试设置版本值
	err = manager.SetVersionValue(&versionedEntity, 2)
	if err != nil {
		t.Fatalf("设置版本值失败: %v", err)
	}

	version, err = manager.GetVersionValue(&versionedEntity)
	if err != nil {
		t.Fatalf("获取版本值失败: %v", err)
	}

	if version != 2 {
		t.Errorf("设置后的版本值错误: %v", version)
	}

	// 测试应用乐观锁
	ctx := context.Background()
	err = manager.ApplyOptimisticLock(ctx, &versionedEntity, 2)
	if err != nil {
		t.Errorf("应用乐观锁失败: %v", err)
	}

	// 测试乐观锁冲突
	err = manager.ApplyOptimisticLock(ctx, &versionedEntity, 1)
	if err == nil {
		t.Error("期望乐观锁冲突错误")
	}

	if !IsOptimisticLockError(err) {
		t.Error("错误应为乐观锁错误")
	}

	// 测试检查并递增版本
	newVersion, err := manager.CheckAndIncrementVersion(ctx, &versionedEntity, 2)
	if err != nil {
		t.Fatalf("检查并递增版本失败: %v", err)
	}

	if newVersion != 3 {
		t.Errorf("新版本值错误: %v", newVersion)
	}

	version, err = manager.GetVersionValue(&versionedEntity)
	if err != nil {
		t.Fatalf("获取版本值失败: %v", err)
	}

	if version != 3 {
		t.Errorf("递增后的版本值错误: %v", version)
	}
}

// TestDefaultPessimisticLockManager 测试默认悲观锁管理器
func TestDefaultPessimisticLockManager(t *testing.T) {
	manager := &defaultPessimisticLockManager{}

	// 测试验证锁配置
	config := PessimisticLockConfig{
		Mode: LockModeForUpdate,
	}

	err := manager.ValidateLockConfig(config)
	if err != nil {
		t.Errorf("验证锁配置失败: %v", err)
	}

	// 测试无效锁配置
	invalidConfig := PessimisticLockConfig{
		Mode: "INVALID_MODE",
	}

	err = manager.ValidateLockConfig(invalidConfig)
	if err == nil {
		t.Error("期望验证失败")
	}

	// 测试应用锁
	sql := "SELECT * FROM users"
	lockedSQL := manager.ApplyLock(sql, config)
	if lockedSQL != "SELECT * FROM users FOR UPDATE" {
		t.Errorf("应用锁后的SQL错误: %s", lockedSQL)
	}

	// 测试带超时的锁
	configWithTimeout := PessimisticLockConfig{
		Mode:    LockModeForUpdate,
		Timeout: 10,
	}

	lockedSQL = manager.ApplyLock(sql, configWithTimeout)
	if lockedSQL != "SELECT * FROM users FOR UPDATE WAIT 10" {
		t.Errorf("带超时的锁SQL错误: %s", lockedSQL)
	}

	// 测试带NOWAIT的锁
	configWithNoWait := PessimisticLockConfig{
		Mode:   LockModeForUpdate,
		NoWait: true,
	}

	lockedSQL = manager.ApplyLock(sql, configWithNoWait)
	if lockedSQL != "SELECT * FROM users FOR UPDATE NOWAIT" {
		t.Errorf("带NOWAIT的锁SQL错误: %s", lockedSQL)
	}

	// 测试带SKIP LOCKED的锁
	configWithSkipLocked := PessimisticLockConfig{
		Mode:       LockModeForUpdate,
		SkipLocked: true,
	}

	lockedSQL = manager.ApplyLock(sql, configWithSkipLocked)
	if lockedSQL != "SELECT * FROM users FOR UPDATE SKIP LOCKED" {
		t.Errorf("带SKIP LOCKED的锁SQL错误: %s", lockedSQL)
	}

	// 测试所有选项组合
	configAll := PessimisticLockConfig{
		Mode:       LockModeForUpdate,
		Timeout:    5,
		NoWait:     true,
		SkipLocked: true,
	}

	lockedSQL = manager.ApplyLock(sql, configAll)
	expected := "SELECT * FROM users FOR UPDATE WAIT 5 NOWAIT SKIP LOCKED"
	if lockedSQL != expected {
		t.Errorf("组合锁SQL错误: %s, 期望: %s", lockedSQL, expected)
	}
}

// TestDefaultRetryManager 测试默认重试管理器
func TestDefaultRetryManager(t *testing.T) {
	manager := &defaultRetryManager{}

	// 测试计算延迟
	config := RetryConfig{
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     1 * time.Second,
		Multiplier:   2.0,
	}

	delay := manager.CalculateDelay(1, config)
	if delay != 100*time.Millisecond {
		t.Errorf("第一次重试延迟错误: %v", delay)
	}

	delay = manager.CalculateDelay(2, config)
	if delay != 200*time.Millisecond {
		t.Errorf("第二次重试延迟错误: %v", delay)
	}

	delay = manager.CalculateDelay(3, config)
	if delay != 400*time.Millisecond {
		t.Errorf("第三次重试延迟错误: %v", delay)
	}

	// 测试超过最大延迟
	delay = manager.CalculateDelay(10, config)
	if delay > config.MaxDelay {
		t.Errorf("延迟超过最大值: %v > %v", delay, config.MaxDelay)
	}

	// 测试是否应该重试
	retryConfig := RetryConfig{
		RetryOnOptimisticLock: true,
		RetryOnDeadlock:       true,
	}

	if !manager.ShouldRetry(OptimisticLockError, retryConfig) {
		t.Error("乐观锁错误应重试")
	}

	deadlockError := errors.New("deadlock detected")
	if !manager.ShouldRetry(deadlockError, retryConfig) {
		t.Error("死锁错误应重试")
	}

	otherError := errors.New("other error")
	if manager.ShouldRetry(otherError, retryConfig) {
		t.Error("其他错误不应重试")
	}

	// 测试禁用重试
	noRetryConfig := RetryConfig{
		RetryOnOptimisticLock: false,
		RetryOnDeadlock:       false,
	}

	if manager.ShouldRetry(OptimisticLockError, noRetryConfig) {
		t.Error("禁用后乐观锁错误不应重试")
	}

	if manager.ShouldRetry(deadlockError, noRetryConfig) {
		t.Error("禁用后死锁错误不应重试")
	}

	// 测试带重试执行
	ctx := context.Background()
	attempts := 0
	retryConfig.MaxAttempts = 3
	retryConfig.InitialDelay = 10 * time.Millisecond

	err := manager.ExecuteWithRetry(ctx, func() error {
		attempts++
		if attempts < 3 {
			return OptimisticLockError
		}
		return nil
	}, retryConfig)

	if err != nil {
		t.Errorf("带重试执行失败: %v", err)
	}

	if attempts != 3 {
		t.Errorf("执行次数错误: %d, 期望: 3", attempts)
	}

	// 测试重试次数用尽
	attempts = 0
	retryConfig.MaxAttempts = 2

	err = manager.ExecuteWithRetry(ctx, func() error {
		attempts++
		return OptimisticLockError
	}, retryConfig)

	if err == nil {
		t.Error("期望重试次数用尽错误")
	}

	if attempts != 2 {
		t.Errorf("执行次数错误: %d, 期望: 2", attempts)
	}
}

// TestOptimisticLockHook 测试乐观锁钩子
func TestOptimisticLockHook(t *testing.T) {
	lockManager := &defaultLockManager{}
	config := OptimisticLockConfig{
		VersionField: VersionField{
			Name:         "Version",
			Type:         "int",
			InitialValue: 1,
			IncrementBy:  1,
		},
		CheckOnUpdate: true,
		CheckOnDelete: false,
		AutoIncrement: true,
	}

	hook := NewOptimisticLockHook(lockManager, config)

	// 测试BeforeCreate
	entity := struct {
		Name    string
		Version int
	}{
		Name: "test",
	}

	ctx := context.Background()
	err := hook.BeforeCreate(ctx, &entity)
	if err != nil {
		t.Errorf("BeforeCreate失败: %v", err)
	}

	if entity.Version != 1 {
		t.Errorf("创建后版本值错误: %d", entity.Version)
	}

	// 测试BeforeUpdate（不检查版本，因为钩子无法访问数据库）
	entity.Version = 2
	err = hook.BeforeUpdate(ctx, &entity)
	if err != nil {
		t.Errorf("BeforeUpdate失败: %v", err)
	}

	// 测试BeforeDelete
	err = hook.BeforeDelete(ctx, &entity)
	if err != nil {
		t.Errorf("BeforeDelete失败: %v", err)
	}

	// 测试其他钩子方法（应无操作）
	err = hook.AfterCreate(ctx, &entity)
	if err != nil {
		t.Errorf("AfterCreate失败: %v", err)
	}

	err = hook.AfterUpdate(ctx, &entity)
	if err != nil {
		t.Errorf("AfterUpdate失败: %v", err)
	}

	err = hook.AfterDelete(ctx, &entity)
	if err != nil {
		t.Errorf("AfterDelete失败: %v", err)
	}

	err = hook.AfterFind(ctx, &entity)
	if err != nil {
		t.Errorf("AfterFind失败: %v", err)
	}
}

// TestRepositoryRetryWrapper 测试Repository重试包装器
func TestRepositoryRetryWrapper(t *testing.T) {
	retryManager := &defaultRetryManager{}
	config := RetryConfig{
		MaxAttempts:           3,
		InitialDelay:          10 * time.Millisecond,
		MaxDelay:              100 * time.Millisecond,
		Multiplier:            2.0,
		RetryOnOptimisticLock: true,
		RetryOnDeadlock:       false,
	}

	wrapper := NewRepositoryRetryWrapper(retryManager, config)

	// 测试WrapUpdate
	attempts := 0
	updateFunc := func(ctx context.Context, entity interface{}) error {
		attempts++
		if attempts < 2 {
			return OptimisticLockError
		}
		return nil
	}

	wrappedUpdate := wrapper.WrapUpdate(updateFunc)

	ctx := context.Background()
	entity := struct{}{}
	err := wrappedUpdate(ctx, &entity)

	if err != nil {
		t.Errorf("包装的Update失败: %v", err)
	}

	if attempts != 2 {
		t.Errorf("执行次数错误: %d, 期望: 2", attempts)
	}

	// 测试WrapRepositoryOperation
	attempts = 0
	operation := func() error {
		attempts++
		if attempts < 3 {
			return OptimisticLockError
		}
		return nil
	}

	wrappedOperation := wrapper.WrapRepositoryOperation(operation)
	err = wrappedOperation()

	if err != nil {
		t.Errorf("包装的操作失败: %v", err)
	}

	if attempts != 3 {
		t.Errorf("执行次数错误: %d, 期望: 3", attempts)
	}
}

// TestHelperFunctions 测试辅助函数
func TestHelperFunctions(t *testing.T) {
	// 测试IsDeadlockError
	if IsDeadlockError(nil) {
		t.Error("nil不应是死锁错误")
	}

	if IsDeadlockError(errors.New("其他错误")) {
		t.Error("其他错误不应是死锁错误")
	}

	deadlockError := errors.New("deadlock detected")
	if !IsDeadlockError(deadlockError) {
		t.Error("死锁错误应被识别")
	}

	deadlockError2 := errors.New("Deadlock found")
	if !IsDeadlockError(deadlockError2) {
		t.Error("死锁错误应被识别（不同大小写）")
	}

	// 测试GetVersionFieldName
	entity := struct {
		Version int
	}{}

	fieldName := GetVersionFieldName(&entity)
	if fieldName != "Version" {
		t.Errorf("版本字段名错误: %s", fieldName)
	}

	// 测试incrementVersion函数（通过导出测试）
	// 这里间接测试，通过CheckAndIncrementVersion方法
}

// TestIntegration 测试集成功能
func TestIntegration(t *testing.T) {
	// 测试默认乐观锁钩子
	hook := WithOptimisticLock()
	if hook == nil {
		t.Error("默认乐观锁钩子创建失败")
	}

	// 测试默认重试包装器
	wrapper := DefaultRepositoryRetryWrapper
	if wrapper == nil {
		t.Error("默认重试包装器创建失败")
	}

	// 测试ExecuteWithOptimisticLockRetry
	attempts := 0
	ctx := context.Background()
	err := ExecuteWithOptimisticLockRetry(ctx, func() error {
		attempts++
		if attempts < 2 {
			return OptimisticLockError
		}
		return nil
	}, 3)

	if err != nil {
		t.Errorf("ExecuteWithOptimisticLockRetry失败: %v", err)
	}

	if attempts != 2 {
		t.Errorf("执行次数错误: %d, 期望: 2", attempts)
	}
}

// TestConcurrentManagerMethods 测试并发管理器方法
func TestConcurrentManagerMethods(t *testing.T) {
	manager := NewConcurrentManager()

	// 测试Configure方法
	config := ConcurrentConfig{
		Enabled: true,
		OptimisticLock: OptimisticLockConfig{
			VersionField: VersionField{
				Name:         "Revision",
				Type:         "int64",
				InitialValue: int64(0),
				IncrementBy:  int64(1),
			},
			CheckOnUpdate: true,
			CheckOnDelete: true,
			AutoIncrement: true,
		},
		PessimisticLock: PessimisticLockConfig{
			Mode:       LockModeForShare,
			Timeout:    30,
			SkipLocked: true,
			NoWait:     false,
		},
		Retry: RetryConfig{
			MaxAttempts:           5,
			InitialDelay:          50 * time.Millisecond,
			MaxDelay:              5 * time.Second,
			Multiplier:            1.5,
			RetryOnOptimisticLock: true,
			RetryOnDeadlock:       true,
		},
	}

	err := manager.Configure(config)
	if err != nil {
		t.Errorf("配置并发管理器失败: %v", err)
	}

	// 验证配置
	currentConfig := manager.DefaultConfig()
	if currentConfig.OptimisticLock.VersionField.Name != "Revision" {
		t.Errorf("配置后的版本字段名错误: %s", currentConfig.OptimisticLock.VersionField.Name)
	}

	if currentConfig.PessimisticLock.Mode != LockModeForShare {
		t.Errorf("配置后的锁模式错误: %s", currentConfig.PessimisticLock.Mode)
	}

	if currentConfig.Retry.MaxAttempts != 5 {
		t.Errorf("配置后的重试次数错误: %d", currentConfig.Retry.MaxAttempts)
	}
}
