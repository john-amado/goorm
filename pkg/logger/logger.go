// Package logger 为 GoORM 提供可配置的日志记录。
package logger

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"log"
	"reflect"
	"time"
)

// Level 日志级别
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// QueryInfo 查询信息
type QueryInfo struct {
	SQL        string
	Args       []interface{}
	Duration   time.Duration
	Error      error
	RowsAffected int64
	Time       time.Time
}

// Logger 日志记录器接口
type Logger interface {
	LogQuery(info QueryInfo)
	SetLevel(level Level)
}

// Formatter 日志格式化器接口
type Formatter interface {
	FormatQuery(info QueryInfo) string
}

// TextFormatter 文本格式化器
type TextFormatter struct{}

func (f TextFormatter) FormatQuery(info QueryInfo) string {
	duration := info.Duration.Round(time.Microsecond)
	if info.Error != nil {
		return fmt.Sprintf("[SQL ERROR] %s | %v | error: %v", info.SQL, info.Args, info.Error)
	}
	return fmt.Sprintf("[SQL] %s | %v | %v | rows: %d", info.SQL, info.Args, duration, info.RowsAffected)
}

// JSONFormatter JSON格式化器
type JSONFormatter struct{}

func (f JSONFormatter) FormatQuery(info QueryInfo) string {
	// 简化版JSON输出
	duration := info.Duration.Round(time.Microsecond).String()
	errorStr := ""
	if info.Error != nil {
		errorStr = info.Error.Error()
	}
	return fmt.Sprintf(`{"sql": %q, "args": %v, "duration": %q, "error": %q, "rows_affected": %d}`,
		info.SQL, info.Args, duration, errorStr, info.RowsAffected)
}

// StdLogger 标准库日志记录器
type StdLogger struct {
	level     Level
	formatter Formatter
}

// NewStdLogger 创建标准库日志记录器
func NewStdLogger(formatter ...Formatter) *StdLogger {
	var f Formatter = TextFormatter{}
	if len(formatter) > 0 {
		f = formatter[0]
	}
	return &StdLogger{level: LevelInfo, formatter: f}
}

func (l *StdLogger) LogQuery(info QueryInfo) {
	if l.level > LevelInfo {
		return
	}
	
	log.Print(l.formatter.FormatQuery(info))
}

func (l *StdLogger) SetLevel(level Level) {
	l.level = level
}

// LoggingDriver 日志驱动包装器
type LoggingDriver struct {
	driver driver.Driver
	logger Logger
}

// WrapDriver 包装数据库驱动以添加日志功能
func WrapDriver(drv driver.Driver, logger Logger) driver.Driver {
	return &LoggingDriver{
		driver: drv,
		logger: logger,
	}
}

// Open 实现 driver.Driver 接口
func (d *LoggingDriver) Open(name string) (driver.Conn, error) {
	conn, err := d.driver.Open(name)
	if err != nil {
		return nil, err
	}
	
	return &LoggingConn{
		Conn:   conn,
		logger: d.logger,
	}, nil
}

// LoggingConn 日志连接包装器
type LoggingConn struct {
	driver.Conn
	logger Logger
}

// Prepare 实现 driver.Conn 接口
func (c *LoggingConn) Prepare(query string) (driver.Stmt, error) {
	stmt, err := c.Conn.Prepare(query)
	if err != nil {
		return nil, err
	}
	
	return &LoggingStmt{
		Stmt:   stmt,
		query:  query,
		logger: c.logger,
	}, nil
}

// Begin 实现 driver.Conn 接口
func (c *LoggingConn) Begin() (driver.Tx, error) {
	tx, err := c.Conn.Begin()
	if err != nil {
		return nil, err
	}
	
	return &LoggingTx{
		Tx:     tx,
		logger: c.logger,
	}, nil
}

// BeginTx 实现 driver.ConnBeginTx 接口
func (c *LoggingConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if connBeginTx, ok := c.Conn.(driver.ConnBeginTx); ok {
		tx, err := connBeginTx.BeginTx(ctx, opts)
		if err != nil {
			return nil, err
		}
		
		return &LoggingTx{
			Tx:     tx,
			logger: c.logger,
		}, nil
	}
	
	return c.Begin()
}

// LoggingStmt 日志语句包装器
type LoggingStmt struct {
	driver.Stmt
	query  string
	logger Logger
}

// Exec 实现 driver.Stmt 接口
func (s *LoggingStmt) Exec(args []driver.Value) (driver.Result, error) {
	start := time.Now()
	result, err := s.Stmt.Exec(args)
	duration := time.Since(start)
	
	var rowsAffected int64
	if result != nil {
		rowsAffected, _ = result.RowsAffected()
	}
	
	s.logger.LogQuery(QueryInfo{
		SQL:          s.query,
		Args:         valuesToInterface(args),
		Duration:     duration,
		Error:        err,
		RowsAffected: rowsAffected,
		Time:         start,
	})
	
	return result, err
}

