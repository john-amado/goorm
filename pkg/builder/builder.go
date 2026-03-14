package builder

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"strings"

	"goorm/pkg/driver"
	"goorm/pkg/mapper"
	"goorm/pkg/refcache"
)

type sqlExecutor interface {
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
}

// ConditionFunc 预加载条件函数类型
type ConditionFunc func(*QueryBuilder)

// WithConfig 预加载配置
type WithConfig struct {
	// Relation 关联关系名（支持嵌套，如 "Posts.Comments"）
	Relation string

	// Condition 预加载条件函数
	Condition ConditionFunc

	// ParentRelation 父级关系名（用于嵌套预加载）
	ParentRelation string

	// IsCount 是否为计数关联（WithCount）
	IsCount bool

	// CountField 计数字段名（如 "ArticlesCount"）
	CountField string
}

// LockConfig 锁配置
type LockConfig struct {
	// Mode 锁模式：FOR UPDATE, FOR SHARE等
	Mode string

	// Timeout 锁等待超时时间（秒），0表示不超时
	Timeout int

	// NoWait 是否不等待锁（NOWAIT）
	NoWait bool

	// SkipLocked 是否跳过已锁定的行（SKIP LOCKED）
	SkipLocked bool
}

type QueryBuilder struct {
	exec           sqlExecutor
	meta           mapper.TableMeta
	driver         driver.Driver
	table          string
	columns        []string
	distinct       bool
	whereCondition Condition
	joinClauses    []string
	groupBy        []string
	havingClauses  []string
	havingArgs     []interface{}
	limit          *int
	offset         *int
	orderBy        []string
	lock           LockConfig
	withClauses    map[string]*WithConfig
	cacheConfig    CacheConfig
}

// dialect 获取方言接口
func (qb *QueryBuilder) dialect() driver.Dialect {
	if dialect, ok := qb.driver.(driver.Dialect); ok {
		return dialect
	}
	// 包装为方言
	return driver.AsDialect(qb.driver, "unknown")
}

// quoteIdentifier 引用标识符（表名、列名等）
func (qb *QueryBuilder) quoteIdentifier(name string) string {
	return qb.dialect().QuoteIdentifier(name)
}

// quoteIdentifiers 引用多个标识符
func (qb *QueryBuilder) quoteIdentifiers(names []string) []string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = qb.quoteIdentifier(name)
	}
	return quoted
}

func New(db *sql.DB, meta mapper.TableMeta) *QueryBuilder {
	return &QueryBuilder{
		exec:        db,
		meta:        meta,
		driver:      driver.NewMySQLDriver(),
		table:       meta.TableName(),
		columns:     meta.ColumnNames(),
		cacheConfig: defaultCacheConfig,
	}
}

func NewWithDriver(db *sql.DB, meta mapper.TableMeta, drv driver.Driver) *QueryBuilder {
	return &QueryBuilder{
		exec:        db,
		meta:        meta,
		driver:      drv,
		table:       meta.TableName(),
		columns:     meta.ColumnNames(),
		cacheConfig: defaultCacheConfig,
	}
}

func NewWithTx(tx *sql.Tx, meta mapper.TableMeta) *QueryBuilder {
	return &QueryBuilder{
		exec:        tx,
		meta:        meta,
		driver:      driver.NewMySQLDriver(),
		table:       meta.TableName(),
		columns:     meta.ColumnNames(),
		cacheConfig: defaultCacheConfig,
	}
}

func (qb *QueryBuilder) BeginTx(ctx context.Context, opts *sql.TxOptions) (*QueryBuilder, error) {
	db, ok := qb.exec.(*sql.DB)
	if !ok {
		return nil, fmt.Errorf("cannot begin transaction: current executor is not a *sql.DB")
	}
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &QueryBuilder{
		exec:        tx,
		meta:        qb.meta,
		driver:      qb.driver,
		table:       qb.meta.TableName(),
		columns:     qb.meta.ColumnNames(),
		cacheConfig: qb.cacheConfig,
	}, nil
}

func (qb *QueryBuilder) Commit() error {
	tx, ok := qb.exec.(*sql.Tx)
	if !ok {
		return fmt.Errorf("cannot commit: current executor is not a *sql.Tx")
	}
	return tx.Commit()
}

func (qb *QueryBuilder) Rollback() error {
	tx, ok := qb.exec.(*sql.Tx)
	if !ok {
		return fmt.Errorf("cannot rollback: current executor is not a *sql.Tx")
	}
	return tx.Rollback()
}

func (qb *QueryBuilder) Select(cols ...string) *QueryBuilder {
	if len(cols) == 0 {
		qb.columns = qb.meta.ColumnNames()
	} else {
		qb.columns = cols
	}
	return qb
}

func (qb *QueryBuilder) Where(cond string, args ...interface{}) *QueryBuilder {
	newCond := NewCondition(cond, args...)
	if qb.whereCondition == nil {
		qb.whereCondition = newCond
	} else {
		qb.whereCondition = NewAndCondition(qb.whereCondition, newCond)
	}
	return qb
}

// OrWhere 添加OR条件
func (qb *QueryBuilder) OrWhere(cond string, args ...interface{}) *QueryBuilder {
	newCond := NewCondition(cond, args...)
	if qb.whereCondition == nil {
		qb.whereCondition = newCond
	} else {
		qb.whereCondition = NewOrCondition(qb.whereCondition, newCond)
	}
	return qb
}

// WhereCond 添加自定义条件
func (qb *QueryBuilder) WhereCond(cond Condition) *QueryBuilder {
	if qb.whereCondition == nil {
		qb.whereCondition = cond
	} else {
		qb.whereCondition = NewAndCondition(qb.whereCondition, cond)
	}
	return qb
}

func (qb *QueryBuilder) Limit(n int) *QueryBuilder {
	qb.limit = &n
	return qb
}

func (qb *QueryBuilder) Offset(n int) *QueryBuilder {
	qb.offset = &n
	return qb
}

func (qb *QueryBuilder) OrderBy(field string, asc bool) *QueryBuilder {
	direction := "ASC"
	if !asc {
		direction = "DESC"
	}
	qb.orderBy = append(qb.orderBy, fmt.Sprintf("%s %s", field, direction))
	return qb
}

