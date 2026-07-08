package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/engrsakib/erp-system/internal/config"
	"github.com/engrsakib/erp-system/internal/db"
	"github.com/engrsakib/erp-system/internal/http/routes"
)

// @title           ERP System API
// @version         1.0
// @description     ERP backend with Go, Gin, GORM, PostgreSQL, Redis.
// @host      localhost:8080
// @BasePath  /
func main() {
	cfg := config.LoadConfig()

	pg := db.NewPostgres(cfg.DatabaseURL)

	log.Println("Running Database Migration...")
	if err := db.Migrate(pg); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	redisClient := db.NewRedis(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)

	router := routes.NewRouter(pg, redisClient)

	srv := &http.Server{
		Addr:              cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("Server running on %s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced shutdown: %v", err)
	}
	log.Println("Server exited")
}
