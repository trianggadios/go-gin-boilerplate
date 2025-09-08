// Package acfg aka Application Configuration provides an abstraction for application configuration.
package appcfg

// AppConfiguration signature that's should be implemented by config's provider.
type AppConfiguration interface {
	// Init do initialization for the implementer.
	Init() error
	// Load to load data from config file to Config variables.
	Load() error
	// GetClient returns the client instance.
	GetClient() any
}

// ConfigViperOpt is a function that can be used to modify the ConfigViper
type ConfigViperOpt func(*ConfigViper)

// ConfigViper is a struct that implements the Configure interface
type ConfigViper struct {
	// ConfigType is the type of the config file
	ConfigType string
	// ConfigFile is the name of the config file
	ConfigFile string
	// ConfigPath is the path to the config file
	ConfigPath string
	// ConfigName is the name of the config file without the extension
	ConfigName string
}

// NewConfigViper creates a new ConfigViper instance
// and applies the given options to it.
func NewConfigViper(opts ...ConfigViperOpt) *ConfigViper {
	defaultCfg := &ConfigViper{
		ConfigType: "json",
		ConfigFile: "./conf/config.json",
		ConfigPath: "./conf",
		ConfigName: "config",
	}

	for _, opt := range opts {
		opt(defaultCfg)
	}

	return defaultCfg
}
