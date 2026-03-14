// Package concurrent 提供并发控制和事务工具。
package concurrent

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// OptimisticLockError 乐观锁错误
var OptimisticLockError = errors.New("乐观锁冲突：数据已被其他事务修改")

// LockMode 锁模式
type LockMode string

const (
	// LockModeForUpdate 排他锁（FOR UPDATE）
	LockModeForUpdate LockMode = "FOR UPDATE"

	// LockModeForShare 共享锁（FOR SHARE / LOCK IN SHARE MODE）
	LockModeForShare LockMode = "FOR SHARE"

	// LockModeNoWait 不等待锁（NOWAIT）
	LockModeNoWait LockMode = "NOWAIT"

	// LockModeSkipLocked 跳过已锁定的行（SKIP LOCKED）
	LockModeSkipLocked LockMode = "SKIP LOCKED"
)

// VersionField 版本字段配置
type VersionField struct {
	// Name 字段名
	Name string

	// Type 字段类型（int, uint, time.Time等）
	Type string

	// InitialValue 初始值
	InitialValue interface{}

	// IncrementBy 每次递增的值
	IncrementBy interface{}
}

// OptimisticLockConfig 乐观锁配置
type OptimisticLockConfig struct {
	// VersionField 版本字段配置
	VersionField VersionField

	// CheckOnUpdate 更新时是否检查版本
	CheckOnUpdate bool

	// CheckOnDelete 删除时是否检查版本
	CheckOnDelete bool

	// AutoIncrement 是否自动递增版本
	AutoIncrement bool
}

// PessimisticLockConfig 悲观锁配置
type PessimisticLockConfig struct {
	// Mode 锁模式
	Mode LockMode

	// Timeout 锁等待超时时间（秒）
	Timeout int

	// SkipLocked 是否跳过已锁定的行
	SkipLocked bool

	// NoWait 是否不等待锁
	NoWait bool
}

// RetryConfig 重试配置
type RetryConfig struct {
	// MaxAttempts 最大重试次数
	MaxAttempts int

	// InitialDelay 初始延迟时间
	InitialDelay time.Duration

	// MaxDelay 最大延迟时间
	MaxDelay time.Duration

	// Multiplier 延迟倍数
	Multiplier float64

	// RetryOnOptimisticLock 是否在乐观锁冲突时重试
	RetryOnOptimisticLock bool

	// RetryOnDeadlock 是否在死锁时重试
	RetryOnDeadlock bool
}

// LockManager 锁管理器接口
type LockManager interface {
	// ApplyOptimisticLock 应用乐观锁
	// entity 实体对象
	// expectedVersion 期望的版本号
	ApplyOptimisticLock(ctx context.Context, entity interface{}, expectedVersion interface{}) error

	// CheckAndIncrementVersion 检查并递增版本号
	// entity 实体对象
	// currentVersion 当前版本号
	CheckAndIncrementVersion(ctx context.Context, entity interface{}, currentVersion interface{}) (interface{}, error)

	// HasVersionField 检查实体是否有版本字段
	HasVersionField(entity interface{}) (bool, *VersionField)

	// GetVersionValue 获取实体的版本值
	GetVersionValue(entity interface{}) (interface{}, error)

	// SetVersionValue 设置实体的版本值
	SetVersionValue(entity interface{}, version interface{}) error
}

// PessimisticLockManager 悲观锁管理器接口
type PessimisticLockManager interface {
	// ApplyLock 应用悲观锁
	// 返回带锁的查询语句
	ApplyLock(sql string, config PessimisticLockConfig) string

	// WithLock 为查询构建器添加锁
	WithLock(qb interface{}, config PessimisticLockConfig) error

	// ValidateLockConfig 验证锁配置
	ValidateLockConfig(config PessimisticLockConfig) error
}

// RetryManager 重试管理器接口
type RetryManager interface {
	// ExecuteWithRetry 带重试执行操作
	ExecuteWithRetry(ctx context.Context, fn func() error, config RetryConfig) error

	// ExecuteTxWithRetry 带重试执行事务操作
	ExecuteTxWithRetry(ctx context.Context, tx *sql.Tx, fn func() error, config RetryConfig) error

	// ShouldRetry 判断是否应该重试
	ShouldRetry(err error, config RetryConfig) bool

	// CalculateDelay 计算重试延迟
	CalculateDelay(attempt int, config RetryConfig) time.Duration
}

