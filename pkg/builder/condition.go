package builder

import (
	"strings"

	"goorm/pkg/driver"
)

// Condition 条件接口
type Condition interface {
	// Build 构建条件SQL和参数
	Build(driver driver.Driver, startIdx int) (sql string, args []interface{})
}

// BasicCondition 基础条件
type BasicCondition struct {
	sql  string
	args []interface{}
}

// NewCondition 创建基础条件
func NewCondition(sql string, args ...interface{}) *BasicCondition {
	return &BasicCondition{sql: sql, args: args}
}

// Build 实现Condition接口
func (c *BasicCondition) Build(drv driver.Driver, startIdx int) (string, []interface{}) {
	// 替换占位符
	sql := c.sql
	args := make([]interface{}, len(c.args))
	copy(args, c.args)

	// 需要替换所有的"?"为正确的占位符
	// 简单实现：遍历替换
	result := ""
	argIdx := 0
	for i := 0; i < len(sql); i++ {
		if i+1 < len(sql) && sql[i] == '?' {
			// 检查是否为转义的问号（如\?）
			if i > 0 && sql[i-1] == '\\' {
				// 移除反斜杠，保留问号
				result = result[:len(result)-1] + "?"
				continue
			}
			result += drv.Placeholder(startIdx + argIdx)
			argIdx++
		} else {
			result += string(sql[i])
		}
	}

	return result, args
}

// LogicalCondition 逻辑条件（AND/OR）
type LogicalCondition struct {
	operator   string
	conditions []Condition
}

// NewAndCondition 创建AND条件
func NewAndCondition(conds ...Condition) *LogicalCondition {
	return &LogicalCondition{operator: "AND", conditions: conds}
}

// NewOrCondition 创建OR条件
func NewOrCondition(conds ...Condition) *LogicalCondition {
	return &LogicalCondition{operator: "OR", conditions: conds}
}

// Build 实现Condition接口
func (lc *LogicalCondition) Build(drv driver.Driver, startIdx int) (string, []interface{}) {
	if len(lc.conditions) == 0 {
		return "1 = 1", nil // 空条件返回true
	}

	if len(lc.conditions) == 1 {
		// 单个条件，不需要括号
		return lc.conditions[0].Build(drv, startIdx)
	}

	// 构建子条件
	var parts []string
	var allArgs []interface{}
	currentIdx := startIdx

	for _, cond := range lc.conditions {
		sql, args := cond.Build(drv, currentIdx)
		parts = append(parts, "("+sql+")")
		allArgs = append(allArgs, args...)
		currentIdx += len(args)
	}

	// 用逻辑运算符连接
	sql := "(" + strings.Join(parts, " "+lc.operator+" ") + ")"
	return sql, allArgs
}
