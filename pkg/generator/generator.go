package generator

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"hash/fnv"
	"strings"
	"text/template"
	"unicode"
)

type FieldInfo struct {
	Name       string
	ColumnName string
	Type       string
	Options    TagOptions
}

type TagOptions struct {
	Primary         bool
	Auto            bool
	OmitEmpty       bool
	JSON            bool
	AssociationType string // belongs_to, has_many, has_one, many_to_many
	ForeignKey      string
	References      string
	JoinTable       string
	OrderBy         string // 默认排序，如 "created_at DESC"
	CachePolicy     string // 缓存策略：read-only, read-write, nonstrict-read-write
	CacheRegion     string // 缓存区域名称
	CacheTTL        string // 缓存过期时间，如 "5m", "1h"
}

// AssociationInfo 关联信息
type AssociationInfo struct {
	FieldName       string // 字段名
	Type            string // 字段类型
	AssociationType string // belongs_to, has_many, has_one, many_to_many
	ForeignKey      string // 外键字段名
	References      string // 引用字段名
	JoinTable       string // 连接表名（仅用于多对多）
	TargetModel     string // 目标模型名
	OrderBy         string // 默认排序，如 "created_at DESC"
}

type StructInfo struct {
	Name         string
	Table        string
	Fields       []FieldInfo
	Associations []AssociationInfo
	StructHash   string // 结构体哈希，用于校验生成代码与当前结构体是否一致
}

func ParseFile(filePath string) ([]StructInfo, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("解析文件失败: %w", err)
	}

	var structs []StructInfo
	for _, decl := range node.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			info := StructInfo{
				Name: typeSpec.Name.Name,
			}
			info.Table = findTableName(genDecl.Doc)
			if info.Table == "" {
				info.Table = strings.ToLower(info.Name)
			}
			for _, field := range structType.Fields.List {
				if len(field.Names) == 0 {
					continue
				}
				fieldName := field.Names[0].Name
				fieldType := exprToString(field.Type)
				columnName := ""
				options := TagOptions{}
				if field.Tag != nil {
					tag := strings.Trim(field.Tag.Value, "`")
					columnName, options = parseDbTagWithOptions(tag)
				}
				if columnName == "" {
					columnName = strings.ToLower(fieldName)
				}
				info.Fields = append(info.Fields, FieldInfo{
					Name:       fieldName,
					ColumnName: columnName,
					Type:       fieldType,
					Options:    options,
				})

				// 如果有关联标签，添加到关联列表
				if options.AssociationType != "" {
					targetModel := options.References
					if targetModel == "" {
						// 尝试从字段类型推断目标模型
						// 例如，对于 []Post，目标模型是 Post
						if strings.HasPrefix(fieldType, "[]") {
							targetModel = strings.TrimPrefix(fieldType, "[]")
						} else {
							targetModel = fieldType
						}
					}
					assoc := AssociationInfo{
						FieldName:       fieldName,
						Type:            fieldType,
						AssociationType: options.AssociationType,
						ForeignKey:      options.ForeignKey,
						References:      options.References,
						JoinTable:       options.JoinTable,
						TargetModel:     targetModel,
						OrderBy:         options.OrderBy,
					}
					info.Associations = append(info.Associations, assoc)
				}
			}
			// 计算结构体哈希
			info.StructHash = calculateStructHash(info)
			structs = append(structs, info)
		}
	}

	if len(structs) == 0 {
		return nil, fmt.Errorf("未找到结构体定义")
	}
	return structs, nil
}

