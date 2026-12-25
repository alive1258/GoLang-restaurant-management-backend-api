package restaurants

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/alive1258/restaurant-management-api/internal/common/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) CreateRestaurant(c echo.Context) error {
	var r Restaurant
	if err := c.Bind(&r); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	if err := h.svc.CreateRestaurant(&r); err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 201, "Restaurant created", r)
}
func (h *Handler) ListRestaurants(c echo.Context) error {
	list, err := h.svc.ListRestaurants()
	if err != nil { return response.InternalError(c) }
	return response.Success(c, 200, "Restaurants retrieved", list)
}
func (h *Handler) GetRestaurant(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil { return response.Fail(c, 400, "Invalid ID", nil) }
	r, err := h.svc.GetRestaurant(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Restaurant retrieved", r)
}
func (h *Handler) CreateBranch(c echo.Context) error {
	var b Branch
	if err := c.Bind(&b); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	if err := h.svc.CreateBranch(&b); err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 201, "Branch created", b)
}
func (h *Handler) ListBranches(c echo.Context) error {
	rid, err := uuid.Parse(c.Param("restaurant_id"))
	if err != nil { return response.Fail(c, 400, "Invalid restaurant ID", nil) }
	list, err := h.svc.ListBranches(rid)
	if err != nil { return response.InternalError(c) }
	return response.Success(c, 200, "Branches retrieved", list)
}
func (h *Handler) GetBranch(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil { return response.Fail(c, 400, "Invalid ID", nil) }
	b, err := h.svc.GetBranch(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Branch retrieved", b)
}