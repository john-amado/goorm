package transaction

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestNewTransactionManager 测试创建事务管理器
func TestNewTransactionManager(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	if manager == nil {
		t.Error("事务管理器创建失败")
	}
}

// TestBegin 测试开始事务
func TestBegin(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务
	mock.ExpectBegin()

	ctx := context.Background()
	tx, err := manager.Begin(ctx)

	if err != nil {
		t.Fatalf("开始事务失败: %v", err)
	}

	if tx == nil {
		t.Error("事务对象为空")
	}

	if tx.Tx == nil {
		t.Error("底层事务为空")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestTransaction 测试事务闭包函数
func TestTransaction(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务和提交
	mock.ExpectBegin()
	mock.ExpectCommit()

	ctx := context.Background()
	called := false

	err = manager.Transaction(ctx, func(tx *Transaction) error {
		called = true

		if tx == nil {
			return errors.New("事务对象为空")
		}

		if tx.Tx == nil {
			return errors.New("底层事务为空")
		}

		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	if !called {
		t.Error("事务函数未被调用")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestTransactionRollback 测试事务回滚
func TestTransactionRollback(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务和回滚
	mock.ExpectBegin()
	mock.ExpectRollback()

	ctx := context.Background()

	err = manager.Transaction(ctx, func(tx *Transaction) error {
		return errors.New("模拟错误")
	})

	if err == nil {
		t.Error("期望错误但未返回")
	}

	if err.Error() != "模拟错误" {
		t.Errorf("期望错误为'模拟错误'，实际为: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestSavepoint 测试保存点
func TestSavepoint(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务、创建保存点、提交
	mock.ExpectBegin()
	mock.ExpectExec("SAVEPOINT sp_1").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	ctx := context.Background()

	err = manager.Transaction(ctx, func(tx *Transaction) error {
		// 创建保存点
		err := tx.Savepoint("sp_1")
		if err != nil {
			return err
		}

		// 检查保存点列表
		if len(tx.Savepoints) != 1 {
			return errors.New("保存点数量不正确")
		}

		if tx.Savepoints[0] != "sp_1" {
			return errors.New("保存点名称不正确")
		}

		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestRollbackToSavepoint 测试回滚到保存点
func TestRollbackToSavepoint(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务、创建保存点、回滚到保存点、释放保存点、提交
	mock.ExpectBegin()
	mock.ExpectExec("SAVEPOINT sp_1").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ROLLBACK TO SAVEPOINT sp_1").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("RELEASE SAVEPOINT sp_1").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	ctx := context.Background()

	err = manager.Transaction(ctx, func(tx *Transaction) error {
		// 创建保存点
		err := tx.Savepoint("sp_1")
		if err != nil {
			return err
		}

		// 回滚到保存点
		err = tx.RollbackTo("sp_1")
		if err != nil {
			return err
		}

		// 释放保存点
		err = tx.ReleaseSavepoint("sp_1")
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestWithNested 测试嵌套事务
func TestWithNested(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务、创建保存点、释放保存点、提交
	mock.ExpectBegin()
	mock.ExpectExec("SAVEPOINT sp_1").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("RELEASE SAVEPOINT sp_1").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	ctx := context.Background()

	err = manager.Transaction(ctx, func(tx *Transaction) error {
		// 执行嵌套操作
		err := tx.WithNested(func(nestedTx *Transaction) error {
			// 嵌套操作中可以使用同一个事务对象
			return nil
		})

		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestWithNestedRollback 测试嵌套事务回滚
func TestWithNestedRollback(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务、创建保存点、回滚到保存点、释放保存点、提交
	mock.ExpectBegin()
	mock.ExpectExec("SAVEPOINT sp_1").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("ROLLBACK TO SAVEPOINT sp_1").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("RELEASE SAVEPOINT sp_1").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	ctx := context.Background()

	err = manager.Transaction(ctx, func(tx *Transaction) error {
		// 执行嵌套操作（会失败）
		err := tx.WithNested(func(nestedTx *Transaction) error {
			return errors.New("嵌套操作失败")
		})

		if err == nil {
			return errors.New("期望错误但未返回")
		}

		if err.Error() != "嵌套操作失败" {
			return fmt.Errorf("期望错误为'嵌套操作失败'，实际为: %v", err)
		}

		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestPropagationRequired 测试REQUIRED传播行为
func TestPropagationRequired(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务和提交
	mock.ExpectBegin()
	mock.ExpectCommit()

	ctx := context.Background()

	err = manager.WithPropagation(ctx, REQUIRED, func(tx *Transaction) error {
		if tx == nil {
			return errors.New("事务对象为空")
		}
		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestPropagationSupports 测试SUPPORTS传播行为
func TestPropagationSupports(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	ctx := context.Background()

	// SUPPORTS在没有当前事务时应该以非事务方式执行
	err = manager.WithPropagation(ctx, SUPPORTS, func(tx *Transaction) error {
		if tx != nil {
			return errors.New("期望事务对象为空")
		}
		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}
}

// TestContextWithTransaction 测试事务上下文
func TestContextWithTransaction(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务和提交
	mock.ExpectBegin()
	mock.ExpectCommit()

	ctx := context.Background()

	err = manager.Transaction(ctx, func(tx *Transaction) error {
		// 创建包含事务的上下文
		ctxWithTx := ContextWithTransaction(ctx, tx)

		// 从上下文中获取事务
		txFromCtx := manager.GetCurrentTransaction(ctxWithTx)

		if txFromCtx == nil {
			return errors.New("无法从上下文中获取事务")
		}

		if txFromCtx != tx {
			return errors.New("从上下文中获取的事务不匹配")
		}

		// 检查是否在事务中
		if !manager.IsInTransaction(ctxWithTx) {
			return errors.New("IsInTransaction返回错误")
		}

		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestBeginWithConfig 测试使用配置开始事务
func TestBeginWithConfig(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务（带隔离级别）
	mock.ExpectBegin()

	ctx := context.Background()

	config := DefaultConfig().
		WithIsolation(ReadCommitted).
		WithReadOnly(true).
		WithTimeout(30)

	tx, err := manager.BeginWithConfig(ctx, config)

	if err != nil {
		t.Fatalf("开始事务失败: %v", err)
	}

	if tx == nil {
		t.Error("事务对象为空")
	}

	if tx.Config.Isolation != ReadCommitted {
		t.Errorf("期望隔离级别为ReadCommitted，实际为: %v", tx.Config.Isolation)
	}

	if !tx.Config.ReadOnly {
		t.Error("期望只读为true")
	}

	if tx.Config.Timeout != 30 {
		t.Errorf("期望超时为30，实际为: %v", tx.Config.Timeout)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestTransactionWithConfig 测试使用配置执行事务
func TestTransactionWithConfig(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务和提交
	mock.ExpectBegin()
	mock.ExpectCommit()

	ctx := context.Background()

	config := DefaultConfig().
		WithIsolation(RepeatableRead).
		WithPropagation(REQUIRES_NEW)

	called := false

	err = manager.TransactionWithConfig(ctx, config, func(tx *Transaction) error {
		called = true

		if tx == nil {
			return errors.New("事务对象为空")
		}

		if tx.Config.Isolation != RepeatableRead {
			return fmt.Errorf("期望隔离级别为RepeatableRead，实际为: %v", tx.Config.Isolation)
		}

		if tx.Config.Propagation != REQUIRES_NEW {
			return fmt.Errorf("期望传播行为为REQUIRES_NEW，实际为: %v", tx.Config.Propagation)
		}

		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	if !called {
		t.Error("事务函数未被调用")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestTransactionalMethods 测试事务方法
func TestTransactionalMethods(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	manager := NewTransactionManager(db)

	// 设置期望：开始事务、执行查询、提交
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO users").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT id, name FROM users WHERE id = ?").WithArgs(1).WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(1, "test"))
	mock.ExpectQuery("SELECT id FROM users WHERE id = ?").WithArgs(1).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	ctx := context.Background()

	err = manager.Transaction(ctx, func(tx *Transaction) error {
		// 测试ExecContext
		result, err := tx.ExecContext(ctx, "INSERT INTO users (name) VALUES (?)", "test")
		if err != nil {
			return err
		}

		lastID, err := result.LastInsertId()
		if err != nil {
			return err
		}

		if lastID != 1 {
			return fmt.Errorf("期望LastInsertId为1，实际为: %d", lastID)
		}

		// 测试QueryContext
		rows, err := tx.QueryContext(ctx, "SELECT id, name FROM users WHERE id = ?", 1)
		if err != nil {
			return err
		}
		defer rows.Close()

		if !rows.Next() {
			return errors.New("没有查询结果")
		}

		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}

		if id != 1 {
			return fmt.Errorf("期望id为1，实际为: %d", id)
		}

		if name != "test" {
			return fmt.Errorf("期望name为test，实际为: %s", name)
		}

		// 测试QueryRowContext
		row := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id = ?", 1)
		if err := row.Scan(&id); err != nil {
			return err
		}

		if id != 1 {
			return fmt.Errorf("期望id为1，实际为: %d", id)
		}

		return nil
	})

	if err != nil {
		t.Fatalf("事务执行失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestDefaultConfig 测试默认配置
func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.Propagation != REQUIRED {
		t.Errorf("期望传播行为为REQUIRED，实际为: %v", config.Propagation)
	}

	if config.Isolation != Default {
		t.Errorf("期望隔离级别为Default，实际为: %v", config.Isolation)
	}

	if config.ReadOnly {
		t.Error("期望只读为false")
	}

	if config.Timeout != 0 {
		t.Errorf("期望超时为0，实际为: %v", config.Timeout)
	}

	// 测试配置链
	config = config.
		WithPropagation(REQUIRES_NEW).
		WithIsolation(Serializable).
		WithReadOnly(true).
		WithTimeout(60)

	if config.Propagation != REQUIRES_NEW {
		t.Errorf("期望传播行为为REQUIRES_NEW，实际为: %v", config.Propagation)
	}

	if config.Isolation != Serializable {
		t.Errorf("期望隔离级别为Serializable，实际为: %v", config.Isolation)
	}

	if !config.ReadOnly {
		t.Error("期望只读为true")
	}

	if config.Timeout != 60 {
		t.Errorf("期望超时为60，实际为: %v", config.Timeout)
	}
}

// TestParseTransactionalTag 测试解析事务标签
func TestParseTransactionalTag(t *testing.T) {
	// 测试空标签
	annotation := ParseTransactionalTag("")
	if annotation.Propagation != REQUIRED {
		t.Errorf("期望传播行为为REQUIRED，实际为: %v", annotation.Propagation)
	}

	// 测试完整标签
	tag := "propagation=REQUIRES_NEW,isolation=READ_COMMITTED,readOnly=true,timeout=30,rollbackFor=ErrorType1|ErrorType2,noRollbackFor=ErrorType3"
	annotation = ParseTransactionalTag(tag)

	if annotation.Propagation != REQUIRES_NEW {
		t.Errorf("期望传播行为为REQUIRES_NEW，实际为: %v", annotation.Propagation)
	}

	if annotation.Isolation != ReadCommitted {
		t.Errorf("期望隔离级别为ReadCommitted，实际为: %v", annotation.Isolation)
	}

	if !annotation.ReadOnly {
		t.Error("期望只读为true")
	}

	if annotation.Timeout != 30 {
		t.Errorf("期望超时为30，实际为: %v", annotation.Timeout)
	}

	if len(annotation.RollbackFor) != 2 {
		t.Errorf("期望RollbackFor长度为2，实际为: %d", len(annotation.RollbackFor))
	}

	if annotation.RollbackFor[0] != "ErrorType1" || annotation.RollbackFor[1] != "ErrorType2" {
		t.Errorf("期望RollbackFor为[ErrorType1 ErrorType2]，实际为: %v", annotation.RollbackFor)
	}

	if len(annotation.NoRollbackFor) != 1 {
		t.Errorf("期望NoRollbackFor长度为1，实际为: %d", len(annotation.NoRollbackFor))
	}

	if annotation.NoRollbackFor[0] != "ErrorType3" {
		t.Errorf("期望NoRollbackFor为[ErrorType3]，实际为: %v", annotation.NoRollbackFor)
	}
}

// TestIsolationConversion 测试隔离级别转换
func TestIsolationConversion(t *testing.T) {
	config := DefaultConfig()

	// 测试默认配置
	txOpts := config.toTxOptions()
	if txOpts != nil {
		t.Error("期望默认配置返回nil")
	}

	// 测试只读配置
	config = config.WithReadOnly(true)
	txOpts = config.toTxOptions()
	if txOpts == nil {
		t.Error("期望只读配置返回非nil")
	}
	if !txOpts.ReadOnly {
		t.Error("期望ReadOnly为true")
	}
	if txOpts.Isolation != sql.LevelDefault {
		t.Errorf("期望隔离级别为Default，实际为: %v", txOpts.Isolation)
	}

	// 测试隔离级别配置
	config = DefaultConfig().WithIsolation(Serializable)
	txOpts = config.toTxOptions()
	if txOpts == nil {
		t.Error("期望隔离级别配置返回非nil")
	}
	if txOpts.ReadOnly {
		t.Error("期望ReadOnly为false")
	}
	if txOpts.Isolation != sql.LevelSerializable {
		t.Errorf("期望隔离级别为Serializable，实际为: %v", txOpts.Isolation)
	}
}