// calculateStructHash 计算结构体哈希，用于校验生成代码与当前结构体是否一致
func calculateStructHash(info StructInfo) string {
	h := fnv.New64a()

	// 组合结构体名称（与mapper中的calculateCurrentHash保持一致）
	fmt.Fprintf(h, "name:%s", info.Name)

	// 组合所有字段信息：字段名、类型、列名、标签选项
	for _, field := range info.Fields {
		fmt.Fprintf(h, ",field:%s:%s:%s", field.Name, field.Type, field.ColumnName)
		// 包含标签选项的关键信息
		if field.Options.Primary {
			fmt.Fprintf(h, ":primary")
		}
		if field.Options.Auto {
			fmt.Fprintf(h, ":auto")
		}
		if field.Options.AssociationType != "" {
			fmt.Fprintf(h, ":assoc:%s", field.Options.AssociationType)
		}
	}

	// 组合关联信息（与mapper中的计算保持一致）
	for _, assoc := range info.Associations {
		fmt.Fprintf(h, ",assoc:%s:%s:%s", assoc.FieldName, assoc.AssociationType, assoc.TargetModel)
	}

	return fmt.Sprintf("%x", h.Sum64())
}

func GenerateCode(info StructInfo) (string, error) {
	tmpl := template.Must(template.New("generated").Parse(CodeTemplate))
	var buf strings.Builder
	if err := tmpl.Execute(&buf, info); err != nil {
		return "", fmt.Errorf("生成代码失败: %w", err)
	}
	return buf.String(), nil
}

func findTableName(doc *ast.CommentGroup) string {
	if doc == nil {
		return ""
	}
	for _, comment := range doc.List {
		text := comment.Text
		if strings.HasPrefix(text, "//goorm:table ") {
			return strings.TrimSpace(strings.TrimPrefix(text, "//goorm:table "))
		}
	}
	return ""
}

func parseDbTag(tag string) string {
	columnName, _ := parseDbTagWithOptions(tag)
	return columnName
}

func parseDbTagWithOptions(tag string) (string, TagOptions) {
	parts := strings.Split(tag, " ")
	for _, part := range parts {
		if strings.HasPrefix(part, "db:\"") {
			content := strings.TrimPrefix(part, "db:\"")
			content = strings.TrimSuffix(content, "\"")

			// 解析列名和选项
			options := TagOptions{}
			items := strings.Split(content, ",")
			columnName := items[0]

			for _, item := range items[1:] {
				item = strings.TrimSpace(item)
				switch item {
				case "primary":
					options.Primary = true
				case "auto":
					options.Auto = true
				case "omitempty":
					options.OmitEmpty = true
				case "json":
					options.JSON = true
				default:
					// 检查关联选项
					if strings.HasPrefix(item, "belongs_to:") {
						options.AssociationType = "belongs_to"
						options.References = strings.TrimPrefix(item, "belongs_to:")
					} else if strings.HasPrefix(item, "has_many:") {
						options.AssociationType = "has_many"
						options.References = strings.TrimPrefix(item, "has_many:")
					} else if strings.HasPrefix(item, "has_one:") {
						options.AssociationType = "has_one"
						options.References = strings.TrimPrefix(item, "has_one:")
					} else if strings.HasPrefix(item, "many_to_many:") {
						options.AssociationType = "many_to_many"
						options.JoinTable = strings.TrimPrefix(item, "many_to_many:")
					} else if strings.HasPrefix(item, "foreign_key:") {
						options.ForeignKey = strings.TrimPrefix(item, "foreign_key:")
					} else if strings.HasPrefix(item, "references:") {
						options.References = strings.TrimPrefix(item, "references:")
					} else if strings.HasPrefix(item, "order_by:") {
						options.OrderBy = strings.TrimPrefix(item, "order_by:")
					}
				}
			}

			return columnName, options
		}
	}
	return "", TagOptions{}
}

func exprToString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return exprToString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + exprToString(t.X)
	case *ast.ArrayType:
		return "[]" + exprToString(t.Elt)
	default:
		return fmt.Sprintf("%v", expr)
	}
}

// toSnakeCase 将驼峰命名转换为下划线命名
func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) {
			result = append(result, '_')
		}
		result = append(result, unicode.ToLower(r))
	}
	return string(result)
}