// Query 实现 driver.Stmt 接口
func (s *LoggingStmt) Query(args []driver.Value) (driver.Rows, error) {
	start := time.Now()
	rows, err := s.Stmt.Query(args)
	duration := time.Since(start)
	
	s.logger.LogQuery(QueryInfo{
		SQL:      s.query,
		Args:     valuesToInterface(args),
		Duration: duration,
		Error:    err,
		Time:     start,
	})
	
	return rows, err
}

// ExecContext 实现 driver.StmtExecContext 接口
func (s *LoggingStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	if stmtExecCtx, ok := s.Stmt.(driver.StmtExecContext); ok {
		start := time.Now()
		result, err := stmtExecCtx.ExecContext(ctx, args)
		duration := time.Since(start)
		
		var rowsAffected int64
		if result != nil {
			rowsAffected, _ = result.RowsAffected()
		}
		
		s.logger.LogQuery(QueryInfo{
			SQL:          s.query,
			Args:         namedValuesToInterface(args),
			Duration:     duration,
			Error:        err,
			RowsAffected: rowsAffected,
			Time:         start,
		})
		
		return result, err
	}
	
	// 回退到非Context版本
	values := namedValuesToValues(args)
	return s.Exec(values)
}

// QueryContext 实现 driver.StmtQueryContext 接口
func (s *LoggingStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	if stmtQueryCtx, ok := s.Stmt.(driver.StmtQueryContext); ok {
		start := time.Now()
		rows, err := stmtQueryCtx.QueryContext(ctx, args)
		duration := time.Since(start)
		
		s.logger.LogQuery(QueryInfo{
			SQL:      s.query,
			Args:     namedValuesToInterface(args),
			Duration: duration,
			Error:    err,
			Time:     start,
		})
		
		return rows, err
	}
	
	// 回退到非Context版本
	values := namedValuesToValues(args)
	return s.Query(values)
}

// LoggingTx 日志事务包装器
type LoggingTx struct {
	driver.Tx
	logger Logger
}

// Commit 实现 driver.Tx 接口
func (t *LoggingTx) Commit() error {
	start := time.Now()
	err := t.Tx.Commit()
	duration := time.Since(start)
	
	t.logger.LogQuery(QueryInfo{
		SQL:      "COMMIT",
		Duration: duration,
		Error:    err,
		Time:     start,
	})
	
	return err
}

// Rollback 实现 driver.Tx 接口
func (t *LoggingTx) Rollback() error {
	start := time.Now()
	err := t.Tx.Rollback()
	duration := time.Since(start)
	
	t.logger.LogQuery(QueryInfo{
		SQL:      "ROLLBACK",
		Duration: duration,
		Error:    err,
		Time:     start,
	})
	
	return err
}

// valuesToInterface 转换 driver.Value 到 interface{}
func valuesToInterface(values []driver.Value) []interface{} {
	if values == nil {
		return nil
	}
	
	args := make([]interface{}, len(values))
	for i, v := range values {
		args[i] = v
	}
	
	return args
}

// namedValuesToInterface 转换 driver.NamedValue 到 interface{}
func namedValuesToInterface(namedValues []driver.NamedValue) []interface{} {
	if namedValues == nil {
		return nil
	}
	
	args := make([]interface{}, len(namedValues))
	for i, nv := range namedValues {
		args[i] = nv.Value
	}
	
	return args
}

// namedValuesToValues 转换 driver.NamedValue 到 driver.Value
func namedValuesToValues(namedValues []driver.NamedValue) []driver.Value {
	if namedValues == nil {
		return nil
	}
	
	values := make([]driver.Value, len(namedValues))
	for i, nv := range namedValues {
		values[i] = nv.Value
	}
	
	return values
}

// SetupLogging 设置数据库连接的日志记录
func SetupLogging(db *sql.DB, logger Logger) error {
	// 使用反射获取底层驱动
	dbVal := reflect.ValueOf(db).Elem()
	
	// 查找driver字段
	driverField := dbVal.FieldByName("driver")
	if !driverField.IsValid() {
		return fmt.Errorf("无法找到driver字段，可能database/sql内部结构已更改")
	}
	
	// 获取当前驱动
	currentDriver := driverField.Interface().(driver.Driver)
	
	// 包装驱动
	wrappedDriver := WrapDriver(currentDriver, logger)
	
	// 设置新的驱动
	if driverField.CanSet() {
		driverField.Set(reflect.ValueOf(wrappedDriver))
		return nil
	}
	
	// 如果字段不可设置，尝试通过unsafe方式（不推荐）或返回错误
	return fmt.Errorf("无法设置driver字段，请使用OpenDBWithLogger创建新的数据库连接")
}

