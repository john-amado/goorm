package transaction

import (
	"context"
	"database/sql"
	"fmt"
)

// Propagation 事务传播行为
type Propagation int

const (
	// REQUIRED 如果当前存在事务，则加入该事务；如果当前没有事务，则创建一个新的事务
	REQUIRED Propagation = iota
	
	// REQUIRES_NEW 创建一个新的事务，如果当前存在事务，则挂起当前事务
	REQUIRES_NEW
	
	// NESTED 如果当前存在事务，则在嵌套事务内执行；如果当前没有事务，则与REQUIRED行为相同
	NESTED
	
	// SUPPORTS 如果当前存在事务，则加入该事务；如果当前没有事务，则以非事务方式执行
	SUPPORTS
	
	// NOT_SUPPORTED 以非事务方式执行操作，如果当前存在事务，则挂起当前事务
	NOT_SUPPORTED
	
	// NEVER 以非事务方式执行，如果当前存在事务，则抛出异常
	NEVER
	
	// MANDATORY 如果当前存在事务，则加入该事务；如果当前没有事务，则抛出异常
	MANDATORY
)

// Isolation 事务隔离级别
type Isolation int

const (
	// Default 使用数据库默认隔离级别
	Default Isolation = iota
	
	// ReadUncommitted 读未提交（最低隔离级别）
	ReadUncommitted
	
	// ReadCommitted 读已提交（大多数数据库默认级别）
	ReadCommitted
	
	// RepeatableRead 可重复读
	RepeatableRead
	
	// Serializable 可序列化（最高隔离级别）
	Serializable
)

// TransactionConfig 事务配置
type TransactionConfig struct {
	// Propagation 事务传播行为，默认为REQUIRED
	Propagation Propagation
	
	// Isolation 事务隔离级别，默认为数据库默认级别
	Isolation Isolation
	
	// ReadOnly 是否为只读事务
	ReadOnly bool
	
	// Timeout 事务超时时间（秒），0表示不超时
	Timeout int
}

// TransactionManager 事务管理器接口
type TransactionManager interface {
	// Begin 开始一个新事务
	Begin(ctx context.Context, opts ...*sql.TxOptions) (*Transaction, error)
	
	// Transaction 在事务中执行操作（自动提交/回滚）
	Transaction(ctx context.Context, fn func(tx *Transaction) error, opts ...*sql.TxOptions) error
	
	// GetCurrentTransaction 获取当前上下文中的事务
	GetCurrentTransaction(ctx context.Context) *Transaction
	
	// IsInTransaction 检查当前是否在事务中
	IsInTransaction(ctx context.Context) bool
	
	// WithPropagation 使用指定传播行为执行操作
	WithPropagation(ctx context.Context, propagation Propagation, fn func(tx *Transaction) error) error
}

// Transaction 事务对象
type Transaction struct {
	// Tx 底层数据库事务
	Tx *sql.Tx
	
	// Manager 事务管理器
	Manager TransactionManager
	
	// Config 事务配置
	Config TransactionConfig
	
	// Parent 父事务（用于嵌套事务）
	Parent *Transaction
	
	// Savepoints 保存点列表
	Savepoints []string
}

// Executor 事务执行器接口
type Executor interface {
	// ExecContext 在事务中执行SQL语句
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	
	// QueryContext 在事务中执行查询
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	
	// QueryRowContext 在事务中执行单行查询
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	
	// PrepareContext 在事务中准备SQL语句
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
}

// Transactional 声明式事务接口
type Transactional interface {
	// ExecuteInTransaction 在事务中执行方法
	ExecuteInTransaction(ctx context.Context, methodName string, args ...interface{}) (interface{}, error)
}

// DefaultTransactionManager 默认事务管理器实现
type DefaultTransactionManager struct {
	db *sql.DB
}

// NewTransactionManager 创建事务管理器
func NewTransactionManager(db *sql.DB) *DefaultTransactionManager {
	return &DefaultTransactionManager{
		db: db,
	}
}

// Begin 开始一个新事务
func (tm *DefaultTransactionManager) Begin(ctx context.Context, opts ...*sql.TxOptions) (*Transaction, error) {
	var txOpts *sql.TxOptions
	if len(opts) > 0 {
		txOpts = opts[0]
	}
	
	tx, err := tm.db.BeginTx(ctx, txOpts)
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	
	return &Transaction{
		Tx:      tx,
		Manager: tm,
		Config: TransactionConfig{
			Propagation: REQUIRED,
			Isolation:   Default,
			ReadOnly:    false,
			Timeout:     0,
		},
		Parent:     nil,
		Savepoints: []string{},
	}, nil
}

