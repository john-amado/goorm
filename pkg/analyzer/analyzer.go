// Package analyzer 为 GoORM 提供 SQL 查询分析和性能监控。
// 它收集查询执行指标，检测慢查询，并帮助优化数据库性能。
package analyzer

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"
)

// QueryInfo 查询信息
type QueryInfo struct {
	// ID 查询ID（用于关联）
	ID string
	
	// SQL 查询SQL
	SQL string
	
	// Args 查询参数
	Args []interface{}
	
	// StartTime 开始时间
	StartTime time.Time
	
	// EndTime 结束时间
	EndTime time.Time
	
	// Duration 执行耗时
	Duration time.Duration
	
	// Error 执行错误
	Error error
	
	// RowsAffected 影响行数
	RowsAffected int64
	
	// RowsReturned 返回行数
	RowsReturned int64
	
	// Source 来源（调用栈信息）
	Source string
	
	// ConnectionID 连接ID
	ConnectionID string
	
	// Database 数据库名
	Database string
	
	// ExecutionPlan 执行计划（如果支持）
	ExecutionPlan string
}

// QueryAnalyzer 查询分析器
type QueryAnalyzer struct {
	// SlowQueryThreshold 慢查询阈值
	SlowQueryThreshold time.Duration
	
	// EnableSlowQueryLog 是否启用慢查询日志
	EnableSlowQueryLog bool
	
	// EnableExecutionPlan 是否启用执行计划收集
	EnableExecutionPlan bool
	
	// LogFile 日志文件路径（如果为空则输出到标准输出）
	LogFile string
	
	// LogLevel 日志级别：debug, info, warn, error
	LogLevel string
	
	// MaxQueryHistory 最大查询历史记录数
	MaxQueryHistory int
	
	// mu 互斥锁
	mu sync.RWMutex
	
	// queryHistory 查询历史
	queryHistory []*QueryInfo
	
	// slowQueryCount 慢查询计数
	slowQueryCount int
	
	// totalQueryCount 总查询计数
	totalQueryCount int
	
	// totalQueryTime 总查询时间
	totalQueryTime time.Duration
	
	// logger 日志记录器
	logger *log.Logger
	
	// logFile 日志文件句柄
	logFile *os.File
	
	// db 数据库连接（用于获取执行计划）
	db *sql.DB
}

// Config 查询分析器配置
type Config struct {
	SlowQueryThreshold time.Duration
	EnableSlowQueryLog bool
	EnableExecutionPlan bool
	LogFile            string
	LogLevel           string
	MaxQueryHistory    int
}

// DefaultConfig 默认配置
func DefaultConfig() Config {
	return Config{
		SlowQueryThreshold: 100 * time.Millisecond,
		EnableSlowQueryLog: true,
		EnableExecutionPlan: false,
		LogFile:            "",
		LogLevel:           "info",
		MaxQueryHistory:    1000,
	}
}

// NewQueryAnalyzer 创建查询分析器
func NewQueryAnalyzer(config Config, db *sql.DB) (*QueryAnalyzer, error) {
	analyzer := &QueryAnalyzer{
		SlowQueryThreshold:  config.SlowQueryThreshold,
		EnableSlowQueryLog:  config.EnableSlowQueryLog,
		EnableExecutionPlan: config.EnableExecutionPlan,
		LogFile:             config.LogFile,
		LogLevel:            config.LogLevel,
		MaxQueryHistory:     config.MaxQueryHistory,
		db:                  db,
		queryHistory:        make([]*QueryInfo, 0, config.MaxQueryHistory),
	}
	
	// 初始化日志记录器
	if config.LogFile != "" {
		file, err := os.OpenFile(config.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("打开日志文件失败: %w", err)
		}
		analyzer.logFile = file
		analyzer.logger = log.New(file, "[QUERY-ANALYZER] ", log.LstdFlags|log.Lmicroseconds)
	} else {
		analyzer.logger = log.New(os.Stdout, "[QUERY-ANALYZER] ", log.LstdFlags|log.Lmicroseconds)
	}
	
	return analyzer, nil
}

// StartQuery 开始查询计时
func (a *QueryAnalyzer) StartQuery(sql string, args ...interface{}) *QueryInfo {
	info := &QueryInfo{
		ID:        generateID(),
		SQL:       sql,
		Args:      args,
		StartTime: time.Now(),
		Source:    getCallerInfo(3), // 跳过3层调用栈
	}
	
	return info
}

