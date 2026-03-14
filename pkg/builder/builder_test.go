package builder

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

type testUser struct {
	ID       int64  `db:"id"`
	Username string `db:"username"`
	Email    string `db:"email"`
}

// testUserWithPosts 用于测试关联加载的用户模型
type testUserWithPosts struct {
	ID       int64  `db:"id"`
	Username string `db:"username"`
	Email    string `db:"email"`
	Posts    []testPost // 关联字段
	PostsCount int64   // 计数字段
}

func (testUserWithPosts) TableName() string {
	return "users"
}

func (testUserWithPosts) ColumnNames() []string {
	return []string{"id", "username", "email"}
}

func (testUserWithPosts) ColumnValues(v interface{}) ([]interface{}, error) {
	u, ok := v.(testUserWithPosts)
	if !ok {
		return nil, nil
	}
	return []interface{}{u.ID, u.Username, u.Email}, nil
}

// Associations 返回关联信息
func (testUserWithPosts) Associations() []AssociationInfo {
	return []AssociationInfo{
		{
			FieldName:       "Posts",
			Type:            "[]testPost",
			AssociationType: "has_many",
			ForeignKey:      "user_id",
			References:      "id",
			TargetModel:     "posts",
		},
	}
}

// testPost 用于测试的帖子模型
type testPost struct {
	ID     int64  `db:"id"`
	Title  string `db:"title"`
	Body   string `db:"body"`
	UserID int64  `db:"user_id"`
}

func (testPost) TableName() string {
	return "posts"
}

func (testPost) ColumnNames() []string {
	return []string{"id", "title", "body", "user_id"}
}

func (testPost) ColumnValues(v interface{}) ([]interface{}, error) {
	p, ok := v.(testPost)
	if !ok {
		return nil, nil
	}
	return []interface{}{p.ID, p.Title, p.Body, p.UserID}, nil
}

func TestQueryBuilder_Load_WithCount(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	meta := testUserWithPosts{}
	qb := New(db, meta)

	// 模拟用户查询
	userRows := sqlmock.NewRows([]string{"id", "username", "email"}).
		AddRow(1, "john", "john@example.com").
		AddRow(2, "jane", "jane@example.com")
	mock.ExpectQuery("SELECT id, username, email FROM users").WillReturnRows(userRows)

	// 模拟计数查询
	countRows := sqlmock.NewRows([]string{"user_id", "COUNT(*)"}).
		AddRow(1, 3).
		AddRow(2, 5)
	mock.ExpectQuery("SELECT user_id, COUNT\\(\\*\\) FROM posts WHERE user_id IN \\(\\?,\\?\\) GROUP BY user_id").
		WithArgs(1, 2).
		WillReturnRows(countRows)

	ctx := context.Background()
	
	// 执行查询获取用户
	qb.Select()
	rows, err := qb.Query(ctx)
	if err != nil {
		t.Fatalf("查询用户失败: %v", err)
	}
	defer rows.Close()
	
	// 扫描用户到切片
	var users []testUserWithPosts
	for rows.Next() {
		var user testUserWithPosts
		err := rows.Scan(&user.ID, &user.Username, &user.Email)
		if err != nil {
			t.Fatalf("扫描用户失败: %v", err)
		}
		users = append(users, user)
	}
	
	// 预加载计数
	qb.WithCount("Posts", "PostsCount")
	err = qb.Load(ctx, &users)
	if err != nil {
		t.Errorf("Load失败: %v", err)
	}
	
	// 验证计数
	if len(users) != 2 {
		t.Fatalf("期望2个用户，实际%d个", len(users))
	}
	if users[0].PostsCount != 3 {
		t.Errorf("用户1期望PostsCount=3，实际=%d", users[0].PostsCount)
	}
	if users[1].PostsCount != 5 {
		t.Errorf("用户2期望PostsCount=5，实际=%d", users[1].PostsCount)
	}
	
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未满足的预期: %v", err)
	}
}

// testRole 用于测试多对多关联的角色模型
type testRole struct {
	ID   int64  `db:"id"`
	Name string `db:"name"`
}

func (testRole) TableName() string {
	return "roles"
}

func (testRole) ColumnNames() []string {
	return []string{"id", "name"}
}

func (testRole) ColumnValues(v interface{}) ([]interface{}, error) {
	r, ok := v.(testRole)
	if !ok {
		return nil, nil
	}
	return []interface{}{r.ID, r.Name}, nil
}

// testUserWithRoles 用于测试多对多关联的用户模型
type testUserWithRoles struct {
	ID    int64    `db:"id"`
	Name  string   `db:"name"`
	Roles []testRole // 关联字段，many_to_many关系
}