func (qb *QueryBuilder) BuildSelect() (string, []interface{}) {
	// 处理列名
	columns := "*"
	if len(qb.columns) > 0 {
		// 引用列名（只引用简单标识符）
		quotedColumns := make([]string, len(qb.columns))
		for i, col := range qb.columns {
			if strings.ContainsAny(col, " ()*+/-") {
				// 包含运算符或函数，不引用
				quotedColumns[i] = col
			} else {
				quotedColumns[i] = qb.quoteIdentifier(col)
			}
		}
		columns = strings.Join(quotedColumns, ", ")
	}

	// 处理DISTINCT
	selectKeyword := "SELECT"
	if qb.distinct {
		selectKeyword = "SELECT DISTINCT"
	}

	// 引用表名
	quotedTable := qb.quoteIdentifier(qb.table)
	query := fmt.Sprintf("%s %s FROM %s", selectKeyword, columns, quotedTable)
	var args []interface{}

	// 处理JOIN
	if len(qb.joinClauses) > 0 {
		for _, joinClause := range qb.joinClauses {
			query += " " + joinClause
		}
	}

	// 处理WHERE条件
	if qb.whereCondition != nil {
		sql, condArgs := qb.whereCondition.Build(qb.driver, len(args))
		query += " WHERE " + sql
		args = append(args, condArgs...)
	}

	// 处理GROUP BY
	if len(qb.groupBy) > 0 {
		// 引用GROUP BY字段
		quotedGroupBy := make([]string, len(qb.groupBy))
		for i, field := range qb.groupBy {
			quotedGroupBy[i] = qb.quoteIdentifier(field)
		}
		query += " GROUP BY " + strings.Join(quotedGroupBy, ", ")
	}

	// 处理HAVING条件
	if len(qb.havingClauses) > 0 {
		havingClauses := make([]string, len(qb.havingClauses))
		startIdx := len(args) // WHERE参数之后开始
		for i, clause := range qb.havingClauses {
			// 简单替换: 假设每个having子句只有一个"?"
			havingClauses[i] = strings.Replace(clause, "?", qb.driver.Placeholder(startIdx+i), 1)
		}
		query += " HAVING " + strings.Join(havingClauses, " AND ")
		args = append(args, qb.havingArgs...)
	}

	// 处理ORDER BY
	if len(qb.orderBy) > 0 {
		// 处理ORDER BY字段，可能包含ASC/DESC
		quotedOrderBy := make([]string, len(qb.orderBy))
		for i, expr := range qb.orderBy {
			parts := strings.Fields(expr)
			if len(parts) == 2 && (strings.ToUpper(parts[1]) == "ASC" || strings.ToUpper(parts[1]) == "DESC") {
				// 格式: "field ASC" 或 "field DESC"
				quotedOrderBy[i] = qb.quoteIdentifier(parts[0]) + " " + parts[1]
			} else if len(parts) == 1 {
				// 只有字段名
				quotedOrderBy[i] = qb.quoteIdentifier(expr)
			} else {
				// 复杂表达式，不引用
				quotedOrderBy[i] = expr
			}
		}
		query += " ORDER BY " + strings.Join(quotedOrderBy, ", ")
	}

	// 处理分页（使用方言特定的语法）
	limit := 0
	offset := 0
	if qb.limit != nil {
		limit = *qb.limit
	}
	if qb.offset != nil {
		offset = *qb.offset
	}
	if limit > 0 || offset > 0 {
		query += qb.dialect().BuildPagination(limit, offset)
	}

	// 处理锁
	lockClause := qb.buildLockClause()
	if lockClause != "" {
		query += " " + lockClause
	}

	return query, args
}

// BuildWhere 构建WHERE条件SQL和参数
func (qb *QueryBuilder) BuildWhere() (string, []interface{}) {
	if qb.whereCondition == nil {
		return "", nil
	}
	sql, args := qb.whereCondition.Build(qb.driver, 0)
	return sql, args
}

// buildLockClause 构建锁子句
func (qb *QueryBuilder) buildLockClause() string {
	if qb.lock.Mode == "" {
		return ""
	}

	lockClause := qb.lock.Mode

	// 添加超时配置
	if qb.lock.Timeout > 0 {
		lockClause += fmt.Sprintf(" WAIT %d", qb.lock.Timeout)
	}

	// 添加NOWAIT选项
	if qb.lock.NoWait {
		lockClause += " NOWAIT"
	}

	// 添加SKIP LOCKED选项
	if qb.lock.SkipLocked {
		lockClause += " SKIP LOCKED"
	}

	return lockClause
}

func (qb *QueryBuilder) Query(ctx context.Context) (*sql.Rows, error) {
	query, args := qb.BuildSelect()
	return qb.exec.QueryContext(ctx, query, args...)
}

func (qb *QueryBuilder) QueryRow(ctx context.Context) *sql.Row {
	query, args := qb.BuildSelect()
	return qb.exec.QueryRowContext(ctx, query, args...)
}

func (qb *QueryBuilder) Insert(ctx context.Context, entity interface{}) (sql.Result, error) {
	values, err := qb.meta.ColumnValues(entity)
	if err != nil {
		return nil, err
	}
	placeholders := driver.Placeholders(qb.driver, len(values))
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", qb.table, strings.Join(qb.meta.ColumnNames(), ", "), placeholders)
	return qb.exec.ExecContext(ctx, query, values...)
}

func (qb *QueryBuilder) Update(ctx context.Context, entity interface{}) (sql.Result, error) {
	values, err := qb.meta.ColumnValues(entity)
	if err != nil {
		return nil, err
	}
	setClauses := make([]string, len(qb.meta.ColumnNames()))
	for i, col := range qb.meta.ColumnNames() {
		setClauses[i] = fmt.Sprintf("%s = %s", col, qb.driver.Placeholder(i))
	}
	query := fmt.Sprintf("UPDATE %s SET %s", qb.table, strings.Join(setClauses, ", "))
	if qb.whereCondition != nil {
		startIdx := len(setClauses)
		sql, condArgs := qb.whereCondition.Build(qb.driver, startIdx)
		query += " WHERE " + sql
		values = append(values, condArgs...)
	}
	return qb.exec.ExecContext(ctx, query, values...)
}

func (qb *QueryBuilder) Delete(ctx context.Context) (sql.Result, error) {
	query := fmt.Sprintf("DELETE FROM %s", qb.table)
	var args []interface{}
	if qb.whereCondition != nil {
		sql, condArgs := qb.whereCondition.Build(qb.driver, 0)
		query += " WHERE " + sql
		args = condArgs
	}
	return qb.exec.ExecContext(ctx, query, args...)
}

// With 添加预加载关联
func (qb *QueryBuilder) With(relations ...string) *QueryBuilder {
	if qb.withClauses == nil {
		qb.withClauses = make(map[string]*WithConfig)
	}
	for _, rel := range relations {
		qb.withClauses[rel] = &WithConfig{
			Relation:  rel,
			Condition: nil,
			IsCount:   false,
		}
	}
	return qb
}

