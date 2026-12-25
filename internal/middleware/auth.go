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
			header := c.Request().Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"success": false, "message": "missing or invalid authorization header",
				})
			}
			token := strings.TrimPrefix(header, "Bearer ")
			claims, err := jwt.ValidateToken(token, secret)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"success": false, "message": "invalid or expired token",
				})
			}
			c.Set("user_id", claims.UserID)
			c.Set("email", claims.Email)
			c.Set("restaurant_id", claims.RestaurantID)
			c.Set("branch_id", claims.BranchID)
			return next(c)
		}
	}
}