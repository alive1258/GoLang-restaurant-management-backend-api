package middleware

import "github.com/labstack/echo/v4/middleware"

var Logger = middleware.LoggerWithConfig(middleware.LoggerConfig{
	Format: "${time_rfc3339} ${method} ${uri} ${status} ${latency_human}\n",
})
