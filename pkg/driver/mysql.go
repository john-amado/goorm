package driver

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

func NewMySQL(cfg Config) (*sql.DB, error) {
	driver := NewMySQLDriver()
	return driver.OpenWithConfig(cfg)
}

