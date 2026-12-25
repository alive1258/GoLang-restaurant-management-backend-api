package inventory

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(g *echo.Group, db *gorm.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	h := NewHandler(svc)

	grp := g.Group("/inventory")
	grp.POST("/items", h.CreateItem)
	grp.GET("/items", h.List)
	grp.GET("/low-stock", h.LowStock)
	grp.POST("/adjustments", h.Adjust)
	grp.GET("/movements", h.Movements)
}