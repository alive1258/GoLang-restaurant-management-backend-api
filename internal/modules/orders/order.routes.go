package orders

import (
	"github.com/alive1258/restaurant-management-api/internal/modules/menu_items"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(g *echo.Group, db *gorm.DB) {
	repo := NewRepository(db)
	menuRepo := menu_items.NewRepository(db)
	svc := NewService(repo, menuRepo)
	h := NewHandler(svc)

	grp := g.Group("/orders")
	grp.POST("", h.Create)
	grp.GET("", h.List)
	grp.GET("/:id", h.Get)
	grp.PATCH("/:id/confirm", h.Confirm)
	grp.PATCH("/:id/cancel", h.Cancel)
	grp.PATCH("/:id/complete", h.Complete)
}