package reports

import (
	"time"

	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Dashboard(c echo.Context) error {
	bid, _ := uuid.Parse(c.QueryParam("branch_id"))
	summary, err := h.svc.Dashboard(bid)
	if err != nil { return response.InternalError(c) }
	return response.Success(c, 200, "Dashboard summary", summary)
}
func (h *Handler) Sales(c echo.Context) error {
	bid, _ := uuid.Parse(c.QueryParam("branch_id"))
	start, _ := time.Parse(time.RFC3339, c.QueryParam("start_date"))
	end, _ := time.Parse(time.RFC3339, c.QueryParam("end_date"))
	total, _ := h.svc.Sales(bid, start, end)
	return response.Success(c, 200, "Sales report", map[string]interface{}{"total": total})
}