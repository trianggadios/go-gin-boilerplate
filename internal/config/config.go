package config

var Cfg *Config

type Config struct {
	App                 AppConfig           `json:"app" yaml:"app" mapstructure:"app"`
	PostgreSQL          PostgreSQLConfig    `json:"postgresql" yaml:"postgresql"`
	Redis               RedisConfig         `json:"redis" yaml:"redis" mapstructure:"redis"`
	Log                 LogConfig           `json:"log" yaml:"log" mapstructure:"log"`
	GoogleCloudSettings GoogleCloudSettings `json:"google" yaml:"google"  mapstructure:"google"`
	ErrorCode           ErrorCodeConfig     `json:"error_code" yaml:"error_code" mapstructure:"error_code"`
}

type AppConfig struct {
	Name           string        `json:"name" yaml:"name" mapstructure:"name"`
	Version        string        `json:"version" yaml:"version" mapstructure:"version"`
	Env            string        `json:"env" yaml:"env" mapstructure:"env"`
	Host           string        `json:"host" yaml:"host" mapstructure:"host"`
	Port           string        `json:"port" yaml:"port" mapstructure:"port"`
	SetupTimeout   int           `json:"setup_timeout" yaml:"setup_timeout" mapstructure:"setup_timeout"`
	ContextTimeout int           `json:"context_timeout" yaml:"context_timeout" mapstructure:"context_timeout"`
	Swagger        SwaggerConfig `json:"swagger" yaml:"swagger" mapstructure:"swagger"`
}

type SwaggerConfig struct {
	IsActive bool   `json:"is_active" yaml:"is_active" mapstructure:"is_active"`
	URL      string `json:"url" yaml:"url" mapstructure:"url"`
	BasePath string `json:"base_path" yaml:"base_path" mapstructure:"base_path"`
}

type PostgreSQLConfig struct {
	Host            string `json:"host" yaml:"host" mapstructure:"host"`
	Port            int    `json:"port" yaml:"port" mapstructure:"port"`
	Name            string `json:"name" yaml:"name" mapstructure:"name"`
	User            string `json:"user" yaml:"user" mapstructure:"user"`
	Pass            string `json:"pass" yaml:"pass" mapstructure:"pass"`
	TimeZone        string `json:"time_zone" yaml:"time_zone" mapstructure:"time_zone"`
	Timeout         int    `json:"timeout" yaml:"timeout" mapstructure:"timeout"`
	LogLvl          int    `json:"log_lvl" yaml:"log_lvl" mapstructure:"log_lvl"`
	SSLMode         string `json:"sslmode" yaml:"sslmode" mapstructure:"sslmode"`
	SSLRootCert     string `json:"ssl_root_cert" yaml:"ssl_root_cert" mapstructure:"ssl_root_cert"`
	SSLKey          string `json:"ssl_key" yaml:"ssl_key" mapstructure:"ssl_key"`
	SSLCert         string `json:"ssl_cert" yaml:"ssl_cert" mapstructure:"ssl_cert"`
	ConnMaxIdleTime int    `json:"conn_max_idle_time" yaml:"conn_max_idle_time" mapstructure:"conn_max_idle_time"`
	ConnMaxLifetime int    `json:"conn_max_lifetime" yaml:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
	MaxOpenConns    int    `json:"max_open_conns" yaml:"max_open_conns" mapstructure:"max_open_conns"`
	MaxIdleConns    int    `json:"max_idle_conns" yaml:"max_idle_conns" mapstructure:"max_idle_conns"`
}

// Redis Configuration
type RedisConfig struct {
	DB              int    `yaml:"db" json:"db" mapstructure:"db"`
	Host            string `yaml:"host" json:"host" mapstructure:"host"`
	Port            int    `yaml:"port" json:"port" mapstructure:"port"`
	Pass            string `yaml:"pass" json:"pass" mapstructure:"pass"`
	PoolSize        int    `yaml:"pool_size" json:"pool_size" mapstructure:"pool_size"`
	MaxIdleConns    int    `yaml:"max_idle_conns" json:"max_idle_conns" mapstructure:"max_idle_conns"`
	MinIdleConns    int    `yaml:"min_idle_conns" json:"min_idle_conns" mapstructure:"min_idle_conns"`
	MaxActiveConns  int    `yaml:"max_active_conns" json:"max_active_conns" mapstructure:"max_active_conns"`
	ConnMaxIdleTime int    `yaml:"conn_max_idle_time" json:"conn_max_idle_time" mapstructure:"conn_max_idle_time"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime" json:"conn_max_lifetime" mapstructure:"conn_max_lifetime"`
}

// Log Configuration
type LogConfig struct {
	Level struct {
		Console   string `yaml:"console" json:"console" mapstructure:"console"`
		File      string `yaml:"file" json:"file" mapstructure:"file"`
		Container string `yaml:"container" json:"container" mapstructure:"container"`
	} `yaml:"level" json:"level" mapstructure:"level"`

	File struct {
		Path string `yaml:"path" json:"path" mapstructure:"path"`
		Size int    `yaml:"size" json:"size" mapstructure:"size"`
		Age  int    `yaml:"age" json:"age" mapstructure:"age"`
		Num  int    `yaml:"num" json:"num" mapstructure:"num"`
	} `yaml:"file" json:"file" mapstructure:"file"`

	Output []string `yaml:"output" json:"output" mapstructure:"output"`
}

type GoogleCloudSettings struct {
	ClodStorage GCS `json:"cloud_storage" mapstructure:"cloud_storage"`
}

type GCS struct {
	Bucket             string `json:"bucket" mapstructure:"bucket"`
	ServiceAccountPath string `json:"service_account_path" mapstructure:"service_account_path"`
}

type ErrorCodeConfig struct {
	Tribe   string                           `json:"tribe" yaml:"tribe" mapstructure:"tribe"`
	Service string                           `json:"service" yaml:"service" mapstructure:"service"`
	Codes   map[string]ErrorCodeDetailConfig `json:"codes" yaml:"codes" mapstructure:"codes"`
}

type ErrorCodeDetailConfig struct {
	Message    string `json:"message" yaml:"message" mapstructure:"message"`
	Info       string `json:"info" yaml:"info" mapstructure:"info"`
	HTTPStatus int    `json:"http_status" yaml:"http_status" mapstructure:"http_status"`
}
