package setup

import (
	"strings"
	"time"

	"github.com/trianggadios/go-gin-boilerplate/internal/config"
	"github.com/trianggadios/go-gin-boilerplate/pkg/log"
)

func InitLogger(dur time.Duration) log.Logger {
	// Prepare the writers based on the config
	writers := setupLogWriters(config.Cfg.Log.Output)

	// Setup logger that can be passed between context
	wr := log.NewZapLogger(writers...)

	// Then init before any use
	wr.Init(dur)

	// Give contextual data should exist on all subsequent logs
	wr = wr.With(
		log.String("app_name", config.Cfg.App.Name),
		log.String("app_env", config.Cfg.App.Env),
		log.String("app_version", config.Cfg.App.Version),
	)

	return wr
}

func adaptLogLevelFromString(lvl string) log.Level {
	switch strings.ToLower(lvl) {
	case "debug":
		return log.DebugLevel
	case "info":
		return log.InfoLevel
	case "warning":
		return log.WarnLevel
	case "error":
		return log.ErrorLevel
	}
	return log.ErrorLevel
}

func setupLogWriters(outputs []string) (out []log.Writer) {
	for _, output := range outputs {
		trimOut := strings.TrimSpace(output)
		switch trimOut {
		case "console":
			out = append(out, log.NewConsoleWriter(adaptLogLevelFromString(config.Cfg.Log.Level.Console)))
		case "file":
			out = append(out, log.NewFileWriter(adaptLogLevelFromString(config.Cfg.Log.Level.File), &log.Config{
				File: log.FileConfig{
					Path: config.Cfg.Log.File.Path,
					Size: config.Cfg.Log.File.Size,
					Age:  config.Cfg.Log.File.Age,
					Num:  config.Cfg.Log.File.Num,
				},
			}))
		case "container":
			out = append(out, log.NewContainerWriter(adaptLogLevelFromString(config.Cfg.Log.Level.Container)))
		}
	}
	return
}
