package model

//goorm:table products
type Product struct {
	ID          int64   `db:"id,primary,auto"`
	Name        string  `db:"name"`
	Price       float64 `db:"price"`
	Stock       int     `db:"stock"`
	Description string  `db:"description"` // 新增字段，模拟结构体变更
}