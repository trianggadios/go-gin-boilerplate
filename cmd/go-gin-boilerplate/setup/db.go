package setup

import (
	"fmt"
	"log"

	"github.com/trianggadios/go-gin-boilerplate/internal/config"
	"github.com/trianggadios/go-gin-boilerplate/pkg/db"
	"github.com/trianggadios/go-gin-boilerplate/pkg/db/pg"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	gormDb, err := db.NewGormDB(
		pg.NewPostgresDialectCfg(
			&pg.PostgresDialectDsnConfig{
				AppName:       config.Cfg.App.Name,
				DBUser:        config.Cfg.PostgreSQL.User,
				DBPass:        config.Cfg.PostgreSQL.Pass,
				DBName:        config.Cfg.PostgreSQL.Name,
				DBHost:        config.Cfg.PostgreSQL.Host,
				DBPort:        fmt.Sprintf("%d", config.Cfg.PostgreSQL.Port),
				DBTz:          config.Cfg.PostgreSQL.TimeZone,
				DBTimeout:     fmt.Sprintf("%d", config.Cfg.PostgreSQL.Timeout),
				DBSSLMode:     config.Cfg.PostgreSQL.SSLMode,
				DBSSLRootCert: config.Cfg.PostgreSQL.SSLRootCert,
				DBSSLKey:      config.Cfg.PostgreSQL.SSLKey,
				DBSSLCert:     config.Cfg.PostgreSQL.SSLCert,
			}), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}
	connectionPooling := db.ConnectionPoolingCfg{
		MaxIdleConns:    config.Cfg.PostgreSQL.MaxIdleConns,
		MaxOpenConns:    config.Cfg.PostgreSQL.MaxOpenConns,
		ConnMaxLifetime: config.Cfg.PostgreSQL.ConnMaxLifetime,
		ConnMaxIdleTime: config.Cfg.PostgreSQL.ConnMaxIdleTime,
	}
	if err := connectionPooling.SetConnPool(gormDb); err != nil {
		log.Fatal("failed to set connection pool database: ", err)
	}
	return gormDb
}
