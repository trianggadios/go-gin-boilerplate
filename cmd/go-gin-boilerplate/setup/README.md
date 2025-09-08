# Go Gin Boilerplate - Setup Module

This directory contains the core setup and initialization modules for the Go Gin Boilerplate application. These modules handle the bootstrap process of the application, including configuration loading, database initialization, logging setup, middleware registration, and routing configuration.

## Overview

The setup package provides a clean separation of initialization concerns, making the application modular, testable, and maintainable. Each module in this directory serves a specific purpose in the application startup process.

## Module Structure

```
setup/
├── config.go         # Configuration initialization and loading
├── db.go             # Database connection and configuration
├── logger.go         # Logging system initialization
├── middleware.go     # HTTP middleware registration
├── module.go         # Dependency injection and module wiring
├── provider.go       # External service provider initialization
├── route.go          # HTTP route registration
└── README.md         # This documentation
```

## Modules Description

### config.go
**Purpose**: Configuration management and initialization

**Responsibilities**:
- Load configuration from YAML files using Viper
- Environment variable override support
- Configuration validation
- Global configuration object initialization

**Key Functions**:
- `InitConfig()` - Loads and validates application configuration
- Configuration file paths: `configs/config.yml`

**Configuration Sections**:
- App settings (name, version, port, environment)
- Database configuration (PostgreSQL connection details)
- Redis configuration (caching layer)
- Logging configuration (levels, outputs, file rotation)
- Google Cloud Storage settings
- Error code mappings

### db.go
**Purpose**: Database connection and GORM initialization

**Responsibilities**:
- PostgreSQL database connection establishment
- GORM ORM configuration
- Connection pooling setup
- Database migration support
- Health checks and connection monitoring

**Key Functions**:
- `InitDB()` - Establishes database connection with GORM
- Connection pool configuration
- SSL certificate handling for secure connections
- Database timeout and retry logic

**Features**:
- Connection pooling with configurable limits
- SSL/TLS support with certificate validation
- Connection lifecycle management
- Automatic reconnection handling

### logger.go
**Purpose**: Structured logging system initialization

**Responsibilities**:
- Zap logger configuration and initialization
- Multiple output destinations (console, file, container)
- Log rotation and retention policies
- Log level configuration per environment
- Request ID correlation and structured logging

**Key Functions**:
- `InitLogger(timeout time.Duration)` - Initializes logging system
- File rotation with Lumberjack integration
- Environment-specific log levels
- JSON structured logging for production

**Logging Features**:
- Multiple output streams (stdout, file, cloud)
- Log rotation based on size, age, and count
- Different log levels per output type
- Request correlation IDs
- Performance optimized for high throughput

### middleware.go
**Purpose**: HTTP middleware registration and configuration

**Responsibilities**:
- Middleware chain registration
- Request/response logging
- Authentication and authorization setup
- CORS configuration
- Rate limiting and security headers
- Language detection and internationalization

**Key Functions**:
- `InitMiddleware(router *gin.Engine, logger interface{}, translator ut.UniversalTranslator)` - Registers all middleware

**Middleware Stack**:
1. Request ID generation
2. Language detection and translator setup
3. Request/response logging with body dump
4. Authentication and authorization
5. CORS and security headers
6. Error handling and recovery

### module.go
**Purpose**: Dependency injection and service layer initialization

**Responsibilities**:
- Repository layer initialization
- Use case layer setup
- Handler/controller initialization
- Dependency injection container management
- Service layer orchestration

**Key Functions**:
- `InitRepository(db *gorm.DB)` - Initialize repository layer
- `InitUsecase(repo interface{})` - Initialize business logic layer
- `InitHandler(uc interface{})` - Initialize HTTP handlers

**Dependency Flow**:
```
Database � Repository � UseCase � Handler
```

### provider.go
**Purpose**: External service provider initialization

**Responsibilities**:
- Google Cloud Storage client setup
- Redis client configuration
- External API clients initialization
- Service authentication and credentials management
- Health checks for external services

**Key Functions**:
- `InitProvider()` - Initialize all external service providers
- Cloud storage client with service account authentication
- Redis client with connection pooling
- External service health monitoring

### route.go
**Purpose**: HTTP route registration and API endpoint setup

**Responsibilities**:
- RESTful API route definitions
- Route grouping and versioning
- Swagger documentation integration
- Health check endpoints
- API middleware application

**Key Functions**:
- `InitRouter(router *gin.Engine, handler Handler)` - Register all HTTP routes

