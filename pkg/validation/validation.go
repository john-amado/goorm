package validation

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Error 验证错误
type Error struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Errors 验证错误集合
type Errors []*Error

func (es Errors) Error() string {
	messages := make([]string, len(es))
	for i, err := range es {
		messages[i] = err.Error()
	}
	return strings.Join(messages, "; ")
}

// Validator 验证器接口
type Validator interface {
	Validate() error
}

// Rule 验证规则接口
type Rule interface {
	Validate(value interface{}) error
	Name() string
}

// RuleFactory 规则工厂函数类型
type RuleFactory func(params string) (Rule, error)

// RuleRegistry 规则注册器
type RuleRegistry struct {
	factories map[string]RuleFactory
}

var globalRegistry *RuleRegistry

func init() {
	globalRegistry = NewRuleRegistry()
	// 注册内置规则
	RegisterBuiltinRules()
}

// NewRuleRegistry 创建规则注册器
func NewRuleRegistry() *RuleRegistry {
	return &RuleRegistry{
		factories: make(map[string]RuleFactory),
	}
}

// Register 注册规则工厂
func (r *RuleRegistry) Register(name string, factory RuleFactory) {
	r.factories[name] = factory
}

// GetRule 根据名称和参数创建规则
func (r *RuleRegistry) GetRule(name, params string) (Rule, error) {
	factory, ok := r.factories[name]
	if !ok {
		return nil, fmt.Errorf("未知的验证规则: %s", name)
	}
	return factory(params)
}

// RegisterRule 全局注册规则工厂
func RegisterRule(name string, factory RuleFactory) {
	globalRegistry.Register(name, factory)
}

// GetRuleFromRegistry 从全局注册器获取规则
func GetRuleFromRegistry(name, params string) (Rule, error) {
	return globalRegistry.GetRule(name, params)
}

// RegisterBuiltinRules 注册内置规则
func RegisterBuiltinRules() {
	// 注册无参数的内置规则
	noParamRules := map[string]Rule{
		"required": RequiredRule{},
		"email":    EmailRule{},
		"url":      URLRule{},
		"phone":    PhoneRule{},
		"date":     DateRule{},
	}
	
	for name, rule := range noParamRules {
		// 创建局部变量以避免闭包捕获问题
		ruleName := name
		ruleInstance := rule
		RegisterRule(name, func(params string) (Rule, error) {
			if params != "" {
				return nil, fmt.Errorf("规则 %s 不接受参数", ruleName)
			}
			return ruleInstance, nil
		})
	}
	
	// 注册带参数的内置规则
	RegisterRule("min", func(params string) (Rule, error) {
		if params == "" {
			return nil, fmt.Errorf("规则 min 需要参数，例如 min=5")
		}
		min, err := strconv.Atoi(params)
		if err != nil {
			return nil, fmt.Errorf("无效的 min 参数: %s", params)
		}
		return MinLengthRule{Min: min}, nil
	})
	
	RegisterRule("max", func(params string) (Rule, error) {
		if params == "" {
			return nil, fmt.Errorf("规则 max 需要参数，例如 max=10")
		}
		max, err := strconv.Atoi(params)
		if err != nil {
			return nil, fmt.Errorf("无效的 max 参数: %s", params)
		}
		return MaxLengthRule{Max: max}, nil
	})
	
	RegisterRule("range", func(params string) (Rule, error) {
		if params == "" {
			return nil, fmt.Errorf("规则 range 需要参数，例如 range=1-10")
		}
		rangeParts := strings.Split(params, "-")
		if len(rangeParts) != 2 {
			return nil, fmt.Errorf("无效的 range 参数格式，应为 min-max")
		}
		
		min, err := strconv.Atoi(rangeParts[0])
		if err != nil {
			return nil, fmt.Errorf("无效的 range 最小值: %s", rangeParts[0])
		}
		
		max, err := strconv.Atoi(rangeParts[1])
		if err != nil {
			return nil, fmt.Errorf("无效的 range 最大值: %s", rangeParts[1])
		}
		
		return RangeRule{Min: min, Max: max}, nil
	})
	
	RegisterRule("regex", func(params string) (Rule, error) {
		if params == "" {
			return nil, fmt.Errorf("规则 regex 需要参数，例如 regex=^\\d+$")
		}
		pattern, err := regexp.Compile(params)
		if err != nil {
			return nil, fmt.Errorf("无效的正则表达式: %s", err)
		}
		return RegexRule{Pattern: pattern}, nil
	})
	
	RegisterRule("enum", func(params string) (Rule, error) {
		if params == "" {
			return nil, fmt.Errorf("规则 enum 需要参数，例如 enum=red|green|blue")
		}
		values := strings.Split(params, "|")
		return EnumRule{Values: values}, nil
	})
}

// FieldRule 字段验证规则
type FieldRule struct {
	FieldName string
	Rules     []Rule
}

