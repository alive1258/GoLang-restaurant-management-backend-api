package kitchen

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(g *echo.Group, db *gorm.DB) {
	repo := NewRepository(db)
	svc := NewService(repo)
	h := NewHandler(svc)

	grp := g.Group("/kitchen")
	grp.GET("/tickets", h.List)
	grp.GET("/tickets/:id", h.Get)
	grp.PATCH("/tickets/:id/start", h.Start)
	grp.PATCH("/tickets/:id/ready", h.Ready)
}