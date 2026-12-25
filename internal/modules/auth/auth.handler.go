package auth

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/alive1258/restaurant-management-api/internal/common/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(c echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return response.Fail(c, http.StatusBadRequest, "Invalid request body", nil)
	}
	res, err := h.svc.Register(req)
	if err != nil {
		return response.Fail(c, http.StatusBadRequest, err.Error(), nil)
	}
	return response.Success(c, http.StatusCreated, "User registered successfully", res)
}

func (h *Handler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.Fail(c, http.StatusBadRequest, "Invalid request body", nil)
	}
	res, err := h.svc.Login(req)
	if err != nil {
		return response.Fail(c, http.StatusUnauthorized, err.Error(), nil)
	}
	return response.Success(c, http.StatusOK, "Login successful", res)
}

func (h *Handler) Refresh(c echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return response.Fail(c, http.StatusBadRequest, "Invalid request body", nil)
	}
	res, err := h.svc.Refresh(req)
	if err != nil {
		return response.Fail(c, http.StatusUnauthorized, err.Error(), nil)
	}
	return response.Success(c, http.StatusOK, "Token refreshed", res)
}

func (h *Handler) Logout(c echo.Context) error {
	var req LogoutRequest
	if err := c.Bind(&req); err != nil {
		return response.Fail(c, http.StatusBadRequest, "Invalid request body", nil)
	}
	if err := h.svc.Logout(req); err != nil {
		return response.Fail(c, http.StatusInternalServerError, err.Error(), nil)
	}
	return response.Success(c, http.StatusOK, "Logged out successfully", nil)
}