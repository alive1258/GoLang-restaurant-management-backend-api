package config

import (
	"os"
	"time"
)

type Config struct {
	AppName, AppEnv, AppPort string
	DBHost, DBPort, DBUser, DBPassword, DBName, DBSSLMode string
	JWTAccessSecret, JWTRefreshSecret string
	JWTAccessExpiry, JWTRefreshExpiry time.Duration
	LogLevel string
}

func Load() *Config {
	return &Config{
		AppName: getEnv("APP_NAME", "Restaurant Management API"),
		AppEnv: getEnv("APP_ENV", "development"),
		AppPort: getEnv("APP_PORT", "8080"),
		DBHost: getEnv("DATABASE_HOST", "localhost"),
		DBPort: getEnv("DATABASE_PORT", "5432"),
		DBUser: getEnv("DATABASE_USER", "postgres"),
		DBPassword: getEnv("DATABASE_PASSWORD", "postgres"),
		DBName: getEnv("DATABASE_NAME", "restaurant_management"),
		DBSSLMode: getEnv("DATABASE_SSLMODE", "disable"),
		JWTAccessSecret: getEnv("JWT_ACCESS_SECRET", "dev-access-secret"),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", "dev-refresh-secret"),
		JWTAccessExpiry: parseDuration(getEnv("JWT_ACCESS_EXPIRY", "15m")),
		JWTRefreshExpiry: parseDuration(getEnv("JWT_REFRESH_EXPIRY", "168h")),
		LogLevel: getEnv("LOG_LEVEL", "debug"),
	}
}

func getEnv(k, fb string) string {
	if v := os.Getenv(k); v != "" { return v }
	return fb
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil { return 15 * time.Minute }
	return d
}
