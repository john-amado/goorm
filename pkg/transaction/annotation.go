package transaction

import (
	"context"
	"fmt"
	"reflect"
	"runtime"
	"strings"
)

// TransactionalAnnotation 事务注解
type TransactionalAnnotation struct {
	// Propagation 传播行为
	Propagation Propagation
	
	// Isolation 隔离级别
	Isolation Isolation
	
	// ReadOnly 是否只读
	ReadOnly bool
	
	// Timeout 超时时间（秒）
	Timeout int
	
	// RollbackFor 需要回滚的异常类型
	RollbackFor []string
	
	// NoRollbackFor 不需要回滚的异常类型
	NoRollbackFor []string
}

// AnnotationParser 注解解析器
type AnnotationParser interface {
	// ParseMethod 解析方法的事务注解
	ParseMethod(method interface{}) (*TransactionalAnnotation, error)
	
	// ParseFunc 解析函数的事务注解
	ParseFunc(fn interface{}) (*TransactionalAnnotation, error)
	
	// ParseStruct 解析结构体的事务注解
	ParseStruct(structType reflect.Type) (map[string]*TransactionalAnnotation, error)
}

// DefaultAnnotationParser 默认注解解析器
type DefaultAnnotationParser struct{}

// NewAnnotationParser 创建注解解析器
func NewAnnotationParser() *DefaultAnnotationParser {
	return &DefaultAnnotationParser{}
}

// ParseMethod 解析方法的事务注解
// 注意：Go没有原生的注解系统，这里使用注释解析
func (p *DefaultAnnotationParser) ParseMethod(method interface{}) (*TransactionalAnnotation, error) {
	// 获取函数名（用于调试）
	_ = runtime.FuncForPC(reflect.ValueOf(method).Pointer()).Name()
	
	// 在实际实现中，这里应该解析源代码中的注释
	// 但为了简化，我们返回默认注解
	return &TransactionalAnnotation{
		Propagation: REQUIRED,
		Isolation:   Default,
		ReadOnly:    false,
		Timeout:     0,
		RollbackFor: []string{},
		NoRollbackFor: []string{},
	}, nil
}

// ParseFunc 解析函数的事务注解
func (p *DefaultAnnotationParser) ParseFunc(fn interface{}) (*TransactionalAnnotation, error) {
	return p.ParseMethod(fn)
}

// ParseStruct 解析结构体的事务注解
func (p *DefaultAnnotationParser) ParseStruct(structType reflect.Type) (map[string]*TransactionalAnnotation, error) {
	result := make(map[string]*TransactionalAnnotation)
	
	// 遍历所有方法
	for i := 0; i < structType.NumMethod(); i++ {
		method := structType.Method(i)
		annotation, err := p.ParseMethod(method.Func.Interface())
		if err != nil {
			return nil, err
		}
		result[method.Name] = annotation
	}
	
	return result, nil
}

// TransactionalProxy 事务代理
type TransactionalProxy struct {
	// Target 目标对象
	Target interface{}
	
	// Manager 事务管理器
	Manager TransactionManager
	
	// Parser 注解解析器
	Parser AnnotationParser
	
	// MethodAnnotations 方法注解缓存
	MethodAnnotations map[string]*TransactionalAnnotation
}

// NewTransactionalProxy 创建事务代理
func NewTransactionalProxy(target interface{}, manager TransactionManager) *TransactionalProxy {
	return &TransactionalProxy{
		Target:            target,
		Manager:          manager,
		Parser:           NewAnnotationParser(),
		MethodAnnotations: make(map[string]*TransactionalAnnotation),
	}
}

// CallMethod 调用方法（带事务）
func (p *TransactionalProxy) CallMethod(ctx context.Context, methodName string, args ...interface{}) (interface{}, error) {
	// 获取方法
	targetValue := reflect.ValueOf(p.Target)
	method := targetValue.MethodByName(methodName)
	
	if !method.IsValid() {
		return nil, fmt.Errorf("方法不存在: %s", methodName)
	}
	
	// 获取注解
	annotation, err := p.getMethodAnnotation(methodName)
	if err != nil {
		return nil, err
	}
	
	// 根据注解决定是否开启事务
	if annotation == nil || annotation.Propagation == SUPPORTS || annotation.Propagation == NOT_SUPPORTED || annotation.Propagation == NEVER {
		// 非事务方式执行
		return p.callMethodWithoutTransaction(ctx, method, args...)
	}
	
	// 事务方式执行
	return p.callMethodWithTransaction(ctx, method, annotation, args...)
}

