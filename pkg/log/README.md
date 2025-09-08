# Log Package

The `log` package provides a comprehensive, structured logging system with multiple output targets and backend implementations. It offers a unified interface for logging with support for Zap and slog backends, multiple output formats, and flexible configuration.

## Features

- **Multiple Backends**: Support for Zap and Go's slog
- **Multiple Output Types**: Console, File, Container-optimized logging
- **Structured Logging**: Type-safe structured logging with key-value pairs
- **Log Levels**: Debug, Info, Warn, Error levels
- **File Rotation**: Automatic log file rotation based on size, age, and count
- **Contextual Logging**: Support for logging contexts and grouping
- **Thread-Safe**: Safe for concurrent use
- **No-op Logger**: Provides a no-op implementation for testing

## Core Components

### Logger Interface

The main interface that all logger implementations must satisfy:

```go
type Logger interface {
    Init(dur time.Duration)                    // Initialize the logger
    Flush(dur time.Duration)                   // Flush any pending logs
    With(pr ...Log) Logger                     // Add structured context
    Group(key string, pr ...Log) Logger       // Create grouped logs
    Dbg(msg string, pr ...Log)                // Debug level logging
    Inf(msg string, pr ...Log)                // Info level logging
    Wrn(msg string, pr ...Log)                // Warning level logging
    Err(msg string, pr ...Log)                // Error level logging
}
```

### Log Structure

Structured log data with type safety:

```go
type Log struct {
    typ Type           // Type of the log field
    key string         // Field key
    str string         // String value
    num int           // Integer value
    flt float64       // Float value
    b   bool          // Boolean value
    any interface{}   // Any type value
    err error         // Error value
}
```

### Log Levels

```go
const (
    DebugLevel Level = iota  // Most verbose, usually disabled in production
    InfoLevel               // Default logging priority
    WarnLevel              // Important but don't need individual review
    ErrorLevel             // High-priority, smooth apps shouldn't generate these
)
```

### Output Types

```go
const (
    CONSOLE   Output = iota  // Console/terminal output
    FILE                     // Local file output
    CONTAINER               // Container-optimized console output
)
```

## Usage

### Basic Setup with Zap Backend

```go
import "your-project/pkg/log"

// Create console writer
consoleWriter := log.NewConsoleWriter(log.InfoLevel)

// Create file writer with rotation
fileWriter := log.NewFileWriter(
    log.InfoLevel,
    log.NewConfig(
        log.WithFilePath("./logs/app.log"),
        log.WithFileSize(100),        // 100MB
        log.WithFileAge(30),          // 30 days
        log.WithFileMaxBackup(5),     // Keep 5 old files
    ),
)

// Create logger with multiple writers
logger := log.NewZapLogger(consoleWriter, fileWriter)

// Initialize
logger.Init(5 * time.Second)
defer logger.Flush(5 * time.Second)
```

### Basic Logging

```go
// Simple logging
logger.Inf("Application started")
logger.Err("Something went wrong")

// Structured logging
logger.Inf("User logged in",
    log.String("user_id", "12345"),
    log.String("ip", "192.168.1.1"),
    log.Num("attempt", 1),
)

// Error logging
if err := someOperation(); err != nil {
    logger.Err("Operation failed",
        log.Error(err),
        log.String("operation", "data_processing"),
    )
}
```

### Contextual Logging

```go
// Add context to logger
userLogger := logger.With(
    log.String("user_id", "12345"),
    log.String("session_id", "abcdef"),
)

// All subsequent logs will include this context
userLogger.Inf("Action performed", log.String("action", "file_upload"))
userLogger.Wrn("Rate limit approaching", log.Num("requests", 95))
```

### Grouped Logging

```go
// Create grouped logs (creates nested structure in JSON)
logger.Inf("Request processed",
    log.Group("request",
        log.String("method", "POST"),
        log.String("path", "/api/users"),
        log.Num("status", 200),
    ),
    log.Group("performance",
        log.Float("duration_ms", 156.7),
        log.Num("db_queries", 3),
    ),
)
```

### Log Field Types

```go
// String fields
log.String("key", "value")

// Numeric fields
log.Num("count", 42)
log.Float("duration", 123.45)

// Boolean fields
log.Bool("success", true)

// Any type (uses reflection)
log.Any("data", complexStruct)

// Error fields
log.Error(err)
```

## Configuration

