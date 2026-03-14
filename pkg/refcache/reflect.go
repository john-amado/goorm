// Package refcache 提供基于反射的元数据生成与缓存。
package refcache

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"
)

// RefMeta 反射元数据，实现与mapper.TableMeta相同的接口（但不导入mapper包）
type RefMeta interface {
	TableName() string
	ColumnNames() []string
	ColumnValues(interface{}) ([]interface{}, error)
}

type cachedMeta struct {
	tableName   string
	columnNames []string
	fieldInfos  []fieldInfo
}

type fieldInfo struct {
	name       string
	columnName string
	fieldIndex int
	fieldType  reflect.Type
}

type reflectedMeta struct {
	typ         reflect.Type
	tableName   string
	columnNames []string
	fieldInfos  []fieldInfo
}

func (m *reflectedMeta) TableName() string {
	return m.tableName
}

func (m *reflectedMeta) ColumnNames() []string {
	return m.columnNames
}

func (m *reflectedMeta) ColumnValues(v interface{}) ([]interface{}, error) {
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Type() != m.typ {
		return nil, fmt.Errorf("expected %v, got %T", m.typ, v)
	}

	values := make([]interface{}, len(m.fieldInfos))
	for i, info := range m.fieldInfos {
		fieldVal := val.Field(info.fieldIndex)
		values[i] = fieldVal.Interface()
	}

	return values, nil
}

var (
	metaCache = sync.Map{} // 类型 -> RefMeta
)

// Config 配置预生成行为
type Config struct {
	PregenEnabled  bool          // 是否启用预生成
	PregenDebounce time.Duration // 防抖时间间隔
}

var (
	defaultConfig = Config{
		PregenEnabled:  false, // 默认关闭，需要用户显式开启
		PregenDebounce: 5 * time.Second,
	}
	currentConfig = defaultConfig
	configLock    sync.RWMutex
)

// SetPregenEnabled 设置预生成开关
func SetPregenEnabled(enabled bool) {
	configLock.Lock()
	defer configLock.Unlock()
	currentConfig.PregenEnabled = enabled

	if enabled {
		fmt.Println("[GoORM] 预生成模式已启用")
		fmt.Println("  新结构体将自动生成代码，下次编译时优化性能")
		fmt.Println("  禁用: SetPregenEnabled(false) 或 GOORM_NO_PREGEN=true")
	}
}

// IsPregenEnabled 检查预生成是否启用
func IsPregenEnabled() bool {
	configLock.RLock()
	defer configLock.RUnlock()

	// 环境变量优先级最高
	if os.Getenv("GOORM_NO_PREGEN") == "true" {
		return false
	}

	return currentConfig.PregenEnabled
}

// SetConfig 设置完整配置
func SetConfig(config Config) {
	configLock.Lock()
	defer configLock.Unlock()
	currentConfig = config
}

// Meta 获取或创建结构体的元数据
func Meta(v interface{}) RefMeta {
	typ := reflect.TypeOf(v)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	// 检查缓存
	if meta, ok := metaCache.Load(typ); ok {
		return meta.(RefMeta)
	}

	// 创建新的元数据
	meta := createMeta(typ)
	metaCache.Store(typ, meta)

	// 尝试触发自动生成（如果可能）
	tryAutoGenerate(typ)

	return meta
}

func createMeta(typ reflect.Type) RefMeta {
	tableName := getTableName(typ)
	fieldInfos := parseFields(typ)
	columnNames := make([]string, len(fieldInfos))

	for i, info := range fieldInfos {
		columnNames[i] = info.columnName
	}

	return &reflectedMeta{
		typ:         typ,
		tableName:   tableName,
		columnNames: columnNames,
		fieldInfos:  fieldInfos,
	}
}

func getTableName(typ reflect.Type) string {
	// TODO: 解析结构体注释中的 //goorm:table
	return strings.ToLower(typ.Name())
}

func parseFields(typ reflect.Type) []fieldInfo {
	var infos []fieldInfo

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		// 只处理导出字段
		if !field.IsExported() {
			continue
		}

		columnName := getColumnName(field)
		infos = append(infos, fieldInfo{
			name:       field.Name,
			columnName: columnName,
			fieldIndex: i,
			fieldType:  field.Type,
		})
	}

	return infos
}

func getColumnName(field reflect.StructField) string {
	tag := field.Tag.Get("db")
	if tag != "" {
		// 处理 "column,option1,option2" 格式
		if idx := strings.Index(tag, ","); idx != -1 {
			return tag[:idx]
		}
		return tag
	}

	// 默认：驼峰转下划线
	return strings.ToLower(field.Name)
}

