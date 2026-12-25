package customers

import (
	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Create(c echo.Context) error {
	var cm Customer
	if err := c.Bind(&cm); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	if err := h.svc.Create(&cm); err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 201, "Customer created", cm)
}
func (h *Handler) List(c echo.Context) error {
	list, _ := h.svc.List()
	return response.Success(c, 200, "Customers retrieved", list)
}
func (h *Handler) Get(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	cm, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Customer retrieved", cm)
}
func (h *Handler) Update(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	cm, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	_ = c.Bind(cm)
	_ = h.svc.Update(cm)
	return response.Success(c, 200, "Updated", cm)
}