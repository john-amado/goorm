package model

//goorm:table reviews
type Review struct {
	ID        int64  `db:"id,primary,auto"`
	ProductID int64  `db:"product_id"`
	UserID    int64  `db:"user_id"`
	Rating    int    `db:"rating"`
	Comment   string `db:"comment"`
}