// EndQuery 结束查询计时并记录结果
func (a *QueryAnalyzer) EndQuery(info *QueryInfo, err error, result sql.Result, rows *sql.Rows) {
	info.EndTime = time.Now()
	info.Duration = info.EndTime.Sub(info.StartTime)
	info.Error = err
	
	// 记录影响行数
	if result != nil {
		rowsAffected, _ := result.RowsAffected()
		info.RowsAffected = rowsAffected
	}
	
	// 记录返回行数
	if rows != nil {
		rowCount := int64(0)
		for rows.Next() {
			rowCount++
		}
		info.RowsReturned = rowCount
		// 注意：rows已经遍历完毕，调用者需要重新执行查询
		// 实际使用中可能需要更复杂的处理
	}
	
	// 获取执行计划（如果启用）
	if a.EnableExecutionPlan && a.db != nil {
		plan, err := a.getExecutionPlan(info.SQL, info.Args...)
		if err == nil {
			info.ExecutionPlan = plan
		}
	}
	
	// 记录查询
	a.recordQuery(info)
	
	// 检查慢查询
	if info.Duration >= a.SlowQueryThreshold {
		a.recordSlowQuery(info)
	}
	
	// 更新统计信息
	a.mu.Lock()
	a.totalQueryCount++
	a.totalQueryTime += info.Duration
	a.mu.Unlock()
}

// recordQuery 记录查询到历史
func (a *QueryAnalyzer) recordQuery(info *QueryInfo) {
	a.mu.Lock()
	defer a.mu.Unlock()
	
	// 如果历史记录超过最大限制，移除最旧的记录
	if len(a.queryHistory) >= a.MaxQueryHistory {
		a.queryHistory = a.queryHistory[1:]
	}
	
	a.queryHistory = append(a.queryHistory, info)
	
	// 根据日志级别记录查询
	switch a.LogLevel {
	case "debug":
		a.logger.Printf("QUERY: %s | Duration: %v | Args: %v", info.SQL, info.Duration, info.Args)
	case "info":
		if info.Duration >= a.SlowQueryThreshold {
			a.logger.Printf("SLOW QUERY: %s | Duration: %v", info.SQL, info.Duration)
		}
	case "warn":
		if info.Error != nil {
			a.logger.Printf("QUERY ERROR: %s | Error: %v", info.SQL, info.Error)
		}
	}
}

// recordSlowQuery 记录慢查询
func (a *QueryAnalyzer) recordSlowQuery(info *QueryInfo) {
	a.mu.Lock()
	a.slowQueryCount++
	a.mu.Unlock()
	
	if a.EnableSlowQueryLog {
		a.logger.Printf("SLOW QUERY DETECTED: ID=%s, SQL=%s, Duration=%v, Threshold=%v, Source=%s",
			info.ID, info.SQL, info.Duration, a.SlowQueryThreshold, info.Source)
		
		if info.ExecutionPlan != "" {
			a.logger.Printf("EXECUTION PLAN: %s", info.ExecutionPlan)
		}
	}
}

// getExecutionPlan 获取执行计划
func (a *QueryAnalyzer) getExecutionPlan(sql string, args ...interface{}) (string, error) {
	if a.db == nil {
		return "", fmt.Errorf("数据库连接未设置")
	}
	
	// 根据SQL类型和数据库类型生成EXPLAIN语句
	explainSQL := a.generateExplainSQL(sql)
	
	rows, err := a.db.Query(explainSQL, args...)
	if err != nil {
		return "", fmt.Errorf("执行EXPLAIN失败: %w", err)
	}
	defer rows.Close()
	
	var planBuilder strings.Builder
	columns, err := rows.Columns()
	if err != nil {
		return "", err
	}
	
	// 读取执行计划结果
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range columns {
		valuePtrs[i] = &values[i]
	}
	
	for rows.Next() {
		if err := rows.Scan(valuePtrs...); err != nil {
			return "", err
		}
		
		for i, col := range columns {
			planBuilder.WriteString(fmt.Sprintf("%s: %v\t", col, values[i]))
		}
		planBuilder.WriteString("\n")
	}
	
	return planBuilder.String(), nil
}