func (testUserWithRoles) TableName() string {
	return "users"
}

func (testUserWithRoles) ColumnNames() []string {
	return []string{"id", "name"}
}

func (testUserWithRoles) ColumnValues(v interface{}) ([]interface{}, error) {
	u, ok := v.(testUserWithRoles)
	if !ok {
		return nil, nil
	}
	return []interface{}{u.ID, u.Name}, nil
}

// Associations 返回关联信息
func (testUserWithRoles) Associations() []AssociationInfo {
	return []AssociationInfo{
		{
			FieldName:       "Roles",
			Type:            "[]testRole",
			AssociationType: "many_to_many",
			JoinTable:       "user_roles",
			TargetModel:     "roles",
		},
	}
}

// testUserWithOrderedPosts 用于测试order_by标签的用户模型
type testUserWithOrderedPosts struct {
	ID    int64    `db:"id"`
	Name  string   `db:"name"`
	Posts []testPost // 关联字段，带有order_by标签
}

func (testUserWithOrderedPosts) TableName() string {
	return "users"
}

func (testUserWithOrderedPosts) ColumnNames() []string {
	return []string{"id", "name"}
}

func (testUserWithOrderedPosts) ColumnValues(v interface{}) ([]interface{}, error) {
	u, ok := v.(testUserWithOrderedPosts)
	if !ok {
		return nil, nil
	}
	return []interface{}{u.ID, u.Name}, nil
}

// Associations 返回关联信息（包含order_by标签）
func (testUserWithOrderedPosts) Associations() []AssociationInfo {
	return []AssociationInfo{
		{
			FieldName:       "Posts",
			Type:            "[]testPost",
			AssociationType: "has_many",
			ForeignKey:      "user_id",
			References:      "id",
			TargetModel:     "posts",
			OrderBy:         "created_at DESC", // 测试order_by标签
		},
	}
}

func TestQueryBuilder_Load_ManyToMany(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	meta := testUserWithRoles{}
	qb := New(db, meta)

	// 模拟用户查询
	userRows := sqlmock.NewRows([]string{"id", "name"}).
		AddRow(1, "john").
		AddRow(2, "jane")
	mock.ExpectQuery("SELECT id, name FROM users").WillReturnRows(userRows)

	// 模拟多对多关联查询
	// 预期JOIN查询：SELECT roles.* FROM roles JOIN user_roles ON roles.id = user_roles.role_id WHERE user_roles.user_id IN (?, ?)
	roleRows := sqlmock.NewRows([]string{"id", "name"}).
		AddRow(1, "admin").
		AddRow(2, "editor").
		AddRow(3, "viewer").
		AddRow(4, "guest")
	mock.ExpectQuery("SELECT user_roles\\.users_id, roles\\.\\* FROM roles JOIN user_roles ON roles\\.id = user_roles\\.roles_id WHERE user_roles\\.users_id IN \\(\\?,\\?\\)").
		WithArgs(1, 2).
		WillReturnRows(roleRows)

	ctx := context.Background()
	
	// 执行查询获取用户
	qb.Select()
	rows, err := qb.Query(ctx)
	if err != nil {
		t.Fatalf("查询用户失败: %v", err)
	}
	defer rows.Close()
	
	// 扫描用户到切片
	var users []testUserWithRoles
	for rows.Next() {
		var user testUserWithRoles
		err := rows.Scan(&user.ID, &user.Name)
		if err != nil {
			t.Fatalf("扫描用户失败: %v", err)
		}
		users = append(users, user)
	}
	
	// 预加载多对多关联
	qb.With("Roles")
	err = qb.Load(ctx, &users)
	if err != nil {
		t.Errorf("Load失败: %v", err)
	}
	
	// 验证关联数据加载
	if len(users) != 2 {
		t.Fatalf("期望2个用户，实际%d个", len(users))
	}
	
	// 验证关联数据已加载
	if len(users[0].Roles) == 0 {
		t.Errorf("用户1的角色未加载")
	}
	
	if len(users[1].Roles) == 0 {
		t.Errorf("用户2的角色未加载")
	}
	
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未满足的预期: %v", err)
	}
}

