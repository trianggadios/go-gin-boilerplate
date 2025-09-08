package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	ut "github.com/go-playground/universal-translator"
	"github.com/trianggadios/go-gin-boilerplate/pkg/validator"
)

func TranslatorMiddleware(universalTranslator *ut.UniversalTranslator) gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := c.Request.Header.Get("Accept-Language")
		if lang == "" {
			lang = "id"
		}
		lang = strings.ToLower(lang)

		trans, _ := universalTranslator.GetTranslator(lang)
		if trans == nil {
			trans, _ = universalTranslator.GetTranslator("id")
		}

		// Grab the original request context
		ctx := c.Request.Context()

		// Set value translation to context
		newReq := context.WithValue(ctx, validator.TranslatorKey, trans)
		c.Request = c.Request.WithContext(newReq)

		c.Next()
	}
}
