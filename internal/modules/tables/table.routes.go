package tables

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(g *echo.Group, db *gorm.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	h := NewHandler(svc)

	grp := g.Group("/tables")
	grp.POST("", h.Create)
	grp.GET("", h.List)
	grp.GET("/availability", h.Available)
	grp.GET("/:id", h.Get)
	grp.PATCH("/:id", h.Update)
}