package inventory

import (
	"github.com/alive1258/restaurant-management-api/internal/common/response"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }
func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) CreateItem(c echo.Context) error {
	var i InventoryItem
	if err := c.Bind(&i); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	if err := h.svc.CreateItem(&i); err != nil { return response.Fail(c, 400, err.Error(), nil) }
	return response.Success(c, 201, "Item created", i)
}
func (h *Handler) List(c echo.Context) error {
	bid, _ := uuid.Parse(c.QueryParam("branch_id"))
	list, _ := h.svc.List(bid)
	return response.Success(c, 200, "Inventory retrieved", list)
}
func (h *Handler) LowStock(c echo.Context) error {
	bid, _ := uuid.Parse(c.QueryParam("branch_id"))
	list, _ := h.svc.LowStock(bid)
	return response.Success(c, 200, "Low stock items", list)
}
func (h *Handler) Adjust(c echo.Context) error {
	var body struct {
		InventoryItemID uuid.UUID `json:"inventory_item_id"`
		Quantity        float64   `json:"quantity"`
		MovementType    string    `json:"movement_type"`
		Note            string    `json:"note"`
	}
	if err := c.Bind(&body); err != nil { return response.Fail(c, 400, "Invalid body", nil) }
	if err := h.svc.Adjust(body.InventoryItemID, body.Quantity, body.MovementType, body.Note); err != nil {
		return response.Fail(c, 400, err.Error(), nil)
	}
	return response.Success(c, 200, "Stock adjusted", nil)
}
func (h *Handler) Movements(c echo.Context) error {
	itemID, _ := uuid.Parse(c.QueryParam("inventory_item_id"))
	list, _ := h.svc.Movements(itemID)
	return response.Success(c, 200, "Movements", list)
}