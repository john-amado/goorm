package builder

import "fmt"

// WhereEq 等于条件
func (qb *QueryBuilder) WhereEq(field string, value interface{}) *QueryBuilder {
	return qb.Where(field+" = ?", value)
}

// WhereNeq 不等于条件
func (qb *QueryBuilder) WhereNeq(field string, value interface{}) *QueryBuilder {
	return qb.Where(field+" != ?", value)
}

// WhereGt 大于条件
func (qb *QueryBuilder) WhereGt(field string, value interface{}) *QueryBuilder {
	return qb.Where(field+" > ?", value)
}

// WhereGte 大于等于条件
func (qb *QueryBuilder) WhereGte(field string, value interface{}) *QueryBuilder {
	return qb.Where(field+" >= ?", value)
}

// WhereLt 小于条件
func (qb *QueryBuilder) WhereLt(field string, value interface{}) *QueryBuilder {
	return qb.Where(field+" < ?", value)
}

// WhereLte 小于等于条件
func (qb *QueryBuilder) WhereLte(field string, value interface{}) *QueryBuilder {
	return qb.Where(field+" <= ?", value)
}

// WhereLike LIKE条件
func (qb *QueryBuilder) WhereLike(field string, value string) *QueryBuilder {
	return qb.Where(field+" LIKE ?", value)
}

// WhereNotLike NOT LIKE条件
func (qb *QueryBuilder) WhereNotLike(field string, value string) *QueryBuilder {
	return qb.Where(field+" NOT LIKE ?", value)
}

// WhereIn IN条件
func (qb *QueryBuilder) WhereIn(field string, values ...interface{}) *QueryBuilder {
	if len(values) == 0 {
		// 空IN条件，总是返回false
		return qb.Where("1 = 0")
	}
	placeholders := ""
	for i := 0; i < len(values); i++ {
		if i > 0 {
			placeholders += ", "
		}
		placeholders += "?"
	}
	return qb.Where(field+" IN ("+placeholders+")", values...)
}

// WhereNotIn NOT IN条件
func (qb *QueryBuilder) WhereNotIn(field string, values ...interface{}) *QueryBuilder {
	if len(values) == 0 {
		// 空NOT IN条件，总是返回true
		return qb.Where("1 = 1")
	}
	placeholders := ""
	for i := 0; i < len(values); i++ {
		if i > 0 {
			placeholders += ", "
		}
		placeholders += "?"
	}
	return qb.Where(field+" NOT IN ("+placeholders+")", values...)
}

// WhereBetween BETWEEN条件
func (qb *QueryBuilder) WhereBetween(field string, min, max interface{}) *QueryBuilder {
	return qb.Where(field+" BETWEEN ? AND ?", min, max)
}

// WhereNotBetween NOT BETWEEN条件
func (qb *QueryBuilder) WhereNotBetween(field string, min, max interface{}) *QueryBuilder {
	return qb.Where(field+" NOT BETWEEN ? AND ?", min, max)
}

// WhereIsNull IS NULL条件
func (qb *QueryBuilder) WhereIsNull(field string) *QueryBuilder {
	return qb.Where(field+" IS NULL")
}

// WhereNotNull IS NOT NULL条件
func (qb *QueryBuilder) WhereNotNull(field string) *QueryBuilder {
	return qb.Where(field+" IS NOT NULL")
}

// WhereSubquery 子查询条件
func (qb *QueryBuilder) WhereSubquery(field string, operator string, subquery *QueryBuilder) *QueryBuilder {
	sql, args := subquery.BuildSelect()
	// 子查询需要括号
	condition := fmt.Sprintf("%s %s (%s)", field, operator, sql)
	return qb.Where(condition, args...)
}

// WhereInSubquery IN子查询条件
func (qb *QueryBuilder) WhereInSubquery(field string, subquery *QueryBuilder) *QueryBuilder {
	return qb.WhereSubquery(field, "IN", subquery)
}

// WhereNotInSubquery NOT IN子查询条件
func (qb *QueryBuilder) WhereNotInSubquery(field string, subquery *QueryBuilder) *QueryBuilder {
	return qb.WhereSubquery(field, "NOT IN", subquery)
}