package categories

import (
	"net/http"

	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Create(c echo.Context) error {
	var ct Category
	if err := c.Bind(&ct); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	if err := h.svc.Create(&ct); err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 201, "Category created", ct)
}
func (h *Handler) List(c echo.Context) error {
	bid, err := uuid.Parse(c.QueryParam("branch_id"))
	if err != nil { return response.Fail(c, 400, "branch_id required", nil) }
	list, err := h.svc.List(bid)
	if err != nil { return response.InternalError(c) }
	return response.Success(c, 200, "Categories retrieved", list)
}
func (h *Handler) Get(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	ct, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Category retrieved", ct)
}
func (h *Handler) Update(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	ct, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	if err := c.Bind(ct); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	_ = h.svc.Update(ct)
	return response.Success(c, 200, "Updated", ct)
}
func (h *Handler) Delete(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.svc.Delete(id); err != nil { return response.Fail(c, 500, "Delete failed", nil) }
	return response.Success(c, http.StatusOK, "Deleted", nil)
}