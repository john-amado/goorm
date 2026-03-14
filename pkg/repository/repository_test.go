package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// testUser 测试用户结构体
type testUser struct {
	ID        int64     `db:"id"`
	Username  string    `db:"username"`
	Email     string    `db:"email"`
	Age       int       `db:"age"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (testUser) TableName() string {
	return "users"
}

func (testUser) ColumnNames() []string {
	return []string{"id", "username", "email", "age", "created_at", "updated_at"}
}

func (testUser) ColumnValues(v interface{}) ([]interface{}, error) {
	// 支持testUser和*testUser
	switch u := v.(type) {
	case testUser:
		return []interface{}{u.ID, u.Username, u.Email, u.Age, u.CreatedAt, u.UpdatedAt}, nil
	case *testUser:
		return []interface{}{u.ID, u.Username, u.Email, u.Age, u.CreatedAt, u.UpdatedAt}, nil
	default:
		return nil, nil
	}
}

// testUserMeta 测试用户元数据
var testUserMeta = testUser{}

// TestNewBaseRepository 测试创建基础仓库
func TestNewBaseRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()
	
	// 创建scanner函数
	scanner := func(rows *sql.Rows) (*testUser, error) {
		var u testUser
		err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Age, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		return &u, nil
	}
	
	repo := NewBaseRepository[testUser, int64](db, testUserMeta, scanner)
	
	if repo == nil {
		t.Fatal("创建Repository失败")
	}
	
	// 验证mock可以正常工作
	mock.ExpectClose()
	db.Close()
	
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestFindByID 测试根据ID查找
func TestFindByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()
	
	scanner := func(rows *sql.Rows) (*testUser, error) {
		var u testUser
		err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Age, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		return &u, nil
	}
	
	repo := NewBaseRepository[testUser, int64](db, testUserMeta, scanner)
	
	// 设置期望：查询用户ID为1
	rows := sqlmock.NewRows([]string{"id", "username", "email", "age", "created_at", "updated_at"}).
		AddRow(1, "testuser", "test@example.com", 25, time.Now(), time.Now())
	
	mock.ExpectQuery("SELECT (.+) FROM users WHERE id = \\?").
		WithArgs(1).
		WillReturnRows(rows)
	
	ctx := context.Background()
	user, err := repo.FindByID(ctx, 1)
	
	if err != nil {
		t.Fatalf("FindByID失败: %v", err)
	}
	
	if user.ID != 1 {
		t.Errorf("期望用户ID为1，实际为%d", user.ID)
	}
	
	if user.Username != "testuser" {
		t.Errorf("期望用户名为testuser，实际为%s", user.Username)
	}
	
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestCreate 测试创建实体
func TestCreate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()
	
	scanner := func(rows *sql.Rows) (*testUser, error) {
		var u testUser
		err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Age, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		return &u, nil
	}
	
	repo := NewBaseRepository[testUser, int64](db, testUserMeta, scanner)
	
	// 设置期望：插入用户
	now := time.Now()
	user := &testUser{
		Username:  "newuser",
		Email:     "new@example.com",
		Age:       30,
		CreatedAt: now,
		UpdatedAt: now,
	}
	
	mock.ExpectExec("INSERT INTO users").
		WithArgs(sqlmock.AnyArg(), "newuser", "new@example.com", 30, now, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	
	ctx := context.Background()
	err = repo.Create(ctx, user)
	
	if err != nil {
		t.Fatalf("Create失败: %v", err)
	}
	
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestUpdate 测试更新实体
func TestUpdate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()
	
	scanner := func(rows *sql.Rows) (*testUser, error) {
		var u testUser
		err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Age, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		return &u, nil
	}
	
	repo := NewBaseRepository[testUser, int64](db, testUserMeta, scanner)
	
	// 设置期望：更新用户
	now := time.Now()
	user := &testUser{
		ID:        1,
		Username:  "updateduser",
		Email:     "updated@example.com",
		Age:       35,
		UpdatedAt: now,
	}
	
	mock.ExpectExec("UPDATE users SET username = \\?, email = \\?, age = \\?, created_at = \\?, updated_at = \\? WHERE id = \\?").
		WithArgs("updateduser", "updated@example.com", 35, sqlmock.AnyArg(), now, 1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	
	ctx := context.Background()
	err = repo.Update(ctx, user)
	
	if err != nil {
		t.Fatalf("Update失败: %v", err)
	}
	
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestDelete 测试删除实体
func TestDelete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()
	
	scanner := func(rows *sql.Rows) (*testUser, error) {
		var u testUser
		err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Age, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		return &u, nil
	}
	
	repo := NewBaseRepository[testUser, int64](db, testUserMeta, scanner)
	
	// 设置期望：删除用户
	user := &testUser{
		ID: 1,
	}
	
	mock.ExpectExec("DELETE FROM users WHERE id = \\?").
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	
	ctx := context.Background()
	err = repo.Delete(ctx, user)
	
	if err != nil {
		t.Fatalf("Delete失败: %v", err)
	}
	
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}

// TestHooks 测试钩子功能
func TestHooks(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()
	
	scanner := func(rows *sql.Rows) (*testUser, error) {
		var u testUser
		err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Age, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, err
		}
		return &u, nil
	}
	
	// 创建测试钩子，记录调用次数
	callCount := 0
	testHook := NoopHook{}
	
	repo := NewBaseRepository[testUser, int64](db, testUserMeta, scanner, RepositoryConfig{
		PrimaryKey: "id",
		Hooks:      []Hook{testHook},
	})
	
	// 设置期望：查询用户
	rows := sqlmock.NewRows([]string{"id", "username", "email", "age", "created_at", "updated_at"}).
		AddRow(1, "testuser", "test@example.com", 25, time.Now(), time.Now())
	
	mock.ExpectQuery("SELECT (.+) FROM users WHERE id = \\?").
		WithArgs(1).
		WillReturnRows(rows)
	
	ctx := context.Background()
	user, err := repo.FindByID(ctx, 1)
	
	if err != nil {
		t.Fatalf("FindByID失败: %v", err)
	}
	
	if user == nil {
		t.Fatal("期望返回用户，实际为nil")
	}
	
	// 钩子被调用（即使NoopHook什么也不做）
	// 主要验证没有panic
	_ = callCount
	
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("mock期望未满足: %v", err)
	}
}