// Transaction 在事务中执行操作（自动提交/回滚）
func (tm *DefaultTransactionManager) Transaction(ctx context.Context, fn func(tx *Transaction) error, opts ...*sql.TxOptions) error {
	tx, err := tm.Begin(ctx, opts...)
	if err != nil {
		return err
	}
	
	// 确保事务回滚或提交
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()
	
	// 执行用户函数
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	
	// 提交事务
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}
	
	return nil
}

// GetCurrentTransaction 获取当前上下文中的事务
func (tm *DefaultTransactionManager) GetCurrentTransaction(ctx context.Context) *Transaction {
	// 从上下文中获取事务
	if tx, ok := ctx.Value(transactionKey{}).(*Transaction); ok {
		return tx
	}
	return nil
}

// IsInTransaction 检查当前是否在事务中
func (tm *DefaultTransactionManager) IsInTransaction(ctx context.Context) bool {
	return tm.GetCurrentTransaction(ctx) != nil
}

// WithPropagation 使用指定传播行为执行操作
func (tm *DefaultTransactionManager) WithPropagation(ctx context.Context, propagation Propagation, fn func(tx *Transaction) error) error {
	// 获取当前事务
	currentTx := tm.GetCurrentTransaction(ctx)
	
	switch propagation {
	case REQUIRED:
		if currentTx != nil {
			// 加入现有事务
			return fn(currentTx)
		}
		// 创建新事务
		return tm.Transaction(ctx, fn)
		
	case REQUIRES_NEW:
		// 总是创建新事务
		return tm.Transaction(ctx, fn)
		
	case NESTED:
		if currentTx != nil {
			// 在嵌套事务中执行（使用保存点）
			return currentTx.WithNested(fn)
		}
		// 没有当前事务，创建新事务
		return tm.Transaction(ctx, fn)
		
	case SUPPORTS:
		if currentTx != nil {
			return fn(currentTx)
		}
		// 非事务方式执行
		return fn(nil)
		
	case NOT_SUPPORTED:
		// 非事务方式执行
		return fn(nil)
		
	case NEVER:
		if currentTx != nil {
			return fmt.Errorf("当前存在事务，但传播行为设置为NEVER")
		}
		return fn(nil)
		
	case MANDATORY:
		if currentTx == nil {
			return fmt.Errorf("当前没有事务，但传播行为设置为MANDATORY")
		}
		return fn(currentTx)
		
	default:
		return tm.Transaction(ctx, fn)
	}
}

// Commit 提交事务
func (tx *Transaction) Commit() error {
	if tx.Tx == nil {
		return fmt.Errorf("事务已关闭")
	}
	
	err := tx.Tx.Commit()
	if err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}
	
	tx.Tx = nil
	return nil
}

// Rollback 回滚事务
func (tx *Transaction) Rollback() error {
	if tx.Tx == nil {
		return fmt.Errorf("事务已关闭")
	}
	
	err := tx.Tx.Rollback()
	if err != nil {
		return fmt.Errorf("回滚事务失败: %w", err)
	}
	
	tx.Tx = nil
	return nil
}

// Savepoint 创建保存点
func (tx *Transaction) Savepoint(name string) error {
	if tx.Tx == nil {
		return fmt.Errorf("事务已关闭")
	}
	
	_, err := tx.Tx.Exec(fmt.Sprintf("SAVEPOINT %s", name))
	if err != nil {
		return fmt.Errorf("创建保存点失败: %w", err)
	}
	
	tx.Savepoints = append(tx.Savepoints, name)
	return nil
}

// RollbackTo 回滚到保存点
func (tx *Transaction) RollbackTo(name string) error {
	if tx.Tx == nil {
		return fmt.Errorf("事务已关闭")
	}
	
	// 检查保存点是否存在
	found := false
	for i, sp := range tx.Savepoints {
		if sp == name {
			found = true
			// 移除该保存点之后的所有保存点
			tx.Savepoints = tx.Savepoints[:i]
			break
		}
	}
	
	if !found {
		return fmt.Errorf("保存点不存在: %s", name)
	}
	
	_, err := tx.Tx.Exec(fmt.Sprintf("ROLLBACK TO SAVEPOINT %s", name))
	if err != nil {
		return fmt.Errorf("回滚到保存点失败: %w", err)
	}
	
	return nil
}

// ReleaseSavepoint 释放保存点
func (tx *Transaction) ReleaseSavepoint(name string) error {
	if tx.Tx == nil {
		return fmt.Errorf("事务已关闭")
	}
	
	_, err := tx.Tx.Exec(fmt.Sprintf("RELEASE SAVEPOINT %s", name))
	if err != nil {
		return fmt.Errorf("释放保存点失败: %w", err)
	}
	
	// 从列表中移除
	for i, sp := range tx.Savepoints {
		if sp == name {
			tx.Savepoints = append(tx.Savepoints[:i], tx.Savepoints[i+1:]...)
			break
		}
	}
	
	return nil
}

