package middleware

import (
	"net/http"
	"strings"
	"github.com/labstack/echo/v4"
	"github.com/alive1258/restaurant-management-api/pkg/jwt"
)

func Auth(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			h := c.Request().Header.Get("Authorization")
			if h == "" || !strings.HasPrefix(h, "Bearer ") {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{"success": false, "message": "missing or invalid authorization header"})
			}
			claims, err := jwt.ValidateToken(strings.TrimPrefix(h, "Bearer "), secret)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{"success": false, "message": "invalid or expired token"})
			}
			c.Set("user_id", claims.UserID)
			c.Set("email", claims.Email)
			c.Set("restaurant_id", claims.RestaurantID)
			c.Set("branch_id", claims.BranchID)
			return next(c)
		}
	}
}
