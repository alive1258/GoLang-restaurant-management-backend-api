package menu_items

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(g *echo.Group, db *gorm.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	h := NewHandler(svc)

	grp := g.Group("/menu-items")
	grp.POST("", h.Create)
	grp.GET("", h.List)
	grp.GET("/:id", h.GetByID)
	grp.PATCH("/:id", h.Update)
	grp.PATCH("/:id/availability", h.ToggleAvailability)
	grp.DELETE("/:id", h.Delete)
}