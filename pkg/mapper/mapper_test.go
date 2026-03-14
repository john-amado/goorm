package mapper

import (
	"fmt"
	"log"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// 测试结构体定义
type testUser struct {
	ID       int64  `db:"id,primary,auto"`
	Username string `db:"username"`
	Email    string `db:"email"`
	Age      int    `db:"age"`
}

type testProduct struct {
	ID    int64  `db:"id,primary,auto"`
	Name  string `db:"name"`
	Price int    `db:"price"`
}

// 模拟的生成Meta实现
type mockGeneratedMeta struct {
	tableName string
	hash      string
}

func (m *mockGeneratedMeta) TableName() string {
	return m.tableName
}

func (m *mockGeneratedMeta) ColumnNames() []string {
	return []string{"id", "username", "email", "age"}
}

func (m *mockGeneratedMeta) ColumnValues(v interface{}) ([]interface{}, error) {
	user, ok := v.(testUser)
	if !ok {
		return nil, fmt.Errorf("类型错误")
	}
	return []interface{}{user.ID, user.Username, user.Email, user.Age}, nil
}

func (m *mockGeneratedMeta) GetHash() string {
	return m.hash
}

// 捕获日志输出的工具
type logCapture struct {
	messages []string
	mu       sync.Mutex
}

func (lc *logCapture) Write(p []byte) (n int, err error) {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	message := strings.TrimSpace(string(p))
	lc.messages = append(lc.messages, message)
	return len(p), nil
}

func (lc *logCapture) GetMessages() []string {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	return append([]string{}, lc.messages...)
}

func (lc *logCapture) Clear() {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	lc.messages = nil
}

func (lc *logCapture) Contains(substr string) bool {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	for _, msg := range lc.messages {
		if strings.Contains(msg, substr) {
			return true
		}
	}
	return false
}

// TestStrictModeWithoutGeneratedCode 测试严格模式下没有生成代码的情况
func TestStrictModeWithoutGeneratedCode(t *testing.T) {
	// 捕获日志输出
	lc := &logCapture{}
	originalLogger := log.Writer()
	log.SetOutput(lc)
	defer log.SetOutput(originalLogger)

	// 设置严格模式
	SetMode(ModeGenerated)

	// 清除所有已注册的生成代码
	registryLock.Lock()
	registry = make(map[string]TableMeta)
	registryLock.Unlock()

	// 清除有效性缓存
	validityLock.Lock()
	validityCache = make(map[string]bool)
	validityLock.Unlock()

	// 尝试获取Meta - 应该触发错误
	user := testUser{}
	meta := For(&user)

	// 检查是否返回了errorMeta
	if _, isError := meta.(*errorMeta); !isError {
		t.Errorf("严格模式下缺少生成代码应返回errorMeta，实际类型: %T", meta)
	}

	// 检查日志中是否有错误提示
	if !lc.Contains("ModeGenerated模式下") || !lc.Contains("缺少有效生成代码") {
		t.Errorf("严格模式下应输出错误日志，实际日志: %v", lc.GetMessages())
	}

	// 检查错误信息中是否包含推荐命令
	if !lc.Contains("goorm setup") {
		t.Errorf("错误日志应提示运行'goorm setup'命令")
	}
}

// TestAutoModePartialRollback 测试自动模式下部分回退
func TestAutoModePartialRollback(t *testing.T) {
	// 捕获日志输出
	lc := &logCapture{}
	originalLogger := log.Writer()
	log.SetOutput(lc)
	defer log.SetOutput(originalLogger)

	// 设置自动模式
	SetMode(ModeAuto)

	// 清除所有已注册的生成代码和缓存
	registryLock.Lock()
	registry = make(map[string]TableMeta)
	validityCache = make(map[string]bool)
	registryLock.Unlock()

	validityLock.Lock()
	validityCache = make(map[string]bool)
	validityLock.Unlock()

	// 注册两个结构体的生成代码，但给User一个错误的哈希
	userMeta := &mockGeneratedMeta{
		tableName: "users",
		hash:      "wrong_hash_for_user", // 错误的哈希，模拟结构体已变更
	}
	productMeta := &mockGeneratedMeta{
		tableName: "products",
		hash:      CalculateCurrentHash(reflect.TypeOf(testProduct{})), // 正确的哈希
	}

	Register("testUser", userMeta)
	Register("testProduct", productMeta)

	// 测试User - 应该回退到反射
	user := testUser{}
	userMetaResult := For(&user)
	
	// 检查User是否回退到反射（不是mockGeneratedMeta）
	if _, isMock := userMetaResult.(*mockGeneratedMeta); isMock {
		t.Errorf("User结构体哈希不匹配时应回退到反射，不应使用生成代码")
	}

	// 检查日志中是否有提示
	if !lc.Contains("结构体字段已经变更") || !lc.Contains("testUser") {
		t.Errorf("自动模式下结构体变更应输出提示日志，实际日志: %v", lc.GetMessages())
	}

	lc.Clear()

	// 测试Product - 应该使用生成代码
	product := testProduct{}
	productMetaResult := For(&product)
	
	// 检查Product是否使用生成代码
	if meta, isMock := productMetaResult.(*mockGeneratedMeta); !isMock || meta != productMeta {
		t.Errorf("Product结构体哈希匹配时应使用生成代码")
	}

	// 检查Product没有错误日志
	if lc.Contains("结构体字段已经变更") {
		t.Errorf("Product结构体未变更，不应有变更提示日志")
	}
}

// TestHashCalculationConsistency 测试哈希计算一致性
func TestHashCalculationConsistency(t *testing.T) {
	// 计算testUser的哈希
	userType := reflect.TypeOf(testUser{})
	hash1 := CalculateCurrentHash(userType)
	
	// 再次计算应该得到相同结果
	hash2 := CalculateCurrentHash(userType)
	
	if hash1 != hash2 {
		t.Errorf("相同结构体的哈希计算应一致: hash1=%s, hash2=%s", hash1, hash2)
	}

	// 创建稍有不同的结构体
	type testUserModified struct {
		ID       int64  `db:"id,primary,auto"`
		Username string `db:"username"`
		Email    string `db:"email"`
		Age      int    `db:"age"`
		Address  string `db:"address"` // 新增字段
	}
	
	modifiedType := reflect.TypeOf(testUserModified{})
	hash3 := CalculateCurrentHash(modifiedType)
	
	if hash1 == hash3 {
		t.Errorf("不同结构体的哈希应不同: 原始哈希=%s, 修改后哈希=%s", hash1, hash3)
	}
}

// TestModeGeneratedWithValidCode 测试严格模式下有有效生成代码的情况
func TestModeGeneratedWithValidCode(t *testing.T) {
	// 设置严格模式
	SetMode(ModeGenerated)

	// 清除所有已注册的生成代码和缓存
	registryLock.Lock()
	registry = make(map[string]TableMeta)
	validityCache = make(map[string]bool)
	registryLock.Unlock()

	// 注册有效的生成代码
	userMeta := &mockGeneratedMeta{
		tableName: "users",
		hash:      CalculateCurrentHash(reflect.TypeOf(testUser{})), // 正确的哈希
	}
	Register("testUser", userMeta)

	// 测试获取Meta
	user := testUser{}
	meta := For(&user)
	
	// 应该返回注册的生成代码
	if meta != userMeta {
		t.Errorf("严格模式下有有效生成代码时应返回生成代码")
	}
}

// TestCacheBehavior 测试缓存行为
func TestCacheBehavior(t *testing.T) {
	// 设置自动模式
	SetMode(ModeAuto)

	// 清除所有缓存
	validityLock.Lock()
	validityCache = make(map[string]bool)
	validityLock.Unlock()

	registryLock.Lock()
	registry = make(map[string]TableMeta)
	registryLock.Unlock()

	// 注册哈希不匹配的生成代码
	userMeta := &mockGeneratedMeta{
		tableName: "users",
		hash:      "wrong_hash",
	}
	Register("testUser", userMeta)

	// 第一次调用 - 应该进行哈希校验并缓存结果
	user1 := testUser{}
	meta1 := For(&user1)
	if _, isMock := meta1.(*mockGeneratedMeta); isMock {
		t.Errorf("第一次调用应进行哈希校验，不匹配时应回退到反射")
	}

	// 第二次调用 - 应该使用缓存的结果
	user2 := testUser{}
	meta2 := For(&user2)
	if _, isMock := meta2.(*mockGeneratedMeta); isMock {
		t.Errorf("第二次调用应使用缓存结果，不应再次进行哈希校验")
	}

	// 清除缓存后再次调用
	validityLock.Lock()
	delete(validityCache, "testUser")
	validityLock.Unlock()

	user3 := testUser{}
	meta3 := For(&user3)
	if _, isMock := meta3.(*mockGeneratedMeta); isMock {
		t.Errorf("清除缓存后应重新进行哈希校验")
	}
}