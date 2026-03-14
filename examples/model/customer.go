package model

//goorm:table customers
type Customer struct {
	ID        int64  `db:"id,primary,auto"`
	FirstName string `db:"first_name"`
	LastName  string `db:"last_name"`
	Email     string `db:"email"`
	Phone     string `db:"phone"`
}