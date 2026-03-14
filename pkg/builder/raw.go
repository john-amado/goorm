package builder

import (
	"context"
	"database/sql"
)

// RawQuery 原生SQL查询
type RawQuery struct {
	exec sqlExecutor
}

// Raw 创建原生SQL查询
func (qb *QueryBuilder) Raw() *RawQuery {
	return &RawQuery{exec: qb.exec}
}

// Exec 执行原生SQL（不返回结果集）
func (rq *RawQuery) Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return rq.exec.ExecContext(ctx, query, args...)
}

// Query 执行原生SQL查询，返回结果集
func (rq *RawQuery) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return rq.exec.QueryContext(ctx, query, args...)
}

// QueryRow 执行原生SQL查询，返回单行
func (rq *RawQuery) QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return rq.exec.QueryRowContext(ctx, query, args...)
}

// Scan 执行查询并将结果扫描到结构体切片
// scannerFunc: 扫描函数，如 model.ScanUser
func (rq *RawQuery) Scan(ctx context.Context, scannerFunc func(rows *sql.Rows) (interface{}, error), query string, args ...interface{}) ([]interface{}, error) {
	rows, err := rq.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []interface{}
	for rows.Next() {
		result, err := scannerFunc(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	
	if err := rows.Err(); err != nil {
		return nil, err
	}
	
	return results, nil
}

// ScanOne 执行查询并将单行结果扫描到结构体
func (rq *RawQuery) ScanOne(ctx context.Context, scannerFunc func(row *sql.Row) (interface{}, error), query string, args ...interface{}) (interface{}, error) {
	row := rq.QueryRow(ctx, query, args...)
	return scannerFunc(row)
}