func TestQueryBuilder_Load_WithOrderBy(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	meta := testUserWithOrderedPosts{}
	qb := New(db, meta)

	// 模拟用户查询
	userRows := sqlmock.NewRows([]string{"id", "name"}).
		AddRow(1, "john")
	mock.ExpectQuery("SELECT id, name FROM users").WillReturnRows(userRows)

	// 模拟关联查询，预期包含ORDER BY子句
	// 注意：由于order_by标签，查询应该包含ORDER BY created_at DESC
	postRows := sqlmock.NewRows([]string{"id", "title", "body", "user_id"}).
		AddRow(1, "Post 1", "Body 1", 1).
		AddRow(2, "Post 2", "Body 2", 1).
		AddRow(3, "Post 3", "Body 3", 1)
	mock.ExpectQuery("SELECT \\* FROM posts WHERE user_id IN \\(\\?\\) ORDER BY created_at DESC").
		WithArgs(1).
		WillReturnRows(postRows)

	ctx := context.Background()
	
	// 执行查询获取用户
	qb.Select()
	rows, err := qb.Query(ctx)
	if err != nil {
		t.Fatalf("查询用户失败: %v", err)
	}
	defer rows.Close()
	
	// 扫描用户到切片
	var users []testUserWithOrderedPosts
	for rows.Next() {
		var user testUserWithOrderedPosts
		err := rows.Scan(&user.ID, &user.Name)
		if err != nil {
			t.Fatalf("扫描用户失败: %v", err)
		}
		users = append(users, user)
	}
	
	// 预加载关联（应该应用默认排序）
	qb.With("Posts")
	err = qb.Load(ctx, &users)
	if err != nil {
		t.Errorf("Load失败: %v", err)
	}
	
	// 验证关联数据加载
	if len(users) != 1 {
		t.Fatalf("期望1个用户，实际%d个", len(users))
	}
	
	// 验证帖子按created_at DESC排序（可以通过检查第一个帖子的ID来验证）
	// 注意：这里我们假设返回的顺序与查询一致
	if len(users[0].Posts) != 3 {
		t.Errorf("期望3个帖子，实际%d个", len(users[0].Posts))
	}
	
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未满足的预期: %v", err)
	}
}

func TestQueryBuilder_Load_WithData(t *testing.T) {
	// TODO: 实现关联数据加载测试
	t.Skip("关联数据加载测试尚未实现")
}

func (testUser) TableName() string {
	return "users"
}

func (testUser) ColumnNames() []string {
	return []string{"id", "username", "email"}
}

func (testUser) ColumnValues(v interface{}) ([]interface{}, error) {
	u, ok := v.(testUser)
	if !ok {
		return nil, nil
	}
	return []interface{}{u.ID, u.Username, u.Email}, nil
}

func TestQueryBuilder_Select(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	meta := testUser{}
	qb := New(db, meta)

	rows := sqlmock.NewRows([]string{"id", "username", "email"}).
		AddRow(1, "john", "john@example.com")
	mock.ExpectQuery("SELECT id, username, email FROM users").
		WillReturnRows(rows)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rowsResult, err := qb.Select().Query(ctx)
	if err != nil {
		t.Errorf("查询失败: %v", err)
		return
	}
	defer rowsResult.Close()

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未满足的预期: %v", err)
	}
}

func TestQueryBuilder_Insert(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	meta := testUser{}
	qb := New(db, meta)

	mock.ExpectExec("INSERT INTO users \\(id, username, email\\) VALUES \\(\\?, \\?, \\?\\)").
		WithArgs(1, "john", "john@example.com").
		WillReturnResult(sqlmock.NewResult(1, 1))

	ctx := context.Background()
	user := testUser{ID: 1, Username: "john", Email: "john@example.com"}
	_, err = qb.Insert(ctx, user)
	if err != nil {
		t.Errorf("插入失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未满足的预期: %v", err)
	}
}

func TestQueryBuilder_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	meta := testUser{}
	qb := New(db, meta)

	mock.ExpectExec("UPDATE users SET id = \\?, username = \\?, email = \\? WHERE id = \\?").
		WithArgs(1, "john_updated", "john_updated@example.com", 1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ctx := context.Background()
	user := testUser{ID: 1, Username: "john_updated", Email: "john_updated@example.com"}
	qb.Where("id = ?", 1)
	_, err = qb.Update(ctx, user)
	if err != nil {
		t.Errorf("更新失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未满足的预期: %v", err)
	}
}

func TestQueryBuilder_Delete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建mock失败: %v", err)
	}
	defer db.Close()

	meta := testUser{}
	qb := New(db, meta)

	mock.ExpectExec("DELETE FROM users WHERE id = \\?").
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	ctx := context.Background()
	qb.Where("id = ?", 1)
	_, err = qb.Delete(ctx)
	if err != nil {
		t.Errorf("删除失败: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("未满足的预期: %v", err)
	}
}