// RequiredRule 必填规则
type RequiredRule struct{}

func (r RequiredRule) Validate(value interface{}) error {
	if value == nil {
		return fmt.Errorf("不能为空")
	}
	
	val := reflect.ValueOf(value)
	if val.Kind() == reflect.Ptr && val.IsNil() {
		return fmt.Errorf("不能为空")
	}
	
	if str, ok := value.(string); ok && strings.TrimSpace(str) == "" {
		return fmt.Errorf("不能为空")
	}
	
	return nil
}

func (r RequiredRule) Name() string { return "required" }

// EmailRule 邮箱规则
type EmailRule struct{}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func (r EmailRule) Validate(value interface{}) error {
	if value == nil {
		return nil // 空值由required规则处理
	}
	
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("必须是字符串")
	}
	
	if str == "" {
		return nil // 空字符串由required规则处理
	}
	
	if !emailRegex.MatchString(str) {
		return fmt.Errorf("邮箱格式不正确")
	}
	
	return nil
}

func (r EmailRule) Name() string { return "email" }

// URLRule URL规则
type URLRule struct{}

var urlRegex = regexp.MustCompile(`^(https?|ftp)://[^\s/$.?#].[^\s]*$`)

func (r URLRule) Validate(value interface{}) error {
	if value == nil {
		return nil // 空值由required规则处理
	}
	
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("必须是字符串")
	}
	
	if str == "" {
		return nil // 空字符串由required规则处理
	}
	
	if !urlRegex.MatchString(str) {
		return fmt.Errorf("URL格式不正确")
	}
	
	return nil
}

func (r URLRule) Name() string { return "url" }

// PhoneRule 手机号规则（中国手机号）
type PhoneRule struct{}

var phoneRegex = regexp.MustCompile(`^1[3-9]\d{9}$`)

func (r PhoneRule) Validate(value interface{}) error {
	if value == nil {
		return nil // 空值由required规则处理
	}
	
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("必须是字符串")
	}
	
	if str == "" {
		return nil // 空字符串由required规则处理
	}
	
	if !phoneRegex.MatchString(str) {
		return fmt.Errorf("手机号格式不正确")
	}
	
	return nil
}

func (r PhoneRule) Name() string { return "phone" }

// DateRule 日期规则（ISO 8601: YYYY-MM-DD）
type DateRule struct{}

var dateRegex = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func (r DateRule) Validate(value interface{}) error {
	if value == nil {
		return nil // 空值由required规则处理
	}
	
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("必须是字符串")
	}
	
	if str == "" {
		return nil // 空字符串由required规则处理
	}
	
	if !dateRegex.MatchString(str) {
		return fmt.Errorf("日期格式不正确，应为YYYY-MM-DD")
	}
	
	// 验证日期有效性
	_, err := time.Parse("2006-01-02", str)
	if err != nil {
		return fmt.Errorf("无效的日期")
	}
	
	return nil
}

func (r DateRule) Name() string { return "date" }

// MinLengthRule 最小长度规则
type MinLengthRule struct {
	Min int
}

func (r MinLengthRule) Validate(value interface{}) error {
	if value == nil {
		return nil
	}
	
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("必须是字符串")
	}
	
	if utf8.RuneCountInString(str) < r.Min {
		return fmt.Errorf("长度不能少于%d个字符", r.Min)
	}
	
	return nil
}

func (r MinLengthRule) Name() string { return "min" }

// MaxLengthRule 最大长度规则
type MaxLengthRule struct {
	Max int
}

func (r MaxLengthRule) Validate(value interface{}) error {
	if value == nil {
		return nil
	}
	
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("必须是字符串")
	}
	
	if utf8.RuneCountInString(str) > r.Max {
		return fmt.Errorf("长度不能超过%d个字符", r.Max)
	}
	
	return nil
}

func (r MaxLengthRule) Name() string { return "max" }

// RangeRule 数值范围规则
type RangeRule struct {
	Min, Max int
}

func (r RangeRule) Validate(value interface{}) error {
	if value == nil {
		return nil
	}
	
	var num int
	switch v := value.(type) {
	case int:
		num = v
	case int8:
		num = int(v)
	case int16:
		num = int(v)
	case int32:
		num = int(v)
	case int64:
		num = int(v)
	case uint:
		num = int(v)
	case uint8:
		num = int(v)
	case uint16:
		num = int(v)
	case uint32:
		num = int(v)
	case uint64:
		num = int(v)
	default:
		return fmt.Errorf("必须是数值类型")
	}
	
	if num < r.Min {
		return fmt.Errorf("不能小于%d", r.Min)
	}
	
	if num > r.Max {
		return fmt.Errorf("不能大于%d", r.Max)
	}
	
	return nil
}

func (r RangeRule) Name() string { return "range" }

