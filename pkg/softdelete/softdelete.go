package softdelete

import (
	"context"
	"database/sql"
	"fmt"
	"goorm/pkg/builder"
	"reflect"
	"strings"
	"time"
)

// SoftDeleteField 软删除字段配置
type SoftDeleteField struct {
	FieldName string // 字段名，如 "DeletedAt"
	Column    string // 列名，如 "deleted_at"
	Type      string // 字段类型，如 "time.Time"
}

// AuditFields 审计字段配置
type AuditFields struct {
	CreatedAtField string // 创建时间字段名
	UpdatedAtField string // 更新时间字段名
	CreatedByField string // 创建人字段名
	UpdatedByField string // 更新人字段名
}

// SoftDeleteManager 软删除管理器
type SoftDeleteManager struct {
	softDeleteField  SoftDeleteField
	auditFields      AuditFields
	primaryKeyColumn string // 主键列名，默认为 "id"
}

// NewSoftDeleteManager 创建软删除管理器
func NewSoftDeleteManager(softDeleteField SoftDeleteField, auditFields AuditFields, primaryKeyColumn ...string) *SoftDeleteManager {
	pkColumn := "id"
	if len(primaryKeyColumn) > 0 && primaryKeyColumn[0] != "" {
		pkColumn = primaryKeyColumn[0]
	}

	return &SoftDeleteManager{
		softDeleteField:  softDeleteField,
		auditFields:      auditFields,
		primaryKeyColumn: pkColumn,
	}
}

