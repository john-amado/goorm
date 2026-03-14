package builder

import (
	"context"
	"database/sql"
	"fmt"
)

// Distinct 设置DISTINCT查询
func (qb *QueryBuilder) Distinct() *QueryBuilder {
	qb.distinct = true
	return qb
}

// GroupBy 添加GROUP BY子句
func (qb *QueryBuilder) GroupBy(fields ...string) *QueryBuilder {
	qb.groupBy = append(qb.groupBy, fields...)
	return qb
}

// Having 添加HAVING条件
func (qb *QueryBuilder) Having(cond string, args ...interface{}) *QueryBuilder {
	qb.havingClauses = append(qb.havingClauses, cond)
	qb.havingArgs = append(qb.havingArgs, args...)
	return qb
}

// HavingEq HAVING等于条件
func (qb *QueryBuilder) HavingEq(field string, value interface{}) *QueryBuilder {
	return qb.Having(field+" = ?", value)
}

// HavingGt HAVING大于条件
func (qb *QueryBuilder) HavingGt(field string, value interface{}) *QueryBuilder {
	return qb.Having(field+" > ?", value)
}

// HavingGte HAVING大于等于条件
func (qb *QueryBuilder) HavingGte(field string, value interface{}) *QueryBuilder {
	return qb.Having(field+" >= ?", value)
}

// HavingLt HAVING小于条件
func (qb *QueryBuilder) HavingLt(field string, value interface{}) *QueryBuilder {
	return qb.Having(field+" < ?", value)
}

// HavingLte HAVING小于等于条件
func (qb *QueryBuilder) HavingLte(field string, value interface{}) *QueryBuilder {
	return qb.Having(field+" <= ?", value)
}

// Count 执行COUNT查询
func (qb *QueryBuilder) Count(ctx context.Context) (int64, error) {
	// 保存原始columns
	originalColumns := qb.columns
	originalDistinct := qb.distinct
	
	// 设置COUNT查询
	qb.columns = []string{"COUNT(*)"}
	qb.distinct = false
	
	// 执行查询
	row := qb.QueryRow(ctx)
	var count int64
	err := row.Scan(&count)
	
	// 恢复原始状态
	qb.columns = originalColumns
	qb.distinct = originalDistinct
	
	return count, err
}

// CountDistinct 执行COUNT(DISTINCT column)查询
func (qb *QueryBuilder) CountDistinct(ctx context.Context, column string) (int64, error) {
	originalColumns := qb.columns
	originalDistinct := qb.distinct
	
	qb.columns = []string{fmt.Sprintf("COUNT(DISTINCT %s)", column)}
	qb.distinct = false
	
	row := qb.QueryRow(ctx)
	var count int64
	err := row.Scan(&count)
	
	qb.columns = originalColumns
	qb.distinct = originalDistinct
	
	return count, err
}

// Sum 执行SUM查询
func (qb *QueryBuilder) Sum(ctx context.Context, column string) (float64, error) {
	originalColumns := qb.columns
	originalDistinct := qb.distinct
	
	qb.columns = []string{fmt.Sprintf("SUM(%s)", column)}
	qb.distinct = false
	
	row := qb.QueryRow(ctx)
	var sum sql.NullFloat64
	err := row.Scan(&sum)
	
	qb.columns = originalColumns
	qb.distinct = originalDistinct
	
	if err != nil {
		return 0, err
	}
	return sum.Float64, nil
}

// Avg 执行AVG查询
func (qb *QueryBuilder) Avg(ctx context.Context, column string) (float64, error) {
	originalColumns := qb.columns
	originalDistinct := qb.distinct
	
	qb.columns = []string{fmt.Sprintf("AVG(%s)", column)}
	qb.distinct = false
	
	row := qb.QueryRow(ctx)
	var avg sql.NullFloat64
	err := row.Scan(&avg)
	
	qb.columns = originalColumns
	qb.distinct = originalDistinct
	
	if err != nil {
		return 0, err
	}
	return avg.Float64, nil
}

// Max 执行MAX查询
func (qb *QueryBuilder) Max(ctx context.Context, column string) (interface{}, error) {
	originalColumns := qb.columns
	originalDistinct := qb.distinct
	
	qb.columns = []string{fmt.Sprintf("MAX(%s)", column)}
	qb.distinct = false
	
	row := qb.QueryRow(ctx)
	var result interface{}
	err := row.Scan(&result)
	
	qb.columns = originalColumns
	qb.distinct = originalDistinct
	
	return result, err
}

// ForUpdate 添加FOR UPDATE锁
func (qb *QueryBuilder) ForUpdate() *QueryBuilder {
	qb.lock = LockConfig{Mode: "FOR UPDATE"}
	return qb
}

// ForUpdateWithConfig 使用配置添加FOR UPDATE锁
func (qb *QueryBuilder) ForUpdateWithConfig(timeout int, noWait, skipLocked bool) *QueryBuilder {
	qb.lock = LockConfig{
		Mode:       "FOR UPDATE",
		Timeout:    timeout,
		NoWait:     noWait,
		SkipLocked: skipLocked,
	}
	return qb
}

// ForShare 添加FOR SHARE锁
func (qb *QueryBuilder) ForShare() *QueryBuilder {
	qb.lock = LockConfig{Mode: "FOR SHARE"}
	return qb
}

// ForShareWithConfig 使用配置添加FOR SHARE锁
func (qb *QueryBuilder) ForShareWithConfig(timeout int, noWait, skipLocked bool) *QueryBuilder {
	qb.lock = LockConfig{
		Mode:       "FOR SHARE",
		Timeout:    timeout,
		NoWait:     noWait,
		SkipLocked: skipLocked,
	}
	return qb
}

// ClearLock 清除锁配置
func (qb *QueryBuilder) ClearLock() *QueryBuilder {
	qb.lock = LockConfig{}
	return qb
}

// Min 执行MIN查询
func (qb *QueryBuilder) Min(ctx context.Context, column string) (interface{}, error) {
	originalColumns := qb.columns
	originalDistinct := qb.distinct
	
	qb.columns = []string{fmt.Sprintf("MIN(%s)", column)}
	qb.distinct = false
	
	row := qb.QueryRow(ctx)
	var result interface{}
	err := row.Scan(&result)
	
	qb.columns = originalColumns
	qb.distinct = originalDistinct
	
	return result, err
}