// WithFunc 添加带条件的预加载关联
func (qb *QueryBuilder) WithFunc(relation string, condition ConditionFunc) *QueryBuilder {
	if qb.withClauses == nil {
		qb.withClauses = make(map[string]*WithConfig)
	}
	qb.withClauses[relation] = &WithConfig{
		Relation:  relation,
		Condition: condition,
		IsCount:   false,
	}
	return qb
}

// WithCount 添加关联计数
func (qb *QueryBuilder) WithCount(relation string, countField ...string) *QueryBuilder {
	if qb.withClauses == nil {
		qb.withClauses = make(map[string]*WithConfig)
	}

	fieldName := relation + "Count"
	if len(countField) > 0 && countField[0] != "" {
		fieldName = countField[0]
	}

	qb.withClauses[relation] = &WithConfig{
		Relation:   relation,
		Condition:  nil,
		IsCount:    true,
		CountField: fieldName,
	}
	return qb
}

// Load 加载预加载的关联数据
func (qb *QueryBuilder) Load(ctx context.Context, models interface{}) error {
	if qb.withClauses == nil || len(qb.withClauses) == 0 {
		return nil // 没有预加载关系
	}

	// 获取模型切片的值
	val := reflect.ValueOf(models)
	if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("models必须是指向切片的指针")
	}

	sliceVal := val.Elem()
	if sliceVal.Len() == 0 {
		return nil // 空切片，无需加载
	}

	// 获取第一个元素以获取类型信息
	elemType := sliceVal.Type().Elem()
	if elemType.Kind() != reflect.Struct {
		return fmt.Errorf("切片元素必须是结构体")
	}

	// 获取模型的关联元数据
	metaValue := reflect.ValueOf(qb.meta)
	assocMethod := metaValue.MethodByName("Associations")
	if !assocMethod.IsValid() {
		return fmt.Errorf("元数据没有Associations方法")
	}

	assocResults := assocMethod.Call(nil)
	if len(assocResults) == 0 {
		return fmt.Errorf("Associations方法返回空结果")
	}

	associations := assocResults[0].Interface().([]AssociationInfo)

	// 提取所有模型的主键值
	primaryKeys := make([]interface{}, sliceVal.Len())
	for i := 0; i < sliceVal.Len(); i++ {
		model := sliceVal.Index(i)
		idField := model.FieldByName("ID")
		if !idField.IsValid() {
			return fmt.Errorf("模型缺少ID字段")
		}
		primaryKeys[i] = idField.Interface()
	}

	// 按关联配置处理
	for _, config := range qb.withClauses {
		if config == nil {
			continue
		}

		// 解析嵌套关系（如 "Posts.Comments"）
		parts := strings.Split(config.Relation, ".")
		rootRel := parts[0]

		// 查找匹配的关联信息
		var targetAssoc *AssociationInfo
		for i := range associations {
			if associations[i].FieldName == rootRel {
				targetAssoc = &associations[i]
				break
			}
		}
		if targetAssoc == nil {
			return fmt.Errorf("未找到关联关系: %s", rootRel)
		}

		// 处理嵌套预加载
		if len(parts) > 1 {
			// 嵌套关系：需要递归加载
			return qb.loadNestedAssociations(ctx, sliceVal, primaryKeys, targetAssoc, config, parts)
		}

		// 处理简单关系
		if config.IsCount {
			// 关联计数逻辑
			if err := qb.loadAssociationCount(ctx, sliceVal, primaryKeys, targetAssoc, config); err != nil {
				return err
			}
		} else {
			// 关联数据加载逻辑
			if err := qb.loadAssociationData(ctx, sliceVal, primaryKeys, targetAssoc, config); err != nil {
				return err
			}
		}
	}

	return nil
}

// loadAssociationCount 加载关联计数
func (qb *QueryBuilder) loadAssociationCount(ctx context.Context, sliceVal reflect.Value, primaryKeys []interface{}, assoc *AssociationInfo, config *WithConfig) error {
	// 根据关联类型构建计数查询
	var countQuery string
	var args []interface{}

	switch assoc.AssociationType {
	case "has_many":
		// SELECT foreign_key, COUNT(*) FROM target_table WHERE foreign_key IN (?) GROUP BY foreign_key
		countQuery = fmt.Sprintf("SELECT %s, COUNT(*) FROM %s WHERE %s IN (%s) GROUP BY %s",
			assoc.ForeignKey,
			qb.quoteIdentifier(assoc.TargetModel),
			assoc.ForeignKey,
			qb.buildPlaceholders(len(primaryKeys)),
			assoc.ForeignKey)
		args = primaryKeys

	case "many_to_many":
		// 通过连接表计数
		joinTable := assoc.JoinTable
		if joinTable == "" {
			// 默认连接表名：当前模型名_目标模型名（小写下划线）
			joinTable = strings.ToLower(qb.meta.TableName() + "_" + assoc.TargetModel)
		}
		sourceForeignKey := qb.meta.TableName() + "_id"

		countQuery = fmt.Sprintf("SELECT %s, COUNT(*) FROM %s WHERE %s IN (%s) GROUP BY %s",
			sourceForeignKey,
			qb.quoteIdentifier(joinTable),
			sourceForeignKey,
			qb.buildPlaceholders(len(primaryKeys)),
			sourceForeignKey)
		args = primaryKeys

	default:
		return fmt.Errorf("关联类型不支持计数: %s", assoc.AssociationType)
	}

	// 执行计数查询
	rows, err := qb.exec.QueryContext(ctx, countQuery, args...)
	if err != nil {
		return fmt.Errorf("执行计数查询失败: %w", err)
	}
	defer rows.Close()

	// 创建主键到计数的映射
	countMap := make(map[interface{}]int)
	for rows.Next() {
		var key interface{}
		var count int
		if err := rows.Scan(&key, &count); err != nil {
			return fmt.Errorf("扫描计数结果失败: %w", err)
		}
		countMap[key] = count
	}

	// 将计数设置到模型字段
	for i := 0; i < sliceVal.Len(); i++ {
		model := sliceVal.Index(i)
		countField := model.FieldByName(config.CountField)
		if !countField.IsValid() {
			// 如果计数字段不存在，跳过
			continue
		}
		if !countField.CanSet() {
			return fmt.Errorf("计数字段不可设置: %s", config.CountField)
		}

		pk := primaryKeys[i]
		count := countMap[pk]
		countField.SetInt(int64(count))
	}

	return nil
}

