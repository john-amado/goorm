package builder

// Join 添加INNER JOIN子句
func (qb *QueryBuilder) Join(table, onCondition string) *QueryBuilder {
	qb.joinClauses = append(qb.joinClauses, "INNER JOIN "+table+" ON "+onCondition)
	return qb
}

// LeftJoin 添加LEFT JOIN子句
func (qb *QueryBuilder) LeftJoin(table, onCondition string) *QueryBuilder {
	qb.joinClauses = append(qb.joinClauses, "LEFT JOIN "+table+" ON "+onCondition)
	return qb
}

// RightJoin 添加RIGHT JOIN子句
func (qb *QueryBuilder) RightJoin(table, onCondition string) *QueryBuilder {
	qb.joinClauses = append(qb.joinClauses, "RIGHT JOIN "+table+" ON "+onCondition)
	return qb
}

// CrossJoin 添加CROSS JOIN子句
func (qb *QueryBuilder) CrossJoin(table string) *QueryBuilder {
	qb.joinClauses = append(qb.joinClauses, "CROSS JOIN "+table)
	return qb
}

// JoinOn 添加JOIN子句（自定义）
func (qb *QueryBuilder) JoinOn(joinType, table, onCondition string) *QueryBuilder {
	qb.joinClauses = append(qb.joinClauses, joinType+" JOIN "+table+" ON "+onCondition)
	return qb
}