package driver

import (
	"testing"
)

func TestMySQLDialect(t *testing.T) {
	dialect := NewMySQLDialect()
	
	// 测试名称
	if dialect.Name() != "mysql" {
		t.Errorf("方言名称错误: %s", dialect.Name())
	}
	
	// 测试占位符
	if dialect.Placeholder(0) != "?" {
		t.Errorf("占位符错误: %s", dialect.Placeholder(0))
	}
	
	if dialect.Placeholder(5) != "?" {
		t.Errorf("占位符错误: %s", dialect.Placeholder(5))
	}
	
	// 测试标识符引用
	quoted := dialect.QuoteIdentifier("users")
	if quoted != "`users`" {
		t.Errorf("标识符引用错误: %s", quoted)
	}
	
	quoted = dialect.QuoteIdentifier("schema.users")
	if quoted != "`schema`.`users`" {
		t.Errorf("带schema的标识符引用错误: %s", quoted)
	}
	
	// 测试分页
	pagination := dialect.BuildPagination(10, 0)
	if pagination != " LIMIT 10" {
		t.Errorf("分页错误: %s", pagination)
	}
	
	pagination = dialect.BuildPagination(10, 20)
	if pagination != " LIMIT 10 OFFSET 20" {
		t.Errorf("分页错误: %s", pagination)
	}
	
	pagination = dialect.BuildPagination(0, 20)
	if pagination != " LIMIT 18446744073709551615 OFFSET 20" {
		t.Errorf("只有offset的分页错误: %s", pagination)
	}
	
	// 测试自增
	autoInc := dialect.GetAutoIncrement("id")
	if autoInc != "SELECT LAST_INSERT_ID()" {
		t.Errorf("自增语句错误: %s", autoInc)
	}
	
	// 测试数据类型映射
	typeMappings := map[string]string{
		"int":       "INT",
		"int64":     "BIGINT",
		"float32":   "FLOAT",
		"float64":   "DOUBLE",
		"string":    "VARCHAR(255)",
		"bool":      "TINYINT(1)",
		"time.Time": "DATETIME",
		"[]byte":    "BLOB",
	}
	
	for goType, expected := range typeMappings {
		actual := dialect.DataTypeMapping(goType)
		if actual != expected {
			t.Errorf("数据类型映射错误: %s -> %s (期望: %s)", goType, actual, expected)
		}
	}
	
	// 测试功能支持
	if !dialect.SupportsJSON() {
		t.Error("MySQL应支持JSON")
	}
	
	if dialect.SupportsArrays() {
		t.Error("MySQL不应支持原生数组")
	}
	
	if dialect.SupportsReturning() {
		t.Error("MySQL不应支持RETURNING子句")
	}
	
	// 测试LIKE转义
	escaped := dialect.EscapeLike("test%_value")
	if escaped != "test\\%\\_value" {
		t.Errorf("LIKE转义错误: %s", escaped)
	}
}