// loadAssociationData 加载关联数据
func (qb *QueryBuilder) loadAssociationData(ctx context.Context, sliceVal reflect.Value, primaryKeys []interface{}, assoc *AssociationInfo, config *WithConfig) error {
	// 根据关联类型构建查询
	var query string
	var args []interface{}

	switch assoc.AssociationType {
	case "has_many":
		// SELECT * FROM target_table WHERE foreign_key IN (?)
		// 构建基础查询
		baseQuery := fmt.Sprintf("SELECT * FROM %s WHERE %s IN (%s)",
			qb.quoteIdentifier(assoc.TargetModel),
			assoc.ForeignKey,
			qb.buildPlaceholders(len(primaryKeys)))

		// 应用条件函数
		if config.Condition != nil {
			// 创建临时QueryBuilder来构建条件
			// 这里我们创建一个简单的QueryBuilder，只用于构建WHERE条件
			// 注意：这个QueryBuilder不会实际执行查询
			tempQb := &QueryBuilder{
				table:  assoc.TargetModel,
				driver: qb.driver,
			}

			// 应用条件函数
			config.Condition(tempQb)

			// 获取WHERE条件
			if tempQb.whereCondition != nil {
				whereSQL, whereArgs := tempQb.whereCondition.Build(qb.driver, 0)
				if whereSQL != "" {
					// 将条件添加到查询中
					baseQuery += " AND " + whereSQL
					args = append(primaryKeys, whereArgs...)
				} else {
					args = primaryKeys
				}
			} else {
				args = primaryKeys
			}
		} else {
			args = primaryKeys
		}

		query = baseQuery

		// 应用默认排序（如果配置了order_by标签）
		if assoc.OrderBy != "" {
			// 解析排序字段和方向
			parts := strings.Split(assoc.OrderBy, " ")
			field := parts[0]
			asc := true // 默认升序
			if len(parts) > 1 && strings.ToUpper(parts[1]) == "DESC" {
				asc = false
			}
			// 添加ORDER BY子句
			orderByClause := fmt.Sprintf(" ORDER BY %s", qb.quoteIdentifier(field))
			if !asc {
				orderByClause += " DESC"
			} else {
				orderByClause += " ASC"
			}
			query += orderByClause
		}

		// 执行查询
		rows, err := qb.exec.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("执行关联查询失败: %w", err)
		}
		defer rows.Close()

		// 创建外键到关联数据的映射
		// 使用interface{}作为键类型，因为外键值可能是不同类型
		assocDataMap := make(map[interface{}][]interface{})

		// 获取第一个模型以确定目标类型
		if sliceVal.Len() == 0 {
			return nil // 没有数据需要加载
		}

		firstModel := sliceVal.Index(0)
		assocField := firstModel.FieldByName(assoc.FieldName)
		if !assocField.IsValid() {
			return fmt.Errorf("关联字段不存在: %s", assoc.FieldName)
		}

		// 获取切片元素类型
		var elemType reflect.Type
		if assocField.Type().Kind() == reflect.Slice {
			elemType = assocField.Type().Elem()
		} else {
			return fmt.Errorf("关联字段必须是切片类型: %s", assoc.FieldName)
		}

		// 扫描所有关联数据
		for rows.Next() {
			// 创建新的目标模型实例
			elemPtr := reflect.New(elemType)
			elem := elemPtr.Elem()

			// 使用反射扫描行数据
			if err := qb.scanRowToStruct(rows, elemPtr.Interface()); err != nil {
				return fmt.Errorf("扫描关联数据失败: %w", err)
			}

			// 获取外键值
			foreignKeyField := findField(elem, assoc.ForeignKey)
			if !foreignKeyField.IsValid() {
				// 尝试其他可能的字段名
				// 外键字段名可能不同，如"user_id" vs "UserID"
				// 这里简化处理，实际应该更智能
				return fmt.Errorf("找不到外键字段: %s", assoc.ForeignKey)
			}

			foreignKeyValue := foreignKeyField.Interface()

			// 添加到映射
			assocDataMap[foreignKeyValue] = append(assocDataMap[foreignKeyValue], elem.Interface())
		}

		if err := rows.Err(); err != nil {
			return fmt.Errorf("遍历关联数据失败: %w", err)
		}

		// 将关联数据设置到每个模型
		for i := 0; i < sliceVal.Len(); i++ {
			model := sliceVal.Index(i)

			// 获取模型的主键值
			idField := model.FieldByName("ID")
			if !idField.IsValid() {
				return fmt.Errorf("模型缺少ID字段")
			}
			modelID := idField.Interface()

			// 获取关联数据
			assocData := assocDataMap[modelID]

			// 获取关联字段
			assocField := model.FieldByName(assoc.FieldName)
			if !assocField.IsValid() {
				continue // 字段不存在，跳过
			}
			if !assocField.CanSet() {
				return fmt.Errorf("关联字段不可设置: %s", assoc.FieldName)
			}

			// 创建切片并设置值
			slice := reflect.MakeSlice(assocField.Type(), len(assocData), len(assocData))
			for j, item := range assocData {
				slice.Index(j).Set(reflect.ValueOf(item))
			}
			assocField.Set(slice)
		}

		return nil

	case "belongs_to":
		// 收集所有外键值
		foreignKeys := make([]interface{}, sliceVal.Len())
		for i := 0; i < sliceVal.Len(); i++ {
			model := sliceVal.Index(i)
			foreignKeyField := findField(model, assoc.ForeignKey)
			if !foreignKeyField.IsValid() {
				return fmt.Errorf("找不到外键字段: %s", assoc.ForeignKey)
			}
			foreignKeys[i] = foreignKeyField.Interface()
		}

		// 去重
		uniqueKeys := make(map[interface{}]bool)
		var distinctKeys []interface{}
		for _, key := range foreignKeys {
			if !uniqueKeys[key] {
				uniqueKeys[key] = true
				distinctKeys = append(distinctKeys, key)
			}
		}

		if len(distinctKeys) == 0 {
			return nil // 没有外键值需要查询
		}

		// SELECT * FROM target_table WHERE references_field IN (?)
		// References字段指向目标表的主键
		referencesField := assoc.References
		if referencesField == "" {
			referencesField = "id" // 默认主键字段名
		}
		// 构建基础查询
		baseQuery := fmt.Sprintf("SELECT * FROM %s WHERE %s IN (%s)",
			qb.quoteIdentifier(assoc.TargetModel),
			referencesField,
			qb.buildPlaceholders(len(distinctKeys)))

		// 应用条件函数
		if config.Condition != nil {
			// 创建临时QueryBuilder来构建条件
			tempQb := &QueryBuilder{
				table:  assoc.TargetModel,
				driver: qb.driver,
			}

			// 应用条件函数
			config.Condition(tempQb)

			// 获取WHERE条件
			if tempQb.whereCondition != nil {
				whereSQL, whereArgs := tempQb.whereCondition.Build(qb.driver, 0)
				if whereSQL != "" {
					// 将条件添加到查询中
					baseQuery += " AND " + whereSQL
					args = append(distinctKeys, whereArgs...)
				} else {
					args = distinctKeys
				}
			} else {
				args = distinctKeys
			}
		} else {
			args = distinctKeys
		}

		query = baseQuery

		// 应用默认排序（如果配置了order_by标签）
		if assoc.OrderBy != "" {
			// 解析排序字段和方向
			parts := strings.Split(assoc.OrderBy, " ")
			field := parts[0]
			asc := true // 默认升序
			if len(parts) > 1 && strings.ToUpper(parts[1]) == "DESC" {
				asc = false
			}
			// 添加ORDER BY子句
			orderByClause := fmt.Sprintf(" ORDER BY %s", qb.quoteIdentifier(field))
			if !asc {
				orderByClause += " DESC"
			} else {
				orderByClause += " ASC"
			}
			query += orderByClause
		}

		// 执行查询
		rows, err := qb.exec.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("执行belongs_to查询失败: %w", err)
		}
		defer rows.Close()

		// 创建主键到关联数据的映射
		assocDataMap := make(map[interface{}]interface{})

		// 获取第一个模型以确定目标类型
		if sliceVal.Len() == 0 {
			return nil
		}

		firstModel := sliceVal.Index(0)
		assocField := firstModel.FieldByName(assoc.FieldName)
		if !assocField.IsValid() {
			return fmt.Errorf("关联字段不存在: %s", assoc.FieldName)
		}

		// 获取字段类型（应该是结构体或结构体指针）
		fieldType := assocField.Type()

		// 扫描所有关联数据
		for rows.Next() {
			// 创建新的目标模型实例
			var elem reflect.Value
			if fieldType.Kind() == reflect.Ptr {
				elem = reflect.New(fieldType.Elem())
			} else {
				elem = reflect.New(fieldType).Elem()
			}

			// 使用反射扫描行数据
			if err := qb.scanRowToStruct(rows, elem.Addr().Interface()); err != nil {
				return fmt.Errorf("扫描关联数据失败: %w", err)
			}

			// 获取主键值
			// 使用References字段，如果为空则使用"ID"
			pkFieldName := assoc.References
			if pkFieldName == "" {
				pkFieldName = "ID" // 默认主键字段名（结构体字段名）
			}
			idField := elem.FieldByName(pkFieldName)
			if !idField.IsValid() {
				// 尝试小写版本
				idField = elem.FieldByName(strings.ToLower(pkFieldName))
			}
			if !idField.IsValid() {
				// 尝试大写版本
				idField = elem.FieldByName(strings.ToUpper(pkFieldName))
			}
			if !idField.IsValid() {
				return fmt.Errorf("目标模型缺少主键字段: %s", pkFieldName)
			}
			idValue := idField.Interface()

			// 添加到映射
			if fieldType.Kind() == reflect.Ptr {
				assocDataMap[idValue] = elem.Interface()
			} else {
				assocDataMap[idValue] = elem.Interface()
			}
		}

		if err := rows.Err(); err != nil {
			return fmt.Errorf("遍历关联数据失败: %w", err)
		}

		// 将关联数据设置到每个模型
		for i := 0; i < sliceVal.Len(); i++ {
			model := sliceVal.Index(i)

			// 获取外键值
			foreignKeyField := findField(model, assoc.ForeignKey)
			if !foreignKeyField.IsValid() {
				continue
			}
			foreignKeyValue := foreignKeyField.Interface()

			// 获取关联数据
			assocData, exists := assocDataMap[foreignKeyValue]
			if !exists {
				continue // 没有找到关联数据
			}

			// 获取关联字段
			assocField := findField(model, assoc.FieldName)
			if !assocField.IsValid() {
				continue
			}
			if !assocField.CanSet() {
				return fmt.Errorf("关联字段不可设置: %s", assoc.FieldName)
			}

			// 设置值
			assocField.Set(reflect.ValueOf(assocData))
		}

		return nil

	case "has_one":
		// 使用主键值作为查询条件
		// 主键值已经在primaryKeys参数中
		distinctKeys := primaryKeys

		if len(distinctKeys) == 0 {
			return nil
		}

		// 构建基础查询
		baseQuery := fmt.Sprintf("SELECT * FROM %s WHERE %s IN (%s)",
			qb.quoteIdentifier(assoc.TargetModel),
			assoc.ForeignKey,
			qb.buildPlaceholders(len(distinctKeys)))

		// 应用条件函数
		if config.Condition != nil {
			// 创建临时QueryBuilder来构建条件
			tempQb := &QueryBuilder{
				table:  assoc.TargetModel,
				driver: qb.driver,
			}

			// 应用条件函数
			config.Condition(tempQb)

			// 获取WHERE条件
			if tempQb.whereCondition != nil {
				whereSQL, whereArgs := tempQb.whereCondition.Build(qb.driver, 0)
				if whereSQL != "" {
					// 将条件添加到查询中
					baseQuery += " AND " + whereSQL
					args = append(distinctKeys, whereArgs...)
				} else {
					args = distinctKeys
				}
			} else {
				args = distinctKeys
			}
		} else {
			args = distinctKeys
		}

		query = baseQuery

		// 应用默认排序（如果配置了order_by标签）
		if assoc.OrderBy != "" {
			// 解析排序字段和方向
			parts := strings.Split(assoc.OrderBy, " ")
			field := parts[0]
			asc := true // 默认升序
			if len(parts) > 1 && strings.ToUpper(parts[1]) == "DESC" {
				asc = false
			}
			// 添加ORDER BY子句
			orderByClause := fmt.Sprintf(" ORDER BY %s", qb.quoteIdentifier(field))
			if !asc {
				orderByClause += " DESC"
			} else {
				orderByClause += " ASC"
			}
			query += orderByClause
		}

		// 执行查询
		rows, err := qb.exec.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("执行has_one查询失败: %w", err)
		}
		defer rows.Close()

		// 创建外键到关联数据的映射
		assocDataMap := make(map[interface{}]interface{})

		// 获取第一个模型以确定目标类型
		if sliceVal.Len() == 0 {
			return nil
		}

		firstModel := sliceVal.Index(0)
		assocField := firstModel.FieldByName(assoc.FieldName)
		if !assocField.IsValid() {
			return fmt.Errorf("关联字段不存在: %s", assoc.FieldName)
		}

		// 获取字段类型
		fieldType := assocField.Type()

		// 扫描所有关联数据
		for rows.Next() {
			// 创建新的目标模型实例
			var elem reflect.Value
			if fieldType.Kind() == reflect.Ptr {
				elem = reflect.New(fieldType.Elem())
			} else {
				elem = reflect.New(fieldType).Elem()
			}

			// 使用反射扫描行数据
			if err := qb.scanRowToStruct(rows, elem.Addr().Interface()); err != nil {
				return fmt.Errorf("扫描关联数据失败: %w", err)
			}

			// 获取外键值
			foreignKeyField := findField(elem, assoc.ForeignKey)
			if !foreignKeyField.IsValid() {
				// 尝试查找外键字段
				return fmt.Errorf("找不到外键字段: %s", assoc.ForeignKey)
			}
			foreignKeyValue := foreignKeyField.Interface()

			// 添加到映射
			if fieldType.Kind() == reflect.Ptr {
				assocDataMap[foreignKeyValue] = elem.Interface()
			} else {
				assocDataMap[foreignKeyValue] = elem.Interface()
			}
		}

		if err := rows.Err(); err != nil {
			return fmt.Errorf("遍历关联数据失败: %w", err)
		}

		// 将关联数据设置到每个模型
		for i := 0; i < sliceVal.Len(); i++ {
			model := sliceVal.Index(i)

			// 获取主键值
			idField := findField(model, "ID")
			if !idField.IsValid() {
				continue
			}
			modelID := idField.Interface()

			// 获取关联数据
			assocData, exists := assocDataMap[modelID]
			if !exists {
				continue // 没有找到关联数据
			}

			// 获取关联字段
			assocField := model.FieldByName(assoc.FieldName)
			if !assocField.IsValid() {
				continue
			}
			if !assocField.CanSet() {
				return fmt.Errorf("关联字段不可设置: %s", assoc.FieldName)
			}

			// 设置值
			assocField.Set(reflect.ValueOf(assocData))
		}

		return nil

	case "many_to_many":
		// 通过连接表进行JOIN查询
		joinTable := assoc.JoinTable
		if joinTable == "" {
			// 默认连接表名：当前模型名_目标模型名（小写下划线）
			joinTable = strings.ToLower(qb.meta.TableName() + "_" + assoc.TargetModel)
		}
		sourceForeignKey := qb.meta.TableName() + "_id"
		targetForeignKey := assoc.TargetModel + "_id"

		// 构建基础查询
		// 返回连接表的源ID和目标表的所有列
		baseQuery := fmt.Sprintf("SELECT %s.%s, %s.* FROM %s JOIN %s ON %s.%s = %s.%s WHERE %s.%s IN (%s)",
			qb.quoteIdentifier(joinTable), sourceForeignKey,
			qb.quoteIdentifier(assoc.TargetModel),
			qb.quoteIdentifier(assoc.TargetModel),
			qb.quoteIdentifier(joinTable),
			qb.quoteIdentifier(assoc.TargetModel), "id",
			qb.quoteIdentifier(joinTable), targetForeignKey,
			qb.quoteIdentifier(joinTable), sourceForeignKey,
			qb.buildPlaceholders(len(primaryKeys)))

		// 应用条件函数
		if config.Condition != nil {
			// 创建临时QueryBuilder来构建条件
			tempQb := &QueryBuilder{
				table:  assoc.TargetModel,
				driver: qb.driver,
			}

			// 应用条件函数
			config.Condition(tempQb)

			// 获取WHERE条件
			if tempQb.whereCondition != nil {
				whereSQL, whereArgs := tempQb.whereCondition.Build(qb.driver, 0)
				if whereSQL != "" {
					// 将条件添加到查询中
					baseQuery += " AND " + whereSQL
					args = append(primaryKeys, whereArgs...)
				} else {
					args = primaryKeys
				}
			} else {
				args = primaryKeys
			}
		} else {
			args = primaryKeys
		}

		query = baseQuery

		// 应用默认排序（如果配置了order_by标签）
		if assoc.OrderBy != "" {
			// 解析排序字段和方向
			parts := strings.Split(assoc.OrderBy, " ")
			field := parts[0]
			asc := true // 默认升序
			if len(parts) > 1 && strings.ToUpper(parts[1]) == "DESC" {
				asc = false
			}
			// 添加ORDER BY子句
			orderByClause := fmt.Sprintf(" ORDER BY %s", qb.quoteIdentifier(field))
			if !asc {
				orderByClause += " DESC"
			} else {
				orderByClause += " ASC"
			}
			query += orderByClause
		}

		// 执行查询
		rows, err := qb.exec.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("执行many_to_many查询失败: %w", err)
		}
		defer rows.Close()

		// 创建源ID到关联数据的映射
		assocDataMap := make(map[interface{}][]interface{})

		// 获取第一个模型以确定目标类型
		if sliceVal.Len() == 0 {
			return nil // 没有数据需要加载
		}

		firstModel := sliceVal.Index(0)
		assocField := firstModel.FieldByName(assoc.FieldName)
		if !assocField.IsValid() {
			return fmt.Errorf("关联字段不存在: %s", assoc.FieldName)
		}

		// 获取切片元素类型
		var elemType reflect.Type
		if assocField.Type().Kind() == reflect.Slice {
			elemType = assocField.Type().Elem()
		} else {
			return fmt.Errorf("关联字段必须是切片类型: %s", assoc.FieldName)
		}

		// 扫描所有关联数据
		for rows.Next() {
			// 获取列信息
			columns, err := rows.Columns()
			if err != nil {
				return fmt.Errorf("获取列信息失败: %w", err)
			}

			// 扫描所有列到interface{}切片
			values := make([]interface{}, len(columns))
			for i := range values {
				values[i] = new(interface{})
			}

			if err := rows.Scan(values...); err != nil {
				return fmt.Errorf("扫描数据失败: %w", err)
			}

			// 第一列是源ID
			sourceID := *(values[0].(*interface{}))

			// 创建目标模型实例
			elemPtr := reflect.New(elemType)
			elem := elemPtr.Elem()

			// 将剩余列的值设置到结构体字段
			// 这里简化处理：假设列顺序与结构体字段顺序匹配
			// 实际项目中需要更完善的列名到字段名的映射
			for i := 1; i < len(values); i++ {
				if i-1 >= elem.NumField() {
					break // 字段数少于列数
				}

				field := elem.Field(i - 1)
				if !field.IsValid() || !field.CanSet() {
					continue
				}

				// 获取扫描的值
				val := *(values[i].(*interface{}))

				// 根据字段类型设置值
				if val != nil {
					valType := reflect.TypeOf(val)
					fieldType := field.Type()

					// 尝试类型转换
					if valType.ConvertibleTo(fieldType) {
						field.Set(reflect.ValueOf(val).Convert(fieldType))
					} else {
						// 简化处理：尝试常见类型转换
						switch fieldType.Kind() {
						case reflect.Int, reflect.Int64:
							if intVal, ok := val.(int64); ok {
								field.SetInt(intVal)
							} else if floatVal, ok := val.(float64); ok {
								field.SetInt(int64(floatVal))
							}
						case reflect.String:
							if strVal, ok := val.(string); ok {
								field.SetString(strVal)
							} else {
								field.SetString(fmt.Sprintf("%v", val))
							}
						}
					}
				}
			}

			// 添加到映射
			assocDataMap[sourceID] = append(assocDataMap[sourceID], elem.Interface())
		}

		if err := rows.Err(); err != nil {
			return fmt.Errorf("遍历关联数据失败: %w", err)
		}

		// 将关联数据设置到每个模型
		for i := 0; i < sliceVal.Len(); i++ {
			model := sliceVal.Index(i)

			// 获取模型的主键值
			idField := model.FieldByName("ID")
			if !idField.IsValid() {
				return fmt.Errorf("模型缺少ID字段")
			}
			modelID := idField.Interface()

			// 获取关联数据
			assocData := assocDataMap[modelID]

			// 获取关联字段
			assocField := model.FieldByName(assoc.FieldName)
			if !assocField.IsValid() {
				continue // 字段不存在，跳过
			}
			if !assocField.CanSet() {
				return fmt.Errorf("关联字段不可设置: %s", assoc.FieldName)
			}

			// 创建切片并设置值
			slice := reflect.MakeSlice(assocField.Type(), len(assocData), len(assocData))
			for j, item := range assocData {
				slice.Index(j).Set(reflect.ValueOf(item))
			}
			assocField.Set(slice)
		}

		return nil

	default:
		return fmt.Errorf("关联类型尚未实现: %s", assoc.AssociationType)
	}
}