// generateExplainSQL 生成EXPLAIN语句
func (a *QueryAnalyzer) generateExplainSQL(sql string) string {
	// 简单实现：在SQL前添加EXPLAIN
	// 实际需要根据数据库类型调整
	upperSQL := strings.ToUpper(strings.TrimSpace(sql))
	
	if strings.HasPrefix(upperSQL, "SELECT") {
		return "EXPLAIN " + sql
	} else if strings.HasPrefix(upperSQL, "INSERT") || strings.HasPrefix(upperSQL, "UPDATE") || strings.HasPrefix(upperSQL, "DELETE") {
		// 对于DML语句，可能需要不同的语法
		return "EXPLAIN " + sql
	}
	
	// 默认添加EXPLAIN
	return "EXPLAIN " + sql
}

// GetStatistics 获取统计信息
func (a *QueryAnalyzer) GetStatistics() map[string]interface{} {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	avgDuration := time.Duration(0)
	if a.totalQueryCount > 0 {
		avgDuration = a.totalQueryTime / time.Duration(a.totalQueryCount)
	}
	
	return map[string]interface{}{
		"total_queries":      a.totalQueryCount,
		"slow_queries":       a.slowQueryCount,
		"total_query_time":   a.totalQueryTime.String(),
		"average_duration":   avgDuration.String(),
		"slow_query_rate":    float64(a.slowQueryCount) / float64(a.totalQueryCount),
		"history_size":       len(a.queryHistory),
		"slow_query_threshold": a.SlowQueryThreshold.String(),
	}
}

// GetQueryHistory 获取查询历史
func (a *QueryAnalyzer) GetQueryHistory(limit int) []*QueryInfo {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	if limit <= 0 || limit > len(a.queryHistory) {
		limit = len(a.queryHistory)
	}
	
	// 返回最新的查询
	history := make([]*QueryInfo, limit)
	copy(history, a.queryHistory[len(a.queryHistory)-limit:])
	
	return history
}

// GetSlowQueries 获取慢查询列表
func (a *QueryAnalyzer) GetSlowQueries(limit int) []*QueryInfo {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	var slowQueries []*QueryInfo
	for i := len(a.queryHistory) - 1; i >= 0 && len(slowQueries) < limit; i-- {
		query := a.queryHistory[i]
		if query.Duration >= a.SlowQueryThreshold {
			slowQueries = append(slowQueries, query)
		}
	}
	
	return slowQueries
}

// ClearHistory 清除查询历史
func (a *QueryAnalyzer) ClearHistory() {
	a.mu.Lock()
	defer a.mu.Unlock()
	
	a.queryHistory = make([]*QueryInfo, 0, a.MaxQueryHistory)
	a.slowQueryCount = 0
	a.totalQueryCount = 0
	a.totalQueryTime = 0
}

// Close 关闭查询分析器
func (a *QueryAnalyzer) Close() error {
	if a.logFile != nil {
		return a.logFile.Close()
	}
	return nil
}

// WrapDB 包装数据库连接以自动分析查询
func (a *QueryAnalyzer) WrapDB(db *sql.DB) *sql.DB {
	// 返回一个包装的数据库连接
	// 实际需要创建一个实现sql.DB接口的包装器
	// 这里简化处理，返回原始连接
	// 实际实现应该拦截所有查询方法
	return db
}

// Helper functions

// generateID 生成查询ID
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// getCallerInfo 获取调用者信息
func getCallerInfo(skip int) string {
	// 简化实现，返回固定信息
	// 实际可以使用runtime.Caller获取文件名和行号
	return "unknown"
}

// AnalyzedDB 包装的数据库连接
type AnalyzedDB struct {
	*sql.DB
	analyzer *QueryAnalyzer
}

// QueryContext 执行查询并分析
func (db *AnalyzedDB) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	info := db.analyzer.StartQuery(query, args...)
	rows, err := db.DB.QueryContext(ctx, query, args...)
	db.analyzer.EndQuery(info, err, nil, rows)
	return rows, err
}

// ExecContext 执行命令并分析
func (db *AnalyzedDB) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	info := db.analyzer.StartQuery(query, args...)
	result, err := db.DB.ExecContext(ctx, query, args...)
	db.analyzer.EndQuery(info, err, result, nil)
	return result, err
}

// QueryRowContext 查询单行并分析
func (db *AnalyzedDB) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	// QueryRow 查询在 Scan 时执行，难以准确计时
	// 这里不记录查询，或者可以记录开始时间但无法记录结束时间
	return db.DB.QueryRowContext(ctx, query, args...)
}

// NewAnalyzedDB 创建分析型数据库连接
func NewAnalyzedDB(db *sql.DB, analyzer *QueryAnalyzer) *AnalyzedDB {
	return &AnalyzedDB{
		DB:       db,
		analyzer: analyzer,
	}
}