func TestPostgresDialect(t *testing.T) {
	dialect := NewPostgresDialect()
	
	// 测试名称
	if dialect.Name() != "postgres" {
		t.Errorf("方言名称错误: %s", dialect.Name())
	}
	
	// 测试占位符
	if dialect.Placeholder(0) != "$1" {
		t.Errorf("占位符错误: %s", dialect.Placeholder(0))
	}
	
	if dialect.Placeholder(5) != "$6" {
		t.Errorf("占位符错误: %s", dialect.Placeholder(5))
	}
	
	// 测试标识符引用
	quoted := dialect.QuoteIdentifier("users")
	if quoted != `"users"` {
		t.Errorf("标识符引用错误: %s", quoted)
	}
	
	quoted = dialect.QuoteIdentifier("public.users")
	if quoted != `"public"."users"` {
		t.Errorf("带schema的标识符引用错误: %s", quoted)
	}
	
	// 测试分页
	pagination := dialect.BuildPagination(10, 0)
	if pagination != " LIMIT 10" {
		t.Errorf("分页错误: %s", pagination)
	}
	
	pagination = dialect.BuildPagination(10, 20)
	if pagination != " LIMIT 10 OFFSET 20" {
		t.Errorf("分页错误: %s", pagination)
	}
	
	pagination = dialect.BuildPagination(0, 20)
	if pagination != " OFFSET 20" {
		t.Errorf("只有offset的分页错误: %s", pagination)
	}
	
	// 测试自增（PostgreSQL使用RETURNING）
	autoInc := dialect.GetAutoIncrement("id")
	if autoInc != "" {
		t.Errorf("自增语句错误: %s", autoInc)
	}
	
	// 测试RETURNING支持
	if !dialect.SupportsReturning() {
		t.Error("PostgreSQL应支持RETURNING子句")
	}
	
	// 测试数据类型映射
	typeMappings := map[string]string{
		"int":       "INTEGER",
		"int64":     "BIGINT",
		"float32":   "REAL",
		"float64":   "DOUBLE PRECISION",
		"string":    "VARCHAR",
		"bool":      "BOOLEAN",
		"time.Time": "TIMESTAMP",
		"[]byte":    "BYTEA",
		"[]int":     "INTEGER[]",
		"[]string":  "TEXT[]",
	}
	
	for goType, expected := range typeMappings {
		actual := dialect.DataTypeMapping(goType)
		if actual != expected {
			t.Errorf("数据类型映射错误: %s -> %s (期望: %s)", goType, actual, expected)
		}
	}
	
	// 测试功能支持
	if !dialect.SupportsJSON() {
		t.Error("PostgreSQL应支持JSON")
	}
	
	if !dialect.SupportsArrays() {
		t.Error("PostgreSQL应支持原生数组")
	}
	
	// 测试LIKE转义
	escaped := dialect.EscapeLike("test%_value")
	if escaped != "test\\%\\_value" {
		t.Errorf("LIKE转义错误: %s", escaped)
	}
	
	// 测试序列
	sequenceSQL := dialect.GetNextSequence("users_id_seq")
	if sequenceSQL != "nextval('users_id_seq')" {
		t.Errorf("序列语句错误: %s", sequenceSQL)
	}
}

func TestSQLiteDialect(t *testing.T) {
	dialect := NewSQLiteDialect()
	
	// 测试名称
	if dialect.Name() != "sqlite3" {
		t.Errorf("方言名称错误: %s", dialect.Name())
	}
	
	// 测试占位符
	if dialect.Placeholder(0) != "?" {
		t.Errorf("占位符错误: %s", dialect.Placeholder(0))
	}
	
	// 测试标识符引用
	quoted := dialect.QuoteIdentifier("users")
	if quoted != `"users"` {
		t.Errorf("标识符引用错误: %s", quoted)
	}
	
	// 测试分页
	pagination := dialect.BuildPagination(10, 20)
	if pagination != " LIMIT 10 OFFSET 20" {
		t.Errorf("分页错误: %s", pagination)
	}
	
	// 测试自增
	autoInc := dialect.GetAutoIncrement("id")
	if autoInc != "SELECT last_insert_rowid()" {
		t.Errorf("自增语句错误: %s", autoInc)
	}
	
	// 测试数据类型映射
	typeMappings := map[string]string{
		"int":       "INTEGER",
		"int64":     "INTEGER",
		"float32":   "REAL",
		"float64":   "REAL",
		"string":    "TEXT",
		"bool":      "INTEGER",
		"time.Time": "TEXT",
		"[]byte":    "BLOB",
	}
	
	for goType, expected := range typeMappings {
		actual := dialect.DataTypeMapping(goType)
		if actual != expected {
			t.Errorf("数据类型映射错误: %s -> %s (期望: %s)", goType, actual, expected)
		}
	}
	
	// 测试功能支持
	if !dialect.SupportsJSON() {
		t.Error("SQLite应支持JSON（通过JSON1扩展）")
	}
	
	if dialect.SupportsArrays() {
		t.Error("SQLite不应支持原生数组")
	}
}

