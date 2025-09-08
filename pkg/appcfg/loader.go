package appcfg

import (
	"fmt"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// Configure signature that's should be implemented by config's provider.
type vp struct {
	vp         *viper.Viper
	once       sync.Once
	cfg        *ConfigViper
	ConfigData any
	mu         sync.RWMutex // for thread safety
}

// NewViper creates a new viper instance
// and applies the given options to it.
// It returns a pointer to the viper instance.
// It takes a pointer to ConfigViper and optional configData as arguments.
func NewViper(cfg *ConfigViper, configData ...any) AppConfiguration {
	vp := vp{
		cfg: cfg,
	}
	if len(configData) > 0 {
		vp.ConfigData = configData[0]
	}
	return &vp
}

// Load to load data from config file to Config variables.
func (v *vp) Init() error {

	v.once.Do(func() {
		v.vp = viper.New()
		v.vp.SetConfigName(v.cfg.ConfigName)
		v.vp.SetConfigType(v.cfg.ConfigType)
		v.vp.AddConfigPath(v.cfg.ConfigPath)
	})

	if err := v.vp.ReadInConfig(); err != nil {
		return err
	}

	// automatic env variables
	v.vp.AutomaticEnv()

	// re-load config on every config file changes occur
	v.vp.OnConfigChange(func(in fsnotify.Event) {
		// update config variables
		if in.Op == fsnotify.Write {
			if err := v.Load(); err != nil {
				fmt.Println("failed to reload config file:", err)
			}
		}
	})

	// watch config file changes
	v.vp.WatchConfig()

	return nil
}

// Load to load data from config file to Config variables.
// It takes a pointer to any type as an argument.
// It uses the viper instance to unmarshal the config data into the provided variable.
// It returns an error if any.
// It does not return any value.
func (v *vp) Load() error {
	// If ConfigData is provided, use it to unmarshal
	// otherwise, read from the config file
	if v.ConfigData != nil {
		v.mu.Lock()
		defer v.mu.Unlock()
		return v.vp.Unmarshal(v.ConfigData)
	}
	return nil
}

// GetClient returns the viper instance.
// It returns the viper instance as an interface{} type.
// This allows the viper instance to be used in a type-agnostic way.
// It is used to access the viper instance from outside the package.
func (v *vp) GetClient() any {
	return v.vp
}