// ConcurrentManager 并发管理器接口（统一入口）
type ConcurrentManager interface {
	// OptimisticLock 乐观锁管理器
	OptimisticLock() LockManager

	// PessimisticLock 悲观锁管理器
	PessimisticLock() PessimisticLockManager

	// Retry 重试管理器
	Retry() RetryManager

	// Configure 配置并发控制
	Configure(config ConcurrentConfig) error

	// DefaultConfig 获取默认配置
	DefaultConfig() ConcurrentConfig
}

// ConcurrentConfig 并发控制配置
type ConcurrentConfig struct {
	// OptimisticLock 乐观锁配置
	OptimisticLock OptimisticLockConfig

	// PessimisticLock 悲观锁配置
	PessimisticLock PessimisticLockConfig

	// Retry 重试配置
	Retry RetryConfig

	// Enabled 是否启用并发控制
	Enabled bool
}

// Helper functions

// IsOptimisticLockError 检查是否为乐观锁错误
func IsOptimisticLockError(err error) bool {
	return errors.Is(err, OptimisticLockError)
}

// DefaultConcurrentConfig 默认并发控制配置
func DefaultConcurrentConfig() ConcurrentConfig {
	return ConcurrentConfig{
		Enabled: true,
		OptimisticLock: OptimisticLockConfig{
			VersionField: VersionField{
				Name:         "Version",
				Type:         "int",
				InitialValue: 1,
				IncrementBy:  1,
			},
			CheckOnUpdate: true,
			CheckOnDelete: false,
			AutoIncrement: true,
		},
		PessimisticLock: PessimisticLockConfig{
			Mode:       LockModeForUpdate,
			Timeout:    10,
			SkipLocked: false,
			NoWait:     false,
		},
		Retry: RetryConfig{
			MaxAttempts:           3,
			InitialDelay:          100 * time.Millisecond,
			MaxDelay:              2 * time.Second,
			Multiplier:            2.0,
			RetryOnOptimisticLock: true,
			RetryOnDeadlock:       true,
		},
	}
}

// NewConcurrentManager 创建并发管理器
func NewConcurrentManager() ConcurrentManager {
	return &defaultConcurrentManager{
		optimisticLock:  &defaultLockManager{},
		pessimisticLock: &defaultPessimisticLockManager{},
		retry:           &defaultRetryManager{},
		config:          DefaultConcurrentConfig(),
	}
}

// defaultConcurrentManager 默认并发管理器实现
type defaultConcurrentManager struct {
	optimisticLock  LockManager
	pessimisticLock PessimisticLockManager
	retry           RetryManager
	config          ConcurrentConfig
}

func (m *defaultConcurrentManager) OptimisticLock() LockManager {
	return m.optimisticLock
}

func (m *defaultConcurrentManager) PessimisticLock() PessimisticLockManager {
	return m.pessimisticLock
}

func (m *defaultConcurrentManager) Retry() RetryManager {
	return m.retry
}

func (m *defaultConcurrentManager) Configure(config ConcurrentConfig) error {
	m.config = config
	return nil
}

func (m *defaultConcurrentManager) DefaultConfig() ConcurrentConfig {
	return m.config
}

// defaultLockManager 默认锁管理器实现
type defaultLockManager struct{}

func (m *defaultLockManager) ApplyOptimisticLock(ctx context.Context, entity interface{}, expectedVersion interface{}) error {
	hasVersion, _ := m.HasVersionField(entity)
	if !hasVersion {
		return nil
	}

	currentVersion, err := m.GetVersionValue(entity)
	if err != nil {
		return fmt.Errorf("获取版本值失败: %w", err)
	}

	if !reflect.DeepEqual(currentVersion, expectedVersion) {
		return OptimisticLockError
	}

	return nil
}

