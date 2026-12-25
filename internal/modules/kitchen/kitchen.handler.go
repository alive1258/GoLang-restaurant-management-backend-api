package kitchen

import (
	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) List(c echo.Context) error {
	bid, _ := uuid.Parse(c.QueryParam("branch_id"))
	list, _ := h.svc.List(bid)
	return response.Success(c, 200, "Tickets retrieved", list)
}
func (h *Handler) Get(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	t, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Ticket retrieved", t)
}
func (h *Handler) Start(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	_ = h.svc.Start(id)
	return response.Success(c, 200, "Started", nil)
}
func (h *Handler) Ready(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	_ = h.svc.Ready(id)
	return response.Success(c, 200, "Ready", nil)
}