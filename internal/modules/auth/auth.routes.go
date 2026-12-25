package auth

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/alive1258/restaurant-management-api/config"
)

func RegisterRoutes(g *echo.Group, db *gorm.DB, cfg *config.Config) {
	repo := NewRepository(db)
	svc := NewService(repo, cfg)
	h := NewHandler(svc)

	auth := g.Group("/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.Login)
	auth.POST("/refresh", h.Refresh)
	auth.POST("/logout", h.Logout)
}