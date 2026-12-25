package orders

import (
	"time"

	"github.com/alive1258/restaurant-management-api/internal/models"
	"github.com/google/uuid"
)

type Order struct {
	models.BaseModel
	BranchID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"branch_id"`
	CustomerID    *uuid.UUID `gorm:"type:uuid;index" json:"customer_id"`
	TableID       *uuid.UUID `gorm:"type:uuid;index" json:"table_id"`
	UserID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderNumber   string     `gorm:"size:50;not null;uniqueIndex" json:"order_number"`
	OrderType     string     `gorm:"size:30;not null" json:"order_type"`
	Status        string     `gorm:"size:30;not null;default:'pending'" json:"status"`
	Subtotal      int64      `gorm:"not null;default:0" json:"subtotal"`
	Discount      int64      `gorm:"default:0" json:"discount"`
	Tax           int64      `gorm:"default:0" json:"tax"`
	ServiceCharge int64      `gorm:"default:0" json:"service_charge"`
	Total         int64      `gorm:"not null;default:0" json:"total"`
	Notes         string     `gorm:"type:text" json:"notes"`
	CompletedAt   *time.Time `json:"completed_at"`
	Items         []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

type OrderItem struct {
	models.BaseModel
	OrderID    uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id"`
	MenuItemID uuid.UUID `gorm:"type:uuid;not null;index" json:"menu_item_id"`
	ItemName   string    `gorm:"size:150;not null" json:"item_name"`
	Quantity   int       `gorm:"not null" json:"quantity"`
	UnitPrice  int64     `gorm:"not null" json:"unit_price"`
	TotalPrice int64     `gorm:"not null" json:"total_price"`
	Status     string    `gorm:"size:30;default:'pending'" json:"status"`
	Notes      string    `gorm:"type:text" json:"notes"`
}

type OrderStatusHistory struct {
	models.BaseModel
	OrderID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"order_id"`
	FromStatus string     `gorm:"size:30" json:"from_status"`
	ToStatus   string     `gorm:"size:30;not null" json:"to_status"`
	ChangedBy  *uuid.UUID `gorm:"type:uuid" json:"changed_by"`
	Note       string     `gorm:"type:text" json:"note"`
}