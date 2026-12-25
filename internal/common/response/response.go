package response

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

func Success(c echo.Context, status int, message string, data interface{}) error {
	return c.JSON(status, APIResponse{Success: true, Message: message, Data: data})
}

func Fail(c echo.Context, status int, message string, err interface{}) error {
	return c.JSON(status, APIResponse{Success: false, Message: message, Error: err})
}

func InternalError(c echo.Context) error {
	return Fail(c, http.StatusInternalServerError, "Internal server error", nil)
}