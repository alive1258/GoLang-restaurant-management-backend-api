package restaurants

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(g *echo.Group, db *gorm.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	h := NewHandler(svc)

	g.POST("/restaurants", h.CreateRestaurant)
	g.GET("/restaurants", h.ListRestaurants)
	g.GET("/restaurants/:id", h.GetRestaurant)
	g.POST("/branches", h.CreateBranch)
	g.GET("/restaurants/:restaurant_id/branches", h.ListBranches)
	g.GET("/branches/:id", h.GetBranch)
}