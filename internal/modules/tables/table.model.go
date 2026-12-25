package tables

import (
	"github.com/alive1258/restaurant-management-api/internal/models"
	"github.com/google/uuid"
)

type DiningTable struct {
	models.BaseModel
	BranchID    uuid.UUID `gorm:"type:uuid;not null;index" json:"branch_id"`
	TableNumber string    `gorm:"size:30;not null" json:"table_number"`
	Capacity    int       `gorm:"not null" json:"capacity"`
	Section     string    `gorm:"size:80" json:"section"`
	Status      string    `gorm:"size:30;default:'available'" json:"status"`
}