package replication

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"time"
)

// ReplicationDB 读写分离数据库包装器
type ReplicationDB struct {
	manager *ReplicationManager
	mode    ReplicationMode
	hint    string
}

// NewReplicationDB 创建读写分离数据库包装器
func NewReplicationDB(manager *ReplicationManager) *ReplicationDB {
	return &ReplicationDB{
		manager: manager,
		mode:    AutoMode,
	}
}

// WithMode 设置模式
func (db *ReplicationDB) WithMode(mode ReplicationMode) *ReplicationDB {
	db.mode = mode
	return db
}

// WithHint 设置提示信息
func (db *ReplicationDB) WithHint(hint string) *ReplicationDB {
	db.hint = hint
	return db
}

// ExecContext 执行写操作（总是使用主库）
func (db *ReplicationDB) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	sqlDB, err := db.manager.GetDB(WriteOperation, db.hint)
	if err != nil {
		return nil, err
	}
	return sqlDB.ExecContext(ctx, query, args...)
}

// QueryContext 执行查询操作（根据模式选择数据库）
func (db *ReplicationDB) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	operation := ReadOperation
	if db.mode == MasterOnly {
		operation = WriteOperation // 强制使用主库
	}
	
	sqlDB, err := db.manager.GetDB(operation, db.hint)
	if err != nil {
		return nil, err
	}
	return sqlDB.QueryContext(ctx, query, args...)
}

// QueryRowContext 执行单行查询操作
func (db *ReplicationDB) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	operation := ReadOperation
	if db.mode == MasterOnly {
		operation = WriteOperation
	}
	
	sqlDB, err := db.manager.GetDB(operation, db.hint)
	if err != nil {
		// 返回一个会出错的Row
		return &sql.Row{}
	}
	return sqlDB.QueryRowContext(ctx, query, args...)
}

// PrepareContext 准备SQL语句
func (db *ReplicationDB) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	// 准备语句需要知道最终使用哪个数据库
	// 这里简化处理，总是使用主库准备
	sqlDB, err := db.manager.GetDB(WriteOperation, db.hint)
	if err != nil {
		return nil, err
	}
	return sqlDB.PrepareContext(ctx, query)
}

// BeginTx 开始事务（总是使用主库）
func (db *ReplicationDB) BeginTx(ctx context.Context, opts *sql.TxOptions) (*ReplicationTx, error) {
	sqlDB, err := db.manager.GetDB(TransactionOperation, db.hint)
	if err != nil {
		return nil, err
	}
	
	tx, err := sqlDB.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	
	return &ReplicationTx{
		Tx:      tx,
		manager: db.manager,
		hint:    db.hint,
	}, nil
}

// Begin 开始事务（使用默认选项）
func (db *ReplicationDB) Begin() (*ReplicationTx, error) {
	return db.BeginTx(context.Background(), nil)
}

// Close 关闭连接
func (db *ReplicationDB) Close() error {
	// ReplicationDB本身不持有连接，由manager管理
	return nil
}

// Ping 测试连接
func (db *ReplicationDB) Ping(ctx context.Context) error {
	// 测试主库连接
	masterDB, err := db.manager.GetDB(WriteOperation, db.hint)
	if err != nil {
		return err
	}
	return masterDB.PingContext(ctx)
}

// Stats 获取数据库统计信息
func (db *ReplicationDB) Stats() sql.DBStats {
	masterDB, err := db.manager.GetDB(WriteOperation, db.hint)
	if err != nil {
		return sql.DBStats{}
	}
	return masterDB.Stats()
}

// Driver 返回驱动
func (db *ReplicationDB) Driver() driver.Driver {
	masterDB, err := db.manager.GetDB(WriteOperation, db.hint)
	if err != nil {
		return nil
	}
	return masterDB.Driver()
}

// SetConnMaxLifetime 设置连接最大生命周期
func (db *ReplicationDB) SetConnMaxLifetime(d time.Duration) {
	// 设置所有数据库连接
	if db.manager.master != nil && db.manager.master.DB != nil {
		db.manager.master.DB.SetConnMaxLifetime(d)
	}
	
	for _, slave := range db.manager.slaves {
		if slave != nil && slave.DB != nil {
			slave.DB.SetConnMaxLifetime(d)
		}
	}
}

// SetMaxOpenConns 设置最大打开连接数
func (db *ReplicationDB) SetMaxOpenConns(n int) {
	if db.manager.master != nil && db.manager.master.DB != nil {
		db.manager.master.DB.SetMaxOpenConns(n)
	}
	
	for _, slave := range db.manager.slaves {
		if slave != nil && slave.DB != nil {
			slave.DB.SetMaxOpenConns(n)
		}
	}
}

// SetMaxIdleConns 设置最大空闲连接数
func (db *ReplicationDB) SetMaxIdleConns(n int) {
	if db.manager.master != nil && db.manager.master.DB != nil {
		db.manager.master.DB.SetMaxIdleConns(n)
	}
	
	for _, slave := range db.manager.slaves {
		if slave != nil && slave.DB != nil {
			slave.DB.SetMaxIdleConns(n)
		}
	}
}

// ReplicationTx 读写分离事务包装器
type ReplicationTx struct {
	*sql.Tx
	manager *ReplicationManager
	hint    string
}

// ExecContext 事务中执行SQL
func (tx *ReplicationTx) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return tx.Tx.ExecContext(ctx, query, args...)
}

// QueryContext 事务中执行查询
func (tx *ReplicationTx) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return tx.Tx.QueryContext(ctx, query, args...)
}

// QueryRowContext 事务中执行单行查询
func (tx *ReplicationTx) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return tx.Tx.QueryRowContext(ctx, query, args...)
}

// PrepareContext 事务中准备SQL语句
func (tx *ReplicationTx) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return tx.Tx.PrepareContext(ctx, query)
}

// StmtContext 从现有语句创建事务语句
func (tx *ReplicationTx) StmtContext(ctx context.Context, stmt *sql.Stmt) *sql.Stmt {
	return tx.Tx.StmtContext(ctx, stmt)
}

// ReplicationDBFactory 读写分离数据库工厂
type ReplicationDBFactory struct {
	manager *ReplicationManager
}

// NewReplicationDBFactory 创建读写分离数据库工厂
func NewReplicationDBFactory(manager *ReplicationManager) *ReplicationDBFactory {
	return &ReplicationDBFactory{
		manager: manager,
	}
}

// Create 创建数据库连接
func (f *ReplicationDBFactory) Create(config map[string]interface{}) (*ReplicationDB, error) {
	mode := AutoMode
	if m, ok := config["mode"].(ReplicationMode); ok {
		mode = m
	}
	
	hint := ""
	if h, ok := config["hint"].(string); ok {
		hint = h
	}
	
	return &ReplicationDB{
		manager: f.manager,
		mode:    mode,
		hint:    hint,
	}, nil
}

// DefaultConfig 默认配置
func DefaultConfig() ReplicationConfig {
	return ReplicationConfig{
		Mode: AutoMode,
		Master: DatabaseConfig{
			DSN:                  "",
			Role:                 MasterRole,
			Weight:               1,
			HealthCheckInterval:  30 * time.Second,
			MaxRetries:           3,
			RetryDelay:           5 * time.Second,
		},
		Slaves:                    []DatabaseConfig{},
		LoadBalancingStrategy:     "round-robin",
		HealthCheckEnabled:        true,
		FailoverEnabled:           true,
		ReadFromMasterWhenNoSlave: true,
		DefaultTimeout:            30 * time.Second,
	}
}