const CodeTemplate = `// Code generated by goorm generator. DO NOT EDIT.

package {{.Name}}

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	
	"goorm/pkg/builder"
	"goorm/pkg/mapper"
)

const TableName = "{{.Table}}"

// AssociationInfo 关联信息
type AssociationInfo struct {
	FieldName       string // 字段名
	Type            string // 字段类型
	AssociationType string // belongs_to, has_many, has_one, many_to_many
	ForeignKey      string // 外键字段名
	References      string // 引用字段名
	JoinTable       string // 连接表名（仅用于多对多）
	TargetModel     string // 目标模型名
	OrderBy         string // 默认排序，如 "created_at DESC"
}

type {{.Name}}Meta struct{}

func ({{.Name}}Meta) TableName() string {
	return TableName
}

func ({{.Name}}Meta) ColumnNames() []string {
	return []string{
		{{range .Fields}}"{{.ColumnName}}",
		{{end}}
	}
}

func ({{.Name}}Meta) ColumnValues(v interface{}) ([]interface{}, error) {
	m, ok := v.({{.Name}})
	if !ok {
		return nil, fmt.Errorf("expected {{.Name}}, got %T", v)
	}
	return []interface{}{
		{{range .Fields}}m.{{.Name}},
		{{end}}
	}, nil
}

func ({{.Name}}Meta) GetHash() string {
	return "{{.StructHash}}"
}

func ({{.Name}}Meta) Associations() []AssociationInfo {
	return []AssociationInfo{
		{{range .Associations}}{
			FieldName:       "{{.FieldName}}",
			Type:            "{{.Type}}",
			AssociationType: "{{.AssociationType}}",
			ForeignKey:      "{{.ForeignKey}}",
			References:      "{{.References}}",
			JoinTable:       "{{.JoinTable}}",
			TargetModel:     "{{.TargetModel}}",
			OrderBy:         "{{.OrderBy}}",
		},
		{{end}}
	}
}

func Scan{{.Name}}(rows interface{ Scan(...interface{}) error }) ({{.Name}}, error) {
	var m {{.Name}}
	err := rows.Scan(
		{{range .Fields}}&m.{{.Name}},
		{{end}}
	)
	if err != nil {
		return {{.Name}}{}, err
	}
	return m, nil
}

func (m *{{.Name}}) Values() []interface{} {
	return []interface{}{
		{{range .Fields}}m.{{.Name}},
		{{end}}
	}
}

{{range .Associations}}
{{if eq .AssociationType "has_many"}}
// {{.FieldName}} 获取关联的{{.TargetModel}}列表
func (m *{{$.Name}}) {{.FieldName}}(ctx context.Context, db *sql.DB) (*builder.QueryBuilder, error) {
	// 获取目标模型元数据
	// 注意：这里假设{{.TargetModel}}Meta已注册到mapper中
	// 在实际项目中，可能需要导入相应的包
	targetMeta := mapper.GetGenerated("{{.TargetModel}}")
	if targetMeta == nil {
		return nil, fmt.Errorf("目标模型元数据未找到: {{.TargetModel}}")
	}
	
	// 构建查询条件：外键 = 当前模型主键值
	// 这里简化处理：假设外键字段名为{{.ForeignKey}}，引用字段名为{{.References}}
	foreignKey := "{{.ForeignKey}}"
	references := "{{.References}}"
	if foreignKey == "" {
		foreignKey = "{{$.Name}}ID" // 默认外键名
	}
	if references == "" {
		references = "ID" // 默认引用字段名
	}
	
	// 使用反射获取当前模型的主键值
	val := reflect.ValueOf(m).Elem()
	refField := val.FieldByName(references)
	if !refField.IsValid() {
		return nil, fmt.Errorf("引用字段不存在: %s", references)
	}
	
	// 创建查询构建器
	qb := builder.New(db, targetMeta)
	qb = qb.Where(foreignKey + " = ?", refField.Interface())
	
	// 应用默认排序（如果配置了order_by标签）
	{{if .OrderBy}}
	// 解析排序字段和方向
	orderBy := "{{.OrderBy}}"
	if orderBy != "" {
		// 简单解析：按空格分割，支持 "field DESC" 或 "field ASC" 格式
		parts := strings.Split(orderBy, " ")
		field := parts[0]
		asc := true // 默认升序
		if len(parts) > 1 && strings.ToUpper(parts[1]) == "DESC" {
			asc = false
		}
		qb = qb.OrderBy(field, asc)
	}
	{{end}}
	
	return qb, nil
}
{{else if eq .AssociationType "has_one"}}
// {{.FieldName}} 获取关联的{{.TargetModel}}
func (m *{{$.Name}}) {{.FieldName}}(ctx context.Context, db *sql.DB) (*{{.TargetModel}}, error) {
	// 获取目标模型元数据
	targetMeta := mapper.GetGenerated("{{.TargetModel}}")
	if targetMeta == nil {
		return nil, fmt.Errorf("目标模型元数据未找到: {{.TargetModel}}")
	}
	
	// 构建查询条件：外键 = 当前模型主键值
	foreignKey := "{{.ForeignKey}}"
	references := "{{.References}}"
	if foreignKey == "" {
		foreignKey = "{{$.Name}}ID" // 默认外键名
	}
	if references == "" {
		references = "ID" // 默认引用字段名
	}
	
	// 使用反射获取当前模型的主键值
	val := reflect.ValueOf(m).Elem()
	refField := val.FieldByName(references)
	if !refField.IsValid() {
		return nil, fmt.Errorf("引用字段不存在: %s", references)
	}
	
	// 创建查询构建器并执行查询
	qb := builder.New(db, targetMeta)
	row := qb.Where(foreignKey + " = ?", refField.Interface()).QueryRow(ctx)
	
	// 调用目标模型的扫描函数
	// 注意：这里假设Scan{{.TargetModel}}函数已生成
	return Scan{{.TargetModel}}(row)
}
{{else if eq .AssociationType "belongs_to"}}
// {{.FieldName}} 获取关联的{{.TargetModel}}
func (m *{{$.Name}}) {{.FieldName}}(ctx context.Context, db *sql.DB) (*{{.TargetModel}}, error) {
	// 获取目标模型元数据
	targetMeta := mapper.GetGenerated("{{.TargetModel}}")
	if targetMeta == nil {
		return nil, fmt.Errorf("目标模型元数据未找到: {{.TargetModel}}")
	}
	
	// 对于belongs_to，外键在当前模型中，引用在目标模型中
	foreignKey := "{{.ForeignKey}}"
	references := "{{.References}}"
	if foreignKey == "" {
		foreignKey = "{{.TargetModel}}ID" // 默认外键名
	}
	if references == "" {
		references = "ID" // 默认引用字段名
	}
	
	// 使用反射获取当前模型的外键值
	val := reflect.ValueOf(m).Elem()
	foreignKeyField := val.FieldByName(foreignKey)
	if !foreignKeyField.IsValid() {
		return nil, fmt.Errorf("外键字段不存在: %s", foreignKey)
	}
	
	// 创建查询构建器并执行查询
	qb := builder.New(db, targetMeta)
	row := qb.Where(references + " = ?", foreignKeyField.Interface()).QueryRow(ctx)
	
	// 调用目标模型的扫描函数
	return Scan{{.TargetModel}}(row)
}
{{else if eq .AssociationType "many_to_many"}}
// {{.FieldName}} 获取多对多关联的{{.TargetModel}}列表
func (m *{{$.Name}}) {{.FieldName}}(ctx context.Context, db *sql.DB) (*builder.QueryBuilder, error) {
	// 获取目标模型元数据
	targetMeta := mapper.GetGenerated("{{.TargetModel}}")
	if targetMeta == nil {
		return nil, fmt.Errorf("目标模型元数据未找到: {{.TargetModel}}")
	}
	
	// 获取连接表名
	joinTable := "{{.JoinTable}}"
	if joinTable == "" {
		// 默认连接表名：当前模型名_目标模型名（小写下划线）
		joinTable = "{{$.Name}}_{{.TargetModel}}"
	}
	
	// 构建JOIN查询
	// 假设连接表列命名约定：
	// - {{$.Name}}_id: 指向当前模型的外键
	// - {{.TargetModel}}_id: 指向目标模型的外键
	sourceForeignKey := "{{$.Name}}_id"
	targetForeignKey := "{{.TargetModel}}_id"
	
	// 使用反射获取当前模型的主键值
	val := reflect.ValueOf(m).Elem()
	idField := val.FieldByName("ID")
	if !idField.IsValid() {
		return nil, fmt.Errorf("主键字段不存在: ID")
	}
	
	// 创建查询构建器
	qb := builder.New(db, targetMeta)
	
	// 构建JOIN条件
	joinCondition := fmt.Sprintf("%s.%s = %s.%s", 
		joinTable, targetForeignKey,
		targetMeta.TableName(), "id")
	
	// 添加JOIN和WHERE条件
	qb = qb.Join(joinTable, joinCondition).
	         Where(fmt.Sprintf("%s.%s = ?", joinTable, sourceForeignKey), idField.Interface())
	
	// 应用默认排序（如果配置了order_by标签）
	{{if .OrderBy}}
	// 解析排序字段和方向
	orderBy := "{{.OrderBy}}"
	if orderBy != "" {
		// 简单解析：按空格分割，支持 "field DESC" 或 "field ASC" 格式
		parts := strings.Split(orderBy, " ")
		field := parts[0]
		asc := true // 默认升序
		if len(parts) > 1 && strings.ToUpper(parts[1]) == "DESC" {
			asc = false
		}
		qb = qb.OrderBy(field, asc)
	}
	{{end}}
	
	return qb, nil
}

// Add{{.FieldName}} 添加多对多关联
func (m *{{$.Name}}) Add{{.FieldName}}(ctx context.Context, db *sql.DB, targetID interface{}) error {
	// 获取连接表名
	joinTable := "{{.JoinTable}}"
	if joinTable == "" {
		// 默认连接表名：当前模型名_目标模型名（小写下划线）
		joinTable = "{{$.Name}}_{{.TargetModel}}"
	}
	
	// 构建连接表列名
	sourceForeignKey := "{{$.Name}}_id"
	targetForeignKey := "{{.TargetModel}}_id"
	
	// 使用反射获取当前模型的主键值
	val := reflect.ValueOf(m).Elem()
	idField := val.FieldByName("ID")
	if !idField.IsValid() {
		return fmt.Errorf("主键字段不存在: ID")
	}
	
	// 构建INSERT语句
	query := fmt.Sprintf("INSERT INTO %s (%s, %s) VALUES (?, ?)",
		joinTable, sourceForeignKey, targetForeignKey)
	
	// 执行插入
	_, err := db.ExecContext(ctx, query, idField.Interface(), targetID)
	if err != nil {
		return fmt.Errorf("添加关联失败: %w", err)
	}
	
	return nil
}

// Add{{.FieldName}}Many 批量添加多对多关联
func (m *{{$.Name}}) Add{{.FieldName}}Many(ctx context.Context, db *sql.DB, targetIDs []interface{}) error {
	if len(targetIDs) == 0 {
		return nil
	}
	
	// 获取连接表名
	joinTable := "{{.JoinTable}}"
	if joinTable == "" {
		// 默认连接表名：当前模型名_目标模型名（小写下划线）
		joinTable = "{{$.Name}}_{{.TargetModel}}"
	}
	
	// 构建连接表列名
	sourceForeignKey := "{{$.Name}}_id"
	targetForeignKey := "{{.TargetModel}}_id"
	
	// 使用反射获取当前模型的主键值
	val := reflect.ValueOf(m).Elem()
	idField := val.FieldByName("ID")
	if !idField.IsValid() {
		return fmt.Errorf("主键字段不存在: ID")
	}
	
	// 开始事务
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	
	// 确保事务回滚或提交
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()
	
	// 批量插入
	sourceID := idField.Interface()
	for i, targetID := range targetIDs {
		query := fmt.Sprintf("INSERT INTO %s (%s, %s) VALUES (?, ?)",
			joinTable, sourceForeignKey, targetForeignKey)
		
		_, err := tx.ExecContext(ctx, query, sourceID, targetID)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("添加第%d个关联失败: %w", i+1, err)
		}
	}
	
	// 提交事务
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}
	
	return nil
}

// Remove{{.FieldName}} 移除多对多关联
func (m *{{$.Name}}) Remove{{.FieldName}}(ctx context.Context, db *sql.DB, targetID interface{}) error {
	// 获取连接表名
	joinTable := "{{.JoinTable}}"
	if joinTable == "" {
		// 默认连接表名：当前模型名_目标模型名（小写下划线）
		joinTable = "{{$.Name}}_{{.TargetModel}}"
	}
	
	// 构建连接表列名
	sourceForeignKey := "{{$.Name}}_id"
	targetForeignKey := "{{.TargetModel}}_id"
	
	// 使用反射获取当前模型的主键值
	val := reflect.ValueOf(m).Elem()
	idField := val.FieldByName("ID")
	if !idField.IsValid() {
		return fmt.Errorf("主键字段不存在: ID")
	}
	
	// 构建DELETE语句
	query := fmt.Sprintf("DELETE FROM %s WHERE %s = ? AND %s = ?",
		joinTable, sourceForeignKey, targetForeignKey)
	
	// 执行删除
	_, err := db.ExecContext(ctx, query, idField.Interface(), targetID)
	if err != nil {
		return fmt.Errorf("移除关联失败: %w", err)
	}
	
	return nil
}

// Set{{.FieldName}} 设置多对多关联（替换现有关联）
func (m *{{$.Name}}) Set{{.FieldName}}(ctx context.Context, db *sql.DB, targetIDs []interface{}) error {
	// 获取连接表名
	joinTable := "{{.JoinTable}}"
	if joinTable == "" {
		// 默认连接表名：当前模型名_目标模型名（小写下划线）
		joinTable = "{{$.Name}}_{{.TargetModel}}"
	}
	
	// 构建连接表列名
	sourceForeignKey := "{{$.Name}}_id"
	targetForeignKey := "{{.TargetModel}}_id"
	
	// 使用反射获取当前模型的主键值
	val := reflect.ValueOf(m).Elem()
	idField := val.FieldByName("ID")
	if !idField.IsValid() {
		return fmt.Errorf("主键字段不存在: ID")
	}
	
	// 开始事务
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}
	
	// 确保事务回滚或提交
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()
	
	// 第一步：删除现有关联
	deleteQuery := fmt.Sprintf("DELETE FROM %s WHERE %s = ?",
		joinTable, sourceForeignKey)
	
	_, err = tx.ExecContext(ctx, deleteQuery, idField.Interface())
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("删除现有关联失败: %w", err)
	}
	
	// 第二步：添加新关联
	if len(targetIDs) > 0 {
		sourceID := idField.Interface()
		for i, targetID := range targetIDs {
			insertQuery := fmt.Sprintf("INSERT INTO %s (%s, %s) VALUES (?, ?)",
				joinTable, sourceForeignKey, targetForeignKey)
			
			_, err := tx.ExecContext(ctx, insertQuery, sourceID, targetID)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("添加第%d个关联失败: %w", i+1, err)
			}
		}
	}
	
	// 提交事务
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}
	
	return nil
}
{{end}}
{{end}}

func init() {
	mapper.Register("{{.Name}}", {{.Name}}Meta{})
}
`