// loadNestedAssociations 加载嵌套关联数据
func (qb *QueryBuilder) loadNestedAssociations(ctx context.Context, sliceVal reflect.Value, primaryKeys []interface{}, assoc *AssociationInfo, config *WithConfig, parts []string) error {
	// parts 包含嵌套关系路径，如 ["Posts", "Comments"]
	if len(parts) == 0 {
		return fmt.Errorf("嵌套关系路径为空")
	}

	// 当前关联名是第一级
	currentRel := parts[0]
	if currentRel != assoc.FieldName {
		return fmt.Errorf("关联名不匹配: 期望 %s, 实际 %s", assoc.FieldName, currentRel)
	}

	// 第一步：加载当前级别的关联数据
	// 创建当前级别的配置（剥离嵌套部分）
	currentConfig := &WithConfig{
		Relation:  currentRel,
		Condition: config.Condition, // 注意：这里条件应用到当前级别，可能不是最佳方案
		IsCount:   config.IsCount,
	}

	if config.IsCount {
		// 对于计数，我们只处理当前级别
		if len(parts) > 1 {
			return fmt.Errorf("嵌套关联不支持计数: %s", config.Relation)
		}
		return qb.loadAssociationCount(ctx, sliceVal, primaryKeys, assoc, currentConfig)
	}

	// 加载关联数据
	if err := qb.loadAssociationData(ctx, sliceVal, primaryKeys, assoc, currentConfig); err != nil {
		return err
	}

	// 如果没有更多级别，返回
	if len(parts) == 1 {
		return nil
	}

	// 第二步：收集所有加载的关联对象，用于下一级加载
	// 获取关联字段类型信息
	if sliceVal.Len() == 0 {
		return nil // 没有数据需要处理
	}

	firstModel := sliceVal.Index(0)
	assocField := firstModel.FieldByName(assoc.FieldName)
	if !assocField.IsValid() {
		return fmt.Errorf("关联字段不存在: %s", assoc.FieldName)
	}

	// 确定关联字段是切片还是单个对象
	var assocSlice reflect.Value
	if assocField.Type().Kind() == reflect.Slice {
		// has_many 或 many_to_many: 收集所有关联对象
		totalAssocItems := 0
		for i := 0; i < sliceVal.Len(); i++ {
			model := sliceVal.Index(i)
			field := model.FieldByName(assoc.FieldName)
			if field.IsValid() && field.Kind() == reflect.Slice {
				totalAssocItems += field.Len()
			}
		}

		if totalAssocItems == 0 {
			return nil // 没有关联数据需要进一步加载
		}

		// 创建切片来保存所有关联对象
		elemType := assocField.Type().Elem()
		allAssocItems := reflect.MakeSlice(reflect.SliceOf(elemType), 0, totalAssocItems)

		for i := 0; i < sliceVal.Len(); i++ {
			model := sliceVal.Index(i)
			field := model.FieldByName(assoc.FieldName)
			if field.IsValid() && field.Kind() == reflect.Slice {
				for j := 0; j < field.Len(); j++ {
					allAssocItems = reflect.Append(allAssocItems, field.Index(j))
				}
			}
		}

		assocSlice = allAssocItems
	} else {
		// belongs_to 或 has_one: 收集所有关联对象
		totalAssocItems := 0
		for i := 0; i < sliceVal.Len(); i++ {
			model := sliceVal.Index(i)
			field := model.FieldByName(assoc.FieldName)
			if field.IsValid() && !field.IsZero() {
				totalAssocItems++
			}
		}

		if totalAssocItems == 0 {
			return nil
		}

		elemType := assocField.Type()
		allAssocItems := reflect.MakeSlice(reflect.SliceOf(elemType), 0, totalAssocItems)

		for i := 0; i < sliceVal.Len(); i++ {
			model := sliceVal.Index(i)
			field := model.FieldByName(assoc.FieldName)
			if field.IsValid() && !field.IsZero() {
				allAssocItems = reflect.Append(allAssocItems, field)
			}
		}

		assocSlice = allAssocItems
	}

	if assocSlice.Len() == 0 {
		return nil
	}

	// 第三步：获取目标模型的元数据以加载下一级关联
	// 尝试从注册表获取目标模型的元数据
	targetMeta, err := qb.getTargetMeta(assoc.TargetModel, nil)
	if err != nil {
		// 如果无法从注册表获取，尝试从第一个关联对象获取
		if assocSlice.Len() > 0 {
			targetMeta = mapper.For(assocSlice.Index(0).Interface())
		} else {
			return fmt.Errorf("无法获取目标模型 %s 的元数据: %w", assoc.TargetModel, err)
		}
	}

	// 获取目标模型的关联信息
	targetAssocs, err := getAssociations(targetMeta)
	if err != nil {
		return fmt.Errorf("获取目标模型关联信息失败: %w", err)
	}

	// 查找下一级关联
	nextRel := parts[1]
	var nextAssoc *AssociationInfo
	for i := range targetAssocs {
		if targetAssocs[i].FieldName == nextRel {
			nextAssoc = &targetAssocs[i]
			break
		}
	}
	if nextAssoc == nil {
		return fmt.Errorf("目标模型 %s 中没有找到关联关系: %s", assoc.TargetModel, nextRel)
	}

	// 第四步：为关联对象提取主键值
	assocPrimaryKeys := make([]interface{}, assocSlice.Len())
	for i := 0; i < assocSlice.Len(); i++ {
		item := assocSlice.Index(i)
		idField := item.FieldByName("ID")
		if !idField.IsValid() {
			return fmt.Errorf("关联对象缺少ID字段")
		}
		assocPrimaryKeys[i] = idField.Interface()
	}

	// 第五步：递归加载下一级关联
	// 创建下一级的配置（使用剩余的路径）
	remainingParts := parts[1:]
	nextConfig := &WithConfig{
		Relation:  strings.Join(remainingParts, "."),
		Condition: config.Condition, // 注意：相同条件应用到下一级
		IsCount:   config.IsCount,
	}

	// 为目标模型创建新的QueryBuilder
	nextQb := &QueryBuilder{
		exec:    qb.exec, // 使用相同的executor（可能是*sql.DB或*sql.Tx）
		meta:    targetMeta,
		driver:  qb.driver,
		table:   targetMeta.TableName(),
		columns: targetMeta.ColumnNames(),
	}

	// 递归调用（注意：这里我们创建了一个简化版本的Load逻辑）
	// 实际上，我们应该调用nextQb.Load()，但需要适配参数
	// 这里简化处理，直接调用loadNestedAssociations
	return nextQb.loadNestedAssociations(ctx, assocSlice, assocPrimaryKeys, nextAssoc, nextConfig, remainingParts)
}

