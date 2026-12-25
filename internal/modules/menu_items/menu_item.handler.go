package menu_items

import (
	"net/http"

	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Create(c echo.Context) error {
	var item MenuItem
	if err := c.Bind(&item); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	if err := h.svc.Create(&item); err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 201, "Menu item created", item)
}
func (h *Handler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil { return response.Fail(c, 400, "Invalid ID", nil) }
	item, err := h.svc.GetByID(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Menu item retrieved", item)
}
func (h *Handler) List(c echo.Context) error {
	bid, err := uuid.Parse(c.QueryParam("branch_id"))
	if err != nil { return response.Fail(c, 400, "branch_id required", nil) }
	list, err := h.svc.GetAll(bid)
	if err != nil { return response.InternalError(c) }
	return response.Success(c, 200, "Items retrieved", list)
}
func (h *Handler) Update(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	item, err := h.svc.GetByID(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	if err := c.Bind(item); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	_ = h.svc.Update(item)
	return response.Success(c, 200, "Updated", item)
}
func (h *Handler) ToggleAvailability(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	item, err := h.svc.GetByID(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	item.IsAvailable = !item.IsAvailable
	_ = h.svc.Update(item)
	return response.Success(c, 200, "Availability toggled", item)
}
func (h *Handler) Delete(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.svc.Delete(id); err != nil { return response.Fail(c, 500, "Delete failed", nil) }
	return response.Success(c, http.StatusOK, "Deleted", nil)
}