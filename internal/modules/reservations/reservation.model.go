package reservations

import (
	"time"

	"github.com/alive1258/restaurant-management-api/internal/models"
	"github.com/google/uuid"
)

type Reservation struct {
	models.BaseModel
	BranchID   uuid.UUID `gorm:"type:uuid;not null;index" json:"branch_id"`
	TableID    uuid.UUID `gorm:"type:uuid;not null;index" json:"table_id"`
	CustomerID uuid.UUID `gorm:"type:uuid;not null;index" json:"customer_id"`
	GuestCount int       `gorm:"not null" json:"guest_count"`
	ReservedAt time.Time `gorm:"not null;index" json:"reserved_at"`
	Notes      string    `gorm:"type:text" json:"notes"`
	Status     string    `gorm:"size:30;default:'pending'" json:"status"`
}