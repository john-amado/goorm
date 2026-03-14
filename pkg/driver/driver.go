// Package driver 为 GoORM 提供数据库驱动抽象。
package driver

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Driver interface {
	Open(dsn string) (*sql.DB, error)
	Placeholder(index int) string
}

type Config struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type BaseDriver struct {
	DriverName string
}

func (d *BaseDriver) Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open(d.DriverName, dsn)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func (d *BaseDriver) Configure(db *sql.DB, cfg Config) error {
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	if cfg.ConnMaxIdleTime > 0 {
		db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}
	return db.Ping()
}

// Placeholder 返回占位符，默认使用问号
func (d *BaseDriver) Placeholder(index int) string {
	return "?"
}

func DefaultConfig(dsn string) Config {
	return Config{
		DSN:             dsn,
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}

type MySQLDriver struct {
	BaseDriver
}

func NewMySQLDriver() *MySQLDriver {
	return &MySQLDriver{
		BaseDriver: BaseDriver{DriverName: "mysql"},
	}
}

func (d *MySQLDriver) Placeholder(index int) string {
	return "?"
}

func (d *MySQLDriver) OpenWithConfig(cfg Config) (*sql.DB, error) {
	db, err := d.Open(cfg.DSN)
	if err != nil {
		return nil, err
	}
	if err := d.Configure(db, cfg); err != nil {
		return nil, err
	}
	return db, nil
}

type PostgresDriver struct {
	BaseDriver
}

func NewPostgresDriver() *PostgresDriver {
	return &PostgresDriver{
		BaseDriver: BaseDriver{DriverName: "postgres"},
	}
}

func (d *PostgresDriver) Placeholder(index int) string {
	return fmt.Sprintf("$%d", index+1)
}

func (d *PostgresDriver) OpenWithConfig(cfg Config) (*sql.DB, error) {
	db, err := d.Open(cfg.DSN)
	if err != nil {
		return nil, err
	}
	if err := d.Configure(db, cfg); err != nil {
		return nil, err
	}
	return db, nil
}

func Placeholders(driver Driver, count int) string {
	if count <= 0 {
		return ""
	}
	placeholders := make([]string, count)
	for i := 0; i < count; i++ {
		placeholders[i] = driver.Placeholder(i)
	}
	return strings.Join(placeholders, ", ")
}
