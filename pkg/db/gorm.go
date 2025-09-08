package db

import (
	"time"

	"gorm.io/gorm"
)

// Gdb aka Gorm Database is an interface for database configuration.
type Gdb interface {
	Dsn() string
	Dialect() gorm.Dialector
}

// NewGdb creates a new database connection.
func NewGormDB(cfg Gdb, gormCfg *gorm.Config) (*gorm.DB, error) {
	db, err := gorm.Open(cfg.Dialect(), gormCfg)
	if err != nil {
		return nil, err
	}

	return db, nil
}

// ConnectionPoolingCfg holds the configuration for database connection pooling.
type ConnectionPoolingCfg struct {
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime int
	ConnMaxIdleTime int
}

// SetConnPool sets the connection pool configuration for the database.
func (c ConnectionPoolingCfg) SetConnPool(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetConnMaxLifetime(time.Duration(c.ConnMaxLifetime) * time.Second) // limit on connection lifetime
	sqlDB.SetMaxIdleConns(c.MaxIdleConns)                                    // Set maximum idle connections
	sqlDB.SetMaxOpenConns(c.MaxOpenConns)                                    // Set maximum open connections
	sqlDB.SetConnMaxIdleTime(time.Duration(c.ConnMaxIdleTime) * time.Second) // No limit on idle connection time
	return nil
}