// buildPlaceholders 构建占位符字符串，如 "?,?,?"
func (qb *QueryBuilder) buildPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	placeholders := make([]string, n)
	for i := 0; i < n; i++ {
		placeholders[i] = "?"
	}
	return strings.Join(placeholders, ",")
}

// scanRowToStruct 将行数据扫描到结构体
func (qb *QueryBuilder) scanRowToStruct(rows *sql.Rows, dest interface{}) error {
	return refcache.Scan(rows, dest)
}

// AssociationInfo 关联信息（与generator包中的定义保持一致）
type AssociationInfo struct {
	FieldName       string
	Type            string
	AssociationType string
	ForeignKey      string
	References      string
	JoinTable       string
	TargetModel     string
	OrderBy         string // 默认排序，如 "created_at DESC"
}

// getAssociations 获取模型的关联信息
func getAssociations(meta mapper.TableMeta) ([]AssociationInfo, error) {
	// 通过反射调用Associations方法
	metaValue := reflect.ValueOf(meta)
	assocMethod := metaValue.MethodByName("Associations")
	if !assocMethod.IsValid() {
		return nil, fmt.Errorf("元数据没有Associations方法")
	}

	assocResults := assocMethod.Call(nil)
	if len(assocResults) == 0 {
		return nil, fmt.Errorf("Associations方法返回空结果")
	}

	return assocResults[0].Interface().([]AssociationInfo), nil
}

