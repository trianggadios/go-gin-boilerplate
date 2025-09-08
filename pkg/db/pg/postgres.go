// Package gdbpg aka gorm.io/driver/postgres provides a PostgreSQL database dialect for GORM.
package pg

import (
	"strings"

	"github.com/trianggadios/go-gin-boilerplate/pkg/db"
	gormDriverPg "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// PostgresDialectConfig holds the configuration for the Postgres dialect.
type PostgresDialectConfig struct {
	*PostgresDialectDsnConfig
	*PostgresDialectGormCfg
}

// Opt is a functional option for configuring the Postgres dialect.
type Opt func(cfg *PostgresDialectGormCfg)

// PostgresDialectGormCfg holds the configuration for the Postgres GORM dialect.
type PostgresDialectGormCfg struct {
	DriverName           string
	DSN                  string
	WithoutQuotingCheck  bool
	PreferSimpleProtocol bool
	WithoutReturning     bool
	Conn                 gorm.ConnPool
}

// defaultPostgresDialectGormCfg returns the default configuration for the Postgres GORM dialect.
func defaultPostgresDialectGormCfg() *PostgresDialectGormCfg {
	return &PostgresDialectGormCfg{
		DriverName:           "pgx",
		DSN:                  "",
		WithoutQuotingCheck:  false,
		PreferSimpleProtocol: false,
		WithoutReturning:     false,
		Conn:                 nil,
	}
}

// PostgresDialectDsnConfig holds the configuration for the Postgres DSN.
type PostgresDialectDsnConfig struct {
	AppName       string `json:"application_name"`
	DBUser        string `json:"user"`
	DBPass        string `json:"password"`
	DBName        string `json:"dbname"`
	DBHost        string `json:"host"`
	DBPort        string `json:"port"`
	DBTz          string `json:"TimeZone"`
	DBTimeout     string `json:"connect_timeout"`
	DBSSLMode     string `json:"sslmode"`
	DBSSLRootCert string `json:"sslrootcert"`
	DBSSLKey      string `json:"sslkey"`
	DBSSLCert     string `json:"sslcert"`
}

// NewPostgresDialectCfg creates a new PostgresDialectConfig.
func NewPostgresDialectCfg(cfg *PostgresDialectDsnConfig, opts ...Opt) db.Gdb {

	def := defaultPostgresDialectGormCfg()
	dialect := PostgresDialectConfig{
		PostgresDialectDsnConfig: cfg,
		PostgresDialectGormCfg:   def,
	}

	for _, opt := range opts {
		opt(def)
	}

	return &dialect
}

// Dsn implements database.DatabaseConfig.
func (d *PostgresDialectConfig) Dsn() string {
	var params []string

	params = append(params, "application_name="+d.AppName)
	params = append(params, "host="+d.DBHost)
	params = append(params, "user="+d.DBUser)
	params = append(params, "password="+d.DBPass)
	params = append(params, "dbname="+d.DBName)
	params = append(params, "port="+d.DBPort)
	params = append(params, "sslmode="+d.DBSSLMode)
	params = append(params, "TimeZone="+d.DBTz)
	params = append(params, "connect_timeout="+d.DBTimeout)

	// If DBSSLMode is set to "disable", we do not include SSL parameters.
	// If it is set to any other value, we include the SSL parameters if they are provided.
	if d.DBSSLMode != "" && d.DBSSLMode != "disable" {
		if d.DBSSLRootCert != "" {
			params = append(params, "sslrootcert="+d.DBSSLRootCert)
		}
		if d.DBSSLKey != "" {
			params = append(params, "sslkey="+d.DBSSLKey)
		}
		if d.DBSSLCert != "" {
			params = append(params, "sslcert="+d.DBSSLCert)
		}
	}

	// Join all parameters with a space to form the DSN string
	return strings.Join(params, " ")
}

// Dialect implements database.DatabaseConfig.
func (d *PostgresDialectConfig) Dialect() gorm.Dialector {
	return gormDriverPg.New(gormDriverPg.Config{
		DriverName:           d.DriverName,
		DSN:                  d.Dsn(),
		WithoutQuotingCheck:  d.WithoutQuotingCheck,
		PreferSimpleProtocol: d.PreferSimpleProtocol,
		WithoutReturning:     d.WithoutReturning,
	})
}
