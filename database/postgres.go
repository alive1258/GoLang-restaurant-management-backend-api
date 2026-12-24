package database

import (
	"fmt"
	"log"
	"time"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"github.com/alive1258/restaurant-management-api/config"
)

func ConnectDB(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)})
	if err != nil { log.Fatalf("DB connect failed: %v", err) }
	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(10); sqlDB.SetMaxOpenConns(100); sqlDB.SetConnMaxLifetime(time.Hour)
	if err := sqlDB.Ping(); err != nil { log.Fatalf("DB ping failed: %v", err) }
	log.Println("PostgreSQL connected")
	return db
}