// getMethodAnnotation 获取方法注解
func (p *TransactionalProxy) getMethodAnnotation(methodName string) (*TransactionalAnnotation, error) {
	// 检查缓存
	if annotation, ok := p.MethodAnnotations[methodName]; ok {
		return annotation, nil
	}
	
	// 解析注解
	targetType := reflect.TypeOf(p.Target)
	for i := 0; i < targetType.NumMethod(); i++ {
		method := targetType.Method(i)
		if method.Name == methodName {
			annotation, err := p.Parser.ParseMethod(method.Func.Interface())
			if err != nil {
				return nil, err
			}
			
			// 缓存结果
			p.MethodAnnotations[methodName] = annotation
			return annotation, nil
		}
	}
	
	return nil, fmt.Errorf("方法不存在: %s", methodName)
}

// callMethodWithoutTransaction 非事务方式调用方法
func (p *TransactionalProxy) callMethodWithoutTransaction(ctx context.Context, method reflect.Value, args ...interface{}) (interface{}, error) {
	// 准备参数
	in := make([]reflect.Value, len(args)+1)
	in[0] = reflect.ValueOf(ctx)
	
	for i, arg := range args {
		in[i+1] = reflect.ValueOf(arg)
	}
	
	// 调用方法
	results := method.Call(in)
	
	// 处理返回值
	if len(results) != 2 {
		return nil, fmt.Errorf("方法必须返回2个值: (结果, 错误)")
	}
	
	result := results[0].Interface()
	err := results[1].Interface()
	
	if err != nil {
		return result, err.(error)
	}
	
	return result, nil
}

// callMethodWithTransaction 事务方式调用方法
func (p *TransactionalProxy) callMethodWithTransaction(ctx context.Context, method reflect.Value, annotation *TransactionalAnnotation, args ...interface{}) (interface{}, error) {
	var result interface{}
	var txErr error
	
	// 使用指定传播行为执行
	err := p.Manager.WithPropagation(ctx, annotation.Propagation, func(tx *Transaction) error {
		// 如果有事务，更新上下文
		if tx != nil {
			ctx = ContextWithTransaction(ctx, tx)
		}
		
		// 准备参数
		in := make([]reflect.Value, len(args)+1)
		in[0] = reflect.ValueOf(ctx)
		
		for i, arg := range args {
			in[i+1] = reflect.ValueOf(arg)
		}
		
		// 调用方法
		results := method.Call(in)
		
		// 处理返回值
		if len(results) != 2 {
			return fmt.Errorf("方法必须返回2个值: (结果, 错误)")
		}
		
		result = results[0].Interface()
		err := results[1].Interface()
		
		if err != nil {
			txErr = err.(error)
			
			// 检查是否需要回滚
			if p.shouldRollback(txErr, annotation) {
				return txErr
			}
			// 不需要回滚，返回nil
			return nil
		}
		
		return nil
	})
	
	// 处理错误
	if err != nil {
		return result, err
	}
	
	if txErr != nil {
		return result, txErr
	}
	
	return result, nil
}

// shouldRollback 检查异常是否需要回滚
func (p *TransactionalProxy) shouldRollback(err error, annotation *TransactionalAnnotation) bool {
	errType := reflect.TypeOf(err).String()
	errMsg := err.Error()
	
	// 检查NoRollbackFor列表
	for _, noRollbackType := range annotation.NoRollbackFor {
		if strings.Contains(errType, noRollbackType) || strings.Contains(errMsg, noRollbackType) {
			return false
		}
	}
	
	// 检查RollbackFor列表
	if len(annotation.RollbackFor) > 0 {
		for _, rollbackType := range annotation.RollbackFor {
			if strings.Contains(errType, rollbackType) || strings.Contains(errMsg, rollbackType) {
				return true
			}
		}
		return false
	}
	
	// 默认所有错误都回滚
	return true
}

// Helper functions for code generation

// TransactionalTag 事务注解标记
// 这个结构体用于代码生成时识别事务方法
type TransactionalTag struct {
	// Value 注解值，如 "@Transactional(propagation=REQUIRED, readOnly=false)"
	Value string
}

// ParseTransactionalTag 解析事务标签
func ParseTransactionalTag(tag string) *TransactionalAnnotation {
	annotation := &TransactionalAnnotation{
		Propagation:   REQUIRED,
		Isolation:     Default,
		ReadOnly:      false,
		Timeout:       0,
		RollbackFor:   []string{},
		NoRollbackFor: []string{},
	}
	
	if tag == "" {
		return annotation
	}
	
	// 解析标签内容
	// 格式: "propagation=REQUIRED,isolation=READ_COMMITTED,readOnly=true,timeout=30"
	parts := strings.Split(tag, ",")
	for _, part := range parts {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		
		key := strings.TrimSpace(kv[0])
		value := strings.TrimSpace(kv[1])
		
		switch key {
		case "propagation":
			annotation.Propagation = parsePropagation(value)
		case "isolation":
			annotation.Isolation = parseIsolation(value)
		case "readOnly":
			annotation.ReadOnly = value == "true"
		case "timeout":
			// 解析超时时间
			fmt.Sscanf(value, "%d", &annotation.Timeout)
		case "rollbackFor":
			annotation.RollbackFor = parseExceptionList(value)
		case "noRollbackFor":
			annotation.NoRollbackFor = parseExceptionList(value)
		}
	}
	
	return annotation
}