// RegexRule 正则表达式规则
type RegexRule struct {
	Pattern *regexp.Regexp
}

func (r RegexRule) Validate(value interface{}) error {
	if value == nil {
		return nil
	}
	
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("必须是字符串")
	}
	
	if !r.Pattern.MatchString(str) {
		return fmt.Errorf("格式不正确")
	}
	
	return nil
}

func (r RegexRule) Name() string { return "regex" }

// EnumRule 枚举值规则
type EnumRule struct {
	Values []string
}

func (r EnumRule) Validate(value interface{}) error {
	if value == nil {
		return nil
	}
	
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("必须是字符串")
	}
	
	for _, v := range r.Values {
		if v == str {
			return nil
		}
	}
	
	return fmt.Errorf("必须是以下值之一: %s", strings.Join(r.Values, ", "))
}

func (r EnumRule) Name() string { return "enum" }

// ValidatorBuilder 验证器构建器
type ValidatorBuilder struct {
	rules       map[string][]FieldRule
	autoParse   bool
	parsedTypes map[reflect.Type]bool
}

// NewValidatorBuilder 创建验证器构建器
func NewValidatorBuilder() *ValidatorBuilder {
	return &ValidatorBuilder{
		rules:       make(map[string][]FieldRule),
		parsedTypes: make(map[reflect.Type]bool),
	}
}

// EnableAutoParse 启用自动解析标签
func (b *ValidatorBuilder) EnableAutoParse() {
	b.autoParse = true
}

// AddRule 添加验证规则
func (b *ValidatorBuilder) AddRule(structName, fieldName string, rule Rule) {
	key := structName
	if _, ok := b.rules[key]; !ok {
		b.rules[key] = []FieldRule{}
	}
	
	// 查找是否已存在该字段的规则
	for i, fr := range b.rules[key] {
		if fr.FieldName == fieldName {
			b.rules[key][i].Rules = append(b.rules[key][i].Rules, rule)
			return
		}
	}
	
	// 新建字段规则
	b.rules[key] = append(b.rules[key], FieldRule{
		FieldName: fieldName,
		Rules:     []Rule{rule},
	})
}

// Validate 验证结构体
func (b *ValidatorBuilder) Validate(structName string, obj interface{}) error {
	fieldRules, ok := b.rules[structName]
	if !ok && b.autoParse {
		// 自动解析结构体标签
		val := reflect.ValueOf(obj)
		if val.Kind() == reflect.Ptr {
			val = val.Elem()
		}
		
		if val.Kind() != reflect.Struct {
			return fmt.Errorf("只能验证结构体")
		}
		
		typ := val.Type()
		// 检查是否已解析过该类型
		if !b.parsedTypes[typ] {
			// 解析结构体字段标签
			for i := 0; i < typ.NumField(); i++ {
				field := typ.Field(i)
				tag := field.Tag.Get("validate")
				if tag == "" {
					continue
				}
				
				rules := ParseTag(tag)
				for _, rule := range rules {
					b.AddRule(structName, field.Name, rule)
				}
			}
			b.parsedTypes[typ] = true
		}
		
		// 重新获取规则
		fieldRules, ok = b.rules[structName]
	}
	
	if !ok {
		return nil // 无验证规则
	}
	
	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	
	if val.Kind() != reflect.Struct {
		return fmt.Errorf("只能验证结构体")
	}
	
	var errs Errors
	for _, fr := range fieldRules {
		field := val.FieldByName(fr.FieldName)
		if !field.IsValid() {
			continue
		}
		
		var fieldValue interface{}
		if field.CanInterface() {
			fieldValue = field.Interface()
		} else {
			// 不可导出的字段，跳过
			continue
		}
		
		for _, rule := range fr.Rules {
			if err := rule.Validate(fieldValue); err != nil {
				errs = append(errs, &Error{
					Field:   fr.FieldName,
					Message: err.Error(),
					Code:    rule.Name(),
				})
				break // 每个字段只报告第一个错误
			}
		}
	}
	
	if len(errs) > 0 {
		return errs
	}
	
	return nil
}

// ParseTag 解析验证标签
func ParseTag(tag string) []Rule {
	if tag == "" {
		return nil
	}
	
	var rules []Rule
	parts := strings.Split(tag, ",")
	
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		
		// 解析规则名称和参数
		var ruleName, params string
		if equalsIndex := strings.Index(part, "="); equalsIndex >= 0 {
			ruleName = part[:equalsIndex]
			params = part[equalsIndex+1:]
		} else {
			ruleName = part
			params = ""
		}
		
		// 从注册表获取规则
		rule, err := GetRuleFromRegistry(ruleName, params)
		if err != nil {
			// 如果规则未找到，记录错误但继续处理其他规则
			// 在实际应用中，可以记录到日志系统或返回错误
			continue
		}
		
		rules = append(rules, rule)
	}
	
	return rules
}