package driver

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

func NewPostgres(cfg Config) (*sql.DB, error) {
	driver := NewPostgresDriver()
	return driver.OpenWithConfig(cfg)
}

func DefaultPostgresConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}