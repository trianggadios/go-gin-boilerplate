# Database Package

The `db` package provides a comprehensive abstraction layer for database operations using GORM with PostgreSQL support. It offers connection management, configuration, and connection pooling capabilities.

## Features

- **GORM Integration**: Built on top of GORM ORM for Go
- **PostgreSQL Support**: Dedicated PostgreSQL dialect implementation
- **Connection Pooling**: Configurable connection pool management
- **DSN Builder**: Automatic Data Source Name construction
- **SSL Support**: Comprehensive SSL configuration options
- **Flexible Configuration**: Functional options pattern for customization

## Core Components

### Gdb Interface

The main database interface that all database providers must implement:

```go
type Gdb interface {
    Dsn() string             // Generate Data Source Name
    Dialect() gorm.Dialector // Get GORM dialector
}
```

### Connection Pooling Configuration

```go
type ConnectionPoolingCfg struct {
    MaxIdleConns    int // Maximum idle connections
    MaxOpenConns    int // Maximum open connections
    ConnMaxLifetime int // Connection lifetime in seconds
    ConnMaxIdleTime int // Maximum idle time in seconds
}
```

### PostgreSQL Configuration

```go
type PostgresDialectDsnConfig struct {
    AppName       string // Application name
    DBUser        string // Database username
    DBPass        string // Database password
    DBName        string // Database name
    DBHost        string // Database host
    DBPort        string // Database port
    DBTz          string // Timezone
    DBTimeout     string // Connection timeout
    DBSSLMode     string // SSL mode (disable, require, verify-full, etc.)
    DBSSLRootCert string // SSL root certificate path
    DBSSLKey      string // SSL key path
    DBSSLCert     string // SSL certificate path
}
```

## Usage

### Basic Database Setup

```go
import (
    "your-project/pkg/db"
    "your-project/pkg/db/pg"
    "gorm.io/gorm"
)

// Configure PostgreSQL connection
pgConfig := &pg.PostgresDialectDsnConfig{
    AppName:   "MyApp",
    DBUser:    "username",
    DBPass:    "password",
    DBName:    "mydb",
    DBHost:    "localhost",
    DBPort:    "5432",
    DBTz:      "UTC",
    DBTimeout: "30",
    DBSSLMode: "disable",
}

// Create database dialect
dbDialect := pg.NewPostgresDialectCfg(pgConfig)

// Configure GORM
gormConfig := &gorm.Config{
    // Your GORM configuration
}

// Create database connection
database, err := db.NewGormDB(dbDialect, gormConfig)
if err != nil {
    log.Fatal("Failed to connect to database:", err)
}
```

### Connection Pooling Setup

```go
// Configure connection pooling
poolConfig := db.ConnectionPoolingCfg{
    MaxIdleConns:    10,
    MaxOpenConns:    100,
    ConnMaxLifetime: 3600,  // 1 hour
    ConnMaxIdleTime: 300,   // 5 minutes
}

// Apply connection pooling to database
poolConfig.SetConnPool(database)
```

### PostgreSQL with Custom Options

```go
// Create PostgreSQL dialect with custom GORM options
dbDialect := pg.NewPostgresDialectCfg(pgConfig,
    func(cfg *pg.PostgresDialectGormCfg) {
        cfg.PreferSimpleProtocol = true
        cfg.WithoutReturning = false
    },
)
```

### SSL Configuration Examples

#### Development (No SSL)
```go
pgConfig := &pg.PostgresDialectDsnConfig{
    // ... other config
    DBSSLMode: "disable",
}
```

#### Production (SSL Required)
```go
pgConfig := &pg.PostgresDialectDsnConfig{
    // ... other config
    DBSSLMode:     "require",
    DBSSLRootCert: "/path/to/ca-cert.pem",
    DBSSLKey:      "/path/to/client-key.pem",
    DBSSLCert:     "/path/to/client-cert.pem",
}
```

#### Full SSL Verification
```go
pgConfig := &pg.PostgresDialectDsnConfig{
    // ... other config
    DBSSLMode:     "verify-full",
    DBSSLRootCert: "/path/to/ca-cert.pem",
}
```

## Configuration Examples

### Complete Setup with Environment Variables

```go
import "os"

pgConfig := &pg.PostgresDialectDsnConfig{
    AppName:   os.Getenv("APP_NAME"),
    DBUser:    os.Getenv("DB_USER"),
    DBPass:    os.Getenv("DB_PASSWORD"),
    DBName:    os.Getenv("DB_NAME"),
    DBHost:    os.Getenv("DB_HOST"),
    DBPort:    os.Getenv("DB_PORT"),
    DBTz:      "UTC",
    DBTimeout: "30",
    DBSSLMode: os.Getenv("DB_SSL_MODE"),
}

// Create connection with pooling
dbDialect := pg.NewPostgresDialectCfg(pgConfig)
database, err := db.NewGormDB(dbDialect, &gorm.Config{})
if err != nil {
    return err
}

// Configure connection pool
poolConfig := db.ConnectionPoolingCfg{
    MaxIdleConns:    10,
    MaxOpenConns:    100,
    ConnMaxLifetime: 3600,
    ConnMaxIdleTime: 300,
}
poolConfig.SetConnPool(database)
```

## DSN Format

The package automatically constructs PostgreSQL DSN strings in the format:
```
application_name=MyApp host=localhost user=username password=password dbname=mydb port=5432 sslmode=disable TimeZone=UTC connect_timeout=30
```

## Connection Pool Benefits

- **Performance**: Reuses existing connections instead of creating new ones
- **Resource Management**: Limits database connections to prevent overwhelming the database
- **Lifecycle Management**: Automatically closes idle and expired connections
- **Scalability**: Optimizes resource usage for high-concurrency applications

## Error Handling

All database operations return errors for proper error handling:
- `NewGormDB()`: Returns error if connection cannot be established
- `SetConnPool()`: Silently fails if unable to configure pool (logs internally)

## Dependencies

- `gorm.io/gorm`: Object-Relational Mapping library
- `gorm.io/driver/postgres`: PostgreSQL driver for GORM

## Package Structure

```
pkg/db/
|__ README.md          # This documentation
|__ gorm.go            # Main GORM database interface and connection logic
|__ pg/
    |__ postgres.go    # PostgreSQL-specific implementation
```

## Best Practices

1. **Environment Variables**: Store sensitive database credentials in environment variables
2. **Connection Pooling**: Always configure connection pooling for production applications
3. **SSL in Production**: Use SSL connections for production databases
4. **Timeout Configuration**: Set appropriate connection timeouts based on your network
5. **Resource Cleanup**: Ensure database connections are properly closed when the application shuts down