// ApplySoftDelete 应用软删除
func (m *SoftDeleteManager) ApplySoftDelete(ctx context.Context, exec interface{}, table string, id interface{}) error {
	// 构建UPDATE语句，设置删除时间
	query := fmt.Sprintf("UPDATE %s SET %s = ? WHERE %s = ?", table, m.softDeleteField.Column, m.primaryKeyColumn)

	var result sql.Result
	var err error

	switch e := exec.(type) {
	case *sql.DB:
		result, err = e.ExecContext(ctx, query, time.Now(), id)
	case *sql.Tx:
		result, err = e.ExecContext(ctx, query, time.Now(), id)
	default:
		return fmt.Errorf("不支持的exec类型: %T", exec)
	}

	if err != nil {
		return fmt.Errorf("软删除失败: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取影响行数失败: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("未找到要删除的记录")
	}

	return nil
}

// Restore 恢复软删除的记录
func (m *SoftDeleteManager) Restore(ctx context.Context, exec interface{}, table string, id interface{}) error {
	// 构建UPDATE语句，清空删除时间
	query := fmt.Sprintf("UPDATE %s SET %s = NULL WHERE %s = ?", table, m.softDeleteField.Column, m.primaryKeyColumn)

	var result sql.Result
	var err error

	switch e := exec.(type) {
	case *sql.DB:
		result, err = e.ExecContext(ctx, query, id)
	case *sql.Tx:
		result, err = e.ExecContext(ctx, query, id)
	default:
		return fmt.Errorf("不支持的exec类型: %T", exec)
	}

	if err != nil {
		return fmt.Errorf("恢复失败: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取影响行数失败: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("未找到要恢复的记录")
	}

	return nil
}

// ApplyAuditFields 应用审计字段
func (m *SoftDeleteManager) ApplyAuditFields(entity interface{}, isCreate bool, userID interface{}) error {
	val := reflect.ValueOf(entity)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return fmt.Errorf("entity必须是结构体指针")
	}

	now := time.Now()

	// 设置创建时间
	if isCreate && m.auditFields.CreatedAtField != "" {
		field := val.FieldByName(m.auditFields.CreatedAtField)
		if field.IsValid() && field.CanSet() {
			if field.Type().String() == "time.Time" {
				field.Set(reflect.ValueOf(now))
			}
		}
	}

	// 设置更新时间（创建和更新都要设置）
	if m.auditFields.UpdatedAtField != "" {
		field := val.FieldByName(m.auditFields.UpdatedAtField)
		if field.IsValid() && field.CanSet() {
			if field.Type().String() == "time.Time" {
				field.Set(reflect.ValueOf(now))
			}
		}
	}

	// 设置创建人
	if isCreate && m.auditFields.CreatedByField != "" && userID != nil {
		field := val.FieldByName(m.auditFields.CreatedByField)
		if field.IsValid() && field.CanSet() {
			setFieldValue(field, userID)
		}
	}

	// 设置更新人
	if m.auditFields.UpdatedByField != "" && userID != nil {
		field := val.FieldByName(m.auditFields.UpdatedByField)
		if field.IsValid() && field.CanSet() {
			setFieldValue(field, userID)
		}
	}

	return nil
}

// setFieldValue 设置字段值
func setFieldValue(field reflect.Value, value interface{}) {
	val := reflect.ValueOf(value)

	// 处理指针类型
	if field.Kind() == reflect.Ptr && val.Kind() != reflect.Ptr {
		if val.Type().AssignableTo(field.Type().Elem()) {
			ptr := reflect.New(field.Type().Elem())
			ptr.Elem().Set(val)
			field.Set(ptr)
		}
	} else if val.Type().AssignableTo(field.Type()) {
		field.Set(val)
	}
}

// Filter 构建软删除过滤条件
func (m *SoftDeleteManager) Filter() string {
	if m.softDeleteField.Column == "" {
		return ""
	}

	return fmt.Sprintf("%s IS NULL", m.softDeleteField.Column)
}

// WithDeleted 包含已删除记录的过滤条件
func (m *SoftDeleteManager) WithDeleted() string {
	if m.softDeleteField.Column == "" {
		return ""
	}

	return fmt.Sprintf("%s IS NOT NULL", m.softDeleteField.Column)
}

// ParseTags 解析结构体标签中的软删除和审计字段
func ParseTags(structType reflect.Type) (SoftDeleteField, AuditFields) {
	var softDeleteField SoftDeleteField
	var auditFields AuditFields

	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)
		tag := field.Tag.Get("db")

		// 解析软删除标签
		if strings.Contains(tag, "soft_delete") {
			softDeleteField = SoftDeleteField{
				FieldName: field.Name,
				Column:    parseColumnName(tag),
				Type:      field.Type.String(),
			}
		}

		// 解析审计字段标签
		if strings.Contains(tag, "created_at") {
			auditFields.CreatedAtField = field.Name
		}
		if strings.Contains(tag, "updated_at") {
			auditFields.UpdatedAtField = field.Name
		}
		if strings.Contains(tag, "created_by") {
			auditFields.CreatedByField = field.Name
		}
		if strings.Contains(tag, "updated_by") {
			auditFields.UpdatedByField = field.Name
		}
	}

	return softDeleteField, auditFields
}

// parseColumnName 从db标签解析列名
func parseColumnName(tag string) string {
	parts := strings.Split(tag, ",")
	if len(parts) > 0 {
		return strings.Trim(parts[0], `"`)
	}
	return ""
}

// ApplyToQueryBuilder 将软删除过滤条件应用到查询构建器
func (m *SoftDeleteManager) ApplyToQueryBuilder(qb *builder.QueryBuilder) *builder.QueryBuilder {
	if m.softDeleteField.Column == "" {
		return qb
	}

	// 添加软删除过滤条件：deleted_at IS NULL
	return qb.Where(m.Filter())
}

// ApplyToQueryBuilderWithDeleted 将包含已删除记录的过滤条件应用到查询构建器
func (m *SoftDeleteManager) ApplyToQueryBuilderWithDeleted(qb *builder.QueryBuilder) *builder.QueryBuilder {
	if m.softDeleteField.Column == "" {
		return qb
	}

	// 添加包含已删除记录的过滤条件：deleted_at IS NOT NULL
	return qb.Where(m.WithDeleted())
}

// ApplyToQueryBuilderIncludeAll 应用到查询构建器但不添加过滤条件（包含所有记录，包括已删除的）
func (m *SoftDeleteManager) ApplyToQueryBuilderIncludeAll(qb *builder.QueryBuilder) *builder.QueryBuilder {
	// 不添加任何过滤条件，返回原始查询构建器
	return qb
}
