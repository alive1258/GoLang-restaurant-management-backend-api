package payments

import (
	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Create(c echo.Context) error {
	var p Payment
	if err := c.Bind(&p); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	idem := c.Request().Header.Get("Idempotency-Key")
	res, err := h.svc.Create(&p, idem)
	if err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 201, "Payment processed", res)
}
func (h *Handler) List(c echo.Context) error {
	list, _ := h.svc.List()
	return response.Success(c, 200, "Payments retrieved", list)
}
func (h *Handler) Get(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	p, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Payment retrieved", p)
}