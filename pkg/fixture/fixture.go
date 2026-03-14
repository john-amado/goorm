// Package fixture 提供测试数据加载和管理。
package fixture

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// Executor 数据库执行器接口
type Executor interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
}

// Loader 数据加载器接口
type Loader interface {
	Load(ctx context.Context, exec Executor, data interface{}) error
	Clear(ctx context.Context, exec Executor) error
}

// JSONLoader 从JSON文件加载数据
type JSONLoader struct {
	FilePath string
	Table    string
}

// NewJSONLoader 创建JSON数据加载器
func NewJSONLoader(filePath, table string) *JSONLoader {
	return &JSONLoader{
		FilePath: filePath,
		Table:    table,
	}
}

// Load 从JSON文件加载数据到数据库
func (l *JSONLoader) Load(ctx context.Context, exec Executor, data interface{}) error {
	// 如果提供了数据，直接使用
	if data != nil {
		return l.insertData(ctx, exec, data)
	}
	
	// 否则从文件加载
	file, err := os.Open(l.FilePath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()
	
	bytes, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}
	
	// 尝试解析为切片
	var sliceData []map[string]interface{}
	if err := json.Unmarshal(bytes, &sliceData); err == nil {
		return l.insertSlice(ctx, exec, sliceData)
	}
	
	// 尝试解析为单个对象
	var singleData map[string]interface{}
	if err := json.Unmarshal(bytes, &singleData); err == nil {
		return l.insertSingle(ctx, exec, singleData)
	}
	
	return fmt.Errorf("无法解析JSON数据")
}

// Clear 清空表数据
func (l *JSONLoader) Clear(ctx context.Context, exec Executor) error {
	query := fmt.Sprintf("DELETE FROM %s", l.Table)
	_, err := exec.ExecContext(ctx, query)
	return err
}

func (l *JSONLoader) insertData(ctx context.Context, exec Executor, data interface{}) error {
	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Slice {
		return l.insertSlice(ctx, exec, data)
	}
	return l.insertSingle(ctx, exec, data)
}

func (l *JSONLoader) insertSlice(ctx context.Context, exec Executor, data interface{}) error {
	sliceVal := reflect.ValueOf(data)
	if sliceVal.Kind() != reflect.Slice {
		return fmt.Errorf("期望切片类型，实际为 %v", sliceVal.Kind())
	}
	
	length := sliceVal.Len()
	if length == 0 {
		return nil
	}
	
	// 尝试批量插入（仅支持[]map[string]interface{}）
	firstItem := sliceVal.Index(0).Interface()
	if _, ok := firstItem.(map[string]interface{}); ok {
		// 转换为[]map[string]interface{}
		maps := make([]map[string]interface{}, length)
		for i := 0; i < length; i++ {
			maps[i] = sliceVal.Index(i).Interface().(map[string]interface{})
		}
		return l.insertBatch(ctx, exec, maps)
	}
	
	// 回退到逐条插入
	for i := 0; i < length; i++ {
		item := sliceVal.Index(i).Interface()
		if err := l.insertSingle(ctx, exec, item); err != nil {
			return fmt.Errorf("插入第%d条数据失败: %w", i+1, err)
		}
	}
	
	return nil
}

func (l *JSONLoader) insertBatch(ctx context.Context, exec Executor, maps []map[string]interface{}) error {
	if len(maps) == 0 {
		return nil
	}
	
	// 获取所有键（假设所有map具有相同的键）
	firstMap := maps[0]
	columns := make([]string, 0, len(firstMap))
	for key := range firstMap {
		columns = append(columns, key)
	}
	
	// 构建批量INSERT语句
	var placeholders []string
	var args []interface{}
	placeholderRow := "(" + strings.Repeat("?, ", len(columns)-1) + "?)"
	
	for _, m := range maps {
		// 验证列一致性
		if len(m) != len(firstMap) {
			return fmt.Errorf("map结构不一致，无法批量插入")
		}
		
		// 按列顺序添加值
		for _, col := range columns {
			args = append(args, m[col])
		}
		placeholders = append(placeholders, placeholderRow)
	}
	
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES %s",
		l.Table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))
	
	// 执行批量插入
	result, err := exec.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("批量插入失败: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取影响行数失败: %w", err)
	}
	
	if rowsAffected != int64(len(maps)) {
		return fmt.Errorf("批量插入异常，期望影响行数 %d，实际 %d", len(maps), rowsAffected)
	}
	
	return nil
}

