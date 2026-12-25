package tables

import (
	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Create(c echo.Context) error {
	var t DiningTable
	if err := c.Bind(&t); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	if err := h.svc.Create(&t); err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 201, "Table created", t)
}
func (h *Handler) List(c echo.Context) error {
	bid, _ := uuid.Parse(c.QueryParam("branch_id"))
	list, err := h.svc.List(bid)
	if err != nil { return response.InternalError(c) }
	return response.Success(c, 200, "Tables retrieved", list)
}
func (h *Handler) Get(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	t, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Table retrieved", t)
}
func (h *Handler) Available(c echo.Context) error {
	bid, _ := uuid.Parse(c.QueryParam("branch_id"))
	list, _ := h.svc.Available(bid)
	return response.Success(c, 200, "Available tables", list)
}
func (h *Handler) Update(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	t, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	_ = c.Bind(t)
	_ = h.svc.Update(t)
	return response.Success(c, 200, "Updated", t)
}