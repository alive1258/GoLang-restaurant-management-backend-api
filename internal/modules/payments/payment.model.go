package payments

import (
	"github.com/alive1258/restaurant-management-api/internal/models"
	"github.com/google/uuid"
)

type Payment struct {
	models.BaseModel
	OrderID        uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id"`
	Amount         int64     `gorm:"not null" json:"amount"`
	PaymentMethod  string    `gorm:"size:30;not null" json:"payment_method"`
	TransactionID  string    `gorm:"size:150;index" json:"transaction_id"`
	Status         string    `gorm:"size:30;not null" json:"status"`
	IdempotencyKey string    `gorm:"size:150;uniqueIndex" json:"-"`
}