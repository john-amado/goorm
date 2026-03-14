package model

//goorm:table users
type User struct {
	ID       int64  `db:"id,primary,auto"`
	Username string `db:"username"`
	Email    string `db:"email"`
	Age      int    `db:"age"`
}
