package mapper

import (
	"fmt"
	"goorm/pkg/refcache"
	"hash/fnv"
	"log"
	"reflect"
	"strings"
	"sync"
	"unicode"
)

type TableMeta interface {
	TableName() string
	ColumnNames() []string
	ColumnValues(interface{}) ([]interface{}, error)
}

// HashableMeta 可哈希的元数据接口
type HashableMeta interface {
	TableMeta
	GetHash() string
}

// errorMeta 错误元数据，用于ModeGenerated模式下找不到生成代码时
type errorMeta struct {
	typeName string
	err      error
}

func (e *errorMeta) TableName() string {
	// 返回占位符表名，但实际使用时ColumnValues会返回错误
	return "missing_" + e.typeName
}

func (e *errorMeta) ColumnNames() []string {
	// 返回空切片，实际使用时ColumnValues会返回错误
	return []string{}
}

func (e *errorMeta) ColumnValues(v interface{}) ([]interface{}, error) {
	return nil, fmt.Errorf("goorm: ModeGenerated模式下%s缺少生成代码: %v", e.typeName, e.err)
}

// Mode 表示运行模式
type Mode int

const (
	ModeAuto      Mode = iota // 自动选择
	ModeReflect               // 强制使用反射
	ModeGenerated             // 强制使用生成代码
)

var (
	currentMode   = ModeAuto
	modeLock      sync.RWMutex
	registry      = make(map[string]TableMeta)
	registryLock  sync.RWMutex
	validityCache = make(map[string]bool) // 缓存生成代码有效性
	validityLock  sync.RWMutex
)

// SetMode 设置运行模式
func SetMode(mode Mode) {
	modeLock.Lock()
	defer modeLock.Unlock()
	currentMode = mode
}

// GetMode 获取当前模式
func GetMode() Mode {
	modeLock.RLock()
	defer modeLock.RUnlock()
	return currentMode
}

// Register 注册生成的Meta
func Register(name string, meta TableMeta) {
	registryLock.Lock()
	defer registryLock.Unlock()
	registry[name] = meta
}

// GetGenerated 获取已注册的生成Meta
func GetGenerated(name string) TableMeta {
	registryLock.RLock()
	defer registryLock.RUnlock()
	return registry[name]
}

// For 智能工厂函数，自动选择最佳实现
func For(v interface{}) TableMeta {
	mode := GetMode()

	switch mode {
	case ModeReflect:
		return refcache.Meta(v)
	case ModeGenerated:
		meta := findGeneratedMeta(v)
		if meta == nil {
			// ModeGenerated模式下找不到有效生成代码，返回错误元数据
			// 而不是回退到反射（严格模式）
			typ := reflect.TypeOf(v)
			if typ.Kind() == reflect.Ptr {
				typ = typ.Elem()
			}
			typeName := typ.Name()
			if typeName == "" {
				typeName = "unknown"
			}
			// 记录严重警告，提示用户更新生成代码
			log.Printf("[goorm] 错误: ModeGenerated模式下%s缺少有效生成代码，请运行'goorm setup'命令设置开发环境或'goorm gen'更新", typeName)
			return &errorMeta{
				typeName: typeName,
				err:      fmt.Errorf("生成代码不可用，请运行'goorm setup'命令设置开发环境或确保结构体一致性"),
			}
		}
		return meta
	default: // ModeAuto
		// 尝试使用生成代码
		if meta := findGeneratedMeta(v); meta != nil {
			return meta
		}
		// 回退到反射
		return refcache.Meta(v)
	}
}

// findGeneratedMeta 尝试查找生成的Meta
func findGeneratedMeta(v interface{}) TableMeta {
	// 通过反射获取类型名
	typ := reflect.TypeOf(v)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	name := typ.Name()
	if name == "" {
		return nil
	}

	// 尝试从注册表获取
	var meta TableMeta
	if m := GetGenerated(name); m != nil {
		meta = m
	} else if pkgPath := typ.PkgPath(); pkgPath != "" {
		// 尝试通过包路径和类型名查找
		fullName := pkgPath + "." + name
		if m := GetGenerated(fullName); m != nil {
			meta = m
		}
	}

	if meta == nil {
		return nil
	}

	// 检查缓存中的有效性
	validityLock.RLock()
	isValid, checked := validityCache[name]
	validityLock.RUnlock()

	if !checked {
		// 首次使用，进行哈希校验
		isValid = isMetaValid(meta, typ)
		validityLock.Lock()
		validityCache[name] = isValid
		validityLock.Unlock()

		// 如果无效，输出提示
		if !isValid {
			log.Printf("[goorm] 提示: %s 结构体字段已经变更，请运行'goorm setup'设置开发环境或'goorm gen'更新生成代码", name)
		}
	}

	if !isValid {
		return nil
	}

	return meta
}

// IsGeneratedAvailable 检查指定类型是否有生成代码可用
func IsGeneratedAvailable(v interface{}) bool {
	return findGeneratedMeta(v) != nil
}

// AutoSwitch 自动切换模式（开发时使用）
func AutoSwitch() {
	// 这里可以添加自动检测逻辑
	// 例如：如果大部分模型都有生成代码，就自动切换到生成模式
	// 暂时保持自动模式
	SetMode(ModeAuto)
}

// isMetaValid 检查生成代码是否与当前结构体匹配
func isMetaValid(meta TableMeta, typ reflect.Type) bool {
	// 尝试转换为HashableMeta接口
	hashable, ok := meta.(HashableMeta)
	if !ok {
		// 生成代码没有实现GetHash方法，可能是旧版本
		// 无法进行哈希校验，认为无效以保证安全
		return false
	}

	// 获取生成代码的哈希
	generatedHash := hashable.GetHash()

	// 计算当前结构体的哈希
	currentHash := CalculateCurrentHash(typ)

	// 比较哈希值
	return generatedHash == currentHash
}

// CalculateCurrentHash 计算当前结构体的哈希（与generator中的计算方式保持一致）
func CalculateCurrentHash(typ reflect.Type) string {
	h := fnv.New64a()

	// 结构体名称
	fmt.Fprintf(h, "name:%s", typ.Name())

	// 遍历所有导出字段
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}

		// 字段名
		fieldName := field.Name
		// 字段类型
		fieldType := field.Type.String()
		// 列名（从db标签解析，或使用默认转换）
		columnName := ""
		if tag := field.Tag.Get("db"); tag != "" {
			parts := strings.Split(tag, ",")
			if len(parts) > 0 && parts[0] != "" {
				columnName = parts[0]
			}
		}
		if columnName == "" {
			columnName = toSnakeCase(fieldName)
		}

		// 添加到哈希计算
		fmt.Fprintf(h, ",field:%s:%s:%s", fieldName, fieldType, columnName)

		// 检查标签选项
		tag := field.Tag.Get("db")
		if tag != "" {
			parts := strings.Split(tag, ",")
			for _, part := range parts[1:] {
				part = strings.TrimSpace(part)
				if part == "primary" {
					fmt.Fprintf(h, ":primary")
				}
				if part == "auto" {
					fmt.Fprintf(h, ":auto")
				}
				// 关联标签解析（简化版）
				if strings.HasPrefix(part, "has_many:") || strings.HasPrefix(part, "has_one:") ||
					strings.HasPrefix(part, "belongs_to:") || strings.HasPrefix(part, "many_to_many:") {
					fmt.Fprintf(h, ":assoc:%s", part)
				}
			}
		}
	}

	return fmt.Sprintf("%x", h.Sum64())
}

// toSnakeCase 将驼峰命名转换为下划线命名（从generator包复制）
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
