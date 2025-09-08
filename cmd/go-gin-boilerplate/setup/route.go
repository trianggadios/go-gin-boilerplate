package setup

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/trianggadios/go-gin-boilerplate/docs"
)

func InitRouter(g *gin.Engine, h Handler) {
	// Swagger documentation
	g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check endpoint
	g.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Service is healthy",
		})
	})

	// API routes
	apiGroup := g.Group("/api")

	// v1
	v1 := apiGroup.Group("v1")

	// User router
	userV1 := v1.Group("/user")
	userV1.GET("/:id", h.UserH.FindByID)
	userV1.GET("", h.UserH.FindList)
	userV1.POST("", h.UserH.CreateUser)
}