// Scan 通用的扫描函数
func Scan(rows interface{ Scan(...interface{}) error }, v interface{}) error {
	val := reflect.ValueOf(v)
	if val.Kind() != reflect.Ptr || val.IsNil() {
		return fmt.Errorf("必须提供非nil指针")
	}

	val = val.Elem()
	typ := val.Type()

	// 获取字段指针切片
	fieldPtrs := make([]interface{}, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			fieldPtrs[i] = new(interface{}) // 占位符
			continue
		}
		fieldPtrs[i] = val.Field(i).Addr().Interface()
	}

	return rows.Scan(fieldPtrs...)
}

// tryAutoGenerate 尝试自动生成代码
// 用户想法：在反射时预生成代码，下次编译时使用
func tryAutoGenerate(typ reflect.Type) {
	// 只在开发模式下尝试自动生成
	if !isDevMode() {
		return
	}

	// 检查预生成是否启用
	if !IsPregenEnabled() {
		return
	}

	// 获取包路径和类型名
	pkgPath := typ.PkgPath()
	if pkgPath == "" {
		return
	}

	typeName := typ.Name()
	if typeName == "" {
		return
	}

	// 尝试查找源文件
	sourceFile, err := findSourceFile(pkgPath, typeName)
	if err != nil {
		// 找不到源文件，可能是内建类型或第三方包
		return
	}

	// 检查是否已有生成文件
	genFile := strings.TrimSuffix(sourceFile, ".go") + "_gen.go"
	if _, err := os.Stat(genFile); err == nil {
		// 已有生成文件
		return
	}

	// 异步生成，避免阻塞当前请求
	go func() {
		// 使用防抖机制，避免频繁生成
		if shouldGenerate(sourceFile) {
			generateCode(sourceFile, genFile)
		}
	}()
}

// findSourceFile 查找包含指定类型的源文件
func findSourceFile(pkgPath, typeName string) (string, error) {
	// 简单的实现：在当前目录和子目录中查找
	// 实际应该更智能地定位文件

	// 首先尝试当前目录
	entries, err := os.ReadDir(".")
	if err != nil {
		return "", err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".go") ||
			strings.HasSuffix(name, "_gen.go") ||
			strings.HasSuffix(name, "_test.go") {
			continue
		}

		// 简单检查文件是否包含该类型
		// 实际应该解析AST
		content, err := os.ReadFile(name)
		if err != nil {
			continue
		}

		if strings.Contains(string(content), "type "+typeName+" struct") {
			return name, nil
		}
	}

	return "", fmt.Errorf("未找到包含类型 %s 的源文件", typeName)
}

var (
	lastGenerateTime = make(map[string]time.Time)
	generateLock     sync.Mutex
)

// shouldGenerate 判断是否应该生成（防抖机制）
func shouldGenerate(sourceFile string) bool {
	generateLock.Lock()
	defer generateLock.Unlock()

	now := time.Now()
	lastTime, exists := lastGenerateTime[sourceFile]

	// 使用配置的防抖时间
	configLock.RLock()
	debounce := currentConfig.PregenDebounce
	configLock.RUnlock()

	if exists && now.Sub(lastTime) < debounce {
		return false
	}

	lastGenerateTime[sourceFile] = now
	return true
}

// generateCode 调用生成器生成代码
func generateCode(sourceFile, genFile string) {
	fmt.Printf("[GoORM] 检测到新结构体，预生成代码: %s -> %s\n",
		filepath.Base(sourceFile), filepath.Base(genFile))

	// 调用现有的generator
	// 这里需要调用cmd/generator/main.go
	// 简化实现：直接复制generator的逻辑

	// 尝试调用外部命令
	cmd := exec.Command("go", "run", "cmd/generator/main.go",
		"-input", sourceFile,
		"-output", genFile)

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("[GoORM] 生成代码失败: %v\n%s", err, output)
		return
	}

	fmt.Printf("[GoORM] 预生成完成，下次编译时将使用生成代码\n")
}

func isDevMode() bool {
	// 检查环境变量或构建标签
	// 默认开启自动生成（开发体验优化）
	if os.Getenv("GOORM_NO_AUTO_GEN") == "true" {
		return false
	}

	return os.Getenv("GOORM_DEV") == "true" ||
		os.Getenv("GO_ENV") == "development" ||
		os.Getenv("CI") != "true" // CI环境通常不自动生成
}