**Route Structure**:
```
/health                 # Health check endpoint
/swagger/*             # API documentation
/api/v1/user          # User management endpoints
  ├── GET    /         # List users with pagination
  ├── POST   /         # Create new user
  ├── GET    /:id      # Get user by ID
  ├── PUT    /:id      # Update user
  └── DELETE /:id      # Delete user
```

## Initialization Flow

The application follows this initialization sequence:

```
1. InitConfig()     # Load configuration
2. InitLogger()     # Setup logging
3. InitDB()         # Database connection
4. InitRepository() # Data access layer
5. InitUsecase()    # Business logic layer
6. InitHandler()    # HTTP handlers
7. InitMiddleware() # HTTP middleware
8. InitRouter()     # Route registration
9. Server startup   # HTTP server start
```

## Usage Example

```go
package main

import (
    "github.com/trianggadios/go-gin-boilerplate/cmd/go-gin-boilerplate/setup"
    "github.com/gin-gonic/gin"
)

func main() {
    // Initialize configuration
    app.InitConfig()
    
    // Setup Gin router
    router := gin.Default()
    
    // Initialize logging
    logging := app.InitLogger(10 * time.Second)
    
    // Initialize database
    db := app.InitDB()
    
    // Setup dependency injection
    repo := app.InitRepository(db)
    uc := app.InitUsecase(repo)
    handler := app.InitHandler(uc)
    
    // Setup middleware and routes
    app.InitMiddleware(router, logging, universalTranslator)
    app.InitRouter(router, *handler)
    
    // Start server...
}
```

## Configuration Dependencies

### Required Configuration Sections

1. **App Configuration**:
   - Application name and version
   - Environment (DEVELOPMENT, PRODUCTION)
   - Host and port settings
   - Timeout configurations

2. **Database Configuration**:
   - PostgreSQL connection details
   - Connection pool settings
   - SSL configuration
   - Migration settings

3. **Logging Configuration**:
   - Log levels per output type
   - File rotation settings
   - Output destinations

4. **External Services**:
   - Google Cloud Storage credentials
   - Redis connection details
   - External API endpoints

### Environment Variables

The setup modules support environment variable overrides:

```bash
# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=gin_boilerplate
DB_USER=postgres
DB_PASS=password

# Application
APP_PORT=8080
APP_ENV=DEVELOPMENT

# Logging
LOG_LEVEL=info
LOG_OUTPUT=console,file
```

## Error Handling

Each module implements comprehensive error handling:

- **Configuration**: Validates required fields and formats
- **Database**: Connection retry logic and health checks
- **Logging**: Fallback to console if file logging fails
- **External Services**: Circuit breaker patterns for resilience

## Testing

The setup modules are designed for testability:

```go
// Example test setup
func TestInitDB(t *testing.T) {
    // Setup test configuration
    config.Cfg = &config.Config{
        PostgreSQL: config.PostgreSQLConfig{
            Host: "localhost",
            Port: 5432,
            // ... test config
        },
    }
    
    // Test database initialization
    db := app.InitDB()
    assert.NotNil(t, db)
}
```

## Security Considerations

- **Configuration**: Sensitive data loaded from environment variables
- **Database**: SSL/TLS connections with certificate validation
- **Logging**: No sensitive data logged (passwords, tokens, etc.)
- **Middleware**: Security headers and authentication validation

## Performance Optimizations

- **Database**: Connection pooling with configurable limits
- **Logging**: Asynchronous logging for high throughput
- **Middleware**: Efficient request processing pipeline
- **External Services**: Connection reuse and pooling

## Troubleshooting

### Common Issues

1. **Configuration Loading Failed**:
   - Check if `configs/config.yml` exists
   - Verify YAML syntax and required fields
   - Ensure environment variables are set correctly

2. **Database Connection Failed**:
   - Verify PostgreSQL server is running
   - Check connection parameters in configuration
   - Ensure database exists and user has permissions

3. **Logger Initialization Failed**:
   - Check file system permissions for log directory
   - Verify disk space availability
   - Check log configuration parameters

4. **External Service Connection Failed**:
   - Verify service account credentials
   - Check network connectivity
   - Review service endpoint configuration

### Debug Mode

Enable debug mode for detailed logging:

```bash
export APP_ENV=DEVELOPMENT
export LOG_LEVEL=debug
```

## Contributing

When modifying setup modules:

1. Maintain backward compatibility
2. Add comprehensive error handling
3. Include unit tests for new functionality
4. Update this documentation
5. Follow clean architecture principles
