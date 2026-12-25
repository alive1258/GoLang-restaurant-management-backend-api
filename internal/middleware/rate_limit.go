package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

type visitor struct {
	count int
	until time.Time
}

var (
	visitors = map[string]*visitor{}
	mu       sync.Mutex
)

func RateLimit(max int, window time.Duration) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ip := c.RealIP()
			mu.Lock()
			v, ok := visitors[ip]
			if !ok || time.Now().After(v.until) {
				visitors[ip] = &visitor{count: 1, until: time.Now().Add(window)}
				mu.Unlock()
				return next(c)
			}
			v.count++
			if v.count > max {
				mu.Unlock()
				return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
					"success": false, "message": "too many requests",
				})
			}
			mu.Unlock()
			return next(c)
		}
	}
}