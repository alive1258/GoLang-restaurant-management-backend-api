package server

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/alive1258/restaurant-management-api/config"
	"github.com/alive1258/restaurant-management-api/internal/middleware"
)

type Server struct {
	echo *echo.Echo
	db   *gorm.DB
	cfg  *config.Config
}

func New(e *echo.Echo, db *gorm.DB, cfg *config.Config) *Server {
	return &Server{echo: e, db: db, cfg: cfg}
}

func (s *Server) Setup() {
	e := s.echo
	e.HideBanner = true

	e.Use(middleware.Logger)
	e.Use(middleware.CORS)
	e.Use(recoverMiddleware())

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]interface{}{
			"success": true,
			"message": "Restaurant Management API is running",
		})
	})

	v1 := e.Group("/api/v1")
	registerPublicRoutes(v1, s.db, s.cfg)
	registerProtectedRoutes(v1, s.db, s.cfg)
}

func recoverMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			defer func() {
				if r := recover(); r != nil {
					c.JSON(500, map[string]interface{}{"success": false, "message": "Internal error"})
				}
			}()
			return next(c)
		}
	}
}