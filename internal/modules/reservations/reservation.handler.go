package reservations

import (
	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Create(c echo.Context) error {
	var r Reservation
	if err := c.Bind(&r); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	if err := h.svc.Create(&r); err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 201, "Reservation created", r)
}
func (h *Handler) List(c echo.Context) error {
	bid, _ := uuid.Parse(c.QueryParam("branch_id"))
	list, _ := h.svc.List(bid)
	return response.Success(c, 200, "Reservations retrieved", list)
}
func (h *Handler) Get(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	r, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Reservation retrieved", r)
}
func (h *Handler) Confirm(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	r, err := h.svc.Confirm(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Confirmed", r)
}
func (h *Handler) Cancel(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	r, err := h.svc.Cancel(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Cancelled", r)
}