// getTargetMeta 获取目标模型的元数据
func (qb *QueryBuilder) getTargetMeta(targetModelName string, modelInstance interface{}) (mapper.TableMeta, error) {
	// 首先尝试从注册表获取
	if meta := mapper.GetGenerated(targetModelName); meta != nil {
		return meta, nil
	}

	// 如果提供了模型实例，使用mapper.For
	if modelInstance != nil {
		return mapper.For(modelInstance), nil
	}

	// 尝试通过反射创建实例
	// 这里简化处理，实际项目中可能需要更复杂的逻辑
	return nil, fmt.Errorf("无法获取目标模型的元数据: %s", targetModelName)
}

// findField 智能查找结构体字段，处理大小写不匹配的情况
func findField(val reflect.Value, fieldName string) reflect.Value {
	// 首先尝试直接查找
	field := val.FieldByName(fieldName)
	if field.IsValid() {
		return field
	}

	// 尝试常见的大小写变体

	// 1. 尝试全大写版本
	field = val.FieldByName(strings.ToUpper(fieldName))
	if field.IsValid() {
		return field
	}

	// 2. 尝试全小写版本
	field = val.FieldByName(strings.ToLower(fieldName))
	if field.IsValid() {
		return field
	}

	// 3. 如果是下划线格式，尝试转换为驼峰式
	if strings.Contains(fieldName, "_") {
		// 转换为驼峰式（首字母小写）
		parts := strings.Split(fieldName, "_")
		for i := range parts {
			// 特殊处理常见缩写，如"id" -> "ID"
			lowerPart := strings.ToLower(parts[i])
			if lowerPart == "id" {
				parts[i] = "ID"
			} else if i == 0 {
				parts[i] = strings.ToLower(parts[i])
			} else {
				if len(parts[i]) > 0 {
					parts[i] = strings.ToUpper(parts[i][:1]) + strings.ToLower(parts[i][1:])
				}
			}
		}
		camelCase := strings.Join(parts, "")
		field = val.FieldByName(camelCase)
		if field.IsValid() {
			return field
		}

		// 转换为驼峰式（首字母大写）
		if len(camelCase) > 0 {
			upperCamel := strings.ToUpper(camelCase[:1]) + camelCase[1:]
			field = val.FieldByName(upperCamel)
			if field.IsValid() {
				return field
			}
		}
	}

	// 4. 如果是驼峰式，尝试转换为下划线格式
	// 这里简化处理，实际应该更完整

	// 返回无效的reflect.Value表示没找到
	return reflect.Value{}
}
