// Package main provides the entry point for the Gin Boilerplate API
//
// @title Gin Boilerplate API
// @version 1.0
// @description This is a production-ready REST API boilerplate built with Go, Gin framework, GORM ORM, and PostgreSQL
// @termsOfService http://swagger.io/terms/
//
// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com
//
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
//
// @host localhost:8080
//
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description API Key for authentication
//
// @schemes http https
// @produce application/json
// @consumes application/json
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/trianggadios/go-gin-boilerplate/cmd/go-gin-boilerplate/setup"
	"github.com/trianggadios/go-gin-boilerplate/internal/config"

	_ "github.com/trianggadios/go-gin-boilerplate/docs" // swagger docs
)

func main() {
	setup.InitConfig()

	router := gin.Default()

	logging := setup.InitLogger(10 * time.Second)

	db := setup.InitDB()

	universalTranslator := setup.InitValidator()

	repo := setup.InitRepository(db)
	uc := setup.InitUsecase(repo)
	handler := setup.InitHandler(uc)

	setup.InitMiddleware(router, logging, universalTranslator)
	setup.InitRouter(router, *handler)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", config.Cfg.App.Port),
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Failed to start server: %v\n", err)
			os.Exit(1)
		}
	}()

	fmt.Printf("Server started on port %s\n", config.Cfg.App.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("Server forced to shutdown: %v\n", err)
	}

	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.Close()
	}

	fmt.Println("Server exited")
}
