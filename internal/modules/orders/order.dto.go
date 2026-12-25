package orders

import "github.com/google/uuid"

type CreateOrderItem struct {
	MenuItemID uuid.UUID `json:"menu_item_id" validate:"required"`
	Quantity   int       `json:"quantity" validate:"required,min=1"`
	Notes      string    `json:"notes"`
}

type CreateOrderRequest struct {
	BranchID   uuid.UUID         `json:"branch_id" validate:"required"`
	TableID    *uuid.UUID        `json:"table_id"`
	CustomerID *uuid.UUID        `json:"customer_id"`
	OrderType  string            `json:"order_type" validate:"required"`
	Items      []CreateOrderItem `json:"items" validate:"required,min=1,dive"`
	Notes      string            `json:"notes"`
}

type OrderResponse struct {
	ID            uuid.UUID `json:"id"`
	OrderNumber   string    `json:"order_number"`
	Status        string    `json:"status"`
	Subtotal      int64     `json:"subtotal"`
	Discount      int64     `json:"discount"`
	Tax           int64     `json:"tax"`
	ServiceCharge int64     `json:"service_charge"`
	Total         int64     `json:"total"`
	Currency      string    `json:"currency"`
}

type UpdateOrderItemRequest struct {
	Quantity int    `json:"quantity" validate:"min=1"`
	Notes    string `json:"notes"`
}