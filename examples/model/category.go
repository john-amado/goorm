package model

//goorm:table categories
type Category struct {
	ID          int64  `db:"id,primary,auto"`
	Name        string `db:"name"`
	Description string `db:"description"`
	ParentID    int64  `db:"parent_id"`
}