// WithNested 在嵌套事务中执行操作
func (tx *Transaction) WithNested(fn func(tx *Transaction) error) error {
	// 创建保存点
	savepointName := fmt.Sprintf("sp_%d", len(tx.Savepoints)+1)
	if err := tx.Savepoint(savepointName); err != nil {
		return err
	}
	
	// 执行用户函数
	if err := fn(tx); err != nil {
		// 回滚到保存点
		if rollbackErr := tx.RollbackTo(savepointName); rollbackErr != nil {
			// 回滚失败，需要完全回滚事务
			tx.Rollback()
			return fmt.Errorf("操作失败且无法回滚到保存点: %v (原始错误: %w)", rollbackErr, err)
		}
		// 释放保存点
		tx.ReleaseSavepoint(savepointName)
		return err
	}
	
	// 释放保存点
	return tx.ReleaseSavepoint(savepointName)
}

// ExecContext 在事务中执行SQL语句
func (tx *Transaction) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	if tx.Tx == nil {
		return nil, fmt.Errorf("事务已关闭")
	}
	return tx.Tx.ExecContext(ctx, query, args...)
}

// QueryContext 在事务中执行查询
func (tx *Transaction) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	if tx.Tx == nil {
		return nil, fmt.Errorf("事务已关闭")
	}
	return tx.Tx.QueryContext(ctx, query, args...)
}

// QueryRowContext 在事务中执行单行查询
func (tx *Transaction) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	if tx.Tx == nil {
		// 返回一个错误行
		return &sql.Row{}
	}
	return tx.Tx.QueryRowContext(ctx, query, args...)
}

// PrepareContext 在事务中准备SQL语句
func (tx *Transaction) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	if tx.Tx == nil {
		return nil, fmt.Errorf("事务已关闭")
	}
	return tx.Tx.PrepareContext(ctx, query)
}

// ContextWithTransaction 创建包含事务的上下文
func ContextWithTransaction(ctx context.Context, tx *Transaction) context.Context {
	return context.WithValue(ctx, transactionKey{}, tx)
}

// transactionKey 上下文键类型
type transactionKey struct{}

// Helper functions

// DefaultConfig 返回默认事务配置
func DefaultConfig() TransactionConfig {
	return TransactionConfig{
		Propagation: REQUIRED,
		Isolation:   Default,
		ReadOnly:    false,
		Timeout:     0,
	}
}

// WithIsolation 设置隔离级别配置
func (c TransactionConfig) WithIsolation(isolation Isolation) TransactionConfig {
	c.Isolation = isolation
	return c
}

// WithReadOnly 设置只读配置
func (c TransactionConfig) WithReadOnly(readOnly bool) TransactionConfig {
	c.ReadOnly = readOnly
	return c
}

// WithTimeout 设置超时配置
func (c TransactionConfig) WithTimeout(timeout int) TransactionConfig {
	c.Timeout = timeout
	return c
}

// WithPropagation 设置传播行为配置
func (c TransactionConfig) WithPropagation(propagation Propagation) TransactionConfig {
	c.Propagation = propagation
	return c
}

// toTxOptions 将TransactionConfig转换为sql.TxOptions
func (c TransactionConfig) toTxOptions() *sql.TxOptions {
	if c.Isolation == Default && !c.ReadOnly {
		return nil
	}
	
	var isolationLevel sql.IsolationLevel
	switch c.Isolation {
	case ReadUncommitted:
		isolationLevel = sql.LevelReadUncommitted
	case ReadCommitted:
		isolationLevel = sql.LevelReadCommitted
	case RepeatableRead:
		isolationLevel = sql.LevelRepeatableRead
	case Serializable:
		isolationLevel = sql.LevelSerializable
	default:
		isolationLevel = sql.LevelDefault
	}
	
	return &sql.TxOptions{
		Isolation: isolationLevel,
		ReadOnly:  c.ReadOnly,
	}
}

// BeginWithConfig 使用配置开始一个新事务
func (tm *DefaultTransactionManager) BeginWithConfig(ctx context.Context, config TransactionConfig) (*Transaction, error) {
	txOpts := config.toTxOptions()
	
	tx, err := tm.db.BeginTx(ctx, txOpts)
	if err != nil {
		return nil, fmt.Errorf("开始事务失败: %w", err)
	}
	
	return &Transaction{
		Tx:      tx,
		Manager: tm,
		Config:  config,
		Parent:  nil,
		Savepoints: []string{},
	}, nil
}

// TransactionWithConfig 使用配置在事务中执行操作
func (tm *DefaultTransactionManager) TransactionWithConfig(ctx context.Context, config TransactionConfig, fn func(tx *Transaction) error) error {
	tx, err := tm.BeginWithConfig(ctx, config)
	if err != nil {
		return err
	}
	
	// 确保事务回滚或提交
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()
	
	// 执行用户函数
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	
	// 提交事务
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}
	
	return nil
}