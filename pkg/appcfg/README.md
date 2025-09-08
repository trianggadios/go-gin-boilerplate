# AppCfg Package

The `appcfg` package provides an abstraction layer for application configuration management using Viper. It offers a flexible, thread-safe way to load, manage, and automatically reload configuration files.

## Features

- **Configuration Abstraction**: Clean interface for different configuration providers
- **Viper Integration**: Built on top of the popular Viper configuration library
- **Hot Reload**: Automatically reloads configuration when files change
- **Environment Variables**: Supports automatic environment variable binding
- **Thread Safety**: Protected with mutex for concurrent access
- **Flexible Configuration**: Support for multiple config file formats (JSON, YAML, TOML, etc.)

## Core Components

### AppConfiguration Interface

The main interface that all configuration providers must implement:

```go
type AppConfiguration interface {
    Init() error       // Initialize the configuration provider
    Load() error       // Load configuration data
    GetClient() any    // Get the underlying client instance
}
```

### ConfigViper

Configuration structure for Viper-based configuration:

```go
type ConfigViper struct {
    ConfigType string  // File format (json, yaml, toml, etc.)
    ConfigFile string  // Full path to config file
    ConfigPath string  // Directory containing config file
    ConfigName string  // Config file name without extension
}
```

## Usage

### Basic Setup

```go
import "your-project/pkg/appcfg"

// Create configuration with defaults
cfg := appcfg.NewConfigViper()

// Or with custom options
cfg := appcfg.NewConfigViper(
    func(c *appcfg.ConfigViper) {
        c.ConfigType = "yaml"
        c.ConfigPath = "./config"
        c.ConfigName = "app"
    },
)

// Create configuration provider
configProvider := appcfg.NewViper(cfg, &yourConfigStruct)

// Initialize and load
if err := configProvider.Init(); err != nil {
    log.Fatal("Failed to initialize config:", err)
}

if err := configProvider.Load(); err != nil {
    log.Fatal("Failed to load config:", err)
}
```

### Configuration Structure Example

```go
type AppConfig struct {
    Server struct {
        Host string `json:"host"`
        Port int    `json:"port"`
    } `json:"server"`
    Database struct {
        Host     string `json:"host"`
        Port     int    `json:"port"`
        Username string `json:"username"`
        Password string `json:"password"`
        Name     string `json:"name"`
    } `json:"database"`
}

var config AppConfig
configProvider := appcfg.NewViper(cfg, &config)
```

### Custom Configuration Options

You can customize the configuration using functional options:

```go
cfg := appcfg.NewConfigViper(
    func(c *appcfg.ConfigViper) {
        c.ConfigType = "yaml"
        c.ConfigFile = "./configs/production.yaml"
        c.ConfigPath = "./configs"
        c.ConfigName = "production"
    },
)
```

## Default Configuration

- **ConfigType**: `"json"`
- **ConfigFile**: `"./conf/config.json"`
- **ConfigPath**: `"./conf"`
- **ConfigName**: `"config"`

## File Structure Expected

```
./conf/
|__ config.json
|__ other-configs...
```

## Environment Variables

The package automatically binds environment variables using Viper's `AutomaticEnv()` feature. Environment variables can override configuration file values.

## Hot Reload

Configuration files are automatically watched for changes. When a file is modified (write operation), the configuration is automatically reloaded without requiring application restart.

## Thread Safety

The package uses `sync.RWMutex` to ensure thread-safe access to configuration data, making it safe for use in concurrent applications.

## Error Handling

All methods return errors for proper error handling:
- `Init()`: Returns error if config file cannot be read or watched
- `Load()`: Returns error if config data cannot be unmarshaled

## Dependencies

- `github.com/spf13/viper`: Configuration management
- `github.com/fsnotify/fsnotify`: File system notifications for hot reload