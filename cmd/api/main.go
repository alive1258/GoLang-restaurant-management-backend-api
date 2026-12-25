package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"

	"github.com/alive1258/restaurant-management-api/config"
	"github.com/alive1258/restaurant-management-api/database"
	"github.com/alive1258/restaurant-management-api/internal/server"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	db := database.ConnectDB(cfg)
	e := echo.New()

	srv := server.New(e, db, cfg)
	srv.Setup()

	go func() {
		if err := e.Start(":" + cfg.AppPort); err != nil {
			log.Println("Server stopped:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}
	log.Println("Server exited gracefully")
}