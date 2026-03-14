package replication

import (
	"strings"
)

// ReplicationTag 读写分离标签
type ReplicationTag struct {
	// UseMaster 是否使用主库
	UseMaster bool
	
	// UseSlave 是否使用从库
	UseSlave bool
	
	// Hint 提示信息
	Hint string
}

// ParseReplicationTag 解析读写分离标签
func ParseReplicationTag(tag string) ReplicationTag {
	result := ReplicationTag{}
	
	if tag == "" {
		return result
	}
	
	parts := strings.Split(tag, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		
		switch part {
		case "master":
			result.UseMaster = true
		case "slave":
			result.UseSlave = true
		default:
			if strings.HasPrefix(part, "hint:") {
				result.Hint = strings.TrimPrefix(part, "hint:")
			}
		}
	}
	
	return result
}

// ApplyTagToDB 应用标签到数据库连接
func ApplyTagToDB(db *ReplicationDB, tag ReplicationTag) *ReplicationDB {
	if tag.UseMaster {
		db.WithMode(MasterOnly)
	} else if tag.UseSlave {
		db.WithMode(SlaveOnly)
	} else {
		db.WithMode(AutoMode)
	}
	
	if tag.Hint != "" {
		db.WithHint(tag.Hint)
	}
	
	return db
}

// ExampleUsage 示例使用方式
/*
// 在模型中使用标签
type User struct {
	ID   int    `db:"id"`
	Name string `db:"name"`
	
	// 使用读写分离标签
	// rep:"slave" - 强制使用从库
	// rep:"master" - 强制使用主库
	// rep:"hint:region_east" - 使用提示信息
	_ struct{} `rep:"slave"`
}

// 使用示例
func example() {
	// 创建读写分离管理器
	config := DefaultConfig()
	config.Master.DSN = "root:password@tcp(127.0.0.1:3306)/test"
	config.Slaves = []DatabaseConfig{
		{
			DSN:    "root:password@tcp(127.0.0.1:3307)/test",
			Role:   SlaveRole,
			Weight: 1,
		},
		{
			DSN:    "root:password@tcp(127.0.0.1:3308)/test",
			Role:   SlaveRole,
			Weight: 2,
		},
	}
	
	manager, err := NewReplicationManager(config)
	if err != nil {
		panic(err)
	}
	defer manager.Close()
	
	// 创建数据库连接
	db := NewReplicationDB(manager)
	
	// 根据标签选择数据库
	tag := ParseReplicationTag("slave")
	db = ApplyTagToDB(db, tag)
	
	// 执行查询（自动使用从库）
	// rows, err := db.QueryContext(ctx, "SELECT * FROM users")
	
	// 写操作（自动使用主库）
	// result, err := db.ExecContext(ctx, "INSERT INTO users (name) VALUES (?)", "John")
}
*/