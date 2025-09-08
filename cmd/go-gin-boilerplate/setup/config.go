package setup

import (
	"log"

	"github.com/trianggadios/go-gin-boilerplate/internal/config"
	"github.com/trianggadios/go-gin-boilerplate/pkg/appcfg"
	"github.com/trianggadios/go-gin-boilerplate/pkg/response"
)

func InitConfig() {
	config.Cfg = &config.Config{}
	vp := appcfg.NewViper(appcfg.NewConfigViper(func(cv *appcfg.ConfigViper) {
		cv.ConfigName = "config"
		cv.ConfigType = "yml"
		cv.ConfigPath = "./configs"
		cv.ConfigFile = "./configs/config.yml"
	}), config.Cfg)
	if err := vp.Init(); err != nil {
		log.Fatalf("failed to init config file: %v", err)
	}
	if err := vp.Load(); err != nil {
		log.Fatalf("failed to load config file: %v", err)
	}
	response.InitTribeAndServiceName(config.Cfg.ErrorCode.Tribe, config.Cfg.ErrorCode.Service)
	convertedCodes := make(map[string]response.StdErrCodeDetail)
	for key, value := range config.Cfg.ErrorCode.Codes {
		convertedCodes[key] = response.StdErrCodeDetail{
			Message:    value.Message,
			Info:       value.Info,
			HTTPStatus: value.HTTPStatus,
		}
	}
	response.LoadErrorConfigFromStruct(convertedCodes)
}