func (m *defaultLockManager) CheckAndIncrementVersion(ctx context.Context, entity interface{}, currentVersion interface{}) (interface{}, error) {
	hasVersion, versionField := m.HasVersionField(entity)
	if !hasVersion {
		return nil, nil
	}

	// 计算新版本值
	newVersion, err := incrementVersion(currentVersion, versionField.IncrementBy)
	if err != nil {
		return nil, fmt.Errorf("递增版本失败: %w", err)
	}

	// 设置新版本值
	if err := m.SetVersionValue(entity, newVersion); err != nil {
		return nil, fmt.Errorf("设置版本值失败: %w", err)
	}

	return newVersion, nil
}

func (m *defaultLockManager) HasVersionField(entity interface{}) (bool, *VersionField) {
	val := reflect.ValueOf(entity)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return false, nil
	}

	// 检查Version字段
	versionField := val.FieldByName("Version")
	if versionField.IsValid() && versionField.CanSet() {
		return true, &VersionField{
			Name:         "Version",
			Type:         versionField.Type().String(),
			InitialValue: 1,
			IncrementBy:  1,
		}
	}

	// 检查其他可能的版本字段名
	possibleNames := []string{"Version", "version", "Revision", "revision", "RowVersion", "rowVersion"}
	for _, name := range possibleNames {
		field := val.FieldByName(name)
		if field.IsValid() && field.CanSet() {
			return true, &VersionField{
				Name:         name,
				Type:         field.Type().String(),
				InitialValue: 1,
				IncrementBy:  1,
			}
		}
	}

	return false, nil
}

func (m *defaultLockManager) GetVersionValue(entity interface{}) (interface{}, error) {
	val := reflect.ValueOf(entity)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return nil, errors.New("实体必须是结构体")
	}

	// 尝试获取Version字段
	field := val.FieldByName("Version")
	if !field.IsValid() {
		// 尝试其他可能的字段名
		possibleNames := []string{"Version", "version", "Revision", "revision", "RowVersion", "rowVersion"}
		for _, name := range possibleNames {
			field = val.FieldByName(name)
			if field.IsValid() {
				break
			}
		}
	}

	if !field.IsValid() {
		return nil, errors.New("未找到版本字段")
	}

	return field.Interface(), nil
}

func (m *defaultLockManager) SetVersionValue(entity interface{}, version interface{}) error {
	val := reflect.ValueOf(entity)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return errors.New("实体必须是结构体")
	}

	// 尝试设置Version字段
	field := val.FieldByName("Version")
	if !field.IsValid() {
		// 尝试其他可能的字段名
		possibleNames := []string{"Version", "version", "Revision", "revision", "RowVersion", "rowVersion"}
		for _, name := range possibleNames {
			field = val.FieldByName(name)
			if field.IsValid() {
				break
			}
		}
	}

	if !field.IsValid() {
		return errors.New("未找到版本字段")
	}

	if !field.CanSet() {
		return errors.New("版本字段不可设置")
	}

	// 设置字段值
	field.Set(reflect.ValueOf(version))
	return nil
}

// defaultPessimisticLockManager 默认悲观锁管理器实现
type defaultPessimisticLockManager struct{}

func (m *defaultPessimisticLockManager) ApplyLock(sql string, config PessimisticLockConfig) string {
	if config.Mode == "" {
		return sql
	}

	lockClause := string(config.Mode)

	if config.Timeout > 0 {
		lockClause += fmt.Sprintf(" WAIT %d", config.Timeout)
	}

	if config.NoWait {
		lockClause += " NOWAIT"
	}

	if config.SkipLocked {
		lockClause += " SKIP LOCKED"
	}

	return sql + " " + lockClause
}

func (m *defaultPessimisticLockManager) WithLock(qb interface{}, config PessimisticLockConfig) error {
	// 这里需要根据具体的查询构建器类型来实现
	// 目前先返回未实现错误
	return errors.New("WithLock方法需要具体查询构建器支持")
}

