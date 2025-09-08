package setup

import (
	"github.com/gin-gonic/gin"
	ut "github.com/go-playground/universal-translator"
	"github.com/trianggadios/go-gin-boilerplate/internal/delivery/middleware"
	"github.com/trianggadios/go-gin-boilerplate/pkg/log"
)

func InitMiddleware(g *gin.Engine, logger log.Logger, universalTranslator *ut.UniversalTranslator) {
	logConfig := middleware.LogMiddlewareConfig{
		TransformFields: []string{},
		Logger:          logger,
	}
	g.Use(
		middleware.RequestID(),
		middleware.SetLogger(logConfig),
		middleware.Logger(logConfig),
		middleware.TranslatorMiddleware(universalTranslator),
	)
}
