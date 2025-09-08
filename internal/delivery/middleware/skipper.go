package middleware

import "github.com/gin-gonic/gin"

// Skipper defines a function to skip middleware. Returning true skips processing
// the middleware.
type Skipper func(c *gin.Context) bool

// BeforeFunc defines a function which is executed just before the middleware.
type BeforeFunc func(c *gin.Context)

// DefaultSkipper returns false which processes the middleware.
func DefaultSkipper(*gin.Context) bool {
	return false
}