func (m *defaultPessimisticLockManager) ValidateLockConfig(config PessimisticLockConfig) error {
	if config.Mode == "" {
		return errors.New("锁模式不能为空")
	}

	validModes := []LockMode{LockModeForUpdate, LockModeForShare, LockModeNoWait, LockModeSkipLocked}
	valid := false
	for _, mode := range validModes {
		if config.Mode == mode {
			valid = true
			break
		}
	}

	if !valid {
		return fmt.Errorf("无效的锁模式: %s", config.Mode)
	}

	if config.Timeout < 0 {
		return errors.New("锁超时时间不能为负数")
	}

	return nil
}

// defaultRetryManager 默认重试管理器实现
type defaultRetryManager struct{}

func (m *defaultRetryManager) ExecuteWithRetry(ctx context.Context, fn func() error, config RetryConfig) error {
	var lastErr error

	for attempt := 0; attempt < config.MaxAttempts; attempt++ {
		if attempt > 0 {
			delay := m.CalculateDelay(attempt, config)
			select {
			case <-time.After(delay):
				// 继续执行
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		if !m.ShouldRetry(err, config) {
			return err
		}
	}

	return fmt.Errorf("重试 %d 次后失败: %w", config.MaxAttempts, lastErr)
}

func (m *defaultRetryManager) ExecuteTxWithRetry(ctx context.Context, tx *sql.Tx, fn func() error, config RetryConfig) error {
	return m.ExecuteWithRetry(ctx, fn, config)
}

func (m *defaultRetryManager) ShouldRetry(err error, config RetryConfig) bool {
	if err == nil {
		return false
	}

	// 检查乐观锁错误
	if config.RetryOnOptimisticLock && IsOptimisticLockError(err) {
		return true
	}

	// 检查死锁错误（这里简化处理，实际应该检查具体的数据库错误码）
	errStr := err.Error()
	if config.RetryOnDeadlock && (strings.Contains(errStr, "deadlock") || strings.Contains(errStr, "Deadlock")) {
		return true
	}

	return false
}

func (m *defaultRetryManager) CalculateDelay(attempt int, config RetryConfig) time.Duration {
	if attempt <= 0 {
		return 0
	}

	delay := config.InitialDelay
	for i := 1; i < attempt; i++ {
		delay = time.Duration(float64(delay) * config.Multiplier)
		if delay > config.MaxDelay {
			delay = config.MaxDelay
			break
		}
	}

	return delay
}

// Helper functions

// incrementVersion 递增版本值
func incrementVersion(current interface{}, increment interface{}) (interface{}, error) {
	switch v := current.(type) {
	case int:
		inc, ok := increment.(int)
		if !ok {
			return nil, errors.New("递增值类型不匹配")
		}
		return v + inc, nil
	case int32:
		inc, ok := increment.(int32)
		if !ok {
			return nil, errors.New("递增值类型不匹配")
		}
		return v + inc, nil
	case int64:
		inc, ok := increment.(int64)
		if !ok {
			return nil, errors.New("递增值类型不匹配")
		}
		return v + inc, nil
	case uint:
		inc, ok := increment.(uint)
		if !ok {
			return nil, errors.New("递增值类型不匹配")
		}
		return v + inc, nil
	case uint32:
		inc, ok := increment.(uint32)
		if !ok {
			return nil, errors.New("递增值类型不匹配")
		}
		return v + inc, nil
	case uint64:
		inc, ok := increment.(uint64)
		if !ok {
			return nil, errors.New("递增值类型不匹配")
		}
		return v + inc, nil
	case time.Time:
		inc, ok := increment.(time.Duration)
		if !ok {
			return nil, errors.New("递增值类型不匹配")
		}
		return v.Add(inc), nil
	default:
		return nil, fmt.Errorf("不支持的版本类型: %T", current)
	}
}

// GetVersionFieldName 获取版本字段名（从实体标签解析）
func GetVersionFieldName(entity interface{}) string {
	// TODO: 实现从结构体标签解析版本字段名
	// 例如：`orm:"version"` 或 `gorm:"version"`
	return "Version"
}

// IsDeadlockError 检查是否为死锁错误
func IsDeadlockError(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()
	return strings.Contains(errStr, "deadlock") || strings.Contains(errStr, "Deadlock")
}

// strings包需要导入
var _ = strings.Contains
