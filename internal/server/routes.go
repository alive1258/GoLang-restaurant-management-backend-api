package server

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"github.com/alive1258/restaurant-management-api/config"
	"github.com/alive1258/restaurant-management-api/internal/middleware"
	"github.com/alive1258/restaurant-management-api/internal/modules/auth"
	"github.com/alive1258/restaurant-management-api/internal/modules/categories"
	"github.com/alive1258/restaurant-management-api/internal/modules/customers"
	"github.com/alive1258/restaurant-management-api/internal/modules/inventory"
	"github.com/alive1258/restaurant-management-api/internal/modules/kitchen"
	"github.com/alive1258/restaurant-management-api/internal/modules/menu_items"
	"github.com/alive1258/restaurant-management-api/internal/modules/orders"
	"github.com/alive1258/restaurant-management-api/internal/modules/payments"
	"github.com/alive1258/restaurant-management-api/internal/modules/reports"
	"github.com/alive1258/restaurant-management-api/internal/modules/reservations"
	"github.com/alive1258/restaurant-management-api/internal/modules/restaurants"
	"github.com/alive1258/restaurant-management-api/internal/modules/tables"
)

func registerPublicRoutes(v1 *echo.Group, db *gorm.DB, cfg *config.Config) {
	auth.RegisterRoutes(v1, db, cfg)
}

func registerProtectedRoutes(v1 *echo.Group, db *gorm.DB, cfg *config.Config) {
	protected := v1.Group("")
	protected.Use(middleware.Auth(cfg.JWTAccessSecret))

	restaurants.RegisterRoutes(protected, db)
	categories.RegisterRoutes(protected, db)
	menu_items.RegisterRoutes(protected, db)
	tables.RegisterRoutes(protected, db)
	reservations.RegisterRoutes(protected, db)
	customers.RegisterRoutes(protected, db)
	orders.RegisterRoutes(protected, db)
	kitchen.RegisterRoutes(protected, db)
	payments.RegisterRoutes(protected, db)
	inventory.RegisterRoutes(protected, db)
	reports.RegisterRoutes(protected, db)
}