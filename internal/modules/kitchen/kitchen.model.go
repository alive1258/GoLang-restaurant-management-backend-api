package kitchen

import (
	"time"

	"github.com/alive1258/restaurant-management-api/internal/models"
	"github.com/google/uuid"
)

type KitchenTicket struct {
	models.BaseModel
	BranchID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"branch_id"`
	OrderID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	StationID   *uuid.UUID `gorm:"type:uuid" json:"station_id"`
	Status      string     `gorm:"size:30;default:'pending'" json:"status"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

type KitchenTicketItem struct {
	models.BaseModel
	KitchenTicketID uuid.UUID `gorm:"type:uuid;not null;index" json:"kitchen_ticket_id"`
	OrderItemID     uuid.UUID `gorm:"type:uuid;not null;index" json:"order_item_id"`
	Status          string    `gorm:"size:30;default:'pending'" json:"status"`
}