### File Configuration Options

```go
config := log.NewConfig(
    log.WithFilePath("./logs/app.log"),     // Log file path
    log.WithFileSize(100),                   // Max file size in MB
    log.WithFileAge(30),                     // Max age in days
    log.WithFileMaxBackup(5),                // Max number of old files
)
```

### Writer Types

#### Console Writer
```go
writer := log.NewConsoleWriter(log.InfoLevel)
```

#### File Writer
```go
writer := log.NewFileWriter(log.InfoLevel, config)
```

#### Container Writer
```go
writer := log.NewContainerWriter(log.InfoLevel)
```

## Advanced Usage

### Multiple Output Setup

```go
// Different log levels for different outputs
consoleWriter := log.NewConsoleWriter(log.WarnLevel)  // Only warnings and errors to console
fileWriter := log.NewFileWriter(log.DebugLevel, config) // Everything to file

logger := log.NewZapLogger(consoleWriter, fileWriter)
```

### Custom Context Logger

```go
// Create a logger with application context
appLogger := logger.With(
    log.String("service", "user-api"),
    log.String("version", "1.2.3"),
    log.String("environment", "production"),
)

// Use throughout the application
func handleRequest(w http.ResponseWriter, r *http.Request) {
    requestLogger := appLogger.With(
        log.String("request_id", generateRequestID()),
        log.String("method", r.Method),
        log.String("path", r.URL.Path),
    )
    
    requestLogger.Inf("Request started")
    // ... handle request
    requestLogger.Inf("Request completed")
}
```

### Error Handling with Context

```go
func processData(data []byte) error {
    logger.Inf("Processing data", log.Num("size", len(data)))
    
    if err := validate(data); err != nil {
        logger.Err("Data validation failed",
            log.Error(err),
            log.Num("data_size", len(data)),
            log.String("validator", "schema_v2"),
        )
        return err
    }
    
    logger.Inf("Data processed successfully")
    return nil
}
```

## No-op Logger

For testing or when you want to disable logging:

```go
logger := log.NewNop()
// All logging calls will be no-ops
```

## Backend Implementations

### Zap Logger
- High-performance structured logging
- JSON and console encoders
- Production-ready with excellent performance

### Slog Logger
- Go's standard structured logging (Go 1.21+)
- Native Go implementation
- Good performance with standard library integration

## Output Formats

### Console Output (Development)
```
2023-10-15T10:30:45-07:00    INFO    Application started    user_id=12345
```

### JSON Output (Production/File)
```json
{
  "time": "2023-10-15T17:30:45Z",
  "level": "INFO",
  "msg": "Application started",
  "user_id": "12345"
}
```

### Container Output
Optimized JSON format for container log aggregation systems.

## File Rotation

The package automatically rotates log files based on:
- **Size**: When file exceeds configured size limit
- **Age**: When file is older than configured age
- **Count**: Maintains only the configured number of old files

Rotated files are named with timestamps: `app.log.2023-10-15T17-30-45.123`

## Best Practices

1. **Initialize Early**: Call `Init()` early in your application startup
2. **Flush on Exit**: Always call `Flush()` before application termination
3. **Use Structured Logging**: Prefer structured fields over string interpolation
4. **Context Propagation**: Use `With()` to add context rather than repeating fields
5. **Appropriate Levels**: Use appropriate log levels (Debug for development, Info for important events, etc.)
6. **Error Context**: Always include relevant context when logging errors
7. **Performance**: Use debug level judiciously in production

## Dependencies

- `go.uber.org/zap`: Zap logging backend
- `golang.org/x/exp/slog`: Standard library structured logging
- `gopkg.in/natefinch/lumberjack.v2`: Log rotation (implied from file rotation features)

## Package Structure

```
pkg/log/
|__ README.md             # This documentation
|__ log.go                # Core Log structure and types
|__ logger.go             # Logger interface and no-op implementation
|__ config.go             # Configuration structures and options
|__ level.go              # Log level definitions
|__ writer.go             # Writer interface
|__ console_writer.go     # Console output implementation
|__ file_writer.go        # File output implementation
|__ container_writer.go   # Container output implementation
|__ zap_logger.go         # Zap backend implementation
|__ slog_logger.go        # Slog backend implementation
|__ context.go            # Context utilities
|__ stacktrace.go         # Stack trace utilities
|__ transport.go          # Transport layer utilities
```