func (l *JSONLoader) insertSingle(ctx context.Context, exec Executor, data interface{}) error {
	// 使用反射构建INSERT语句
	val := reflect.ValueOf(data)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	
	if val.Kind() != reflect.Struct && val.Kind() != reflect.Map {
		return fmt.Errorf("不支持的data类型: %v", val.Kind())
	}
	
	// 提取列名和值
	var columns []string
	var placeholders []string
	var args []interface{}
	
	switch val.Kind() {
	case reflect.Map:
		// 处理map[string]interface{}
		mapVal, ok := val.Interface().(map[string]interface{})
		if !ok {
			return fmt.Errorf("不支持的map类型，期望map[string]interface{}")
		}
		for key, value := range mapVal {
			columns = append(columns, key)
			placeholders = append(placeholders, "?")
			args = append(args, value)
		}
	case reflect.Struct:
		// 处理结构体
		typ := val.Type()
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			// 跳过非导出字段
			if !field.IsExported() {
				continue
			}
			
			// 获取字段名（使用json标签或字段名）
			columnName := field.Name
			if jsonTag := field.Tag.Get("json"); jsonTag != "" {
				// 解析json标签，获取列名
				parts := strings.Split(jsonTag, ",")
				if parts[0] != "" && parts[0] != "-" {
					columnName = parts[0]
				}
			}
			
			columns = append(columns, columnName)
			placeholders = append(placeholders, "?")
			args = append(args, val.Field(i).Interface())
		}
	}
	
	if len(columns) == 0 {
		return fmt.Errorf("没有可插入的字段")
	}
	
	// 构建INSERT语句
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		l.Table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))
	
	// 执行插入
	result, err := exec.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("插入数据失败: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取影响行数失败: %w", err)
	}
	
	if rowsAffected != 1 {
		return fmt.Errorf("插入数据异常，影响行数: %d", rowsAffected)
	}
	
	return nil
}

// FixtureManager 数据填充管理器
type FixtureManager struct {
	db      *sql.DB
	loaders map[string]Loader
	order   []string // 依赖顺序
}

// NewFixtureManager 创建数据填充管理器
func NewFixtureManager(db *sql.DB) *FixtureManager {
	return &FixtureManager{
		db:      db,
		loaders: make(map[string]Loader),
		order:   make([]string, 0),
	}
}

// AddLoader 添加数据加载器
func (m *FixtureManager) AddLoader(table string, loader Loader) {
	m.loaders[table] = loader
	m.order = append(m.order, table)
}

// LoadAll 加载所有数据
func (m *FixtureManager) LoadAll(ctx context.Context) error {
	// 开始事务
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	
	// 确保事务回滚，记录可能的错误
	var rollbackErr error
	defer func() {
		if rollbackErr = tx.Rollback(); rollbackErr != nil && rollbackErr != sql.ErrTxDone {
			// 记录回滚错误，但不要掩盖原始错误
			// 在实际应用中，可以记录到日志系统
			log.Printf("事务回滚失败: %v", rollbackErr)
		}
	}()
	
	// 按顺序加载数据
	for _, table := range m.order {
		loader, ok := m.loaders[table]
		if !ok {
			continue
		}
		
		if err := loader.Load(ctx, tx, nil); err != nil {
			return fmt.Errorf("加载表 %s 数据失败: %w", table, err)
		}
	}
	
	// 提交事务
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}
	
	// 提交成功后，标记事务已完成，防止回滚错误
	rollbackErr = sql.ErrTxDone
	return nil
}

// ClearAll 清空所有数据
func (m *FixtureManager) ClearAll(ctx context.Context) error {
	// 按相反顺序清空数据（处理外键约束）
	for i := len(m.order) - 1; i >= 0; i-- {
		table := m.order[i]
		loader, ok := m.loaders[table]
		if !ok {
			continue
		}
		
		if err := loader.Clear(ctx, m.db); err != nil {
			return fmt.Errorf("清空表 %s 数据失败: %w", table, err)
		}
	}
	
	return nil
}

// LoadFromDirectory 从目录加载所有JSON文件
func LoadFromDirectory(ctx context.Context, db *sql.DB, dirPath string) error {
	files, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("读取目录失败: %w", err)
	}
	
	manager := NewFixtureManager(db)
	
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		
		if strings.HasSuffix(file.Name(), ".json") {
			tableName := strings.TrimSuffix(file.Name(), ".json")
			filePath := filepath.Join(dirPath, file.Name())
			
			loader := NewJSONLoader(filePath, tableName)
			manager.AddLoader(tableName, loader)
		}
	}
	
	return manager.LoadAll(ctx)
}