func TestDriverWrapper(t *testing.T) {
	// 创建一个简单的Driver实现
	type testDriver struct {
		BaseDriver
	}
	
	drv := &testDriver{BaseDriver{DriverName: "test"}}
	wrapper := NewDriverWrapper(drv, "test")
	
	// 测试名称
	if wrapper.Name() != "test" {
		t.Errorf("包装器名称错误: %s", wrapper.Name())
	}
	
	// 测试占位符
	if wrapper.Placeholder(0) != "?" {
		t.Errorf("包装器占位符错误: %s", wrapper.Placeholder(0))
	}
	
	// 测试标识符引用（默认不引用）
	quoted := wrapper.QuoteIdentifier("users")
	if quoted != "users" {
		t.Errorf("包装器标识符引用错误: %s", quoted)
	}
	
	// 测试分页
	pagination := wrapper.BuildPagination(10, 20)
	if pagination != " LIMIT 10 OFFSET 20" {
		t.Errorf("包装器分页错误: %s", pagination)
	}
	
	// 测试数据类型映射
	mapping := wrapper.DataTypeMapping("string")
	if mapping != "VARCHAR(255)" {
		t.Errorf("包装器数据类型映射错误: %s", mapping)
	}
	
	// 测试功能支持
	if wrapper.SupportsJSON() {
		t.Error("包装器默认不应支持JSON")
	}
	
	if wrapper.SupportsArrays() {
		t.Error("包装器默认不应支持数组")
	}
	
	if wrapper.SupportsReturning() {
		t.Error("包装器默认不应支持RETURNING")
	}
}

func TestAsDialect(t *testing.T) {
	// 测试将Driver转换为Dialect
	mysqlDriver := NewMySQLDriver()
	dialect := AsDialect(mysqlDriver, "mysql")
	
	if dialect == nil {
		t.Fatal("转换方言失败")
	}
	
	// 测试占位符
	if dialect.Placeholder(0) != "?" {
		t.Errorf("转换后占位符错误: %s", dialect.Placeholder(0))
	}
	
	// 测试包装器
	type testDriver struct {
		BaseDriver
	}
	
	testDrv := &testDriver{BaseDriver{DriverName: "test"}}
	wrappedDialect := AsDialect(testDrv, "test")
	
	if wrappedDialect == nil {
		t.Fatal("包装Driver失败")
	}
	
	// 测试名称
	if wrappedDialect.Name() != "test" {
		t.Errorf("包装后名称错误: %s", wrappedDialect.Name())
	}
}

func TestDefaultDialect(t *testing.T) {
	// 测试默认方言工厂
	mysqlDialect := DefaultDialect("mysql")
	if mysqlDialect.Name() != "mysql" {
		t.Errorf("MySQL方言错误: %s", mysqlDialect.Name())
	}
	
	postgresDialect := DefaultDialect("postgres")
	if postgresDialect.Name() != "postgres" {
		t.Errorf("PostgreSQL方言错误: %s", postgresDialect.Name())
	}
	
	sqliteDialect := DefaultDialect("sqlite3")
	if sqliteDialect.Name() != "sqlite3" {
		t.Errorf("SQLite方言错误: %s", sqliteDialect.Name())
	}
	
	// 测试未知方言
	unknownDialect := DefaultDialect("unknown")
	if unknownDialect.Name() != "unknown" {
		t.Errorf("未知方言错误: %s", unknownDialect.Name())
	}
}

func TestPlaceholders(t *testing.T) {
	mysqlDialect := NewMySQLDialect()
	
	placeholders := Placeholders(mysqlDialect, 3)
	if placeholders != "?, ?, ?" {
		t.Errorf("占位符生成错误: %s", placeholders)
	}
	
	postgresDialect := NewPostgresDialect()
	placeholders = Placeholders(postgresDialect, 3)
	if placeholders != "$1, $2, $3" {
		t.Errorf("PostgreSQL占位符生成错误: %s", placeholders)
	}
	
	// 测试零个占位符
	placeholders = Placeholders(mysqlDialect, 0)
	if placeholders != "" {
		t.Errorf("零占位符错误: %s", placeholders)
	}
}