// Package detector 为自动生成提供代码分析。
package detector

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// FileInfo 文件信息
type FileInfo struct {
	Path      string
	Package   string
	Structs   []StructInfo
	HasGen    bool // 是否有对应的_gen.go文件
	GenPath   string // 生成文件路径
}

// StructInfo 结构体信息
type StructInfo struct {
	Name      string
	TableName string
	Fields    []FieldInfo
}

// FieldInfo 字段信息
type FieldInfo struct {
	Name       string
	Type       string
	ColumnName string
	Tag        string
	Options    TagOptions
}

// TagOptions 标签选项
type TagOptions struct {
	Primary         bool
	Auto            bool
	OmitEmpty       bool
	JSON            bool
	AssociationType string // belongs_to, has_many, has_one, many_to_many
	ForeignKey      string
	References      string
	JoinTable       string
}

// ScanPackage 扫描包目录
func ScanPackage(dir string) ([]FileInfo, error) {
	var files []FileInfo
	
	// 读取目录
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %w", err)
	}
	
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		
		// 跳过测试文件和已生成文件
		if strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_gen.go") {
			continue
		}
		
		filePath := filepath.Join(dir, name)
		info, err := analyzeFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("分析文件 %s 失败: %w", name, err)
		}
		
		// 检查是否有生成文件
		genPath := strings.TrimSuffix(filePath, ".go") + "_gen.go"
		if _, err := os.Stat(genPath); err == nil {
			info.HasGen = true
			info.GenPath = genPath
		}
		
		files = append(files, *info)
	}
	
	return files, nil
}

// NeedGeneration 检查是否需要生成代码
func NeedGeneration(files []FileInfo) (needGen []FileInfo) {
	for _, file := range files {
		if !file.HasGen && len(file.Structs) > 0 {
			needGen = append(needGen, file)
		}
	}
	return needGen
}

// analyzeFile 分析Go源文件
func analyzeFile(filePath string) (*FileInfo, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("解析文件失败: %w", err)
	}
	
	info := &FileInfo{
		Path:    filePath,
		Package: node.Name.Name,
	}
	
	// 提取结构体信息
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
			
			structInfo := StructInfo{
				Name: typeSpec.Name.Name,
			}
			
			// 获取表名（从注释）
			structInfo.TableName = findTableName(genDecl.Doc)
			if structInfo.TableName == "" {
				structInfo.TableName = strings.ToLower(structInfo.Name)
			}
			
			// 提取字段信息
			for _, field := range structType.Fields.List {
				if len(field.Names) == 0 {
					continue
				}
				
				fieldName := field.Names[0].Name
				fieldType := exprToString(field.Type)
				
				columnName := ""
				tag := ""
				options := TagOptions{}
				if field.Tag != nil {
					tag = strings.Trim(field.Tag.Value, "`")
					columnName, options = parseDbTagWithOptions(tag)
				}
				
				if columnName == "" {
					columnName = strings.ToLower(fieldName)
				}
				
				structInfo.Fields = append(structInfo.Fields, FieldInfo{
					Name:       fieldName,
					Type:       fieldType,
					ColumnName: columnName,
					Tag:        tag,
					Options:    options,
				})
			}
			
			info.Structs = append(info.Structs, structInfo)
		}
	}
	
	return info, nil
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
	case *ast.StarExpr:
		return "*" + exprToString(t.X)
	case *ast.SelectorExpr:
		return exprToString(t.X) + "." + t.Sel.Name
	case *ast.ArrayType:
		return "[]" + exprToString(t.Elt)
	default:
		return fmt.Sprintf("%T", expr)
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