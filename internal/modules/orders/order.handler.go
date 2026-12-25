package orders

import (
	"github.com/alive1258/restaurant-management-api/internal/common/pagination"
	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Create(c echo.Context) error {
	var req CreateOrderRequest
	if err := c.Bind(&req); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	uid, _ := c.Get("user_id").(uuid.UUID)
	order, err := h.svc.Create(req, uid)
	if err != nil { return response.Fail(c, 400, err.Error(), nil) }
	res := OrderResponse{
		ID: order.ID, OrderNumber: order.OrderNumber, Status: order.Status,
		Subtotal: order.Subtotal, Discount: order.Discount, Tax: order.Tax,
		ServiceCharge: order.ServiceCharge, Total: order.Total, Currency: "BDT",
	}
	return response.Success(c, 201, "Order created successfully", res)
}
func (h *Handler) List(c echo.Context) error {
	bid, _ := uuid.Parse(c.QueryParam("branch_id"))
	p := pagination.Parse(c)
	status := c.QueryParam("status")
	list, total, err := h.svc.List(bid, status, p.Limit, (p.Page-1)*p.Limit)
	if err != nil { return response.InternalError(c) }
	return response.Success(c, 200, "Orders retrieved", map[string]interface{}{
		"items": list, "pagination": pagination.BuildMeta(p, total),
	})
}
func (h *Handler) Get(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	o, err := h.svc.Get(id)
	if err != nil { return response.Fail(c, 404, "Not found", nil) }
	return response.Success(c, 200, "Order retrieved", o)
}
func (h *Handler) Confirm(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	uid, _ := c.Get("user_id").(uuid.UUID)
	o, err := h.svc.Transition(id, "confirmed", uid)
	if err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 200, "Confirmed", o)
}
func (h *Handler) Cancel(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	uid, _ := c.Get("user_id").(uuid.UUID)
	o, err := h.svc.Transition(id, "cancelled", uid)
	if err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 200, "Cancelled", o)
}
func (h *Handler) Complete(c echo.Context) error {
	id, _ := uuid.Parse(c.Param("id"))
	uid, _ := c.Get("user_id").(uuid.UUID)
	o, err := h.svc.Transition(id, "completed", uid)
	if err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 200, "Completed", o)
}