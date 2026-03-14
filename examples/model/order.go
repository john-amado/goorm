package model

//goorm:table orders
type Order struct {
	ID         int64  `db:"id,primary,auto"`
	CustomerID int64  `db:"customer_id"`
	ProductID  int64  `db:"product_id"`
	Quantity   int    `db:"quantity"`
	Status     string `db:"status"`
}