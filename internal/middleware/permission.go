package middleware

import "github.com/labstack/echo/v4"

func RequireRole(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRole, _ := c.Get("role").(string)
			for _, r := range roles {
				if r == userRole {
					return next(c)
				}
			}
			return c.JSON(403, map[string]interface{}{
				"success": false, "message": "forbidden",
			})
		}
	}
}