// parsePropagation 解析传播行为
func parsePropagation(value string) Propagation {
	switch strings.ToUpper(value) {
	case "REQUIRED":
		return REQUIRED
	case "REQUIRES_NEW":
		return REQUIRES_NEW
	case "NESTED":
		return NESTED
	case "SUPPORTS":
		return SUPPORTS
	case "NOT_SUPPORTED":
		return NOT_SUPPORTED
	case "NEVER":
		return NEVER
	case "MANDATORY":
		return MANDATORY
	default:
		return REQUIRED
	}
}

// parseIsolation 解析隔离级别
func parseIsolation(value string) Isolation {
	switch strings.ToUpper(value) {
	case "READ_UNCOMMITTED":
		return ReadUncommitted
	case "READ_COMMITTED":
		return ReadCommitted
	case "REPEATABLE_READ":
		return RepeatableRead
	case "SERIALIZABLE":
		return Serializable
	default:
		return Default
	}
}

// parseExceptionList 解析异常列表
func parseExceptionList(value string) []string {
	if value == "" {
		return []string{}
	}
	
	exceptions := strings.Split(value, "|")
	result := make([]string, len(exceptions))
	for i, e := range exceptions {
		result[i] = strings.TrimSpace(e)
	}
	
	return result
}

// GenerateTransactionalCode 生成事务代码
// 这个函数用于代码生成器，根据注解生成事务包装代码
func GenerateTransactionalCode(structName, methodName string, annotation *TransactionalAnnotation) string {
	code := `
func (s *%s) %s(ctx context.Context%s) (interface{}, error) {
	var result interface{}
	var err error
	
	// 事务配置
	config := transaction.DefaultConfig()%s
	
	// 执行事务
	txErr := s.txManager.WithPropagation(ctx, %s, func(tx *transaction.Transaction) error {
		// 设置事务上下文
		if tx != nil {
			ctx = transaction.ContextWithTransaction(ctx, tx)
		}
		
		// 调用原始方法
		result, err = s.original%s(ctx%s)
		if err != nil {
			// 检查是否需要回滚
			if shouldRollback(err, %s, %s) {
				return err
			}
			// 不需要回滚
			return nil
		}
		return nil
	})
	
	if txErr != nil {
		return result, txErr
	}
	
	if err != nil {
		return result, err
	}
	
	return result, nil
}
`
	
	// 生成配置代码
	configCode := ""
	if annotation.Isolation != Default {
		configCode += fmt.Sprintf("\n\t.WithIsolation(transaction.%s)", isolationToString(annotation.Isolation))
	}
	if annotation.ReadOnly {
		configCode += "\n\t.WithReadOnly(true)"
	}
	if annotation.Timeout > 0 {
		configCode += fmt.Sprintf("\n\t.WithTimeout(%d)", annotation.Timeout)
	}
	
	// 生成异常列表代码
	rollbackForCode := "[]string{}"
	if len(annotation.RollbackFor) > 0 {
		rollbackForCode = fmt.Sprintf("%#v", annotation.RollbackFor)
	}
	
	noRollbackForCode := "[]string{}"
	if len(annotation.NoRollbackFor) > 0 {
		noRollbackForCode = fmt.Sprintf("%#v", annotation.NoRollbackFor)
	}
	
	return fmt.Sprintf(code,
		structName, methodName,
		"", // 参数列表
		configCode,
		propagationToString(annotation.Propagation),
		methodName,
		"", // 参数
		rollbackForCode,
		noRollbackForCode,
	)
}

// propagationToString 传播行为转字符串
func propagationToString(p Propagation) string {
	switch p {
	case REQUIRED:
		return "REQUIRED"
	case REQUIRES_NEW:
		return "REQUIRES_NEW"
	case NESTED:
		return "NESTED"
	case SUPPORTS:
		return "SUPPORTS"
	case NOT_SUPPORTED:
		return "NOT_SUPPORTED"
	case NEVER:
		return "NEVER"
	case MANDATORY:
		return "MANDATORY"
	default:
		return "REQUIRED"
	}
}

// isolationToString 隔离级别转字符串
func isolationToString(i Isolation) string {
	switch i {
	case ReadUncommitted:
		return "ReadUncommitted"
	case ReadCommitted:
		return "ReadCommitted"
	case RepeatableRead:
		return "RepeatableRead"
	case Serializable:
		return "Serializable"
	default:
		return "Default"
	}
}